package drive_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// ExampleNewClient demonstrates creating a Google Drive client and running a search.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"files":[{"id":"file_1","name":"Relatorio.pdf"}]},"log_id":"log_ex"}`))
	}))
	defer srv.Close()

	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("example-key")),
		composio.WithBaseURL(srv.URL),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	client, err := drive.NewClient(base, drive.WithConnectedAccountID("ca_drive_example"))
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := client.Search(context.Background(), drive.SearchRequest{Query: "Relatorio"})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("found=%d first=%s\n", len(res.Files), res.Files[0].Name)
	// Output:
	// found=1 first=Relatorio.pdf
}
