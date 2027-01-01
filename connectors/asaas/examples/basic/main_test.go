package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/connectors/asaas/asaastest"
)

// TestRun proves that the basic example creates a customer against the local
// fake server and writes its summary.
func TestRun(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	var out bytes.Buffer
	if err := run(context.Background(), client, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "Maria Silva") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

// TestRunFromEnv exercises client creation and API failure handling without
// mutating global state.
func TestRunFromEnv(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}

	var out bytes.Buffer
	err = runFromEnv(t.Context(), &out, func(_ ...asaas.Option) (*asaas.Client, error) {
		return client, nil
	})
	if err != nil {
		t.Fatalf("runFromEnv success: %v", err)
	}
	if !strings.Contains(out.String(), "Maria Silva") {
		t.Fatalf("unexpected output: %q", out.String())
	}

	// Client initialization error.
	initBoom := errors.New("missing api key")
	err = runFromEnv(t.Context(), &out, func(_ ...asaas.Option) (*asaas.Client, error) {
		return nil, initBoom
	})
	if !errors.Is(err, initBoom) {
		t.Fatalf("runFromEnv init err = %v, want %v", err, initBoom)
	}

	// Customer creation error.
	failSrv := asaastest.NewServer(t)
	failSrv.Handle("POST /v3/customers", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errors":[{"code":"invalid_object","description":"invalid customer"}]}`))
	}))
	failClient, err := failSrv.Client()
	if err != nil {
		t.Fatalf("fail Client: %v", err)
	}
	if err := run(t.Context(), failClient, &out); err == nil {
		t.Fatal("expected error from run, got nil")
	}
}
