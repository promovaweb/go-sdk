package composiomcp

// CatalogEntry maps one exported operation of *composio.Client either to the
// MCP group and exposed tool name implementing it, or to the objective reason
// it is intentionally excluded from the MCP server.
type CatalogEntry struct {
	// Service is the field name on *composio.Client (for example, "ConnectedAccounts").
	Service string
	// Method is the exported method name on that service (for example, "List").
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}

// OperationCatalog returns the complete, exhaustive catalog of all 111 exported
// service operations on *composio.Client (all 110 OpenAPI v3.1 endpoints plus
// Files.PutPresigned, excluding Go pagination iterators All*).
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		// ConnectedAccounts (6 exposed, 4 excluded)
		{Service: "ConnectedAccounts", Method: "List", Group: "connections", Tool: "composio_list_connected_accounts"},
		{Service: "ConnectedAccounts", Method: "Get", Group: "connections", Tool: "composio_get_connected_account"},
		{Service: "ConnectedAccounts", Method: "Link", Group: "connections", Tool: "composio_create_connect_link"},
		{Service: "ConnectedAccounts", Method: "Update", Group: "connections", Tool: "composio_update_connected_account"},
		{Service: "ConnectedAccounts", Method: "Revoke", Group: "disconnect", Tool: "composio_revoke_connected_account"},
		{Service: "ConnectedAccounts", Method: "Delete", Group: "disconnect", Tool: "composio_delete_connected_account"},
		{Service: "ConnectedAccounts", Method: "Create", ExcludedReason: "accepts raw provider tokens or credentials as arguments, which must never pass through an AI conversation; use composio_create_connect_link"},
		{Service: "ConnectedAccounts", Method: "CompleteAuth", ExcludedReason: "accepts raw OAuth authorization codes or credentials as arguments, which must never pass through an AI conversation"},
		{Service: "ConnectedAccounts", Method: "Refresh", ExcludedReason: "deprecated in Composio OpenAPI v3.1 and returns raw auth redirect credentials; use composio_create_connect_link"},
		{Service: "ConnectedAccounts", Method: "UpdateStatus", ExcludedReason: "deprecated in Composio OpenAPI v3.1; use composio_revoke_connected_account or composio_delete_connected_account"},

		// Toolkits (9 exposed, 5 excluded)
		{Service: "Toolkits", Method: "List", Group: "toolkits", Tool: "composio_list_toolkits"},
		{Service: "Toolkits", Method: "Get", Group: "toolkits", Tool: "composio_get_toolkit"},
		{Service: "Toolkits", Method: "Categories", Group: "toolkits", Tool: "composio_list_toolkit_categories"},
		{Service: "Toolkits", Method: "Changelog", Group: "toolkits", Tool: "composio_get_toolkit_changelog"},
		{Service: "Toolkits", Method: "ListScopes", Group: "toolkits", Tool: "composio_list_toolkit_scopes"},
		{Service: "Toolkits", Method: "ScopeGrantContext", Group: "toolkits", Tool: "composio_get_scope_grant_context"},
		{Service: "Toolkits", Method: "ScopeCoverage", Group: "toolkits", Tool: "composio_check_scope_coverage"},
		{Service: "Toolkits", Method: "RecommendScopes", Group: "toolkits", Tool: "composio_recommend_scopes"},
		{Service: "Toolkits", Method: "ListMulti", Group: "toolkits", Tool: "composio_list_toolkits_multi"},
		{Service: "Toolkits", Method: "CreateCustom", ExcludedReason: "project-wide custom toolkit registration and credential scheme administration is outside end-user Composio MCP scope"},
		{Service: "Toolkits", Method: "UpdateCustom", ExcludedReason: "project-wide custom toolkit administration is outside end-user Composio MCP scope"},
		{Service: "Toolkits", Method: "DeleteCustom", ExcludedReason: "project-wide custom toolkit administration is outside end-user Composio MCP scope"},
		{Service: "Toolkits", Method: "SyncCustom", ExcludedReason: "project-wide custom toolkit administration is outside end-user Composio MCP scope"},
		{Service: "Toolkits", Method: "UpsertCustom", ExcludedReason: "deprecated in Composio OpenAPI v3.1 and manages project-wide custom toolkit auth schemes"},

		// Tools (4 exposed, 3 excluded)
		{Service: "Tools", Method: "List", Group: "tools", Tool: "composio_list_tools"},
		{Service: "Tools", Method: "Get", Group: "tools", Tool: "composio_get_tool"},
		{Service: "Tools", Method: "Enum", Group: "tools", Tool: "composio_list_tool_slugs"},
		{Service: "Tools", Method: "Execute", Group: "tool_execute", Tool: "composio_execute_tool"},
		{Service: "Tools", Method: "ProxyExecute", ExcludedReason: "arbitrary HTTP proxy to external provider APIs is excluded for security"},
		{Service: "Tools", Method: "GenerateInput", ExcludedReason: "deprecated LLM input generation endpoint in Composio OpenAPI v3.1"},
		{Service: "Tools", Method: "RequiredScopes", ExcludedReason: "deprecated in Composio OpenAPI v3.1; use composio_list_toolkit_scopes and composio_check_scope_coverage"},

		// Logs (2 exposed)
		{Service: "Logs", Method: "QueryExecutions", Group: "logs", Tool: "composio_list_execution_logs"},
		{Service: "Logs", Method: "GetExecution", Group: "logs", Tool: "composio_get_execution_log"},

		// Triggers (7 exposed)
		{Service: "Triggers", Method: "ListActive", Group: "triggers", Tool: "composio_list_active_triggers"},
		{Service: "Triggers", Method: "ListTypes", Group: "triggers", Tool: "composio_list_trigger_types"},
		{Service: "Triggers", Method: "GetType", Group: "triggers", Tool: "composio_get_trigger_type"},
		{Service: "Triggers", Method: "EnumTypes", Group: "triggers", Tool: "composio_list_trigger_type_slugs"},
		{Service: "Triggers", Method: "UpsertInstance", Group: "triggers", Tool: "composio_upsert_trigger"},
		{Service: "Triggers", Method: "UpdateInstance", Group: "triggers", Tool: "composio_update_trigger"},
		{Service: "Triggers", Method: "DeleteInstance", Group: "disconnect", Tool: "composio_delete_trigger"},

		// AuthConfigs (2 exposed read-only without secrets, 4 excluded)
		{Service: "AuthConfigs", Method: "List", Group: "auth_configs", Tool: "composio_list_auth_configs"},
		{Service: "AuthConfigs", Method: "Get", Group: "auth_configs", Tool: "composio_get_auth_config"},
		{Service: "AuthConfigs", Method: "Create", ExcludedReason: "creating auth configs embeds OAuth client secrets or project credentials, which must never pass through an AI conversation"},
		{Service: "AuthConfigs", Method: "Update", ExcludedReason: "updating auth configs can modify OAuth client secrets or shared credentials across the project"},
		{Service: "AuthConfigs", Method: "UpdateStatus", ExcludedReason: "deprecated in Composio OpenAPI v3.1 and alters project-wide auth config availability"},
		{Service: "AuthConfigs", Method: "Delete", ExcludedReason: "deleting auth configs impacts all connected accounts in the project and is restricted to project administration"},

		// Files (3 excluded)
		{Service: "Files", Method: "List", ExcludedReason: "deprecated file listing endpoint in Composio OpenAPI v3.1 outside Composio administration scope"},
		{Service: "Files", Method: "RequestUpload", ExcludedReason: "returns presigned storage upload URLs outside Composio administration scope"},
		{Service: "Files", Method: "PutPresigned", ExcludedReason: "streams raw binary uploads to presigned storage URLs outside Composio administration scope"},

		// Auth (3 excluded: API keys & keyring administration)
		{Service: "Auth", Method: "RevokeAPIKey", ExcludedReason: "API key management and revocation are excluded for security"},
		{Service: "Auth", Method: "SessionInfo", ExcludedReason: "exposes project and organization API key session metadata, outside end-user Composio MCP scope"},
		{Service: "Auth", Method: "KeyringTransferKeys", ExcludedReason: "encryption keyring transfer keys are sensitive security administration material"},

		// Org (3 excluded: organization administration)
		{Service: "Org", Method: "List", ExcludedReason: "organization administration and membership management are excluded for security"},
		{Service: "Org", Method: "UsageByEntity", ExcludedReason: "organization-wide billing and usage administration is excluded"},
		{Service: "Org", Method: "UsageSummary", ExcludedReason: "organization-wide billing and usage administration is excluded"},

		// Projects (12 excluded: project and API key administration)
		{Service: "Projects", Method: "List", ExcludedReason: "project administration is excluded for security"},
		{Service: "Projects", Method: "ListOwned", ExcludedReason: "project administration is excluded for security"},
		{Service: "Projects", Method: "Get", ExcludedReason: "project administration is excluded for security"},
		{Service: "Projects", Method: "Create", ExcludedReason: "project administration is excluded for security"},
		{Service: "Projects", Method: "Update", ExcludedReason: "project administration is excluded for security"},
		{Service: "Projects", Method: "Delete", ExcludedReason: "project administration is excluded for security"},
		{Service: "Projects", Method: "ListAPIKeys", ExcludedReason: "project API key administration is excluded for security"},
		{Service: "Projects", Method: "GetAPIKey", ExcludedReason: "project API key administration is excluded for security"},
		{Service: "Projects", Method: "UpdateAPIKey", ExcludedReason: "project API key administration is excluded for security"},
		{Service: "Projects", Method: "RegenerateAPIKey", ExcludedReason: "project API key administration and secret rotation are excluded for security"},
		{Service: "Projects", Method: "UsageByEntity", ExcludedReason: "project billing and usage administration is excluded"},
		{Service: "Projects", Method: "UsageSummary", ExcludedReason: "project billing and usage administration is excluded"},

		// MCP (11 excluded: Composio-hosted MCP server management)
		{Service: "MCP", Method: "List", ExcludedReason: "managing Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "Get", ExcludedReason: "managing Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "Create", ExcludedReason: "creating Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "Update", ExcludedReason: "managing Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "Delete", ExcludedReason: "managing Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "ListByApp", ExcludedReason: "managing Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "ListInstances", ExcludedReason: "managing Composio-hosted MCP server instances is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "CreateInstance", ExcludedReason: "creating Composio-hosted MCP server instances is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "DeleteInstance", ExcludedReason: "deleting Composio-hosted MCP server instances is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "CreateCustom", ExcludedReason: "creating custom Composio-hosted MCP servers is explicitly excluded from this MCP server"},
		{Service: "MCP", Method: "Generate", ExcludedReason: "generating Composio-hosted MCP server configurations is explicitly excluded from this MCP server"},

		// WebhookSubscriptions (7 excluded: webhook secrets)
		{Service: "WebhookSubscriptions", Method: "List", ExcludedReason: "webhook subscription administration and signing secrets are excluded for security"},
		{Service: "WebhookSubscriptions", Method: "Get", ExcludedReason: "webhook subscription administration and signing secrets are excluded for security"},
		{Service: "WebhookSubscriptions", Method: "Create", ExcludedReason: "webhook subscription creation returns signing secrets and is excluded for security"},
		{Service: "WebhookSubscriptions", Method: "Update", ExcludedReason: "webhook subscription administration is excluded for security"},
		{Service: "WebhookSubscriptions", Method: "Delete", ExcludedReason: "webhook subscription administration is excluded for security"},
		{Service: "WebhookSubscriptions", Method: "RotateSecret", ExcludedReason: "webhook signing secret rotation is excluded for security"},
		{Service: "WebhookSubscriptions", Method: "EventTypes", ExcludedReason: "webhook subscription administration is excluded for security"},

		// WebhookEndpoints (5 excluded: webhook secrets)
		{Service: "WebhookEndpoints", Method: "List", ExcludedReason: "webhook endpoint administration and secrets are excluded for security"},
		{Service: "WebhookEndpoints", Method: "Get", ExcludedReason: "webhook endpoint administration and secrets are excluded for security"},
		{Service: "WebhookEndpoints", Method: "Create", ExcludedReason: "webhook endpoint creation manages signing secrets and is excluded for security"},
		{Service: "WebhookEndpoints", Method: "Update", ExcludedReason: "webhook endpoint administration is excluded for security"},
		{Service: "WebhookEndpoints", Method: "Rotate", ExcludedReason: "webhook endpoint secret rotation is excluded for security"},

		// ToolRouter (21 excluded: unallowlisted dynamic tool/proxy execution)
		{Service: "ToolRouter", Method: "ListSessionConfigs", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "CreateSessionConfig", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "GetSessionConfig", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "UpdateSessionConfig", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "CreateSession", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "DeleteSession", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "GetSession", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "UpdateSession", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "AttachSession", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "ConfigHistory", ExcludedReason: "Tool Router sessions can execute arbitrary tools and proxies without a static server-side allowlist"},
		{Service: "ToolRouter", Method: "Execute", ExcludedReason: "Tool Router execution bypasses the static WithAllowedTools allowlist; use composio_execute_tool"},
		{Service: "ToolRouter", Method: "ExecuteMeta", ExcludedReason: "Tool Router meta-tool execution bypasses the static WithAllowedTools allowlist"},
		{Service: "ToolRouter", Method: "LinkAccount", ExcludedReason: "Tool Router session linking is excluded; use composio_create_connect_link"},
		{Service: "ToolRouter", Method: "DeleteMountItem", ExcludedReason: "Tool Router session mount file operations are excluded"},
		{Service: "ToolRouter", Method: "MountDownloadURL", ExcludedReason: "Tool Router mount download URLs expose presigned URLs and are excluded"},
		{Service: "ToolRouter", Method: "ListMountItems", ExcludedReason: "Tool Router session mount file operations are excluded"},
		{Service: "ToolRouter", Method: "MountUploadURL", ExcludedReason: "Tool Router mount upload URLs expose presigned URLs and are excluded"},
		{Service: "ToolRouter", Method: "ProxyExecute", ExcludedReason: "arbitrary HTTP proxy execution is explicitly excluded for security"},
		{Service: "ToolRouter", Method: "SearchTools", ExcludedReason: "Tool Router session search is excluded; use composio_list_tools"},
		{Service: "ToolRouter", Method: "ListToolkits", ExcludedReason: "Tool Router session listing is excluded; use composio_list_toolkits"},
		{Service: "ToolRouter", Method: "ListTools", ExcludedReason: "Tool Router session listing is excluded; use composio_list_tools"},
	}
}
