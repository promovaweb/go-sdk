package facebookmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
	facebookmcp "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method on *facebook.Client appears in
// OperationCatalog(), confirms Meta Ads, admin, blocking, and binary upload
// operations are excluded with objective reasons, and runs
// mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*facebook.Client)(nil))
	var discovered []string
	for m := range clientType.NumMethod() {
		method := clientType.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}
	if len(discovered) == 0 {
		t.Fatal("expected exported *facebook.Client API/helper methods")
	}

	rawCat := facebookmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == facebookmcp.StatusExcluded {
			excludedByMethod[e.SDKMethod] = e.Reason
			entries = append(entries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
			continue
		}
		entries = append(entries, mcptest.CatalogEntry{
			Operation: e.SDKMethod,
			Group:     e.Group,
			Tool:      e.ToolName,
		})
	}

	for _, mustExclude := range []string{
		"Client.CreateAd",
		"Client.CreateAdSet",
		"Client.AssignPageAgency",
		"Client.BlockPageUsers",
		"Client.UploadVideo",
		"Client.UploadPhoto",
		"Client.PublishPageReel",
		"Client.GetGraphObject",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeFacebookServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Pagina Principal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := facebookmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
			sdkmcp.WithGroups(
				"accounts",
				"pages",
				"posts",
				"comments",
				"insights",
				"messenger_read",
				facebookmcp.GroupWrite,
				facebookmcp.GroupPublish,
				facebookmcp.GroupMessenger,
				facebookmcp.GroupDelete,
			),
		},
		facebookmcp.WithCustomHosts(),
		facebookmcp.WithClock(fixedClock),
		facebookmcp.WithPublish(),
		facebookmcp.WithMessenger(),
		facebookmcp.WithDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	probes := map[string]mcptest.RouteProbe{
		"Client.GetCurrentUser":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_CURRENT_USER"},
		"Client.ListPages":               {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_LIST_MANAGED_PAGES"},
		"Client.ListManagedPages":        {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_LIST_MANAGED_PAGES"},
		"Client.GetPageDetails":          {Arguments: map[string]any{"page_id": "12345"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_PAGE_DETAILS"},
		"Client.GetPagePosts":            {Arguments: map[string]any{"page_id": "12345"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_PAGE_POSTS"},
		"Client.GetPost":                 {Arguments: map[string]any{"post_id": "12345_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_POST"},
		"Client.GetScheduledPosts":       {Arguments: map[string]any{"page_id": "12345"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_SCHEDULED_POSTS"},
		"Client.GetComments":             {Arguments: map[string]any{"object_id": "12345_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_COMMENTS"},
		"Client.GetPageInsights":         {Arguments: map[string]any{"page_id": "12345"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_PAGE_INSIGHTS"},
		"Client.PageMetricsSummary":      {Arguments: map[string]any{"page_id": "12345"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_PAGE_INSIGHTS"},
		"Client.GetPostInsights":         {Arguments: map[string]any{"post_id": "12345_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_POST_INSIGHTS"},
		"Client.GetPageConversations":    {Arguments: map[string]any{"page_id": "12345"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_PAGE_CONVERSATIONS"},
		"Client.GetConversationMessages": {Arguments: map[string]any{"page_id": "12345", "conversation_id": "t_9001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_CONVERSATION_MESSAGES"},
		"Client.UpdatePost":              {Arguments: map[string]any{"page_id": "12345", "post_id": "12345_1", "message": "Edited"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_UPDATE_POST", Confirmed: true},
		"Client.ReschedulePost":          {Arguments: map[string]any{"page_id": "12345", "post_id": "12345_sched_1", "scheduled_publish_time": "2027-01-05T15:00:00Z"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_RESCHEDULE_POST", Confirmed: true},
		"Client.RescheduleScheduledPost": {Arguments: map[string]any{"page_id": "12345", "post_id": "12345_sched_1", "scheduled_publish_time": "2027-01-05T15:00:00Z"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_RESCHEDULE_POST", Confirmed: true},
		"Client.CreateComment":           {Arguments: map[string]any{"page_id": "12345", "object_id": "12345_1", "message": "Hi"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_CREATE_COMMENT", Confirmed: true},
		"Client.ReplyComment":            {Arguments: map[string]any{"page_id": "12345", "object_id": "12345_1", "message": "Hi"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_CREATE_COMMENT", Confirmed: true},
		"Client.UpdateComment":           {Arguments: map[string]any{"page_id": "12345", "comment_id": "c_page_1", "message": "Updated"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_UPDATE_COMMENT", Confirmed: true},
		"Client.GetComment":              {Arguments: map[string]any{"page_id": "12345", "comment_id": "c_page_1", "message": "Updated"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_GET_COMMENT", Confirmed: true},
		"Client.CreatePost":              {Arguments: map[string]any{"page_id": "12345", "message": "Published"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_CREATE_POST", Confirmed: true},
		"Client.PublishPost":             {Arguments: map[string]any{"page_id": "12345", "message": "Published"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_CREATE_POST", Confirmed: true},
		"Client.CreatePhotoPost":         {Arguments: map[string]any{"page_id": "12345", "url": "https://cdn.example.com/a.jpg"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_CREATE_PHOTO_POST", Confirmed: true},
		"Client.PublishScheduledPost":    {Arguments: map[string]any{"page_id": "12345", "message": "Scheduled", "scheduled_publish_time": "2027-01-05T15:00:00Z"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_CREATE_POST", Confirmed: true},
		"Client.SendMessage":             {Arguments: map[string]any{"page_id": "12345", "recipient_id": "u_77", "message_text": "Hello"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_SEND_MESSAGE", Confirmed: true},
		"Client.SendMessenger":           {Arguments: map[string]any{"page_id": "12345", "recipient_id": "u_77", "message_text": "Hello"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_SEND_MESSAGE", Confirmed: true},
		"Client.DeletePost":              {Arguments: map[string]any{"page_id": "12345", "post_id": "12345_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_DELETE_POST", Confirmed: true},
		"Client.DeleteComment":           {Arguments: map[string]any{"page_id": "12345", "comment_id": "c_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/FACEBOOK_DELETE_COMMENT", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
