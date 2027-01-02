package accounts_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
)

// fakeConfig is a minimal account configuration used in registry tests.
type fakeConfig struct {
	// Token is a test credential passed to the client builder.
	Token string
}

// fakeClient is a minimal constructed SDK client returned by the registry builder.
type fakeClient struct {
	// Token records the token used to build the client.
	Token string
	// Env records the environment passed to the builder.
	Env string
}

// TestAccountsRegistry verifies per-user isolation, optional and restricted
// environments, client construction inside Register, AccountLister support,
// HasEnvironment, Remove, and standardized ToolError codes.
func TestAccountsRegistry(t *testing.T) {
	t.Parallel()

	// Nil builder must be rejected.
	nilReg := accounts.NewRegistry[fakeConfig, *fakeClient](nil)
	if err := nilReg.Register("u1", accounts.Entry[fakeConfig]{Alias: "a"}); err == nil {
		t.Fatal("expected error for nil builder")
	}

	builder := func(entry accounts.Entry[fakeConfig]) (*fakeClient, error) {
		if entry.Config.Token == "" {
			return nil, errors.New("missing token")
		}
		return &fakeClient{Token: entry.Config.Token, Env: entry.Environment}, nil
	}

	reg := accounts.NewRegistry(
		builder,
		nil,
		accounts.WithServiceName("Asaas"),
		accounts.WithListToolName("asaas_list_accounts"),
		accounts.WithAllowedEnvironments("sandbox", "SANDBOX", "production"),
	)

	// Validation errors.
	if err := reg.Register("  ", accounts.Entry[fakeConfig]{Alias: "main", Environment: "sandbox", Config: fakeConfig{Token: "t"}}); err == nil {
		t.Fatal("expected error for empty subject")
	}
	if err := reg.Register("u1", accounts.Entry[fakeConfig]{Alias: "  ", Environment: "sandbox", Config: fakeConfig{Token: "t"}}); err == nil {
		t.Fatal("expected error for empty alias")
	}
	if err := reg.Register("u1", accounts.Entry[fakeConfig]{Alias: "main", Environment: "staging", Config: fakeConfig{Token: "t"}}); err == nil {
		t.Fatal("expected error for disallowed environment")
	}
	if err := reg.Register("u1", accounts.Entry[fakeConfig]{Alias: "main", Environment: "sandbox"}); err == nil {
		t.Fatal("expected builder error for missing token")
	}

	// Empty user resolves to account_not_configured.
	if _, err := reg.Resolve("u1", ""); err == nil || !strings.Contains(err.Error(), sdkmcp.CodeAccountNotConfigured) {
		t.Fatalf("expected account_not_configured, got %v", err)
	}
	if list := reg.List("u1"); len(list) != 0 {
		t.Fatalf("expected empty list, got %v", list)
	}
	if reg.HasEnvironment("production") {
		t.Fatal("expected HasEnvironment(production)=false")
	}

	// Register one account for u1 and one for u2.
	if err := reg.Register("u1", accounts.Entry[fakeConfig]{
		Alias:       "Main",
		Label:       "Sandbox Account",
		Environment: "Sandbox",
		Config:      fakeConfig{Token: "tok-1"},
	}); err != nil {
		t.Fatalf("Register u1/main: %v", err)
	}
	if err := reg.Register("u2", accounts.Entry[fakeConfig]{
		Alias:       "prod",
		Label:       "Production Account",
		Environment: "production",
		Config:      fakeConfig{Token: "tok-2"},
	}); err != nil {
		t.Fatalf("Register u2/prod: %v", err)
	}

	// Single account resolves automatically when alias is omitted.
	resolved, err := reg.Resolve("u1", "")
	if err != nil || resolved.Alias != "main" || resolved.Environment != "sandbox" || resolved.Client.Token != "tok-1" {
		t.Fatalf("Resolve u1 single = %+v, %v", resolved, err)
	}

	// User isolation: u1 cannot resolve u2's account.
	if _, rErr := reg.Resolve("u1", "prod"); rErr == nil || !strings.Contains(rErr.Error(), sdkmcp.CodeAccountNotFound) {
		t.Fatalf("expected account_not_found for cross-user access, got %v", rErr)
	}

	// HasEnvironment checks across subjects.
	if !reg.HasEnvironment("PRODUCTION") {
		t.Fatal("expected HasEnvironment(PRODUCTION)=true")
	}

	// Second account for u1 triggers ambiguity when alias is omitted.
	if regErr := reg.Register("u1", accounts.Entry[fakeConfig]{
		Alias:       "alpha",
		Environment: "sandbox",
		Config:      fakeConfig{Token: "tok-alpha"},
	}); regErr != nil {
		t.Fatalf("Register u1/alpha: %v", regErr)
	}
	if _, ambErr := reg.Resolve("u1", ""); ambErr == nil || !strings.Contains(ambErr.Error(), sdkmcp.CodeAccountRequired) {
		t.Fatalf("expected account_required for multiple accounts, got %v", ambErr)
	}
	if acc, alphaErr := reg.Resolve("u1", "ALPHA"); alphaErr != nil || acc.Client.Token != "tok-alpha" {
		t.Fatalf("Resolve u1/ALPHA = %+v, %v", acc, alphaErr)
	}

	// List and ListAccounts return sorted secret-free entries.
	summaries := reg.List("u1")
	if len(summaries) != 2 || summaries[0].Alias != "alpha" || summaries[1].Alias != "main" {
		t.Fatalf("unexpected summaries: %+v", summaries)
	}
	var lister sdkmcp.AccountLister = reg
	aliases, err := lister.ListAccounts(context.Background(), "u1")
	if err != nil || len(aliases) != 2 || aliases[0] != "alpha" || aliases[1] != "main" {
		t.Fatalf("ListAccounts = %v, %v", aliases, err)
	}

	// Remove deletes existing entries and returns false for unknown ones.
	if reg.Remove("u1", "unknown") {
		t.Fatal("expected Remove(unknown)=false")
	}
	if !reg.Remove("u1", "alpha") {
		t.Fatal("expected Remove(alpha)=true")
	}
	if !reg.Remove("u1", "main") {
		t.Fatal("expected Remove(main)=true")
	}
	if len(reg.List("u1")) != 0 {
		t.Fatal("expected empty list after removing all u1 accounts")
	}
}
