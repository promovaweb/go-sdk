// Command profile fetches the authenticated LinkedIn member profile via
// Composio using environment variables.
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main prints the authenticated LinkedIn profile payload returned by GetMyInfo.
func main() {
	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	res, _, err := li.GetMyInfo(context.Background(), linkedin.GetMyInfoParams{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
