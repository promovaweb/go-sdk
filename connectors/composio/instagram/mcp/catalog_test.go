package instagrammcp

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// TestCatalogCoversAllClientOperationsAndRoutes documents TestCatalogCoversAllClientOperationsAndRoutes in the Instagram MCP module.
func TestCatalogCoversAllClientOperationsAndRoutes(t *testing.T) {
	ctx := context.Background()
	st := &igMockState{}
	var rec mcptest.RequestRecorder
	ts := newIGMockServer(t, st, &rec)
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "principal",
		Label:              "IG Principal",
		APIKey:             composio.NewSecret("test-key"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_ig_1",
		BaseURL:            ts.URL,
		HTTPClient:         ts.Client(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithAllowedMediaHosts("cdn.example.com"), WithPublish(), WithCommentReply(), WithPermanentDelete())
	toolGroups := make(map[string]string, len(mod.Tools))
	for _, tl := range mod.Tools {
		toolGroups["instagram_"+tl.Name] = tl.Group
	}

	cat := OperationCatalog()
	seen := make(map[string]CatalogEntry, len(cat))
	mcEntries := make([]mcptest.CatalogEntry, 0, len(cat))
	for _, e := range cat {
		if e.SDKMethod == "" {
			t.Fatal("catalog entry with empty SDKMethod")
		}
		if _, dup := seen[e.SDKMethod]; dup {
			t.Fatalf("duplicate catalog entry: %s", e.SDKMethod)
		}
		seen[e.SDKMethod] = e
		switch e.Status {
		case StatusExposed:
			if e.ToolName == "" {
				t.Fatalf("exposed method %s missing ToolName", e.SDKMethod)
			}
			mcEntries = append(mcEntries, mcptest.CatalogEntry{
				Operation: e.SDKMethod,
				Group:     toolGroups[e.ToolName],
				Tool:      e.ToolName,
			})
		case StatusExcluded:
			if strings.TrimSpace(e.Reason) == "" {
				t.Fatalf("excluded method %s missing Reason", e.SDKMethod)
			}
			mcEntries = append(mcEntries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
		default:
			t.Fatalf("unknown catalog status %q for %s", e.Status, e.SDKMethod)
		}
	}

	ctxType := reflect.TypeFor[context.Context]()
	cliType := reflect.TypeFor[*instagram.Client]()
	var sdkOps []string
	for i := range cliType.NumMethod() {
		m := cliType.Method(i)
		if m.Type.NumIn() < 2 || !m.Type.In(1).Implements(ctxType) {
			continue
		}
		name := "Client." + m.Name
		sdkOps = append(sdkOps, name)
		if _, ok := seen[name]; !ok {
			t.Errorf("SDK method %s is missing from OperationCatalog()", name)
		}
	}

	srv, err := NewServer(reg,
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.AllowDelete(), sdkmcp.WithAllGroups(), sdkmcp.WithGroups(GroupPublish, GroupCommentReply, GroupPermanentDelete)},
		WithCustomHosts(),
		WithAllowedMediaHosts("cdn.example.com"),
		WithPublish(), WithCommentReply(), WithPermanentDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       sdkOps,
		Catalog:          mcEntries,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
		Probes: map[string]mcptest.RouteProbe{
			"Client.GetUserInfo": {
				Arguments:    map[string]any{},
				Method:       http.MethodPost,
				PathContains: instagram.SlugGetUserInfo,
			},
			"Client.GetPublishingLimit": {
				Arguments:    map[string]any{"include_publishing_limit": true},
				Method:       http.MethodPost,
				PathContains: instagram.SlugGetPublishingLimit,
			},
			"Client.ListMedia": {
				Arguments:    map[string]any{},
				Method:       http.MethodPost,
				PathContains: instagram.SlugListMedia,
			},
			"Client.GetMedia": {
				Arguments:    map[string]any{"media_id": "1789001"},
				Method:       http.MethodPost,
				PathContains: instagram.SlugGetMedia,
			},
			"Client.GetMediaInsights": {
				Arguments:    map[string]any{"media_id": "1789001"},
				Method:       http.MethodPost,
				PathContains: instagram.SlugGetMediaInsights,
			},
			"Client.GetUserInsights": {
				Arguments:    map[string]any{},
				Method:       http.MethodPost,
				PathContains: instagram.SlugGetUserInsights,
			},
			"Client.ListPostComments": {
				Arguments:    map[string]any{"media_id": "1789001"},
				Method:       http.MethodPost,
				PathContains: instagram.SlugListPostComments,
			},
			"Client.ListCommentReplies": {
				Arguments:    map[string]any{"comment_id": "179001"},
				Method:       http.MethodPost,
				PathContains: instagram.SlugListCommentReplies,
			},
			"Client.GetComment": {
				Arguments:    map[string]any{"comment_id": "179001", "hide": true},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugGetComment,
			},
			"Client.SetCommentHidden": {
				Arguments:    map[string]any{"comment_id": "179001", "hide": true},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugSetCommentHidden,
			},
			"Client.PublishPhoto": {
				Arguments:    map[string]any{"image_url": "https://cdn.example.com/photo.jpg", "caption": "Post"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugPublishMedia,
			},
			"Client.PublishVideo": {
				Arguments:    map[string]any{"video_url": "https://cdn.example.com/reel.mp4", "media_type": "REELS"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugPublishMedia,
			},
			"Client.PublishCarousel": {
				Arguments: map[string]any{
					"items": []any{
						map[string]any{"image_url": "https://cdn.example.com/s1.jpg"},
						map[string]any{"image_url": "https://cdn.example.com/s2.jpg"},
					},
				},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugPublishMedia,
			},
			"Client.CreateCommentReply": {
				Arguments:    map[string]any{"comment_id": "179001", "message": "Obrigado!"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugCreateCommentReply,
			},
			"Client.DeleteComment": {
				Arguments:    map[string]any{"comment_id": "179001"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: instagram.SlugDeleteComment,
			},
		},
	})
}

// TestPreviewCoversEveryInputSchemaProperty documents TestPreviewCoversEveryInputSchemaProperty in the Instagram MCP module.
func TestPreviewCoversEveryInputSchemaProperty(t *testing.T) {
	st := &igMockState{}
	ts := newIGMockServer(t, st, nil)
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "principal",
		Label:              "IG Principal",
		APIKey:             composio.NewSecret("test-key"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_ig_1",
		BaseURL:            ts.URL,
		HTTPClient:         ts.Client(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithAllowedMediaHosts("cdn.example.com"), WithPublish(), WithCommentReply(), WithPermanentDelete())
	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"set_comment_hidden": {
				{
					Name:    "hide",
					Account: "principal",
					Arguments: map[string]any{
						"comment_id": "179001",
						"hide":       true,
					},
					SkipProperties: map[string]string{
						"hide": "mutating hide=true to false on a visible comment is refused by no-op state guard; covered by unhide variant",
					},
					Expect: map[string]string{
						"comment_id": "179001",
						"hide":       "hide=true",
					},
				},
				{
					Name:    "unhide",
					Account: "principal",
					Arguments: map[string]any{
						"comment_id": "179005",
						"hide":       false,
					},
					SkipProperties: map[string]string{
						"comment_id": "179005 is the hidden fixture comment",
						"hide":       "mutating hide=false to true on a hidden comment is refused by no-op state guard; covered by hide variant",
					},
					Expect: map[string]string{
						"comment_id": "179005",
						"hide":       "hide=false",
					},
				},
			},
			"publish_photo": {
				{
					Name:    "photo",
					Account: "principal",
					Arguments: map[string]any{
						"ig_user_id": "178414001",
						"image_url":  "https://cdn.example.com/photo.jpg",
						"caption":    "Lançamento da semana",
						"alt_text":   "Capa do lançamento",
					},
					Expect: map[string]string{
						"ig_user_id": "178414001",
						"image_url":  "https://cdn.example.com/photo.jpg",
						"caption":    "Lançamento da semana",
						"alt_text":   "Capa do lançamento",
					},
				},
			},
			"publish_video": {
				{
					Name:    "reel",
					Account: "principal",
					Arguments: map[string]any{
						"ig_user_id": "178414001",
						"video_url":  "https://cdn.example.com/reel.mp4",
						"media_type": "REELS",
						"caption":    "Novo vídeo no canal",
						"cover_url":  "https://cdn.example.com/cover.jpg",
					},
					Expect: map[string]string{
						"ig_user_id": "178414001",
						"video_url":  "https://cdn.example.com/reel.mp4",
						"media_type": "REELS",
						"caption":    "Novo vídeo no canal",
						"cover_url":  "https://cdn.example.com/cover.jpg",
					},
				},
			},
			"publish_carousel": {
				{
					Name:    "carousel",
					Account: "principal",
					Arguments: map[string]any{
						"ig_user_id": "178414001",
						"items": []any{
							map[string]any{"image_url": "https://cdn.example.com/s1.jpg", "alt_text": "Slide 1"},
							map[string]any{"video_url": "https://cdn.example.com/s2.mp4"},
						},
						"caption": "Carrossel completo",
					},
					Expect: map[string]string{
						"ig_user_id": "178414001",
						"items":      "https://cdn.example.com/s1.jpg",
						"caption":    "Carrossel completo",
					},
				},
			},
			"reply_comment": {
				{
					Name:    "reply",
					Account: "principal",
					Arguments: map[string]any{
						"comment_id": "179001",
						"message":    "Obrigado pelo comentário!",
					},
					Expect: map[string]string{
						"comment_id": "179001",
						"message":    "Obrigado pelo comentário!",
					},
				},
			},
			"delete_comment": {
				{
					Name:    "delete",
					Account: "principal",
					Arguments: map[string]any{
						"comment_id": "179001",
					},
					Expect: map[string]string{
						"comment_id": "179001",
					},
				},
			},
		},
	})
}

// makeRawCall documents makeRawCall in the Instagram MCP module.
func makeRawCall(t *testing.T, args map[string]any) sdkmcp.ToolCall {
	t.Helper()
	return sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: args,
	}
}
