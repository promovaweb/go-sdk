package linkedin_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// ExampleNewClient demonstrates creating a LinkedIn client backed by a shared
// Composio client and calling GetMyInfo against an in-memory HTTP server.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_example_1",
			Data:       json.RawMessage(`{"sub":"member_123"}`),
		})
	}))
	defer srv.Close()

	base, err := composio.NewClient(
		composio.WithBaseURL(srv.URL),
		composio.WithAPIKey(composio.NewSecret("ak_example_123456")),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	li, err := linkedin.NewClient(base,
		linkedin.WithConnectedAccountID("ca_li_example"),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	res, _, err := li.GetMyInfo(context.Background(), linkedin.GetMyInfoParams{})
	if err != nil {
		fmt.Println(err)
		return
	}

	var me struct {
		Sub string `json:"sub"`
	}
	if err := res.Decode(&me); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(me.Sub)
	// Output:
	// member_123
}
