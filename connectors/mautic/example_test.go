package mautic_test

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	"github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
)

// ExampleNewClient demonstrates constructing a Client with Basic Auth and
// fetching the authenticated user via Users.Self.
func ExampleNewClient() {
	srv := mautictest.NewServer()
	defer srv.Close()

	client, err := mautic.NewClient(
		mautic.WithBaseURL(srv.URL()),
		mautic.WithAuth(mautic.BasicAuth("mautic-user", mautic.NewSecret("mautic-pass"))),
	)
	if err != nil {
		panic(err)
	}

	user, resp, err := client.Users.Self(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(user.Username, resp.ServerVersion)
	// Output:
	// admin 7.3.0
}

// ExampleContactsService_Update demonstrates updating a contact with PATCH
// including an instance custom field.
func ExampleContactsService_Update() {
	srv := mautictest.NewServer()
	defer srv.Close()

	client, err := srv.Client()
	if err != nil {
		panic(err)
	}

	contact, _, err := client.Contacts.Update(context.Background(), 1, mautic.ContactInput{
		FirstName:    new("Ada"),
		Tags:         []string{"vip", "-trial"},
		CustomFields: map[string]any{"custom_plan": "pro"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(contact.ID, contact.Fields.String("custom_plan"))
	// Output:
	// 1 pro
}
