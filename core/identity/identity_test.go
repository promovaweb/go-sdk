package identity

import (
	"context"
	"testing"
)

func TestAnonymous(t *testing.T) {
	actor := Anonymous()
	if actor.Type != TypeAnonymous {
		t.Fatalf("expected type %q, got %q", TypeAnonymous, actor.Type)
	}
	if actor.ID != "" {
		t.Fatalf("expected empty ID, got %q", actor.ID)
	}
	if actor.IsAuthenticated() {
		t.Fatal("anonymous actor must not be authenticated")
	}
}

func TestIsAuthenticated(t *testing.T) {
	tests := []struct {
		name  string
		actor Actor
		want  bool
	}{
		{
			name:  "zero value",
			actor: Actor{},
			want:  false,
		},
		{
			name:  "anonymous without id",
			actor: Anonymous(),
			want:  false,
		},
		{
			name:  "anonymous with id",
			actor: Actor{ID: "anon-1", Type: TypeAnonymous},
			want:  false,
		},
		{
			name:  "user without id",
			actor: Actor{Type: TypeUser},
			want:  false,
		},
		{
			name:  "id without type",
			actor: Actor{ID: "usr-1"},
			want:  false,
		},
		{
			name:  "authenticated user",
			actor: Actor{ID: "usr-1", Type: TypeUser},
			want:  true,
		},
		{
			name:  "authenticated service",
			actor: Actor{ID: "svc-1", Type: TypeService},
			want:  true,
		},
		{
			name:  "authenticated agent",
			actor: Actor{ID: "agt-1", Type: TypeAgent},
			want:  true,
		},
		{
			name:  "authenticated system",
			actor: Actor{ID: "sys-1", Type: TypeSystem},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.actor.IsAuthenticated(); got != tt.want {
				t.Fatalf("IsAuthenticated() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRolesAndScopes(t *testing.T) {
	actor := Actor{
		ID:     "usr-42",
		Type:   TypeUser,
		Roles:  []string{"admin", "editor"},
		Scopes: []string{"docs:read", "docs:write"},
	}

	if !actor.HasRole("admin") {
		t.Fatal("expected actor to have role admin")
	}
	if actor.HasRole("owner") {
		t.Fatal("did not expect actor to have role owner")
	}
	if actor.HasRole("") {
		t.Fatal("empty role must always return false")
	}

	if !actor.HasAnyRole("viewer", "editor") {
		t.Fatal("expected HasAnyRole to match editor")
	}
	if actor.HasAnyRole("viewer", "owner") {
		t.Fatal("did not expect HasAnyRole to match")
	}
	if actor.HasAnyRole() {
		t.Fatal("empty HasAnyRole must return false")
	}
	if actor.HasAnyRole("") {
		t.Fatal("HasAnyRole with empty string must return false")
	}

	if !actor.HasScope("docs:write") {
		t.Fatal("expected actor to have scope docs:write")
	}
	if actor.HasScope("docs:delete") {
		t.Fatal("did not expect actor to have scope docs:delete")
	}
	if actor.HasScope("") {
		t.Fatal("empty scope must always return false")
	}
}

func TestCloneDefensiveCopy(t *testing.T) {
	original := Actor{
		ID:       "usr-1",
		Type:     TypeUser,
		TenantID: "acme",
		Email:    "dev@acme.test",
		Name:     "Dev",
		Roles:    []string{"admin"},
		Scopes:   []string{"read"},
		Metadata: map[string]string{"region": "us-east-1"},
	}

	cloned := original.Clone()
	cloned.Roles[0] = "mutated"
	cloned.Scopes[0] = "mutated"
	cloned.Metadata["region"] = "eu-west-1"
	cloned.Metadata["extra"] = "value"

	if original.Roles[0] != "admin" {
		t.Fatalf("original Roles mutated: %v", original.Roles)
	}
	if original.Scopes[0] != "read" {
		t.Fatalf("original Scopes mutated: %v", original.Scopes)
	}
	if original.Metadata["region"] != "us-east-1" {
		t.Fatalf("original Metadata mutated: %v", original.Metadata)
	}
	if _, exists := original.Metadata["extra"]; exists {
		t.Fatalf("original Metadata received unexpected key: %v", original.Metadata)
	}

	empty := Actor{ID: "svc-1", Type: TypeService}.Clone()
	if empty.Roles != nil || empty.Scopes != nil || empty.Metadata != nil {
		t.Fatalf("expected nil collections to remain nil after Clone: %+v", empty)
	}
}

func TestContextPropagationAndImmutability(t *testing.T) {
	t.Run("missing actor", func(t *testing.T) {
		actor, ok := FromContext(context.Background())
		if ok {
			t.Fatal("expected ok=false for empty context")
		}
		if actor.Type != TypeAnonymous || actor.IsAuthenticated() {
			t.Fatalf("expected Anonymous actor, got %+v", actor)
		}
	})

	t.Run("nil context", func(t *testing.T) {
		var nilCtx context.Context
		actor, ok := FromContext(nilCtx)
		if ok {
			t.Fatal("expected ok=false for nil context")
		}
		if actor.Type != TypeAnonymous {
			t.Fatalf("expected Anonymous actor, got %+v", actor)
		}

		ctx := WithActor(nilCtx, Actor{ID: "agt-1", Type: TypeAgent})
		got, ok := FromContext(ctx)
		if !ok || got.ID != "agt-1" || got.Type != TypeAgent {
			t.Fatalf("unexpected actor from nil-derived context: %+v, ok=%v", got, ok)
		}
	})

	t.Run("defensive isolation on store and load", func(t *testing.T) {
		input := Actor{
			ID:       "usr-99",
			Type:     TypeUser,
			TenantID: "tenant-a",
			Roles:    []string{"member"},
			Scopes:   []string{"profile:read"},
			Metadata: map[string]string{"plan": "pro"},
		}

		ctx := WithActor(context.Background(), input)

		// Mutate input after storing.
		input.Roles[0] = "superadmin"
		input.Scopes[0] = "*"
		input.Metadata["plan"] = "enterprise"

		first, ok := FromContext(ctx)
		if !ok {
			t.Fatal("expected actor in context")
		}
		if first.Roles[0] != "member" || first.Scopes[0] != "profile:read" || first.Metadata["plan"] != "pro" {
			t.Fatalf("stored actor was mutated by caller: %+v", first)
		}

		// Mutate retrieved actor and verify subsequent reads remain clean.
		first.Roles[0] = "tampered"
		first.Metadata["plan"] = "tampered"

		second := MustFromContext(ctx)
		if second.Roles[0] != "member" || second.Metadata["plan"] != "pro" {
			t.Fatalf("stored actor was mutated by previous reader: %+v", second)
		}
	})
}

func TestMustFromContextPanicsWhenMissing(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected MustFromContext to panic on missing actor")
		}
	}()

	_ = MustFromContext(context.Background())
}
