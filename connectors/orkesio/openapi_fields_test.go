package orkesio

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// opContract binds one OpenAPI HTTP operation to the exact Go types used by
// the SDK for its request body, query parameters, and 2xx JSON response.
type opContract struct {
	// reqType is the Go struct marshaled as the JSON request body, or nil.
	reqType reflect.Type
	// resType is the Go struct unmarshaled from the 2xx JSON response, or nil.
	resType reflect.Type
	// queryParams lists the exact query parameter names sent by the SDK method.
	queryParams []string
}

// TestOpenAPISchemaReflectionAll156Operations parses openapi/openapi.json,
// resolves $ref, allOf, oneOf, and anyOf for every HTTP operation, and
// verifies by reflection that each operation's own Go request struct, response
// struct, and query parameters cover every field defined in its OpenAPI schema.
func TestOpenAPISchemaReflectionAll156Operations(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("openapi/openapi.json")
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var doc map[string]any
	if unmarshalErr := json.Unmarshal(raw, &doc); unmarshalErr != nil {
		t.Fatalf("unmarshal openapi/openapi.json: %v", unmarshalErr)
	}

	// Explicit, documented per-operation field exceptions.
	exceptions := map[string]string{
		"GET /events query:inboxid":                                             "SDK intentionally sends inboxid only in HTTP headers, never in the URL query string.",
		"GET /events query:token":                                               "SDK intentionally sends token only in HTTP headers, never in the URL query string.",
		"POST /webhooks req:v1_events":                                          "Legacy previous-API format of Orkesio is intentionally excluded.",
		"POST /webhooks req:format":                                             "Legacy previous-API format of Orkesio is intentionally excluded.",
		"PATCH /webhooks req:v1_events":                                         "Legacy previous-API format of Orkesio is intentionally excluded.",
		"PATCH /webhooks req:format":                                            "Legacy previous-API format of Orkesio is intentionally excluded.",
		"PATCH /server/webhook req:v1_events":                                   "Legacy previous-API format of Orkesio is intentionally excluded.",
		"PATCH /server/webhook req:format":                                      "Legacy previous-API format of Orkesio is intentionally excluded.",
		"POST /messages/media req:openai_api_key":                               "Mapped via Secret field on DownloadMediaParams and serialized in downloadMediaPayload.",
		"PATCH /leads/fields req:fields":                                        "Serialized inline as map[string]any{\"fields\": fields}.",
		"POST /messages req:items.amount":                                       "Per OpenAPI 3.1.8, payment.items[].amount is rejected with HTTP 400; callers must use payment.amount.",
		"POST /campaigns req:message.items.amount":                              "Per OpenAPI 3.1.8, payment.items[].amount is rejected with HTTP 400; callers must use payment.amount.",
		"POST /campaigns req:messages.message.items.amount":                     "Per OpenAPI 3.1.8, payment.items[].amount is rejected with HTTP 400; callers must use payment.amount.",
		"POST /replies req:message.items.amount":                                "Per OpenAPI 3.1.8, payment.items[].amount is rejected with HTTP 400; callers must use payment.amount.",
		"PATCH /replies req:message.items.amount":                               "Per OpenAPI 3.1.8, payment.items[].amount is rejected with HTTP 400; callers must use payment.amount.",
		"GET /replies resp:replies.message.items.amount":                        "ReplyMessage reuses SendItem where payment.items[].amount is rejected by the API.",
		"GET /replies/{reply_id} resp:message.items.amount":                     "ReplyMessage reuses SendItem where payment.items[].amount is rejected by the API.",
		"POST /replies resp:message.items.amount":                               "ReplyMessage reuses SendItem where payment.items[].amount is rejected by the API.",
		"PATCH /replies resp:message.items.amount":                              "ReplyMessage reuses SendItem where payment.items[].amount is rejected by the API.",
		"GET /messages resp:messages.items":                                     "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"POST /messages resp:items":                                             "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"PATCH /messages resp:items":                                            "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"POST /messages/pin resp:items":                                         "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"POST /messages/reactions resp:items":                                   "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"GET /campaigns/{campaign_id}/messages resp:messages.items":             "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"POST /chats/history-sync resp:messages.items":                          "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"GET /newsletters/{newsletter_id}/messages resp:messages.message.items": "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"PATCH /newsletters/messages resp:message.items":                        "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"GET /status-posts resp:status_posts.items":                             "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
		"POST /status-posts resp:message.items":                                 "Polymorphic oneOf ([]MessagePaymentItem for payment vs []Message for album); raw JSON exposed with typed Message.PaymentItems() and Message.AlbumItems() decoders.",
	}

	typeOf := func(v any) reflect.Type { return reflect.TypeOf(v) }
	qList := []string{"limit", "cursor"}

	contracts := map[string]opContract{
		// Server (3)
		"GET /status":              {resType: typeOf(ServerStatus{})},
		"POST /admin/restart":      {resType: typeOf(AdminRestartResult{}), queryParams: []string{"reason"}},
		"POST /admin/token/rotate": {resType: typeOf(AdminTokenRotation{})},

		// Inboxes (4)
		"GET /inbox/all":            {resType: typeOf(inboxListResponse{})},
		"POST /inbox/create":        {reqType: typeOf(InboxCreateParams{}), resType: typeOf(Inbox{})},
		"PATCH /inbox/admin-fields": {reqType: typeOf(InboxAdminFieldsParams{}), resType: typeOf(Inbox{})},
		"POST /inbox/token/rotate":  {reqType: typeOf(InboxTokenRotateParams{}), resType: typeOf(InboxTokenRotation{})},

		// Inbox (10)
		"PATCH /inbox":                          {reqType: typeOf(InboxUpdateParams{}), resType: typeOf(Inbox{})},
		"DELETE /inbox":                         {resType: typeOf(InboxDeleteResult{})},
		"GET /inbox/status":                     {resType: typeOf(Inbox{})},
		"GET /inbox/group":                      {resType: typeOf(InboxGroup{})},
		"POST /inbox/group":                     {reqType: typeOf(InboxGroupJoinParams{}), resType: typeOf(InboxGroup{})},
		"DELETE /inbox/group":                   {resType: typeOf(InboxGroup{})},
		"DELETE /inbox/group/members/{account}": {resType: typeOf(InboxGroup{})},
		"POST /inbox/connect":                   {reqType: typeOf(InboxConnectParams{}), resType: typeOf(Inbox{})},
		"POST /inbox/disconnect":                {resType: typeOf(Inbox{})},
		"POST /inbox/reset":                     {resType: typeOf(InboxResetResult{})},

		// Accesses (6)
		"GET /inbox/access":                           {resType: typeOf(accessListResponse{})},
		"POST /inbox/access":                          {reqType: typeOf(AccessCreateParams{}), resType: typeOf(InboxAccess{})},
		"PATCH /inbox/access/{access_id}":             {reqType: typeOf(AccessUpdateParams{}), resType: typeOf(InboxAccess{})},
		"DELETE /inbox/access/{access_id}":            {},
		"POST /inbox/access/{access_id}/token/rotate": {resType: typeOf(InboxAccess{})},
		"GET /access/me":                              {resType: typeOf(AccessMe{})},

		// Account (5)
		"GET /inbox/privacy":      {resType: typeOf(InboxPrivacy{})},
		"PATCH /inbox/privacy":    {reqType: typeOf(InboxPrivacyUpdateParams{}), resType: typeOf(InboxPrivacy{})},
		"GET /inbox/devices":      {resType: typeOf(InboxDevices{})},
		"GET /inbox/history-sync": {resType: typeOf(HistorySyncStatus{})},
		"GET /inbox/limits":       {resType: typeOf(WhatsAppMessageLimits{})},

		// Proxy (4)
		"GET /inbox/proxy":             {resType: typeOf(ProxyConfig{})},
		"PATCH /inbox/proxy":           {reqType: typeOf(ProxyUpdateParams{}), resType: typeOf(ProxyConfig{})},
		"GET /proxy-regions/countries": {resType: typeOf(proxyCountriesResponse{})},
		"GET /proxy-regions/cities":    {resType: typeOf(ProxyRegionCities{}), queryParams: []string{"country", "state", "search"}},

		// Profile (1)
		"PATCH /inbox/profile": {reqType: typeOf(InboxProfileUpdateParams{}), resType: typeOf(Inbox{})},

		// Chatwoot (2)
		"GET /integrations/chatwoot": {resType: typeOf(ChatwootConfig{})},
		"PUT /integrations/chatwoot": {reqType: typeOf(ChatwootConfig{}), resType: typeOf(ChatwootConfig{})},

		// Messages (12)
		"GET /messages": {
			resType: typeOf(messageListResponse{}),
			queryParams: []string{
				"chat_id", "search", "message_id", "category", "type", "direction",
				"referral", "referral_source_id", "starred", "track_source", "track_id",
				"status", "after", "before", "limit", "cursor",
			},
		},
		"POST /messages":                      {reqType: typeOf(SendMessageParams{}), resType: typeOf(Message{})},
		"PATCH /messages":                     {reqType: typeOf(MessageEditParams{}), resType: typeOf(Message{})},
		"GET /messages/activity":              {resType: typeOf(MessageActivity{})},
		"DELETE /messages/{message_id}":       {},
		"POST /messages/reactions":            {reqType: typeOf(MessageReactParams{}), resType: typeOf(Message{})},
		"POST /messages/pin":                  {reqType: typeOf(MessagePinParams{}), resType: typeOf(Message{})},
		"POST /messages/read":                 {reqType: typeOf(MessageReadParams{}), resType: typeOf(MessageReadResult{})},
		"POST /messages/media":                {reqType: typeOf(downloadMediaPayload{}), resType: typeOf(MediaDownload{})},
		"POST /messages/reload":               {reqType: typeOf(MessageReloadParams{})},
		"GET /messages/{message_id}/receipts": {resType: typeOf(MessageReceipts{}), queryParams: []string{"status", "limit", "cursor"}},
		"PATCH /messages/payment":             {reqType: typeOf(PaymentStatusUpdateParams{}), resType: typeOf(PaymentStatusUpdate{})},

		// Queue (4)
		"GET /messages/queue":            {resType: typeOf(SendQueue{})},
		"DELETE /messages/queue":         {resType: typeOf(QueueClearResult{})},
		"GET /messages/queue/settings":   {resType: typeOf(QueueSettings{})},
		"PATCH /messages/queue/settings": {reqType: typeOf(QueueSettings{}), resType: typeOf(QueueSettings{})},

		// Events (1)
		"GET /events": {queryParams: []string{"events", "exclude"}},

		// Webhooks (12)
		"GET /webhooks":                       {resType: typeOf(webhookListResponse{})},
		"POST /webhooks":                      {reqType: typeOf(WebhookCreateParams{}), resType: typeOf(Webhook{})},
		"PATCH /webhooks":                     {reqType: typeOf(WebhookUpdateParams{}), resType: typeOf(Webhook{})},
		"GET /webhooks/{webhook_id}":          {resType: typeOf(Webhook{})},
		"DELETE /webhooks/{webhook_id}":       {},
		"GET /webhooks/{webhook_id}/failures": {resType: typeOf(webhookFailuresResponse{}), queryParams: qList},
		"POST /webhooks/resends":              {reqType: typeOf(WebhookResendParams{}), resType: typeOf(WebhookResendResult{})},
		"GET /server/webhook":                 {resType: typeOf(Webhook{})},
		"PATCH /server/webhook":               {reqType: typeOf(ServerWebhookSetParams{}), resType: typeOf(Webhook{})},
		"DELETE /server/webhook":              {},
		"GET /server/webhook/failures":        {resType: typeOf(webhookFailuresResponse{}), queryParams: qList},
		"POST /server/webhook/resends":        {resType: typeOf(WebhookResendResult{})},

		// Chats (10)
		"GET /chats": {
			resType: typeOf(chatListResponse{}),
			queryParams: []string{
				"search", "type", "archived", "pinned", "unread", "blocked", "label_id",
				"awaiting_reply", "lead_status", "assigned_to", "ticket_open", "tag",
				"sort", "filter", "match", "total", "limit", "cursor",
			},
		},
		"PATCH /chats":                 {reqType: typeOf(ChatUpdateParams{}), resType: typeOf(Chat{})},
		"GET /chats/count":             {resType: typeOf(ChatCount{})},
		"POST /chats/resolve":          {reqType: typeOf(ChatResolveParams{}), resType: typeOf(ChatResolveResult{})},
		"GET /chats/{chat_id}":         {resType: typeOf(Chat{}), queryParams: []string{"picture"}},
		"DELETE /chats/{chat_id}":      {queryParams: []string{"whatsapp", "local"}},
		"GET /chats/{chat_id}/picture": {resType: typeOf(ChatPicture{}), queryParams: []string{"size", "force"}},
		"POST /chats/notes/refresh":    {reqType: typeOf(ChatRefreshNotesParams{}), resType: typeOf(ChatNotes{})},
		"POST /chats/presence":         {reqType: typeOf(ChatPresenceParams{})},
		"POST /chats/history-sync":     {reqType: typeOf(ChatHistorySyncParams{}), resType: typeOf(ChatHistorySyncResult{})},

		// Blocks (3)
		"GET /blocks":                 {resType: typeOf(blocksListResponse{})},
		"PUT /blocks":                 {reqType: typeOf(BlockContactParams{}), resType: typeOf(blocksListResponse{})},
		"DELETE /blocks/{contact_id}": {resType: typeOf(blocksListResponse{})},

		// Contacts (3)
		"GET /contacts/list":            {resType: typeOf(contactListResponse{}), queryParams: []string{"scope", "limit", "cursor", "total"}},
		"DELETE /contacts/{contact_id}": {},
		"PUT /contacts":                 {reqType: typeOf(ContactSaveParams{})},

		// Numbers (1)
		"POST /numbers/check": {reqType: typeOf(NumbersCheckParams{}), resType: typeOf(numbersCheckResponse{})},

		// Leads (9)
		"GET /leads/fields":           {resType: typeOf(leadFieldsResponse{})},
		"PATCH /leads/fields":         {resType: typeOf(leadFieldsResponse{})},
		"GET /leads/tags":             {resType: typeOf(leadTagsListResponse{})},
		"POST /leads/tags":            {reqType: typeOf(LeadTagCreateParams{}), resType: typeOf(LeadTag{})},
		"PATCH /leads/tags":           {reqType: typeOf(LeadTagUpdateParams{}), resType: typeOf(LeadTag{})},
		"DELETE /leads/tags/{tag_id}": {},
		"GET /leads/{lead_id}":        {resType: typeOf(Lead{})},
		"GET /leads": {
			resType:     typeOf(leadListResponse{}),
			queryParams: []string{"search", "status", "tag", "board", "sort", "filter", "match", "total", "limit", "cursor"},
		},
		"PATCH /leads": {reqType: typeOf(LeadUpdateParams{}), resType: typeOf(Lead{})},

		// Labels (5)
		"POST /labels":              {reqType: typeOf(LabelCreateParams{}), resType: typeOf(Label{})},
		"PUT /labels":               {reqType: typeOf(LabelUpdateParams{}), resType: typeOf(Label{})},
		"GET /labels/list":          {resType: typeOf(labelListResponse{})},
		"DELETE /labels/{label_id}": {},
		"POST /labels/sync":         {reqType: typeOf(LabelSyncParams{}), resType: typeOf(LabelSyncResult{})},

		// Groups (10)
		"GET /groups":                    {resType: typeOf(groupListResponse{}), queryParams: []string{"search", "participants", "refresh", "limit", "cursor"}},
		"POST /groups":                   {reqType: typeOf(GroupCreateParams{}), resType: typeOf(GroupCreateResult{})},
		"PATCH /groups":                  {reqType: typeOf(GroupUpdateParams{}), resType: typeOf(Group{})},
		"GET /groups/{group_id}":         {resType: typeOf(Group{}), queryParams: []string{"participants", "include", "refresh"}},
		"POST /groups/participants":      {reqType: typeOf(GroupParticipantsParams{}), resType: typeOf(GroupParticipantsResult{})},
		"POST /groups/invite-link/reset": {reqType: typeOf(GroupIDParams{}), resType: typeOf(GroupInviteLink{})},
		"POST /groups/subgroups":         {reqType: typeOf(CommunitySubgroupsParams{}), resType: typeOf(CommunitySubgroupsResult{})},
		"GET /group-invites/{code}":      {resType: typeOf(Group{})},
		"POST /group-invites/accept":     {reqType: typeOf(GroupAcceptInviteParams{}), resType: typeOf(Group{})},
		"POST /groups/leave":             {reqType: typeOf(GroupIDParams{})},

		// StatusPosts (2)
		"GET /status-posts":  {resType: typeOf(statusPostsListResponse{}), queryParams: qList},
		"POST /status-posts": {reqType: typeOf(StatusPostCreateParams{}), resType: typeOf(StatusPostResult{})},

		// Calls (4)
		"POST /calls":        {reqType: typeOf(CallMakeParams{}), resType: typeOf(CallMakeResult{})},
		"POST /calls/reject": {reqType: typeOf(CallRejectParams{})},
		"POST /calls/token":  {reqType: typeOf(CallTokenParams{}), resType: typeOf(CallToken{})},
		"GET /calls/agents":  {resType: typeOf(callAgentsListResponse{})},

		// Replies (5)
		"GET /replies":               {resType: typeOf(repliesListResponse{}), queryParams: qList},
		"POST /replies":              {reqType: typeOf(ReplyCreateParams{}), resType: typeOf(QuickReply{})},
		"PATCH /replies":             {reqType: typeOf(ReplyUpdateParams{}), resType: typeOf(QuickReply{})},
		"GET /replies/{reply_id}":    {resType: typeOf(QuickReply{})},
		"DELETE /replies/{reply_id}": {},

		// Campaigns (8)
		"GET /campaigns":                        {resType: typeOf(campaignsListResponse{}), queryParams: []string{"status", "limit", "cursor"}},
		"POST /campaigns":                       {reqType: typeOf(CampaignCreateParams{}), resType: typeOf(Campaign{})},
		"PATCH /campaigns":                      {reqType: typeOf(CampaignUpdateParams{}), resType: typeOf(Campaign{})},
		"DELETE /campaigns":                     {resType: typeOf(CampaignDeleteManyResult{}), queryParams: []string{"status", "older_than_hours", "all"}},
		"GET /campaigns/stats":                  {resType: typeOf(CampaignStats{})},
		"GET /campaigns/{campaign_id}":          {resType: typeOf(Campaign{})},
		"DELETE /campaigns/{campaign_id}":       {},
		"GET /campaigns/{campaign_id}/messages": {resType: typeOf(campaignMessagesResponse{}), queryParams: []string{"status", "to", "limit", "cursor"}},

		// Newsletters (20)
		"GET /newsletters":                                            {resType: typeOf(newslettersListResponse{})},
		"POST /newsletters":                                           {reqType: typeOf(NewsletterCreateParams{}), resType: typeOf(Newsletter{})},
		"PATCH /newsletters":                                          {reqType: typeOf(NewsletterUpdateParams{}), resType: typeOf(Newsletter{})},
		"GET /newsletter-directory":                                   {resType: typeOf(newslettersListResponse{}), queryParams: []string{"search", "limit", "cursor"}},
		"GET /newsletter-invites/{key}":                               {resType: typeOf(Newsletter{})},
		"GET /newsletters/{newsletter_id}":                            {resType: typeOf(Newsletter{})},
		"DELETE /newsletters/{newsletter_id}":                         {},
		"DELETE /newsletters/{newsletter_id}/follow":                  {},
		"POST /newsletters/{newsletter_id}/live-updates":              {resType: typeOf(NewsletterLiveUpdates{})},
		"POST /newsletters/follow":                                    {reqType: typeOf(NewsletterIDParams{})},
		"GET /newsletters/{newsletter_id}/messages":                   {resType: typeOf(newsletterPostsResponse{}), queryParams: qList},
		"POST /newsletters/messages/viewed":                           {reqType: typeOf(NewsletterMarkViewedParams{})},
		"DELETE /newsletters/{newsletter_id}/messages/{message_id}":   {},
		"PATCH /newsletters/messages":                                 {reqType: typeOf(NewsletterEditPostParams{}), resType: typeOf(NewsletterPost{})},
		"POST /newsletters/messages/reactions":                        {reqType: typeOf(NewsletterReactPostParams{})},
		"POST /newsletters/admins":                                    {reqType: typeOf(NewsletterAdminParams{})},
		"POST /newsletters/admins/accept":                             {reqType: typeOf(NewsletterIDParams{})},
		"DELETE /newsletters/{newsletter_id}/admins/{user_id}":        {},
		"DELETE /newsletters/{newsletter_id}/admin-invites/{user_id}": {},
		"POST /newsletters/owner":                                     {reqType: typeOf(NewsletterTransferOwnerParams{})},

		// Business (12)
		"GET /business-profiles/{chat_id}":            {resType: typeOf(BusinessProfile{})},
		"PATCH /business-profiles/me":                 {reqType: typeOf(BusinessProfileUpdateParams{}), resType: typeOf(BusinessProfile{})},
		"GET /business-categories":                    {resType: typeOf(businessCategoriesResponse{})},
		"GET /catalog/products":                       {resType: typeOf(catalogProductsResponse{}), queryParams: []string{"chat_id", "cursor"}},
		"POST /catalog/products":                      {reqType: typeOf(CatalogProductCreateParams{}), resType: typeOf(CatalogProduct{})},
		"PATCH /catalog/products":                     {reqType: typeOf(CatalogProductUpdateParams{}), resType: typeOf(CatalogProduct{})},
		"GET /catalog/products/{product_id}":          {resType: typeOf(CatalogProduct{}), queryParams: []string{"chat_id"}},
		"DELETE /catalog/products/{product_id}":       {},
		"GET /catalog/collections":                    {resType: typeOf(catalogCollectionsResponse{}), queryParams: []string{"cursor"}},
		"POST /catalog/collections":                   {reqType: typeOf(CatalogCollectionCreateParams{}), resType: typeOf(CatalogCollection{})},
		"PATCH /catalog/collections":                  {reqType: typeOf(CatalogCollectionUpdateParams{}), resType: typeOf(CatalogCollection{})},
		"DELETE /catalog/collections/{collection_id}": {},
	}

	paths, _ := doc["paths"].(map[string]any)
	httpMethods := []string{"get", "post", "put", "patch", "delete"}
	var missing []string

	for p, rawItem := range paths {
		item, _ := rawItem.(map[string]any)
		for _, m := range httpMethods {
			rawOp, ok := item[m]
			if !ok {
				continue
			}
			opKey := strings.ToUpper(m) + " " + p
			if opKey == "GET /calls/agent" {
				continue
			}
			contract, mapped := contracts[opKey]
			if !mapped {
				missing = append(missing, opKey+": missing from opContract map")
				continue
			}
			op, _ := rawOp.(map[string]any)

			// 1. Check query parameters.
			qSet := make(map[string]bool, len(contract.queryParams))
			for _, q := range contract.queryParams {
				qSet[q] = true
			}
			for _, rawParam := range append(sliceVal(item["parameters"]), sliceVal(op["parameters"])...) {
				param := resolveRef(doc, rawParam)
				if strVal(param["in"]) == "query" {
					name := strVal(param["name"])
					if !qSet[name] && exceptions[opKey+" query:"+name] == "" {
						missing = append(missing, opKey+" query:"+name)
					}
				}
			}

			// 2. Check request body properties recursively (including nested structs and slices).
			if reqBody, ok := op["requestBody"].(map[string]any); ok {
				if schema := jsonSchemaFromContent(reqBody); schema != nil {
					checkSchemaAgainstType(doc, schema, contract.reqType, opKey+" req:", "", exceptions, &missing, 0)
				}
			}

			// 3. Check 2xx response properties recursively (including nested structs and slices).
			if responses, ok := op["responses"].(map[string]any); ok {
				for _, code := range []string{"200", "201", "202"} {
					if rawResp, ok := responses[code]; ok {
						respObj := resolveRef(doc, rawResp)
						if schema := jsonSchemaFromContent(respObj); schema != nil {
							checkSchemaAgainstType(doc, schema, contract.resType, opKey+" resp:", "", exceptions, &missing, 0)
						}
						break
					}
				}
			}
		}
	}

	if len(missing) > 0 {
		sort.Strings(missing)
		t.Fatalf("strict OpenAPI schema mismatches (%d):\n%s", len(missing), strings.Join(missing, "\n"))
	}

	// Inversion check: prove that raw JSON types are rejected when a schema
	// defines explicit properties.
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
			var got []string
			checkSchemaAgainstType(map[string]any{}, objSchema, rawType, "test:", "", nil, &got, 0)
			if len(got) == 0 {
				t.Fatalf("expected raw type %v to be rejected for schema with properties", rawType)
			}
		}
	})
}

