package tenant

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeaderExtractor(t *testing.T) {
	ext := HeaderExtractor("")

	t.Run("missing header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		_, err := ext(req)
		if !errors.Is(err, ErrMissingTenant) {
			t.Fatalf("expected ErrMissingTenant, got %v", err)
		}
	})

	t.Run("valid default header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		req.Header.Set(DefaultHeader, "acme-prod")
		id, err := ext(req)
		if err != nil || id != "acme-prod" {
			t.Fatalf("got (%q, %v), want (acme-prod, nil)", id, err)
		}
	})

	t.Run("invalid header value", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		req.Header.Set(DefaultHeader, "../secret")
		_, err := ext(req)
		if !errors.Is(err, ErrInvalidTenant) {
			t.Fatalf("expected ErrInvalidTenant, got %v", err)
		}
	})

	t.Run("custom header", func(t *testing.T) {
		custom := HeaderExtractor("X-Org-ID")
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		req.Header.Set("X-Org-ID", "org_42")
		id, err := custom(req)
		if err != nil || id != "org_42" {
			t.Fatalf("got (%q, %v), want (org_42, nil)", id, err)
		}
	})
}

func TestSubdomainExtractor(t *testing.T) {
	ext := SubdomainExtractor("app.example.com")

	tests := []struct {
		name    string
		host    string
		wantID  string
		wantErr error
	}{
		{name: "simple subdomain", host: "acme.app.example.com", wantID: "acme"},
		{name: "subdomain with port", host: "acme.app.example.com:8443", wantID: "acme"},
		{name: "uppercase host normalized", host: "ACME.APP.EXAMPLE.COM", wantID: "acme"},
		{name: "trailing dot host", host: "acme.app.example.com.", wantID: "acme"},
		{name: "apex domain without subdomain", host: "app.example.com", wantErr: ErrMissingTenant},
		{name: "different domain", host: "acme.other.com", wantErr: ErrMissingTenant},
		{name: "invalid subdomain chars", host: "bad host.app.example.com", wantErr: ErrInvalidTenant},
		{name: "path traversal subdomain", host: "a..b.app.example.com", wantErr: ErrInvalidTenant},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
			req.Host = tt.host
			id, err := ext(req)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got err=%v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil || id != tt.wantID {
				t.Fatalf("got (%q, %v), want (%q, nil)", id, err, tt.wantID)
			}
		})
	}
}

func TestChainExtractor(t *testing.T) {
	chain := ChainExtractor(
		HeaderExtractor(""),
		SubdomainExtractor("example.com"),
	)

	t.Run("prefers first extractor", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://sub.example.com/", nil)
		req.Header.Set(DefaultHeader, "from-header")
		id, err := chain(req)
		if err != nil || id != "from-header" {
			t.Fatalf("got (%q, %v), want (from-header, nil)", id, err)
		}
	})

	t.Run("falls back on missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://from-sub.example.com/", nil)
		id, err := chain(req)
		if err != nil || id != "from-sub" {
			t.Fatalf("got (%q, %v), want (from-sub, nil)", id, err)
		}
	})

	t.Run("fails closed on invalid without falling back", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://valid-sub.example.com/", nil)
		req.Header.Set(DefaultHeader, "bad/tenant")
		_, err := chain(req)
		if !errors.Is(err, ErrInvalidTenant) {
			t.Fatalf("expected ErrInvalidTenant, got %v", err)
		}
	})

	t.Run("all missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		_, err := chain(req)
		if !errors.Is(err, ErrMissingTenant) {
			t.Fatalf("expected ErrMissingTenant, got %v", err)
		}
	})
}

func TestMiddleware(t *testing.T) {
	t.Run("valid request injects tenant into context", func(t *testing.T) {
		called := false
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			id, err := Require(r.Context())
			if err != nil || id != "acme" {
				t.Errorf("unexpected tenant in handler: %q, %v", id, err)
			}
			w.WriteHeader(http.StatusOK)
		})

		handler := Middleware(HeaderExtractor(""))(next)
		req := httptest.NewRequest(http.MethodGet, "http://example.com/api", nil)
		req.Header.Set(DefaultHeader, "acme")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if !called {
			t.Fatal("expected next handler to be called")
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("missing tenant fails closed with 400", func(t *testing.T) {
		called := false
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
		})

		handler := Middleware(HeaderExtractor(""))(next)
		req := httptest.NewRequest(http.MethodGet, "http://example.com/api", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if called {
			t.Fatal("next handler must not be called when tenant is missing")
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("invalid tenant fails closed with 400", func(t *testing.T) {
		called := false
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
		})

		handler := Middleware(HeaderExtractor(""))(next)
		req := httptest.NewRequest(http.MethodGet, "http://example.com/api", nil)
		req.Header.Set(DefaultHeader, "../escape")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if called {
			t.Fatal("next handler must not be called when tenant is invalid")
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("nil extractor fails closed", func(t *testing.T) {
		handler := Middleware(nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("next handler must not be called")
		}))
		req := httptest.NewRequest(http.MethodGet, "http://example.com/api", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("custom error handler", func(t *testing.T) {
		var capturedErr error
		handler := Middleware(
			HeaderExtractor(""),
			WithErrorHandler(func(w http.ResponseWriter, _ *http.Request, err error) {
				capturedErr = err
				w.WriteHeader(http.StatusUnauthorized)
			}),
		)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("next handler must not be called")
		}))

		req := httptest.NewRequest(http.MethodGet, "http://example.com/api", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
		if !errors.Is(capturedErr, ErrMissingTenant) {
			t.Fatalf("expected ErrMissingTenant, got %v", capturedErr)
		}
	})
}
