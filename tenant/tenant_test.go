package tenant

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "simple", id: "acme", wantErr: nil},
		{name: "with dash underscore dot", id: "acme_prod-01.us", wantErr: nil},
		{name: "alphanumeric mixed case", id: "Tenant123ABC", wantErr: nil},
		{name: "max length 128", id: strings.Repeat("a", MaxIDLength), wantErr: nil},
		{name: "empty", id: "", wantErr: ErrMissingTenant},
		{name: "exceeds max length", id: strings.Repeat("a", MaxIDLength+1), wantErr: ErrInvalidTenant},
		{name: "contains space", id: "acme prod", wantErr: ErrInvalidTenant},
		{name: "leading space", id: " acme", wantErr: ErrInvalidTenant},
		{name: "trailing space", id: "acme ", wantErr: ErrInvalidTenant},
		{name: "single dot", id: ".", wantErr: ErrInvalidTenant},
		{name: "double dot", id: "..", wantErr: ErrInvalidTenant},
		{name: "embedded path traversal", id: "acme..prod", wantErr: ErrInvalidTenant},
		{name: "forward slash", id: "acme/prod", wantErr: ErrInvalidTenant},
		{name: "backslash", id: `acme\prod`, wantErr: ErrInvalidTenant},
		{name: "special chars", id: "acme@prod", wantErr: ErrInvalidTenant},
		{name: "newline", id: "acme\nprod", wantErr: ErrInvalidTenant},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.id)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Validate(%q) unexpected error: %v", tt.id, err)
				}
				if err := ID(tt.id).Validate(); err != nil {
					t.Fatalf("ID(%q).Validate() unexpected error: %v", tt.id, err)
				}
				if ID(tt.id).String() != tt.id {
					t.Fatalf("ID.String() = %q, want %q", ID(tt.id).String(), tt.id)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate(%q) error = %v, want %v", tt.id, err, tt.wantErr)
			}
		})
	}
}

func TestContextFailClosed(t *testing.T) {
	t.Run("missing tenant in empty context", func(t *testing.T) {
		if id, ok := FromContext(context.Background()); ok || id != "" {
			t.Fatalf("expected missing tenant, got %q (ok=%v)", id, ok)
		}
		if _, err := Require(context.Background()); !errors.Is(err, ErrMissingTenant) {
			t.Fatalf("expected ErrMissingTenant, got %v", err)
		}
	})

	t.Run("nil context", func(t *testing.T) {
		var nilCtx context.Context
		if id, ok := FromContext(nilCtx); ok || id != "" {
			t.Fatalf("expected missing tenant on nil ctx, got %q (ok=%v)", id, ok)
		}
		if _, err := Require(nilCtx); !errors.Is(err, ErrMissingTenant) {
			t.Fatalf("expected ErrMissingTenant on nil ctx, got %v", err)
		}

		ctx, err := WithTenant(nilCtx, "acme-1")
		if err != nil {
			t.Fatalf("WithTenant(nil, valid) failed: %v", err)
		}
		got, err := Require(ctx)
		if err != nil || got != "acme-1" {
			t.Fatalf("Require() = (%q, %v), want (acme-1, nil)", got, err)
		}
	})

	t.Run("invalid tenant rejected", func(t *testing.T) {
		ctx, err := WithTenant(context.Background(), "../etc/passwd")
		if !errors.Is(err, ErrInvalidTenant) {
			t.Fatalf("expected ErrInvalidTenant, got %v", err)
		}
		if ctx != nil {
			t.Fatalf("expected nil context on validation error, got %v", ctx)
		}
	})

	t.Run("valid tenant roundtrip", func(t *testing.T) {
		ctx := MustWithTenant(context.Background(), "tenant_01")
		id, ok := FromContext(ctx)
		if !ok || id != "tenant_01" {
			t.Fatalf("FromContext() = (%q, %v), want (tenant_01, true)", id, ok)
		}
		reqID, err := Require(ctx)
		if err != nil || reqID != "tenant_01" {
			t.Fatalf("Require() = (%q, %v), want (tenant_01, nil)", reqID, err)
		}
	})
}

func TestMustWithTenantPanicsOnInvalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected MustWithTenant to panic on invalid tenant")
		}
	}()

	_ = MustWithTenant(context.Background(), "bad tenant")
}
