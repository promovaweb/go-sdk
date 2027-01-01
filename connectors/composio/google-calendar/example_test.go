package calendar_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// ExampleNewClient demonstrates creating a Google Calendar client backed by a
// shared Composio client and calling GetCurrentUser against an in-memory HTTP
// server.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_example_1",
			Data:       json.RawMessage(`{"email":"agenda@example.com"}`),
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

	cal, err := calendar.NewClient(base,
		calendar.WithConnectedAccountID("ca_cal_example"),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	res, _, err := cal.GetCurrentUser(context.Background(), calendar.GetCurrentUserParams{})
	if err != nil {
		fmt.Println(err)
		return
	}

	var user struct {
		Email string `json:"email"`
	}
	if err := res.Decode(&user); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(user.Email)
	// Output:
	// agenda@example.com
}
