package chatwoottest_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestServerSurfaceIsolationAndErrors verifies strict surface credential isolation and queued errors.
func TestServerSurfaceIsolationAndErrors(t *testing.T) {
	srv := chatwoottest.NewServer(t,
		chatwoottest.WithAPIToken("app-secret"),
		chatwoottest.WithPlatformToken("plat-secret"),
		chatwoottest.WithInboxIdentifier("inbox-1"),
	)

	// Application client with wrong token (platform token) must be rejected.
	wrongApp, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(srv.URL()),
		chatwoot.WithBearerToken(chatwoot.NewSecret("plat-secret")),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, _, err = wrongApp.Profile.Get(context.Background()); !errors.Is(err, chatwoot.ErrUnauthorized) {
		t.Fatalf("want ErrUnauthorized when using platform token on Application API, got %v", err)
	}

	// Platform client with application token must be rejected.
	wrongPlat, err := chatwoot.NewPlatformClient(
		chatwoot.WithBaseURL(srv.URL()),
		chatwoot.WithBearerToken(chatwoot.NewSecret("app-secret")),
	)
	if err != nil {
		t.Fatalf("NewPlatformClient: %v", err)
	}
	if _, _, err = wrongPlat.Accounts.Get(context.Background(), 1); !errors.Is(err, chatwoot.ErrUnauthorized) {
		t.Fatalf("want ErrUnauthorized when using app token on Platform API, got %v", err)
	}

	// Queued multi-error and rate limit.
	client, err := srv.Client(chatwoot.WithRetry(chatwoot.NoRetry()))
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	srv.NextError(http.StatusNotFound, "missing")
	if _, _, err = client.Profile.Get(context.Background()); !errors.Is(err, chatwoot.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	srv.NextMultiError(http.StatusUnprocessableEntity, "Validation failed", []chatwoot.ErrorItem{
		{Field: "email", Code: "invalid", Description: "is invalid"},
	})
	_, _, err = client.Profile.Get(context.Background())
	var apiErr *chatwoot.APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, chatwoot.ErrUnprocessableEntity) || !apiErr.HasCode("invalid") {
		t.Fatalf("want 422 APIError with code invalid, got %v", err)
	}

	srv.NextRateLimit(15)
	_, _, err = client.Profile.Get(context.Background())
	if !errors.As(err, &apiErr) || !errors.Is(err, chatwoot.ErrRateLimited) || apiErr.RetryAfter != 15*time.Second {
		t.Fatalf("want 429 APIError with RetryAfter=15s, got %v", err)
	}

	if len(srv.Requests()) < 5 {
		t.Fatalf("expected recorded requests, got %d", len(srv.Requests()))
	}
}

