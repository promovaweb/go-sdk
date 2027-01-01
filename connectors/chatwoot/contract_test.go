package chatwoot_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestOpenAPIContractCoverage exercises every implemented REST operation across
// the Application, Client, and Platform APIs against the strict fake server and
// verifies 100% alignment with openapi/openapi.json (excluding only the three
// documented out-of-scope operations).
func TestOpenAPIContractCoverage(t *testing.T) {
	rawSpec, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err = json.Unmarshal(rawSpec, &spec); err != nil {
		t.Fatalf("decode openapi/openapi.json: %v", err)
	}

	excluded := map[string]bool{
		"GET /accounts/{account_id}/conversations/{conversation_id}/messages": true, // malformed path missing /api/v1 prefix
		"GET /api/v2/accounts/{account_id}/reports/conversations/":            true, // trailing-slash duplicate of /reports/conversations
		"GET /survey/responses/{conversation_uuid}":                           true, // public HTML CSAT survey page
	}

	srv := chatwoottest.NewServer(t)
	app, err := srv.Client(chatwoot.WithRetry(chatwoot.NoRetry()))
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	plat, err := srv.PlatformClient(chatwoot.WithRetry(chatwoot.NoRetry()))
	if err != nil {
		t.Fatalf("srv.PlatformClient: %v", err)
	}
	pub, err := srv.PublicClient(chatwoot.WithRetry(chatwoot.NoRetry()))
	if err != nil {
		t.Fatalf("srv.PublicClient: %v", err)
	}

	ctx := context.Background()
	must := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s failed: %v", name, err)
		}
	}

	// --- Application API ---
	_, _, err = app.Profile.Get(ctx)
	must("Profile.Get", err)
	_, _, err = app.Profile.Update(ctx, chatwoot.ProfileUpdate{Name: new("Agent")})
	must("Profile.Update", err)

	_, _, err = app.Account.Get(ctx, 1)
	must("Account.Get", err)
	_, _, err = app.Account.Update(ctx, 1, chatwoot.AccountUpdate{Name: new("Acme")})
	must("Account.Update", err)

	// Contacts (15)
	_, _, err = app.Contacts.List(ctx, 1, chatwoot.ContactListOptions{Page: 1, Sort: "name"})
	must("Contacts.List", err)
	for _, iterErr := range app.Contacts.All(ctx, 1, chatwoot.ContactListOptions{Sort: "multi"}) {
		must("Contacts.All", iterErr)
		break
	}
	_, _, err = app.Contacts.Create(ctx, 1, chatwoot.ContactCreate{InboxID: 1, Name: new("Jane")})
	must("Contacts.Create", err)
	_, _, err = app.Contacts.Get(ctx, 1, 10)
	must("Contacts.Get", err)
	_, _, err = app.Contacts.Update(ctx, 1, 10, chatwoot.ContactUpdate{Name: new("Jane")})
	must("Contacts.Update", err)
	_, err = app.Contacts.Delete(ctx, 1, 10)
	must("Contacts.Delete", err)
	_, _, err = app.Contacts.Search(ctx, 1, chatwoot.ContactSearchOptions{Query: "jane", Page: 1, Sort: "name", IncludeContactInboxes: true})
	must("Contacts.Search", err)
	_, _, err = app.Contacts.Filter(ctx, 1, chatwoot.FilterRequest{Payload: []chatwoot.FilterCondition{{AttributeKey: "email", FilterOperator: "contains", Values: []any{"@"}}}}, chatwoot.PageOptions{Page: 1})
	must("Contacts.Filter", err)
	for _, iterErr := range app.Contacts.FilterAll(ctx, 1, chatwoot.FilterRequest{Payload: []chatwoot.FilterCondition{{AttributeKey: "email", FilterOperator: "contains", Values: []any{"@"}}}}, chatwoot.PageOptions{}) {
		must("Contacts.FilterAll", iterErr)
	}
	_, _, err = app.Contacts.Conversations(ctx, 1, 10)
	must("Contacts.Conversations", err)
	_, _, err = app.Contacts.ContactableInboxes(ctx, 1, 10)
	must("Contacts.ContactableInboxes", err)
	_, _, err = app.Contacts.CreateInbox(ctx, 1, 10, chatwoot.ContactCreateInboxRequest{InboxID: 1, SourceID: "s1"})
	must("Contacts.CreateInbox", err)
	_, _, err = app.Contacts.Merge(ctx, 1, chatwoot.ContactMergeRequest{BaseContactID: 10, MergeContactID: 11})
	must("Contacts.Merge", err)
	_, _, err = app.Contacts.ListLabels(ctx, 1, 10)
	must("Contacts.ListLabels", err)
	_, _, err = app.Contacts.SetLabels(ctx, 1, 10, []string{"vip"})
	must("Contacts.SetLabels", err)
	_, _, err = app.Contacts.Export(ctx, 1, chatwoot.ContactExportRequest{Label: "vip"})
	must("Contacts.Export", err)
	_, _, err = app.Contacts.RerunExport(ctx, 1, 50)
	must("Contacts.RerunExport", err)

	// Conversations (16)
	_, _, err = app.Conversations.List(ctx, 1, chatwoot.ConversationListOptions{AssigneeType: "all", Status: chatwoot.ConversationStatusOpen, Query: "hi", InboxID: 1, TeamID: 1, Labels: []string{"vip"}, Page: 1})
	must("Conversations.List", err)
	for _, iterErr := range app.Conversations.All(ctx, 1, chatwoot.ConversationListOptions{Query: "multi"}) {
		must("Conversations.All", iterErr)
		break
	}
	_, _, err = app.Conversations.Create(ctx, 1, chatwoot.ConversationCreate{SourceID: "s1", InboxID: 1})
	must("Conversations.Create", err)
	_, _, err = app.Conversations.Get(ctx, 1, 100)
	must("Conversations.Get", err)
	_, _, err = app.Conversations.Update(ctx, 1, 100, chatwoot.ConversationUpdate{Priority: new(chatwoot.PriorityHigh)})
	must("Conversations.Update", err)
	_, _, err = app.Conversations.Filter(ctx, 1, chatwoot.FilterRequest{Payload: []chatwoot.FilterCondition{{AttributeKey: "status", FilterOperator: "equal_to", Values: []any{"open"}}}}, chatwoot.ConversationFilterOptions{Page: 1, SortBy: "last_activity_at_desc"})
	must("Conversations.Filter", err)
	for _, iterErr := range app.Conversations.FilterAll(ctx, 1, chatwoot.FilterRequest{Payload: []chatwoot.FilterCondition{{AttributeKey: "status", FilterOperator: "equal_to", Values: []any{"open"}}}}, chatwoot.ConversationFilterOptions{}) {
		must("Conversations.FilterAll", iterErr)
	}
	_, _, err = app.Conversations.Meta(ctx, 1, chatwoot.ConversationListOptions{Status: chatwoot.ConversationStatusOpen, Query: "x", InboxID: 1, TeamID: 1, Labels: []string{"vip"}})
	must("Conversations.Meta", err)
	_, _, err = app.Conversations.Assign(ctx, 1, 100, chatwoot.ConversationAssignment{AssigneeID: new(int64(2))})
	must("Conversations.Assign", err)
	_, _, err = app.Conversations.ToggleStatus(ctx, 1, 100, chatwoot.ConversationToggleStatusRequest{Status: chatwoot.ConversationStatusResolved})
	must("Conversations.ToggleStatus", err)
	_, err = app.Conversations.TogglePriority(ctx, 1, 100, chatwoot.PriorityUrgent)
	must("Conversations.TogglePriority", err)
	_, err = app.Conversations.ToggleTyping(ctx, 1, 100, chatwoot.ConversationToggleTypingRequest{TypingStatus: chatwoot.TypingStatusOn})
	must("Conversations.ToggleTyping", err)
	_, _, err = app.Conversations.UpdateLastSeen(ctx, 1, 100)
	must("Conversations.UpdateLastSeen", err)
	_, _, err = app.Conversations.ListLabels(ctx, 1, 100)
	must("Conversations.ListLabels", err)
	_, _, err = app.Conversations.SetLabels(ctx, 1, 100, []string{"support"})
	must("Conversations.SetLabels", err)
	_, _, err = app.Conversations.SetCustomAttributes(ctx, 1, 100, chatwoot.ConversationCustomAttributesRequest{CustomAttributes: map[string]any{"plan": "pro"}, Merge: new(true)})
	must("Conversations.SetCustomAttributes", err)
	_, _, err = app.Conversations.DestroyCustomAttributes(ctx, 1, 100, []string{"plan"})
	must("Conversations.DestroyCustomAttributes", err)
	_, _, err = app.Conversations.ReportingEvents(ctx, 1, 100)
	must("Conversations.ReportingEvents", err)

	// Messages (4)
	_, _, err = app.Messages.List(ctx, 1, 100, chatwoot.MessageListOptions{Before: 500, After: 100})
	must("Messages.List", err)
	_, _, err = app.Messages.Create(ctx, 1, 100, chatwoot.MessageCreate{Content: "Hi", MessageType: chatwoot.MessageTypeOutgoing})
	must("Messages.Create", err)
	_, _, err = app.Messages.Update(ctx, 1, 100, 500, chatwoot.MessageUpdate{Status: "read"})
	must("Messages.Update", err)
	_, err = app.Messages.Delete(ctx, 1, 100, 500)
	must("Messages.Delete", err)

	// Inboxes (13)
	_, _, err = app.Inboxes.List(ctx, 1)
	must("Inboxes.List", err)
	_, _, err = app.Inboxes.Create(ctx, 1, chatwoot.InboxCreate{Name: "API", Channel: &chatwoot.InboxChannelConfig{Type: "api"}})
	must("Inboxes.Create", err)
	_, _, err = app.Inboxes.Get(ctx, 1, 1)
	must("Inboxes.Get", err)
	_, _, err = app.Inboxes.Update(ctx, 1, 1, chatwoot.InboxUpdate{Name: new("API 2")})
	must("Inboxes.Update", err)
	_, _, err = app.Inboxes.ListMembers(ctx, 1, 1)
	must("Inboxes.ListMembers", err)
	_, _, err = app.Inboxes.AddMembers(ctx, 1, chatwoot.InboxMembersRequest{InboxID: 1, UserIDs: []int64{2}})
	must("Inboxes.AddMembers", err)
	_, _, err = app.Inboxes.UpdateMembers(ctx, 1, chatwoot.InboxMembersRequest{InboxID: 1, UserIDs: []int64{2}})
	must("Inboxes.UpdateMembers", err)
	_, err = app.Inboxes.RemoveMembers(ctx, 1, chatwoot.InboxMembersRequest{InboxID: 1, UserIDs: []int64{2}})
	must("Inboxes.RemoveMembers", err)
	_, _, err = app.Inboxes.GetAgentBot(ctx, 1, 1)
	must("Inboxes.GetAgentBot", err)
	_, err = app.Inboxes.SetAgentBot(ctx, 1, 1, new(int64(4)))
	must("Inboxes.SetAgentBot", err)
	_, _, err = app.Inboxes.ListMessageTemplates(ctx, 1, 1, "welcome")
	must("Inboxes.ListMessageTemplates", err)
	_, _, err = app.Inboxes.GetBrandedEmailLayout(ctx, 1)
	must("Inboxes.GetBrandedEmailLayout", err)
	_, _, err = app.Inboxes.UpdateBrandedEmailLayout(ctx, 1, map[string]any{"enabled": true})
	must("Inboxes.UpdateBrandedEmailLayout", err)

	// Agents (4)
	_, _, err = app.Agents.List(ctx, 1)
	must("Agents.List", err)
	_, _, err = app.Agents.Create(ctx, 1, chatwoot.AgentCreate{Name: "A", Email: "a@example.com", Role: chatwoot.AgentRoleAgent})
	must("Agents.Create", err)
	_, _, err = app.Agents.Update(ctx, 1, 2, chatwoot.AgentUpdate{Role: new(chatwoot.AgentRoleAdministrator)})
	must("Agents.Update", err)
	_, err = app.Agents.Delete(ctx, 1, 2)
	must("Agents.Delete", err)

	// Teams (9)
	_, _, err = app.Teams.List(ctx, 1)
	must("Teams.List", err)
	_, _, err = app.Teams.Create(ctx, 1, chatwoot.TeamCreate{Name: "Sales"})
	must("Teams.Create", err)
	_, _, err = app.Teams.Get(ctx, 1, 11)
	must("Teams.Get", err)
	_, _, err = app.Teams.Update(ctx, 1, 11, chatwoot.TeamUpdate{Name: new("Sales 2")})
	must("Teams.Update", err)
	_, err = app.Teams.Delete(ctx, 1, 11)
	must("Teams.Delete", err)
	_, _, err = app.Teams.ListMembers(ctx, 1, 11)
	must("Teams.ListMembers", err)
	_, _, err = app.Teams.AddMembers(ctx, 1, 11, []int64{2})
	must("Teams.AddMembers", err)
	_, _, err = app.Teams.UpdateMembers(ctx, 1, 11, []int64{2})
	must("Teams.UpdateMembers", err)
	_, err = app.Teams.RemoveMembers(ctx, 1, 11, []int64{2})
	must("Teams.RemoveMembers", err)

	// Labels (5)
	_, _, err = app.Labels.List(ctx, 1)
	must("Labels.List", err)
	_, _, err = app.Labels.Create(ctx, 1, chatwoot.LabelCreate{Title: "vip"})
	must("Labels.Create", err)
	_, _, err = app.Labels.Get(ctx, 1, 3)
	must("Labels.Get", err)
	_, _, err = app.Labels.Update(ctx, 1, 3, chatwoot.LabelUpdate{Title: new("vip2")})
	must("Labels.Update", err)
	_, err = app.Labels.Delete(ctx, 1, 3)
	must("Labels.Delete", err)

	// Webhooks (4)
	_, _, err = app.Webhooks.List(ctx, 1)
	must("Webhooks.List", err)
	_, _, err = app.Webhooks.Create(ctx, 1, chatwoot.WebhookCreate{URL: "https://hooks.example.com/cw", Subscriptions: []chatwoot.WebhookEventType{chatwoot.WebhookEventMessageCreated}})
	must("Webhooks.Create", err)
	_, _, err = app.Webhooks.Update(ctx, 1, 12, chatwoot.WebhookUpdate{Name: new("Main")})
	must("Webhooks.Update", err)
	_, err = app.Webhooks.Delete(ctx, 1, 12)
	must("Webhooks.Delete", err)

	// Account AgentBots (5)
	_, _, err = app.AgentBots.List(ctx, 1)
	must("AgentBots.List", err)
	_, _, err = app.AgentBots.Create(ctx, 1, chatwoot.AgentBotCreate{Name: "Bot"})
	must("AgentBots.Create", err)
	_, _, err = app.AgentBots.Get(ctx, 1, 4)
	must("AgentBots.Get", err)
	_, _, err = app.AgentBots.Update(ctx, 1, 4, chatwoot.AgentBotUpdate{Name: new("Bot 2")})
	must("AgentBots.Update", err)
	_, err = app.AgentBots.Delete(ctx, 1, 4)
	must("AgentBots.Delete", err)

	// CannedResponses (4)
	_, _, err = app.CannedResponses.List(ctx, 1)
	must("CannedResponses.List", err)
	_, _, err = app.CannedResponses.Create(ctx, 1, chatwoot.CannedResponseCreate{ShortCode: "hi", Content: "Hello"})
	must("CannedResponses.Create", err)
	_, _, err = app.CannedResponses.Update(ctx, 1, 5, chatwoot.CannedResponseUpdate{Content: new("Hello!")})
	must("CannedResponses.Update", err)
	_, err = app.CannedResponses.Delete(ctx, 1, 5)
	must("CannedResponses.Delete", err)

	// CustomAttributes (5)
	_, _, err = app.CustomAttributes.List(ctx, 1, "contact_attribute")
	must("CustomAttributes.List", err)
	_, _, err = app.CustomAttributes.Create(ctx, 1, chatwoot.CustomAttributeCreate{AttributeDisplayName: "Plan", AttributeDisplayType: "text", AttributeKey: "plan", AttributeModel: "contact_attribute"})
	must("CustomAttributes.Create", err)
	_, _, err = app.CustomAttributes.Get(ctx, 1, 6)
	must("CustomAttributes.Get", err)
	_, _, err = app.CustomAttributes.Update(ctx, 1, 6, chatwoot.CustomAttributeUpdate{AttributeDisplayName: new("Plan Tier")})
	must("CustomAttributes.Update", err)
	_, err = app.CustomAttributes.Delete(ctx, 1, 6)
	must("CustomAttributes.Delete", err)

	// CustomFilters (5)
	_, _, err = app.CustomFilters.List(ctx, 1, "conversation")
	must("CustomFilters.List", err)
	_, _, err = app.CustomFilters.Create(ctx, 1, chatwoot.CustomFilterCreate{Name: "Open", FilterType: "conversation", Query: map[string]any{"payload": []any{}}})
	must("CustomFilters.Create", err)
	_, _, err = app.CustomFilters.Get(ctx, 1, 7)
	must("CustomFilters.Get", err)
	_, _, err = app.CustomFilters.Update(ctx, 1, 7, chatwoot.CustomFilterUpdate{Name: new("Open 2")})
	must("CustomFilters.Update", err)
	_, err = app.CustomFilters.Delete(ctx, 1, 7)
	must("CustomFilters.Delete", err)

	// AutomationRules (5)
	_, _, err = app.AutomationRules.List(ctx, 1)
	must("AutomationRules.List", err)
	_, _, err = app.AutomationRules.Create(ctx, 1, chatwoot.AutomationRuleCreate{Name: "Rule", EventName: "conversation_created", Conditions: []chatwoot.AutomationRuleCondition{}, Actions: []chatwoot.AutomationRuleAction{}})
	must("AutomationRules.Create", err)
	_, _, err = app.AutomationRules.Get(ctx, 1, 8)
	must("AutomationRules.Get", err)
	_, _, err = app.AutomationRules.Update(ctx, 1, 8, chatwoot.AutomationRuleUpdate{Active: new(false)})
	must("AutomationRules.Update", err)
	_, err = app.AutomationRules.Delete(ctx, 1, 8)
	must("AutomationRules.Delete", err)

	// Campaigns (5)
	_, _, err = app.Campaigns.List(ctx, 1)
	must("Campaigns.List", err)
	_, _, err = app.Campaigns.Create(ctx, 1, chatwoot.CampaignCreate{Title: "Welcome", Message: "Hi", InboxID: 1})
	must("Campaigns.Create", err)
	_, _, err = app.Campaigns.Get(ctx, 1, 9)
	must("Campaigns.Get", err)
	_, _, err = app.Campaigns.Update(ctx, 1, 9, chatwoot.CampaignUpdate{Enabled: new(false)})
	must("Campaigns.Update", err)
	_, err = app.Campaigns.Delete(ctx, 1, 9)
	must("Campaigns.Delete", err)

	// Integrations (4)
	_, _, err = app.Integrations.ListApps(ctx, 1)
	must("Integrations.ListApps", err)
	_, _, err = app.Integrations.CreateHook(ctx, 1, chatwoot.IntegrationHookCreate{AppID: "dialogflow", Settings: map[string]any{}})
	must("Integrations.CreateHook", err)
	_, _, err = app.Integrations.UpdateHook(ctx, 1, 20, chatwoot.IntegrationHookUpdate{Settings: map[string]any{}})
	must("Integrations.UpdateHook", err)
	_, err = app.Integrations.DeleteHook(ctx, 1, 20)
	must("Integrations.DeleteHook", err)

	// Reports (12)
	rq := chatwoot.ReportQueryOptions{Metric: "conversations_count", Type: "account", ID: "1", Since: 1700000000, Until: 1735689600, GroupBy: "day", BusinessHours: new(true), TimezoneOffset: "-3", InboxIDs: []int64{1}, LabelIDs: []int64{3}, Page: 1}
	_, _, err = app.Reports.ReportingEvents(ctx, 1, chatwoot.ReportingEventsOptions{Since: 1700000000, Until: 1735689600, InboxID: 1, UserID: 2, Name: "first_response", Page: 1})
	must("Reports.ReportingEvents", err)
	_, _, err = app.Reports.Get(ctx, 1, rq)
	must("Reports.Get", err)
	_, _, err = app.Reports.Summary(ctx, 1, rq)
	must("Reports.Summary", err)
	_, _, err = app.Reports.ConversationMetrics(ctx, 1, rq)
	must("Reports.ConversationMetrics", err)
	var csvOut bytes.Buffer
	_, err = app.Reports.DownloadConversationsSummary(ctx, 1, rq, &csvOut)
	must("Reports.DownloadConversationsSummary", err)
	_, _, err = app.Reports.FirstResponseTimeDistribution(ctx, 1, rq)
	must("Reports.FirstResponseTimeDistribution", err)
	_, _, err = app.Reports.InboxLabelMatrix(ctx, 1, rq)
	must("Reports.InboxLabelMatrix", err)
	_, _, err = app.Reports.OutgoingMessagesCount(ctx, 1, rq)
	must("Reports.OutgoingMessagesCount", err)
	_, _, err = app.Reports.AgentSummary(ctx, 1, rq)
	must("Reports.AgentSummary", err)
	_, _, err = app.Reports.ChannelSummary(ctx, 1, rq)
	must("Reports.ChannelSummary", err)
	_, _, err = app.Reports.InboxSummary(ctx, 1, rq)
	must("Reports.InboxSummary", err)
	_, _, err = app.Reports.TeamSummary(ctx, 1, rq)
	must("Reports.TeamSummary", err)

	// DataExports (6)
	_, _, err = app.DataExports.List(ctx, 1, chatwoot.DataExportListOptions{Status: "completed", BeforeID: 100})
	must("DataExports.List", err)
	_, _, err = app.DataExports.Create(ctx, 1, chatwoot.DataExportCreate{DataType: "conversations"})
	must("DataExports.Create", err)
	_, _, err = app.DataExports.Get(ctx, 1, 50)
	must("DataExports.Get", err)
	_, _, err = app.DataExports.Download(ctx, 1, 50)
	must("DataExports.Download", err)
	_, _, err = app.DataExports.Retry(ctx, 1, 50)
	must("DataExports.Retry", err)
	_, _, err = app.DataExports.Preview(ctx, 1, chatwoot.DataExportPreviewRequest{DataType: "conversations"})
	must("DataExports.Preview", err)

	// HelpCenter (6)
	_, _, err = app.HelpCenter.ListPortals(ctx, 1)
	must("HelpCenter.ListPortals", err)
	_, _, err = app.HelpCenter.CreatePortal(ctx, 1, chatwoot.PortalCreate{Name: "Docs", Slug: "docs"})
	must("HelpCenter.CreatePortal", err)
	_, _, err = app.HelpCenter.GetPortal(ctx, 1, "docs")
	must("HelpCenter.GetPortal", err)
	_, _, err = app.HelpCenter.UpdatePortal(ctx, 1, "docs", chatwoot.PortalUpdate{Name: new("Docs 2")})
	must("HelpCenter.UpdatePortal", err)
	_, _, err = app.HelpCenter.CreateArticle(ctx, 1, "docs", chatwoot.ArticleCreate{Title: "Start", Slug: "start", Content: "Hi"})
	must("HelpCenter.CreateArticle", err)
	_, _, err = app.HelpCenter.CreateCategory(ctx, 1, "docs", chatwoot.CategoryCreate{Name: "Guides", Slug: "guides"})
	must("HelpCenter.CreateCategory", err)

	// AuditLogs (1)
	_, _, err = app.AuditLogs.List(ctx, 1, chatwoot.AuditLogListOptions{Page: 1, Query: "a", Types: "Account", Since: 1, Until: 2, Sort: "created_at"})
	must("AuditLogs.List", err)
	for _, iterErr := range app.AuditLogs.All(ctx, 1, chatwoot.AuditLogListOptions{Query: "multi"}) {
		must("AuditLogs.All", iterErr)
		break
	}

	// --- Client API (13) ---
	inb := chatwoottest.DefaultInboxIdentifier
	pubOpt := chatwoot.PublicCallOptions{IdentifierHash: "fef89ab16dcb531ff0999e68ff1ccc792903f6dcd3be618e7fa3c6f798ee0af8"}
	_, _, err = pub.Inboxes.Get(ctx, inb)
	must("Public.Inboxes.Get", err)
	_, _, err = pub.Contacts.Create(ctx, inb, chatwoot.PublicContactCreate{Name: new("Visitor")})
	must("Public.Contacts.Create", err)
	_, _, err = pub.Contacts.Get(ctx, inb, "src_pub_1")
	must("Public.Contacts.Get", err)
	_, _, err = pub.Contacts.Update(ctx, inb, "src_pub_1", chatwoot.PublicContactUpdate{Name: new("Visitor 2")})
	must("Public.Contacts.Update", err)
	_, _, err = pub.Conversations.List(ctx, inb, "src_pub_1", pubOpt)
	must("Public.Conversations.List", err)
	_, _, err = pub.Conversations.Create(ctx, inb, "src_pub_1", chatwoot.PublicConversationCreate{}, pubOpt)
	must("Public.Conversations.Create", err)
	_, _, err = pub.Conversations.Get(ctx, inb, "src_pub_1", 200, pubOpt)
	must("Public.Conversations.Get", err)
	_, _, err = pub.Conversations.ToggleStatus(ctx, inb, "src_pub_1", 200, pubOpt)
	must("Public.Conversations.ToggleStatus", err)
	_, err = pub.Conversations.ToggleTyping(ctx, inb, "src_pub_1", 200, chatwoot.TypingStatusOn, pubOpt)
	must("Public.Conversations.ToggleTyping", err)
	_, err = pub.Conversations.UpdateLastSeen(ctx, inb, "src_pub_1", 200, pubOpt)
	must("Public.Conversations.UpdateLastSeen", err)
	_, _, err = pub.Messages.List(ctx, inb, "src_pub_1", 200, pubOpt)
	must("Public.Messages.List", err)
	_, _, err = pub.Messages.Create(ctx, inb, "src_pub_1", 200, chatwoot.PublicMessageCreate{Content: "Hi"}, pubOpt)
	must("Public.Messages.Create", err)
	_, _, err = pub.Messages.Update(ctx, inb, "src_pub_1", 200, 600, chatwoot.PublicMessageUpdate{SubmittedValues: &chatwoot.PublicSubmittedValues{Name: "a", Value: "b"}}, pubOpt)
	must("Public.Messages.Update", err)

	// --- Platform API (18) ---
	_, _, err = plat.Accounts.Create(ctx, chatwoot.PlatformAccountCreate{Name: "Tenant A"})
	must("Platform.Accounts.Create", err)
	_, _, err = plat.Accounts.Get(ctx, 1)
	must("Platform.Accounts.Get", err)
	_, _, err = plat.Accounts.Update(ctx, 1, chatwoot.PlatformAccountUpdate{Name: new("Tenant B")})
	must("Platform.Accounts.Update", err)
	_, err = plat.Accounts.Delete(ctx, 1)
	must("Platform.Accounts.Delete", err)
	_, _, err = plat.AccountUsers.List(ctx, 1)
	must("Platform.AccountUsers.List", err)
	_, _, err = plat.AccountUsers.Create(ctx, 1, chatwoot.PlatformAccountUserCreate{UserID: 2, Role: chatwoot.AgentRoleAdministrator})
	must("Platform.AccountUsers.Create", err)
	_, err = plat.AccountUsers.Delete(ctx, 1, 2)
	must("Platform.AccountUsers.Delete", err)
	_, _, err = plat.Users.Create(ctx, chatwoot.PlatformUserCreate{Name: "U", DisplayName: new("U"), Email: "u@example.com", Password: chatwoot.NewSecret("pw"), CustomAttributes: map[string]any{"k": "v"}})
	must("Platform.Users.Create", err)
	_, _, err = plat.Users.Get(ctx, 2)
	must("Platform.Users.Get", err)
	_, _, err = plat.Users.Update(ctx, 2, chatwoot.PlatformUserUpdate{Name: new("U2"), DisplayName: new("U2"), Email: new("u2@example.com"), Password: new(chatwoot.NewSecret("pw2")), CustomAttributes: map[string]any{"k": "v2"}})
	must("Platform.Users.Update", err)
	_, err = plat.Users.Delete(ctx, 2)
	must("Platform.Users.Delete", err)
	_, _, err = plat.Users.LoginURL(ctx, 2)
	must("Platform.Users.LoginURL", err)
	_, _, err = plat.Users.CreateToken(ctx, 2)
	must("Platform.Users.CreateToken", err)
	_, _, err = plat.AgentBots.List(ctx)
	must("Platform.AgentBots.List", err)
	_, _, err = plat.AgentBots.Create(ctx, chatwoot.AgentBotCreate{Name: "PBot"})
	must("Platform.AgentBots.Create", err)
	_, _, err = plat.AgentBots.Get(ctx, 4)
	must("Platform.AgentBots.Get", err)
	_, _, err = plat.AgentBots.Update(ctx, 4, chatwoot.AgentBotUpdate{Name: new("PBot 2")})
	must("Platform.AgentBots.Update", err)
	_, err = plat.AgentBots.Delete(ctx, 4)
	must("Platform.AgentBots.Delete", err)

	// Match every recorded request against the OpenAPI spec path templates.
	recorded := srv.Requests()
	matched := make(map[string]bool)
	for pathTmpl, methods := range spec.Paths {
		re := compileOpenAPIPath(pathTmpl)
		for method := range methods {
			m := strings.ToUpper(method)
			switch m {
			case "GET", "POST", "PUT", "PATCH", "DELETE":
			default:
				continue
			}
			key := m + " " + pathTmpl
			for _, req := range recorded {
				if req.Method == m && re.MatchString(req.Path) {
					matched[key] = true
					break
				}
			}
		}
	}

	var missing []string
	totalSpecOps := 0
	for pathTmpl, methods := range spec.Paths {
		for method := range methods {
			m := strings.ToUpper(method)
			switch m {
			case "GET", "POST", "PUT", "PATCH", "DELETE":
			default:
				continue
			}
			totalSpecOps++
			key := m + " " + pathTmpl
			if excluded[key] {
				continue
			}
			if !matched[key] {
				missing = append(missing, key)
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("OpenAPI operations not exercised (%d/%d):\n%s", len(missing), totalSpecOps, strings.Join(missing, "\n"))
	}
	if totalSpecOps != 166 {
		t.Fatalf("expected 166 OpenAPI operations, got %d", totalSpecOps)
	}
}

// TestWriteNeverRetries verifies that sending a message or deleting data is
// never automatically retried even when the server returns 503 or 429.
func TestWriteNeverRetries(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	client, err := srv.Client() // uses DefaultRetryPolicy (MaxAttempts=3)
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	ctx := context.Background()

	srv.NextError(http.StatusServiceUnavailable, "temporary outage")
	before := len(srv.Requests())
	_, _, err = client.Messages.Create(ctx, 1, 100, chatwoot.MessageCreate{Content: "hello", MessageType: chatwoot.MessageTypeOutgoing})
	if !errors.Is(err, chatwoot.ErrServer) {
		t.Fatalf("want ErrServer, got %v", err)
	}
	if got := len(srv.Requests()) - before; got != 1 {
		t.Fatalf("POST message retried %d times; writes must never retry automatically", got)
	}

	srv.NextRateLimit(1)
	before = len(srv.Requests())
	_, err = client.Contacts.Delete(ctx, 1, 10)
	if !errors.Is(err, chatwoot.ErrRateLimited) {
		t.Fatalf("want ErrRateLimited, got %v", err)
	}
	if got := len(srv.Requests()) - before; got != 1 {
		t.Fatalf("DELETE contact retried %d times; writes must never retry automatically", got)
	}
}

// compileOpenAPIPath converts an OpenAPI path template such as
// "/api/v1/accounts/{account_id}/contacts/{id}" into an exact regexp.
func compileOpenAPIPath(tmpl string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(tmpl); {
		if tmpl[i] == '{' {
			end := strings.IndexByte(tmpl[i:], '}')
			if end > 0 {
				b.WriteString(`[^/]+`)
				i += end + 1
				continue
			}
		}
		b.WriteString(regexp.QuoteMeta(tmpl[i : i+1]))
		i++
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}
