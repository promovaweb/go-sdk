package mautictest_test

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// ExampleNewServer demonstrates creating a strict fake Mautic server and
// calling client.Users.Self without external network access.
func ExampleNewServer() {
	srv := mautictest.NewServer()
	defer srv.Close()

	client, err := srv.Client()
	if err != nil {
		panic(err)
	}
	user, _, err := client.Users.Self(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(user.Username)
	// Output:
	// admin
}
