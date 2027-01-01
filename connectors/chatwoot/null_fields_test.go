package chatwoot

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestResponseTypesAcceptAllNullFields uses reflection to build a JSON object
// with every JSON-tagged field set to null for every response struct exported
// by the package, verifying that null values never break JSON decoding.
func TestResponseTypesAcceptAllNullFields(t *testing.T) {
	responseTypes := []any{
		ProfileAccount{},
		Profile{},
		Account{},
		AccountSettings{},
		AccountCustomAttributes{},
		ContactInbox{},
		ContactAdditionalAttributes{},
		Contact{},
		ConversationBrowser{},
		ConversationInitiatedAt{},
		ConversationAdditionalAttributes{},
		ConversationMeta{},
		Conversation{},
		ConversationCounts{},
		ConversationToggleStatusResponse{},
		ReportingEvent{},
		ReportingEventMeta{},
		ReportingEventsResult{},
		MessageAttachment{},
		MessageContentAttributes{},
		TemplateHeaderParams{},
		TemplateButtonParam{},
		TemplateProcessedParams{},
		TemplateParams{},
		Message{},
		MessageListResult{},
		WorkingHour{},
		CSATSurveyRules{},
		CSATConfig{},
		MessageTemplatesMeta{},
		MessageTemplatesResult{},
		Inbox{},
		BrandedEmailLayout{},
		Agent{},
		Team{},
		Label{},
		Webhook{},
		AgentBot{},
		CannedResponseFile{},
		CannedResponse{},
		CustomAttribute{},
		CustomFilter{},
		AutomationRuleCondition{},
		AutomationRuleAction{},
		AutomationRule{},
		CampaignAudienceItem{},
		CampaignTriggerRules{},
		Campaign{},
		IntegrationApp{},
		IntegrationHook{},
		ReportPoint{},
		ReportSummary{},
		EntitySummaryReport{},
		ConversationMetrics{},
		AgentConversationMetrics{},
		InboxLabelMatrixResult{},
		DataExportInitiatedBy{},
		DataExportCapacity{},
		DataExport{},
		DataExportListResult{},
		DataExportPreviewResult{},
		DataExportDownload{},
		PortalLocale{},
		PortalConfig{},
		PortalLogo{},
		PortalMeta{},
		Portal{},
		Article{},
		Category{},
		AuditLog{},
		PublicInbox{},
		PublicContact{},
		PublicConversation{},
		PlatformAccount{},
		PlatformAccountUser{},
		PlatformUser{},
		PlatformUserLogin{},
		PlatformUserToken{},
		PlatformUserTokenUser{},
		WebhookEvent{},
		Page[Contact]{},
	}

	for _, sample := range responseTypes {
		typ := reflect.TypeOf(sample)
		t.Run(typ.Name(), func(t *testing.T) {
			payload := buildAllNullJSON(typ)
			ptr := reflect.New(typ).Interface()
			if err := json.Unmarshal(payload, ptr); err != nil {
				t.Fatalf("json.Unmarshal all-null into %s failed: %v\npayload: %s", typ.Name(), err, payload)
			}
			// Also verify top-level null into the struct pointer is accepted cleanly.
			ptr2 := reflect.New(typ).Interface()
			if err := json.Unmarshal([]byte("null"), ptr2); err != nil {
				t.Fatalf("json.Unmarshal top-level null into %s failed: %v", typ.Name(), err)
			}
		})
	}
}

// buildAllNullJSON constructs a JSON object where every exported field with a
// JSON tag on typ is mapped to null.
func buildAllNullJSON(typ reflect.Type) []byte {
	m := make(map[string]any, typ.NumField())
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
		m[name] = nil
	}
	b, _ := json.Marshal(m)
	return b
}
