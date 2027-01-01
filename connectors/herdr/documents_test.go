package herdrcore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// newDocsTestEnv creates an in-memory rpctest server and DocumentsService.
func newDocsTestEnv(t *testing.T, opts ...Option) (*rpctest.Server, *DocumentsService) {
	t.Helper()
	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	srv.HandleResult("hello", map[string]any{
		"generation": 1,
		"version":    "0.1.23",
		"core":       map[string]any{"id": "c1", "name": "box"},
		"framed":     false,
		"methods":    []string{"hello", "doc.get", "doc.set"},
		"features":   []string{},
	})
	allOpts := append([]Option{
		WithDialFunc(func(context.Context) (net.Conn, error) {
			return srv.ClientConn(), nil
		}),
	}, opts...)
	c, err := NewClient(allOpts...)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return srv, c.Documents
}

// TestDocumentsGetSetAndConflict verifies doc.get, doc.set, null deletion,
// optimistic concurrency conflict (*DocConflictError + ErrConflict), size limit,
// and redaction.
func TestDocumentsGetSetAndConflict(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv, docs := newDocsTestEnv(t, WithLogger(logger))
	ctx := context.Background()

	// Unwritten document returns null value with version 0.
	srv.HandleResult("doc.get", map[string]any{"value": nil, "version": 0})
	emptyRes, err := docs.Get(ctx, "state", nil)
	if err != nil || emptyRes.Version != 0 || emptyRes.Exists() {
		t.Fatalf("Get(unwritten) = %+v, %v", emptyRes, err)
	}
	var dst map[string]string
	if decErr := emptyRes.Decode(&dst); !errors.Is(decErr, ErrNotFound) {
		t.Fatalf("Decode(null) error = %v, want ErrNotFound", decErr)
	}

	// Set with version 0 succeeds and returns version 1.
	const secretVal = "SECRET_DOC_VALUE_999"
	var gotSet map[string]any
	srv.Handle("doc.set", func(_ context.Context, params json.RawMessage) (any, error) {
		_ = json.Unmarshal(params, &gotSet)
		return map[string]any{"version": 1}, nil
	})
	setRes, err := docs.Set(ctx, "state", map[string]string{"token": secretVal}, 0, nil)
	if err != nil || setRes.Version != 1 {
		t.Fatalf("Set() = %+v, %v", setRes, err)
	}
	if strings.Contains(logBuf.String(), secretVal) {
		t.Fatal("slog leaked document value")
	}

	// Get returns populated JSON document and redacts String/LogValue.
	srv.HandleResult("doc.get", map[string]any{"value": map[string]string{"token": secretVal}, "version": 1})
	gotRes, err := docs.Get(ctx, "state", nil)
	if err != nil || !gotRes.Exists() || gotRes.Version != 1 {
		t.Fatalf("Get(written) = %+v, %v", gotRes, err)
	}
	if decErr := gotRes.Decode(&dst); decErr != nil || dst["token"] != secretVal {
		t.Fatalf("Decode() = %v, %v", dst, decErr)
	}
	if strings.Contains(gotRes.String(), secretVal) || strings.Contains(fmt.Sprintf("%#v", gotRes), secretVal) {
		t.Fatalf("DocGetResult String/GoString leaked value")
	}

	// Delete with nil value sends JSON null.
	if _, setNilErr := docs.Set(ctx, "state", nil, 1, nil); setNilErr != nil {
		t.Fatalf("Set(nil) error = %v", setNilErr)
	}
	if gotSet["value"] != nil {
		t.Fatalf("Set(nil) sent value = %#v, want nil", gotSet["value"])
	}

	// Version conflict returns *DocConflictError matching ErrConflict and *CoreError.
	srv.HandleError("doc.set", -32000, "version mismatch", map[string]string{"kind": "conflict"})
	_, err = docs.Set(ctx, "state", map[string]string{"a": "b"}, 1, nil)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Set(conflict) error = %v, want ErrConflict", err)
	}
	var conflictErr *DocConflictError
	if !errors.As(err, &conflictErr) || conflictErr.Name != "state" || conflictErr.ExpectedVersion != 1 {
		t.Fatalf("DocConflictError = %+v", conflictErr)
	}
	var coreErr *CoreError
	if !errors.As(err, &coreErr) {
		t.Fatalf("errors.As(CoreError) = false for DocConflictError")
	}

	// Oversized document rejected locally.
	oversized := strings.Repeat("a", MaxDocumentBytes+1)
	if _, err := docs.Set(ctx, "state", oversized, 1, nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Set(>1MiB) error = %v, want ErrInvalidParams", err)
	}

	// Empty name validation.
	if _, err := docs.Get(ctx, "", nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Get('') error = %v, want ErrInvalidParams", err)
	}
	if _, err := docs.Set(ctx, "", "x", 0, nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Set('') error = %v, want ErrInvalidParams", err)
	}

	// Drop mid-set returns ErrUnknownOutcome.
	srv.DropOnMethod("doc.set", nil)
	if _, err := docs.Set(ctx, "state", "v", 2, nil); !errors.Is(err, ErrUnknownOutcome) {
		t.Fatalf("Set drop error = %v, want ErrUnknownOutcome", err)
	}
}