// TestSignWebhookHelper verifies Chatwoot webhook HMAC header generation.
func TestSignWebhookHelper(t *testing.T) {
	payload := []byte(`{"event":"message_created","content":"hello","message_type":1}`)
	secret := chatwoot.NewSecret("whsec_test")
	now := time.Unix(1735689600, 0)
	h := chatwoottest.SignWebhook(payload, secret, now, "deliv-1")

	ev, err := chatwoot.ParseWebhook(payload, h, secret, chatwoot.WithWebhookClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if ev.Event != chatwoot.WebhookEventMessageCreated || ev.DeliveryID != "deliv-1" || ev.MessageType != chatwoot.MessageTypeOutgoing {
		t.Fatalf("unexpected event: %+v", ev)
	}
}

// TestServerStrictRejectionsAndThreeSurfaces verifies Public API credential rejection, 404s, and legacy auth.
func TestServerStrictRejectionsAndThreeSurfaces(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	ctx := context.Background()

	// Legacy api_access_token header accepted alongside Bearer.
	legacyApp, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(srv.URL()),
		chatwoot.WithAPIKey(chatwoot.NewSecret(chatwoottest.DefaultAPIToken)),
	)
	if err != nil {
		t.Fatalf("NewClient legacy: %v", err)
	}
	if _, _, err = legacyApp.Profile.Get(ctx); err != nil {
		t.Fatalf("legacy Profile.Get: %v", err)
	}

	// Public API rejects credential headers strictly.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL()+"/public/api/v1/inboxes/"+chatwoottest.DefaultInboxIdentifier, nil)
	req.Header.Set("Authorization", "Bearer "+chatwoottest.DefaultAPIToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("raw public request: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400 when credentials sent to Public API, got %d", resp.StatusCode)
	}

	// Unknown route returns 404.
	req404, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL()+"/unknown/route", nil)
	resp404, err := http.DefaultClient.Do(req404)
	if err != nil {
		t.Fatalf("raw 404 request: %v", err)
	}
	_ = resp404.Body.Close()
	if resp404.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404 for unknown route, got %d", resp404.StatusCode)
	}

	// Platform and Public clients work cleanly on their respective surfaces.
	plat, err := srv.PlatformClient()
	if err != nil {
		t.Fatalf("PlatformClient: %v", err)
	}
	if _, _, err = plat.Accounts.Create(ctx, chatwoot.PlatformAccountCreate{Name: "Tenant"}); err != nil {
		t.Fatalf("Platform.Accounts.Create: %v", err)
	}
	pub, err := srv.PublicClient()
	if err != nil {
		t.Fatalf("PublicClient: %v", err)
	}
	if _, _, err := pub.Inboxes.Get(ctx, chatwoottest.DefaultInboxIdentifier); err != nil {
		t.Fatalf("Public.Inboxes.Get: %v", err)
	}
}

