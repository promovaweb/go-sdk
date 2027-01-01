package hubspottest_test

import (
	"context"
	"fmt"
	"testing"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	"github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
)

// ExampleNewServer demonstrates testing HubSpot integrations with hubspottest.
func ExampleNewServer() {
	var t testing.T
	srv := hubspottest.NewServer(&t)
	defer srv.Close()

	srv.AddObject("contacts", hubspot.Object{
		ID:         "501",
		Properties: hubspot.NewProperties(map[string]string{"email": "ada@example.test"}),
	})

	client := srv.Client()
	contact, _, err := client.Contacts.Get(context.Background(), "501", hubspot.ObjectGetParams{})
	if err != nil {
		return
	}
	email, _ := contact.Properties.String("email")
	fmt.Println(contact.ID, email)
	// Output: 501 ada@example.test
}
