package brevotest_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/brevo/brevotest"
)

// ExampleNewServer demonstrates testing code that calls the Brevo API using
// the in-memory fake server without network access.
func ExampleNewServer() {
	tb := &testing.T{}
	srv := brevotest.NewServer(tb)
	client := srv.Client(tb)

	acc, _, err := client.Account.Get(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(acc.Email)
	// Output:
	// account@brevo.example
}
