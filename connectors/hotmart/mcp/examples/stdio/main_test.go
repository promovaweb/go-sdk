package main

import (
	"bytes"
	"context"
	"testing"
)

// TestRunStdioExample verifies environment parsing and error handling without
// opening real network connections.
func TestRunStdioExample(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"HOTMART_ENVIRONMENT":  "sandbox",
		"HOTMART_ACCESS_TOKEN": "tok-test",
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stderr bytes.Buffer
	if err := run(ctx, func(k string) string { return env[k] }, &stderr); err == nil {
		t.Fatal("expected cancelled context error")
	}

	if err := run(ctx, func(string) string { return "invalid-env" }, &stderr); err == nil {
		t.Fatal("expected invalid environment error")
	}
}
