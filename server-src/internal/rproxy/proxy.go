package rproxy

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ReverseProxy 进程内反向代理（HTTPS 终结 + HTTP→HTTPS 重定向）
type ReverseProxy struct {
	config    Config
	server    *http.Server
	tlsConfig *tls.Config
	transport *http.Transport
	logger    *LogManager
	listener  net.Listener
	startedAt time.Time
	running   bool
}

func NewReverseProxy(cfg Config, logger *LogManager) *ReverseProxy {
	return &ReverseProxy{
		config: cfg,
		logger: logger,
		transport: &http.Transport{
			MaxIdleConns:          200,
			MaxIdleConnsPerHost:   50,
			MaxConnsPerHost:       100,
			IdleConnTimeout:       90 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			DisableCompression: false,
			ForceAttemptHTTP2:  true,
		},
	}
}

func (rp *ReverseProxy) Start() error {
	if rp.running {
		return fmt.Errorf("proxy already running")
	}

	backendURL, err := url.Parse(rp.config.BackendAddr)
	if err != nil {
		return fmt.Errorf("invalid backend addr: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(backendURL)
	proxy.Transport = rp.transport
	proxy.FlushInterval = 100 * time.Millisecond
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		rp.logger.Add("ERROR", fmt.Sprintf("代理失败: %s %s -> %v", r.Method, r.URL.Path, err))
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("后端服务暂时不可用，请稍后重试"))
	}

	director := proxy.Director
	proxy.Director = func(req *http.Request) {
		director(req)
		req.Header.Set("X-Forwarded-For", getClientIP(req))
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Real-IP", getClientIP(req))
		if host := req.Header.Get("Host"); host != "" {
			req.Header.Set("X-Forwarded-Host", host)
		}
	}

	modifyResponse := proxy.ModifyResponse
	proxy.ModifyResponse = func(resp *http.Response) error {
		if resp.StatusCode == http.StatusSwitchingProtocols {
			return nil
		}

		if modifyResponse != nil {
			if err := modifyResponse(resp); err != nil {
				return err
			}
		}

		if rp.config.HstsEnabled {
			resp.Header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		// 为静态资源添加缓存头，减少移动端重复请求
		ct := resp.Header.Get("Content-Type")
		ct = strings.Split(ct, ";")[0]
		ct = strings.TrimSpace(strings.ToLower(ct))
		if isStaticContentType(ct) {
			resp.Header.Set("Cache-Control", "public, max-age=86400")
		}

		if rp.config.GzipEnabled && shouldGzip(resp) {
			return gzipResponse(resp)
		}

		return nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})

	rp.server = &http.Server{
		Handler:      mux,
		TLSNextProto: map[string]func(*http.Server, *tls.Conn, http.Handler){},
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}

	cert, err := tls.LoadX509KeyPair(rp.config.CertPath, rp.config.KeyPath)
	if err != nil {
		return fmt.Errorf("load cert failed: %v", err)
	}

	rp.tlsConfig = &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	addr := fmt.Sprintf("0.0.0.0:%d", rp.config.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen failed: %v", err)
	}

	// 使用 TLS 探测 listener，同一端口同时支持 HTTP 和 HTTPS
	// HTTP 请求自动 301 重定向到 HTTPS
	rp.listener = listener
	rp.running = true
	rp.startedAt = time.Now()

	rp.logger.Add("INFO", fmt.Sprintf("反向代理已启动: https://%s:%d", rp.config.Domain, rp.config.Port))
	rp.logger.Add("INFO", fmt.Sprintf("后端地址: %s", rp.config.BackendAddr))
	rp.logger.Add("INFO", fmt.Sprintf("HTTP→HTTPS 自动重定向已启用（同端口 %d）", rp.config.Port))

	go rp.serve()

	return nil
}

func (rp *ReverseProxy) serve() {
	defer func() {
		rp.running = false
	}()

	for {
		conn, err := rp.listener.Accept()
		if err != nil {
			if !rp.running {
				return
			}
			rp.logger.Add("ERROR", fmt.Sprintf("accept failed: %v", err))
			continue
		}
		go rp.handleConn(conn)
	}
}

// handleConn 处理单个连接，探测是 TLS 还是明文 HTTP
func (rp *ReverseProxy) handleConn(conn net.Conn) {
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	buf := make([]byte, 1)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		return
	}

	conn.SetReadDeadline(time.Time{})

	if buf[0] == 0x16 {
		tlsConn := tls.Server(&peekConn{Conn: conn, peeked: buf[:n]}, rp.tlsConfig)
		tlsConn.SetDeadline(time.Time{})
		if err := tlsConn.Handshake(); err != nil {
			return
		}
		rp.serveTLSConn(tlsConn)
	} else {
		rp.doHTTPRedirect(conn, buf[:n])
	}
}

// peekConn 包装已读取了部分数据的连接
type peekConn struct {
	net.Conn
	peeked []byte
}

func (c *peekConn) Read(b []byte) (int, error) {
	if len(c.peeked) > 0 {
		n := copy(b, c.peeked)
		c.peeked = c.peeked[n:]
		return n, nil
	}
	return c.Conn.Read(b)
}

