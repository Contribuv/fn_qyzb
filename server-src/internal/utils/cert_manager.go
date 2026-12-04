package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"
)

type CertManager struct {
	certConfPath string
}

type CertInfo struct {
	Domain   string `json:"domain"`
	CertPath string `json:"certPath"`
	KeyPath  string `json:"keyPath"`
	Readable bool   `json:"readable"`
	Error    string `json:"error,omitempty"`
}

type CertDisplayInfo struct {
	Domain   string   `json:"domain"`
	SANs     []string `json:"sans"`
	Expired  bool     `json:"expired"`
	Expires  string   `json:"expires"`
	Used     bool     `json:"used"`
	Sum      string   `json:"sum"`
	CertPath string   `json:"cert_path"`
	KeyPath  string   `json:"key_path"`
	Readable bool     `json:"readable"`
	Error    string   `json:"error,omitempty"`
}

type trimCertEntry struct {
	Domain      string   `json:"domain"`
	Certificate string   `json:"certificate"`
	Fullchain   string   `json:"fullchain"`
	PrivateKey  string   `json:"privateKey"`
	Used        bool     `json:"used"`
	SAN         []string `json:"san"`
	ValidTo     int64    `json:"validTo"`
	Sum         string   `json:"sum"`
}

var certManager *CertManager

func GetCertManager() *CertManager {
	if certManager == nil {
		certManager = &CertManager{
			certConfPath: getCertConfPath(),
		}
	}
	return certManager
}

func getCertConfPath() string {
	if p := os.Getenv("TRIM_CERT_CONF"); p != "" {
		return p
	}
	return "/usr/trim/etc/network_cert_all.conf"
}

func (m *CertManager) shouldExclude(entry trimCertEntry) bool {
	if entry.Domain == "fnOS" {
		return true
	}
	sans := entry.SAN
	if len(sans) == 0 {
		sans = []string{entry.Domain}
	}
	for _, s := range sans {
		if strings.Contains(s, "fnos.net") {
			return true
		}
	}
	if strings.Contains(entry.Domain, "fnos.net") {
		return true
	}
	return false
}

func (m *CertManager) ListCerts() []CertInfo {
	data, err := os.ReadFile(m.certConfPath)
	if err != nil {
		return nil
	}

	var entries []trimCertEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil
	}

	var certs []CertInfo
	for _, e := range entries {
		if m.shouldExclude(e) {
			continue
		}
		certPath := e.Fullchain
		if certPath == "" {
			certPath = e.Certificate
		}
		if certPath == "" || e.PrivateKey == "" {
			continue
		}
		info := CertInfo{
			Domain:   e.Domain,
			CertPath: certPath,
			KeyPath:  e.PrivateKey,
		}
		if err := checkCertReadable(certPath, e.PrivateKey); err != nil {
			info.Error = err.Error()
		} else {
			info.Readable = true
		}
		certs = append(certs, info)
	}
	return certs
}

// checkCertReadable 真正尝试打开证书与私钥，判断当前运行用户是否有读取权限。
// 飞牛系统证书默认权限为 root:www-data 0660，应用需要加入 www-data 组才能读取私钥。
func checkCertReadable(certPath, keyPath string) error {
	for _, p := range []string{certPath, keyPath} {
		f, err := os.Open(p)
		if err != nil {
			if errors.Is(err, fs.ErrPermission) {
				return fmt.Errorf("无权读取证书文件 %s（请确认应用用户已加入 www-data 组，config/privilege 需包含 join-groups）", p)
			}
			return fmt.Errorf("无法读取证书文件 %s: %v", p, err)
		}
		f.Close()
	}
	return nil
}

func (m *CertManager) GetCertByDomain(domain string) *CertInfo {
	certs := m.ListCerts()
	for i := range certs {
		if certs[i].Domain == domain {
			return &certs[i]
		}
	}
	return nil
}

func (m *CertManager) GetCertsForDisplay() []CertDisplayInfo {
	data, err := os.ReadFile(m.certConfPath)
	if err != nil {
		return nil
	}

	var entries []trimCertEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil
	}

	var result []CertDisplayInfo
	nowMs := time.Now().UnixMilli()
	for _, e := range entries {
		if m.shouldExclude(e) {
			continue
		}
		sans := e.SAN
		if len(sans) == 0 {
			sans = []string{e.Domain}
		}
		certPath := e.Fullchain
		if certPath == "" {
			certPath = e.Certificate
		}
		var expires string
		if e.ValidTo > 0 {
			expires = time.UnixMilli(e.ValidTo).Format("2006-01-02 15:04")
		} else {
			expires = "未知"
		}
		info := CertDisplayInfo{
			Domain:   e.Domain,
			SANs:     sans,
			Expired:  nowMs > e.ValidTo,
			Expires:  expires,
			Used:     e.Used,
			Sum:      e.Sum,
			CertPath: certPath,
			KeyPath:  e.PrivateKey,
		}
		if err := checkCertReadable(certPath, e.PrivateKey); err != nil {
			info.Error = err.Error()
		} else {
			info.Readable = true
		}
		result = append(result, info)
	}
	return result
}

func (m *CertManager) GetActiveCert() *CertInfo {
	data, err := os.ReadFile(m.certConfPath)
	if err != nil {
		return nil
	}

	var entries []trimCertEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil
	}

	for _, e := range entries {
		if e.Used && !m.shouldExclude(e) {
			certPath := e.Fullchain
			if certPath == "" {
				certPath = e.Certificate
			}
			if certPath != "" && e.PrivateKey != "" {
				info := &CertInfo{
					Domain:   e.Domain,
					CertPath: certPath,
					KeyPath:  e.PrivateKey,
				}
				if err := checkCertReadable(certPath, e.PrivateKey); err != nil {
					info.Error = err.Error()
				} else {
					info.Readable = true
				}
				return info
			}
		}
	}
	return nil
}
