package chatwoot_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// TestSecretStructRedactionAcrossAllTypes verifies that every SDK struct
// holding a Secret field never exposes the underlying value in %v, %+v, %#v,
// slog JSON output, or local json.Marshal output.
func TestSecretStructRedactionAcrossAllTypes(t *testing.T) {
	t.Parallel()

	sentinels := []string{
		"sec_agent_bot_tok",
		"sec_inbox_hmac",
		"sec_wa_api_key",
		"sec_wa_app_sec",
		"sec_sms_cli_sec",
		"sec_imap_pass",
		"sec_smtp_pass",
		"sec_line_sec",
		"sec_line_tok",
		"sec_tg_bot_tok",
		"sec_profile_acc_tok",
		"sec_profile_pubsub",
		"sec_profile_hmac",
		"sec_profile_pw_new",
		"sec_profile_pw_conf",
		"sec_profile_pw_curr",
		"sec_profile_nested_pw",
		"sec_plat_user_tok",
		"sec_plat_user_pubsub",
		"sec_plat_user_hmac",
		"sec_plat_create_pw",
		"sec_plat_update_pw",
		"sec_plat_tok_acc",
		"sec_plat_tok_pubsub",
		"sec_pub_contact_pubsub",
		"sec_webhook_hmac",
	}

	updPw := chatwoot.NewSecret("sec_plat_update_pw")
	provCfg := &chatwoot.InboxProviderConfig{
		APIKey:       chatwoot.NewSecret("sec_wa_api_key"),
		AppSecret:    chatwoot.NewSecret("sec_wa_app_sec"),
		ClientSecret: chatwoot.NewSecret("sec_sms_cli_sec"),
	}
	chanCfg := &chatwoot.InboxChannelConfig{
		Type:              "email",
		IMAPPassword:      chatwoot.NewSecret("sec_imap_pass"),
		SMTPPassword:      chatwoot.NewSecret("sec_smtp_pass"),
		LineChannelSecret: chatwoot.NewSecret("sec_line_sec"),
		LineChannelToken:  chatwoot.NewSecret("sec_line_tok"),
		BotToken:          chatwoot.NewSecret("sec_tg_bot_tok"),
		ProviderConfig:    provCfg,
	}

	cases := []struct {
		name string
		val  any
	}{
		{"AgentBot", chatwoot.AgentBot{ID: 1, AccessToken: chatwoot.NewSecret("sec_agent_bot_tok")}},
		{"Inbox", chatwoot.Inbox{ID: 1, HMACToken: chatwoot.NewSecret("sec_inbox_hmac")}},
		{"InboxProviderConfig", *provCfg},
		{"InboxChannelConfig", *chanCfg},
		{"InboxCreate", chatwoot.InboxCreate{Name: "Mail", Channel: chanCfg}},
		{"InboxUpdate", chatwoot.InboxUpdate{Channel: chanCfg}},
		{"Profile", chatwoot.Profile{
			ID:             1,
			AccessToken:    chatwoot.NewSecret("sec_profile_acc_tok"),
			PubSubToken:    chatwoot.NewSecret("sec_profile_pubsub"),
			HMACIdentifier: chatwoot.NewSecret("sec_profile_hmac"),
		}},
		{"ProfileUpdate", chatwoot.ProfileUpdate{
			Password:             chatwoot.NewSecret("sec_profile_pw_new"),
			PasswordConfirmation: chatwoot.NewSecret("sec_profile_pw_conf"),
			CurrentPassword:      chatwoot.NewSecret("sec_profile_pw_curr"),
			Profile: &chatwoot.ProfileUpdate{
				Password: chatwoot.NewSecret("sec_profile_nested_pw"),
			},
		}},
		{"PlatformUser", chatwoot.PlatformUser{
			ID:             2,
			AccessToken:    chatwoot.NewSecret("sec_plat_user_tok"),
			PubSubToken:    chatwoot.NewSecret("sec_plat_user_pubsub"),
			HMACIdentifier: chatwoot.NewSecret("sec_plat_user_hmac"),
		}},
		{"PlatformUserCreate", chatwoot.PlatformUserCreate{Name: "U", Email: "u@example.com", Password: chatwoot.NewSecret("sec_plat_create_pw")}},
		{"PlatformUserUpdate", chatwoot.PlatformUserUpdate{Password: &updPw}},
		{"PlatformUserToken", chatwoot.PlatformUserToken{AccessToken: chatwoot.NewSecret("sec_plat_tok_acc")}},
		{"PlatformUserTokenUser", chatwoot.PlatformUserTokenUser{PubSubToken: chatwoot.NewSecret("sec_plat_tok_pubsub")}},
		{"PublicContact", chatwoot.PublicContact{ID: 3, PubSubToken: chatwoot.NewSecret("sec_pub_contact_pubsub")}},
		{"Webhook", chatwoot.Webhook{ID: 4, Secret: chatwoot.NewSecret("sec_webhook_hmac")}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var logBuf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
			logger.Info("secret-audit", "value", tc.val)

			rawJSON, err := json.Marshal(tc.val)
			if err != nil {
				t.Fatalf("json.Marshal(%s): %v", tc.name, err)
			}

			outputs := map[string]string{
				"%v":           fmt.Sprintf("%v", tc.val),
				"%+v":          fmt.Sprintf("%+v", tc.val),
				"%#v":          fmt.Sprintf("%#v", tc.val),
				"slog":         logBuf.String(),
				"json.Marshal": string(rawJSON),
			}
			for formatName, out := range outputs {
				for _, s := range sentinels {
					if strings.Contains(out, s) {
						t.Fatalf("%s leaked %q via %s: %s", tc.name, s, formatName, out)
					}
				}
			}
		})
	}
}