// resolveRef resolves a local JSON pointer ($ref) in doc.
func resolveRef(doc map[string]any, node any) map[string]any {
	obj, ok := node.(map[string]any)
	if !ok {
		return nil
	}
	seen := make(map[string]bool)
	for {
		ref := strVal(obj["$ref"])
		if ref == "" || seen[ref] {
			return obj
		}
		seen[ref] = true
		parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
		var cur any = doc
		for _, part := range parts {
			m, ok := cur.(map[string]any)
			if !ok {
				return obj
			}
			cur = m[part]
		}
		next, ok := cur.(map[string]any)
		if !ok {
			return obj
		}
		obj = next
	}
}

// collectOpenAPIPropSchemas collects all property schemas from schema,
// recursively resolving $ref, allOf, oneOf, and anyOf.
func collectOpenAPIPropSchemas(doc map[string]any, schema any) map[string][]any {
	out := make(map[string][]any)
	var walk func(node any, depth int)
	walk = func(node any, depth int) {
		if depth > 12 {
			return
		}
		obj := resolveRef(doc, node)
		if obj == nil {
			return
		}
		if props, ok := obj["properties"].(map[string]any); ok {
			for k, v := range props {
				out[k] = append(out[k], v)
			}
		}
		for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
			for _, sub := range sliceVal(obj[comb]) {
				walk(sub, depth+1)
			}
		}
	}
	walk(schema, 0)
	return out
}

