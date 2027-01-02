// Package proxy implementa um gateway/reverse-proxy HTTP seguro para pontes de API,
// com proteção anti-SSRF, injeção de credenciais sem vazamento em logs/erros,
// remoção de cabeçalhos hop-by-hop e auditoria estruturada.
package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// AuthType define o mecanismo de injeção de credenciais na requisição encaminhada.
type AuthType string

const (
	// AuthNone encaminha a requisição sem injetar credenciais adicionais.
	AuthNone AuthType = "none"
	// AuthBearer injeta o cabeçalho Authorization: Bearer <AuthSecret>.
	AuthBearer AuthType = "bearer"
	// AuthHeader injeta o cabeçalho <AuthName>: <AuthSecret>.
	AuthHeader AuthType = "header"
	// AuthQuery injeta o parâmetro de query <AuthName>=<AuthSecret>.
	AuthQuery AuthType = "query"
)

const defaultTimeout = 30 * time.Second

// Erros sentinela do pacote proxy.
var (
	ErrInvalidTargetURL   = errors.New("proxy: target URL inválida")
	ErrPrivateHostBlocked = errors.New("proxy: host privado ou reservado bloqueado")
	ErrInvalidAuthConfig  = errors.New("proxy: configuração de autenticação inválida")
)

// AuditEvent representa um evento de auditoria emitido após o processamento de cada requisição.
type AuditEvent struct {
	Method         string
	Path           string
	StatusCode     int
	Duration       time.Duration
	RedactedTarget string
}

// Config define as opções de configuração do Proxy.
type Config struct {
	TargetURL         string
	StripPrefix       string
	AuthType          AuthType
	AuthName          string
	AuthSecret        string
	AllowedMethods    []string
	Timeout           time.Duration
	MaxBodyBytes      int64
	AllowPrivateHosts bool
	OnAudit           func(AuditEvent)
}

// Proxy é um gateway/reverse-proxy HTTP seguro que implementa http.Handler.
type Proxy struct {
	cfg            Config
	target         *url.URL
	allowedMethods map[string]struct{}
	allowHeader    string
	reverseProxy   *httputil.ReverseProxy
	timeout        time.Duration
}

// hopByHopHeaders lista os cabeçalhos hop-by-hop definidos pela RFC 9110 / RFC 7230.
var hopByHopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"Te",
	"Trailer",
	"Transfer-Encoding",
	"Upgrade",
}

// cgnatPrefix representa a faixa RFC 6598 (100.64.0.0/10) usada em redes privadas de operadoras.
var cgnatPrefix = netip.MustParsePrefix("100.64.0.0/10")

// ValidateTargetURL valida a URL de destino e aplica bloqueio anti-SSRF quando allowPrivate é false.
func ValidateTargetURL(raw string, allowPrivate bool) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("%w: URL vazia", ErrInvalidTargetURL)
	}

	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTargetURL, err)
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("%w: esquema %q não permitido", ErrInvalidTargetURL, u.Scheme)
	}

	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("%w: host ausente", ErrInvalidTargetURL)
	}

	if !allowPrivate {
		if err := checkHostAllowed(host); err != nil {
			return err
		}
	}

	return nil
}

func checkHostAllowed(host string) error {
	lower := strings.ToLower(strings.TrimSuffix(host, "."))
	if lower == "localhost" ||
		strings.HasSuffix(lower, ".localhost") ||
		strings.HasSuffix(lower, ".local") ||
		strings.HasSuffix(lower, ".internal") {
		return fmt.Errorf("%w: %s", ErrPrivateHostBlocked, host)
	}

	if addr, err := netip.ParseAddr(host); err == nil {
		if isBlockedAddr(addr) {
			return fmt.Errorf("%w: %s", ErrPrivateHostBlocked, host)
		}
	}

	return nil
}

func isBlockedAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsValid() {
		return true
	}
	if addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() ||
		addr.IsInterfaceLocalMulticast() {
		return true
	}
	if addr.Is4() && cgnatPrefix.Contains(addr) {
		return true
	}
	return false
}

