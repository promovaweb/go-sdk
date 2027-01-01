package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// InboxesService handles Application API inbox endpoints
// (/api/v1/accounts/{account_id}/inboxes and inbox_members).
type InboxesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// WorkingHour represents one day's working hours configuration on an [Inbox]
// or [PublicInbox].
type WorkingHour struct {
	// DayOfWeek is the day index (0-6, where 0 is Sunday).
	DayOfWeek int `json:"day_of_week"`
	// ClosedAllDay reports whether the inbox is closed for the entire day.
	ClosedAllDay bool `json:"closed_all_day,omitempty"`
	// OpenAllDay reports whether the inbox is open for the entire day.
	OpenAllDay bool `json:"open_all_day,omitempty"`
	// OpenHour is the opening hour (0-23) when not open/closed all day.
	OpenHour *int `json:"open_hour,omitempty"`
	// OpenMinutes is the opening minute (0-59) when not open/closed all day.
	OpenMinutes *int `json:"open_minutes,omitempty"`
	// CloseHour is the closing hour (0-23) when not open/closed all day.
	CloseHour *int `json:"close_hour,omitempty"`
	// CloseMinutes is the closing minute (0-59) when not open/closed all day.
	CloseMinutes *int `json:"close_minutes,omitempty"`
}

// CSATSurveyRules defines label/filter rules controlling when CSAT surveys are
// sent for an inbox.
type CSATSurveyRules struct {
	// Operator is the rule matching operator (for example, "contains").
	Operator string `json:"operator,omitempty"`
	// Values lists the label or rule values matched by Operator.
	Values []string `json:"values,omitempty"`
}

// CSATConfig configures CSAT survey presentation and rules on an inbox.
type CSATConfig struct {
	// DisplayType is the visual display style ("emoji" or "star").
	DisplayType string `json:"display_type,omitempty"`
	// Message is the prompt text displayed with the survey.
	Message string `json:"message,omitempty"`
	// ButtonText is the label shown on the survey action button.
	ButtonText string `json:"button_text,omitempty"`
	// Language is the language code for the survey.
	Language string `json:"language,omitempty"`
	// ResponseWindowDays is the number of days responses remain accepted.
	ResponseWindowDays *int `json:"response_window_days,omitempty"`
	// SurveyRules restricts which conversations receive CSAT surveys.
	SurveyRules *CSATSurveyRules `json:"survey_rules,omitempty"`
}

// InboxProviderConfig holds provider-specific credentials and identifiers for
// WhatsApp Cloud, 360dialog, or Bandwidth SMS channels. Sensitive credentials
// use [Secret] so they are never leaked in logs or fmt output.
type InboxProviderConfig struct {
	// APIKey is the WhatsApp Cloud or 360dialog API key.
	APIKey Secret `json:"api_key,omitzero"`
	// AppSecret is the Meta app secret used to verify webhook signatures.
	AppSecret Secret `json:"app_secret,omitzero"`
	// BusinessAccountID is the WhatsApp Business Account identifier.
	BusinessAccountID string `json:"business_account_id,omitempty"`
	// PhoneNumberID is the WhatsApp Cloud phone number identifier.
	PhoneNumberID string `json:"phone_number_id,omitempty"`
	// AccountID is the Bandwidth SMS account identifier.
	AccountID string `json:"account_id,omitempty"`
	// ApplicationID is the Bandwidth SMS application identifier.
	ApplicationID string `json:"application_id,omitempty"`
	// ClientID is the Bandwidth SMS OAuth client identifier.
	ClientID string `json:"client_id,omitempty"`
	// ClientSecret is the Bandwidth SMS OAuth client secret.
	ClientSecret Secret `json:"client_secret,omitzero"`
}

