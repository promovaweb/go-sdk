package hubspot_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// ExampleNewClient demonstrates creating a HubSpot client and fetching a contact.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"id":"501","properties":{"email":"ada@example.test","firstname":"Ada"}}`)
	}))
	defer srv.Close()

	client, err := hubspot.NewClient(
		hubspot.WithBaseURL(srv.URL),
		hubspot.WithAccessToken(hubspot.NewSecret("pat-na1-example")),
	)
	if err != nil {
		return
	}

	contact, _, err := client.Contacts.Get(context.Background(), "501", hubspot.ObjectGetParams{
		Properties: []string{"email", "firstname"},
	})
	if err != nil {
		if errors.Is(err, hubspot.ErrNotFound) {
			fmt.Println("not found")
		}
		return
	}
	email, _ := contact.Properties.String("email")
	fmt.Println(contact.ID, email)
	// Output: 501 ada@example.test
}
