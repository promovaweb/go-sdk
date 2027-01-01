package notion_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// ExampleNewClient demonstrates creating a Notion client from an existing
// Composio base client.
func ExampleNewClient() {
	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("demo-key")))
	if err != nil {
		panic(err)
	}
	client, err := notion.NewClient(base, notion.WithConnectedAccountID("ca_demo"))
	if err != nil {
		panic(err)
	}
	fmt.Println(client.Version())
	// Output: 20261211_00
}

// ExampleClient_Search demonstrates searching Notion pages against a fake
// Composio server.
func ExampleClient_Search() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_ex","data":{"results":[{"id":"pg-1","object":"page","url":"https://notion.so/pg-1","properties":{"Name":{"type":"title","title":[{"plain_text":"Roadmap"}]}}}],"has_more":false}}`))
	}))
	defer srv.Close()

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("demo-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		panic(err)
	}
	client, err := notion.NewClient(base)
	if err != nil {
		panic(err)
	}

	res, _, err := client.Search(context.Background(), notion.SearchInput{
		Query:      "Roadmap",
		ObjectType: "page",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d %s\n", len(res.Items), res.Items[0].Title)
	// Output: 1 Roadmap
}