// InboxChannelConfig holds channel-specific creation or update parameters for
// [InboxCreate] and [InboxUpdate] across Web Widget, API, Email, LINE,
// Telegram, WhatsApp, and SMS channels. Passwords, secrets, and bot tokens use
// [Secret] so they are redacted in logs and fmt output.
type InboxChannelConfig struct {
	// Type selects the channel type ("web_widget", "api", "email", "line", "telegram", "whatsapp", "sms").
	Type string `json:"type,omitempty"`
	// WebsiteURL is the website URL for web_widget channels.
	WebsiteURL *string `json:"website_url,omitempty"`
	// WelcomeTitle is the widget welcome title for web_widget channels.
	WelcomeTitle *string `json:"welcome_title,omitempty"`
	// WelcomeTagline is the widget welcome tagline for web_widget channels.
	WelcomeTagline *string `json:"welcome_tagline,omitempty"`
	// WidgetColor is the hex color for web_widget channels.
	WidgetColor *string `json:"widget_color,omitempty"`
	// AllowedDomains lists allowed domains for web_widget channels.
	AllowedDomains *string `json:"allowed_domains,omitempty"`
	// ContinuityViaEmail enables email continuity for web_widget channels.
	ContinuityViaEmail *bool `json:"continuity_via_email,omitempty"`
	// PreChatFormEnabled enables the pre-chat form on web_widget channels.
	PreChatFormEnabled *bool `json:"pre_chat_form_enabled,omitempty"`
	// PreChatFormOptions holds free-form pre-chat form field configuration.
	PreChatFormOptions map[string]any `json:"pre_chat_form_options,omitempty"`
	// ReplyTime sets the advertised reply time for web_widget channels.
	ReplyTime *string `json:"reply_time,omitempty"`
	// SelectedFeatureFlags lists enabled widget feature flags.
	SelectedFeatureFlags []string `json:"selected_feature_flags,omitempty"`
	// HMACMandatory enforces HMAC identity validation on web_widget/api channels.
	HMACMandatory *bool `json:"hmac_mandatory,omitempty"`
	// WebhookURL is the callback webhook URL for api channels.
	WebhookURL *string `json:"webhook_url,omitempty"`
	// AdditionalAttributes holds extra channel-specific attributes.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// Email is the email address for email channels.
	Email *string `json:"email,omitempty"`
	// Provider selects the channel provider (for example, "whatsapp_cloud" or "microsoft").
	Provider *string `json:"provider,omitempty"`
	// IMAPEnabled enables IMAP polling on email channels.
	IMAPEnabled *bool `json:"imap_enabled,omitempty"`
	// IMAPAddress is the IMAP server hostname.
	IMAPAddress *string `json:"imap_address,omitempty"`
	// IMAPPort is the IMAP server port.
	IMAPPort *int `json:"imap_port,omitempty"`
	// IMAPLogin is the IMAP username.
	IMAPLogin *string `json:"imap_login,omitempty"`
	// IMAPPassword is the IMAP account password.
	IMAPPassword Secret `json:"imap_password,omitzero"`
	// IMAPEnableSSL enables SSL/TLS for IMAP connections.
	IMAPEnableSSL *bool `json:"imap_enable_ssl,omitempty"`
	// IMAPAuthentication specifies the IMAP authentication mechanism.
	IMAPAuthentication *string `json:"imap_authentication,omitempty"`
	// SMTPEnabled enables SMTP delivery on email channels.
	SMTPEnabled *bool `json:"smtp_enabled,omitempty"`
	// SMTPAddress is the SMTP server hostname.
	SMTPAddress *string `json:"smtp_address,omitempty"`
	// SMTPPort is the SMTP server port.
	SMTPPort *int `json:"smtp_port,omitempty"`
	// SMTPLogin is the SMTP username.
	SMTPLogin *string `json:"smtp_login,omitempty"`
	// SMTPPassword is the SMTP account password.
	SMTPPassword Secret `json:"smtp_password,omitzero"`
	// SMTPDomain is the SMTP HELO/EHLO domain.
	SMTPDomain *string `json:"smtp_domain,omitempty"`
	// SMTPEnableStartTLSAuto enables opportunistic STARTTLS on SMTP.
	SMTPEnableStartTLSAuto *bool `json:"smtp_enable_starttls_auto,omitempty"`
	// SMTPEnableSSLTLS enables implicit SSL/TLS on SMTP.
	SMTPEnableSSLTLS *bool `json:"smtp_enable_ssl_tls,omitempty"`
	// SMTPOpenSSLVerifyMode sets the OpenSSL certificate verification mode.
	SMTPOpenSSLVerifyMode *string `json:"smtp_openssl_verify_mode,omitempty"`
	// SMTPAuthentication specifies the SMTP authentication mechanism.
	SMTPAuthentication *string `json:"smtp_authentication,omitempty"`
	// VerifiedForSending indicates whether the email channel is verified for sending.
	VerifiedForSending *bool `json:"verified_for_sending,omitempty"`
	// LineChannelID is the LINE channel identifier.
	LineChannelID *string `json:"line_channel_id,omitempty"`
	// LineChannelSecret is the LINE channel secret.
	LineChannelSecret Secret `json:"line_channel_secret,omitzero"`
	// LineChannelToken is the LINE channel access token.
	LineChannelToken Secret `json:"line_channel_token,omitzero"`
	// BotToken is the Telegram bot API token.
	BotToken Secret `json:"bot_token,omitzero"`
	// PhoneNumber is the E.164 phone number for WhatsApp or SMS channels.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// ProviderConfig holds provider-specific credentials for WhatsApp or SMS channels.
	ProviderConfig *InboxProviderConfig `json:"provider_config,omitempty"`
}

