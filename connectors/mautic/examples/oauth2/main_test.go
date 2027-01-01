package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestRun verifies the OAuth 2.0 example against the fake Mautic server.
func TestRun(t *testing.T) {
	srv := mautictest.NewServer()
	defer srv.Close()

	var buf bytes.Buffer
	if err := run(context.Background(), srv.URL(), "cid", mautic.NewSecret("csec"), &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(buf.String(), "contacts: 1") {
		t.Fatalf("output = %q, want contacts: 1", buf.String())
	}

	// Validation & API error paths.
	if err := run(context.Background(), "", "cid", mautic.NewSecret("csec"), &buf); err == nil {
		t.Fatal("expected error for empty baseURL")
	}
	if err := run(context.Background(), srv.URL()+"/api", "cid", mautic.NewSecret("csec"), &buf); err == nil {
		t.Fatal("expected error for invalid token endpoint")
	}
	if err := run(context.Background(), srv.URL(), "cid", mautic.NewSecret("csec"), &buf, mautic.WithTimeout(0)); err == nil {
		t.Fatal("expected error for invalid client option")
	}

	// main() success and failure paths.
	origOut, origErr, origExit := stdOut, errOut, exitFunc
	t.Cleanup(func() { stdOut, errOut, exitFunc = origOut, origErr, origExit })

	var outBuf, errBuf bytes.Buffer
	code := 0
	stdOut, errOut = &outBuf, &errBuf
	exitFunc = func(c int) { code = c }

	t.Setenv("MAUTIC_BASE_URL", srv.URL())
	t.Setenv("MAUTIC_CLIENT_ID", "cid")
	t.Setenv("MAUTIC_CLIENT_SECRET", "csec")
	main()
	if code != 0 || !strings.Contains(outBuf.String(), "contacts: 1") {
		t.Fatalf("main success: code=%d out=%q", code, outBuf.String())
	}

	t.Setenv("MAUTIC_BASE_URL", "")
	main()
	if code != 1 || errBuf.Len() == 0 {
		t.Fatalf("main failure: code=%d err=%q", code, errBuf.String())
	}
}
