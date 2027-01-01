// Command basic demonstrates creating, reading, updating, and archiving a
// HubSpot contact using the hubspot-sdk-go client.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// main runs the basic CRM contacts example against HUBSPOT_ACCESS_TOKEN.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run creates, fetches, updates, and archives a contact using NewClientFromEnv.
func run(ctx context.Context, out io.Writer) error {
	client, err := hubspot.NewClientFromEnv()
	if err != nil {
		return err
	}

	contact, _, err := client.Contacts.Create(ctx, hubspot.CreateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{
			"email":     "ada@example.test",
			"firstname": "Ada",
			"lastname":  "Lovelace",
		}),
	})
	if err != nil {
		return err
	}

	updated, _, err := client.Contacts.Update(ctx, contact.ID, hubspot.UpdateObjectParams{
		Properties: hubspot.NewProperties(map[string]string{
			"jobtitle": "Engineer",
		}),
	})
	if err != nil {
		return err
	}

	fetched, _, err := client.Contacts.Get(ctx, updated.ID, hubspot.ObjectGetParams{
		Properties: []string{"email", "firstname", "jobtitle"},
	})
	if err != nil {
		return err
	}

	email, _ := fetched.Properties.String("email")
	_, _ = fmt.Fprintf(out, "contact %s (%s)\n", fetched.ID, email)

	_, err = client.Contacts.Archive(ctx, fetched.ID)
	return err
}
