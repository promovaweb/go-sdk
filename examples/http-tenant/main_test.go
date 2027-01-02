package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestHTTPTenantFailClosed(t *testing.T) {
	handler := newRouter()

	t.Run("rejects request without X-Tenant-ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		req.Header.Set("X-Actor-ID", "usr_123")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("rejects request with invalid X-Tenant-ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		req.Header.Set(tenant.DefaultHeader, "../invalid tenant!")
		req.Header.Set("X-Actor-ID", "usr_123")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("rejects anonymous actor even with valid tenant", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		req.Header.Set(tenant.DefaultHeader, "acme-corp")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("propagates validated tenant and identity.Actor", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		req.Header.Set(tenant.DefaultHeader, "acme-corp")
		req.Header.Set("X-Actor-ID", "usr_123")
		req.Header.Set("X-Actor-Email", "dev@acme.test")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var resp struct {
			TenantID string         `json:"tenant_id"`
			Actor    identity.Actor `json:"actor"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.TenantID != "acme-corp" {
			t.Errorf("tenant_id = %q, want %q", resp.TenantID, "acme-corp")
		}
		if resp.Actor.ID != "usr_123" || resp.Actor.TenantID != "acme-corp" || resp.Actor.Email != "dev@acme.test" {
			t.Errorf("unexpected actor: %+v", resp.Actor)
		}
	})
}
