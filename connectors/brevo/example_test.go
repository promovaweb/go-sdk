package brevo_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// ExampleNewClient demonstrates configuring a [brevo.Client] and reading
// account details from a local test server.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-key") != "xkeysib-example" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"email":"ops@brevo.example","companyName":"Example Co"}`))
	}))
	defer srv.Close()

	client, err := brevo.NewClient(
		brevo.WithBaseURL(srv.URL),
		brevo.WithAPIKey(brevo.NewSecret("xkeysib-example")),
		brevo.WithRetry(brevo.NoRetry()),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	acc, _, err := client.Account.Get(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(acc.CompanyName)
	// Output:
	// Example Co
}

// ExampleParseWebhook demonstrates verifying a Brevo webhook request with a
// Bearer token and decoding the typed event.
func ExampleParseWebhook() {
	token := brevo.NewSecret("webhook-bearer-token")
	header := http.Header{}
	header.Set("Authorization", "Bearer "+token.Reveal())
	payload := []byte(`{"event":"delivered","email":"reader@brevo.example","message-id":"<msg-1@brevo.example>"}`)

	ev, err := brevo.ParseWebhook(payload, header, brevo.WithWebhookBearerToken(token))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(ev.Event, ev.MessageID)
	// Output:
	// delivered <msg-1@brevo.example>
}