// MessageTemplatesMeta holds synchronization metadata returned by
// [InboxesService.ListMessageTemplates].
type MessageTemplatesMeta struct {
	// LastSyncAttemptAt is when template synchronization was last attempted.
	LastSyncAttemptAt Timestamp `json:"last_sync_attempt_at,omitzero"`
}

// MessageTemplatesResult holds the templates and sync metadata returned by
// [InboxesService.ListMessageTemplates].
type MessageTemplatesResult struct {
	// Meta holds template synchronization metadata.
	Meta MessageTemplatesMeta `json:"meta"`
	// Payload contains the raw WhatsApp/Twilio template objects.
	Payload []json.RawMessage `json:"payload"`
}

// Inbox represents a Chatwoot channel inbox.
type Inbox struct {
	// ID is the inbox identifier.
	ID int64 `json:"id"`
	// Name is the inbox display name.
	Name string `json:"name"`
	// ChannelID is the underlying channel identifier.
	ChannelID int64 `json:"channel_id,omitempty"`
	// ChannelType is the channel class (for example, "Channel::Whatsapp", "Channel::Api").
	ChannelType string `json:"channel_type,omitempty"`
	// AvatarURL is the inbox avatar URL.
	AvatarURL string `json:"avatar_url,omitempty"`
	// GreetingEnabled reports whether a greeting message is active.
	GreetingEnabled bool `json:"greeting_enabled,omitempty"`
	// GreetingMessage is the automatic greeting text.
	GreetingMessage string `json:"greeting_message,omitempty"`
	// WorkingHoursEnabled reports whether working hours are configured.
	WorkingHoursEnabled bool `json:"working_hours_enabled,omitempty"`
	// WorkingHours holds the structured working hours schedule entries.
	WorkingHours []WorkingHour `json:"working_hours,omitempty"`
	// Timezone is the inbox timezone (for example, "America/Sao_Paulo").
	Timezone string `json:"timezone,omitempty"`
	// EnableEmailCollect reports whether pre-chat email collection is enabled.
	EnableEmailCollect bool `json:"enable_email_collect,omitempty"`
	// CSATSurveyEnabled reports whether CSAT surveys are enabled.
	CSATSurveyEnabled bool `json:"csat_survey_enabled,omitempty"`
	// Email is the email address for email channel inboxes.
	Email string `json:"email,omitempty"`
	// PhoneNumber is the phone number for WhatsApp/SMS/Twilio inboxes.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Provider is the channel provider identifier (for example, "whatsapp_cloud").
	Provider string `json:"provider,omitempty"`
	// EnableAutoAssignment reports whether automatic agent assignment is active.
	EnableAutoAssignment bool `json:"enable_auto_assignment,omitempty"`
	// AutoAssignmentConfig holds raw auto-assignment settings.
	AutoAssignmentConfig json.RawMessage `json:"auto_assignment_config,omitempty"`
	// AllowMessagesAfterResolved reports whether contacts can reply after resolution.
	AllowMessagesAfterResolved bool `json:"allow_messages_after_resolved,omitempty"`
	// LockToSingleConversation restricts contacts to a single open conversation.
	LockToSingleConversation bool `json:"lock_to_single_conversation,omitempty"`
	// OutOfOfficeMessage is the message sent outside working hours.
	OutOfOfficeMessage string `json:"out_of_office_message,omitempty"`
	// SenderNameType controls whether friendly or professional sender names are shown.
	SenderNameType string `json:"sender_name_type,omitempty"`
	// BusinessName is the business display name for this inbox.
	BusinessName string `json:"business_name,omitempty"`
	// BusinessID is the external business identifier (for example, WhatsApp/Meta).
	BusinessID string `json:"business_id,omitempty"`
	// BotName is the configured bot display name when present.
	BotName string `json:"bot_name,omitempty"`
	// BrandedEmailLayout holds the branded email layout identifier or object.
	BrandedEmailLayout json.RawMessage `json:"branded_email_layout,omitempty"`
	// CallbackWebhookURL is the callback URL for API/channel webhooks.
	CallbackWebhookURL string `json:"callback_webhook_url,omitempty"`
	// WebhookURL is the callback URL configured for API inboxes.
	WebhookURL string `json:"webhook_url,omitempty"`
	// InboxIdentifier is the public identifier used with the Client API.
	InboxIdentifier string `json:"inbox_identifier,omitempty"`
	// HMACTokens / identity validation fields.
	// HMACMandatory reports whether HMAC identity validation is enforced.
	HMACMandatory bool `json:"hmac_mandatory,omitempty"`
	// HMACToken is the secret key used to compute Client API identifier_hash values.
	HMACToken Secret `json:"hmac_token,omitzero"`
	// WebsiteToken is the public web widget token embedded in client-side scripts
	// for website inboxes (intentionally public, not a secret credential).
	WebsiteToken string `json:"website_token,omitempty"`
	// WebsiteURL is the website URL configured for web widget inboxes.
	WebsiteURL string `json:"website_url,omitempty"`
	// WebWidgetScript is the HTML snippet for embedding the website widget.
	WebWidgetScript string `json:"web_widget_script,omitempty"`
	// WelcomeTitle is the web widget welcome title.
	WelcomeTitle string `json:"welcome_title,omitempty"`
	// WelcomeTagline is the web widget welcome tagline.
	WelcomeTagline string `json:"welcome_tagline,omitempty"`
	// WidgetColor is the hex color configured for the web widget.
	WidgetColor string `json:"widget_color,omitempty"`
	// ReplyTime is the advertised reply time label for the web widget.
	ReplyTime string `json:"reply_time,omitempty"`
	// SelectedFeatureFlags lists enabled feature flags on the website inbox.
	SelectedFeatureFlags []string `json:"selected_feature_flags,omitempty"`
	// InstagramID is the linked Instagram account identifier.
	InstagramID string `json:"instagram_id,omitempty"`
	// LineChannelID is the linked LINE channel identifier.
	LineChannelID string `json:"line_channel_id,omitempty"`
	// Medium is the Twilio channel medium ("sms" or "whatsapp").
	Medium string `json:"medium,omitempty"`
	// MessagingServiceSID is the Twilio Messaging Service SID.
	MessagingServiceSID string `json:"messaging_service_sid,omitempty"`
	// PageID is the linked Facebook Page identifier.
	PageID string `json:"page_id,omitempty"`
	// ProfileID is the linked Twitter/X profile identifier.
	ProfileID string `json:"profile_id,omitempty"`
	// ProviderName is the external channel provider name.
	ProviderName string `json:"provider_name,omitempty"`
	// PortalID is the linked Help Center portal identifier.
	PortalID *int64 `json:"portal_id,omitempty"`
	// CSATConfig holds structured CSAT survey configuration.
	CSATConfig *CSATConfig `json:"csat_config,omitempty"`
	// AdditionalAttributes holds channel-specific configuration.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Inbox] fields and preserves unknown JSON keys in Extra.
func (i *Inbox) UnmarshalJSON(data []byte) error {
	type alias Inbox
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [Inbox] fields merged with unknown fields preserved in Extra.
func (i Inbox) MarshalJSON() ([]byte, error) {
	type alias Inbox
	return marshalWithExtra(alias(i), i.Extra)
}

// InboxCreate holds parameters for [InboxesService.Create].
type InboxCreate struct {
	// Name is the display name of the new inbox.
	Name string `json:"name"`
	// Avatar is an optional avatar URL or base64 payload.
	Avatar *string `json:"avatar,omitempty"`
	// GreetingEnabled enables the greeting message when true.
	GreetingEnabled *bool `json:"greeting_enabled,omitempty"`
	// GreetingMessage sets the greeting text.
	GreetingMessage *string `json:"greeting_message,omitempty"`
	// WorkingHoursEnabled toggles working hours enforcement on creation.
	WorkingHoursEnabled *bool `json:"working_hours_enabled,omitempty"`
	// EnableEmailCollect enables pre-chat email collection.
	EnableEmailCollect *bool `json:"enable_email_collect,omitempty"`
	// CSATSurveyEnabled enables CSAT surveys on conversation resolution.
	CSATSurveyEnabled *bool `json:"csat_survey_enabled,omitempty"`
	// CSATConfig configures custom CSAT survey rules.
	CSATConfig *CSATConfig `json:"csat_config,omitempty"`
	// EnableAutoAssignment enables automatic round-robin assignment.
	EnableAutoAssignment *bool `json:"enable_auto_assignment,omitempty"`
	// AllowMessagesAfterResolved allows contacts to reply after resolution.
	AllowMessagesAfterResolved *bool `json:"allow_messages_after_resolved,omitempty"`
	// LockToSingleConversation restricts contacts to a single open conversation.
	LockToSingleConversation *bool `json:"lock_to_single_conversation,omitempty"`
	// OutOfOfficeMessage sets the out-of-office reply text.
	OutOfOfficeMessage *string `json:"out_of_office_message,omitempty"`
	// BusinessName sets the business display name.
	BusinessName *string `json:"business_name,omitempty"`
	// SenderNameType sets "friendly" or "professional" sender display mode.
	SenderNameType *string `json:"sender_name_type,omitempty"`
	// PortalID links a Help Center portal to the inbox.
	PortalID *int64 `json:"portal_id,omitempty"`
	// Timezone sets the inbox timezone.
	Timezone *string `json:"timezone,omitempty"`
	// Channel holds typed channel-specific creation parameters.
	Channel *InboxChannelConfig `json:"channel,omitempty"`
}

// InboxUpdate holds partial update fields for [InboxesService.Update].
type InboxUpdate struct {
	// Name updates the inbox display name.
	Name *string `json:"name,omitempty"`
	// Avatar updates the inbox avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// EnableAutoAssignment updates automatic assignment.
	EnableAutoAssignment *bool `json:"enable_auto_assignment,omitempty"`
	// EnableEmailCollect updates pre-chat email collection.
	EnableEmailCollect *bool `json:"enable_email_collect,omitempty"`
	// CSATSurveyEnabled toggles CSAT surveys on conversation resolution.
	CSATSurveyEnabled *bool `json:"csat_survey_enabled,omitempty"`
	// GreetingEnabled toggles the greeting message.
	GreetingEnabled *bool `json:"greeting_enabled,omitempty"`
	// GreetingMessage updates the greeting message text.
	GreetingMessage *string `json:"greeting_message,omitempty"`
	// WorkingHoursEnabled toggles working hours enforcement.
	WorkingHoursEnabled *bool `json:"working_hours_enabled,omitempty"`
	// Timezone updates the inbox timezone.
	Timezone *string `json:"timezone,omitempty"`
	// BrandedEmailLayout updates the branded email layout setting.
	BrandedEmailLayout *string `json:"branded_email_layout,omitempty"`
	// AllowMessagesAfterResolved updates post-resolution messaging.
	AllowMessagesAfterResolved *bool `json:"allow_messages_after_resolved,omitempty"`
	// LockToSingleConversation updates single-conversation locking.
	LockToSingleConversation *bool `json:"lock_to_single_conversation,omitempty"`
	// OutOfOfficeMessage updates the out-of-office message.
	OutOfOfficeMessage *string `json:"out_of_office_message,omitempty"`
	// BusinessName updates the business display name.
	BusinessName *string `json:"business_name,omitempty"`
	// SenderNameType updates the sender name display mode.
	SenderNameType *string `json:"sender_name_type,omitempty"`
	// PortalID updates the linked Help Center portal.
	PortalID *int64 `json:"portal_id,omitempty"`
	// CSATConfig updates CSAT survey configuration.
	CSATConfig *CSATConfig `json:"csat_config,omitempty"`
	// Channel updates typed channel-specific settings.
	Channel *InboxChannelConfig `json:"channel,omitempty"`
}

// InboxMembersRequest configures add/update/remove operations on inbox members.
type InboxMembersRequest struct {
	// InboxID is the target inbox identifier.
	InboxID int64 `json:"inbox_id"`
	// UserIDs lists the agent user identifiers to add, set, or remove.
	UserIDs []int64 `json:"user_ids"`
}

// BrandedEmailLayout represents the account branded email layout configuration.
type BrandedEmailLayout struct {
	// Raw holds the full JSON configuration returned by Chatwoot.
	Raw json.RawMessage `json:"-"`
	// BrandedEmailLayout holds the nested layout object when returned wrapped.
	BrandedEmailLayout json.RawMessage `json:"branded_email_layout,omitempty"`
	// Enabled reports whether branded email layout is enabled when present.
	Enabled *bool `json:"enabled,omitempty"`
	// LogoURL is the optional logo URL.
	LogoURL string `json:"logo_url,omitempty"`
	// BrandName is the optional brand name.
	BrandName string `json:"brand_name,omitempty"`
	// FooterText is the optional footer text.
	FooterText string `json:"footer_text,omitempty"`
}

// List returns all inboxes in accountID (GET /api/v1/accounts/{account_id}/inboxes).
func (s *InboxesService) List(ctx context.Context, accountID int64) ([]Inbox, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the list of inboxes.
		Payload []Inbox `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inboxes"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// inboxProviderWire reveals [Secret] fields only when marshaling outgoing
// inbox create/update HTTP requests.
type inboxProviderWire struct {
	// InboxProviderConfig embeds all non-secret provider configuration fields.
	*InboxProviderConfig
	// APIKey is the revealed provider API key.
	APIKey string `json:"api_key,omitempty"`
	// AppSecret is the revealed Meta app secret.
	AppSecret string `json:"app_secret,omitempty"`
	// ClientSecret is the revealed SMS OAuth client secret.
	ClientSecret string `json:"client_secret,omitempty"`
}

// inboxChannelWire reveals [Secret] fields only when marshaling outgoing inbox
// create/update HTTP requests.
type inboxChannelWire struct {
	// InboxChannelConfig embeds all non-secret channel configuration fields.
	*InboxChannelConfig
	// IMAPPassword is the revealed IMAP password.
	IMAPPassword string `json:"imap_password,omitempty"`
	// SMTPPassword is the revealed SMTP password.
	SMTPPassword string `json:"smtp_password,omitempty"`
	// LineChannelSecret is the revealed LINE channel secret.
	LineChannelSecret string `json:"line_channel_secret,omitempty"`
	// LineChannelToken is the revealed LINE channel token.
	LineChannelToken string `json:"line_channel_token,omitempty"`
	// BotToken is the revealed Telegram bot token.
	BotToken string `json:"bot_token,omitempty"`
	// ProviderConfig is the wire-encoded provider configuration.
	ProviderConfig *inboxProviderWire `json:"provider_config,omitempty"`
}

// toWireChannel converts ch into an outgoing wire payload revealing [Secret]
// fields for HTTP transmission only.
func toWireChannel(ch *InboxChannelConfig) *inboxChannelWire {
	if ch == nil {
		return nil
	}
	w := &inboxChannelWire{
		InboxChannelConfig: ch,
		IMAPPassword:       ch.IMAPPassword.Reveal(),
		SMTPPassword:       ch.SMTPPassword.Reveal(),
		LineChannelSecret:  ch.LineChannelSecret.Reveal(),
		LineChannelToken:   ch.LineChannelToken.Reveal(),
		BotToken:           ch.BotToken.Reveal(),
	}
	if ch.ProviderConfig != nil {
		w.ProviderConfig = &inboxProviderWire{
			InboxProviderConfig: ch.ProviderConfig,
			APIKey:              ch.ProviderConfig.APIKey.Reveal(),
			AppSecret:           ch.ProviderConfig.AppSecret.Reveal(),
			ClientSecret:        ch.ProviderConfig.ClientSecret.Reveal(),
		}
	}
	return w
}

// channelSecrets collects revealed [Secret] values from ch so they can be
// redacted if echoed back by the server in an error response.
func channelSecrets(ch *InboxChannelConfig) []string {
	if ch == nil {
		return nil
	}
	out := []string{
		ch.IMAPPassword.Reveal(),
		ch.SMTPPassword.Reveal(),
		ch.LineChannelSecret.Reveal(),
		ch.LineChannelToken.Reveal(),
		ch.BotToken.Reveal(),
	}
	if ch.ProviderConfig != nil {
		out = append(out,
			ch.ProviderConfig.APIKey.Reveal(),
			ch.ProviderConfig.AppSecret.Reveal(),
			ch.ProviderConfig.ClientSecret.Reveal(),
		)
	}
	return out
}

// Create creates a new inbox in accountID (POST /api/v1/accounts/{account_id}/inboxes).
// This write operation is never retried automatically on failure.
func (s *InboxesService) Create(ctx context.Context, accountID int64, in InboxCreate) (Inbox, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Inbox{}, nil, err
	}
	wire := struct {
		// InboxCreate embeds all non-channel inbox creation fields.
		InboxCreate
		// Channel overrides InboxCreate.Channel to reveal [Secret] fields on the wire.
		Channel *inboxChannelWire `json:"channel,omitempty"`
	}{
		InboxCreate: in,
		Channel:     toWireChannel(in.Channel),
	}
	var out Inbox
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inboxes"},
		body:         wire,
		secrets:      channelSecrets(in.Channel),
	}, &out)
	if err != nil {
		return Inbox{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves details of inboxID (GET /api/v1/accounts/{account_id}/inboxes/{id}).
func (s *InboxesService) Get(ctx context.Context, accountID, inboxID int64) (Inbox, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Inbox{}, nil, err
	}
	idSeg, err := formatID("inbox_id", inboxID)
	if err != nil {
		return Inbox{}, nil, err
	}
	var out Inbox
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inboxes", idSeg},
	}, &out)
	if err != nil {
		return Inbox{}, resp, err
	}
	return out, resp, nil
}

// Update modifies inboxID (PATCH /api/v1/accounts/{account_id}/inboxes/{id}).
// This write operation is never retried automatically on failure.
func (s *InboxesService) Update(ctx context.Context, accountID, inboxID int64, in InboxUpdate) (Inbox, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Inbox{}, nil, err
	}
	idSeg, err := formatID("inbox_id", inboxID)
	if err != nil {
		return Inbox{}, nil, err
	}
	wire := struct {
		// InboxUpdate embeds all non-channel inbox update fields.
		InboxUpdate
		// Channel overrides InboxUpdate.Channel to reveal [Secret] fields on the wire.
		Channel *inboxChannelWire `json:"channel,omitempty"`
	}{
		InboxUpdate: in,
		Channel:     toWireChannel(in.Channel),
	}
	var out Inbox
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inboxes", idSeg},
		body:         wire,
		secrets:      channelSecrets(in.Channel),
	}, &out)
	if err != nil {
		return Inbox{}, resp, err
	}
	return out, resp, nil
}

// ListMembers lists agents assigned to inboxID
// (GET /api/v1/accounts/{account_id}/inbox_members/{inbox_id}).
func (s *InboxesService) ListMembers(ctx context.Context, accountID, inboxID int64) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	idSeg, err := formatID("inbox_id", inboxID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the agents assigned to the inbox.
		Payload []Agent `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inbox_members", idSeg},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// AddMembers adds agents to an inbox
// (POST /api/v1/accounts/{account_id}/inbox_members).
// This write operation is never retried automatically on failure.
func (s *InboxesService) AddMembers(ctx context.Context, accountID int64, in InboxMembersRequest) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the updated inbox members.
		Payload []Agent `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inbox_members"},
		body:         in,
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// UpdateMembers replaces the agents assigned to an inbox
// (PATCH /api/v1/accounts/{account_id}/inbox_members).
// This write operation is never retried automatically on failure.
func (s *InboxesService) UpdateMembers(ctx context.Context, accountID int64, in InboxMembersRequest) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the updated inbox members.
		Payload []Agent `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inbox_members"},
		body:         in,
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// RemoveMembers removes agents from an inbox
// (DELETE /api/v1/accounts/{account_id}/inbox_members).
// WARNING: This destructive operation revokes inbox access for the listed
// agents and is never retried automatically on failure.
func (s *InboxesService) RemoveMembers(ctx context.Context, accountID int64, in InboxMembersRequest) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inbox_members"},
		body:         in,
	}, nil)
}

