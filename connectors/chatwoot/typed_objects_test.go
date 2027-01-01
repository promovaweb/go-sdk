package chatwoot_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// TestTypedObjectsRoundTrip verifies that all structured request and response
// objects introduced in S5 serialize and deserialize cleanly over HTTP, that
// Secret fields inside InboxChannelConfig/InboxProviderConfig are transmitted
// on the wire while remaining redacted in fmt/JSON output, and that polymorphic
// Message.Sender decoders handle each concrete variant.
func TestTypedObjectsRoundTrip(t *testing.T) {
	t.Parallel()

	var capturedInboxCreate map[string]any
	var capturedCampaignCreate map[string]any
	var capturedExportCreate map[string]any
	var capturedPublicMsgUpdate map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body, _ := io.ReadAll(r.Body)

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1":
			_, _ = w.Write([]byte(`{
				"id":1,"name":"Acme","locale":"pt_BR",
				"settings":{"auto_resolve_after":1440,"auto_resolve_ignore_waiting":true,"auto_resolve_message":"Closed"},
				"custom_attributes":{"company_size":"11-50","industry":"SaaS","logo":"https://cdn.example.com/l.png","marked_for_deletion_at":"2026-01-01T00:00:00Z","marked_for_deletion_reason":"none","onboarding_step":"done","plan_name":"pro","subscribed_quantity":5,"subscription_ends_on":"2027-01-01","subscription_status":"active","timezone":"America/Sao_Paulo"}
			}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/1/inboxes":
			_ = json.Unmarshal(body, &capturedInboxCreate)
			_, _ = w.Write([]byte(`{
				"id":10,"name":"Email Support","working_hours_enabled":true,
				"working_hours":[{"day_of_week":1,"open_hour":9,"open_minutes":0,"close_hour":18,"close_minutes":30,"closed_all_day":false,"open_all_day":false}],
				"csat_config":{"display_type":"star","message":"Rate us","button_text":"Send","language":"pt_BR","response_window_days":7,"survey_rules":{"operator":"contains","values":["vip"]}}
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/inboxes/10/message_templates":
			if r.URL.Query().Get("name") == "legacy" {
				_, _ = w.Write([]byte(`{"message_templates":[{"name":"hello_world"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"meta":{"last_sync_attempt_at":"2026-05-01T10:00:00Z"},"payload":[{"name":"order_update"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/portals/docs":
			_, _ = w.Write([]byte(`{
				"id":3,"name":"Docs","slug":"docs",
				"config":{"allowed_locales":[{"code":"pt_BR","articles_count":12,"categories_count":3}]},
				"logo":{"id":1,"account_id":1,"portal_id":3,"blob_id":99,"filename":"logo.png","file_type":"image/png","file_url":"https://cdn.example.com/logo.png"},
				"meta":{"all_articles_count":12,"archived_articles_count":1,"categories_count":3,"default_locale":"pt_BR","draft_articles_count":2,"published_count":9},
				"inbox":{"id":10,"name":"Web","working_hours":[{"day_of_week":0,"closed_all_day":true}]}
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/canned_responses":
			_, _ = w.Write([]byte(`[{"id":4,"short_code":"hi","content":"Hello","files":[{"filename":"guide.pdf","content_type":"application/pdf","byte_size":2048,"signed_id":"sig_1","file_url":"https://cdn.example.com/guide.pdf"}]}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/automation_rules":
			_, _ = w.Write([]byte(`{"payload":[{"id":5,"name":"Auto","event_name":"conversation_created","active":true,"conditions":[{"attribute_key":"content","filter_operator":"contains","query_operator":"and","values":["help"]}],"actions":[{"action_name":"add_label","action_params":["support"]}]}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/1/campaigns":
			_ = json.Unmarshal(body, &capturedCampaignCreate)
			_, _ = w.Write([]byte(`{"id":6,"title":"Promo","message":"Hi","enabled":true,"audience":[{"id":1,"type":"Label"}],"trigger_rules":{"url":"https://example.com","time_on_page":10},"inbox":{"id":10,"name":"WA","working_hours":[{"day_of_week":1,"open_all_day":true}]},"template_params":{"name":"promo","category":"MARKETING","language":"pt_BR","namespace":"ns1","processed_params":{"body":{"1":"Ana"},"header":{"media_type":"image","media_url":"https://cdn.example.com/i.png"},"buttons":[{"type":"url","parameter":"abc"}],"footer":{"1":"foot"}}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/contacts/7":
			_, _ = w.Write([]byte(`{"payload":{"id":7,"name":"Ana","type":"contact","additional_attributes":{"city":"Sao Paulo","country":"Brazil","country_code":"BR","created_at_ip":"192.0.2.1"},"contact_inboxes":[{"source_id":"s1","inbox":{"id":10,"name":"Web"}}]}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/conversations/100/messages":
			_, _ = w.Write([]byte(`{
				"meta":{"assignee":{"id":2,"name":"Agent","auto_offline":true,"availability_status":"online","thumbnail":"https://cdn.example.com/a.png"},"contact":{"id":7,"name":"Ana","type":"contact"},"hmac_verified":true,"participant_ids":[2],"additional_attributes":{"browser":{"browser_name":"Chrome","browser_version":"120","device_name":"Desktop","platform_name":"Linux","platform_version":"6"},"browser_language":"pt-BR","conversation_language":"pt","initiated_at":{"timestamp":"2026-05-01T10:00:00Z"},"referer":"https://example.com"}},
				"payload":[{"id":500,"content":"Hello","content_attributes":{"in_reply_to":"499"},"sender":{"id":7,"name":"Ana","email":"ana@example.com"}}]
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/data_exports":
			_, _ = w.Write([]byte(`{"has_more":false,"capacity":{"limit":5,"in_use":1},"payload":[{"id":8,"status":"completed","initiated_by":{"id":2,"name":"Agent","email":"a@example.com"}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/1/data_exports":
			_ = json.Unmarshal(body, &capturedExportCreate)
			_, _ = w.Write([]byte(`{"id":8,"status":"queued"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/reporting_events":
			if r.URL.Query().Get("name") == "array" {
				_, _ = w.Write([]byte(`[{"id":1,"name":"first_response","value":12}]`))
				return
			}
			_, _ = w.Write([]byte(`{"meta":{"count":1,"current_page":1,"total_pages":3},"payload":[{"id":1,"name":"first_response","value":12,"event_start_time":"2026-05-01T10:00:00Z","event_end_time":"2026-05-01T10:00:12Z"}]}`))
		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/public/api/v1/inboxes/"):
			_ = json.Unmarshal(body, &capturedPublicMsgUpdate)
			_, _ = w.Write([]byte(`{"id":600,"content":"Thanks"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := chatwoot.NewClient(chatwoot.WithBaseURL(srv.URL), chatwoot.WithBearerToken(chatwoot.NewSecret("tok")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	pub, err := chatwoot.NewPublicClient(chatwoot.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewPublicClient: %v", err)
	}
	ctx := context.Background()

	// 1. Account settings + custom attributes.
	acc, _, err := client.Account.Get(ctx, 1)
	if err != nil || acc.Settings == nil || *acc.Settings.AutoResolveAfter != 1440 || acc.CustomAttributes == nil || acc.CustomAttributes.PlanName != "pro" || *acc.CustomAttributes.SubscribedQuantity != 5 {
		t.Fatalf("Account typed fields mismatch: acc=%+v err=%v", acc, err)
	}

	// 2. InboxCreate with Secret credentials: redacted in fmt/JSON, real on wire.
	inboxIn := chatwoot.InboxCreate{
		Name: "Email Support",
		CSATConfig: &chatwoot.CSATConfig{
			DisplayType:        "star",
			ButtonText:         "Send",
			Language:           "pt_BR",
			ResponseWindowDays: new(7),
			SurveyRules:        &chatwoot.CSATSurveyRules{Operator: "contains", Values: []string{"vip"}},
		},
		Channel: &chatwoot.InboxChannelConfig{
			Type:              "email",
			SMTPAddress:       new("smtp.example.com"),
			SMTPPort:          new(587),
			SMTPPassword:      chatwoot.NewSecret("super-smtp-secret"),
			IMAPPassword:      chatwoot.NewSecret("super-imap-secret"),
			LineChannelSecret: chatwoot.NewSecret("line-sec"),
			LineChannelToken:  chatwoot.NewSecret("line-tok"),
			BotToken:          chatwoot.NewSecret("tg-tok"),
			ProviderConfig: &chatwoot.InboxProviderConfig{
				APIKey:       chatwoot.NewSecret("wa-key"),
				AppSecret:    chatwoot.NewSecret("wa-app-sec"),
				ClientSecret: chatwoot.NewSecret("sms-cli-sec"),
			},
		},
	}
	if s := fmt.Sprintf("%+v", inboxIn); strings.Contains(s, "super-smtp-secret") || strings.Contains(s, "wa-app-sec") {
		t.Fatalf("Secret leaked in fmt output: %s", s)
	}
	rawLocal, _ := json.Marshal(inboxIn)
	if strings.Contains(string(rawLocal), "super-smtp-secret") || strings.Contains(string(rawLocal), "sms-cli-sec") {
		t.Fatalf("Secret leaked in local json.Marshal: %s", rawLocal)
	}
	inb, _, err := client.Inboxes.Create(ctx, 1, inboxIn)
	if err != nil || len(inb.WorkingHours) != 1 || *inb.WorkingHours[0].OpenHour != 9 || inb.CSATConfig == nil || inb.CSATConfig.SurveyRules.Operator != "contains" {
		t.Fatalf("InboxCreate response mismatch: inb=%+v err=%v", inb, err)
	}
	wireCh, _ := capturedInboxCreate["channel"].(map[string]any)
	wireProv, _ := wireCh["provider_config"].(map[string]any)
	if wireCh["smtp_password"] != "super-smtp-secret" || wireProv["client_secret"] != "sms-cli-sec" {
		t.Fatalf("expected revealed secrets on wire, got channel=%v", wireCh)
	}

	// 3. MessageTemplates (standard + legacy fallback).
	tpls, _, err := client.Inboxes.ListMessageTemplates(ctx, 1, 10, "")
	if err != nil || tpls.Meta.LastSyncAttemptAt.IsZero() || len(tpls.Payload) != 1 {
		t.Fatalf("ListMessageTemplates standard mismatch: %+v err=%v", tpls, err)
	}
	tplsLegacy, _, err := client.Inboxes.ListMessageTemplates(ctx, 1, 10, "legacy")
	if err != nil || len(tplsLegacy.Payload) != 1 {
		t.Fatalf("ListMessageTemplates legacy mismatch: %+v err=%v", tplsLegacy, err)
	}

	// 4. Portal config, logo, meta, inbox.
	portal, _, err := client.HelpCenter.GetPortal(ctx, 1, "docs")
	if err != nil || portal.Config == nil || len(portal.Config.AllowedLocales) != 1 || portal.Logo == nil || portal.Logo.BlobID != 99 || portal.Meta == nil || portal.Meta.DefaultLocale != "pt_BR" || portal.Inbox == nil || len(portal.Inbox.WorkingHours) != 1 {
		t.Fatalf("Portal typed fields mismatch: %+v err=%v", portal, err)
	}

	// 5. CannedResponse files & AutomationRule actions/conditions.
	canned, _, err := client.CannedResponses.List(ctx, 1)
	if err != nil || len(canned) != 1 || len(canned[0].Files) != 1 || canned[0].Files[0].SignedID != "sig_1" {
		t.Fatalf("CannedResponse files mismatch: %+v err=%v", canned, err)
	}
	rules, _, err := client.AutomationRules.List(ctx, 1)
	if err != nil || len(rules) != 1 || len(rules[0].Actions) != 1 || rules[0].Actions[0].ActionName != "add_label" {
		t.Fatalf("AutomationRule actions mismatch: %+v err=%v", rules, err)
	}

	// 6. Campaign with TemplateParams & TriggerRules.
	camp, _, err := client.Campaigns.Create(ctx, 1, chatwoot.CampaignCreate{
		Title:        "Promo",
		Message:      "Hi",
		InboxID:      10,
		Audience:     []chatwoot.CampaignAudienceItem{{ID: 1, Type: "Label"}},
		TriggerRules: &chatwoot.CampaignTriggerRules{URL: "https://example.com", TimeOnPage: 10},
		TemplateParams: &chatwoot.TemplateParams{
			Name:        "promo",
			Category:    "MARKETING",
			Language:    "pt_BR",
			Namespace:   "ns1",
			ContentMode: new("text"),
			ProcessedParams: &chatwoot.TemplateProcessedParams{
				Body:    map[string]string{"1": "Ana"},
				Header:  &chatwoot.TemplateHeaderParams{MediaType: "image", MediaURL: "https://cdn.example.com/i.png"},
				Buttons: []chatwoot.TemplateButtonParam{{Type: "url", Parameter: "abc"}},
				Footer:  map[string]string{"1": "foot"},
			},
		},
	})
	if err != nil || camp.TemplateParams == nil || camp.TemplateParams.ProcessedParams == nil || camp.Inbox == nil || len(camp.Inbox.WorkingHours) != 1 || capturedCampaignCreate["campaign"] == nil {
		t.Fatalf("Campaign typed fields mismatch: camp=%+v err=%v", camp, err)
	}

	// 7. Contact additional_attributes & ContactInbox.Inbox.
	contact, _, err := client.Contacts.Get(ctx, 1, 7)
	if err != nil || contact.AdditionalAttributes == nil || contact.AdditionalAttributes.City != "Sao Paulo" || len(contact.ContactInboxes) != 1 || contact.ContactInboxes[0].Inbox == nil || contact.ContactInboxes[0].Inbox.ID != 10 {
		t.Fatalf("Contact typed fields mismatch: %+v err=%v", contact, err)
	}

	// 8. Messages.List ConversationMeta + browser + Message.ContentAttributes + DecodeSender*.
	msgs, _, err := client.Messages.List(ctx, 1, 100, chatwoot.MessageListOptions{})
	if err != nil || msgs.Meta == nil || msgs.Meta.Assignee == nil || !msgs.Meta.Assignee.AutoOffline || msgs.Meta.AdditionalAttributes == nil || msgs.Meta.AdditionalAttributes.Browser.BrowserName != "Chrome" {
		t.Fatalf("Messages.List meta mismatch: %+v err=%v", msgs, err)
	}
	if len(msgs.Payload) != 1 || msgs.Payload[0].ContentAttributes == nil || *msgs.Payload[0].ContentAttributes.InReplyTo != "499" {
		t.Fatalf("Message content_attributes mismatch: %+v", msgs.Payload)
	}
	senderContact, err := msgs.Payload[0].DecodeSenderContact()
	if err != nil || senderContact.Name != "Ana" {
		t.Fatalf("DecodeSenderContact: (%+v, %v)", senderContact, err)
	}
	senderAgent, err := msgs.Payload[0].DecodeSenderAgent()
	if err != nil || senderAgent.ID != 7 {
		t.Fatalf("DecodeSenderAgent: (%+v, %v)", senderAgent, err)
	}
	senderBot, err := msgs.Payload[0].DecodeSenderBot()
	if err != nil || senderBot.ID != 7 {
		t.Fatalf("DecodeSenderBot: (%+v, %v)", senderBot, err)
	}
	var emptyMsg chatwoot.Message
	if c0, decErr := emptyMsg.DecodeSenderContact(); decErr != nil || c0.ID != 0 {
		t.Fatalf("empty DecodeSenderContact: (%+v, %v)", c0, decErr)
	}
	if a0, decErr := emptyMsg.DecodeSenderAgent(); decErr != nil || a0.ID != 0 {
		t.Fatalf("empty DecodeSenderAgent: (%+v, %v)", a0, decErr)
	}
	if b0, decErr := emptyMsg.DecodeSenderBot(); decErr != nil || b0.ID != 0 {
		t.Fatalf("empty DecodeSenderBot: (%+v, %v)", b0, decErr)
	}

	// 9. DataExports capacity, initiated_by, and typed filters.
	expList, _, err := client.DataExports.List(ctx, 1, chatwoot.DataExportListOptions{})
	if err != nil || expList.Capacity == nil || expList.Capacity.Limit != 5 || expList.Capacity.InUse != 1 || expList.Payload[0].InitiatedBy == nil || expList.Payload[0].InitiatedBy.Email != "a@example.com" {
		t.Fatalf("DataExports.List typed fields mismatch: %+v err=%v", expList, err)
	}
	_, _, err = client.DataExports.Create(ctx, 1, chatwoot.DataExportCreate{
		DataType: "conversations",
		Filters: &chatwoot.DataExportFilters{
			AssigneeIDs: []int64{2},
			CreatedAt:   &chatwoot.DataExportDateRange{GTE: "2026-01-01", LT: "2026-02-01"},
			Priorities:  []string{"high"},
			Statuses:    []string{"open"},
			TeamIDs:     []int64{3},
		},
	})
	if err != nil || capturedExportCreate["filters"] == nil {
		t.Fatalf("DataExports.Create filters mismatch: err=%v body=%v", err, capturedExportCreate)
	}

	// 10. ReportingEvents (enveloped meta.total_pages + bare array fallback).
	rev, _, err := client.Reports.ReportingEvents(ctx, 1, chatwoot.ReportingEventsOptions{})
	if err != nil || rev.Meta.TotalPages != 3 || len(rev.Payload) != 1 || rev.Payload[0].EventStartTime.IsZero() {
		t.Fatalf("ReportingEvents enveloped mismatch: %+v err=%v", rev, err)
	}
	revArr, _, err := client.Reports.ReportingEvents(ctx, 1, chatwoot.ReportingEventsOptions{Name: "array"})
	if err != nil || len(revArr.Payload) != 1 {
		t.Fatalf("ReportingEvents array fallback mismatch: %+v err=%v", revArr, err)
	}

	// 11. PublicMessageUpdate with typed CSAT survey response.
	_, _, err = pub.Messages.Update(ctx, "inb_1", "src_1", 200, 600, chatwoot.PublicMessageUpdate{
		SubmittedValues: &chatwoot.PublicSubmittedValues{
			CSATSurveyResponse: &chatwoot.PublicCSATSurveyResponse{
				Rating:          5,
				FeedbackMessage: "Excelente atendimento",
			},
		},
	})
	if err != nil || capturedPublicMsgUpdate["submitted_values"] == nil {
		t.Fatalf("PublicMessageUpdate CSAT mismatch: err=%v body=%v", err, capturedPublicMsgUpdate)
	}
}
