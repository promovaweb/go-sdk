package orkesiomcp

// CatalogEntry maps one Orkesio SDK service operation to either an implemented
// MCP tool (and its group) or an explicit exclusion reason. A reflection and
// routing test enforces that every exported operation across all 25 services of
// *orkesio.Client appears here and that every non-excluded entry resolves to a
// real tool hitting its expected HTTP method and route.
type CatalogEntry struct {
	// Service is the *orkesio.Client field name (e.g., "Chats", "Messages").
	Service string
	// Method is the exported SDK method name (e.g., "List", "Send").
	Method string
	// Group is the MCP tool group name when exposed, or empty when excluded.
	Group string
	// Tool is the full MCP tool name (e.g., "orkesio_list_chats") when exposed,
	// or empty when excluded.
	Tool string
	// ExcludedReason explains why the operation is intentionally omitted from MCP.
	ExcludedReason string
}

// OperationCatalog returns the complete mapping of all 156 Orkesio SDK
// operations (133 implemented across MCP tools + 23 excluded with security or
// protocol justification).
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		// Accesses (6) — excluded: credential management returning raw tokens.
		{Service: "Accesses", Method: "Create", ExcludedReason: "creates scoped credentials and returns a secret token"},
		{Service: "Accesses", Method: "Delete", ExcludedReason: "credential lifecycle administration outside assistant scope"},
		{Service: "Accesses", Method: "List", ExcludedReason: "credential inventory administration outside assistant scope"},
		{Service: "Accesses", Method: "Me", ExcludedReason: "credential introspection outside assistant scope"},
		{Service: "Accesses", Method: "RotateToken", ExcludedReason: "rotates and returns a secret access token"},
		{Service: "Accesses", Method: "Update", ExcludedReason: "modifies credential scopes outside assistant scope"},

		// Account (5) — group "account".
		{Service: "Account", Method: "GetPrivacy", Group: "account", Tool: "orkesio_get_account_info"},
		{Service: "Account", Method: "HistorySyncStatus", Group: "account", Tool: "orkesio_get_account_info"},
		{Service: "Account", Method: "ListDevices", Group: "account", Tool: "orkesio_get_account_info"},
		{Service: "Account", Method: "MessageLimits", Group: "account", Tool: "orkesio_get_account_info"},
		{Service: "Account", Method: "UpdatePrivacy", Group: "account", Tool: "orkesio_update_account_privacy"},

		// Blocks (3) — group "blocks".
		{Service: "Blocks", Method: "Block", Group: "blocks", Tool: "orkesio_manage_block"},
		{Service: "Blocks", Method: "List", Group: "blocks", Tool: "orkesio_list_blocks"},
		{Service: "Blocks", Method: "Unblock", Group: "blocks", Tool: "orkesio_manage_block"},

		// Business (12) — group "business".
		{Service: "Business", Method: "CreateCollection", Group: "business", Tool: "orkesio_manage_catalog_collection"},
		{Service: "Business", Method: "CreateProduct", Group: "business", Tool: "orkesio_create_catalog_product"},
		{Service: "Business", Method: "DeleteCollection", Group: "business", Tool: "orkesio_delete_catalog_item"},
		{Service: "Business", Method: "DeleteProduct", Group: "business", Tool: "orkesio_delete_catalog_item"},
		{Service: "Business", Method: "GetProduct", Group: "business", Tool: "orkesio_get_business_info"},
		{Service: "Business", Method: "GetProfile", Group: "business", Tool: "orkesio_get_business_info"},
		{Service: "Business", Method: "ListCategories", Group: "business", Tool: "orkesio_get_business_info"},
		{Service: "Business", Method: "ListCollections", Group: "business", Tool: "orkesio_get_business_info"},
		{Service: "Business", Method: "ListProducts", Group: "business", Tool: "orkesio_get_business_info"},
		{Service: "Business", Method: "UpdateCollection", Group: "business", Tool: "orkesio_manage_catalog_collection"},
		{Service: "Business", Method: "UpdateProduct", Group: "business", Tool: "orkesio_update_catalog_product"},
		{Service: "Business", Method: "UpdateProfile", Group: "business", Tool: "orkesio_update_business_profile"},

		// Calls (4) — 3 in group "calls", 1 excluded (token secret).
		{Service: "Calls", Method: "CreateToken", ExcludedReason: "issues a short-lived WebRTC/SIP call credential token"},
		{Service: "Calls", Method: "ListAgents", Group: "calls", Tool: "orkesio_list_call_agents"},
		{Service: "Calls", Method: "Make", Group: "calls", Tool: "orkesio_make_call"},
		{Service: "Calls", Method: "Reject", Group: "calls", Tool: "orkesio_reject_call"},

		// Campaigns (8) — group "campaigns".
		{Service: "Campaigns", Method: "Create", Group: "campaigns", Tool: "orkesio_create_campaign"},
		{Service: "Campaigns", Method: "Delete", Group: "campaigns", Tool: "orkesio_delete_campaign"},
		{Service: "Campaigns", Method: "DeleteMany", Group: "campaigns", Tool: "orkesio_delete_many_campaigns"},
		{Service: "Campaigns", Method: "Get", Group: "campaigns", Tool: "orkesio_get_campaign_info"},
		{Service: "Campaigns", Method: "List", Group: "campaigns", Tool: "orkesio_list_campaigns"},
		{Service: "Campaigns", Method: "ListMessages", Group: "campaigns", Tool: "orkesio_get_campaign_info"},
		{Service: "Campaigns", Method: "Stats", Group: "campaigns", Tool: "orkesio_get_campaign_info"},
		{Service: "Campaigns", Method: "Update", Group: "campaigns", Tool: "orkesio_update_campaign"},

		// Chats (10) — group "chats".
		{Service: "Chats", Method: "Count", Group: "chats", Tool: "orkesio_count_chats"},
		{Service: "Chats", Method: "Delete", Group: "chats", Tool: "orkesio_delete_chat"},
		{Service: "Chats", Method: "Get", Group: "chats", Tool: "orkesio_get_chat"},
		{Service: "Chats", Method: "List", Group: "chats", Tool: "orkesio_list_chats"},
		{Service: "Chats", Method: "Picture", Group: "chats", Tool: "orkesio_get_chat_picture"},
		{Service: "Chats", Method: "RefreshNotes", Group: "chats", Tool: "orkesio_chat_action"},
		{Service: "Chats", Method: "RequestHistory", Group: "chats", Tool: "orkesio_chat_action"},
		{Service: "Chats", Method: "Resolve", Group: "chats", Tool: "orkesio_resolve_chat"},
		{Service: "Chats", Method: "SendPresence", Group: "chats", Tool: "orkesio_chat_action"},
		{Service: "Chats", Method: "Update", Group: "chats", Tool: "orkesio_update_chat"},

		// Chatwoot (2) — separate group "integrations".
		{Service: "Chatwoot", Method: "Get", Group: "integrations", Tool: "orkesio_get_chatwoot"},
		{Service: "Chatwoot", Method: "Update", Group: "integrations", Tool: "orkesio_update_chatwoot"},

		// Contacts (3) — group "contacts".
		{Service: "Contacts", Method: "Delete", Group: "contacts", Tool: "orkesio_delete_contact"},
		{Service: "Contacts", Method: "List", Group: "contacts", Tool: "orkesio_list_contacts"},
		{Service: "Contacts", Method: "Save", Group: "contacts", Tool: "orkesio_save_contact"},

		// Events (1) — excluded: unbounded SSE stream.
		{Service: "Events", Method: "Stream", ExcludedReason: "unbounded SSE stream has no single-response MCP tool semantics"},

		// Groups (10) — group "groups".
		{Service: "Groups", Method: "AcceptInvite", Group: "groups", Tool: "orkesio_accept_group_invite"},
		{Service: "Groups", Method: "Create", Group: "groups", Tool: "orkesio_create_group"},
		{Service: "Groups", Method: "Get", Group: "groups", Tool: "orkesio_get_group_info"},
		{Service: "Groups", Method: "GetInvite", Group: "groups", Tool: "orkesio_get_group_info"},
		{Service: "Groups", Method: "Leave", Group: "groups", Tool: "orkesio_leave_group"},
		{Service: "Groups", Method: "List", Group: "groups", Tool: "orkesio_list_groups"},
		{Service: "Groups", Method: "ResetInviteLink", Group: "groups", Tool: "orkesio_update_group"},
		{Service: "Groups", Method: "Update", Group: "groups", Tool: "orkesio_update_group"},
		{Service: "Groups", Method: "UpdateParticipants", Group: "groups", Tool: "orkesio_update_group_participants"},
		{Service: "Groups", Method: "UpdateSubgroups", Group: "groups", Tool: "orkesio_update_group"},

		// Inbox (10) — 8 in group "inbox", 2 excluded (QR/pairing secret & cross-inbox raw token).
		{Service: "Inbox", Method: "Connect", ExcludedReason: "returns sensitive WhatsApp QR code or pairing code"},
		{Service: "Inbox", Method: "Delete", Group: "inbox", Tool: "orkesio_disconnect_inbox"},
		{Service: "Inbox", Method: "Disconnect", Group: "inbox", Tool: "orkesio_disconnect_inbox"},
		{Service: "Inbox", Method: "Group", Group: "inbox", Tool: "orkesio_get_inbox_group"},
		{Service: "Inbox", Method: "JoinGroup", ExcludedReason: "requires another inbox's raw secret token, which the MCP server does not retain or expose"},
		{Service: "Inbox", Method: "LeaveGroup", Group: "inbox", Tool: "orkesio_manage_inbox_group"},
		{Service: "Inbox", Method: "RemoveGroupMember", Group: "inbox", Tool: "orkesio_manage_inbox_group"},
		{Service: "Inbox", Method: "Reset", Group: "inbox", Tool: "orkesio_disconnect_inbox"},
		{Service: "Inbox", Method: "Status", Group: "inbox", Tool: "orkesio_inbox_status"},
		{Service: "Inbox", Method: "Update", Group: "inbox", Tool: "orkesio_update_inbox"},

		// Inboxes (4) — excluded: server-wide admin token operations.
		{Service: "Inboxes", Method: "Create", ExcludedReason: "requires admintoken and returns a new inbox secret token"},
		{Service: "Inboxes", Method: "List", ExcludedReason: "server-wide multi-tenant admin listing requires admintoken"},
		{Service: "Inboxes", Method: "RotateToken", ExcludedReason: "requires admintoken and returns a rotated inbox secret token"},
		{Service: "Inboxes", Method: "UpdateAdminFields", ExcludedReason: "server-wide admin configuration requires admintoken"},

		// Labels (5) — group "labels".
		{Service: "Labels", Method: "Create", Group: "labels", Tool: "orkesio_create_label"},
		{Service: "Labels", Method: "Delete", Group: "labels", Tool: "orkesio_delete_label"},
		{Service: "Labels", Method: "List", Group: "labels", Tool: "orkesio_list_labels"},
		{Service: "Labels", Method: "Sync", Group: "labels", Tool: "orkesio_sync_labels"},
		{Service: "Labels", Method: "Update", Group: "labels", Tool: "orkesio_update_label"},

		// Leads (9) — group "leads".
		{Service: "Leads", Method: "CreateTag", Group: "leads", Tool: "orkesio_save_lead_tag"},
		{Service: "Leads", Method: "DeleteTag", Group: "leads", Tool: "orkesio_delete_lead_tag"},
		{Service: "Leads", Method: "Get", Group: "leads", Tool: "orkesio_get_lead_info"},
		{Service: "Leads", Method: "GetFields", Group: "leads", Tool: "orkesio_get_lead_info"},
		{Service: "Leads", Method: "List", Group: "leads", Tool: "orkesio_list_leads"},
		{Service: "Leads", Method: "ListTags", Group: "leads", Tool: "orkesio_get_lead_info"},
		{Service: "Leads", Method: "Update", Group: "leads", Tool: "orkesio_update_lead"},
		{Service: "Leads", Method: "UpdateFields", Group: "leads", Tool: "orkesio_update_lead_fields"},
		{Service: "Leads", Method: "UpdateTag", Group: "leads", Tool: "orkesio_save_lead_tag"},

		// Messages (12) — 11 in group "messages", 1 excluded (raw binary/base64 media download).
		{Service: "Messages", Method: "Activity", Group: "messages", Tool: "orkesio_message_activity"},
		{Service: "Messages", Method: "Delete", Group: "messages", Tool: "orkesio_delete_message"},
		{Service: "Messages", Method: "DownloadMedia", ExcludedReason: "downloads raw binary or base64 media payload; MCP returns media references only"},
		{Service: "Messages", Method: "Edit", Group: "messages", Tool: "orkesio_edit_message"},
		{Service: "Messages", Method: "List", Group: "messages", Tool: "orkesio_list_messages"},
		{Service: "Messages", Method: "MarkRead", Group: "messages", Tool: "orkesio_message_action"},
		{Service: "Messages", Method: "Pin", Group: "messages", Tool: "orkesio_pin_message"},
		{Service: "Messages", Method: "React", Group: "messages", Tool: "orkesio_react_message"},
		{Service: "Messages", Method: "Receipts", Group: "messages", Tool: "orkesio_get_message_receipts"},
		{Service: "Messages", Method: "Reload", Group: "messages", Tool: "orkesio_message_action"},
		{Service: "Messages", Method: "Send", Group: "messages", Tool: "orkesio_send_message"},
		{Service: "Messages", Method: "UpdatePaymentStatus", Group: "messages", Tool: "orkesio_update_payment_status"},

		// Newsletters (20) — group "newsletters".
		{Service: "Newsletters", Method: "AcceptAdmin", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "Create", Group: "newsletters", Tool: "orkesio_create_newsletter"},
		{Service: "Newsletters", Method: "Delete", Group: "newsletters", Tool: "orkesio_delete_newsletter_item"},
		{Service: "Newsletters", Method: "DeletePost", Group: "newsletters", Tool: "orkesio_delete_newsletter_item"},
		{Service: "Newsletters", Method: "EditPost", Group: "newsletters", Tool: "orkesio_newsletter_post_action"},
		{Service: "Newsletters", Method: "Follow", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "Get", Group: "newsletters", Tool: "orkesio_get_newsletter_info"},
		{Service: "Newsletters", Method: "GetInvite", Group: "newsletters", Tool: "orkesio_get_newsletter_info"},
		{Service: "Newsletters", Method: "InviteAdmin", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "List", Group: "newsletters", Tool: "orkesio_list_newsletters"},
		{Service: "Newsletters", Method: "ListPosts", Group: "newsletters", Tool: "orkesio_get_newsletter_info"},
		{Service: "Newsletters", Method: "MarkPostsViewed", Group: "newsletters", Tool: "orkesio_newsletter_post_action"},
		{Service: "Newsletters", Method: "ReactToPost", Group: "newsletters", Tool: "orkesio_newsletter_post_action"},
		{Service: "Newsletters", Method: "RemoveAdmin", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "RevokeAdminInvite", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "Search", Group: "newsletters", Tool: "orkesio_list_newsletters"},
		{Service: "Newsletters", Method: "SubscribeLiveUpdates", Group: "newsletters", Tool: "orkesio_newsletter_post_action"},
		{Service: "Newsletters", Method: "TransferOwner", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "Unfollow", Group: "newsletters", Tool: "orkesio_newsletter_membership"},
		{Service: "Newsletters", Method: "Update", Group: "newsletters", Tool: "orkesio_update_newsletter"},

		// Numbers (1) — group "numbers".
		{Service: "Numbers", Method: "Check", Group: "numbers", Tool: "orkesio_check_numbers"},

		// Profile (1) — group "profile".
		{Service: "Profile", Method: "Update", Group: "profile", Tool: "orkesio_update_profile"},

		// Proxy (4) — separate group "integrations".
		{Service: "Proxy", Method: "Get", Group: "integrations", Tool: "orkesio_get_proxy_info"},
		{Service: "Proxy", Method: "ListCities", Group: "integrations", Tool: "orkesio_get_proxy_info"},
		{Service: "Proxy", Method: "ListCountries", Group: "integrations", Tool: "orkesio_get_proxy_info"},
		{Service: "Proxy", Method: "Update", Group: "integrations", Tool: "orkesio_update_proxy"},

		// Queue (4) — group "queue".
		{Service: "Queue", Method: "Clear", Group: "queue", Tool: "orkesio_clear_queue"},
		{Service: "Queue", Method: "Get", Group: "queue", Tool: "orkesio_get_queue_info"},
		{Service: "Queue", Method: "Settings", Group: "queue", Tool: "orkesio_get_queue_info"},
		{Service: "Queue", Method: "UpdateSettings", Group: "queue", Tool: "orkesio_update_queue_settings"},

		// Replies (5) — group "replies".
		{Service: "Replies", Method: "Create", Group: "replies", Tool: "orkesio_save_reply"},
		{Service: "Replies", Method: "Delete", Group: "replies", Tool: "orkesio_delete_reply"},
		{Service: "Replies", Method: "Get", Group: "replies", Tool: "orkesio_get_reply"},
		{Service: "Replies", Method: "List", Group: "replies", Tool: "orkesio_list_replies"},
		{Service: "Replies", Method: "Update", Group: "replies", Tool: "orkesio_save_reply"},

		// Server (3) — excluded: global server administration (admintoken).
		{Service: "Server", Method: "Restart", ExcludedReason: "global server restart requires admintoken"},
		{Service: "Server", Method: "RotateAdminToken", ExcludedReason: "rotates and returns global server admintoken secret"},
		{Service: "Server", Method: "Status", ExcludedReason: "global server admin status requires admintoken"},

		// StatusPosts (2) — group "status_posts".
		{Service: "StatusPosts", Method: "List", Group: "status_posts", Tool: "orkesio_list_status_posts"},
		{Service: "StatusPosts", Method: "Post", Group: "status_posts", Tool: "orkesio_post_status"},

		// Webhooks (12) — 7 inbox webhooks in separate group "integrations", 5 server webhooks excluded.
		{Service: "Webhooks", Method: "Create", Group: "integrations", Tool: "orkesio_create_webhook"},
		{Service: "Webhooks", Method: "Delete", Group: "integrations", Tool: "orkesio_delete_webhook"},
		{Service: "Webhooks", Method: "DeleteServer", ExcludedReason: "global server webhook administration requires admintoken"},
		{Service: "Webhooks", Method: "Get", Group: "integrations", Tool: "orkesio_get_webhook_info"},
		{Service: "Webhooks", Method: "GetServer", ExcludedReason: "global server webhook administration requires admintoken"},
		{Service: "Webhooks", Method: "List", Group: "integrations", Tool: "orkesio_list_webhooks"},
		{Service: "Webhooks", Method: "ListFailures", Group: "integrations", Tool: "orkesio_get_webhook_info"},
		{Service: "Webhooks", Method: "ListServerFailures", ExcludedReason: "global server webhook administration requires admintoken"},
		{Service: "Webhooks", Method: "ResendFailures", Group: "integrations", Tool: "orkesio_resend_webhook_failures"},
		{Service: "Webhooks", Method: "ResendServerFailures", ExcludedReason: "global server webhook administration requires admintoken"},
		{Service: "Webhooks", Method: "SetServer", ExcludedReason: "global server webhook administration requires admintoken"},
		{Service: "Webhooks", Method: "Update", Group: "integrations", Tool: "orkesio_update_webhook"},
	}
}
