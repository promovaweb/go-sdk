package chatwoot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// operationTypes maps an OpenAPI operation ("METHOD /path") to the Go types
// representing its JSON request body, query parameters, and JSON response body.
type operationTypes struct {
	// req is the Go struct type representing the JSON request body, if any.
	req reflect.Type
	// query lists query parameter names supported by the Go method/options.
	query []string
	// resp is the Go struct type representing the JSON response body, if any.
	resp reflect.Type
	// respUnwrap optionally drills into a response envelope property (for example,
	// "payload") before checking resp against the unwrapped schema.
	respUnwrap string
}

// TestOpenAPISchemaFieldCoverageByReflection reads openapi/openapi.json,
// resolves $ref, allOf, oneOf, and anyOf per operation, and verifies via
// reflection that every field (including nested objects and slices with Go
// struct types) declared on the operation's schema exists on the specific Go
// type mapped to that operation.
func TestOpenAPISchemaFieldCoverageByReflection(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("decode openapi/openapi.json: %v", err)
	}

	// Prove that ReportQueryOptions.toQuery actually emits all inbox_label_matrix query params.
	matrixQuery := (ReportQueryOptions{
		Since:         1700000000,
		Until:         1735689600,
		BusinessHours: new(true),
		InboxIDs:      []int64{1},
		LabelIDs:      []int64{2},
	}).toQuery()
	for _, wantParam := range []string{"since", "until", "business_hours", "inbox_ids", "label_ids"} {
		if matrixQuery.Get(wantParam) == "" {
			t.Fatalf("ReportQueryOptions.toQuery did not emit %q", wantParam)
		}
	}

	// Typed campaign envelopes used to reflect CampaignCreate / CampaignUpdate
	// recursively instead of stopping at an any field.
	type campaignCreateEnvelope struct {
		// Campaign holds the creation payload.
		Campaign CampaignCreate `json:"campaign"`
	}
	type campaignUpdateEnvelope struct {
		// Campaign holds the update payload.
		Campaign CampaignUpdate `json:"campaign"`
	}

	ops := map[string]operationTypes{
		"GET /accounts/{account_id}/conversations/{conversation_id}/messages":                          {resp: reflect.TypeFor[MessageListResult]()},
		"GET /api/v1/accounts/{account_id}":                                                            {resp: reflect.TypeFor[Account]()},
		"PATCH /api/v1/accounts/{account_id}":                                                          {req: reflect.TypeFor[AccountUpdate](), resp: reflect.TypeFor[Account]()},
		"POST /api/v1/accounts/{account_id}/actions/contact_merge":                                     {req: reflect.TypeFor[ContactMergeRequest](), resp: reflect.TypeFor[Contact](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/agent_bots":                                                 {resp: reflect.TypeFor[AgentBot]()},
		"POST /api/v1/accounts/{account_id}/agent_bots":                                                {req: reflect.TypeFor[AgentBotCreate](), resp: reflect.TypeFor[AgentBot]()},
		"GET /api/v1/accounts/{account_id}/agent_bots/{id}":                                            {resp: reflect.TypeFor[AgentBot]()},
		"PATCH /api/v1/accounts/{account_id}/agent_bots/{id}":                                          {req: reflect.TypeFor[AgentBotUpdate](), resp: reflect.TypeFor[AgentBot]()},
		"GET /api/v1/accounts/{account_id}/agents":                                                     {resp: reflect.TypeFor[Agent]()},
		"POST /api/v1/accounts/{account_id}/agents":                                                    {req: reflect.TypeFor[AgentCreate](), resp: reflect.TypeFor[Agent]()},
		"PATCH /api/v1/accounts/{account_id}/agents/{id}":                                              {req: reflect.TypeFor[AgentUpdate](), resp: reflect.TypeFor[Agent]()},
		"GET /api/v1/accounts/{account_id}/audit_logs":                                                 {query: []string{"page", "q", "types", "since", "until", "sort"}, resp: reflect.TypeFor[AuditLog](), respUnwrap: "audit_logs"},
		"GET /api/v1/accounts/{account_id}/automation_rules":                                           {resp: reflect.TypeFor[AutomationRule](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/automation_rules":                                          {req: reflect.TypeFor[AutomationRuleCreate](), resp: reflect.TypeFor[AutomationRule](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/automation_rules/{id}":                                      {resp: reflect.TypeFor[AutomationRule](), respUnwrap: "payload"},
		"PATCH /api/v1/accounts/{account_id}/automation_rules/{id}":                                    {req: reflect.TypeFor[AutomationRuleUpdate](), resp: reflect.TypeFor[AutomationRule](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/branded_email_layout":                                       {resp: reflect.TypeFor[BrandedEmailLayout]()},
		"PATCH /api/v1/accounts/{account_id}/branded_email_layout":                                     {resp: reflect.TypeFor[BrandedEmailLayout]()},
		"GET /api/v1/accounts/{account_id}/campaigns":                                                  {resp: reflect.TypeFor[Campaign]()},
		"POST /api/v1/accounts/{account_id}/campaigns":                                                 {req: reflect.TypeFor[campaignCreateEnvelope](), resp: reflect.TypeFor[Campaign]()},
		"GET /api/v1/accounts/{account_id}/campaigns/{id}":                                             {resp: reflect.TypeFor[Campaign]()},
		"PATCH /api/v1/accounts/{account_id}/campaigns/{id}":                                           {req: reflect.TypeFor[campaignUpdateEnvelope](), resp: reflect.TypeFor[Campaign]()},
		"GET /api/v1/accounts/{account_id}/canned_responses":                                           {resp: reflect.TypeFor[CannedResponse]()},
		"POST /api/v1/accounts/{account_id}/canned_responses":                                          {req: reflect.TypeFor[CannedResponseCreate](), resp: reflect.TypeFor[CannedResponse]()},
		"PATCH /api/v1/accounts/{account_id}/canned_responses/{id}":                                    {req: reflect.TypeFor[CannedResponseUpdate](), resp: reflect.TypeFor[CannedResponse]()},
		"GET /api/v1/accounts/{account_id}/contacts":                                                   {resp: reflect.TypeFor[Contact](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/contacts":                                                  {req: reflect.TypeFor[ContactCreate](), resp: reflect.TypeFor[Contact](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/contacts/export":                                           {req: reflect.TypeFor[ContactExportRequest]()},
		"POST /api/v1/accounts/{account_id}/contacts/filter":                                           {req: reflect.TypeFor[FilterRequest](), resp: reflect.TypeFor[Contact](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/contacts/search":                                            {resp: reflect.TypeFor[Contact](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/contacts/{id}":                                              {resp: reflect.TypeFor[Contact](), respUnwrap: "payload"},
		"PUT /api/v1/accounts/{account_id}/contacts/{id}":                                              {req: reflect.TypeFor[ContactUpdate]()},
		"GET /api/v1/accounts/{account_id}/contacts/{id}/contactable_inboxes":                          {resp: reflect.TypeFor[ContactInbox](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/contacts/{id}/conversations":                                {resp: reflect.TypeFor[Conversation](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/contacts/{id}/labels":                                       {resp: reflect.TypeFor[json.RawMessage]()},
		"POST /api/v1/accounts/{account_id}/contacts/{id}/labels":                                      {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v1/accounts/{account_id}/conversations":                                              {query: []string{"assignee_type", "status", "q", "inbox_id", "team_id", "labels", "sort_by", "page"}, resp: reflect.TypeFor[Conversation](), respUnwrap: "data.payload"},
		"POST /api/v1/accounts/{account_id}/conversations":                                             {req: reflect.TypeFor[ConversationCreate](), resp: reflect.TypeFor[Conversation]()},
		"POST /api/v1/accounts/{account_id}/conversations/filter":                                      {req: reflect.TypeFor[FilterRequest](), query: []string{"page", "sort_by"}, resp: reflect.TypeFor[Conversation](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/conversations/meta":                                         {resp: reflect.TypeFor[ConversationCounts](), respUnwrap: "meta"},
		"GET /api/v1/accounts/{account_id}/conversations/{conversation_id}":                            {resp: reflect.TypeFor[Conversation]()},
		"PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}":                          {req: reflect.TypeFor[ConversationUpdate](), resp: reflect.TypeFor[Conversation]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/assignments":               {req: reflect.TypeFor[ConversationAssignment](), resp: reflect.TypeFor[json.RawMessage]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/custom_attributes":         {req: reflect.TypeFor[ConversationCustomAttributesRequest]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/destroy_custom_attributes": {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels":                     {resp: reflect.TypeFor[json.RawMessage]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels":                    {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages":                   {resp: reflect.TypeFor[MessageListResult]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages":                  {req: reflect.TypeFor[MessageCreate](), resp: reflect.TypeFor[Message]()},
		"PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}":    {req: reflect.TypeFor[MessageUpdate](), resp: reflect.TypeFor[Message]()},
		"GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/reporting_events":           {resp: reflect.TypeFor[ReportingEvent]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_priority":           {req: reflect.TypeFor[json.RawMessage]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_status":             {req: reflect.TypeFor[ConversationToggleStatusRequest](), resp: reflect.TypeFor[ConversationToggleStatusResponse]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_typing_status":      {req: reflect.TypeFor[json.RawMessage]()},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/update_last_seen":          {resp: reflect.TypeFor[Conversation]()},
		"GET /api/v1/accounts/{account_id}/custom_attribute_definitions":                               {resp: reflect.TypeFor[CustomAttribute]()},
		"POST /api/v1/accounts/{account_id}/custom_attribute_definitions":                              {req: reflect.TypeFor[CustomAttributeCreate](), resp: reflect.TypeFor[CustomAttribute]()},
		"GET /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}":                          {resp: reflect.TypeFor[CustomAttribute]()},
		"PATCH /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}":                        {req: reflect.TypeFor[CustomAttributeUpdate](), resp: reflect.TypeFor[CustomAttribute]()},
		"GET /api/v1/accounts/{account_id}/custom_filters":                                             {resp: reflect.TypeFor[CustomFilter]()},
		"POST /api/v1/accounts/{account_id}/custom_filters":                                            {req: reflect.TypeFor[CustomFilterCreate](), resp: reflect.TypeFor[CustomFilter]()},
		"GET /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}":                          {resp: reflect.TypeFor[CustomFilter]()},
		"PATCH /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}":                        {req: reflect.TypeFor[CustomFilterUpdate](), resp: reflect.TypeFor[CustomFilter]()},
		"GET /api/v1/accounts/{account_id}/data_exports":                                               {query: []string{"status", "before_id"}, resp: reflect.TypeFor[DataExportListResult]()},
		"POST /api/v1/accounts/{account_id}/data_exports":                                              {req: reflect.TypeFor[DataExportCreate](), resp: reflect.TypeFor[DataExport]()},
		"POST /api/v1/accounts/{account_id}/data_exports/preview":                                      {req: reflect.TypeFor[DataExportPreviewRequest](), resp: reflect.TypeFor[DataExportPreviewResult]()},
		"GET /api/v1/accounts/{account_id}/data_exports/{id}":                                          {resp: reflect.TypeFor[DataExport]()},
		"GET /api/v1/accounts/{account_id}/data_exports/{id}/download":                                 {resp: reflect.TypeFor[DataExportDownload]()},
		"POST /api/v1/accounts/{account_id}/data_exports/{id}/rerun":                                   {resp: reflect.TypeFor[DataExport]()},
		"POST /api/v1/accounts/{account_id}/data_exports/{id}/retry":                                   {resp: reflect.TypeFor[DataExport]()},
		"POST /api/v1/accounts/{account_id}/inbox_members":                                             {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[Agent](), respUnwrap: "payload"},
		"PATCH /api/v1/accounts/{account_id}/inbox_members":                                            {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[Agent](), respUnwrap: "payload"},
		"DELETE /api/v1/accounts/{account_id}/inbox_members":                                           {req: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v1/accounts/{account_id}/inbox_members/{inbox_id}":                                   {resp: reflect.TypeFor[Agent](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/inboxes":                                                    {resp: reflect.TypeFor[Inbox](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/inboxes":                                                   {req: reflect.TypeFor[InboxCreate](), resp: reflect.TypeFor[Inbox]()},
		"GET /api/v1/accounts/{account_id}/inboxes/{id}":                                               {resp: reflect.TypeFor[Inbox]()},
		"PATCH /api/v1/accounts/{account_id}/inboxes/{id}":                                             {req: reflect.TypeFor[InboxUpdate](), resp: reflect.TypeFor[Inbox]()},
		"GET /api/v1/accounts/{account_id}/inboxes/{id}/message_templates":                             {resp: reflect.TypeFor[MessageTemplatesResult]()},
		"POST /api/v1/accounts/{account_id}/inboxes/{id}/set_agent_bot":                                {req: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v1/accounts/{account_id}/integrations/apps":                                          {resp: reflect.TypeFor[IntegrationApp](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/integrations/hooks":                                        {req: reflect.TypeFor[IntegrationHookCreate](), resp: reflect.TypeFor[IntegrationHook]()},
		"PATCH /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}":                             {req: reflect.TypeFor[IntegrationHookUpdate](), resp: reflect.TypeFor[IntegrationHook]()},
		"GET /api/v1/accounts/{account_id}/labels":                                                     {resp: reflect.TypeFor[Label](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/labels":                                                    {req: reflect.TypeFor[LabelCreate](), resp: reflect.TypeFor[Label](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/labels/{id}":                                                {resp: reflect.TypeFor[Label](), respUnwrap: "payload"},
		"PATCH /api/v1/accounts/{account_id}/labels/{id}":                                              {req: reflect.TypeFor[LabelUpdate](), resp: reflect.TypeFor[Label](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/portals":                                                    {resp: reflect.TypeFor[Portal](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/portals":                                                   {req: reflect.TypeFor[PortalCreate](), resp: reflect.TypeFor[Portal](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/portals/{portal_slug}":                                      {resp: reflect.TypeFor[Portal]()},
		"PATCH /api/v1/accounts/{account_id}/portals/{portal_slug}":                                    {req: reflect.TypeFor[PortalUpdate](), resp: reflect.TypeFor[Portal](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/portals/{portal_slug}/articles":                            {req: reflect.TypeFor[ArticleCreate](), resp: reflect.TypeFor[Article](), respUnwrap: "payload"},
		"POST /api/v1/accounts/{account_id}/portals/{portal_slug}/categories":                          {req: reflect.TypeFor[CategoryCreate](), resp: reflect.TypeFor[Category](), respUnwrap: "payload"},
		"GET /api/v1/accounts/{account_id}/reporting_events":                                           {resp: reflect.TypeFor[ReportingEventsResult]()},
		"GET /api/v1/accounts/{account_id}/teams":                                                      {resp: reflect.TypeFor[Team]()},
		"POST /api/v1/accounts/{account_id}/teams":                                                     {req: reflect.TypeFor[TeamCreate](), resp: reflect.TypeFor[Team]()},
		"GET /api/v1/accounts/{account_id}/teams/{team_id}":                                            {resp: reflect.TypeFor[Team]()},
		"PATCH /api/v1/accounts/{account_id}/teams/{team_id}":                                          {req: reflect.TypeFor[TeamUpdate](), resp: reflect.TypeFor[Team]()},
		"GET /api/v1/accounts/{account_id}/teams/{team_id}/team_members":                               {resp: reflect.TypeFor[Agent]()},
		"POST /api/v1/accounts/{account_id}/teams/{team_id}/team_members":                              {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[Agent]()},
		"PATCH /api/v1/accounts/{account_id}/teams/{team_id}/team_members":                             {req: reflect.TypeFor[json.RawMessage](), resp: reflect.TypeFor[Agent]()},
		"DELETE /api/v1/accounts/{account_id}/teams/{team_id}/team_members":                            {req: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v1/accounts/{account_id}/webhooks":                                                   {resp: reflect.TypeFor[Webhook](), respUnwrap: "payload.webhooks"},
		"POST /api/v1/accounts/{account_id}/webhooks":                                                  {req: reflect.TypeFor[WebhookCreate](), resp: reflect.TypeFor[Webhook](), respUnwrap: "payload.webhook"},
		"PATCH /api/v1/accounts/{account_id}/webhooks/{webhook_id}":                                    {req: reflect.TypeFor[WebhookUpdate](), resp: reflect.TypeFor[Webhook](), respUnwrap: "payload.webhook"},
		"GET /api/v1/profile":                                                                        {resp: reflect.TypeFor[Profile]()},
		"PUT /api/v1/profile":                                                                        {req: reflect.TypeFor[ProfileUpdate](), resp: reflect.TypeFor[Profile]()},
		"GET /api/v2/accounts/{account_id}/reports":                                                  {resp: reflect.TypeFor[ReportPoint]()},
		"GET /api/v2/accounts/{account_id}/reports/conversations":                                    {resp: reflect.TypeFor[ConversationMetrics]()},
		"GET /api/v2/accounts/{account_id}/reports/conversations/":                                   {resp: reflect.TypeFor[AgentConversationMetrics]()},
		"GET /api/v2/accounts/{account_id}/reports/inbox_label_matrix":                               {query: []string{"inbox_ids", "label_ids", "since", "until", "business_hours"}, resp: reflect.TypeFor[InboxLabelMatrixResult]()},
		"GET /api/v2/accounts/{account_id}/reports/outgoing_messages_count":                          {resp: reflect.TypeFor[json.RawMessage]()},
		"GET /api/v2/accounts/{account_id}/reports/summary":                                          {resp: reflect.TypeFor[ReportSummary]()},
		"GET /api/v2/accounts/{account_id}/summary_reports/agent":                                    {resp: reflect.TypeFor[EntitySummaryReport]()},
		"GET /api/v2/accounts/{account_id}/summary_reports/inbox":                                    {resp: reflect.TypeFor[EntitySummaryReport]()},
		"GET /api/v2/accounts/{account_id}/summary_reports/team":                                     {resp: reflect.TypeFor[EntitySummaryReport]()},
		"POST /platform/api/v1/accounts":                                                             {req: reflect.TypeFor[PlatformAccountCreate](), resp: reflect.TypeFor[PlatformAccount]()},
		"GET /platform/api/v1/accounts/{account_id}":                                                 {resp: reflect.TypeFor[PlatformAccount]()},
		"PATCH /platform/api/v1/accounts/{account_id}":                                               {req: reflect.TypeFor[PlatformAccountUpdate](), resp: reflect.TypeFor[PlatformAccount]()},
		"GET /platform/api/v1/accounts/{account_id}/account_users":                                   {resp: reflect.TypeFor[PlatformAccountUser]()},
		"POST /platform/api/v1/accounts/{account_id}/account_users":                                  {req: reflect.TypeFor[PlatformAccountUserCreate](), resp: reflect.TypeFor[PlatformAccountUser]()},
		"GET /platform/api/v1/agent_bots":                                                            {resp: reflect.TypeFor[AgentBot]()},
		"POST /platform/api/v1/agent_bots":                                                           {req: reflect.TypeFor[AgentBotCreate](), resp: reflect.TypeFor[AgentBot]()},
		"GET /platform/api/v1/agent_bots/{id}":                                                       {resp: reflect.TypeFor[AgentBot]()},
		"PATCH /platform/api/v1/agent_bots/{id}":                                                     {req: reflect.TypeFor[AgentBotUpdate](), resp: reflect.TypeFor[AgentBot]()},
		"POST /platform/api/v1/users":                                                                {req: reflect.TypeFor[PlatformUserCreate](), resp: reflect.TypeFor[PlatformUser]()},
		"GET /platform/api/v1/users/{id}":                                                            {resp: reflect.TypeFor[PlatformUser]()},
		"PATCH /platform/api/v1/users/{id}":                                                          {req: reflect.TypeFor[PlatformUserUpdate](), resp: reflect.TypeFor[PlatformUser]()},
		"GET /platform/api/v1/users/{id}/login":                                                      {resp: reflect.TypeFor[PlatformUserLogin]()},
		"POST /platform/api/v1/users/{id}/token":                                                     {resp: reflect.TypeFor[PlatformUserToken]()},
		"GET /public/api/v1/inboxes/{inbox_identifier}":                                              {resp: reflect.TypeFor[PublicInbox]()},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts":                                    {req: reflect.TypeFor[PublicContactCreate](), resp: reflect.TypeFor[PublicContact]()},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}":                {resp: reflect.TypeFor[PublicContact]()},
		"PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}":              {req: reflect.TypeFor[PublicContactUpdate](), resp: reflect.TypeFor[PublicContact]()},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations":  {query: []string{"identifier_hash"}, resp: reflect.TypeFor[PublicConversation]()},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations": {req: reflect.TypeFor[PublicConversationCreate](), query: []string{"identifier_hash"}, resp: reflect.TypeFor[PublicConversation]()},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}": {
			query: []string{"identifier_hash"}, resp: reflect.TypeFor[PublicConversation](),
		},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages": {
			query: []string{"identifier_hash"}, resp: reflect.TypeFor[Message](),
		},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages": {
			req: reflect.TypeFor[PublicMessageCreate](), query: []string{"identifier_hash"},
		},
		"PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages/{message_id}": {
			req: reflect.TypeFor[PublicMessageUpdate](), query: []string{"identifier_hash"},
		},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_status": {
			query: []string{"identifier_hash"}, resp: reflect.TypeFor[PublicConversation](),
		},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_typing": {
			query: []string{"identifier_hash", "typing_status"}, resp: reflect.TypeFor[json.RawMessage](),
		},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/update_last_seen": {
			query: []string{"identifier_hash"},
		},
	}

	// Strictly justified per-operation exceptions: binary multipart fields
	// handled by dedicated streaming methods, polymorphic Message.Sender
	// (decoded via DecodeSenderContact/DecodeSenderAgent/DecodeSenderBot), and
	// OpenAPI's contact_detail wrapper quirk on v1 message-list meta.contact.
	exceptions := map[string]map[string]string{
		"GET /accounts/{account_id}/conversations/{conversation_id}/messages": {
			"resp:payload.sender": "polymorphic sender (Contact/Agent/AgentBot); decoded via Message.DecodeSender*",
		},
		"GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages": {
			"resp:meta.contact.payload": "OpenAPI references contact_detail wrapper, while runtime returns flat contact fields",
		},
		"POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages": {
			"req:attachments": "streamed via CreateWithAttachments multipart/form-data",
		},
		"PUT /api/v1/profile": {
			"req:avatar": "streamed via UpdateAvatar multipart/form-data",
		},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations": {
			"resp:messages.sender": "polymorphic sender (Contact/Agent/AgentBot); decoded via Message.DecodeSender*",
		},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations": {
			"resp:messages.sender": "polymorphic sender (Contact/Agent/AgentBot); decoded via Message.DecodeSender*",
		},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}": {
			"resp:messages.sender": "polymorphic sender (Contact/Agent/AgentBot); decoded via Message.DecodeSender*",
		},
		"GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages": {
			"resp:sender": "polymorphic sender (Contact/Agent/AgentBot); decoded via Message.DecodeSender*",
		},
		"POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_status": {
			"resp:messages.sender": "polymorphic sender (Contact/Agent/AgentBot); decoded via Message.DecodeSender*",
		},
	}

	outOfScope := map[string]bool{
		"GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/attachments": true,
		"POST /api/v1/accounts/{account_id}/contacts/{id}/contact_inboxes":              true,
		"POST /api/v1/accounts/{account_id}/contacts/import":                            true,
	}

	pathsMap, _ := spec["paths"].(map[string]any)
	var failures []string

	// Exhaustiveness gate: every implemented OpenAPI operation with typed request
	// or 200-response schema properties must be registered in ops so no endpoint
	// can ever be silently skipped.
	for pathTmpl, rawItem := range pathsMap {
		item, _ := rawItem.(map[string]any)
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			opObj, _ := item[method].(map[string]any)
			if opObj == nil {
				continue
			}
			opKey := strings.ToUpper(method) + " " + pathTmpl
			if outOfScope[opKey] {
				continue
			}
			reqSchema := digMap(opObj, "requestBody", "content", "application/json", "schema")
			respSchema := digMap(opObj, "responses", "200", "content", "application/json", "schema")
			hasReq := len(collectSchemaPropertySchemas(spec, reqSchema, 0)) > 0
			hasResp := len(collectSchemaPropertySchemas(spec, respSchema, 0)) > 0
			if (hasReq || hasResp) && ops[opKey].req == nil && ops[opKey].resp == nil {
				failures = append(failures, opKey+": missing from ops reflection table")
			}
		}
	}

	keys := make([]string, 0, len(ops))
	for k := range ops {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, opKey := range keys {
		mapping := ops[opKey]
		parts := strings.SplitN(opKey, " ", 2)
		method := strings.ToLower(parts[0])
		pathTmpl := parts[1]

		pathItem, _ := pathsMap[pathTmpl].(map[string]any)
		opObj, _ := pathItem[method].(map[string]any)
		if opObj == nil {
			t.Fatalf("operation %s not found in openapi.json", opKey)
		}

		// 1. Verify query parameters.
		if len(mapping.query) > 0 {
			haveQ := make(map[string]bool, len(mapping.query))
			for _, q := range mapping.query {
				haveQ[q] = true
			}
			for _, qName := range extractQueryParams(spec, opObj) {
				if haveQ[qName] || exceptions[opKey]["query:"+qName] != "" {
					continue
				}
				failures = append(failures, opKey+": missing query param "+qName)
			}
		}

		// 2. Verify request body schema properties (including nested Go structs).
		if mapping.req != nil {
			reqSchema := digMap(opObj, "requestBody", "content", "application/json", "schema")
			checkSchemaAgainstType(spec, opKey, "req", "", reqSchema, mapping.req, exceptions[opKey], &failures, 0)
		}

		// 3. Verify 200 response schema properties (including nested Go structs).
		if mapping.resp != nil {
			respSchema := digMap(opObj, "responses", "200", "content", "application/json", "schema")
			if mapping.respUnwrap != "" {
				respSchema = unwrapSchemaPath(spec, respSchema, mapping.respUnwrap)
			}
			checkSchemaAgainstType(spec, opKey, "resp", "", respSchema, mapping.resp, exceptions[opKey], &failures, 0)
		}
	}

	if len(failures) > 0 {
		sort.Strings(failures)
		t.Fatalf("OpenAPI reflection schema mismatches (%d):\n%s", len(failures), strings.Join(failures, "\n"))
	}
}

// checkSchemaAgainstType recursively checks OpenAPI schema properties against
// Go struct fields. Fields typed as json.RawMessage, map, Timestamp, or Secret
// are treated as leaf-covered.
func checkSchemaAgainstType(
	spec map[string]any,
	opKey, dir, prefix string,
	schema map[string]any,
	goType reflect.Type,
	opExceptions map[string]string,
	failures *[]string,
	depth int,
) {
	if schema == nil || goType == nil || depth > 5 {
		return
	}
	goType = unwrapGoType(goType)
	if isLeafGoType(goType) || goType.Kind() != reflect.Struct {
		return
	}
	fields := structJSONFieldTypes(goType)
	props := collectSchemaPropertySchemas(spec, schema, 0)
	for prop, propSchema := range props {
		fullName := prop
		if prefix != "" {
			fullName = prefix + "." + prop
		}
		if opExceptions[dir+":"+fullName] != "" {
			continue
		}
		ft, ok := fields[prop]
		if !ok {
			*failures = append(*failures, opKey+": missing "+dir+" field "+fullName+" on "+goType.Name())
			continue
		}
		// Recursively validate nested objects and slices. If the OpenAPI schema
		// defines explicit properties, json.RawMessage/map/any is rejected unless
		// explicitly justified in opExceptions.
		nestedType := unwrapGoType(ft)
		if nestedType == reflect.TypeFor[Timestamp]() || nestedType == reflect.TypeFor[Secret]() {
			continue
		}
		if nestedType.Kind() == reflect.Struct {
			checkSchemaAgainstType(spec, opKey, dir, fullName, propSchema, nestedType, opExceptions, failures, depth+1)
			continue
		}
		if isUntypedDynamicGoType(nestedType) {
			if len(collectSchemaPropertySchemas(spec, propSchema, 0)) > 0 {
				*failures = append(*failures, opKey+": untyped "+dir+" field "+fullName+" on "+goType.Name()+" (schema defines properties)")
			}
		}
	}
}

// isUntypedDynamicGoType reports whether t is a raw/untyped Go container
// (json.RawMessage, map, or interface/any).
func isUntypedDynamicGoType(t reflect.Type) bool {
	return t == reflect.TypeFor[json.RawMessage]() || t.Kind() == reflect.Map || t.Kind() == reflect.Interface
}

// unwrapGoType strips pointer and slice layers to inspect the underlying element type.
func unwrapGoType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		if t == reflect.TypeFor[json.RawMessage]() {
			return t
		}
		t = t.Elem()
	}
	return t
}

// isLeafGoType reports whether t is an intentionally opaque or scalar wrapper
// type (json.RawMessage, Timestamp, Secret, map, or interface/any).
func isLeafGoType(t reflect.Type) bool {
	if t == reflect.TypeFor[json.RawMessage]() ||
		t == reflect.TypeFor[Timestamp]() ||
		t == reflect.TypeFor[Secret]() {
		return true
	}
	return t.Kind() == reflect.Map || t.Kind() == reflect.Interface
}

// structJSONFieldTypes maps each JSON tag name on struct typ to its Go field type.
func structJSONFieldTypes(typ reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type)
	if typ.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name == "" {
			name = f.Name
		}
		out[name] = f.Type
	}
	return out
}

// extractQueryParams returns all query parameter names declared on opObj.
func extractQueryParams(spec, opObj map[string]any) []string {
	rawParams, _ := opObj["parameters"].([]any)
	var out []string
	for _, p := range rawParams {
		pm, _ := p.(map[string]any)
		pm = resolveSchemaRef(spec, pm)
		if pm["in"] == "query" {
			if name, ok := pm["name"].(string); ok && name != "" {
				out = append(out, name)
			}
		}
	}
	return out
}

// collectSchemaPropertySchemas resolves $ref, allOf, oneOf, and anyOf to return
// a map of property name -> property schema for an object (or array items).
func collectSchemaPropertySchemas(spec, schema map[string]any, depth int) map[string]map[string]any {
	out := make(map[string]map[string]any)
	if schema == nil || depth > 8 {
		return out
	}
	schema = resolveSchemaRef(spec, schema)
	if schema == nil {
		return out
	}
	if props, ok := schema["properties"].(map[string]any); ok {
		for k, v := range props {
			vm, _ := v.(map[string]any)
			out[k] = vm
		}
	}
	for _, comb := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := schema[comb].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					for k, v := range collectSchemaPropertySchemas(spec, m, depth+1) {
						out[k] = v
					}
				}
			}
		}
	}
	if items, ok := schema["items"].(map[string]any); ok && len(out) == 0 {
		for k, v := range collectSchemaPropertySchemas(spec, items, depth+1) {
			out[k] = v
		}
	}
	return out
}

// resolveSchemaRef follows local JSON Pointer $ref references inside spec.
func resolveSchemaRef(spec, obj map[string]any) map[string]any {
	if obj == nil {
		return nil
	}
	ref, ok := obj["$ref"].(string)
	if !ok || !strings.HasPrefix(ref, "#/") {
		return obj
	}
	cur := any(spec)
	for part := range strings.SplitSeq(strings.TrimPrefix(ref, "#/"), "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	res, _ := cur.(map[string]any)
	return resolveSchemaRef(spec, res)
}

// unwrapSchemaPath follows dot-separated property names through $ref/allOf
// envelopes (for example, "payload" or "data.payload").
func unwrapSchemaPath(spec, schema map[string]any, path string) map[string]any {
	cur := schema
	for seg := range strings.SplitSeq(path, ".") {
		props := collectSchemaPropertySchemas(spec, cur, 0)
		next, ok := props[seg]
		if !ok || next == nil {
			return nil
		}
		cur = next
	}
	return cur
}

// digMap navigates nested map[string]any keys safely.
func digMap(m map[string]any, keys ...string) map[string]any {
	cur := m
	for _, k := range keys {
		if cur == nil {
			return nil
		}
		next, _ := cur[k].(map[string]any)
		cur = next
	}
	return cur
}
