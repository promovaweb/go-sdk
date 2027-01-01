// Command vacation-mode inspects the current Gmail out-of-office responder and
// optionally enables it with explicit dates when COMPOSIO_CONFIRM_WRITE=yes.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// main reads current vacation settings and optionally updates them.
func main() {
	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	current, _, err := cli.GetVacationSettings(ctx, gmail.GetVacationSettingsParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("current vacation settings (log_id=%s): %s\n", current.LogID, string(current.Data))

	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Println("dry-run: set COMPOSIO_CONFIRM_WRITE=yes to enable vacation responder")
		return
	}

	enable := true
	restrictContacts := true
	updated, _, err := cli.UpdateVacationSettings(ctx, gmail.UpdateVacationSettingsParams{
		EnableAutoReply:       &enable,
		ResponseSubject:       "Out of office",
		ResponseBodyPlainText: "Thanks for your email. I am out of office and will reply upon return.",
		StartTime:             strings.TrimSpace(os.Getenv("GMAIL_VACATION_START_MS")),
		EndTime:               strings.TrimSpace(os.Getenv("GMAIL_VACATION_END_MS")),
		RestrictToContacts:    &restrictContacts,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("updated vacation settings (log_id=%s)\n", updated.LogID)
}
