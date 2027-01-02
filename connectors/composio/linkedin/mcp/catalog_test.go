package linkedinmcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
	linkedinmcp "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported API and helper method with context.Context on *linkedin.Client
// appears in OperationCatalog(), confirms binary uploads, presigned URLs, ad
// targeting, legacy deletions, and WhoAmI are excluded with objective reasons,
// and runs mcptest.AssertCatalogContract.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	clientType := reflect.TypeOf((*linkedin.Client)(nil))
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
		t.Fatal("expected exported *linkedin.Client API/helper methods")
	}

	rawCat := linkedinmcp.OperationCatalog()
	excludedByMethod := make(map[string]string)
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		if e.Status == linkedinmcp.StatusExcluded {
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
		"Client.InitializeDocumentUpload",
		"Client.InitializeImageUpload",
		"Client.RegisterImageUpload",
		"Client.UploadDocument",
		"Client.UploadImage",
		"Client.UploadVideo",
		"Client.CreateVideoPost",
		"Client.PublishImagePost",
		"Client.PublishVideoPost",
		"Client.UploadDocumentAndWait",
		"Client.GetDocument",
		"Client.GetImage",
		"Client.GetImages",
		"Client.GetVideos",
		"Client.DeleteSharePost",
		"Client.DeleteUGCPost",
		"Client.GetAdTargetingFacets",
		"Client.GetAudienceCounts",
		"Client.SearchAdTargetingEntities",
		"Client.GetGroupDefinition",
		"Client.WhoAmI",
	} {
		if reason := excludedByMethod[mustExclude]; reason == "" {
			t.Fatalf("expected %s to be excluded with an objective reason", mustExclude)
		}
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeLinkedInServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.handle(w, r)
	}))
	defer ts.Close()

	reg := linkedinmcp.NewAccountRegistry(linkedinmcp.WithCustomHosts())
	if err := reg.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		Label:              "LinkedIn Pessoal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := linkedinmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
			sdkmcp.WithGroups(
				"accounts",
				"organizations",
				"analytics",
				"posts",
				"people",
				linkedinmcp.GroupPublish,
				linkedinmcp.GroupPermanentDelete,
			),
		},
		linkedinmcp.WithCustomHosts(),
		linkedinmcp.WithPublish(),
		linkedinmcp.WithPermanentDelete(),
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
		"Client.GetMyInfo":          {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_MY_INFO"},
		"Client.GetCompanyInfo":     {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_COMPANY_INFO"},
		"Client.GetNetworkSize":     {Arguments: map[string]any{"organization_id": "99001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_NETWORK_SIZE"},
		"Client.GetOrgPageStats":    {Arguments: map[string]any{"organization": "urn:li:organization:99001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_ORG_PAGE_STATS"},
		"Client.GetShareStats":      {Arguments: map[string]any{"organizational_entity": "urn:li:organization:99001"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_SHARE_STATS"},
		"Client.GetPostContent":     {Arguments: map[string]any{"post_id": "urn:li:ugcPost:555"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_POST_CONTENT"},
		"Client.ListReactions":      {Arguments: map[string]any{"entity": "urn:li:ugcPost:555"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_LIST_REACTIONS"},
		"Client.GetPerson":          {Arguments: map[string]any{"person_id": "abc123"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_GET_PERSON"},
		"Client.CreatePost":         {Arguments: map[string]any{"author": "urn:li:person:abc123", "commentary": "Catalog contract post"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_CREATE_LINKED_IN_POST", Confirmed: true},
		"Client.CreateArticleShare": {Arguments: map[string]any{"author": "urn:li:person:abc123", "url": "https://example.com/catalog-article", "commentary": "Catalog contract article"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE", Confirmed: true},
		"Client.CreateComment":      {Arguments: map[string]any{"actor": "urn:li:person:abc123", "post_urn": "urn:li:ugcPost:555", "message": "Catalog contract comment"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_CREATE_COMMENT_ON_POST", Confirmed: true},
		"Client.DeletePost":         {Arguments: map[string]any{"post_urn": "urn:li:ugcPost:555"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_DELETE_POST", Confirmed: true},
		"Client.DeleteComment":      {Arguments: map[string]any{"entity_urn": "urn:li:ugcPost:555", "comment_id": "cmt_1"}, Method: "POST", PathContains: "/api/v3.1/tools/execute/LINKEDIN_DELETE_COMMENT", Confirmed: true},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
