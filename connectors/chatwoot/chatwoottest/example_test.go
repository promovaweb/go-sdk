package chatwoottest_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// ExampleNewServer demonstrates testing application code against the in-memory
// fake Chatwoot server without network access.
func ExampleNewServer() {
	srv := chatwoottest.NewServer(&testing.T{})
	client, err := srv.Client()
	if err != nil {
		panic(err)
	}
	profile, _, err := client.Profile.Get(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(profile.Name)
	// Output: Agent One
}
