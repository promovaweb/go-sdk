package hotmart_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// ExampleNewClient demonstrates configuring a Hotmart client with a bearer
// token and calling [hotmart.UserService.Me].
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"ucode":"usr-1","name":"Ada Lovelace","email":"ada@example.com"}`))
	}))
	defer srv.Close()

	client, err := hotmart.NewClient(
		hotmart.WithBaseURL(srv.URL),
		hotmart.WithAuth(hotmart.BearerAuth(hotmart.NewSecret("demo-token"))),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	me, _, err := client.User.Me(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(me.UCode, me.Name)
	// Output:
	// usr-1 Ada Lovelace
}

// ExampleParseWebhook demonstrates validating X-HOTMART-HOTTOK and decoding a
// Hotmart Webhook v2.0.0 purchase event.
func ExampleParseWebhook() {
	hottok := hotmart.NewSecret("hottok-example")
	header := make(http.Header)
	header.Set(hotmart.DefaultWebhookHeader, "hottok-example")
	payload := []byte(`{"id":"evt-1","creation_date":1700000000000,"event":"PURCHASE_APPROVED","version":"2.0.0","data":{"product":{"id":101,"name":"Go Course"},"buyer":{"email":"ada@example.com","name":"Ada"},"purchase":{"transaction":"HP123","status":"APPROVED","price":{"value":197.00,"currency_value":"BRL"}}}}`)

	ev, err := hotmart.ParseWebhook(payload, header, hottok)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	data, err := ev.PurchaseData()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(ev.Event, data.Purchase.Transaction, data.Purchase.Price.Value, data.Purchase.Price.CurrencyValue)
	// Output:
	// PURCHASE_APPROVED HP123 197.00 BRL
}
