package composio_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TestOpenAPIFieldsReflection proves that every body, query, and 2xx response
// field declared in openapi/openapi.json (including nested objects) is present
// as a typed Go struct field on the operation's request/response types, and
// that raw JSON types (json.RawMessage, map[string]any, any) are rejected
// whenever the OpenAPI schema defines properties.
func TestOpenAPIFieldsReflection(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	// operationBinding pairs each OpenAPI operation with its Go request and
	// response types.
	type operationBinding struct {
		// method is the lowercase OpenAPI HTTP method.
		method string
		// path is the OpenAPI path template.
		path string
		// bodyType is the Go type marshaled as the JSON request body, if any.
		bodyType reflect.Type
		// queryNames lists the query parameter names accepted by the operation.
		queryNames []string
		// respType is the Go type decoded from 2xx responses, if any.
		respType reflect.Type
	}

	bindings := []operationBinding{
		{
			method:   "post",
			path:     "/api/v3.1/api_key_revocation",
			bodyType: reflect.TypeFor[composio.RevokeAPIKeyRequest](),
			respType: reflect.TypeFor[composio.RevokeAPIKeyResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/auth/session/info",
			respType: reflect.TypeFor[composio.SessionInfoResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/auth_configs",
			queryNames: []string{"is_composio_managed", "toolkit_slug", "deprecated_app_id", "deprecated_status", "show_disabled", "search", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.AuthConfigSummary]](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/auth_configs",
			bodyType: reflect.TypeFor[composio.AuthConfigCreateRequest](),
			respType: reflect.TypeFor[composio.AuthConfigCreateResponse](),
		},
		{
			method:     "delete",
			path:       "/api/v3.1/auth_configs/{nanoid}",
			queryNames: []string{"revoke_on_delete"},
			respType:   reflect.TypeFor[composio.AuthConfigDeleteResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/auth_configs/{nanoid}",
			respType: reflect.TypeFor[composio.AuthConfig](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/auth_configs/{nanoid}",
			bodyType: reflect.TypeFor[composio.AuthConfigUpdateRequest](),
			respType: reflect.TypeFor[composio.AuthConfigUpdateResponse](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/auth_configs/{nanoid}/{status}",
			respType: reflect.TypeFor[composio.AuthConfigUpdateResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/connected_accounts",
			queryNames: []string{"toolkit_slugs", "statuses", "cursor", "limit", "user_ids", "auth_config_ids", "connected_account_ids", "order_by", "order_direction", "account_type"},
			respType:   reflect.TypeFor[composio.Page[composio.ConnectedAccountSummary]](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/connected_accounts",
			bodyType: reflect.TypeFor[composio.ConnectedAccountCreateRequest](),
			respType: reflect.TypeFor[composio.ConnectedAccountCreateResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/connected_accounts/complete_auth",
			bodyType: reflect.TypeFor[composio.CompleteAuthRequest](),
			respType: reflect.TypeFor[composio.CompleteAuthResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/connected_accounts/link",
			bodyType: reflect.TypeFor[composio.ConnectLinkRequest](),
			respType: reflect.TypeFor[composio.ConnectLinkResponse](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/connected_accounts/{nanoId}/status",
			bodyType: reflect.TypeFor[composio.AccountStatusRequest](),
			respType: reflect.TypeFor[composio.SuccessResult](),
		},
		{
			method:     "delete",
			path:       "/api/v3.1/connected_accounts/{nanoid}",
			queryNames: []string{"revoke_on_delete"},
			respType:   reflect.TypeFor[composio.ConnectedAccountDeleteResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/connected_accounts/{nanoid}",
			respType: reflect.TypeFor[composio.ConnectedAccount](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/connected_accounts/{nanoid}",
			bodyType: reflect.TypeFor[composio.ConnectedAccountUpdateRequest](),
			respType: reflect.TypeFor[composio.ConnectedAccountUpdateResponse](),
		},
		{
			method:     "post",
			path:       "/api/v3.1/connected_accounts/{nanoid}/refresh",
			queryNames: []string{"redirect_url"},
			bodyType:   reflect.TypeFor[composio.AccountRefreshRequest](),
			respType:   reflect.TypeFor[composio.AccountRefreshResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/connected_accounts/{nanoid}/revoke",
			respType: reflect.TypeFor[composio.AccountRevokeResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/custom/toolkits",
			bodyType: reflect.TypeFor[composio.CustomToolkitCreateRequest](),
			respType: reflect.TypeFor[composio.CustomToolkitCreateResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/custom/toolkits/sync",
			bodyType: reflect.TypeFor[composio.CustomToolkitSyncRequest](),
			respType: reflect.TypeFor[composio.CustomToolkitSyncResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/custom/toolkits/upsert",
			bodyType: reflect.TypeFor[composio.CustomToolkitUpsertRequest](),
			respType: reflect.TypeFor[composio.CustomToolkitUpsertResponse](),
		},
		{
			method:     "delete",
			path:       "/api/v3.1/custom/toolkits/{slug}",
			queryNames: []string{"revoke_on_delete"},
			respType:   reflect.TypeFor[composio.CustomToolkitDeleteResponse](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/custom/toolkits/{slug}",
			bodyType: reflect.TypeFor[composio.CustomToolkitUpdateRequest](),
			respType: reflect.TypeFor[composio.SuccessResult](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/files/list",
			queryNames: []string{"toolkit_slug", "tool_slug", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.FileEntry]](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/files/upload/request",
			bodyType: reflect.TypeFor[composio.FileUploadRequest](),
			respType: reflect.TypeFor[composio.FileUploadResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/keyring/transfer_keys",
			respType: reflect.TypeFor[composio.KeyringTransferKeysResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/logs/tool_execution",
			bodyType: reflect.TypeFor[composio.ExecutionLogQueryRequest](),
			respType: reflect.TypeFor[composio.ExecutionLogQueryResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/logs/tool_execution/{id}",
			respType: reflect.TypeFor[composio.ExecutionLog](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/mcp/app/{appKey}",
			queryNames: []string{"name", "toolkits", "auth_config_ids", "order_by", "order_direction", "page_no", "limit"},
			respType:   reflect.TypeFor[composio.MCPAppListResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/mcp/servers",
			queryNames: []string{"name", "toolkits", "auth_config_ids", "order_by", "order_direction", "page_no", "limit"},
			respType:   reflect.TypeFor[composio.MCPServerListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/mcp/servers",
			bodyType: reflect.TypeFor[composio.MCPServerCreateRequest](),
			respType: reflect.TypeFor[composio.MCPServer](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/mcp/servers/custom",
			bodyType: reflect.TypeFor[composio.MCPCustomCreateRequest](),
			respType: reflect.TypeFor[composio.MCPCustomCreateResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/mcp/servers/generate",
			bodyType: reflect.TypeFor[composio.MCPGenerateRequest](),
			respType: reflect.TypeFor[composio.MCPGenerateResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/mcp/servers/{serverId}/instances",
			queryNames: []string{"page_no", "limit", "search", "order_by", "order_direction"},
			respType:   reflect.TypeFor[composio.MCPInstanceListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/mcp/servers/{serverId}/instances",
			bodyType: reflect.TypeFor[composio.MCPInstanceCreateRequest](),
			respType: reflect.TypeFor[composio.MCPInstance](),
		},
		{
			method:   "delete",
			path:     "/api/v3.1/mcp/servers/{serverId}/instances/{instanceId}",
			respType: reflect.TypeFor[composio.MCPInstanceDeleteResponse](),
		},
		{
			method:   "delete",
			path:     "/api/v3.1/mcp/{id}",
			respType: reflect.TypeFor[composio.MCPServerDeleteResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/mcp/{id}",
			respType: reflect.TypeFor[composio.MCPServer](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/mcp/{id}",
			bodyType: reflect.TypeFor[composio.MCPServerUpdateRequest](),
			respType: reflect.TypeFor[composio.MCPServer](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/org/list",
			queryNames: []string{"limit", "cursor"},
			respType:   reflect.TypeFor[composio.OrgListResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/org/owner/project/list",
			queryNames: []string{"limit", "cursor"},
			respType:   reflect.TypeFor[composio.OwnedProjectListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/org/owner/project/new",
			bodyType: reflect.TypeFor[composio.ProjectCreateRequest](),
			respType: reflect.TypeFor[composio.ProjectCreateResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/org/owner/project/{id}/api_keys",
			queryNames: []string{"cursor", "limit"},
			respType:   reflect.TypeFor[composio.ProjectKeyListResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}",
			respType: reflect.TypeFor[composio.ProjectAPIKey](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}",
			bodyType: reflect.TypeFor[composio.ProjectKeyUpdateRequest](),
			respType: reflect.TypeFor[composio.ProjectAPIKey](),
		},
		{
			method:     "delete",
			path:       "/api/v3.1/org/owner/project/{nano_id}",
			queryNames: []string{"revoke_on_delete"},
			respType:   reflect.TypeFor[composio.ProjectDeleteResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/org/owner/project/{nano_id}",
			respType: reflect.TypeFor[composio.Project](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/org/owner/project/{nano_id}",
			bodyType: reflect.TypeFor[composio.ProjectUpdateRequest](),
			respType: reflect.TypeFor[composio.ProjectUpdateResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/org/owner/project/{nano_id}/regenerate_api_key",
			respType: reflect.TypeFor[composio.ProjectKeyRegenResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/org/project/list",
			queryNames: []string{"list_all_org_projects", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.ProjectListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/org/usage/summary",
			bodyType: reflect.TypeFor[composio.OrgUsageSummaryRequest](),
			respType: reflect.TypeFor[composio.UsageSummary](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/org/usage/{entity_type}",
			bodyType: reflect.TypeFor[composio.OrgUsageEntityRequest](),
			respType: reflect.TypeFor[composio.UsageByEntity](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/project/usage/summary",
			bodyType: reflect.TypeFor[composio.ProjectUsageSummaryRequest](),
			respType: reflect.TypeFor[composio.UsageSummary](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/project/usage/{entity_type}",
			bodyType: reflect.TypeFor[composio.ProjectUsageEntityRequest](),
			respType: reflect.TypeFor[composio.UsageByEntity](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/session_configs",
			queryNames: []string{"cursor", "limit", "archived", "include_archived", "include_summary"},
			respType:   reflect.TypeFor[composio.SessionConfigListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/session_configs",
			bodyType: reflect.TypeFor[composio.SessionConfigCreateRequest](),
			respType: reflect.TypeFor[composio.SessionConfig](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/session_configs/{session_config_id}",
			respType: reflect.TypeFor[composio.SessionConfig](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/session_configs/{session_config_id}",
			bodyType: reflect.TypeFor[composio.SessionConfigUpdateRequest](),
			respType: reflect.TypeFor[composio.SessionConfig](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session",
			bodyType: reflect.TypeFor[composio.RouterSessionCreateRequest](),
			respType: reflect.TypeFor[composio.RouterSession](),
		},
		{
			method:   "delete",
			path:     "/api/v3.1/tool_router/session/{session_id}",
			respType: reflect.TypeFor[composio.RouterSessionDeleteResponse](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/tool_router/session/{session_id}",
			respType: reflect.TypeFor[composio.RouterSession](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/tool_router/session/{session_id}",
			bodyType: reflect.TypeFor[composio.RouterSessionUpdateRequest](),
			respType: reflect.TypeFor[composio.RouterSession](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/attach",
			bodyType: reflect.TypeFor[composio.RouterAttachRequest](),
			respType: reflect.TypeFor[composio.RouterSession](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/tool_router/session/{session_id}/config_history",
			queryNames: []string{"limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.RouterHistoryItem]](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/execute",
			bodyType: reflect.TypeFor[composio.RouterExecuteRequest](),
			respType: reflect.TypeFor[composio.RouterExecuteResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/execute_meta",
			bodyType: reflect.TypeFor[composio.RouterExecuteMetaRequest](),
			respType: reflect.TypeFor[composio.RouterExecuteResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/link",
			bodyType: reflect.TypeFor[composio.RouterLinkRequest](),
			respType: reflect.TypeFor[composio.RouterLinkResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/delete",
			bodyType: reflect.TypeFor[composio.MountDeleteRequest](),
			respType: reflect.TypeFor[composio.MountDeleteResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/download_url",
			bodyType: reflect.TypeFor[composio.MountDownloadRequest](),
			respType: reflect.TypeFor[composio.MountDownloadResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/items",
			queryNames: []string{"cursor", "limit", "mount_relative_prefix"},
			respType:   reflect.TypeFor[composio.MountItemListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/upload_url",
			bodyType: reflect.TypeFor[composio.MountUploadRequest](),
			respType: reflect.TypeFor[composio.MountUploadResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/proxy_execute",
			bodyType: reflect.TypeFor[composio.RouterProxyRequest](),
			respType: reflect.TypeFor[composio.RouterProxyResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tool_router/session/{session_id}/search",
			bodyType: reflect.TypeFor[composio.RouterSearchRequest](),
			respType: reflect.TypeFor[composio.RouterSearchResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/tool_router/session/{session_id}/toolkits",
			queryNames: []string{"limit", "cursor", "toolkits", "is_connected", "search"},
			respType:   reflect.TypeFor[composio.Page[composio.RouterToolkit]](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/tool_router/session/{session_id}/tools",
			queryNames: []string{"limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.RouterTool]](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/toolkits",
			queryNames: []string{"category", "managed_by", "type", "sort_by", "include_deprecated", "search", "user_id", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.ToolkitSummary]](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/toolkits/categories",
			respType: reflect.TypeFor[composio.Page[composio.ToolkitSummaryMetaCategoriesItem]](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/toolkits/changelog",
			queryNames: []string{"user_id"},
			respType:   reflect.TypeFor[composio.ToolkitChangelogResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/toolkits/multi",
			bodyType: reflect.TypeFor[composio.ToolkitMultiRequest](),
			respType: reflect.TypeFor[composio.Page[composio.ToolkitSummary]](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/toolkits/{slug}",
			queryNames: []string{"version"},
			respType:   reflect.TypeFor[composio.Toolkit](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/toolkits/{toolkit_slug}/scopes",
			queryNames: []string{"auth_scheme", "toolkit_version"},
			respType:   reflect.TypeFor[composio.ToolkitScopesResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/toolkits/{toolkit_slug}/scopes/coverage",
			bodyType: reflect.TypeFor[composio.ScopeCoverageRequest](),
			respType: reflect.TypeFor[composio.ScopeCoverageResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/toolkits/{toolkit_slug}/scopes/grant_context",
			queryNames: []string{"auth_scheme", "toolkit_version"},
			respType:   reflect.TypeFor[composio.ScopeGrantContextResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/toolkits/{toolkit_slug}/scopes/recommended",
			bodyType: reflect.TypeFor[composio.RecommendScopesRequest](),
			respType: reflect.TypeFor[composio.RecommendScopesResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/tools",
			queryNames: []string{"toolkit_slug", "tool_slugs", "auth_config_ids", "important", "tags", "scopes", "query", "search", "include_deprecated", "include_pricing", "toolkit_versions", "user_id", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.ToolSummary]](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/tools/enum",
			respType: reflect.TypeFor[[]string](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tools/execute/proxy",
			bodyType: reflect.TypeFor[composio.ToolProxyRequest](),
			respType: reflect.TypeFor[composio.ToolProxyResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tools/execute/{tool_slug}",
			bodyType: reflect.TypeFor[composio.ToolExecuteRequest](),
			respType: reflect.TypeFor[composio.ToolExecuteResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tools/execute/{tool_slug}/input",
			bodyType: reflect.TypeFor[composio.ToolInputRequest](),
			respType: reflect.TypeFor[composio.ToolInputResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/tools/scopes/required",
			bodyType: reflect.TypeFor[composio.ToolScopesRequest](),
			respType: reflect.TypeFor[composio.ToolScopesResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/tools/{tool_slug}",
			queryNames: []string{"include_pricing", "version", "toolkit_versions"},
			respType:   reflect.TypeFor[composio.ToolSummary](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/trigger_instances/active",
			queryNames: []string{"user_ids", "connected_account_ids", "auth_config_ids", "trigger_ids", "trigger_names", "connectedAccountIds", "authConfigIds", "triggerIds", "show_disabled", "triggerNames", "showDisabled", "deprecatedConnectedAccountUuids", "deprecatedAuthConfigUuids", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.TriggerInstance]](),
		},
		{
			method:   "delete",
			path:     "/api/v3.1/trigger_instances/manage/{triggerId}",
			respType: reflect.TypeFor[composio.TriggerDeleteResponse](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/trigger_instances/manage/{triggerId}",
			bodyType: reflect.TypeFor[composio.TriggerUpdateRequest](),
			respType: reflect.TypeFor[composio.TriggerUpdateResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/trigger_instances/{slug}/upsert",
			bodyType: reflect.TypeFor[composio.TriggerUpsertRequest](),
			respType: reflect.TypeFor[composio.TriggerUpsertResponse](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/triggers_types",
			queryNames: []string{"toolkit_slugs", "toolkit_versions", "limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.TriggerTypeSummary]](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/triggers_types/list/enum",
			respType: reflect.TypeFor[[]string](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/triggers_types/{slug}",
			queryNames: []string{"toolkit_versions"},
			respType:   reflect.TypeFor[composio.TriggerTypeSummary](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/webhook_endpoints",
			queryNames: []string{"toolkit_slug"},
			respType:   reflect.TypeFor[composio.WebhookEndpointListResponse](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/webhook_endpoints",
			bodyType: reflect.TypeFor[composio.WebhookEndpointCreateRequest](),
			respType: reflect.TypeFor[composio.WebhookEndpoint](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/webhook_endpoints/{nano_id}",
			respType: reflect.TypeFor[composio.WebhookEndpoint](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/webhook_endpoints/{nano_id}",
			bodyType: reflect.TypeFor[composio.WebhookEndpointUpdateRequest](),
			respType: reflect.TypeFor[composio.WebhookEndpoint](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/webhook_endpoints/{nano_id}",
			bodyType: reflect.TypeFor[composio.WebhookEndpointRotateRequest](),
			respType: reflect.TypeFor[composio.WebhookEndpoint](),
		},
		{
			method:     "get",
			path:       "/api/v3.1/webhook_subscriptions",
			queryNames: []string{"limit", "cursor"},
			respType:   reflect.TypeFor[composio.Page[composio.WebhookSubscription]](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/webhook_subscriptions",
			bodyType: reflect.TypeFor[composio.WebhookSubCreateRequest](),
			respType: reflect.TypeFor[composio.WebhookSubscription](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/webhook_subscriptions/event_types",
			respType: reflect.TypeFor[composio.WebhookEventTypesResponse](),
		},
		{
			method:   "delete",
			path:     "/api/v3.1/webhook_subscriptions/{id}",
			respType: reflect.TypeFor[composio.SuccessResult](),
		},
		{
			method:   "get",
			path:     "/api/v3.1/webhook_subscriptions/{id}",
			respType: reflect.TypeFor[composio.WebhookSubscription](),
		},
		{
			method:   "patch",
			path:     "/api/v3.1/webhook_subscriptions/{id}",
			bodyType: reflect.TypeFor[composio.WebhookSubUpdateRequest](),
			respType: reflect.TypeFor[composio.WebhookSubscription](),
		},
		{
			method:   "post",
			path:     "/api/v3.1/webhook_subscriptions/{id}/rotate_secret",
			respType: reflect.TypeFor[composio.WebhookRotateSecretResponse](),
		},
	}

	pathsObj, _ := root["paths"].(map[string]any)
	for _, b := range bindings {
		item, ok := pathsObj[b.path].(map[string]any)
		if !ok {
			t.Fatalf("path %s missing from openapi/openapi.json", b.path)
		}
		op, ok := item[b.method].(map[string]any)
		if !ok {
			t.Fatalf("operation %s %s missing from openapi/openapi.json", strings.ToUpper(b.method), b.path)
		}
		label := strings.ToUpper(b.method) + " " + b.path

		// Verify query parameters.
		querySet := make(map[string]bool, len(b.queryNames))
		for _, q := range b.queryNames {
			querySet[q] = true
		}
		if params, ok := op["parameters"].([]any); ok {
			for _, rawParam := range params {
				p := resolveSchemaRef(root, rawParam, 0)
				if p["in"] == "query" {
					name, _ := p["name"].(string)
					if !querySet[name] {
						t.Errorf("%s: query parameter %q not covered by Go operation", label, name)
					}
				}
			}
		}

		// Verify request body schema recursively against the typed Go struct.
		if rb := resolveSchemaRef(root, op["requestBody"], 0); rb != nil {
			for _, problem := range validateMediaAgainstType(root, rb["content"], b.bodyType, label+" body") {
				t.Error(problem)
			}
		}

		// Verify 2xx response schemas recursively against the typed Go struct.
		responses, _ := op["responses"].(map[string]any)
		for code, rawResp := range responses {
			if len(code) != 3 || code[0] != '2' {
				continue
			}
			resp := resolveSchemaRef(root, rawResp, 0)
			for _, problem := range validateMediaAgainstType(root, resp["content"], b.respType, label+" ("+code+") response") {
				t.Error(problem)
			}
		}
	}

	// Inversion check: prove that raw JSON types are rejected when a schema
	// defines properties, and that optional/nullable wrapper structs are
	// unwrapped before checking nested fields.
	t.Run("rejects_raw_json_for_typed_object", func(t *testing.T) {
		t.Parallel()
		objSchema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
		}
		for _, rawType := range []reflect.Type{
			reflect.TypeFor[json.RawMessage](),
			reflect.TypeFor[map[string]any](),
			reflect.TypeFor[any](),
		} {
			problems := validateSchemaAgainstType(map[string]any{}, objSchema, rawType, "test", 0)
			if len(problems) == 0 {
				t.Fatalf("expected raw type %v to be rejected for schema with properties", rawType)
			}
		}
	})

	t.Run("unwraps_optional_wrapper", func(t *testing.T) {
		t.Parallel()
		type optional[T any] struct {
			set   bool
			value T
		}
		type nested struct {
			ID string `json:"id"`
		}
		objSchema := map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
			},
		}
		if problems := validateSchemaAgainstType(map[string]any{}, objSchema, reflect.TypeFor[optional[nested]](), "test", 0); len(problems) != 0 {
			t.Fatalf("optional[nested] unexpectedly failed: %v", problems)
		}
		if problems := validateSchemaAgainstType(map[string]any{}, objSchema, reflect.TypeFor[optional[json.RawMessage]](), "test", 0); len(problems) == 0 {
			t.Fatal("expected optional[json.RawMessage] to be rejected for schema with properties")
		}
	})
}

// TestResponseTypesAcceptAllNullFields proves that every public API response
// struct decodes cleanly when all of its JSON fields arrive as null.
func TestResponseTypesAcceptAllNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := []reflect.Type{
		reflect.TypeFor[composio.AuthConfig](),
		reflect.TypeFor[composio.Page[composio.AuthConfigSummary]](),
	}
	for _, rt := range responseTypes {
		fields := collectTopLevelJSONFields(rt)
		nullObj := make(map[string]any, len(fields))
		for _, f := range fields {
			nullObj[f] = nil
		}
		payload, err := json.Marshal(nullObj)
		if err != nil {
			t.Fatalf("Marshal all-null %s: %v", rt.Name(), err)
		}
		dst := reflect.New(rt).Interface()
		if err := json.Unmarshal(payload, dst); err != nil {
			t.Errorf("%s rejected all-null JSON %s: %v", rt.Name(), string(payload), err)
		}
	}
}

// validateMediaAgainstType checks every media schema in rawContent against goType.
func validateMediaAgainstType(root map[string]any, rawContent any, goType reflect.Type, path string) []string {
	content, ok := rawContent.(map[string]any)
	if !ok {
		return nil
	}
	var problems []string
	for _, rawMedia := range content {
		media, ok := rawMedia.(map[string]any)
		if !ok {
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, media["schema"], goType, path, 0)...)
	}
	return problems
}

// validateSchemaAgainstType recursively checks that every OpenAPI property in
// raw (including nested objects and array items) is represented by a typed Go
// struct field rather than json.RawMessage, map[string]any, or any.
func validateSchemaAgainstType(root map[string]any, raw any, goType reflect.Type, path string, depth int) []string {
	if depth > 8 {
		return nil
	}
	schema := resolveSchemaRef(root, raw, 0)
	if schema == nil {
		return nil
	}
	var problems []string
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := schema[comb].([]any); ok {
			for _, sub := range list {
				problems = append(problems, validateSchemaAgainstType(root, sub, goType, path, depth+1)...)
			}
		}
	}
	if items, ok := schema["items"]; ok {
		elemType := unwrapPointer(goType)
		if elemType != nil && (elemType.Kind() == reflect.Slice || elemType.Kind() == reflect.Array) && elemType != reflect.TypeFor[json.RawMessage]() {
			elemType = elemType.Elem()
		}
		problems = append(problems, validateSchemaAgainstType(root, items, elemType, path+"[]", depth+1)...)
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok || len(props) == 0 {
		return problems
	}
	rt := unwrapPointer(goType)
	if rt == nil || isRawJSONType(rt) || rt.Kind() != reflect.Struct {
		return append(problems, fmt.Sprintf("%s: schema defines properties but Go type is %v (use a typed struct, not raw JSON)", path, goType))
	}
	fields := structJSONFieldTypes(rt)
	for name, propSchema := range props {
		ft, exists := fields[name]
		if !exists {
			problems = append(problems, fmt.Sprintf("%s.%s: missing from %v", path, name, rt))
			continue
		}
		problems = append(problems, validateSchemaAgainstType(root, propSchema, ft, path+"."+name, depth+1)...)
	}
	return problems
}

// isRawJSONType reports whether t is json.RawMessage, an interface/any, or a
// map (which must not stand in for an OpenAPI object with explicit properties).
func isRawJSONType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return t.Kind() == reflect.Interface || t.Kind() == reflect.Map
}

// unwrapPointer strips leading pointer indirections and unwraps optional or
// nullable wrapper structs (generic types with no JSON fields that carry an
// inner value via Get() (T, bool) or a value/Value field).
func unwrapPointer(t reflect.Type) reflect.Type {
	for t != nil {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
			continue
		}
		if t.Kind() == reflect.Struct && len(structJSONFieldTypes(t)) == 0 {
			if m, ok := t.MethodByName("Get"); ok && m.Type.NumIn() == 1 && m.Type.NumOut() == 2 && m.Type.Out(1).Kind() == reflect.Bool {
				t = m.Type.Out(0)
				continue
			}
			if f, ok := t.FieldByName("value"); ok && f.Type != t {
				t = f.Type
				continue
			}
			if f, ok := t.FieldByName("Value"); ok && f.Type != t {
				t = f.Type
				continue
			}
		}
		break
	}
	return t
}

// structJSONFieldTypes maps exported JSON field names of struct t to their
// Go reflect.Type, including anonymous embedded structs.
func structJSONFieldTypes(t reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			if embedded := unwrapPointer(f.Type); embedded != nil && embedded.Kind() == reflect.Struct {
				for k, v := range structJSONFieldTypes(embedded) {
					out[k] = v
				}
			}
			continue
		}
		if name != "" {
			out[name] = f.Type
		}
	}
	return out
}

// resolveSchemaRef resolves local JSON pointer $ref links inside root.
func resolveSchemaRef(root map[string]any, raw any, depth int) map[string]any {
	if depth > 8 {
		return nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	ref, _ := obj["$ref"].(string)
	if !strings.HasPrefix(ref, "#/") {
		return obj
	}
	var cur any = root
	for _, part := range strings.Split(ref[2:], "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return resolveSchemaRef(root, cur, depth+1)
}

// collectTopLevelJSONFields returns the top-level json tag names of struct t.
func collectTopLevelJSONFields(t reflect.Type) []string {
	var fields []string
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}

// TestAllResponseTypesAcceptNull verifies by reflection that every response
// struct type in package composio decodes JSON null cleanly (both as a
// top-level null and with every JSON field explicitly set to null).
func TestAllResponseTypesAcceptNull(t *testing.T) {
	t.Parallel()

	types := []reflect.Type{
		reflect.TypeFor[composio.AccountRefreshResponse](),
		reflect.TypeFor[composio.AccountRevokeResponse](),
		reflect.TypeFor[composio.SuccessResult](),
		reflect.TypeFor[composio.AuthConfig](),
		reflect.TypeFor[composio.AuthConfigCreateResponse](),
		reflect.TypeFor[composio.AuthConfigCreateResponseToolkit](),
		reflect.TypeFor[composio.CustomToolkitUpsertResponse](),
		reflect.TypeFor[composio.AuthConfigDeleteResponse](),
		reflect.TypeFor[composio.AuthConfigUpdateResponse](),
		reflect.TypeFor[composio.CompleteAuthResponse](),
		reflect.TypeFor[composio.ConnectLinkResponse](),
		reflect.TypeFor[composio.ConnectedAccount](),
		reflect.TypeFor[composio.ConnectedAccountCreateResponse](),
		reflect.TypeFor[composio.ConnectedAccountDeleteResponse](),
		reflect.TypeFor[composio.ConnectedAccountUpdateResponse](),
		reflect.TypeFor[composio.CustomToolkitCreateResponse](),
		reflect.TypeFor[composio.CustomToolkitDeleteResponse](),
		reflect.TypeFor[composio.CustomToolkitSyncResponse](),
		reflect.TypeFor[composio.ExecutionLog](),
		reflect.TypeFor[composio.ExecutionLogQueryResponse](),
		reflect.TypeFor[composio.FileUploadResponse](),
		reflect.TypeFor[composio.KeyringTransferKeysResponse](),
		reflect.TypeFor[composio.MCPAppListResponse](),
		reflect.TypeFor[composio.MCPServerListResponse](),
		reflect.TypeFor[composio.MCPServer](),
		reflect.TypeFor[composio.MCPCustomCreateResponse](),
		reflect.TypeFor[composio.MCPGenerateResponse](),
		reflect.TypeFor[composio.MCPInstanceDeleteResponse](),
		reflect.TypeFor[composio.MCPInstanceListResponse](),
		reflect.TypeFor[composio.MCPInstance](),
		reflect.TypeFor[composio.MCPServer](),
		reflect.TypeFor[composio.MCPServerDeleteResponse](),
		reflect.TypeFor[composio.MountDeleteResponse](),
		reflect.TypeFor[composio.MountDownloadResponse](),
		reflect.TypeFor[composio.MountItemListResponse](),
		reflect.TypeFor[composio.MountUploadResponse](),
		reflect.TypeFor[composio.OrgListResponse](),
		reflect.TypeFor[composio.UsageByEntity](),
		reflect.TypeFor[composio.UsageSummary](),
		reflect.TypeFor[composio.OwnedProjectListResponse](),
		reflect.TypeFor[composio.ProjectListResponse](),
		reflect.TypeFor[composio.Page[composio.AuthConfigSummary]](),
		reflect.TypeFor[composio.Page[composio.ConnectedAccountSummary]](),
		reflect.TypeFor[composio.Page[composio.FileEntry]](),
		reflect.TypeFor[composio.Page[composio.RouterHistoryItem]](),
		reflect.TypeFor[composio.Page[composio.RouterTool]](),
		reflect.TypeFor[composio.Page[composio.RouterToolkit]](),
		reflect.TypeFor[composio.Page[composio.ToolSummary]](),
		reflect.TypeFor[composio.Page[composio.ToolkitSummaryMetaCategoriesItem]](),
		reflect.TypeFor[composio.Page[composio.ToolkitSummary]](),
		reflect.TypeFor[composio.Page[composio.TriggerInstance]](),
		reflect.TypeFor[composio.Page[composio.TriggerTypeSummary]](),
		reflect.TypeFor[composio.Page[composio.WebhookSubscription]](),
		reflect.TypeFor[composio.Project](),
		reflect.TypeFor[composio.ProjectAPIKey](),
		reflect.TypeFor[composio.ProjectCreateResponse](),
		reflect.TypeFor[composio.ProjectDeleteResponse](),
		reflect.TypeFor[composio.ProjectKeyListResponse](),
		reflect.TypeFor[composio.ProjectKeyRegenResponse](),
		reflect.TypeFor[composio.ProjectUpdateResponse](),
		reflect.TypeFor[composio.RecommendScopesResponse](),
		reflect.TypeFor[composio.RevokeAPIKeyResponse](),
		reflect.TypeFor[composio.RouterExecuteResponse](),
		reflect.TypeFor[composio.RouterLinkResponse](),
		reflect.TypeFor[composio.RouterProxyResponse](),
		reflect.TypeFor[composio.RouterSearchResponse](),
		reflect.TypeFor[composio.RouterSession](),
		reflect.TypeFor[composio.RouterSessionDeleteResponse](),
		reflect.TypeFor[composio.ScopeCoverageResponse](),
		reflect.TypeFor[composio.ScopeGrantContextResponse](),
		reflect.TypeFor[composio.SessionConfig](),
		reflect.TypeFor[composio.SessionConfigListResponse](),
		reflect.TypeFor[composio.SessionInfoResponse](),
		reflect.TypeFor[composio.ToolExecuteResponse](),
		reflect.TypeFor[composio.ToolInputResponse](),
		reflect.TypeFor[composio.ToolProxyResponse](),
		reflect.TypeFor[composio.ToolScopesResponse](),
		reflect.TypeFor[composio.ToolSummary](),
		reflect.TypeFor[composio.Toolkit](),
		reflect.TypeFor[composio.ToolkitChangelogResponse](),
		reflect.TypeFor[composio.ToolkitScopesResponse](),
		reflect.TypeFor[composio.TriggerDeleteResponse](),
		reflect.TypeFor[composio.TriggerTypeSummary](),
		reflect.TypeFor[composio.TriggerUpdateResponse](),
		reflect.TypeFor[composio.TriggerUpsertResponse](),
		reflect.TypeFor[composio.WebhookEndpoint](),
		reflect.TypeFor[composio.WebhookEndpointListResponse](),
		reflect.TypeFor[composio.WebhookEventTypesResponse](),
		reflect.TypeFor[composio.WebhookRotateSecretResponse](),
		reflect.TypeFor[composio.WebhookSubscription](),
	}

	for _, typ := range types {
		ptr := reflect.New(typ)
		if err := json.Unmarshal([]byte("null"), ptr.Interface()); err != nil {
			t.Errorf("%s failed top-level null unmarshal: %v", typ.Name(), err)
		}
		if typ.Kind() != reflect.Struct {
			continue
		}
		nullMap := make(map[string]any, typ.NumField())
		for i := range typ.NumField() {
			f := typ.Field(i)
			tag := f.Tag.Get("json")
			name, _, _ := strings.Cut(tag, ",")
			if name != "" && name != "-" {
				nullMap[name] = nil
			}
		}
		payload, err := json.Marshal(nullMap)
		if err != nil {
			t.Fatalf("marshal null map for %s: %v", typ.Name(), err)
		}
		ptr2 := reflect.New(typ)
		if err := json.Unmarshal(payload, ptr2.Interface()); err != nil {
			t.Errorf("%s failed all-fields-null unmarshal: %v", typ.Name(), err)
		}
	}
}
