package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
)

// TestRunBasicExample verifies the basic example against orkesiotest.
func TestRunBasicExample(t *testing.T) {
	srv := orkesiotest.NewServer(t)
	t.Setenv("ORKESIO_BASE_URL", srv.URL())
	t.Setenv("ORKESIO_TOKEN", orkesiotest.DefaultToken)
	t.Setenv("ORKESIO_INBOX_ID", orkesiotest.DefaultInboxID)

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(buf.String(), "queued") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}
