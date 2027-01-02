package proxy_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/proxy"
)

func TestValidateTargetURL_AntiSSRF(t *testing.T) {
	blocked := []string{
		"",
		"ftp://example.com/api",
		"file:///etc/passwd",
		"gopher://127.0.0.1:70/",
		"http://127.0.0.1:8080/api",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/internal",
		"http://172.16.0.5/internal",
		"http://192.168.1.10/admin",
		"http://[::1]:8080/api",
		"http://localhost:8080/api",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://100.64.0.1/cgnat",
		"http://0.0.0.0/",
	}

	for _, raw := range blocked {
		if err := proxy.ValidateTargetURL(raw, false); err == nil {
			t.Errorf("ValidateTargetURL(%q, false) deveria falhar, mas retornou nil", raw)
		}
	}

	// Host público válido deve passar.
	if err := proxy.ValidateTargetURL("https://api.example.com/v1", false); err != nil {
		t.Fatalf("ValidateTargetURL pública falhou: %v", err)
	}

	// Loopback e metadata devem ser aceitos apenas quando allowPrivate=true.
	if err := proxy.ValidateTargetURL("http://127.0.0.1:8080/api", true); err != nil {
		t.Fatalf("ValidateTargetURL(127.0.0.1, true) falhou: %v", err)
	}
	if err := proxy.ValidateTargetURL("http://169.254.169.254/latest", true); err != nil {
		t.Fatalf("ValidateTargetURL(169.254.169.254, true) falhou: %v", err)
	}

	// Esquema não-HTTP(S) continua bloqueado mesmo com allowPrivate=true.
	if err := proxy.ValidateTargetURL("file:///etc/passwd", true); !errors.Is(err, proxy.ErrInvalidTargetURL) {
		t.Fatalf("esperava ErrInvalidTargetURL para file://, obtido: %v", err)
	}
}

func TestNew_BlocksPrivateHostByDefault(t *testing.T) {
	_, err := proxy.New(proxy.Config{
		TargetURL: "http://127.0.0.1:9999",
	})
	if !errors.Is(err, proxy.ErrPrivateHostBlocked) {
		t.Fatalf("esperava ErrPrivateHostBlocked, obtido: %v", err)
	}

	_, err = proxy.New(proxy.Config{
		TargetURL: "http://169.254.169.254/latest/meta-data/",
	})
	if !errors.Is(err, proxy.ErrPrivateHostBlocked) {
		t.Fatalf("esperava ErrPrivateHostBlocked para metadata, obtido: %v", err)
	}
}

func TestProxy_ForwardingAndStripPrefix(t *testing.T) {
	var gotPath string
	var gotConnHeader string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotConnHeader = r.Header.Get("X-Custom-Hop")
		w.Header().Set("X-Upstream", "ok")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("proxied-body"))
	}))
	defer upstream.Close()

	p, err := proxy.New(proxy.Config{
		TargetURL:         upstream.URL,
		StripPrefix:       "/gateway/v1",
		AllowPrivateHosts: true,
	})
	if err != nil {
		t.Fatalf("proxy.New falhou: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/gateway/v1/orders/42", strings.NewReader(`{"id":42}`))
	req.Header.Set("Connection", "X-Custom-Hop")
	req.Header.Set("X-Custom-Hop", "should-be-stripped")
	rec := httptest.NewRecorder()

	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("esperava status 201, obtido %d", rec.Code)
	}
	if gotPath != "/orders/42" {
		t.Fatalf("esperava path /orders/42, obtido %q", gotPath)
	}
	if gotConnHeader != "" {
		t.Fatalf("esperava cabeçalho hop-by-hop removido, obtido %q", gotConnHeader)
	}
	if body := rec.Body.String(); body != "proxied-body" {
		t.Fatalf("corpo inesperado: %q", body)
	}
}