func (rp *ReverseProxy) serveTLSConn(conn net.Conn) {
	defer conn.Close()

	// 使用 bufio 读取 HTTP 请求
	reader := bufio.NewReader(conn)

	for {
		req, err := http.ReadRequest(reader)
		if err != nil {
			return
		}

		// 填充请求的 RemoteAddr
		req.RemoteAddr = conn.RemoteAddr().String()

		// 创建 ResponseWriter
		w := &connResponseWriter{
			conn:   conn,
			reader: reader,
		}

		// 让反向代理处理请求
		rp.server.Handler.ServeHTTP(w, req)

		// 检查是否需要关闭连接
		if !w.keepAlive {
			return
		}
	}
}

// connResponseWriter 实现 http.ResponseWriter 接口，直接写入 net.Conn
type connResponseWriter struct {
	conn      net.Conn
	reader    *bufio.Reader
	header    http.Header
	status    int
	written   bool
	keepAlive bool
}

func (w *connResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *connResponseWriter) WriteHeader(statusCode int) {
	if w.written {
		return
	}
	w.status = statusCode
	w.written = true

	// 写入 HTTP 响应头
	fmt.Fprintf(w.conn, "HTTP/1.1 %d %s\r\n", statusCode, http.StatusText(statusCode))
	for k, v := range w.header {
		for _, vv := range v {
			fmt.Fprintf(w.conn, "%s: %s\r\n", k, vv)
		}
	}
	fmt.Fprint(w.conn, "\r\n")
}

func (w *connResponseWriter) Write(p []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.conn.Write(p)
}

// Hijack 实现 http.Hijacker 接口，支持 WebSocket 升级
func (w *connResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	// 返回底层连接和 bufio 读写器
	rw := bufio.NewReadWriter(w.reader, bufio.NewWriter(w.conn))
	return w.conn, rw, nil
}

func (rp *ReverseProxy) doHTTPRedirect(conn net.Conn, firstByte []byte) {
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	defer conn.SetReadDeadline(time.Time{})

	buf := make([]byte, 4096)
	copy(buf, firstByte)
	n, _ := conn.Read(buf[len(firstByte):])
	total := len(firstByte) + n

	data := string(buf[:total])
	lines := strings.Split(data, "\r\n")

	path := "/"
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) >= 2 && (parts[0] == "GET" || parts[0] == "POST" || parts[0] == "HEAD") {
			path = parts[1]
			break
		}
	}

	redirectURL := fmt.Sprintf("https://%s:%d%s", rp.config.Domain, rp.config.Port, path)
	response := fmt.Sprintf(
		"HTTP/1.1 301 Moved Permanently\r\n"+
			"Location: %s\r\n"+
			"Content-Length: 0\r\n"+
			"Connection: close\r\n"+
			"Server: qyzb-rproxy\r\n"+
			"\r\n",
		redirectURL,
	)
	conn.Write([]byte(response))
}

func (rp *ReverseProxy) Stop() error {
	if !rp.running {
		return nil
	}
	rp.running = false
	if rp.listener != nil {
		rp.listener.Close()
	}
	if rp.server != nil {
		rp.server.Close()
	}
	rp.logger.Add("INFO", "反向代理已停止")
	return nil
}

func (rp *ReverseProxy) ReloadCert(certPath, keyPath string) error {
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return fmt.Errorf("load cert failed: %v", err)
	}
	rp.tlsConfig.Certificates = []tls.Certificate{cert}
	rp.config.CertPath = certPath
	rp.config.KeyPath = keyPath
	rp.logger.Add("INFO", "SSL 证书已热重载")
	return nil
}

func (rp *ReverseProxy) GetStatus() Status {
	return Status{
		Running:   rp.running,
		Domain:    rp.config.Domain,
		Port:      rp.config.Port,
		StartedAt: rp.startedAt.Format("2006-01-02 15:04:05"),
	}
}

func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

var gzipContentTypes = map[string]bool{
	"text/html":              true,
	"text/plain":             true,
	"text/css":               true,
	"text/javascript":        true,
	"application/javascript": true,
	"application/json":       true,
	"application/xml":        true,
	"text/xml":               true,
	"image/svg+xml":          true,
}

func shouldGzip(resp *http.Response) bool {
	if resp.Header.Get("Content-Encoding") != "" {
		return false
	}
	ct := resp.Header.Get("Content-Type")
	ct = strings.Split(ct, ";")[0]
	ct = strings.TrimSpace(strings.ToLower(ct))
	return gzipContentTypes[ct]
}

func isStaticContentType(ct string) bool {
	switch ct {
	case "text/css", "text/javascript", "application/javascript",
		"image/png", "image/jpeg", "image/gif", "image/svg+xml",
		"font/woff", "font/woff2", "application/font-woff":
		return true
	}
	return false
}

func gzipResponse(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return err
	}

	if len(body) < 500 {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		resp.ContentLength = int64(len(body))
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		return nil
	}

	var buf bytes.Buffer
	buf.Grow(len(body) / 2)
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(body); err != nil {
		gz.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		resp.ContentLength = int64(len(body))
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		return nil
	}
	if err := gz.Close(); err != nil {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		resp.ContentLength = int64(len(body))
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		return nil
	}

	compressed := buf.Bytes()
	resp.Body = io.NopCloser(bytes.NewReader(compressed))
	resp.ContentLength = int64(len(compressed))
	resp.Header.Set("Content-Encoding", "gzip")
	resp.Header.Set("Content-Length", strconv.Itoa(len(compressed)))
	return nil
}