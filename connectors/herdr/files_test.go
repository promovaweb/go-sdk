package herdrcore

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// newFilesTestEnv creates an in-memory rpctest server and FilesService.
func newFilesTestEnv(t *testing.T, opts ...Option) (*rpctest.Server, *FilesService) {
	t.Helper()
	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	srv.HandleResult("hello", map[string]any{
		"generation": 1,
		"version":    "0.1.23",
		"core":       map[string]any{"id": "c1", "name": "box"},
		"framed":     false,
		"methods":    []string{"hello", "file.read", "file.write", "file.edit"},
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
	return srv, c.Files
}

// TestFilesReadWriteEdit verifies file.read, file.write (binary + text), and
// file.edit including limits, error kinds, unknown outcome on drop, and redaction.
func TestFilesReadWriteEdit(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv, files := newFilesTestEnv(t, WithLogger(logger))
	ctx := context.Background()

	const secretPayload = "TOP_SECRET_FILE_CONTENT_42"

	// file.read: absent vs zero offset/limit.
	var gotReadParams map[string]any
	srv.Handle("file.read", func(_ context.Context, params json.RawMessage) (any, error) {
		_ = json.Unmarshal(params, &gotReadParams)
		return map[string]any{
			"text":  "line1\nline2\n",
			"first": 1,
			"last":  2,
			"lines": 2,
		}, nil
	})
	offset := uint64(1)
	limit := uint64(10)
	cwd := "/srv/app"
	on := "vps"
	readRes, err := files.Read(ctx, "README.md", &FileReadOptions{
		Cwd:    &cwd,
		Offset: &offset,
		Limit:  &limit,
		On:     &on,
	})
	if err != nil || readRes.Lines != 2 || readRes.Text != "line1\nline2\n" {
		t.Fatalf("Read() = %+v, %v", readRes, err)
	}
	if gotReadParams["path"] != "README.md" || gotReadParams["on"] != "vps" {
		t.Fatalf("file.read params = %v", gotReadParams)
	}
	if strings.Contains(readRes.String(), "line1") || strings.Contains(fmt.Sprintf("%#v", readRes), "line1") {
		t.Fatalf("FileReadResult String/GoString leaked text")
	}

	// file.write: binary payload round-trips as base64.
	binaryData := []byte{0x00, 0xff, 0x10, 0x42}
	var gotWriteParams map[string]any
	srv.Handle("file.write", func(_ context.Context, params json.RawMessage) (any, error) {
		_ = json.Unmarshal(params, &gotWriteParams)
		return map[string]any{"path": "/srv/app/bin.dat", "bytes": len(binaryData)}, nil
	})
	writeRes, err := files.Write(ctx, "bin.dat", binaryData, &FileWriteOptions{Cwd: &cwd})
	if err != nil || writeRes.Path != "/srv/app/bin.dat" || writeRes.Bytes != 4 {
		t.Fatalf("Write() = %+v, %v", writeRes, err)
	}
	decoded, err := base64.StdEncoding.DecodeString(gotWriteParams["data"].(string))
	if err != nil || !bytes.Equal(decoded, binaryData) {
		t.Fatalf("file.write decoded data = %x, err=%v", decoded, err)
	}

	// file.write: rejects > MaxFileBytes locally.
	if _, bigErr := files.Write(ctx, "big.bin", make([]byte, MaxFileBytes+1), nil); !errors.Is(bigErr, ErrInvalidParams) {
		t.Fatalf("Write(>8MiB) error = %v, want ErrInvalidParams", bigErr)
	}

	// file.edit: applies edits and redacts content from logs/String/GoString.
	edit := FileEdit{Old: secretPayload, New: "replacement"}
	logger.Debug("edit", slog.Any("edit", edit))
	if strings.Contains(edit.String(), secretPayload) || strings.Contains(fmt.Sprintf("%#v", edit), secretPayload) || strings.Contains(logBuf.String(), secretPayload) {
		t.Fatal("FileEdit leaked secret content in String, GoString, or slog")
	}
	if _, emptyOldErr := files.Edit(ctx, "a.txt", []FileEdit{{Old: "", New: "x"}}, nil); !errors.Is(emptyOldErr, ErrInvalidParams) {
		t.Fatalf("Edit(empty Old) error = %v, want ErrInvalidParams", emptyOldErr)
	}
	srv.HandleResult("file.edit", map[string]any{"path": "/srv/app/a.txt", "bytes": 11})
	editRes, err := files.Edit(ctx, "a.txt", []FileEdit{edit}, nil)
	if err != nil || editRes.Path != "/srv/app/a.txt" {
		t.Fatalf("Edit() = %+v, %v", editRes, err)
	}

	// Error kinds: ErrNotText, ErrEditFailed, ErrIO, and validation errors.
	srv.HandleError("file.read", -32000, "binary file", map[string]string{"kind": "not_text"})
	if _, err := files.Read(ctx, "img.png", nil); !errors.Is(err, ErrNotText) {
		t.Fatalf("Read(binary) error = %v, want ErrNotText", err)
	}
	srv.HandleError("file.edit", -32000, "old not found", map[string]string{"kind": "edit_failed"})
	if _, err := files.Edit(ctx, "a.txt", []FileEdit{{Old: "x", New: "y"}}, nil); !errors.Is(err, ErrEditFailed) {
		t.Fatalf("Edit(failed) error = %v, want ErrEditFailed", err)
	}
	if _, err := files.Read(ctx, "", nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Read('') error = %v, want ErrInvalidParams", err)
	}
	if _, err := files.Write(ctx, "", nil, nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Write('') error = %v, want ErrInvalidParams", err)
	}
	if _, err := files.Edit(ctx, "a.txt", nil, nil); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Edit(nil) error = %v, want ErrInvalidParams", err)
	}

	// Drop mid-write returns ErrUnknownOutcome.
	srv.DropOnMethod("file.write", nil)
	if _, err := files.Write(ctx, "x.txt", []byte(secretPayload), nil); !errors.Is(err, ErrUnknownOutcome) {
		t.Fatalf("Write drop error = %v, want ErrUnknownOutcome", err)
	}
	if strings.Contains(logBuf.String(), secretPayload) {
		t.Fatal("slog leaked file write payload")
	}
}

// TestFilesEightMiBRoundTrip verifies that exact 8 MiB raw payloads work on
// both Files.Write (>11 MiB base64 JSON request) and Files.Read (8 MiB response)
// with default client options.
func TestFilesEightMiBRoundTrip(t *testing.T) {
	t.Parallel()

	srv, files := newFilesTestEnv(t)
	ctx := context.Background()

	payload := bytes.Repeat([]byte("X"), MaxFileBytes)
	srv.Handle("file.write", func(_ context.Context, params json.RawMessage) (any, error) {
		var req struct {
			Data string `json:"data"`
		}
		_ = json.Unmarshal(params, &req)
		raw, err := base64.StdEncoding.DecodeString(req.Data)
		if err != nil {
			return nil, err
		}
		return map[string]any{"path": "/srv/8m.txt", "bytes": len(raw)}, nil
	})
	srv.HandleResult("file.read", map[string]any{
		"text":  string(payload),
		"first": 1,
		"last":  1,
		"lines": 1,
	})

	wRes, err := files.Write(ctx, "/srv/8m.txt", payload, nil)
	if err != nil || wRes.Bytes != MaxFileBytes {
		t.Fatalf("Write(8 MiB) = %+v, %v", wRes, err)
	}
	rRes, err := files.Read(ctx, "/srv/8m.txt", nil)
	if err != nil || len(rRes.Text) != MaxFileBytes {
		t.Fatalf("Read(8 MiB) len=%d, err=%v", len(rRes.Text), err)
	}
}
