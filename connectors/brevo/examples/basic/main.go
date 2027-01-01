// Command basic demonstrates creating a Brevo [brevo.Client] from environment
// variables, reading account info, listing contacts, and optionally sending a
// transactional email only when BREVO_CONFIRM_SEND=true is explicitly set.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// main runs the basic example with signal-aware cancellation.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "basic example failed: %v\n", err)
		os.Exit(1)
	}
}

// run reads account info and contacts, and sends a test transactional email
// only when BREVO_CONFIRM_SEND=true is set explicitly.
func run(ctx context.Context) error {
	client, err := brevo.NewClientFromEnv()
	if err != nil {
		return err
	}

	acc, _, err := client.Account.Get(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "account: %s (%s)\n", acc.CompanyName, acc.Email)

	limit := int64(10)
	for contact, err := range client.Contacts.All(ctx, &brevo.ContactsListOptions{Limit: &limit}) {
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "contact %d: %s\n", contact.ID, contact.Email)
	}

	if !strings.EqualFold(strings.TrimSpace(os.Getenv("BREVO_CONFIRM_SEND")), "true") {
		fmt.Fprintln(os.Stdout, "skipping email send (set BREVO_CONFIRM_SEND=true to confirm sending)")
		return nil
	}

	res, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
		IdempotencyKey: "example-welcome-001",
		Subject:        "Hello from brevo-sdk-go",
		HTMLContent:    "<p>Hello from brevo-sdk-go</p>",
		Sender: &brevo.EmailSender{
			Name:  "Example Sender",
			Email: os.Getenv("BREVO_SENDER_EMAIL"),
		},
		To: []brevo.EmailRecipient{
			{Email: os.Getenv("BREVO_RECIPIENT_EMAIL"), Name: "Test Recipient"},
		},
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "sent message: %s\n", res.MessageID)
	return nil
}
