// Command oauth2 demonstrates configuring Hotmart OAuth 2.0 client credentials
// explicitly and iterating over sales history.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// stdOut is the destination for example output; overridden in tests.
var stdOut io.Writer = os.Stdout

// errOut is the destination for fatal error messages; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on fatal errors; overridden in tests.
var exitFunc = os.Exit

// main runs the OAuth 2.0 Hotmart SDK example.
func main() {
	if err := run(context.Background(), stdOut,
		os.Getenv("HOTMART_TOKEN_URL"),
		os.Getenv("HOTMART_BASE_URL"),
		os.Getenv("HOTMART_CLIENT_ID"),
		os.Getenv("HOTMART_CLIENT_SECRET"),
	); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		exitFunc(1)
	}
}

// run exchanges OAuth 2.0 client credentials and iterates over sales history.
func run(ctx context.Context, out io.Writer, tokenURL, baseURL, clientID, clientSecret string, extra ...hotmart.Option) error {
	src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
		TokenURL:     tokenURL,
		ClientID:     clientID,
		ClientSecret: hotmart.NewSecret(clientSecret),
	})
	if err != nil {
		return err
	}
	opts := []hotmart.Option{hotmart.WithAuth(hotmart.TokenAuth(src))}
	if baseURL != "" {
		opts = append(opts, hotmart.WithBaseURL(baseURL))
	}
	opts = append(opts, extra...)
	client, err := hotmart.NewClient(opts...)
	if err != nil {
		return err
	}
	for item, err := range client.Sales.AllHistory(ctx, hotmart.SalesHistoryOptions{}) {
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(out, "sale=%s status=%s\n", item.Purchase.Transaction, item.Purchase.Status)
	}
	return nil
}