// TestServerAllRoutesAndRejections exercises all handler groups in the fake server.
func TestServerAllRoutesAndRejections(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	ctx := context.Background()
	app, _ := srv.Client()
	plat, _ := srv.PlatformClient()
	pub, _ := srv.PublicClient()

	// Exercise every handler group inside chatwoottest package.
	_, _, _ = app.Profile.Get(ctx)
	_, _, _ = app.Profile.Update(ctx, chatwoot.ProfileUpdate{Name: new("A")})
	_, _, _ = app.Account.Get(ctx, 1)
	_, _, _ = app.Account.Update(ctx, 1, chatwoot.AccountUpdate{Name: new("A")})
	_, _, _ = app.Contacts.List(ctx, 1, chatwoot.ContactListOptions{Sort: "multi"})
	_, _, _ = app.Contacts.Create(ctx, 1, chatwoot.ContactCreate{InboxID: 1})
	_, _, _ = app.Contacts.Get(ctx, 1, 10)
	_, _, _ = app.Contacts.Update(ctx, 1, 10, chatwoot.ContactUpdate{Name: new("B")})
	_, _ = app.Contacts.Delete(ctx, 1, 10)
	_, _, _ = app.Contacts.Search(ctx, 1, chatwoot.ContactSearchOptions{Query: "jane"})
	_, _, _ = app.Contacts.Filter(ctx, 1, chatwoot.FilterRequest{}, chatwoot.PageOptions{})
	_, _, _ = app.Contacts.Conversations(ctx, 1, 10)
	_, _, _ = app.Contacts.ContactableInboxes(ctx, 1, 10)
	_, _, _ = app.Contacts.CreateInbox(ctx, 1, 10, chatwoot.ContactCreateInboxRequest{InboxID: 1})
	_, _, _ = app.Contacts.Merge(ctx, 1, chatwoot.ContactMergeRequest{BaseContactID: 1, MergeContactID: 2})
	_, _, _ = app.Contacts.ListLabels(ctx, 1, 10)
	_, _, _ = app.Contacts.SetLabels(ctx, 1, 10, []string{"vip"})
	_, _, _ = app.Contacts.Export(ctx, 1, chatwoot.ContactExportRequest{})
	_, _, _ = app.Contacts.RerunExport(ctx, 1, 50)

	_, _, _ = app.Conversations.List(ctx, 1, chatwoot.ConversationListOptions{Query: "multi"})
	_, _, _ = app.Conversations.Create(ctx, 1, chatwoot.ConversationCreate{InboxID: 1})
	_, _, _ = app.Conversations.Get(ctx, 1, 100)
	_, _, _ = app.Conversations.Update(ctx, 1, 100, chatwoot.ConversationUpdate{})
	_, _, _ = app.Conversations.Filter(ctx, 1, chatwoot.FilterRequest{}, chatwoot.ConversationFilterOptions{})
	_, _, _ = app.Conversations.Meta(ctx, 1, chatwoot.ConversationListOptions{})
	_, _, _ = app.Conversations.Assign(ctx, 1, 100, chatwoot.ConversationAssignment{})
	_, _, _ = app.Conversations.ToggleStatus(ctx, 1, 100, chatwoot.ConversationToggleStatusRequest{Status: chatwoot.ConversationStatusResolved})
	_, _ = app.Conversations.TogglePriority(ctx, 1, 100, chatwoot.PriorityHigh)
	_, _ = app.Conversations.ToggleTyping(ctx, 1, 100, chatwoot.ConversationToggleTypingRequest{TypingStatus: chatwoot.TypingStatusOn})
	_, _, _ = app.Conversations.UpdateLastSeen(ctx, 1, 100)
	_, _, _ = app.Conversations.ListLabels(ctx, 1, 100)
	_, _, _ = app.Conversations.SetLabels(ctx, 1, 100, []string{"s"})
	_, _, _ = app.Conversations.SetCustomAttributes(ctx, 1, 100, chatwoot.ConversationCustomAttributesRequest{CustomAttributes: map[string]any{"a": 1}})
	_, _, _ = app.Conversations.DestroyCustomAttributes(ctx, 1, 100, []string{"a"})
	_, _, _ = app.Conversations.ReportingEvents(ctx, 1, 100)

	_, _, _ = app.Messages.List(ctx, 1, 100, chatwoot.MessageListOptions{})
	_, _, _ = app.Messages.Create(ctx, 1, 100, chatwoot.MessageCreate{Content: "hi"})
	_, _, _ = app.Messages.Update(ctx, 1, 100, 500, chatwoot.MessageUpdate{Status: "read"})
	_, _ = app.Messages.Delete(ctx, 1, 100, 500)

	_, _, _ = app.Inboxes.List(ctx, 1)
	_, _, _ = app.Inboxes.Create(ctx, 1, chatwoot.InboxCreate{Name: "API"})
	_, _, _ = app.Inboxes.Get(ctx, 1, 1)
	_, _, _ = app.Inboxes.Update(ctx, 1, 1, chatwoot.InboxUpdate{})
	_, _, _ = app.Inboxes.ListMembers(ctx, 1, 1)
	_, _, _ = app.Inboxes.AddMembers(ctx, 1, chatwoot.InboxMembersRequest{InboxID: 1})
	_, _, _ = app.Inboxes.UpdateMembers(ctx, 1, chatwoot.InboxMembersRequest{InboxID: 1})
	_, _ = app.Inboxes.RemoveMembers(ctx, 1, chatwoot.InboxMembersRequest{InboxID: 1})
	_, _, _ = app.Inboxes.GetAgentBot(ctx, 1, 1)
	_, _ = app.Inboxes.SetAgentBot(ctx, 1, 1, nil)
	_, _, _ = app.Inboxes.ListMessageTemplates(ctx, 1, 1, "")
	_, _, _ = app.Inboxes.GetBrandedEmailLayout(ctx, 1)
	_, _, _ = app.Inboxes.UpdateBrandedEmailLayout(ctx, 1, map[string]any{"enabled": true})

	_, _, _ = app.Agents.List(ctx, 1)
	_, _, _ = app.Agents.Create(ctx, 1, chatwoot.AgentCreate{Name: "A"})
	_, _, _ = app.Agents.Update(ctx, 1, 2, chatwoot.AgentUpdate{})
	_, _ = app.Agents.Delete(ctx, 1, 2)

	_, _, _ = app.Teams.List(ctx, 1)
	_, _, _ = app.Teams.Create(ctx, 1, chatwoot.TeamCreate{Name: "T"})
	_, _, _ = app.Teams.Get(ctx, 1, 11)
	_, _, _ = app.Teams.Update(ctx, 1, 11, chatwoot.TeamUpdate{})
	_, _ = app.Teams.Delete(ctx, 1, 11)
	_, _, _ = app.Teams.ListMembers(ctx, 1, 11)
	_, _, _ = app.Teams.AddMembers(ctx, 1, 11, []int64{2})
	_, _, _ = app.Teams.UpdateMembers(ctx, 1, 11, []int64{2})
	_, _ = app.Teams.RemoveMembers(ctx, 1, 11, []int64{2})

	_, _, _ = app.Labels.List(ctx, 1)
	_, _, _ = app.Labels.Create(ctx, 1, chatwoot.LabelCreate{Title: "l"})
	_, _, _ = app.Labels.Get(ctx, 1, 3)
	_, _, _ = app.Labels.Update(ctx, 1, 3, chatwoot.LabelUpdate{})
	_, _ = app.Labels.Delete(ctx, 1, 3)

	_, _, _ = app.Webhooks.List(ctx, 1)
	_, _, _ = app.Webhooks.Create(ctx, 1, chatwoot.WebhookCreate{URL: "https://h.example.com"})
	_, _, _ = app.Webhooks.Update(ctx, 1, 12, chatwoot.WebhookUpdate{})
	_, _ = app.Webhooks.Delete(ctx, 1, 12)

	_, _, _ = app.AgentBots.List(ctx, 1)
	_, _, _ = app.AgentBots.Create(ctx, 1, chatwoot.AgentBotCreate{Name: "B"})
	_, _, _ = app.AgentBots.Get(ctx, 1, 4)
	_, _, _ = app.AgentBots.Update(ctx, 1, 4, chatwoot.AgentBotUpdate{})
	_, _ = app.AgentBots.Delete(ctx, 1, 4)

	_, _, _ = app.CannedResponses.List(ctx, 1)
	_, _, _ = app.CannedResponses.Create(ctx, 1, chatwoot.CannedResponseCreate{ShortCode: "hi"})
	_, _, _ = app.CannedResponses.Update(ctx, 1, 5, chatwoot.CannedResponseUpdate{})
	_, _ = app.CannedResponses.Delete(ctx, 1, 5)

	_, _, _ = app.CustomAttributes.List(ctx, 1, "")
	_, _, _ = app.CustomAttributes.Create(ctx, 1, chatwoot.CustomAttributeCreate{AttributeKey: "k"})
	_, _, _ = app.CustomAttributes.Get(ctx, 1, 6)
	_, _, _ = app.CustomAttributes.Update(ctx, 1, 6, chatwoot.CustomAttributeUpdate{})
	_, _ = app.CustomAttributes.Delete(ctx, 1, 6)

	_, _, _ = app.CustomFilters.List(ctx, 1, "")
	_, _, _ = app.CustomFilters.Create(ctx, 1, chatwoot.CustomFilterCreate{Name: "f"})
	_, _, _ = app.CustomFilters.Get(ctx, 1, 7)
	_, _, _ = app.CustomFilters.Update(ctx, 1, 7, chatwoot.CustomFilterUpdate{})
	_, _ = app.CustomFilters.Delete(ctx, 1, 7)

	_, _, _ = app.AutomationRules.List(ctx, 1)
	_, _, _ = app.AutomationRules.Create(ctx, 1, chatwoot.AutomationRuleCreate{Name: "r"})
	_, _, _ = app.AutomationRules.Get(ctx, 1, 8)
	_, _, _ = app.AutomationRules.Update(ctx, 1, 8, chatwoot.AutomationRuleUpdate{})
	_, _ = app.AutomationRules.Delete(ctx, 1, 8)

	_, _, _ = app.Campaigns.List(ctx, 1)
	_, _, _ = app.Campaigns.Create(ctx, 1, chatwoot.CampaignCreate{Title: "c"})
	_, _, _ = app.Campaigns.Get(ctx, 1, 9)
	_, _, _ = app.Campaigns.Update(ctx, 1, 9, chatwoot.CampaignUpdate{})
	_, _ = app.Campaigns.Delete(ctx, 1, 9)

	_, _, _ = app.Integrations.ListApps(ctx, 1)
	_, _, _ = app.Integrations.CreateHook(ctx, 1, chatwoot.IntegrationHookCreate{AppID: "slack"})
	_, _, _ = app.Integrations.UpdateHook(ctx, 1, 20, chatwoot.IntegrationHookUpdate{})
	_, _ = app.Integrations.DeleteHook(ctx, 1, 20)

	_, _, _ = app.Reports.ReportingEvents(ctx, 1, chatwoot.ReportingEventsOptions{})
	_, _, _ = app.Reports.Get(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.Summary(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.ConversationMetrics(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.FirstResponseTimeDistribution(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.InboxLabelMatrix(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.OutgoingMessagesCount(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.AgentSummary(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.ChannelSummary(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.InboxSummary(ctx, 1, chatwoot.ReportQueryOptions{})
	_, _, _ = app.Reports.TeamSummary(ctx, 1, chatwoot.ReportQueryOptions{})

	_, _, _ = app.DataExports.List(ctx, 1, chatwoot.DataExportListOptions{})
	_, _, _ = app.DataExports.Create(ctx, 1, chatwoot.DataExportCreate{DataType: "conversations"})
	_, _, _ = app.DataExports.Get(ctx, 1, 50)
	_, _, _ = app.DataExports.Download(ctx, 1, 50)
	_, _, _ = app.DataExports.Retry(ctx, 1, 50)
	_, _, _ = app.DataExports.Preview(ctx, 1, chatwoot.DataExportPreviewRequest{DataType: "conversations"})

	_, _, _ = app.HelpCenter.ListPortals(ctx, 1)
	_, _, _ = app.HelpCenter.CreatePortal(ctx, 1, chatwoot.PortalCreate{Name: "p", Slug: "docs"})
	_, _, _ = app.HelpCenter.GetPortal(ctx, 1, "docs")
	_, _, _ = app.HelpCenter.UpdatePortal(ctx, 1, "docs", chatwoot.PortalUpdate{})
	_, _, _ = app.HelpCenter.CreateArticle(ctx, 1, "docs", chatwoot.ArticleCreate{Title: "a"})
	_, _, _ = app.HelpCenter.CreateCategory(ctx, 1, "docs", chatwoot.CategoryCreate{Name: "c"})

	_, _, _ = app.AuditLogs.List(ctx, 1, chatwoot.AuditLogListOptions{Query: "multi"})

	inb := chatwoottest.DefaultInboxIdentifier
	_, _, _ = pub.Contacts.Create(ctx, inb, chatwoot.PublicContactCreate{})
	_, _, _ = pub.Contacts.Get(ctx, inb, "c1")
	_, _, _ = pub.Contacts.Update(ctx, inb, "c1", chatwoot.PublicContactUpdate{})
	_, _, _ = pub.Conversations.List(ctx, inb, "c1")
	_, _, _ = pub.Conversations.Create(ctx, inb, "c1", chatwoot.PublicConversationCreate{})
	_, _, _ = pub.Conversations.Get(ctx, inb, "c1", 200)
	_, _, _ = pub.Conversations.ToggleStatus(ctx, inb, "c1", 200)
	_, _ = pub.Conversations.ToggleTyping(ctx, inb, "c1", 200, chatwoot.TypingStatusOn)
	_, _ = pub.Conversations.UpdateLastSeen(ctx, inb, "c1", 200)
	_, _, _ = pub.Messages.List(ctx, inb, "c1", 200)
	_, _, _ = pub.Messages.Create(ctx, inb, "c1", 200, chatwoot.PublicMessageCreate{Content: "hi"})
	_, _, _ = pub.Messages.Update(ctx, inb, "c1", 200, 600, chatwoot.PublicMessageUpdate{})

	_, _, _ = plat.Accounts.Get(ctx, 1)
	_, _, _ = plat.Accounts.Update(ctx, 1, chatwoot.PlatformAccountUpdate{})
	_, _ = plat.Accounts.Delete(ctx, 1)
	_, _, _ = plat.AccountUsers.List(ctx, 1)
	_, _, _ = plat.AccountUsers.Create(ctx, 1, chatwoot.PlatformAccountUserCreate{UserID: 2})
	_, _ = plat.AccountUsers.Delete(ctx, 1, 2)
	_, _, _ = plat.Users.Create(ctx, chatwoot.PlatformUserCreate{Name: "U"})
	_, _, _ = plat.Users.Get(ctx, 2)
	_, _, _ = plat.Users.Update(ctx, 2, chatwoot.PlatformUserUpdate{})
	_, _ = plat.Users.Delete(ctx, 2)
	_, _, _ = plat.Users.LoginURL(ctx, 2)
	_, _, _ = plat.Users.CreateToken(ctx, 2)
	_, _, _ = plat.AgentBots.List(ctx)
	_, _, _ = plat.AgentBots.Create(ctx, chatwoot.AgentBotCreate{Name: "B"})
	_, _, _ = plat.AgentBots.Get(ctx, 4)
	_, _, _ = plat.AgentBots.Update(ctx, 4, chatwoot.AgentBotUpdate{})
	_, _ = plat.AgentBots.Delete(ctx, 4)

	// Verify strict 400 / 404 / 405 rejections across surfaces.
	rawDo := func(method, path, token, body string) int {
		t.Helper()
		var rBody *strings.Reader
		if body != "" {
			rBody = strings.NewReader(body)
		} else {
			rBody = strings.NewReader("")
		}
		req, err := http.NewRequestWithContext(ctx, method, srv.URL()+path, rBody)
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Do %s %s: %v", method, path, err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	appTok := chatwoottest.DefaultAPIToken
	platTok := chatwoottest.DefaultPlatformToken
	cases := []struct {
		method, path, tok, body string
		want                    int
	}{
		{http.MethodDelete, "/api/v1/profile", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v2/accounts/bad/reports", appTok, "", http.StatusBadRequest},
		{http.MethodPost, "/api/v2/accounts/1/reports", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v2/accounts/1/unknown", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/bad", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/unknown", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/1/actions/other", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/contacts", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/contacts/search", appTok, "", http.StatusBadRequest},
		{http.MethodGet, "/api/v1/accounts/1/contacts/bad", appTok, "", http.StatusNotFound},
		{http.MethodPatch, "/api/v1/accounts/1/contacts/10", appTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/contacts/10/unknown", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/conversations", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/conversations/bad", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/conversations/100", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/conversations/100/unknown", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/conversations/100/messages", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/conversations/100/messages/500", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/conversations/100/messages/bad/extra", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/inboxes", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/inboxes/bad", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/inboxes/1", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/inboxes/1/unknown", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/1/inbox_members", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/inbox_members/bad", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/branded_email_layout", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/branded_email_layout/extra", appTok, "", http.StatusNotFound},
		{http.MethodPut, "/api/v1/accounts/1/teams/11/team_members", appTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/v1/accounts/1/webhooks", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/webhooks/12", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/webhooks/bad", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/1/integrations/hooks/20", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/integrations/unknown", appTok, "", http.StatusNotFound},
		{http.MethodPost, "/api/v1/accounts/1/reporting_events", appTok, "{}", http.StatusNotFound},
		{http.MethodPost, "/api/v1/accounts/1/audit_logs", appTok, "{}", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/data_exports", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/data_exports/bad", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/1/data_exports/50/unknown", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/portals", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/v1/accounts/1/portals/docs", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/portals/docs/unknown", appTok, "", http.StatusNotFound},
		{http.MethodPost, "/api/v1/accounts/1/campaigns", appTok, `{"title":"no-envelope"}`, http.StatusBadRequest},
		{http.MethodDelete, "/api/v1/accounts/1/campaigns", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/v1/accounts/1/campaigns/9", appTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/campaigns/bad", appTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/1/agents/2", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/v1/accounts/1/agents/2", appTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/agents/bad", appTok, "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/accounts/1/agents", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/v1/accounts/1/labels", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodPut, "/api/v1/accounts/1/labels/3", appTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/accounts/1/labels/bad", appTok, "", http.StatusNotFound},
		{http.MethodPost, "/api/v1/accounts/1/labels", appTok, "{bad-json", http.StatusBadRequest},
		{http.MethodPut, "/api/v1/profile", appTok, "{bad-json", http.StatusBadRequest},
		{http.MethodPut, "/platform/api/v1/accounts/1", platTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodPut, "/platform/api/v1/accounts/1/account_users", platTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodPut, "/platform/api/v1/users/2", platTok, "{}", http.StatusMethodNotAllowed},
		{http.MethodGet, "/platform/api/v1/unknown", platTok, "", http.StatusNotFound},
		{http.MethodGet, "/public/api/v1/inboxes/wrong_inbox", "", "", http.StatusNotFound},
		{http.MethodGet, "/public/api/v1/inboxes/" + inb + "/unknown", "", "", http.StatusNotFound},
		{http.MethodDelete, "/public/api/v1/inboxes/" + inb + "/contacts/c1", "", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/public/api/v1/inboxes/" + inb + "/contacts/c1/unknown", "", "", http.StatusNotFound},
		{http.MethodDelete, "/public/api/v1/inboxes/" + inb + "/contacts/c1/conversations", "", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/public/api/v1/inboxes/" + inb + "/contacts/c1/conversations/bad", "", "", http.StatusNotFound},
		{http.MethodGet, "/public/api/v1/inboxes/" + inb + "/contacts/c1/conversations/200/unknown", "", "", http.StatusNotFound},
		{http.MethodGet, "/public/api/v1/short", "", "", http.StatusNotFound},
		{http.MethodGet, "/public/api/v1/inboxes/" + inb + "/contacts", "", "", http.StatusNotFound},
		{http.MethodGet, "/platform/api/v1/", platTok, "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/accounts/1/canned_responses/1", appTok, "", http.StatusMethodNotAllowed},
		{http.MethodPatch, "/api/v1/accounts/1", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/actions/contact_merge", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/contacts", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/contacts/filter", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/contacts/export", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPut, "/api/v1/accounts/1/contacts/10", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/conversations", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/conversations/filter", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPatch, "/api/v1/accounts/1/conversations/100", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPost, "/api/v1/accounts/1/conversations/100/messages", appTok, "{bad", http.StatusBadRequest},
		{http.MethodPatch, "/api/v1/accounts/1/conversations/100/messages/1", appTok, "{bad", http.StatusBadRequest},
	}
	for _, tc := range cases {
		if got := rawDo(tc.method, tc.path, tc.tok, tc.body); got != tc.want {
			t.Fatalf("%s %s: want %d, got %d", tc.method, tc.path, tc.want, got)
		}
	}

	// Verify malformed multipart bodies return 400 on profile and message endpoints.
	for _, ep := range []struct{ method, path string }{
		{http.MethodPut, "/api/v1/profile"},
		{http.MethodPost, "/api/v1/accounts/1/conversations/100/messages"},
	} {
		req, err := http.NewRequestWithContext(ctx, ep.method, srv.URL()+ep.path, strings.NewReader("not-multipart"))
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+appTok)
		req.Header.Set("Content-Type", "multipart/form-data; boundary=broken")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Do %s %s: %v", ep.method, ep.path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s %s malformed multipart: want 400, got %d", ep.method, ep.path, resp.StatusCode)
		}
	}
}
