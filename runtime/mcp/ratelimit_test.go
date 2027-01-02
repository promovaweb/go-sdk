package sdkmcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// failingUserStore wraps auth.Store and fails GetUser with an unexpected error.
type failingUserStore struct {
	// Store embeds auth.Store for non-overridden methods.
	auth.Store
}

// GetUser always returns a simulated backend error.
func (*failingUserStore) GetUser(_ context.Context, _ string) (auth.UserRecord, error) {
	return auth.UserRecord{}, errors.New("db unavailable")
}

// TestIsolatedGroups verifies that groups listed in Module.IsolatedGroups are
// never enabled by WithAllGroups or Module.AllGroups, can only be enabled by
// explicit group name, and reject Default=true or unknown group names.
func TestIsolatedGroups(t *testing.T) {
	t.Parallel()

	noop := func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return map[string]any{"ok": true}, nil }
	baseModule := sdkmcp.Module{
		Name:           "fin",
		IsolatedGroups: []string{"money_out", "integrations"},
		Tools: []sdkmcp.Tool{
			{Name: "balance", Description: "Get balance", Group: "core", Default: true, Permission: sdkmcp.PermissionRead, Annotations: sdkmcp.ReadOnlyAnnotations("Balance"), Handler: noop},
			{Name: "list_charges", Description: "List charges", Group: "charges", Permission: sdkmcp.PermissionRead, Annotations: sdkmcp.ReadOnlyAnnotations("Charges"), Handler: noop},
			{Name: "transfer", Description: "Send transfer", Group: "money_out", Permission: sdkmcp.PermissionWrite, Annotations: sdkmcp.WriteAnnotations("Transfer", false), Handler: noop},
			{Name: "webhook", Description: "Configure webhook", Group: "integrations", Permission: sdkmcp.PermissionWrite, Annotations: sdkmcp.WriteAnnotations("Webhook", false), Handler: noop},
		},
	}

	badMod := baseModule
	badMod.IsolatedGroups = []string{"nonexistent"}
	if _, err := sdkmcp.New(sdkmcp.WithModule(badMod)); err == nil {
		t.Fatal("expected error for unknown IsolatedGroups entry")
	}

	badDefault := baseModule
	badDefault.Tools = append([]sdkmcp.Tool(nil), baseModule.Tools...)
	badDefault.Tools[2].Default = true
	if _, err := sdkmcp.New(sdkmcp.WithModule(badDefault)); err == nil {
		t.Fatal("expected error for Default=true tool inside IsolatedGroups")
	}

	srvAll, err := sdkmcp.New(sdkmcp.WithModule(baseModule), sdkmcp.AllowWrite(), sdkmcp.WithAllGroups())
	if err != nil {
		t.Fatalf("New(WithAllGroups): %v", err)
	}
	gotAll := srvAll.RegisteredTools()
	if len(gotAll) != 2 || gotAll[0] != "fin_balance" || gotAll[1] != "fin_list_charges" {
		t.Fatalf("WithAllGroups exposed unexpected tools: %v", gotAll)
	}

	modAll := baseModule
	modAll.AllGroups = true
	srvModAll, err := sdkmcp.New(sdkmcp.WithModule(modAll), sdkmcp.AllowWrite())
	if err != nil {
		t.Fatalf("New(Module.AllGroups): %v", err)
	}
	if len(srvModAll.RegisteredTools()) != 2 {
		t.Fatalf("Module.AllGroups exposed unexpected tools: %v", srvModAll.RegisteredTools())
	}

	srvExplicit, err := sdkmcp.New(
		sdkmcp.WithModule(baseModule),
		sdkmcp.AllowWrite(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups("money_out"),
	)
	if err != nil {
		t.Fatalf("New(WithGroups money_out): %v", err)
	}
	gotExplicit := srvExplicit.RegisteredTools()
	if len(gotExplicit) != 3 || gotExplicit[2] != "fin_transfer" {
		t.Fatalf("expected fin_transfer enabled explicitly, got %v", gotExplicit)
	}
}

