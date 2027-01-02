package router_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/router"
)

func TestHTTPVerbsAndHandle(t *testing.T) {
	r := router.New()

	r.Get("/items", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusOK, map[string]string{"op": "get"})
	})
	r.Post("/items", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusCreated, map[string]string{"op": "post"})
	})
	r.Put("/items/{id}", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusOK, map[string]string{"op": "put", "id": router.Param(req, "id")})
	})
	r.Patch("/items/{id}", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusOK, map[string]string{"op": "patch", "id": router.Param(req, "id")})
	})
	r.Delete("/items/{id}", func(w http.ResponseWriter, req *http.Request) {
		router.NoContent(w)
	})
	r.Handle(http.MethodOptions, "/items", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))

	tests := []struct {
		method string
		path   string
		status int
		want   string
	}{
		{http.MethodGet, "/items", http.StatusOK, `"op":"get"`},
		{http.MethodPost, "/items", http.StatusCreated, `"op":"post"`},
		{http.MethodPut, "/items/42", http.StatusOK, `"id":"42"`},
		{http.MethodPatch, "/items/99", http.StatusOK, `"op":"patch"`},
		{http.MethodDelete, "/items/7", http.StatusNoContent, ""},
		{http.MethodOptions, "/items", http.StatusAccepted, ""},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != tc.status {
			t.Fatalf("%s %s: expected status %d, got %d", tc.method, tc.path, tc.status, rec.Code)
		}
		if tc.want != "" && !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s %s: expected body to contain %q, got %q", tc.method, tc.path, tc.want, rec.Body.String())
		}
	}
}

func TestNestedGroupsAndMiddlewareOrder(t *testing.T) {
	r := router.New()

	var order []string
	record := func(label string) router.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				order = append(order, label+":before")
				next.ServeHTTP(w, req)
				order = append(order, label+":after")
			})
		}
	}

	r.Use(record("global1"), record("global2"))

	r.Group("/api", func(api *router.Router) {
		api.Use(record("api-use"))
		api.Group("/v1", func(v1 *router.Router) {
			v1.Get("/ping", func(w http.ResponseWriter, req *http.Request) {
				order = append(order, "handler")
				w.WriteHeader(http.StatusOK)
			}, record("route"))
		}, record("v1"))
	}, record("api"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	want := []string{
		"global1:before",
		"global2:before",
		"api:before",
		"api-use:before",
		"v1:before",
		"route:before",
		"handler",
		"route:after",
		"v1:after",
		"api-use:after",
		"api:after",
		"global2:after",
		"global1:after",
	}
	if !slices.Equal(order, want) {
		t.Fatalf("middleware order mismatch:\ngot:  %v\nwant: %v", order, want)
	}
}

func TestResource(t *testing.T) {
	r := router.New()

	r.Resource("/invoices", router.ResourceController{
		Index: func(w http.ResponseWriter, req *http.Request) {
			_ = router.JSON(w, http.StatusOK, map[string]string{"action": "index"})
		},
		Create: func(w http.ResponseWriter, req *http.Request) {
			_ = router.JSON(w, http.StatusCreated, map[string]string{"action": "create"})
		},
		Show: func(w http.ResponseWriter, req *http.Request) {
			_ = router.JSON(w, http.StatusOK, map[string]string{"action": "show", "id": router.Param(req, "id")})
		},
		// Update, Patch e Delete propositalmente nil para validar omissão.
	})

	cases := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/invoices", http.StatusOK},
		{http.MethodPost, "/invoices", http.StatusCreated},
		{http.MethodGet, "/invoices/inv_123", http.StatusOK},
		{http.MethodPut, "/invoices/inv_123", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/invoices/inv_123", http.StatusMethodNotAllowed},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s %s: expected %d, got %d", tc.method, tc.path, tc.status, rec.Code)
		}
	}
}