// TestSecretFieldsTransmittedOnWire verifies that every request struct with
// Secret fields reveals the real credential values only in the HTTP request
// body received by the server.
func TestSecretFieldsTransmittedOnWire(t *testing.T) {
	t.Parallel()

	captured := make(map[string]map[string]any)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var decoded map[string]any
		_ = json.Unmarshal(body, &decoded)
		captured[r.Method+" "+r.URL.Path] = decoded
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"ok"}`))
	}))
	defer srv.Close()

	app, err := chatwoot.NewClient(chatwoot.WithBaseURL(srv.URL), chatwoot.WithBearerToken(chatwoot.NewSecret("tok")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	plat, err := chatwoot.NewPlatformClient(chatwoot.WithBaseURL(srv.URL), chatwoot.WithBearerToken(chatwoot.NewSecret("ptok")))
	if err != nil {
		t.Fatalf("NewPlatformClient: %v", err)
	}
	ctx := context.Background()

	// 1. Profile.Update with top-level and nested Secret passwords.
	_, _, err = app.Profile.Update(ctx, chatwoot.ProfileUpdate{
		Name:                 new("Agent"),
		Password:             chatwoot.NewSecret("new-pw-123"),
		PasswordConfirmation: chatwoot.NewSecret("new-pw-123"),
		CurrentPassword:      chatwoot.NewSecret("old-pw-456"),
		Profile: &chatwoot.ProfileUpdate{
			Password: chatwoot.NewSecret("nested-pw-789"),
		},
	})
	if err != nil {
		t.Fatalf("Profile.Update: %v", err)
	}
	profWire := captured["PUT /api/v1/profile"]
	nestedWire, _ := profWire["profile"].(map[string]any)
	if profWire["password"] != "new-pw-123" ||
		profWire["password_confirmation"] != "new-pw-123" ||
		profWire["current_password"] != "old-pw-456" ||
		nestedWire["password"] != "nested-pw-789" {
		t.Fatalf("unexpected PUT /api/v1/profile wire payload: %v", profWire)
	}

	// 2. Inboxes.Create and Inboxes.Update with Secret channel/provider credentials.
	ch := &chatwoot.InboxChannelConfig{
		Type:              "email",
		IMAPPassword:      chatwoot.NewSecret("imap-wire-pw"),
		SMTPPassword:      chatwoot.NewSecret("smtp-wire-pw"),
		LineChannelSecret: chatwoot.NewSecret("line-wire-sec"),
		LineChannelToken:  chatwoot.NewSecret("line-wire-tok"),
		BotToken:          chatwoot.NewSecret("tg-wire-tok"),
		ProviderConfig: &chatwoot.InboxProviderConfig{
			APIKey:       chatwoot.NewSecret("wa-wire-key"),
			AppSecret:    chatwoot.NewSecret("wa-wire-app"),
			ClientSecret: chatwoot.NewSecret("sms-wire-sec"),
		},
	}
	if _, _, err = app.Inboxes.Create(ctx, 1, chatwoot.InboxCreate{Name: "Mail", Channel: ch}); err != nil {
		t.Fatalf("Inboxes.Create: %v", err)
	}
	if _, _, err = app.Inboxes.Update(ctx, 1, 1, chatwoot.InboxUpdate{Channel: ch}); err != nil {
		t.Fatalf("Inboxes.Update: %v", err)
	}
	for _, key := range []string{"POST /api/v1/accounts/1/inboxes", "PATCH /api/v1/accounts/1/inboxes/1"} {
		wireCh, _ := captured[key]["channel"].(map[string]any)
		wireProv, _ := wireCh["provider_config"].(map[string]any)
		if wireCh["imap_password"] != "imap-wire-pw" ||
			wireCh["smtp_password"] != "smtp-wire-pw" ||
			wireCh["line_channel_secret"] != "line-wire-sec" ||
			wireCh["line_channel_token"] != "line-wire-tok" ||
			wireCh["bot_token"] != "tg-wire-tok" ||
			wireProv["api_key"] != "wa-wire-key" ||
			wireProv["app_secret"] != "wa-wire-app" ||
			wireProv["client_secret"] != "sms-wire-sec" {
			t.Fatalf("unexpected %s wire channel payload: %v", key, wireCh)
		}
	}

	// 3. Platform.Users.Create and Platform.Users.Update with Secret password.
	if _, _, err = plat.Users.Create(ctx, chatwoot.PlatformUserCreate{
		Name:     "Admin",
		Email:    "admin@example.com",
		Password: chatwoot.NewSecret("plat-create-pw"),
	}); err != nil {
		t.Fatalf("Platform.Users.Create: %v", err)
	}
	updSecret := chatwoot.NewSecret("plat-update-pw")
	if _, _, err = plat.Users.Update(ctx, 1, chatwoot.PlatformUserUpdate{Password: &updSecret}); err != nil {
		t.Fatalf("Platform.Users.Update: %v", err)
	}
	if captured["POST /platform/api/v1/users"]["password"] != "plat-create-pw" {
		t.Fatalf("unexpected Platform.Users.Create password: %v", captured["POST /platform/api/v1/users"])
	}
	if captured["PATCH /platform/api/v1/users/1"]["password"] != "plat-update-pw" {
		t.Fatalf("unexpected Platform.Users.Update password: %v", captured["PATCH /platform/api/v1/users/1"])
	}
}
