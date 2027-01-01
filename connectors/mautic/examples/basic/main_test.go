package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// TestRun verifies the basic example against the fake Mautic server.
func TestRun(t *testing.T) {
	srv := mautictest.NewServer()
	defer srv.Close()

	t.Setenv("MAUTIC_BASE_URL", srv.URL())
	t.Setenv("MAUTIC_USERNAME", "mautic-user")
	t.Setenv("MAUTIC_PASSWORD", "mautic-pass")

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(buf.String(), "admin") {
		t.Fatalf("output = %q, want admin", buf.String())
	}

	// API error path.
	srv.FailNext(500)
	if err := run(context.Background(), &buf); err == nil {
		t.Fatal("expected API error")
	}

	// main() success and failure paths.
	origOut, origErr, origExit := stdOut, errOut, exitFunc
	t.Cleanup(func() { stdOut, errOut, exitFunc = origOut, origErr, origExit })

	var outBuf, errBuf bytes.Buffer
	code := 0
	stdOut, errOut = &outBuf, &errBuf
	exitFunc = func(c int) { code = c }
	main()
	if code != 0 || !strings.Contains(outBuf.String(), "admin") {
		t.Fatalf("main success: code=%d out=%q", code, outBuf.String())
	}

	t.Setenv("MAUTIC_BASE_URL", "")
	main()
	if code != 1 || errBuf.Len() == 0 {
		t.Fatalf("main failure: code=%d err=%q", code, errBuf.String())
	}
}
