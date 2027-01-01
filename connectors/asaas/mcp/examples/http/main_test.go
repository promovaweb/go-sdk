package main

import (
	"context"
	"testing"
)

// TestLoadConfigAndBuildHandler verifies HTTP OAuth 2.1 example wiring.
func TestLoadConfigAndBuildHandler(t *testing.T) {
	t.Setenv("MCP_ADMIN_USER", "operator")
	t.Setenv("MCP_ADMIN_PASS", "correct-horse-battery-staple-123")

	if _, err := loadConfig(func(string) string { return "" }); err == nil {
		t.Fatal("expected error when ASAAS_API_KEY is missing")
	}

	envMap := map[string]string{
		"ASAAS_API_KEY":     "$aact_hmlg_example_key_000000",
		"ASAAS_BASE_URL":    "http://127.0.0.1:9999/v3",
		"ASAAS_ALLOW_WRITE": "true",
	}
	cfg, err := loadConfig(func(k string) string { return envMap[k] })
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildHandler(context.Background(), cfg); err != nil {
		t.Fatalf("buildHandler: %v", err)
	}
}