// TestShouldConfirmBulkWriteRateLimitAndEnsureUser verifies conditional
// ShouldConfirm, BulkWrite permissions/scopes, ToolRateLimit with CostFunc,
// and oauth.EnsureUser.
func TestShouldConfirmBulkWriteRateLimitAndEnsureUser(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	noop := func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return map[string]any{"ok": true}, nil }
	if _, err := sdkmcp.New(sdkmcp.WithModule(sdkmcp.Module{
		Name: "m",
		Tools: []sdkmcp.Tool{{
			Name: "bad_bw", Description: "bad", Default: true,
			Permission: sdkmcp.PermissionRead, BulkWrite: true,
			Annotations: sdkmcp.ReadOnlyAnnotations("Bad"), Handler: noop,
		}},
	})); err == nil {
		t.Fatal("expected error when BulkWrite uses PermissionRead")
	}
	if _, err := sdkmcp.New(sdkmcp.WithModule(sdkmcp.Module{
		Name: "m",
		Tools: []sdkmcp.Tool{{
			Name: "bad_rl_units", Description: "bad", Default: true,
			Permission: sdkmcp.PermissionRead, Annotations: sdkmcp.ReadOnlyAnnotations("Bad"),
			RateLimit: &sdkmcp.ToolRateLimit{MaxUnits: 0, Window: time.Minute}, Handler: noop,
		}},
	})); err == nil {
		t.Fatal("expected error when RateLimit.MaxUnits <= 0")
	}
	if _, err := sdkmcp.New(sdkmcp.WithModule(sdkmcp.Module{
		Name: "m",
		Tools: []sdkmcp.Tool{{
			Name: "bad_rl_win", Description: "bad", Default: true,
			Permission: sdkmcp.PermissionRead, Annotations: sdkmcp.ReadOnlyAnnotations("Bad"),
			RateLimit: &sdkmcp.ToolRateLimit{MaxUnits: 5, Window: 0}, Handler: noop,
		}},
	})); err == nil {
		t.Fatal("expected error when RateLimit.Window <= 0")
	}

	mod := sdkmcp.Module{
		Name: "msg",
		Tools: []sdkmcp.Tool{
			{
				Name:        "send",
				Description: "Send message with conditional confirmation.",
				Default:     true,
				Permission:  sdkmcp.PermissionWrite,
				Annotations: sdkmcp.WriteAnnotations("Send", false),
				InputSchema: json.RawMessage(`{"type":"object","properties":{"mode":{"type":"string"}}}`),
				ShouldConfirm: func(_ context.Context, call sdkmcp.ToolCall) (bool, error) {
					mode, _ := call.String("mode")
					switch mode {
					case "panic":
						panic("boom")
					case "err":
						return false, errors.New("should-confirm-err")
					case "confirm":
						return true, nil
					default:
						return false, nil
					}
				},
				Handler: noop,
			},
			{
				Name:        "campaign",
				Description: "Send bulk campaign.",
				Default:     true,
				Permission:  sdkmcp.PermissionWrite,
				BulkWrite:   true,
				Annotations: sdkmcp.WriteAnnotations("Campaign", false),
				Handler:     noop,
			},
			{
				Name:        "check",
				Description: "Check numbers with weighted rate limit.",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("Check"),
				InputSchema: json.RawMessage(`{"type":"object","properties":{"count":{"type":"integer"}}}`),
				RateLimit: &sdkmcp.ToolRateLimit{
					MaxUnits: 5,
					Window:   time.Hour,
					KeyFunc:  func(call sdkmcp.ToolCall) string { return call.Identity.Subject + ":custom" },
					CostFunc: func(call sdkmcp.ToolCall) int { n, _ := call.Int("count"); return n },
				},
				Handler: noop,
			},
			{
				Name:        "check_default",
				Description: "Check with default key and cost.",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("Check Default"),
				RateLimit: &sdkmcp.ToolRateLimit{
					MaxUnits: 1,
					Window:   time.Minute,
				},
				Handler: noop,
			},
		},
	}

	srvNoBW, err := sdkmcp.New(sdkmcp.WithModule(mod), sdkmcp.AllowWrite(), sdkmcp.WithClock(clock))
	if err != nil {
		t.Fatalf("New(no bw): %v", err)
	}
	hNoBW, err := mcptest.NewHarness(ctx, srvNoBW)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = hNoBW.Close() }()

	if listedNoBW, listErr := hNoBW.ListTools(ctx); listErr != nil || len(listedNoBW) != 3 {
		t.Fatalf("expected 3 tools without AllowBulkWrite, got %d, err=%v", len(listedNoBW), listErr)
	}

	resBW, err := hNoBW.CallTool(ctx, "msg_campaign", map[string]any{})
	if err != nil || !resBW.IsError {
		t.Fatalf("expected bulk_write_disabled error, got res=%+v err=%v", resBW, err)
	}
	var errBody map[string]any
	if decErr := mcptest.DecodeJSONResult(resBW, &errBody); decErr != nil || errBody["code"] != sdkmcp.CodeBulkWriteDisabled {
		t.Fatalf("expected code %q, got %v", sdkmcp.CodeBulkWriteDisabled, errBody)
	}

	srv, err := sdkmcp.New(sdkmcp.WithModule(mod), sdkmcp.AllowWrite(), sdkmcp.AllowBulkWrite(), sdkmcp.WithClock(clock))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	if resDirect, dErr := h.CallTool(ctx, "msg_send", map[string]any{"mode": "direct"}); dErr != nil || resDirect.IsError {
		t.Fatalf("direct send failed: %+v %v", resDirect, dErr)
	}
	resConfirm, err := h.CallTool(ctx, "msg_send", map[string]any{"mode": "confirm"})
	if err != nil || resConfirm.IsError {
		t.Fatalf("confirm send failed: %+v %v", resConfirm, err)
	}
	var prevMap map[string]any
	if decErr := mcptest.DecodeJSONResult(resConfirm, &prevMap); decErr != nil || prevMap["status"] != "confirmation_required" {
		t.Fatalf("expected confirmation_required, got %v", prevMap)
	}
	if resErr, _ := h.CallTool(ctx, "msg_send", map[string]any{"mode": "err"}); !resErr.IsError {
		t.Fatal("expected error from ShouldConfirm error")
	}
	if resPanic, _ := h.CallTool(ctx, "msg_send", map[string]any{"mode": "panic"}); !resPanic.IsError {
		t.Fatal("expected error from ShouldConfirm panic")
	}

	if resCamp, cErr := h.CallTool(ctx, "msg_campaign", map[string]any{}); cErr != nil || resCamp.IsError {
		t.Fatalf("campaign preview failed: %+v %v", resCamp, cErr)
	}

	if r, _ := h.CallTool(ctx, "msg_check", map[string]any{"count": 3}); r.IsError {
		t.Fatal("first weighted check (3) should pass")
	}
	if r, _ := h.CallTool(ctx, "msg_check", map[string]any{"count": 2}); r.IsError {
		t.Fatal("second weighted check (2) should pass")
	}
	if r, _ := h.CallTool(ctx, "msg_check", map[string]any{"count": 1}); !r.IsError {
		t.Fatal("third weighted check (1) should be rate limited")
	}
	now = now.Add(2 * time.Hour)
	if r, _ := h.CallTool(ctx, "msg_check", map[string]any{"count": 6}); !r.IsError {
		t.Fatal("single call exceeding MaxUnits (6 > 5) should be rejected")
	}
	if r, _ := h.CallTool(ctx, "msg_check", map[string]any{"count": 0}); r.IsError {
		t.Fatal("cost <= 0 defaults to 1 and should pass after window reset")
	}
	if r, _ := h.CallTool(ctx, "msg_check_default", map[string]any{}); r.IsError {
		t.Fatal("first default rate-limit call should pass")
	}
	if r, _ := h.CallTool(ctx, "msg_check_default", map[string]any{}); !r.IsError {
		t.Fatal("second default rate-limit call should be limited")
	}

	st := memory.New()
	errSt := &failingUserStore{Store: st}
	if _, _, uErr := oauth.EnsureUser(ctx, errSt, "admin", "super-secret-pass"); uErr == nil {
		t.Fatal("expected error from failing GetUser store")
	}
	if _, _, uErr := oauth.EnsureUser(ctx, st, "   ", "password123"); uErr == nil {
		t.Fatal("expected error for empty username")
	}
	if _, _, uErr := oauth.EnsureUser(ctx, st, "admin", "short"); uErr == nil {
		t.Fatal("expected error for short password")
	}
	u1, created1, err := oauth.EnsureUser(ctx, st, "Admin", "super-secret-pass")
	if err != nil || !created1 || u1.Subject == "" || u1.Username != "admin" {
		t.Fatalf("EnsureUser first call = %+v, %v, %v", u1, created1, err)
	}
	u2, created2, err := oauth.EnsureUser(ctx, st, "admin", "other-pass")
	if err != nil || created2 || u2.Subject != u1.Subject {
		t.Fatalf("EnsureUser second call = %+v, %v, %v", u2, created2, err)
	}

	perms := srv.Permissions()
	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL:         "https://mcp.example.com",
		Store:             st,
		ServerPermissions: &perms,
	})
	if err != nil {
		t.Fatalf("oauth.NewServer: %v", err)
	}
	meta := oauthSrv.ProtectedResourceMetadata()
	foundBW := false
	for _, sc := range meta.ScopesSupported {
		if sc == auth.ScopeBulkWrite {
			foundBW = true
		}
	}
	if !foundBW {
		t.Fatalf("expected %q in ScopesSupported, got %v", auth.ScopeBulkWrite, meta.ScopesSupported)
	}
}

