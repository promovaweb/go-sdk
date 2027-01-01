package supabase_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// ExampleNewManagementClient demonstrates listing projects using the Supabase
// Management API.
func ExampleNewManagementClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":"abcdefghijklmnopqrst","organization_id":"org_1","name":"Production","region":"sa-east-1","status":"ACTIVE_HEALTHY","created_at":"2027-01-01T00:00:00Z"}]`))
	}))
	defer srv.Close()

	mgmt, err := supabase.NewManagementClient(
		supabase.WithBaseURL(srv.URL),
		supabase.WithAccessToken(supabase.NewSecret("sbp_example_token")),
		supabase.WithTimeout(5*time.Second),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	projects, _, err := mgmt.Projects.ListProjects(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(projects[0].ID, projects[0].Name)
	// Output:
	// abcdefghijklmnopqrst Production
}

// ExampleSendQueueMessage demonstrates enqueuing and reading a typed message
// from a Supabase Queue exposed via pgmq_public.
func ExampleSendQueueMessage() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/v1/rpc/send":
			_, _ = w.Write([]byte(`42`))
		case "/rest/v1/rpc/read":
			_, _ = w.Write([]byte(`[{"msg_id":42,"read_ct":1,"enqueued_at":"2027-01-01T00:00:00Z","vt":"2027-01-01T00:00:30Z","message":{"order_id":"ord_99"}}]`))
		}
	}))
	defer srv.Close()

	queues, err := supabase.NewQueuesClient(
		supabase.WithProjectURL(srv.URL),
		supabase.WithAPIKey(supabase.NewSecret("sb_secret_example_key")),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	type orderJob struct {
		OrderID string `json:"order_id"`
	}

	id, _, err := supabase.SendQueueMessage(context.Background(), queues, "orders", orderJob{OrderID: "ord_99"}, 0)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	msgs, _, err := supabase.ReadQueueMessages[orderJob](context.Background(), queues, "orders", 30, 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(id, msgs[0].Message.OrderID, msgs[0].ReadCt)
	// Output:
	// 42 ord_99 1
}

// ExampleFunctionsClient_InvokeJSON demonstrates invoking a Supabase Edge
// Function and decoding a JSON response.
func ExampleFunctionsClient_InvokeJSON() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"greeting":"hello"}`))
	}))
	defer srv.Close()

	fns, err := supabase.NewFunctionsClient(
		supabase.WithProjectURL(srv.URL),
		supabase.WithAPIKey(supabase.NewSecret("sb_publishable_example_key")),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var out struct {
		Greeting string `json:"greeting"`
	}
	if _, err := fns.InvokeJSON(context.Background(), "hello-world", &supabase.InvokeOptions{
		Body: map[string]string{"name": "world"},
	}, &out); err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(out.Greeting)
	// Output:
	// hello
}