func TestProxy_AuthInjection(t *testing.T) {
	const secret = "super-secret-token-xyz"

	tests := []struct {
		name     string
		authType proxy.AuthType
		authName string
		check    func(t *testing.T, r *http.Request)
	}{
		{
			name:     "bearer",
			authType: proxy.AuthBearer,
			check: func(t *testing.T, r *http.Request) {
				if got := r.Header.Get("Authorization"); got != "Bearer "+secret {
					t.Errorf("Authorization esperado %q, obtido %q", "Bearer "+secret, got)
				}
			},
		},
		{
			name:     "header",
			authType: proxy.AuthHeader,
			authName: "X-API-Key",
			check: func(t *testing.T, r *http.Request) {
				if got := r.Header.Get("X-API-Key"); got != secret {
					t.Errorf("X-API-Key esperado %q, obtido %q", secret, got)
				}
			},
		},
		{
			name:     "query",
			authType: proxy.AuthQuery,
			authName: "api_key",
			check: func(t *testing.T, r *http.Request) {
				if got := r.URL.Query().Get("api_key"); got != secret {
					t.Errorf("query api_key esperado %q, obtido %q", secret, got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				tc.check(t, r)
				w.WriteHeader(http.StatusOK)
			}))
			defer upstream.Close()

			var audited proxy.AuditEvent
			p, err := proxy.New(proxy.Config{
				TargetURL:         upstream.URL,
				AuthType:          tc.authType,
				AuthName:          tc.authName,
				AuthSecret:        secret,
				AllowPrivateHosts: true,
				OnAudit: func(ev proxy.AuditEvent) {
					audited = ev
				},
			})
			if err != nil {
				t.Fatalf("proxy.New falhou: %v", err)
			}

			req := httptest.NewRequest(http.MethodGet, "/items?page=1", nil)
			rec := httptest.NewRecorder()
			p.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("esperava 200, obtido %d", rec.Code)
			}
			if strings.Contains(audited.RedactedTarget, secret) {
				t.Fatalf("segredo vazou em AuditEvent.RedactedTarget: %q", audited.RedactedTarget)
			}
			if audited.Method != http.MethodGet || audited.Path != "/items" || audited.StatusCode != http.StatusOK {
				t.Fatalf("evento de auditoria inesperado: %+v", audited)
			}
		})
	}
}

func TestProxy_AllowedMethods(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	var audited proxy.AuditEvent
	p, err := proxy.New(proxy.Config{
		TargetURL:         upstream.URL,
		AllowedMethods:    []string{http.MethodGet, http.MethodPost},
		AllowPrivateHosts: true,
		OnAudit: func(ev proxy.AuditEvent) {
			audited = ev
		},
	})
	if err != nil {
		t.Fatalf("proxy.New falhou: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/resource/1", nil)
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("esperava 405, obtido %d", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, POST" {
		t.Fatalf("cabeçalho Allow inesperado: %q", allow)
	}
	if audited.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("esperava StatusCode 405 na auditoria, obtido %d", audited.StatusCode)
	}
}

func TestProxy_ErrorDoesNotLeakSecret(t *testing.T) {
	const secret = "top-secret-query-key-999"

	// Cria servidor e fecha imediatamente para forçar erro de conexão no upstream.
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := upstream.URL
	upstream.Close()

	p, err := proxy.New(proxy.Config{
		TargetURL:         closedURL,
		AuthType:          proxy.AuthQuery,
		AuthName:          "key",
		AuthSecret:        secret,
		Timeout:           2 * time.Second,
		AllowPrivateHosts: true,
	})
	if err != nil {
		t.Fatalf("proxy.New falhou: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("esperava 502, obtido %d", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if strings.Contains(string(body), secret) {
		t.Fatalf("segredo vazou no corpo de erro: %q", string(body))
	}
}

func TestProxy_ConcurrencyRace(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer upstream.Close()

	var mu sync.Mutex
	var auditCount int

	p, err := proxy.New(proxy.Config{
		TargetURL:         upstream.URL,
		AuthType:          proxy.AuthBearer,
		AuthSecret:        "race-secret-123",
		AllowedMethods:    []string{http.MethodGet},
		AllowPrivateHosts: true,
		OnAudit: func(ev proxy.AuditEvent) {
			mu.Lock()
			auditCount++
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("proxy.New falhou: %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(id int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/ping", nil)
			rec := httptest.NewRecorder()
			p.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("worker %d: esperava 200, obtido %d", id, rec.Code)
			}
		}(i)
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	if auditCount != workers {
		t.Fatalf("esperava %d eventos de auditoria, obtido %d", workers, auditCount)
	}
}