// TestRateLimitSafetyAndPruning verifies that cost > MaxUnits returns a
// non-retryable invalid_arguments error, panics in KeyFunc and CostFunc are
// safely caught, and expired buckets are pruned.
func TestRateLimitSafetyAndPruning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	noop := func(_ context.Context, _ sdkmcp.ToolCall) (any, error) { return map[string]any{"ok": true}, nil }

	srv, err := sdkmcp.New(
		sdkmcp.WithClock(clock),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "rl",
			Tools: []sdkmcp.Tool{
				{
					Name:        "batch",
					Description: "Batch check.",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Batch"),
					InputSchema: json.RawMessage(`{"type":"object","properties":{"key":{"type":"string"},"cost":{"type":"integer"}}}`),
					RateLimit: &sdkmcp.ToolRateLimit{
						MaxUnits: 5,
						Window:   time.Minute,
						KeyFunc: func(call sdkmcp.ToolCall) string {
							k, _ := call.String("key")
							if k == "panic_key" {
								panic("key boom")
							}
							return k
						},
						CostFunc: func(call sdkmcp.ToolCall) int {
							c, _ := call.Int("cost")
							if c == -99 {
								panic("cost boom")
							}
							return c
						},
					},
					Handler: noop,
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	resTooBig, err := h.CallTool(ctx, "rl_batch", map[string]any{"key": "u1", "cost": 6})
	if err != nil || !resTooBig.IsError {
		t.Fatalf("expected error for cost > MaxUnits")
	}
	var errPayload map[string]any
	if decErr := mcptest.DecodeJSONResult(resTooBig, &errPayload); decErr != nil || errPayload["code"] != sdkmcp.CodeInvalidArguments || errPayload["retryable"] == true {
		t.Fatalf("expected non-retryable invalid_arguments, got %v", errPayload)
	}

	if r, _ := h.CallTool(ctx, "rl_batch", map[string]any{"key": "panic_key", "cost": 1}); !r.IsError {
		t.Fatal("expected internal_error on KeyFunc panic")
	}
	if r, _ := h.CallTool(ctx, "rl_batch", map[string]any{"key": "u1", "cost": -99}); !r.IsError {
		t.Fatal("expected internal_error on CostFunc panic")
	}

	if r, _ := h.CallTool(ctx, "rl_batch", map[string]any{"key": "stale_a", "cost": 1}); r.IsError {
		t.Fatal("stale_a call should pass")
	}
	now = now.Add(30 * time.Second)
	if r, _ := h.CallTool(ctx, "rl_batch", map[string]any{"key": "active_b", "cost": 1}); r.IsError {
		t.Fatal("active_b call should pass")
	}
	now = now.Add(40 * time.Second)
	if r, _ := h.CallTool(ctx, "rl_batch", map[string]any{"key": "active_b", "cost": 1}); r.IsError {
		t.Fatal("active_b second call should pass while pruning stale_a")
	}
}