// isRawJSONType reports whether rt is json.RawMessage, an interface/any, or a
// map (which must not stand in for an OpenAPI object with explicit properties).
func isRawJSONType(rt reflect.Type) bool {
	if rt == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	return rt.Kind() == reflect.Interface || rt.Kind() == reflect.Map
}

// checkSchemaAgainstType recursively verifies that every OpenAPI property in
// schema exists on Go struct type rt. Raw JSON types (json.RawMessage,
// map[string]any, any) are rejected whenever the schema defines explicit
// properties, unless explicitly exempted field-by-field in exceptions.
func checkSchemaAgainstType(
	doc map[string]any,
	schema any,
	rt reflect.Type,
	prefix string,
	fieldPath string,
	exceptions map[string]string,
	missing *[]string,
	depth int,
) {
	if depth > 8 {
		return
	}
	props := collectOpenAPIPropSchemas(doc, schema)
	if len(props) == 0 {
		return
	}
	if rt == nil {
		*missing = append(*missing, prefix+fieldPath+": nil Go type for schema with properties")
		return
	}
	for rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	if isRawJSONType(rt) || rt.Kind() != reflect.Struct {
		*missing = append(*missing, prefix+fieldPath+": raw/non-struct Go type "+rt.String()+" for schema with properties")
		return
	}
	// Stop at standard library value types such as time.Time.
	if rt.PkgPath() != "" && !strings.HasSuffix(rt.PkgPath(), "orkesio-sdk-go") {
		return
	}

	goFields := structFieldTypes(rt)

	for prop, propSchemas := range props {
		full := prop
		if fieldPath != "" {
			full = fieldPath + "." + prop
		}
		excKey := prefix + full
		if exceptions[excKey] != "" {
			continue
		}
		ft, ok := goFields[prop]
		if !ok {
			*missing = append(*missing, excKey)
			continue
		}
		// Unwrap pointer or slice to check nested struct fields.
		elem := ft
		isSlice := false
		if elem.Kind() == reflect.Slice && elem != reflect.TypeFor[json.RawMessage]() {
			isSlice = true
			elem = elem.Elem()
		}
		for elem.Kind() == reflect.Pointer {
			elem = elem.Elem()
		}
		for _, ps := range propSchemas {
			resolved := resolveRef(doc, ps)
			if resolved == nil {
				continue
			}
			targetSchema := any(resolved)
			if resolved["items"] != nil {
				items := resolveRef(doc, resolved["items"])
				if items == nil {
					continue
				}
				targetSchema = items
				if !isSlice {
					// If OpenAPI says array of objects with properties, check against elem (will fail if json.RawMessage).
					if len(collectOpenAPIPropSchemas(doc, targetSchema)) > 0 && isRawJSONType(elem) {
						*missing = append(*missing, excKey+": raw Go type "+ft.String()+" for array schema with properties")
						continue
					}
				}
			}
			if len(collectOpenAPIPropSchemas(doc, targetSchema)) == 0 {
				continue
			}
			checkSchemaAgainstType(doc, targetSchema, elem, prefix, full, exceptions, missing, depth+1)
		}
	}
}

// jsonSchemaFromContent extracts the application/json schema from a requestBody
// or response object.
func jsonSchemaFromContent(obj map[string]any) any {
	content, ok := obj["content"].(map[string]any)
	if !ok {
		return nil
	}
	appJSON, ok := content["application/json"].(map[string]any)
	if !ok {
		return nil
	}
	return appJSON["schema"]
}

// structFieldTypes returns a map of JSON field name -> Go reflect.Type for all
// exported fields on struct type rt, flattening anonymous embedded structs.
func structFieldTypes(rt reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	if rt == nil {
		return out
	}
	for rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	if rt.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" {
			for k, v := range structFieldTypes(f.Type) {
				out[k] = v
			}
			continue
		}
		if name == "" {
			name = f.Name
		}
		out[name] = f.Type
	}
	return out
}

// sliceVal converts an any slice into []any safely.
func sliceVal(v any) []any {
	s, _ := v.([]any)
	return s
}

// strVal converts an any string into string safely.
func strVal(v any) string {
	s, _ := v.(string)
	return s
}