// New cria uma nova instância de Proxy validando a configuração e preparando o transporte seguro.
func New(cfg Config) (*Proxy, error) {
	if err := ValidateTargetURL(cfg.TargetURL, cfg.AllowPrivateHosts); err != nil {
		return nil, err
	}

	authType := cfg.AuthType
	if authType == "" {
		authType = AuthNone
	}
	switch authType {
	case AuthNone:
	case AuthBearer:
		if strings.TrimSpace(cfg.AuthSecret) == "" {
			return nil, fmt.Errorf("%w: AuthSecret obrigatório para bearer", ErrInvalidAuthConfig)
		}
	case AuthHeader, AuthQuery:
		if strings.TrimSpace(cfg.AuthName) == "" || strings.TrimSpace(cfg.AuthSecret) == "" {
			return nil, fmt.Errorf("%w: AuthName e AuthSecret obrigatórios para %s", ErrInvalidAuthConfig, authType)
		}
	default:
		return nil, fmt.Errorf("%w: tipo %q desconhecido", ErrInvalidAuthConfig, authType)
	}
	cfg.AuthType = authType

	target, err := url.Parse(strings.TrimSpace(cfg.TargetURL))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidTargetURL, err)
	}

	var allowed map[string]struct{}
	var allowHeader string
	if len(cfg.AllowedMethods) > 0 {
		allowed = make(map[string]struct{}, len(cfg.AllowedMethods))
		methods := make([]string, 0, len(cfg.AllowedMethods))
		for _, m := range cfg.AllowedMethods {
			upper := strings.ToUpper(strings.TrimSpace(m))
			if upper == "" {
				continue
			}
			if _, exists := allowed[upper]; !exists {
				allowed[upper] = struct{}{}
				methods = append(methods, upper)
			}
		}
		allowHeader = strings.Join(methods, ", ")
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	p := &Proxy{
		cfg:            cfg,
		target:         target,
		allowedMethods: allowed,
		allowHeader:    allowHeader,
		timeout:        timeout,
	}

	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           p.safeDialContext(dialer),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	rp := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			stripHopByHop(pr.Out.Header)
			pr.SetURL(p.target)

			outPath := applyStripPrefix(pr.In.URL.Path, p.cfg.StripPrefix)
			pr.Out.URL.Path = joinURLPath(p.target.Path, outPath)
			pr.Out.URL.RawPath = ""

			// Preserva query params originais e da target URL.
			mergedQuery := p.target.Query()
			for k, vals := range pr.In.URL.Query() {
				for _, v := range vals {
					mergedQuery.Add(k, v)
				}
			}

			switch p.cfg.AuthType {
			case AuthBearer:
				pr.Out.Header.Set("Authorization", "Bearer "+p.cfg.AuthSecret)
			case AuthHeader:
				pr.Out.Header.Set(p.cfg.AuthName, p.cfg.AuthSecret)
			case AuthQuery:
				mergedQuery.Set(p.cfg.AuthName, p.cfg.AuthSecret)
			}

			pr.Out.URL.RawQuery = mergedQuery.Encode()
			pr.Out.Host = p.target.Host
		},
		ModifyResponse: func(resp *http.Response) error {
			stripHopByHop(resp.Header)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "corpo da requisição excede o limite permitido", http.StatusRequestEntityTooLarge)
				return
			}
			if errors.Is(err, ErrPrivateHostBlocked) {
				http.Error(w, "destino bloqueado pela política anti-SSRF", http.StatusForbidden)
				return
			}
			if errors.Is(err, context.DeadlineExceeded) {
				http.Error(w, "tempo limite excedido ao contatar o destino", http.StatusGatewayTimeout)
				return
			}
			// Nunca inclui err.Error() diretamente para evitar vazamento de credenciais em URLs/query.
			http.Error(w, "erro ao encaminhar requisição para o destino", http.StatusBadGateway)
		},
	}

	p.reverseProxy = rp
	return p, nil
}

func (p *Proxy) safeDialContext(dialer *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if p.cfg.AllowPrivateHosts {
			return dialer.DialContext(ctx, network, addr)
		}

		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("%w: endereço inválido", ErrInvalidTargetURL)
		}

		if err := checkHostAllowed(host); err != nil {
			return nil, err
		}

		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("%w: nenhum endereço resolvido", ErrInvalidTargetURL)
		}

		for _, ip := range ips {
			if isBlockedAddr(ip) {
				return nil, fmt.Errorf("%w: %s", ErrPrivateHostBlocked, ip.String())
			}
		}

		// Conecta diretamente ao primeiro IP validado para evitar DNS rebinding.
		targetAddr := net.JoinHostPort(ips[0].Unmap().String(), port)
		return dialer.DialContext(ctx, network, targetAddr)
	}
}

