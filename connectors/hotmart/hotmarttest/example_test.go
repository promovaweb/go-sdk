package hotmarttest_test

import (
	"context"
	"fmt"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
	"github.com/promovaweb/go-sdk/connectors/hotmart/hotmarttest"
)

// ExampleNewServer demonstrates testing code against the in-memory fake Hotmart
// server without network access.
func ExampleNewServer() {
	var t testing.T
	srv := hotmarttest.NewServer(&t)
	defer srv.Close()

	client := srv.Client()
	me, _, err := client.User.Me(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(me.UCode, me.Name)
	// Output:
	// usr-1 Ada Lovelace
}

// ExampleWebhookHeaders demonstrates building an X-HOTMART-HOTTOK header and
// verifying a webhook payload with [hotmart.ParseWebhook].
func ExampleWebhookHeaders() {
	hottok := hotmart.NewSecret("hottok_example")
	payload := []byte(`{"id":"evt-1","creation_date":1700000000000,"event":"PURCHASE_APPROVED","version":"2.0.0","data":{"product":{"id":101,"name":"Course"}}}`)

	header := hotmarttest.WebhookHeaders(hottok)
	ev, err := hotmart.ParseWebhook(payload, header, hottok)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(ev.ID, ev.Event)
	// Output:
	// evt-1 PURCHASE_APPROVED
}
