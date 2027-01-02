package composiomcp_test

import (
	"context"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	composiomcp "github.com/promovaweb/go-sdk/connectors/composio/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every write,
// disconnect, and tool_execute tool surfaces every InputSchema property in its
// confirmation preview with mutation-sensitive values.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()

	ts := newFakeComposioServer()
	defer ts.Close()

	reg := composiomcp.NewAccountRegistry(composiomcp.WithCustomHosts())
	if err := reg.Register("local", composiomcp.Account{
		Alias:   "principal",
		Label:   "Conta Alice",
		APIKey:  composio.NewSecret("ak_local_test"),
		UserID:  "user_alice",
		BaseURL: ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := composiomcp.Module(
		reg,
		composiomcp.WithDisconnect(),
		composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"),
		composiomcp.WithEgressHosts("hooks.example.com"),
	)
	ctx := context.Background()

	mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_connect_link": {{
				Account: "principal",
				Arguments: map[string]any{
					"auth_config_id": "ac_gmail",
					"alias":          "Gmail Vendas",
					"callback_url":   "https://app.promovaweb.com/callback",
				},
				AlternateArguments: map[string]any{"alias": "Gmail Suporte"},
				Expect: map[string]string{
					"auth_config_id": "ac_gmail",
					"alias":          "Gmail Vendas",
					"callback_url":   "https://app.promovaweb.com/callback",
				},
			}},
			"update_connected_account": {{
				Account:            "principal",
				Arguments:          map[string]any{"connected_account_id": "ca_alice_gmail", "alias": "Gmail Financeiro"},
				AlternateArguments: map[string]any{"alias": "Gmail Diretoria"},
				Expect: map[string]string{
					"connected_account_id": "ca_alice_gmail",
					"alias":                "Gmail Financeiro",
				},
			}},
			"upsert_trigger": {{
				Account: "principal",
				Arguments: map[string]any{
					"trigger_slug":         "GMAIL_NEW_GMAIL_MESSAGE",
					"connected_account_id": "ca_alice_gmail",
					"type":                 "poll",
					"polling_interval":     10,
					"egress_url":           "https://hooks.example.com/gmail",
					"trigger_config":       map[string]any{"labelIds": "INBOX"},
				},
				AlternateArguments: map[string]any{"polling_interval": 15},
				Expect: map[string]string{
					"trigger_slug":         "GMAIL_NEW_GMAIL_MESSAGE",
					"connected_account_id": "ca_alice_gmail",
					"type":                 "poll",
					"polling_interval":     "10 min",
					"egress_url":           "https://hooks.example.com/gmail",
					"trigger_config":       "INBOX",
				},
			}},
			"update_trigger": {{
				Account: "principal",
				Arguments: map[string]any{
					"trigger_id": "trig_alice_1",
					"status":     "disable",
					"egress_url": "https://hooks.example.com/updated",
				},
				AlternateArguments: map[string]any{"status": "enable"},
				Expect: map[string]string{
					"trigger_id": "trig_alice_1",
					"status":     "disable",
					"egress_url": "https://hooks.example.com/updated",
				},
			}},
			"revoke_connected_account": {{
				Account:   "principal",
				Arguments: map[string]any{"connected_account_id": "ca_alice_gmail"},
				Expect: map[string]string{
					"connected_account_id": "ca_alice_gmail",
				},
			}},
			"delete_connected_account": {{
				Account:            "principal",
				Arguments:          map[string]any{"connected_account_id": "ca_alice_gmail", "revoke_on_delete": true},
				AlternateArguments: map[string]any{"revoke_on_delete": false},
				Expect: map[string]string{
					"connected_account_id": "ca_alice_gmail",
					"revoke_on_delete":     "Revoke tokens on delete: true",
				},
			}},
			"delete_trigger": {{
				Account:   "principal",
				Arguments: map[string]any{"trigger_id": "trig_alice_1"},
				Expect: map[string]string{
					"trigger_id": "trig_alice_1",
				},
			}},
			"execute_tool": {{
				Account: "principal",
				Arguments: map[string]any{
					"tool_slug":            "GMAIL_FETCH_EMAILS",
					"connected_account_id": "ca_alice_gmail",
					"version":              "20261216_01",
					"arguments":            map[string]any{"max_results": 5},
				},
				AlternateArguments: map[string]any{"version": "20261220_00"},
				Expect: map[string]string{
					"tool_slug":            "GMAIL_FETCH_EMAILS",
					"connected_account_id": "ca_alice_gmail",
					"version":              "20261216_01",
					"arguments":            "max_results",
				},
			}},
		},
	})
}