// GetAgentBot returns the agent bot linked to inboxID, if any
// (GET /api/v1/accounts/{account_id}/inboxes/{id}/agent_bot).
func (s *InboxesService) GetAgentBot(ctx context.Context, accountID, inboxID int64) (*AgentBot, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	idSeg, err := formatID("inbox_id", inboxID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// AgentBot holds the linked bot when present.
		AgentBot *AgentBot `json:"agent_bot"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodGet,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "inboxes", idSeg, "agent_bot"},
		allowEmptyBody: true,
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.AgentBot, resp, nil
}

// SetAgentBot attaches agentBotID to inboxID, or detaches the current bot when
// agentBotID is nil (POST /api/v1/accounts/{account_id}/inboxes/{id}/set_agent_bot).
// This write operation is never retried automatically on failure.
func (s *InboxesService) SetAgentBot(ctx context.Context, accountID, inboxID int64, agentBotID *int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("inbox_id", inboxID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inboxes", idSeg, "set_agent_bot"},
		body:         map[string]*int64{"agent_bot": agentBotID},
	}, nil)
}

// ListMessageTemplates lists WhatsApp message templates and sync metadata
// configured on inboxID
// (GET /api/v1/accounts/{account_id}/inboxes/{id}/message_templates).
func (s *InboxesService) ListMessageTemplates(ctx context.Context, accountID, inboxID int64, nameFilter string) (MessageTemplatesResult, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return MessageTemplatesResult{}, nil, err
	}
	idSeg, err := formatID("inbox_id", inboxID)
	if err != nil {
		return MessageTemplatesResult{}, nil, err
	}
	q := url.Values{}
	if nameFilter != "" {
		q.Set("name", nameFilter)
	}
	var env struct {
		// Meta holds template sync metadata.
		Meta MessageTemplatesMeta `json:"meta"`
		// Payload holds the OpenAPI-standard template list.
		Payload []json.RawMessage `json:"payload"`
		// MessageTemplates holds legacy server responses using the older key.
		MessageTemplates []json.RawMessage `json:"message_templates"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "inboxes", idSeg, "message_templates"},
		query:        q,
	}, &env)
	if err != nil {
		return MessageTemplatesResult{}, resp, err
	}
	payload := env.Payload
	if len(payload) == 0 && len(env.MessageTemplates) > 0 {
		payload = env.MessageTemplates
	}
	return MessageTemplatesResult{
		Meta:    env.Meta,
		Payload: payload,
	}, resp, nil
}

// GetBrandedEmailLayout retrieves the account's branded email layout
// (GET /api/v1/accounts/{account_id}/branded_email_layout).
func (s *InboxesService) GetBrandedEmailLayout(ctx context.Context, accountID int64) (BrandedEmailLayout, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return BrandedEmailLayout{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "branded_email_layout"},
	}, &raw)
	if err != nil {
		return BrandedEmailLayout{}, resp, err
	}
	var out BrandedEmailLayout
	_ = json.Unmarshal(raw, &out)
	out.Raw = raw
	return out, resp, nil
}

// UpdateBrandedEmailLayout updates the account's branded email layout
// (PATCH /api/v1/accounts/{account_id}/branded_email_layout).
// This write operation is never retried automatically on failure.
func (s *InboxesService) UpdateBrandedEmailLayout(ctx context.Context, accountID int64, in map[string]any) (BrandedEmailLayout, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return BrandedEmailLayout{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "branded_email_layout"},
		body:         in,
	}, &raw)
	if err != nil {
		return BrandedEmailLayout{}, resp, err
	}
	var out BrandedEmailLayout
	_ = json.Unmarshal(raw, &out)
	out.Raw = raw
	return out, resp, nil
}
