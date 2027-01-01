package main

import (
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestLoadConfigAndBuildServer verifies STDIO example configuration and server wiring.
func TestLoadConfigAndBuildServer(t *testing.T) {
	t.Parallel()

	if _, err := loadConfig(func(string) string { return "" }); err == nil {
		t.Fatal("expected error when ASAAS_API_KEY is missing")
	}
	if _, err := loadConfig(func(k string) string {
		if k == "ASAAS_ENVIRONMENT" {
			return "invalid"
		}
		return "k"
	}); err == nil {
		t.Fatal("expected error on invalid environment")
	}

	envMap := map[string]string{
		"ASAAS_API_KEY":       "$aact_hmlg_example_key_000000",
		"ASAAS_BASE_URL":      "http://127.0.0.1:9999/v3",
		"ASAAS_ALLOW_WRITE":   "true",
		"ASAAS_ACCOUNT_ALIAS": "sandbox",
	}
	cfg, err := loadConfig(func(k string) string { return envMap[k] })
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.env != asaas.Sandbox || cfg.alias != "sandbox" || !cfg.allowWrite {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if _, err := buildServer(cfg); err != nil {
		t.Fatalf("buildServer: %v", err)
	}
}
