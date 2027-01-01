package composio

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAll110PlatformOperations exercises all 110 Composio Platform API v3.1
// operations against a strict fake server that verifies route-scoped API key
// headers and decodes responses cleanly.
func TestAll110PlatformOperations(t *testing.T) {
	t.Parallel()

	const (
		apiKey  = "ak_test_all_ops_123456"
		orgKey  = "ok_test_all_ops_123456"
		userKey = "uk_test_all_ops_123456"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/api_key_revocation" {
			if r.Header.Get(HeaderAPIKey) != "" || r.Header.Get(HeaderOrgAPIKey) != "" || r.Header.Get(HeaderUserAPIKey) != "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"message":"no_auth route must not receive API key"}`))
				return
			}
			_, _ = w.Write([]byte(`{"message":"revoked"}`))
			return
		}
		if r.URL.Path == "/api/v3.1/tools/enum" || r.URL.Path == "/api/v3.1/triggers_types/list/enum" {
			_, _ = w.Write([]byte(`["GMAIL_FETCH_EMAILS","GITHUB_LIST_ISSUES"]`))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v3.1/tools/execute/") && !strings.HasSuffix(r.URL.Path, "/input") && !strings.HasSuffix(r.URL.Path, "/proxy") {
			if r.URL.Path == "/api/v3.1/tools/execute/FAIL_TOOL" {
				_, _ = w.Write([]byte(`{"successful":false,"error":"Upstream provider error code 10","log_id":"log_fail","data":{"error":{"code":10,"type":"OAuthException"}}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_ok","data":{"ok":true}}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/execute") || strings.HasSuffix(r.URL.Path, "/execute_meta") {
			if strings.Contains(r.URL.Path, "/fail_sess/") {
				_, _ = w.Write([]byte(`{"error":"session tool failed","log_id":"log_sess_fail","data":{"status":400}}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"ok":true},"log_id":"log_sess_ok","result_type":"success"}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/proxy") || strings.HasSuffix(r.URL.Path, "/proxy_execute") {
			_, _ = w.Write([]byte(`{"status":200,"data":{"ok":true},"headers":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[],"next_cursor":"","current_page":1,"total_items":0,"total_pages":1,"success":true,"status":"ACTIVE","id":"id_1"}`))
	}))
	t.Cleanup(srv.Close)

	c, clientErr := NewClient(
		WithBaseURL(srv.URL),
		WithAPIKey(NewSecret(apiKey)),
		WithOrgAPIKey(NewSecret(orgKey)),
		WithUserAPIKey(NewSecret(userKey)),
		WithRetry(NoRetry()),
	)
	if clientErr != nil {
		t.Fatalf("NewClient() error = %v", clientErr)
	}
	ctx := t.Context()

	if _, _, err := c.Auth.RevokeAPIKey(ctx, RevokeAPIKeyRequest{APIKeys: []string{"ak_1"}}); err != nil {
		t.Errorf("Auth.RevokeAPIKey error = %v", err)
	}
	if _, _, err := c.Auth.SessionInfo(ctx); err != nil {
		t.Errorf("Auth.SessionInfo error = %v", err)
	}
	if _, _, err := c.Auth.KeyringTransferKeys(ctx); err != nil {
		t.Errorf("Auth.KeyringTransferKeys error = %v", err)
	}
	if _, _, err := c.AuthConfigs.List(ctx, nil); err != nil {
		t.Errorf("AuthConfigs.List error = %v", err)
	}
	if _, _, err := c.AuthConfigs.Create(ctx, AuthConfigCreateRequest{}); err != nil {
		t.Errorf("AuthConfigs.Create error = %v", err)
	}
	if _, _, err := c.AuthConfigs.Delete(ctx, "id_1", nil); err != nil {
		t.Errorf("AuthConfigs.Delete error = %v", err)
	}
	if _, _, err := c.AuthConfigs.Get(ctx, "id_1"); err != nil {
		t.Errorf("AuthConfigs.Get error = %v", err)
	}
	if _, _, err := c.AuthConfigs.Update(ctx, "id_1", AuthConfigUpdateRequest{}); err != nil {
		t.Errorf("AuthConfigs.Update error = %v", err)
	}
	if _, _, err := c.AuthConfigs.UpdateStatus(ctx, "id_1", "id_1"); err != nil {
		t.Errorf("AuthConfigs.UpdateStatus error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.List(ctx, nil); err != nil {
		t.Errorf("ConnectedAccounts.List error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Create(ctx, ConnectedAccountCreateRequest{}); err != nil {
		t.Errorf("ConnectedAccounts.Create error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.CompleteAuth(ctx, CompleteAuthRequest{}); err != nil {
		t.Errorf("ConnectedAccounts.CompleteAuth error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Link(ctx, ConnectLinkRequest{}); err != nil {
		t.Errorf("ConnectedAccounts.Link error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.UpdateStatus(ctx, "id_1", AccountStatusRequest{}); err != nil {
		t.Errorf("ConnectedAccounts.UpdateStatus error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Delete(ctx, "id_1", nil); err != nil {
		t.Errorf("ConnectedAccounts.Delete error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Get(ctx, "id_1"); err != nil {
		t.Errorf("ConnectedAccounts.Get error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Update(ctx, "id_1", ConnectedAccountUpdateRequest{}); err != nil {
		t.Errorf("ConnectedAccounts.Update error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Refresh(ctx, "id_1", AccountRefreshRequest{}, nil); err != nil {
		t.Errorf("ConnectedAccounts.Refresh error = %v", err)
	}
	if _, _, err := c.ConnectedAccounts.Revoke(ctx, "id_1"); err != nil {
		t.Errorf("ConnectedAccounts.Revoke error = %v", err)
	}
	if _, _, err := c.Files.List(ctx, nil); err != nil {
		t.Errorf("Files.List error = %v", err)
	}
	if _, _, err := c.Files.RequestUpload(ctx, FileUploadRequest{}); err != nil {
		t.Errorf("Files.RequestUpload error = %v", err)
	}
	if _, _, err := c.Logs.QueryExecutions(ctx, ExecutionLogQueryRequest{}); err != nil {
		t.Errorf("Logs.QueryExecutions error = %v", err)
	}
	if _, _, err := c.Logs.GetExecution(ctx, "id_1"); err != nil {
		t.Errorf("Logs.GetExecution error = %v", err)
	}
	if _, _, err := c.MCP.ListByApp(ctx, "id_1", nil); err != nil {
		t.Errorf("MCP.ListByApp error = %v", err)
	}
	if _, _, err := c.MCP.List(ctx, nil); err != nil {
		t.Errorf("MCP.List error = %v", err)
	}
	if _, _, err := c.MCP.Create(ctx, MCPServerCreateRequest{}); err != nil {
		t.Errorf("MCP.Create error = %v", err)
	}
	if _, _, err := c.MCP.CreateCustom(ctx, MCPCustomCreateRequest{}); err != nil {
		t.Errorf("MCP.CreateCustom error = %v", err)
	}
	if _, _, err := c.MCP.Generate(ctx, MCPGenerateRequest{}); err != nil {
		t.Errorf("MCP.Generate error = %v", err)
	}
	if _, _, err := c.MCP.ListInstances(ctx, "id_1", nil); err != nil {
		t.Errorf("MCP.ListInstances error = %v", err)
	}
	if _, _, err := c.MCP.CreateInstance(ctx, "id_1", MCPInstanceCreateRequest{}); err != nil {
		t.Errorf("MCP.CreateInstance error = %v", err)
	}
	if _, _, err := c.MCP.DeleteInstance(ctx, "id_1", "id_1"); err != nil {
		t.Errorf("MCP.DeleteInstance error = %v", err)
	}
	if _, _, err := c.MCP.Delete(ctx, "id_1"); err != nil {
		t.Errorf("MCP.Delete error = %v", err)
	}
	if _, _, err := c.MCP.Get(ctx, "id_1"); err != nil {
		t.Errorf("MCP.Get error = %v", err)
	}
	if _, _, err := c.MCP.Update(ctx, "id_1", MCPServerUpdateRequest{}); err != nil {
		t.Errorf("MCP.Update error = %v", err)
	}
	if _, _, err := c.Org.List(ctx, nil); err != nil {
		t.Errorf("Org.List error = %v", err)
	}
	if _, _, err := c.Org.UsageSummary(ctx, OrgUsageSummaryRequest{}); err != nil {
		t.Errorf("Org.UsageSummary error = %v", err)
	}
	if _, _, err := c.Org.UsageByEntity(ctx, "id_1", OrgUsageEntityRequest{}); err != nil {
		t.Errorf("Org.UsageByEntity error = %v", err)
	}
	if _, _, err := c.Projects.ListOwned(ctx, nil); err != nil {
		t.Errorf("Projects.ListOwned error = %v", err)
	}
	if _, _, err := c.Projects.Create(ctx, ProjectCreateRequest{}); err != nil {
		t.Errorf("Projects.Create error = %v", err)
	}
	if _, _, err := c.Projects.ListAPIKeys(ctx, "id_1", nil); err != nil {
		t.Errorf("Projects.ListAPIKeys error = %v", err)
	}
	if _, _, err := c.Projects.GetAPIKey(ctx, "id_1", "id_1"); err != nil {
		t.Errorf("Projects.GetAPIKey error = %v", err)
	}
	if _, _, err := c.Projects.UpdateAPIKey(ctx, "id_1", "id_1", ProjectKeyUpdateRequest{}); err != nil {
		t.Errorf("Projects.UpdateAPIKey error = %v", err)
	}
	if _, _, err := c.Projects.Delete(ctx, "id_1", nil); err != nil {
		t.Errorf("Projects.Delete error = %v", err)
	}
	if _, _, err := c.Projects.Get(ctx, "id_1"); err != nil {
		t.Errorf("Projects.Get error = %v", err)
	}
	if _, _, err := c.Projects.Update(ctx, "id_1", ProjectUpdateRequest{}); err != nil {
		t.Errorf("Projects.Update error = %v", err)
	}
	if _, _, err := c.Projects.RegenerateAPIKey(ctx, "id_1"); err != nil {
		t.Errorf("Projects.RegenerateAPIKey error = %v", err)
	}
	if _, _, err := c.Projects.List(ctx, nil); err != nil {
		t.Errorf("Projects.List error = %v", err)
	}
	if _, _, err := c.Projects.UsageSummary(ctx, ProjectUsageSummaryRequest{}); err != nil {
		t.Errorf("Projects.UsageSummary error = %v", err)
	}
	if _, _, err := c.Projects.UsageByEntity(ctx, "id_1", ProjectUsageEntityRequest{}); err != nil {
		t.Errorf("Projects.UsageByEntity error = %v", err)
	}
	if _, _, err := c.ToolRouter.ListSessionConfigs(ctx, nil); err != nil {
		t.Errorf("ToolRouter.ListSessionConfigs error = %v", err)
	}
	if _, _, err := c.ToolRouter.CreateSessionConfig(ctx, SessionConfigCreateRequest{}); err != nil {
		t.Errorf("ToolRouter.CreateSessionConfig error = %v", err)
	}
	if _, _, err := c.ToolRouter.GetSessionConfig(ctx, "id_1"); err != nil {
		t.Errorf("ToolRouter.GetSessionConfig error = %v", err)
	}
	if _, _, err := c.ToolRouter.UpdateSessionConfig(ctx, "id_1", SessionConfigUpdateRequest{}); err != nil {
		t.Errorf("ToolRouter.UpdateSessionConfig error = %v", err)
	}
	if _, _, err := c.ToolRouter.CreateSession(ctx, RouterSessionCreateRequest{}); err != nil {
		t.Errorf("ToolRouter.CreateSession error = %v", err)
	}
	if _, _, err := c.ToolRouter.DeleteSession(ctx, "id_1"); err != nil {
		t.Errorf("ToolRouter.DeleteSession error = %v", err)
	}
	if _, _, err := c.ToolRouter.GetSession(ctx, "id_1"); err != nil {
		t.Errorf("ToolRouter.GetSession error = %v", err)
	}
	if _, _, err := c.ToolRouter.UpdateSession(ctx, "id_1", RouterSessionUpdateRequest{}); err != nil {
		t.Errorf("ToolRouter.UpdateSession error = %v", err)
	}
	if _, _, err := c.ToolRouter.AttachSession(ctx, "id_1", RouterAttachRequest{}); err != nil {
		t.Errorf("ToolRouter.AttachSession error = %v", err)
	}
	if _, _, err := c.ToolRouter.ConfigHistory(ctx, "id_1", nil); err != nil {
		t.Errorf("ToolRouter.ConfigHistory error = %v", err)
	}
	if _, _, err := c.ToolRouter.Execute(ctx, "id_1", RouterExecuteRequest{}); err != nil {
		t.Errorf("ToolRouter.Execute error = %v", err)
	}
	if _, _, err := c.ToolRouter.ExecuteMeta(ctx, "id_1", RouterExecuteMetaRequest{}); err != nil {
		t.Errorf("ToolRouter.ExecuteMeta error = %v", err)
	}
	if _, _, err := c.ToolRouter.LinkAccount(ctx, "id_1", RouterLinkRequest{}); err != nil {
		t.Errorf("ToolRouter.LinkAccount error = %v", err)
	}
	if _, _, err := c.ToolRouter.DeleteMountItem(ctx, "id_1", "id_1", MountDeleteRequest{}); err != nil {
		t.Errorf("ToolRouter.DeleteMountItem error = %v", err)
	}
	if _, _, err := c.ToolRouter.MountDownloadURL(ctx, "id_1", "id_1", MountDownloadRequest{}); err != nil {
		t.Errorf("ToolRouter.MountDownloadURL error = %v", err)
	}
	if _, _, err := c.ToolRouter.ListMountItems(ctx, "id_1", "id_1", nil); err != nil {
		t.Errorf("ToolRouter.ListMountItems error = %v", err)
	}
	if _, _, err := c.ToolRouter.MountUploadURL(ctx, "id_1", "id_1", MountUploadRequest{}); err != nil {
		t.Errorf("ToolRouter.MountUploadURL error = %v", err)
	}
	if _, _, err := c.ToolRouter.ProxyExecute(ctx, "id_1", RouterProxyRequest{}); err != nil {
		t.Errorf("ToolRouter.ProxyExecute error = %v", err)
	}
	if _, _, err := c.ToolRouter.SearchTools(ctx, "id_1", RouterSearchRequest{Queries: []RouterSearchRequestQueriesItem{{UseCase: "find"}}}); err != nil {
		t.Errorf("ToolRouter.SearchTools error = %v", err)
	}
	if _, _, err := c.ToolRouter.ListToolkits(ctx, "id_1", nil); err != nil {
		t.Errorf("ToolRouter.ListToolkits error = %v", err)
	}
	if _, _, err := c.ToolRouter.ListTools(ctx, "id_1", nil); err != nil {
		t.Errorf("ToolRouter.ListTools error = %v", err)
	}
	if _, _, err := c.Toolkits.CreateCustom(ctx, CustomToolkitCreateRequest{}); err != nil {
		t.Errorf("Toolkits.CreateCustom error = %v", err)
	}
	if _, _, err := c.Toolkits.SyncCustom(ctx, CustomToolkitSyncRequest{}); err != nil {
		t.Errorf("Toolkits.SyncCustom error = %v", err)
	}
	if _, _, err := c.Toolkits.UpsertCustom(ctx, CustomToolkitUpsertRequest{}); err != nil {
		t.Errorf("Toolkits.UpsertCustom error = %v", err)
	}
	if _, _, err := c.Toolkits.DeleteCustom(ctx, "id_1", nil); err != nil {
		t.Errorf("Toolkits.DeleteCustom error = %v", err)
	}
	if _, _, err := c.Toolkits.UpdateCustom(ctx, "id_1", CustomToolkitUpdateRequest{}); err != nil {
		t.Errorf("Toolkits.UpdateCustom error = %v", err)
	}
	if _, _, err := c.Toolkits.List(ctx, nil); err != nil {
		t.Errorf("Toolkits.List error = %v", err)
	}
	if _, _, err := c.Toolkits.Categories(ctx); err != nil {
		t.Errorf("Toolkits.Categories error = %v", err)
	}
	if _, _, err := c.Toolkits.Changelog(ctx, nil); err != nil {
		t.Errorf("Toolkits.Changelog error = %v", err)
	}
	if _, _, err := c.Toolkits.ListMulti(ctx, ToolkitMultiRequest{}); err != nil {
		t.Errorf("Toolkits.ListMulti error = %v", err)
	}
	if _, _, err := c.Toolkits.Get(ctx, "id_1", nil); err != nil {
		t.Errorf("Toolkits.Get error = %v", err)
	}
	if _, _, err := c.Toolkits.ListScopes(ctx, "id_1", nil); err != nil {
		t.Errorf("Toolkits.ListScopes error = %v", err)
	}
	if _, _, err := c.Toolkits.ScopeCoverage(ctx, "id_1", ScopeCoverageRequest{}); err != nil {
		t.Errorf("Toolkits.ScopeCoverage error = %v", err)
	}
	if _, _, err := c.Toolkits.ScopeGrantContext(ctx, "id_1", nil); err != nil {
		t.Errorf("Toolkits.ScopeGrantContext error = %v", err)
	}
	if _, _, err := c.Toolkits.RecommendScopes(ctx, "id_1", RecommendScopesRequest{}); err != nil {
		t.Errorf("Toolkits.RecommendScopes error = %v", err)
	}
	if _, _, err := c.Tools.List(ctx, nil); err != nil {
		t.Errorf("Tools.List error = %v", err)
	}
	if _, _, err := c.Tools.Enum(ctx); err != nil {
		t.Errorf("Tools.Enum error = %v", err)
	}
	if _, _, err := c.Tools.ProxyExecute(ctx, ToolProxyRequest{}); err != nil {
		t.Errorf("Tools.ProxyExecute error = %v", err)
	}
	if _, _, err := c.Tools.Execute(ctx, "id_1", ToolExecuteRequest{}); err != nil {
		t.Errorf("Tools.Execute error = %v", err)
	}
	if _, _, err := c.Tools.GenerateInput(ctx, "id_1", ToolInputRequest{}); err != nil {
		t.Errorf("Tools.GenerateInput error = %v", err)
	}
	if _, _, err := c.Tools.RequiredScopes(ctx, ToolScopesRequest{}); err != nil {
		t.Errorf("Tools.RequiredScopes error = %v", err)
	}
	if _, _, err := c.Tools.Get(ctx, "id_1", nil); err != nil {
		t.Errorf("Tools.Get error = %v", err)
	}
	if _, _, err := c.Triggers.ListActive(ctx, nil); err != nil {
		t.Errorf("Triggers.ListActive error = %v", err)
	}
	if _, _, err := c.Triggers.DeleteInstance(ctx, "id_1"); err != nil {
		t.Errorf("Triggers.DeleteInstance error = %v", err)
	}
	if _, _, err := c.Triggers.UpdateInstance(ctx, "id_1", TriggerUpdateRequest{}); err != nil {
		t.Errorf("Triggers.UpdateInstance error = %v", err)
	}
	if _, _, err := c.Triggers.UpsertInstance(ctx, "id_1", TriggerUpsertRequest{}); err != nil {
		t.Errorf("Triggers.UpsertInstance error = %v", err)
	}
	if _, _, err := c.Triggers.ListTypes(ctx, nil); err != nil {
		t.Errorf("Triggers.ListTypes error = %v", err)
	}
	if _, _, err := c.Triggers.EnumTypes(ctx); err != nil {
		t.Errorf("Triggers.EnumTypes error = %v", err)
	}
	if _, _, err := c.Triggers.GetType(ctx, "id_1", nil); err != nil {
		t.Errorf("Triggers.GetType error = %v", err)
	}
	if _, _, err := c.WebhookEndpoints.List(ctx, nil); err != nil {
		t.Errorf("WebhookEndpoints.List error = %v", err)
	}
	if _, _, err := c.WebhookEndpoints.Create(ctx, WebhookEndpointCreateRequest{}); err != nil {
		t.Errorf("WebhookEndpoints.Create error = %v", err)
	}
	if _, _, err := c.WebhookEndpoints.Get(ctx, "id_1"); err != nil {
		t.Errorf("WebhookEndpoints.Get error = %v", err)
	}
	if _, _, err := c.WebhookEndpoints.Update(ctx, "id_1", WebhookEndpointUpdateRequest{}); err != nil {
		t.Errorf("WebhookEndpoints.Update error = %v", err)
	}
	if _, _, err := c.WebhookEndpoints.Rotate(ctx, "id_1", WebhookEndpointRotateRequest{}); err != nil {
		t.Errorf("WebhookEndpoints.Rotate error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.List(ctx, nil); err != nil {
		t.Errorf("WebhookSubscriptions.List error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.Create(ctx, WebhookSubCreateRequest{}); err != nil {
		t.Errorf("WebhookSubscriptions.Create error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.EventTypes(ctx); err != nil {
		t.Errorf("WebhookSubscriptions.EventTypes error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.Delete(ctx, "id_1"); err != nil {
		t.Errorf("WebhookSubscriptions.Delete error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.Get(ctx, "id_1"); err != nil {
		t.Errorf("WebhookSubscriptions.Get error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.Update(ctx, "id_1", WebhookSubUpdateRequest{}); err != nil {
		t.Errorf("WebhookSubscriptions.Update error = %v", err)
	}
	if _, _, err := c.WebhookSubscriptions.RotateSecret(ctx, "id_1"); err != nil {
		t.Errorf("WebhookSubscriptions.RotateSecret error = %v", err)
	}

	// Exercise logical ToolExecutionError paths on Tools.Execute, ToolRouter.Execute, and ToolRouter.ExecuteMeta.
	if _, _, err := c.Tools.Execute(ctx, "FAIL_TOOL", ToolExecuteRequest{}); !errors.Is(err, ErrToolExecution) {
		t.Fatalf("Tools.Execute(FAIL_TOOL) = %v, want ErrToolExecution", err)
	}
	if _, _, err := c.ToolRouter.Execute(ctx, "fail_sess", RouterExecuteRequest{ToolSlug: "DEMO"}); !errors.Is(err, ErrToolExecution) {
		t.Fatalf("ToolRouter.Execute(fail_sess) = %v, want ErrToolExecution", err)
	}
	if _, _, err := c.ToolRouter.ExecuteMeta(ctx, "fail_sess", RouterExecuteMetaRequest{Slug: "META_DEMO"}); !errors.Is(err, ErrToolExecution) {
		t.Fatalf("ToolRouter.ExecuteMeta(fail_sess) = %v, want ErrToolExecution", err)
	}

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"boom","message":"server error"}`))
	}))
	t.Cleanup(errSrv.Close)
	errClient, errClientErr := NewClient(
		WithBaseURL(errSrv.URL),
		WithAPIKey(NewSecret(apiKey)),
		WithOrgAPIKey(NewSecret(orgKey)),
		WithUserAPIKey(NewSecret(userKey)),
		WithRetry(NoRetry()),
	)
	if errClientErr != nil {
		t.Fatalf("NewClient(errSrv) error = %v", errClientErr)
	}
	if _, _, err := errClient.Auth.RevokeAPIKey(ctx, RevokeAPIKeyRequest{APIKeys: []string{"ak_1"}}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Auth.RevokeAPIKey = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Auth.SessionInfo(ctx); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Auth.SessionInfo = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Auth.KeyringTransferKeys(ctx); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Auth.KeyringTransferKeys = %v, want ErrServer", err)
	}
	if _, _, err := errClient.AuthConfigs.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.AuthConfigs.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.AuthConfigs.Create(ctx, AuthConfigCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.AuthConfigs.Create = %v, want ErrServer", err)
	}
	if _, _, err := errClient.AuthConfigs.Delete(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.AuthConfigs.Delete = %v, want ErrServer", err)
	}
	if _, _, err := errClient.AuthConfigs.Get(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.AuthConfigs.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.AuthConfigs.Update(ctx, "id_1", AuthConfigUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.AuthConfigs.Update = %v, want ErrServer", err)
	}
	if _, _, err := errClient.AuthConfigs.UpdateStatus(ctx, "id_1", "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.AuthConfigs.UpdateStatus = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Create(ctx, ConnectedAccountCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Create = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.CompleteAuth(ctx, CompleteAuthRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.CompleteAuth = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Link(ctx, ConnectLinkRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Link = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.UpdateStatus(ctx, "id_1", AccountStatusRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.UpdateStatus = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Delete(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Delete = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Get(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Update(ctx, "id_1", ConnectedAccountUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Update = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Refresh(ctx, "id_1", AccountRefreshRequest{}, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Refresh = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ConnectedAccounts.Revoke(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ConnectedAccounts.Revoke = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Files.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Files.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Files.RequestUpload(ctx, FileUploadRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Files.RequestUpload = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Logs.QueryExecutions(ctx, ExecutionLogQueryRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Logs.QueryExecutions = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Logs.GetExecution(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Logs.GetExecution = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.ListByApp(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.ListByApp = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.Create(ctx, MCPServerCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.Create = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.CreateCustom(ctx, MCPCustomCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.CreateCustom = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.Generate(ctx, MCPGenerateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.Generate = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.ListInstances(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.ListInstances = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.CreateInstance(ctx, "id_1", MCPInstanceCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.CreateInstance = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.DeleteInstance(ctx, "id_1", "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.DeleteInstance = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.Delete(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.Delete = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.Get(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.MCP.Update(ctx, "id_1", MCPServerUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.MCP.Update = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Org.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Org.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Org.UsageSummary(ctx, OrgUsageSummaryRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Org.UsageSummary = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Org.UsageByEntity(ctx, "id_1", OrgUsageEntityRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Org.UsageByEntity = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.ListOwned(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.ListOwned = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.Create(ctx, ProjectCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.Create = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.ListAPIKeys(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.ListAPIKeys = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.GetAPIKey(ctx, "id_1", "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.GetAPIKey = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.UpdateAPIKey(ctx, "id_1", "id_1", ProjectKeyUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.UpdateAPIKey = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.Delete(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.Delete = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.Get(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.Update(ctx, "id_1", ProjectUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.Update = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.RegenerateAPIKey(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.RegenerateAPIKey = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.UsageSummary(ctx, ProjectUsageSummaryRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.UsageSummary = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Projects.UsageByEntity(ctx, "id_1", ProjectUsageEntityRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Projects.UsageByEntity = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ListSessionConfigs(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ListSessionConfigs = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.CreateSessionConfig(ctx, SessionConfigCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.CreateSessionConfig = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.GetSessionConfig(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.GetSessionConfig = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.UpdateSessionConfig(ctx, "id_1", SessionConfigUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.UpdateSessionConfig = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.CreateSession(ctx, RouterSessionCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.CreateSession = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.DeleteSession(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.DeleteSession = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.GetSession(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.GetSession = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.UpdateSession(ctx, "id_1", RouterSessionUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.UpdateSession = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.AttachSession(ctx, "id_1", RouterAttachRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.AttachSession = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ConfigHistory(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ConfigHistory = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.Execute(ctx, "id_1", RouterExecuteRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.Execute = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ExecuteMeta(ctx, "id_1", RouterExecuteMetaRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ExecuteMeta = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.LinkAccount(ctx, "id_1", RouterLinkRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.LinkAccount = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.DeleteMountItem(ctx, "id_1", "id_1", MountDeleteRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.DeleteMountItem = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.MountDownloadURL(ctx, "id_1", "id_1", MountDownloadRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.MountDownloadURL = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ListMountItems(ctx, "id_1", "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ListMountItems = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.MountUploadURL(ctx, "id_1", "id_1", MountUploadRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.MountUploadURL = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ProxyExecute(ctx, "id_1", RouterProxyRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ProxyExecute = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.SearchTools(ctx, "id_1", RouterSearchRequest{Queries: []RouterSearchRequestQueriesItem{{UseCase: "find"}}}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.SearchTools = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ListToolkits(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ListToolkits = %v, want ErrServer", err)
	}
	if _, _, err := errClient.ToolRouter.ListTools(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.ToolRouter.ListTools = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.CreateCustom(ctx, CustomToolkitCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.CreateCustom = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.SyncCustom(ctx, CustomToolkitSyncRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.SyncCustom = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.UpsertCustom(ctx, CustomToolkitUpsertRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.UpsertCustom = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.DeleteCustom(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.DeleteCustom = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.UpdateCustom(ctx, "id_1", CustomToolkitUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.UpdateCustom = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.Categories(ctx); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.Categories = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.Changelog(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.Changelog = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.ListMulti(ctx, ToolkitMultiRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.ListMulti = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.Get(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.ListScopes(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.ListScopes = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.ScopeCoverage(ctx, "id_1", ScopeCoverageRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.ScopeCoverage = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.ScopeGrantContext(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.ScopeGrantContext = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Toolkits.RecommendScopes(ctx, "id_1", RecommendScopesRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Toolkits.RecommendScopes = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.Enum(ctx); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.Enum = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.ProxyExecute(ctx, ToolProxyRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.ProxyExecute = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.Execute(ctx, "id_1", ToolExecuteRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.Execute = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.GenerateInput(ctx, "id_1", ToolInputRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.GenerateInput = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.RequiredScopes(ctx, ToolScopesRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.RequiredScopes = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Tools.Get(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Tools.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.ListActive(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.ListActive = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.DeleteInstance(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.DeleteInstance = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.UpdateInstance(ctx, "id_1", TriggerUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.UpdateInstance = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.UpsertInstance(ctx, "id_1", TriggerUpsertRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.UpsertInstance = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.ListTypes(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.ListTypes = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.EnumTypes(ctx); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.EnumTypes = %v, want ErrServer", err)
	}
	if _, _, err := errClient.Triggers.GetType(ctx, "id_1", nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.Triggers.GetType = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookEndpoints.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookEndpoints.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookEndpoints.Create(ctx, WebhookEndpointCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookEndpoints.Create = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookEndpoints.Get(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookEndpoints.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookEndpoints.Update(ctx, "id_1", WebhookEndpointUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookEndpoints.Update = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookEndpoints.Rotate(ctx, "id_1", WebhookEndpointRotateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookEndpoints.Rotate = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.List(ctx, nil); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.List = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.Create(ctx, WebhookSubCreateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.Create = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.EventTypes(ctx); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.EventTypes = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.Delete(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.Delete = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.Get(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.Get = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.Update(ctx, "id_1", WebhookSubUpdateRequest{}); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.Update = %v, want ErrServer", err)
	}
	if _, _, err := errClient.WebhookSubscriptions.RotateSecret(ctx, "id_1"); !errors.Is(err, ErrServer) {
		t.Errorf("errClient.WebhookSubscriptions.RotateSecret = %v, want ErrServer", err)
	}

	// Exercise all cursor-paginated iterators.
	for _, err := range c.AuthConfigs.All(ctx, nil) {
		if err != nil {
			t.Errorf("AuthConfigs.All(nil) error = %v", err)
		}
	}
	for _, err := range c.AuthConfigs.All(ctx, &AuthConfigListOptions{}) {
		if err != nil {
			t.Errorf("AuthConfigs.All(opts) error = %v", err)
		}
	}
	for _, err := range c.ConnectedAccounts.All(ctx, nil) {
		if err != nil {
			t.Errorf("ConnectedAccounts.All(nil) error = %v", err)
		}
	}
	for _, err := range c.ConnectedAccounts.All(ctx, &ConnectedAccountListOptions{}) {
		if err != nil {
			t.Errorf("ConnectedAccounts.All(opts) error = %v", err)
		}
	}
	for _, err := range c.Files.All(ctx, nil) {
		if err != nil {
			t.Errorf("Files.All(nil) error = %v", err)
		}
	}
	for _, err := range c.Files.All(ctx, &FileListOptions{}) {
		if err != nil {
			t.Errorf("Files.All(opts) error = %v", err)
		}
	}
	for _, err := range c.Toolkits.All(ctx, nil) {
		if err != nil {
			t.Errorf("Toolkits.All(nil) error = %v", err)
		}
	}
	for _, err := range c.Toolkits.All(ctx, &ToolkitListOptions{}) {
		if err != nil {
			t.Errorf("Toolkits.All(opts) error = %v", err)
		}
	}
	for _, err := range c.Tools.All(ctx, nil) {
		if err != nil {
			t.Errorf("Tools.All(nil) error = %v", err)
		}
	}
	for _, err := range c.Tools.All(ctx, &ToolListOptions{}) {
		if err != nil {
			t.Errorf("Tools.All(opts) error = %v", err)
		}
	}
	for _, err := range c.Triggers.AllActive(ctx, nil) {
		if err != nil {
			t.Errorf("Triggers.AllActive(nil) error = %v", err)
		}
	}
	for _, err := range c.Triggers.AllActive(ctx, &ActiveTriggerListOptions{}) {
		if err != nil {
			t.Errorf("Triggers.AllActive(opts) error = %v", err)
		}
	}
	for _, err := range c.Triggers.AllTypes(ctx, nil) {
		if err != nil {
			t.Errorf("Triggers.AllTypes(nil) error = %v", err)
		}
	}
	for _, err := range c.Triggers.AllTypes(ctx, &TriggerTypeListOptions{}) {
		if err != nil {
			t.Errorf("Triggers.AllTypes(opts) error = %v", err)
		}
	}
	for _, err := range c.WebhookSubscriptions.All(ctx, nil) {
		if err != nil {
			t.Errorf("WebhookSubscriptions.All(nil) error = %v", err)
		}
	}
	for _, err := range c.WebhookSubscriptions.All(ctx, &WebhookSubListOptions{}) {
		if err != nil {
			t.Errorf("WebhookSubscriptions.All(opts) error = %v", err)
		}
	}
}

// TestAllQueryOptionEncoders verifies every query options struct encodes all
// populated fields into URL query parameters.
func TestAllQueryOptionEncoders(t *testing.T) {
	t.Parallel()
	truth := true
	_ = truth
	{
		var nilOpts *AuthConfigListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("AuthConfigListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &AuthConfigListOptions{
			IsComposioManaged: "v",
			ToolkitSlug:       "v",
			DeprecatedAppID:   "v",
			DeprecatedStatus:  "v",
			ShowDisabled:      &truth,
			Search:            "v",
			Limit:             10,
			Cursor:            "v",
		}
		if q := opts.toQuery(); len(q) != 8 {
			t.Errorf("AuthConfigListOptions.toQuery() len = %d, want 8", len(q))
		}
	}
	{
		var nilOpts *AuthConfigDeleteOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("AuthConfigDeleteOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &AuthConfigDeleteOptions{
			RevokeOnDelete: &truth,
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("AuthConfigDeleteOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *ConnectedAccountListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ConnectedAccountListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ConnectedAccountListOptions{
			ToolkitSlugs:        []string{"a", "b"},
			Statuses:            []string{"a", "b"},
			Cursor:              "v",
			Limit:               10,
			UserIDs:             []string{"a", "b"},
			AuthConfigIDs:       []string{"a", "b"},
			ConnectedAccountIDs: []string{"a", "b"},
			OrderBy:             "v",
			OrderDirection:      "v",
			AccountType:         "v",
		}
		if q := opts.toQuery(); len(q) != 10 {
			t.Errorf("ConnectedAccountListOptions.toQuery() len = %d, want 10", len(q))
		}
	}
	{
		var nilOpts *ConnectedAccountDeleteOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ConnectedAccountDeleteOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ConnectedAccountDeleteOptions{
			RevokeOnDelete: &truth,
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("ConnectedAccountDeleteOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *AccountRefreshOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("AccountRefreshOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &AccountRefreshOptions{
			RedirectURL: "v",
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("AccountRefreshOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *FileListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("FileListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &FileListOptions{
			ToolkitSlug: "v",
			ToolSlug:    "v",
			Limit:       10,
			Cursor:      "v",
		}
		if q := opts.toQuery(); len(q) != 4 {
			t.Errorf("FileListOptions.toQuery() len = %d, want 4", len(q))
		}
	}
	{
		var nilOpts *MCPAppListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("MCPAppListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &MCPAppListOptions{
			Name:           "v",
			Toolkits:       "v",
			AuthConfigIDs:  "v",
			OrderBy:        "v",
			OrderDirection: "v",
			PageNo:         10,
			Limit:          10,
		}
		if q := opts.toQuery(); len(q) != 7 {
			t.Errorf("MCPAppListOptions.toQuery() len = %d, want 7", len(q))
		}
	}
	{
		var nilOpts *MCPServerListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("MCPServerListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &MCPServerListOptions{
			Name:           "v",
			Toolkits:       "v",
			AuthConfigIDs:  "v",
			OrderBy:        "v",
			OrderDirection: "v",
			PageNo:         10,
			Limit:          10,
		}
		if q := opts.toQuery(); len(q) != 7 {
			t.Errorf("MCPServerListOptions.toQuery() len = %d, want 7", len(q))
		}
	}
	{
		var nilOpts *MCPInstanceListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("MCPInstanceListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &MCPInstanceListOptions{
			PageNo:         10,
			Limit:          10,
			Search:         "v",
			OrderBy:        "v",
			OrderDirection: "v",
		}
		if q := opts.toQuery(); len(q) != 5 {
			t.Errorf("MCPInstanceListOptions.toQuery() len = %d, want 5", len(q))
		}
	}
	{
		var nilOpts *OrgListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("OrgListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &OrgListOptions{
			Limit:  10,
			Cursor: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("OrgListOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *OwnedProjectListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("OwnedProjectListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &OwnedProjectListOptions{
			Limit:  10,
			Cursor: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("OwnedProjectListOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *ProjectKeyListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ProjectKeyListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ProjectKeyListOptions{
			Cursor: "v",
			Limit:  10,
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("ProjectKeyListOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *ProjectDeleteOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ProjectDeleteOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ProjectDeleteOptions{
			RevokeOnDelete: &truth,
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("ProjectDeleteOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *ProjectListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ProjectListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ProjectListOptions{
			ListAllOrgProjects: &truth,
			Limit:              10,
			Cursor:             "v",
		}
		if q := opts.toQuery(); len(q) != 3 {
			t.Errorf("ProjectListOptions.toQuery() len = %d, want 3", len(q))
		}
	}
	{
		var nilOpts *SessionConfigListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("SessionConfigListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &SessionConfigListOptions{
			Cursor:          "v",
			Limit:           10,
			Archived:        &truth,
			IncludeArchived: &truth,
			IncludeSummary:  &truth,
		}
		if q := opts.toQuery(); len(q) != 5 {
			t.Errorf("SessionConfigListOptions.toQuery() len = %d, want 5", len(q))
		}
	}
	{
		var nilOpts *RouterHistoryOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("RouterHistoryOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &RouterHistoryOptions{
			Limit:  10,
			Cursor: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("RouterHistoryOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *MountItemListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("MountItemListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &MountItemListOptions{
			Cursor:              "v",
			Limit:               10,
			MountRelativePrefix: "v",
		}
		if q := opts.toQuery(); len(q) != 3 {
			t.Errorf("MountItemListOptions.toQuery() len = %d, want 3", len(q))
		}
	}
	{
		var nilOpts *RouterToolkitListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("RouterToolkitListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &RouterToolkitListOptions{
			Limit:       10,
			Cursor:      "v",
			Toolkits:    []string{"a", "b"},
			IsConnected: &truth,
			Search:      "v",
		}
		if q := opts.toQuery(); len(q) != 5 {
			t.Errorf("RouterToolkitListOptions.toQuery() len = %d, want 5", len(q))
		}
	}
	{
		var nilOpts *RouterToolListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("RouterToolListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &RouterToolListOptions{
			Limit:  10,
			Cursor: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("RouterToolListOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *CustomToolkitDeleteOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("CustomToolkitDeleteOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &CustomToolkitDeleteOptions{
			RevokeOnDelete: &truth,
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("CustomToolkitDeleteOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *ToolkitListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ToolkitListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ToolkitListOptions{
			Category:          "v",
			ManagedBy:         "v",
			Type:              "v",
			SortBy:            "v",
			IncludeDeprecated: &truth,
			Search:            "v",
			UserID:            "v",
			Limit:             10,
			Cursor:            "v",
		}
		if q := opts.toQuery(); len(q) != 9 {
			t.Errorf("ToolkitListOptions.toQuery() len = %d, want 9", len(q))
		}
	}
	{
		var nilOpts *ToolkitChangelogOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ToolkitChangelogOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ToolkitChangelogOptions{
			UserID: "v",
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("ToolkitChangelogOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *ToolkitOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ToolkitOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ToolkitOptions{
			Version: "v",
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("ToolkitOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *ToolkitScopesOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ToolkitScopesOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ToolkitScopesOptions{
			AuthScheme:     "v",
			ToolkitVersion: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("ToolkitScopesOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *ScopeGrantContextOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ScopeGrantContextOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ScopeGrantContextOptions{
			AuthScheme:     "v",
			ToolkitVersion: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("ScopeGrantContextOptions.toQuery() len = %d, want 2", len(q))
		}
	}
	{
		var nilOpts *ToolListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ToolListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ToolListOptions{
			ToolkitSlug:       "v",
			ToolSlugs:         "v",
			AuthConfigIDs:     "v",
			Important:         "v",
			Tags:              []string{"a", "b"},
			Scopes:            []string{"a", "b"},
			Query:             "v",
			Search:            "v",
			IncludeDeprecated: &truth,
			IncludePricing:    &truth,
			ToolkitVersions:   "v",
			UserID:            "v",
			Limit:             10,
			Cursor:            "v",
		}
		if q := opts.toQuery(); len(q) != 14 {
			t.Errorf("ToolListOptions.toQuery() len = %d, want 14", len(q))
		}
	}
	{
		var nilOpts *ToolOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ToolOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ToolOptions{
			IncludePricing:  &truth,
			Version:         "v",
			ToolkitVersions: "v",
		}
		if q := opts.toQuery(); len(q) != 3 {
			t.Errorf("ToolOptions.toQuery() len = %d, want 3", len(q))
		}
	}
	{
		var nilOpts *ActiveTriggerListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("ActiveTriggerListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &ActiveTriggerListOptions{
			UserIDs:                         []string{"a", "b"},
			ConnectedAccountIDs:             []string{"a", "b"},
			AuthConfigIDs:                   []string{"a", "b"},
			TriggerIDs:                      []string{"a", "b"},
			TriggerNames:                    []string{"a", "b"},
			ConnectedAccountIDsAlt:          []string{"a", "b"},
			AuthConfigIDsAlt:                []string{"a", "b"},
			TriggerIDsAlt:                   []string{"a", "b"},
			ShowDisabled:                    &truth,
			TriggerNamesAlt:                 []string{"a", "b"},
			ShowDisabledAlt:                 &truth,
			DeprecatedConnectedAccountUUIDs: []string{"a", "b"},
			DeprecatedAuthConfigUUIDs:       []string{"a", "b"},
			Limit:                           10,
			Cursor:                          "v",
		}
		if q := opts.toQuery(); len(q) != 15 {
			t.Errorf("ActiveTriggerListOptions.toQuery() len = %d, want 15", len(q))
		}
	}
	{
		var nilOpts *TriggerTypeListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("TriggerTypeListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &TriggerTypeListOptions{
			ToolkitSlugs:    []string{"a", "b"},
			ToolkitVersions: "v",
			Limit:           10,
			Cursor:          "v",
		}
		if q := opts.toQuery(); len(q) != 4 {
			t.Errorf("TriggerTypeListOptions.toQuery() len = %d, want 4", len(q))
		}
	}
	{
		var nilOpts *TriggerTypeOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("TriggerTypeOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &TriggerTypeOptions{
			ToolkitVersions: "v",
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("TriggerTypeOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *WebhookEndpointListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("WebhookEndpointListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &WebhookEndpointListOptions{
			ToolkitSlug: "v",
		}
		if q := opts.toQuery(); len(q) != 1 {
			t.Errorf("WebhookEndpointListOptions.toQuery() len = %d, want 1", len(q))
		}
	}
	{
		var nilOpts *WebhookSubListOptions
		if q := nilOpts.toQuery(); q != nil {
			t.Errorf("WebhookSubListOptions(nil).toQuery() = %v, want nil", q)
		}
		opts := &WebhookSubListOptions{
			Limit:  10,
			Cursor: "v",
		}
		if q := opts.toQuery(); len(q) != 2 {
			t.Errorf("WebhookSubListOptions.toQuery() len = %d, want 2", len(q))
		}
	}
}

// TestAllResourceStructsPreserveExtraAndNull verifies that every resource
// struct with Extra preserves unknown top-level JSON fields on round-trip and
// accepts JSON null without error.
func TestAllResourceStructsPreserveExtraAndNull(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"unknown_extra_field":"kept_value"}`)
	{
		var v RevokeAPIKeyResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RevokeAPIKeyResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RevokeAPIKeyResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RevokeAPIKeyResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionInfoResponseAPIKey
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionInfoResponseAPIKey null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionInfoResponseAPIKey unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionInfoResponseAPIKey marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionInfoResponseOrgMember
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionInfoResponseOrgMember null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionInfoResponseOrgMember unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionInfoResponseOrgMember marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionInfoResponseProject
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionInfoResponseProject null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionInfoResponseProject unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionInfoResponseProject marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionInfoResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionInfoResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionInfoResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionInfoResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfigSummary
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfigSummary null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfigSummary unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfigSummary marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfigCreateResponseAuthConfig
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfigCreateResponseAuthConfig null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfigCreateResponseAuthConfig unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfigCreateResponseAuthConfig marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfigCreateResponseToolkit
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfigCreateResponseToolkit null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfigCreateResponseToolkit unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfigCreateResponseToolkit marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v CustomToolkitUpsertResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("CustomToolkitUpsertResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("CustomToolkitUpsertResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("CustomToolkitUpsertResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfigCreateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfigCreateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfigCreateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfigCreateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfigDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfigDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfigDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfigDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfig
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfig null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfig unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfig marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AuthConfigUpdateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AuthConfigUpdateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AuthConfigUpdateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AuthConfigUpdateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ConnectedAccountSummary
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ConnectedAccountSummary null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ConnectedAccountSummary unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ConnectedAccountSummary marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ConnectedAccountCreateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ConnectedAccountCreateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ConnectedAccountCreateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ConnectedAccountCreateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v CompleteAuthResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("CompleteAuthResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("CompleteAuthResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("CompleteAuthResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ConnectLinkResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ConnectLinkResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ConnectLinkResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ConnectLinkResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SuccessResult
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SuccessResult null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SuccessResult unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SuccessResult marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ConnectedAccountDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ConnectedAccountDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ConnectedAccountDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ConnectedAccountDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ConnectedAccount
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ConnectedAccount null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ConnectedAccount unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ConnectedAccount marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ConnectedAccountUpdateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ConnectedAccountUpdateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ConnectedAccountUpdateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ConnectedAccountUpdateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AccountRefreshResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AccountRefreshResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AccountRefreshResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AccountRefreshResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AccountRevokeResponseConnectedAccount
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AccountRevokeResponseConnectedAccount null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AccountRevokeResponseConnectedAccount unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AccountRevokeResponseConnectedAccount marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v AccountRevokeResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("AccountRevokeResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("AccountRevokeResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("AccountRevokeResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v CustomToolkitCreateResponseConnectLink
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("CustomToolkitCreateResponseConnectLink null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("CustomToolkitCreateResponseConnectLink unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("CustomToolkitCreateResponseConnectLink marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v CustomToolkitCreateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("CustomToolkitCreateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("CustomToolkitCreateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("CustomToolkitCreateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v CustomToolkitSyncResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("CustomToolkitSyncResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("CustomToolkitSyncResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("CustomToolkitSyncResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v CustomToolkitDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("CustomToolkitDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("CustomToolkitDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("CustomToolkitDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v FileEntry
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("FileEntry null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("FileEntry unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("FileEntry marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v FileUploadResponseMetadata
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("FileUploadResponseMetadata null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("FileUploadResponseMetadata unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("FileUploadResponseMetadata marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v FileUploadResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("FileUploadResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("FileUploadResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("FileUploadResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v KeyringTransferKeysResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("KeyringTransferKeysResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("KeyringTransferKeysResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("KeyringTransferKeysResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ExecutionLogQueryResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ExecutionLogQueryResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ExecutionLogQueryResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ExecutionLogQueryResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ExecutionLogContext
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ExecutionLogContext null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ExecutionLogContext unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ExecutionLogContext marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ExecutionLogSource
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ExecutionLogSource null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ExecutionLogSource unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ExecutionLogSource marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ExecutionLogTimings
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ExecutionLogTimings null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ExecutionLogTimings unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ExecutionLogTimings marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ExecutionLog
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ExecutionLog null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ExecutionLog unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ExecutionLog marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPAppListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPAppListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPAppListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPAppListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPServerListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPServerListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPServerListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPServerListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPCustomCreateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPCustomCreateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPCustomCreateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPCustomCreateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPGenerateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPGenerateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPGenerateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPGenerateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPInstanceListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPInstanceListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPInstanceListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPInstanceListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPInstanceDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPInstanceDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPInstanceDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPInstanceDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPServerDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPServerDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPServerDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPServerDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MCPServer
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MCPServer null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MCPServer unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MCPServer marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v OrgListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("OrgListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("OrgListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("OrgListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v OwnedProjectListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("OwnedProjectListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("OwnedProjectListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("OwnedProjectListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectCreateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectCreateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectCreateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectCreateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectKeyListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectKeyListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectKeyListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectKeyListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectAPIKeyPolicy
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectAPIKeyPolicy null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectAPIKeyPolicy unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectAPIKeyPolicy marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectAPIKey
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectAPIKey null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectAPIKey unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectAPIKey marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectConfig
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectConfig null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectConfig unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectConfig marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v Project
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("Project null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("Project unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("Project marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectUpdateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectUpdateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectUpdateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectUpdateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ProjectKeyRegenResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ProjectKeyRegenResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ProjectKeyRegenResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ProjectKeyRegenResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v UsageSummary
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("UsageSummary null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("UsageSummary unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("UsageSummary marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v UsageByEntity
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("UsageByEntity null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("UsageByEntity unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("UsageByEntity marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionConfigListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionConfigListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionConfigListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionConfigListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionConfigSettings
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionConfigSettings null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionConfigSettings unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionConfigSettings marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v SessionConfig
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("SessionConfig null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("SessionConfig unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("SessionConfig marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSessionConfig
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSessionConfig null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSessionConfig unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSessionConfig marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSessionExperimental
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSessionExperimental null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSessionExperimental unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSessionExperimental marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSessionMCP
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSessionMCP null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSessionMCP unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSessionMCP marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSession
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSession null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSession unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSession marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSessionDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSessionDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSessionDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSessionDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterHistoryItem
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterHistoryItem null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterHistoryItem unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterHistoryItem marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterExecuteResponseInstantCharge
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterExecuteResponseInstantCharge null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterExecuteResponseInstantCharge unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterExecuteResponseInstantCharge marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterExecuteResponseReason
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterExecuteResponseReason null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterExecuteResponseReason unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterExecuteResponseReason marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterExecuteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterExecuteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterExecuteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterExecuteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterLinkResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterLinkResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterLinkResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterLinkResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MountDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MountDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MountDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MountDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MountDownloadResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MountDownloadResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MountDownloadResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MountDownloadResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MountItemListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MountItemListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MountItemListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MountItemListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v MountUploadResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("MountUploadResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("MountUploadResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("MountUploadResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterProxyResponseBinaryData
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterProxyResponseBinaryData null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterProxyResponseBinaryData unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterProxyResponseBinaryData marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterProxyResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterProxyResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterProxyResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterProxyResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSearchResponseSession
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSearchResponseSession null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSearchResponseSession unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSearchResponseSession marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSearchResponseTimeInfo
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSearchResponseTimeInfo null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSearchResponseTimeInfo unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSearchResponseTimeInfo marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterSearchResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterSearchResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterSearchResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterSearchResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterToolkit
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterToolkit null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterToolkit unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterToolkit marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RouterTool
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RouterTool null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RouterTool unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RouterTool marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolkitSummary
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolkitSummary null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolkitSummary unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolkitSummary marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolkitChangelogResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolkitChangelogResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolkitChangelogResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolkitChangelogResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolkitDeprecated
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolkitDeprecated null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolkitDeprecated unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolkitDeprecated marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolkitMeta
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolkitMeta null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolkitMeta unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolkitMeta marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v Toolkit
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("Toolkit null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("Toolkit unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("Toolkit marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolkitScopesResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolkitScopesResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolkitScopesResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolkitScopesResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ScopeCoverageResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ScopeCoverageResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ScopeCoverageResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ScopeCoverageResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ScopeGrantContextResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ScopeGrantContextResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ScopeGrantContextResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ScopeGrantContextResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RecommendScopesResponseScopes
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RecommendScopesResponseScopes null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RecommendScopesResponseScopes unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RecommendScopesResponseScopes marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v RecommendScopesResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("RecommendScopesResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("RecommendScopesResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("RecommendScopesResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolSummary
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolSummary null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolSummary unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolSummary marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolProxyResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolProxyResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolProxyResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolProxyResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolExecuteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolExecuteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolExecuteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolExecuteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolInputResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolInputResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolInputResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolInputResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v ToolScopesResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("ToolScopesResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("ToolScopesResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("ToolScopesResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v TriggerInstance
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("TriggerInstance null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("TriggerInstance unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("TriggerInstance marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v TriggerDeleteResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("TriggerDeleteResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("TriggerDeleteResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("TriggerDeleteResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v TriggerUpdateResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("TriggerUpdateResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("TriggerUpdateResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("TriggerUpdateResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v TriggerUpsertResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("TriggerUpsertResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("TriggerUpsertResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("TriggerUpsertResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v TriggerTypeSummary
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("TriggerTypeSummary null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("TriggerTypeSummary unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("TriggerTypeSummary marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v WebhookEndpointListResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("WebhookEndpointListResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("WebhookEndpointListResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("WebhookEndpointListResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v WebhookEndpoint
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("WebhookEndpoint null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("WebhookEndpoint unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("WebhookEndpoint marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v WebhookSubscription
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("WebhookSubscription null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("WebhookSubscription unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("WebhookSubscription marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v WebhookEventTypesResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("WebhookEventTypesResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("WebhookEventTypesResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("WebhookEventTypesResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
	{
		var v WebhookRotateSecretResponse
		if err := json.Unmarshal([]byte("null"), &v); err != nil {
			t.Errorf("WebhookRotateSecretResponse null unmarshal: %v", err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Errorf("WebhookRotateSecretResponse unmarshal: %v", err)
		}
		b, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(b), "kept_value") {
			t.Errorf("WebhookRotateSecretResponse marshal lost Extra: %s (%v)", b, err)
		}
	}
}

// TestRealisticComposioPayloads verifies decoding realistic Composio Platform
// API v3.1 payloads modeled after the official documentation using fictional data.
func TestRealisticComposioPayloads(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v3.1/connected_accounts/link":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"connected_account_id":"ca_demo_9911","redirect_url":"https://backend.composio.dev/api/v3/toolkits/auth/callback?state=demo","expires_at":"2027-01-01T12:00:00Z","link_token":"lt_demo_secret_token_123456"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v3.1/tools/execute/GMAIL_FETCH_EMAILS":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_gmail_demo_1","data":{"messages":[{"id":"msg_1"}]}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(WithBaseURL(srv.URL), WithAPIKey(NewSecret("ak_demo_123456")), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	link, _, err := c.ConnectedAccounts.Link(t.Context(), ConnectLinkRequest{AuthConfigID: "ac_gmail_custom", UserID: "user_demo_1"})
	if err != nil {
		t.Fatalf("ConnectedAccounts.Link() error = %v", err)
	}
	if link.ConnectedAccountID != "ca_demo_9911" || link.LinkToken.Reveal() != "lt_demo_secret_token_123456" || link.LinkToken.String() != "[REDACTED]" {
		t.Fatalf("link = %+v", link)
	}
	execRes, _, err := c.Tools.Execute(t.Context(), "GMAIL_FETCH_EMAILS", ToolExecuteRequest{ConnectedAccountID: "ca_demo_9911", Version: "20261225_00"})
	if err != nil || !execRes.Successful || execRes.LogID != "log_gmail_demo_1" {
		t.Fatalf("Execute() = %+v, %v", execRes, err)
	}
}
