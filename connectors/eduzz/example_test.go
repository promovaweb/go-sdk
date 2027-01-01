package eduzz_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// ExampleNewClient demonstrates calling Accounts.Me with Bearer authentication.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"user-1","name":"Ana Silva","email":"ana@example.com"}`))
	}))
	defer srv.Close()

	client, err := eduzz.NewClient(
		eduzz.WithBaseURL(srv.URL),
		eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("eduzz_demo_token"))),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	me, _, err := client.Accounts.Me(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(me.Name, me.Email)
	// Output:
	// Ana Silva ana@example.com
}
