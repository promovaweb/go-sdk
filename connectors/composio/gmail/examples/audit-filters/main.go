// Command audit-filters lists all active Gmail filters and forwarding
// addresses in the connected account for security auditing.
package main

import (
	"context"
	"fmt"
	"os"

	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// main lists active filters and forwarding addresses.
func main() {
	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	filters, _, err := cli.ListFilters(ctx, gmail.ListFiltersParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("filters (log_id=%s): %s\n", filters.LogID, string(filters.Data))

	forwarding, _, err := cli.ListForwardingAddresses(ctx, gmail.ListForwardingAddressesParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("forwarding addresses (log_id=%s): %s\n", forwarding.LogID, string(forwarding.Data))
}