func TestNamedRoutesURL(t *testing.T) {
	r := router.New()

	r.Group("/tenants/{tenant_id}", func(g *router.Router) {
		g.Get("/invoices/{id}", func(w http.ResponseWriter, req *http.Request) {
			w.WriteHeader(http.StatusOK)
		}).Name("invoices.show")
	})

	got, err := r.URL("invoices.show", "tenant_id", "acme corp", "id", "inv/42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "/tenants/acme%20corp/invoices/inv%2F42"
	if got != want {
		t.Fatalf("URL mismatch: got %q, want %q", got, want)
	}

	if _, err := r.URL("unknown.route"); !errors.Is(err, router.ErrRouteNotFound) {
		t.Fatalf("expected ErrRouteNotFound, got %v", err)
	}
	if _, err := r.URL("invoices.show", "tenant_id", "acme"); !errors.Is(err, router.ErrMissingParam) {
		t.Fatalf("expected ErrMissingParam, got %v", err)
	}
	if _, err := r.URL("invoices.show", "tenant_id"); !errors.Is(err, router.ErrInvalidParams) {
		t.Fatalf("expected ErrInvalidParams, got %v", err)
	}
}

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	t.Run("valid payload", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ana"}`))
		got, err := router.DecodeJSON[payload](req, 1024)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "ana" {
			t.Fatalf("expected ana, got %q", got.Name)
		}
	})

	t.Run("disallow unknown fields", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ana","extra":1}`))
		_, err := router.DecodeJSON[payload](req, 1024, router.DisallowUnknownFields())
		if err == nil {
			t.Fatal("expected error for unknown field, got nil")
		}
	})

	t.Run("max bytes exceeded", func(t *testing.T) {
		large := `{"name":"` + strings.Repeat("a", 200) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(large))
		_, err := router.DecodeJSON[payload](req, 32)
		if err == nil {
			t.Fatal("expected max bytes error, got nil")
		}
		var maxErr *http.MaxBytesError
		if !errors.As(err, &maxErr) {
			t.Fatalf("expected *http.MaxBytesError, got %T: %v", err, err)
		}
	})

	t.Run("nil request", func(t *testing.T) {
		_, err := router.DecodeJSON[payload](nil, 1024)
		if !errors.Is(err, router.ErrEmptyBody) {
			t.Fatalf("expected ErrEmptyBody, got %v", err)
		}
	})
}

func TestJSONErrorAndNoContent(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := router.Error(rec, http.StatusBadRequest, "invalid_input", "campo obrigatório"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}

	var resp router.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if resp.Error.Code != "invalid_input" || resp.Error.Message != "campo obrigatório" {
		t.Fatalf("unexpected error response: %+v", resp)
	}
}

func TestRecoverAndRequestID(t *testing.T) {
	r := router.New()
	r.Use(router.RequestID(""), router.Recover())

	r.Get("/boom", func(w http.ResponseWriter, req *http.Request) {
		panic("unexpected crash")
	})
	r.Get("/id", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusOK, map[string]string{
			"request_id": router.RequestIDFromContext(req.Context()),
		})
	})

	t.Run("recover catches panic", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/boom", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
		if rec.Header().Get("X-Request-ID") == "" {
			t.Fatal("expected generated X-Request-ID header")
		}
		var resp router.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if resp.Error.Code != "internal_error" {
			t.Fatalf("expected internal_error, got %q", resp.Error.Code)
		}
	})

	t.Run("request id preserves incoming header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/id", nil)
		req.Header.Set("X-Request-ID", "req_custom_123")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if got := rec.Header().Get("X-Request-ID"); got != "req_custom_123" {
			t.Fatalf("expected req_custom_123, got %q", got)
		}
		if !strings.Contains(rec.Body.String(), "req_custom_123") {
			t.Fatalf("expected context request_id in body, got %s", rec.Body.String())
		}
	})
}

func TestRoutesInspection(t *testing.T) {
	r := router.New()
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {}).Name("health")
	r.Post("/webhooks", func(w http.ResponseWriter, req *http.Request) {})

	list := r.Routes()
	if len(list) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(list))
	}
	if list[0].Method != http.MethodGet || list[0].Pattern != "/health" || list[0].Name != "health" {
		t.Fatalf("unexpected route[0]: %+v", list[0])
	}
	if list[1].Method != http.MethodPost || list[1].Pattern != "/webhooks" || list[1].Name != "" {
		t.Fatalf("unexpected route[1]: %+v", list[1])
	}

	// Mutação externa não deve afetar o estado interno.
	list[0].Name = "mutated"
	if r.Routes()[0].Name != "health" {
		t.Fatal("Routes() did not return a defensive copy")
	}
}

func TestConcurrencyRace(t *testing.T) {
	r := router.New()
	r.Use(router.RequestID("X-Trace-ID"), router.Recover())
	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusOK, map[string]string{
			"id":       router.Param(req, "id"),
			"trace_id": router.RequestIDFromContext(req.Context()),
		})
	}).Name("users.show")

	var wg sync.WaitGroup
	for i := range 32 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			urlPath, err := r.URL("users.show", "id", "u1")
			if err != nil {
				t.Errorf("URL error: %v", err)
				return
			}
			_ = r.Routes()
			req := httptest.NewRequest(http.MethodGet, urlPath, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("goroutine %d: expected 200, got %d", n, rec.Code)
			}
		}(i)
	}
	wg.Wait()
}