// ServeHTTP implementa http.Handler, aplicando validação de método, limite de corpo,
// timeout, forwarding seguro e auditoria sem vazamento de segredos.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	origPath := r.URL.Path
	redactedTarget := p.redactedTargetFor(origPath)

	if len(p.allowedMethods) > 0 {
		if _, ok := p.allowedMethods[strings.ToUpper(r.Method)]; !ok {
			if p.allowHeader != "" {
				w.Header().Set("Allow", p.allowHeader)
			}
			http.Error(w, "método HTTP não permitido", http.StatusMethodNotAllowed)
			p.emitAudit(AuditEvent{
				Method:         r.Method,
				Path:           origPath,
				StatusCode:     http.StatusMethodNotAllowed,
				Duration:       time.Since(start),
				RedactedTarget: redactedTarget,
			})
			return
		}
	}

	req := r
	if p.cfg.MaxBodyBytes > 0 && req.Body != nil {
		req = req.Clone(req.Context())
		req.Body = http.MaxBytesReader(w, req.Body, p.cfg.MaxBodyBytes)
	}

	if p.timeout > 0 {
		ctx, cancel := context.WithTimeout(req.Context(), p.timeout)
		defer cancel()
		req = req.WithContext(ctx)
	}

	rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
	p.reverseProxy.ServeHTTP(rec, req)

	p.emitAudit(AuditEvent{
		Method:         r.Method,
		Path:           origPath,
		StatusCode:     rec.statusCode,
		Duration:       time.Since(start),
		RedactedTarget: redactedTarget,
	})
}

func (p *Proxy) emitAudit(ev AuditEvent) {
	if p.cfg.OnAudit != nil {
		p.cfg.OnAudit(ev)
	}
}

func (p *Proxy) redactedTargetFor(reqPath string) string {
	stripped := applyStripPrefix(reqPath, p.cfg.StripPrefix)
	fullPath := joinURLPath(p.target.Path, stripped)
	u := &url.URL{
		Scheme: p.target.Scheme,
		Host:   p.target.Host,
		Path:   fullPath,
	}
	res := u.String()
	if p.cfg.AuthSecret != "" {
		res = strings.ReplaceAll(res, p.cfg.AuthSecret, "[REDACTED]")
	}
	return res
}

func stripHopByHop(h http.Header) {
	// Remove cabeçalhos listados no cabeçalho Connection.
	for _, connVal := range h.Values("Connection") {
		for _, field := range strings.Split(connVal, ",") {
			if trimmed := strings.TrimSpace(field); trimmed != "" {
				h.Del(trimmed)
			}
		}
	}
	for _, hdr := range hopByHopHeaders {
		h.Del(hdr)
	}
}

func applyStripPrefix(path, prefix string) string {
	if prefix == "" {
		return path
	}
	trimmed := strings.TrimPrefix(path, prefix)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") {
		return "/" + trimmed
	}
	return trimmed
}

func joinURLPath(basePath, reqPath string) string {
	baseSlash := strings.HasSuffix(basePath, "/")
	reqSlash := strings.HasPrefix(reqPath, "/")
	switch {
	case basePath == "":
		if reqPath == "" {
			return "/"
		}
		return reqPath
	case baseSlash && reqSlash:
		return basePath + reqPath[1:]
	case !baseSlash && !reqSlash:
		return basePath + "/" + reqPath
	default:
		return basePath + reqPath
	}
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (sr *statusRecorder) WriteHeader(code int) {
	if !sr.wroteHeader {
		sr.statusCode = code
		sr.wroteHeader = true
	}
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Write(b []byte) (int, error) {
	if !sr.wroteHeader {
		sr.wroteHeader = true
	}
	return sr.ResponseWriter.Write(b)
}

func (sr *statusRecorder) Flush() {
	if f, ok := sr.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
