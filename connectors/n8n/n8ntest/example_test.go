package n8ntest_test

import (
	"context"
	"fmt"
	"testing"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
	"github.com/promovaweb/go-sdk/connectors/n8n/n8ntest"
)

// ExampleNewServer demonstrates testing application code against a local fake
// n8n server without network calls or live credentials.
func ExampleNewServer() {
	var t testing.T
	srv := n8ntest.NewServer(&t, n8ntest.WithWorkflows(n8n.Workflow{
		ID:   "wf_1",
		Name: "Daily Sync",
	}))
	defer srv.Close()

	client := srv.Client()
	wf, _, err := client.Workflows.Get(context.Background(), "wf_1", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(wf.Name)
	// Output:
	// Daily Sync
}
