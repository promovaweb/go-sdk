package sheets_test

import (
	"context"
	"fmt"
	"os"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

// ExampleNewClientFromEnv demonstrates creating a client from environment variables.
func ExampleNewClientFromEnv() {
	client, err := sheets.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Println(client.Version())
}

// ExampleNewClient demonstrates sharing a composio.Client with the sheets package.
func ExampleNewClient() {
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("ak_example")),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	client, err := sheets.NewClient(base,
		sheets.WithConnectedAccountID("ca_example"),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	fmt.Println(client.Version())
	// Output:
	// 20261224_00
}

// ExampleClient_ReadRows demonstrates reading a spreadsheet range mapped by header.
func ExampleClient_ReadRows() {
	client, err := sheets.NewClientFromEnv()
	if err != nil {
		return
	}
	res, err := client.ReadRows(context.Background(), sheets.ReadRowsRequest{
		SpreadsheetID: "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms",
		Range:         "'Class Data'!A1:E10",
	})
	if err != nil {
		return
	}
	fmt.Println(len(res.Rows))
}
