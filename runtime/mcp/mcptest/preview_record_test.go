package mcptest

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestRecordUpdateAndAssertPreviews verifies recording real confirmation
// previews from a module, updating tools.pt.json, and asserting parity.
func TestRecordUpdateAndAssertPreviews(t *testing.T) {
	t.Parallel()

	mod := sdkmcp.Module{
		Name: "demo",
		Tools: []sdkmcp.Tool{
			{
				Name:        "list_items",
				Description: "List items",
				Permission:  sdkmcp.PermissionRead,
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
			{
				Name:                "create_item",
				Description:         "Create item",
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				InputSchema:         json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}}}`),
				Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					name, _ := call.String("name")
					return sdkmcp.Preview{Summary: "Criar item: " + name}, nil
				},
			},
			{
				Name:        "delete_item",
				Description: "Delete item",
				Permission:  sdkmcp.PermissionDelete,
				InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}}}`),
				Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					id, _ := call.String("id")
					return sdkmcp.Preview{Summary: "Remover item " + id + " na conta " + call.Account}, nil
				},
			},
		},
	}

	samples := map[string]PreviewSample{
		"demo_create_item": {
			Account:   "sandbox",
			Arguments: map[string]any{"name": "Plano Pro"},
		},
		"delete_item": {
			Account:   "sandbox",
			Identity:  auth.Identity{Subject: "u1", ClientID: "c1"},
			Arguments: map[string]any{"id": "itm_001"},
		},
	}

	previews, err := RecordPreviews(context.Background(), mod, samples, nil)
	if err != nil {
		t.Fatalf("RecordPreviews: %v", err)
	}
	if previews["demo_create_item"] != "Criar item: Plano Pro" {
		t.Fatalf("unexpected create preview: %q", previews["demo_create_item"])
	}
	if previews["demo_delete_item"] != "Remover item itm_001 na conta sandbox" {
		t.Fatalf("unexpected delete preview: %q", previews["demo_delete_item"])
	}

	// Prefix disabled resolves unprefixed tool names.
	noPrefix := false
	unprefixed, err := RecordPreviews(context.Background(), mod, map[string]PreviewSample{
		"create_item": {Arguments: map[string]any{"name": "A"}},
		"delete_item": {Account: "s", Arguments: map[string]any{"id": "1"}},
	}, &noPrefix)
	if err != nil || unprefixed["create_item"] != "Criar item: A" {
		t.Fatalf("RecordPreviews(noPrefix): %v %#v", err, unprefixed)
	}

	dir := t.TempDir()
	ptPath := filepath.Join(dir, "tools.pt.json")
	initial := `{"tools":{"demo_create_item":{"confirmation_example":"velho"},"demo_delete_item":{"confirmation_example":"velho"}}}`
	if err := os.WriteFile(ptPath, []byte(initial), 0o600); err != nil {
		t.Fatalf("write pt: %v", err)
	}

	if err := UpdateCatalogPreviews(ptPath, previews); err != nil {
		t.Fatalf("UpdateCatalogPreviews: %v", err)
	}
	AssertPreviewsMatch(t, ptPath, previews)
}

// TestRecordPreviewsErrors covers missing samples, preview errors, empty
// summaries, and catalog update/assert error paths.
func TestRecordPreviewsErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mod := sdkmcp.Module{
		Name: "demo",
		Tools: []sdkmcp.Tool{
			{
				Name:                "fail_tool",
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					if fail, _ := call.Bool("err"); fail {
						return sdkmcp.Preview{}, errors.New("boom")
					}
					return sdkmcp.Preview{Summary: "   "}, nil
				},
			},
		},
	}

	if _, err := RecordPreviews(ctx, mod, map[string]PreviewSample{}, nil); err == nil || !strings.Contains(err.Error(), "missing PreviewSample") {
		t.Fatalf("expected missing sample error, got %v", err)
	}
	if _, err := RecordPreviews(ctx, mod, map[string]PreviewSample{"demo_fail_tool": {Arguments: map[string]any{"err": true}}}, nil); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected preview error, got %v", err)
	}
	if _, err := RecordPreviews(ctx, mod, map[string]PreviewSample{"demo_fail_tool": {Arguments: map[string]any{}}}, nil); err == nil || !strings.Contains(err.Error(), "empty summary") {
		t.Fatalf("expected empty summary error, got %v", err)
	}

	dir := t.TempDir()
	if err := UpdateCatalogPreviews(filepath.Join(dir, "missing.json"), map[string]string{}); err == nil {
		t.Fatal("expected read error on missing catalog")
	}
	badJSON := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(badJSON, []byte("{"), 0o600)
	if err := UpdateCatalogPreviews(badJSON, map[string]string{}); err == nil {
		t.Fatal("expected parse error on bad json")
	}
	noTools := filepath.Join(dir, "notools.json")
	_ = os.WriteFile(noTools, []byte(`{}`), 0o600)
	if err := UpdateCatalogPreviews(noTools, map[string]string{"x": "y"}); err == nil {
		t.Fatal("expected missing tools object error")
	}
	missingEntry := filepath.Join(dir, "missing_entry.json")
	_ = os.WriteFile(missingEntry, []byte(`{"tools":{}}`), 0o600)
	if err := UpdateCatalogPreviews(missingEntry, map[string]string{"x": "y"}); err == nil {
		t.Fatal("expected missing tool entry error")
	}

	// AssertPreviewsMatch reports read, parse, and mismatch errors via testing.TB.Errorf.
	rec := &recordingTB{TB: t}
	AssertPreviewsMatch(rec, filepath.Join(dir, "missing.json"), map[string]string{"x": "y"})
	if !rec.failed {
		t.Fatal("expected AssertPreviewsMatch to report read error")
	}
	rec2 := &recordingTB{TB: t}
	AssertPreviewsMatch(rec2, badJSON, map[string]string{"x": "y"})
	if !rec2.failed {
		t.Fatal("expected AssertPreviewsMatch to report parse error")
	}
	rec3 := &recordingTB{TB: t}
	AssertPreviewsMatch(rec3, missingEntry, map[string]string{"x": "real preview"})
	if !rec3.failed {
		t.Fatal("expected AssertPreviewsMatch to report mismatch")
	}
	// UpdateCatalogPreviews write error on read-only file.
	roPath := filepath.Join(dir, "readonly.json")
	_ = os.WriteFile(roPath, []byte(`{"tools":{"x":{"confirmation_example":"a"}}}`), 0o400)
	if err := UpdateCatalogPreviews(roPath, map[string]string{"x": "b"}); err == nil {
		t.Fatal("expected write error on read-only catalog")
	}
}

// recordingTB captures Errorf calls without failing the parent test.
type recordingTB struct {
	// TB embeds the parent testing.TB implementation.
	testing.TB
	// failed records whether Errorf was called.
	failed bool
}

// Helper marks the caller as a test helper.
func (r *recordingTB) Helper() {}

// Errorf records a test failure without failing the parent test.
func (r *recordingTB) Errorf(_ string, _ ...any) {
	r.failed = true
}
