package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"

	"qyzb-server/internal/database"
	"qyzb-server/internal/rproxy"
)

type RProxyManager struct {
	mu         sync.Mutex
	proxy      *rproxy.ReverseProxy
	logger     *rproxy.LogManager
	configFile string
}

type ProxyConfig struct {
	Domain      string `json:"domain"`
	Port        int    `json:"port"`
	CertPath    string `json:"cert_path"`
	KeyPath     string `json:"key_path"`
	BackendAddr string `json:"backend_addr"`
	GzipEnabled bool   `json:"gzip_enabled"`
	HstsEnabled bool   `json:"hsts_enabled"`
	Timeout     int    `json:"timeout"`
}

type ProxyStatus struct {
	Running   bool   `json:"running"`
	Domain    string `json:"domain"`
	Port      int    `json:"port"`
	StartedAt string `json:"started_at"`
}

var rproxyManager *RProxyManager
var rproxyOnce sync.Once

func GetRProxyManager() *RProxyManager {
	rproxyOnce.Do(func() {
		dataDir := database.GetDataDir()
		m := &RProxyManager{
			logger:     rproxy.NewLogManager(500),
			configFile: filepath.Join(dataDir, "rproxy-config.json"),
		}
		rproxyManager = m
		cfg := m.loadConfig()
		m.recoverStatus(cfg)
	})
	return rproxyManager
}

func (m *RProxyManager) Start(domain string, port int, certPath, keyPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.proxy != nil && m.proxy.GetStatus().Running {
		m.stopLocked()
	}

	available, err := CheckPortAvailable(port)
	if err != nil {
		return fmt.Errorf("端口检测失败: %v", err)
	}
	if !available {
		suggested := SuggestPort(port)
		if suggested > 0 {
			return fmt.Errorf("端口 %d 已被占用，建议尝试端口 %d", port, suggested)
		}
		return fmt.Errorf("端口 %d 已被占用，请更换端口后重试", port)
	}

	config := ProxyConfig{
		Domain:      domain,
		Port:        port,
		CertPath:    certPath,
		KeyPath:     keyPath,
		BackendAddr: fmt.Sprintf("http://127.0.0.1:%s", getBackendPort()),
		GzipEnabled: true,
		HstsEnabled: true,
		Timeout:     600,
	}

	proxy := rproxy.NewReverseProxy(rproxy.Config{
		Domain:      config.Domain,
		Port:        config.Port,
		CertPath:    config.CertPath,
		KeyPath:     config.KeyPath,
		BackendAddr: config.BackendAddr,
		GzipEnabled: config.GzipEnabled,
		HstsEnabled: config.HstsEnabled,
		Timeout:     config.Timeout,
	}, m.logger)

	if err := proxy.Start(); err != nil {
		return fmt.Errorf("启动反代失败: %v", err)
	}

	m.proxy = proxy
	m.saveConfig(config)

	return nil
}

func (m *RProxyManager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopLocked()
}

func (m *RProxyManager) stopLocked() error {
	if m.proxy == nil {
		return nil
	}
	if err := m.proxy.Stop(); err != nil {
		return err
	}
	m.proxy = nil
	return nil
}

func (m *RProxyManager) GetStatus() (*ProxyStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.proxy == nil {
		return &ProxyStatus{Running: false}, nil
	}
	st := m.proxy.GetStatus()
	return &ProxyStatus{
		Running:   st.Running,
		Domain:    st.Domain,
		Port:      st.Port,
		StartedAt: st.StartedAt,
	}, nil
}

func (m *RProxyManager) GetLogs(limit int) ([]map[string]interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.logger == nil {
		return []map[string]interface{}{}, nil
	}

	entries := m.logger.GetAll(limit)
	logs := make([]map[string]interface{}, 0, len(entries))
	for _, e := range entries {
		logs = append(logs, map[string]interface{}{
			"time":  e.Time,
			"level": e.Level,
			"msg":   e.Msg,
		})
	}
	return logs, nil
}

func (m *RProxyManager) ReloadCert(certPath, keyPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.proxy == nil {
		return fmt.Errorf("反代未运行")
	}
	if err := m.proxy.ReloadCert(certPath, keyPath); err != nil {
		return err
	}

	// 更新持久化配置中的证书路径
	cfg := m.loadConfig()
	cfg.CertPath = certPath
	cfg.KeyPath = keyPath
	m.saveConfig(cfg)
	return nil
}

func (m *RProxyManager) saveConfig(config ProxyConfig) {
	data, _ := json.MarshalIndent(config, "", "  ")
	os.WriteFile(m.configFile, data, 0644)
}

func (m *RProxyManager) loadConfig() ProxyConfig {
	var config ProxyConfig
	data, err := os.ReadFile(m.configFile)
	if err == nil {
		json.Unmarshal(data, &config)
	}
	return config
}

// recoverStatus 服务重启后，使用保存的配置自动恢复反代
func (m *RProxyManager) recoverStatus(cfg ProxyConfig) {
	if cfg.Port <= 0 || cfg.Domain == "" {
		return
	}

	// 检查证书文件是否存在
	if _, err := os.Stat(cfg.CertPath); os.IsNotExist(err) {
		log.Printf("[RProxy] 证书文件不存在: %s，跳过自动恢复", cfg.CertPath)
		return
	}
	if _, err := os.Stat(cfg.KeyPath); os.IsNotExist(err) {
		log.Printf("[RProxy] 密钥文件不存在: %s，跳过自动恢复", cfg.KeyPath)
		return
	}

	// 检查端口是否可用
	available, err := CheckPortAvailable(cfg.Port)
	if err != nil {
		log.Printf("[RProxy] 端口检测失败: %v", err)
		return
	}
	if !available {
		log.Printf("[RProxy] 端口 %d 已被占用，跳过自动恢复", cfg.Port)
		return
	}

	if err := m.Start(cfg.Domain, cfg.Port, cfg.CertPath, cfg.KeyPath); err != nil {
		log.Printf("[RProxy] 自动恢复失败: %v", err)
		return
	}
	log.Printf("[RProxy] 自动恢复成功（域名: %s, 端口: %d）", cfg.Domain, cfg.Port)
}

func getBackendPort() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	if p := os.Getenv("wizard_app_port"); p != "" {
		return p
	}
	return "3008"
}

func CheckPortAvailable(port int) (bool, error) {
	addr := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false, nil
	}
	ln.Close()
	return true, nil
}

func SuggestPort(preferredPort int) int {
	for i := 0; i < 20; i++ {
		port := preferredPort + i
		if available, _ := CheckPortAvailable(port); available {
			return port
		}
	}
	return 0
}

func (m *RProxyManager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.proxy != nil && m.proxy.GetStatus().Running
}