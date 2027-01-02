package mcptest_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// spyTB records Errorf calls without failing the outer Go test so contract
// helper failure branches can be verified deterministically.
type spyTB struct {
	// TB embeds testing.TB to satisfy the interface.
	testing.TB
	// errs collects formatted failure messages.
	errs []string
}

// Helper is a no-op stub for testing.TB.
func (*spyTB) Helper() {}

// Errorf records one formatted failure message.
func (s *spyTB) Errorf(format string, args ...any) {
	s.errs = append(s.errs, fmt.Sprintf(format, args...))
}

// TestMCPTestPreviewCoverageAndCatalogContract verifies both
// AssertPreviewCoversInputSchema and AssertCatalogContract across passing
// cases, named exemptions, and every failure mode.
func TestMCPTestPreviewCoverageAndCatalogContract(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	rec := &mcptest.RequestRecorder{}

	mod := sdkmcp.Module{
		Name: "demo",
		Tools: []sdkmcp.Tool{
			{
				Name:        "list_items",
				Description: "List items.",
				Group:       "items",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("List Items"),
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					rec.Record("GET", "/v1/items")
					return map[string]any{"items": []string{"a"}}, nil
				},
			},
			{
				Name:                "create_item",
				Description:         "Create item.",
				Group:               "items",
				Default:             true,
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				Annotations:         sdkmcp.WriteAnnotations("Create Item", false),
				InputSchema:         json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"},"name":{"type":"string"},"note":{"type":"string"}}}`),
				Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					name, _ := call.String("name")
					if name == "fail_preview" {
						return sdkmcp.Preview{}, errors.New("preview error")
					}
					note, _ := call.String("note")
					return sdkmcp.Preview{Summary: "Create " + name + " note=" + note}, nil
				},
				Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
					name, _ := call.String("name")
					if name == "handler_err" {
						return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "bad", "fix")
					}
					rec.Record("POST", "/v1/items")
					return map[string]any{"id": "1"}, nil
				},
			},
			{
				Name:        "exempt_write",
				Description: "Exempt write.",
				Group:       "items",
				Default:     true,
				Permission:  sdkmcp.PermissionWrite,
				Annotations: sdkmcp.WriteAnnotations("Exempt", false),
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					return map[string]any{"ok": true}, nil
				},
			},
		},
	}

	// 1. Passing preview coverage check.
	mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
		ExemptTools: map[string]string{"exempt_write": "no user-visible preview required"},
		Variants: map[string][]mcptest.PreviewVariant{
			"create_item": {
				{
					Arguments: map[string]any{"name": "Widget", "note": "Urgent"},
					Expect:    map[string]string{"name": "Widget", "note": "Urgent"},
				},
				{
					Name:           "without_note",
					Arguments:      map[string]any{"name": "Widget"},
					Expect:         map[string]string{"name": "Widget"},
					SkipProperties: map[string]string{"note": "optional in this variant"},
				},
			},
		},
	})

	// 2. Preview coverage failure branches via spyTB.
	badMod := sdkmcp.Module{
		Name: "bad",
		Tools: []sdkmcp.Tool{
			{Name: "exempt_no_reason", Description: "d", Permission: sdkmcp.PermissionWrite, Annotations: sdkmcp.WriteAnnotations("T", false)},
			{Name: "nil_preview", Description: "d", Permission: sdkmcp.PermissionWrite, Annotations: sdkmcp.WriteAnnotations("T", false)},
			{
				Name: "bad_schema", Description: "d", Permission: sdkmcp.PermissionWrite, Annotations: sdkmcp.WriteAnnotations("T", false),
				InputSchema: json.RawMessage(`{invalid`),
				Preview:     func(_ context.Context, _ sdkmcp.ToolCall) (sdkmcp.Preview, error) { return sdkmcp.Preview{}, nil },
			},
			{
				Name: "no_variants", Description: "d", Permission: sdkmcp.PermissionWrite, Annotations: sdkmcp.WriteAnnotations("T", false),
				Preview: func(_ context.Context, _ sdkmcp.ToolCall) (sdkmcp.Preview, error) { return sdkmcp.Preview{}, nil },
			},
			mod.Tools[1], // create_item
		},
	}
	spyPrev := &spyTB{TB: t}
	mcptest.AssertPreviewCoversInputSchema(ctx, spyPrev, badMod, mcptest.PreviewCoverageConfig{
		ExemptTools: map[string]string{"exempt_no_reason": "   "},
		Variants: map[string][]mcptest.PreviewVariant{
			"create_item": {
				{
					Name:           "missing_and_bad_skip",
					Arguments:      map[string]any{},
					Expect:         map[string]string{"name": "NOT_IN_PREVIEW"},
					SkipProperties: map[string]string{"note": ""},
				},
				{
					Name:      "missing_expect",
					Arguments: map[string]any{"name": "A", "note": "B"},
					Expect:    map[string]string{"name": "A"},
				},
				{
					Name:      "preview_error",
					Arguments: map[string]any{"name": "fail_preview", "note": "x"},
					Expect:    map[string]string{"name": "fail_preview", "note": "x"},
				},
				{
					Name:      "duplicate_expect_and_loose_title",
					Arguments: map[string]any{"name": "Widget", "note": "Urgent"},
					Expect:    map[string]string{"name": "Create", "note": "Create"},
				},
				{
					Name:               "static_expect_fails_mutation",
					Arguments:          map[string]any{"name": "alt_mutated_value", "note": "Urgent"},
					AlternateArguments: map[string]any{"note": "OtherNote"},
					Expect:             map[string]string{"name": "Create", "note": "Urgent"},
				},
			},
		},
	})
	if len(spyPrev.errs) < 10 {
		t.Fatalf("expected >= 10 preview errors, got %d: %v", len(spyPrev.errs), spyPrev.errs)
	}

	// Verify mutatePreviewArg handles all JSON argument types cleanly.
	typedMod := sdkmcp.Module{
		Name: "typed",
		Tools: []sdkmcp.Tool{{
			Name:        "all_types",
			Description: "All types.",
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("All", false),
			InputSchema: json.RawMessage(`{"type":"object","properties":{"d":{"type":"string"},"b":{"type":"boolean"},"i":{"type":"integer"},"i64":{"type":"integer"},"f":{"type":"number"},"jn":{"type":"number"},"jnf":{"type":"number"},"ss":{"type":"array"},"sa":{"type":"array"},"m":{"type":"object"}}}`),
			Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				return sdkmcp.Preview{
					Summary: fmt.Sprintf("d=%v b=%v i=%v i64=%v f=%v jn=%v jnf=%v ss=%v sa=%v m=%v",
						call.Arguments["d"], call.Arguments["b"], call.Arguments["i"], call.Arguments["i64"],
						call.Arguments["f"], call.Arguments["jn"], call.Arguments["jnf"], call.Arguments["ss"],
						call.Arguments["sa"], call.Arguments["m"]),
				}, nil
			},
			Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return nil, nil },
		}},
	}
	mcptest.AssertPreviewCoversInputSchema(ctx, t, typedMod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"all_types": {{
				Arguments: map[string]any{
					"d": "2027-02-15", "b": true, "i": 10, "i64": int64(20),
					"f": float64(30), "jn": json.Number("40"), "jnf": json.Number("12.5"),
					"ss": []string{"s1"}, "sa": []any{"a1"}, "m": map[string]any{"k": "v"},
				},
				Expect: map[string]string{
					"d": "2027-02-15", "b": "b=true", "i": "i=10", "i64": "i64=20",
					"f": "f=30", "jn": "jn=40", "jnf": "jnf=12.5",
					"ss": "s1", "sa": "a1", "m": "map[k:v]",
				},
			}},
		},
	})

	// 3. Passing catalog contract check.
	srv, err := sdkmcp.New(sdkmcp.WithModule(mod), sdkmcp.AllowWrite())
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered: []string{"Items.List", "Items.Create", "Items.Exempt", "Admin.Secret"},
		Catalog: []mcptest.CatalogEntry{
			{Operation: "Items.List", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.Create", Group: "items", Tool: "demo_create_item"},
			{Operation: "Items.Exempt", Group: "items", Tool: "demo_exempt_write"},
			{Operation: "Admin.Secret", ExcludedReason: "account administration excluded"},
		},
		ExemptOperations: map[string]string{
			"Items.Exempt": "no upstream HTTP call",
		},
		Probes: map[string]mcptest.RouteProbe{
			"Items.List":   {Arguments: map[string]any{}, Method: "GET", PathContains: "/v1/items"},
			"Items.Create": {Arguments: map[string]any{"name": "Box"}, Method: "POST", PathContains: "/v1/items", Confirmed: true},
		},
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})

	// 4. Catalog contract failure branches via spyTB.
	spyCat := &spyTB{TB: t}
	mcptest.AssertCatalogContract(ctx, spyCat, h, mcptest.CatalogConfig{
		Discovered: []string{"Items.List", "Items.Create", "Items.Missing", "Items.NoProbe", "Items.BadTool", "Items.ExemptEmpty", "Items.WrongRoute", "Items.ErrTool", "Items.BadConfirm"},
		Catalog: []mcptest.CatalogEntry{
			{Operation: ""},
			{Operation: "Items.List", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.List", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.ExcludedBad", Group: "items", Tool: "demo_list_items", ExcludedReason: "bad"},
			{Operation: "Items.ExposedBad"},
			{Operation: "Items.BadTool", Group: "items", Tool: "demo_nonexistent"},
			{Operation: "Items.NoProbe", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.ExemptEmpty", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.WrongRoute", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.ErrTool", Group: "items", Tool: "demo_create_item"},
			{Operation: "Items.BadConfirm", Group: "items", Tool: "demo_list_items"},
			{Operation: "Items.Create", Group: "items", Tool: "demo_create_item"},
		},
		ExemptOperations: map[string]string{
			"Items.ExemptEmpty": " ",
		},
		Probes: map[string]mcptest.RouteProbe{
			"Items.List":       {Arguments: map[string]any{}, Method: "GET", PathContains: "/v1/items"},
			"Items.WrongRoute": {Arguments: map[string]any{}, Method: "DELETE", PathContains: "/v1/other"},
			"Items.ErrTool":    {Arguments: map[string]any{"name": "handler_err"}, Method: "POST", PathContains: "/v1/items", Confirmed: true},
			"Items.BadConfirm": {Arguments: map[string]any{}, Method: "GET", PathContains: "/v1/items", Confirmed: true},
			"Items.Create":     {Arguments: map[string]any{"name": "Box"}, Method: "POST", PathContains: "/v1/items", Confirmed: true},
		},
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
	if len(spyCat.errs) < 10 {
		t.Fatalf("expected >= 10 catalog errors, got %d:\n%s", len(spyCat.errs), strings.Join(spyCat.errs, "\n"))
	}

	// Cancelled context during CallTool and confirmed CallTool hits transport error branches.
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	spyCancel := &spyTB{TB: t}
	// Use a tool that cancels ctx inside ResetRequests on the second ResetRequests call (before confirmed replay).
	confirmCtx, cancelConfirm := context.WithCancel(ctx)
	resetCalls := 0
	mcptest.AssertCatalogContract(confirmCtx, spyCancel, h, mcptest.CatalogConfig{
		Discovered: []string{"Items.Create"},
		Catalog: []mcptest.CatalogEntry{
			{Operation: "Items.Create", Group: "items", Tool: "demo_create_item"},
		},
		Probes: map[string]mcptest.RouteProbe{
			"Items.Create": {Arguments: map[string]any{"name": "Box"}, Method: "POST", PathContains: "/v1/items", Confirmed: true},
		},
		ResetRequests: func() {
			resetCalls++
			if resetCalls == 2 {
				cancelConfirm()
			}
		},
	})
	if len(spyCancel.errs) == 0 {
		t.Fatal("expected error when context cancelled before confirmed CallTool")
	}

	firstCtx, cancelFirst := context.WithCancel(ctx)
	spyFirst := &spyTB{TB: t}
	mcptest.AssertCatalogContract(firstCtx, spyFirst, h, mcptest.CatalogConfig{
		Discovered: []string{"Items.List"},
		Catalog: []mcptest.CatalogEntry{
			{Operation: "Items.List", Group: "items", Tool: "demo_list_items"},
		},
		Probes: map[string]mcptest.RouteProbe{
			"Items.List": {Arguments: map[string]any{}, Method: "GET", PathContains: "/v1/items"},
		},
		ResetRequests: func() { cancelFirst() },
	})
	if len(spyFirst.errs) == 0 {
		t.Fatal("expected error when context cancelled before first CallTool")
	}
	_ = canceledCtx

	// Closed harness triggers ListTools failure branch.
	_ = h.Close()
	spyClosed := &spyTB{TB: t}
	mcptest.AssertCatalogContract(ctx, spyClosed, h, mcptest.CatalogConfig{})
	if len(spyClosed.errs) == 0 {
		t.Fatal("expected error on closed harness")
	}
}
