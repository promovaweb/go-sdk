package orkesio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestResponseTypesDecodeAllNullFields uses reflection to build a JSON object
// with every exported JSON field set to null for every response and event type
// in package orkesio, verifying that null in any response field never breaks
// decoding (including custom UnmarshalJSON types such as Millies and
// DecimalAmount).
func TestResponseTypesDecodeAllNullFields(t *testing.T) {
	t.Parallel()

	responseTypes := []any{
		// Core / server / inbox / access / account / proxy / chatwoot
		ServerBuild{},
		ServerInstanceCounts{},
		ServerCheckedInstance{},
		ServerStatusDetail{},
		ServerAPIUsage{},
		ServerStatus{},
		AdminRestartResult{},
		AdminTokenRotation{},
		Inbox{},
		InboxTokenRotateImpacts{},
		InboxTokenRotation{},
		InboxDeleteResult{},
		InboxResetResult{},
		InboxGroupMember{},
		InboxGroup{},
		InboxAccess{},
		AccessInbox{},
		AccessMe{},
		InboxPrivacy{},
		LinkedDevice{},
		InboxDevices{},
		HistorySyncReceived{},
		HistorySyncEmittedCount{},
		HistorySyncWebhookEventStats{},
		HistorySyncWebhookSummary{},
		HistorySyncEvent{},
		HistorySyncStatus{},
		MessageLimitRestriction{},
		MessageLimitQuota{},
		WhatsAppMessageLimits{},
		ProxyFallbackState{},
		ProxyRegionCountry{},
		ProxyRegionCity{},
		ProxyConfig{},
		ProxyRegionCities{},
		ChatwootIntegrationStatus{},
		ChatwootConfig{},

		// Messages, queue, media, payments
		Author{},
		Participant{},
		MessageError{},
		QuotedMessage{},
		MessageUser{},
		MessageForwardedFrom{},
		MessageReactionSummary{},
		MessageReferral{},
		MessageWarning{},
		ContactPhone{},
		ContactCard{},
		SendContactCard{},
		MessageChoice{},
		PollResultOption{},
		PollResults{},
		MessageRef{},
		CarouselCard{},
		SendCarouselCard{},
		FlowActionPayload{},
		MessagePaymentItem{},
		SendPollRef{},
		SendStickerItem{},
		Message{},
		SendItem{},
		SendPayment{},
		MessageActivityBucket{},
		MessageActivityContacts{},
		MessageActivityInventory{},
		MessageActivityWebhookError{},
		MessageActivity{},
		MessageReadItemResult{},
		MessageReadResult{},
		MediaDownload{},
		MessageReceiptSummary{},
		GroupReceipt{},
		MessageReceipts{},
		PaymentStatusUpdate{},
		SendQueue{},
		QueueClearResult{},
		QueueSettings{},

		// Webhooks & all 26 event payload types
		EventInbox{},
		Event{},
		MessageEventData{},
		MessageStatusEventData{},
		MessageFailedEventData{},
		GroupReceiptsEventData{},
		MessageUpdatedEventData{},
		ChatUpdatedEventData{},
		ChatDeletedEventData{},
		ChatPresenceEventData{},
		LeadUpdatedEventData{},
		ContactUpdatedEventData{},
		LabelUpdatedEventData{},
		GroupUpdatedEventData{},
		GroupParticipantsEventData{},
		GroupJoinedEventData{},
		CallEventData{},
		InboxStatusEventData{},
		HistoryBatchEventData{},
		HistoryCompletedEventData{},
		StatusPostReceivedEventData{},
		NewsletterMessageEventData{},
		NewsletterUpdatedEventData{},
		CampaignUpdatedEventData{},
		InboxGroupEventData{},
		WebhookHealth{},
		Webhook{},
		WebhookFailure{},
		WebhookResendResult{},

		// Chats, contacts, numbers, CRM, labels, groups
		AssignedUser{},
		CommunitySummary{},
		ChatGroupInfo{},
		ChatCommonGroup{},
		ChatAdReferral{},
		Chat{},
		ChatCountBucket{},
		ChatNamedCount{},
		ChatTagCount{},
		ChatCount{},
		ChatResolveItem{},
		ChatResolveResult{},
		ChatPicture{},
		ChatNotes{},
		ChatHistorySyncResult{},
		Contact{},
		NumberCheckResult{},
		LeadIdentity{},
		LeadFieldDefinition{},
		Lead{},
		LeadTag{},
		Label{},
		LabelSyncResult{},
		GroupParticipant{},
		GroupPendingRequest{},
		Group{},
		GroupParticipantFailure{},
		GroupCreateResult{},
		GroupParticipantAddRequest{},
		GroupParticipantResult{},
		GroupHistoryShareResult{},
		GroupParticipantsResult{},
		GroupInviteLink{},
		CommunitySubgroupResult{},
		CommunitySubgroupsResult{},

		// Status, calls, replies, campaigns, newsletters, business
		StatusPostDiscardedRecipient{},
		StatusPostAudience{},
		StatusPostResult{},
		Call{},
		CallAudioStatus{},
		CallMakeResult{},
		CallToken{},
		CallAgent{},
		ReplyMessage{},
		QuickReply{},
		Campaign{},
		CampaignMessage{},
		CampaignRecipientMessage{},
		CampaignDeleteManyResult{},
		CampaignStats{},
		Newsletter{},
		NewsletterPicture{},
		NewsletterLiveUpdates{},
		NewsletterPost{},
		BusinessCategory{},
		BusinessHoursDay{},
		BusinessHours{},
		BusinessProfile{},
		BusinessAddress{},
		BusinessComplianceInfo{},
		CatalogSalePrice{},
		CatalogProductImage{},
		CatalogProductVideo{},
		CatalogProductMedia{},
		CatalogProductStatusInfo{},
		CatalogVariantListingDetails{},
		CatalogVariantProperty{},
		CatalogProductVariantInfo{},
		CatalogProduct{},
		CatalogCollectionStatusInfo{},
		CatalogCollection{},
		Page[Message]{},
	}

	for _, sample := range responseTypes {
		rt := reflect.TypeOf(sample)
		t.Run(rt.Name(), func(t *testing.T) {
			t.Parallel()
			payload := buildAllNullJSON(t, rt)
			dst := reflect.New(rt).Interface()
			if err := json.Unmarshal(payload, dst); err != nil {
				t.Fatalf("json.Unmarshal(%s) failed for %s: %v", payload, rt.Name(), err)
			}
		})
	}

	// Also verify top-level null into custom UnmarshalJSON types directly.
	var m Millies
	if err := json.Unmarshal([]byte("null"), &m); err != nil || m != 0 {
		t.Fatalf("Millies null = (%v, %v)", m, err)
	}
	var d DecimalAmount
	if err := json.Unmarshal([]byte("null"), &d); err != nil || d != "" {
		t.Fatalf("DecimalAmount null = (%q, %v)", d, err)
	}
}

// buildAllNullJSON constructs a JSON object where every JSON-tagged exported
// field of struct type rt is explicitly set to null.
func buildAllNullJSON(t *testing.T, rt reflect.Type) []byte {
	t.Helper()
	fields := make(map[string]any)
	collectNullFields(rt, fields)
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal null map for %s: %v", rt.Name(), err)
	}
	return raw
}

// collectNullFields populates out with key -> nil for all exported JSON fields
// of struct type rt, flattening anonymous embedded structs.
func collectNullFields(rt reflect.Type, out map[string]any) {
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
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				collectNullFields(ft, out)
				continue
			}
		}
		if name == "" {
			name = f.Name
		}
		out[name] = nil
	}
}
