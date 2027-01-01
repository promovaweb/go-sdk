// Command watch-new-docs reads the current Google Drive changes cursor and
// lists recent changes in read-only mode. For continuous event-driven polling,
// configure the GOOGLEDRIVE_FILE_CREATED_TRIGGER trigger in Composio.
package main

import (
	"context"
	"fmt"
	"os"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// startTokenResponse decodes the starting page token returned by GetChangesStartPageToken.
type startTokenResponse struct {
	// StartPageToken is the initial cursor for ListChanges.
	StartPageToken string `json:"startPageToken"`
}

// main fetches the initial Drive changes cursor or lists changes since DRIVE_PAGE_TOKEN.
func main() {
	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx := context.Background()
	pageToken := os.Getenv("DRIVE_PAGE_TOKEN")
	if pageToken == "" {
		tokRes, _, tokErr := client.GetChangesStartPageToken(ctx, drive.GetChangesStartPageTokenParams{})
		if tokErr != nil {
			fmt.Fprintln(os.Stderr, tokErr)
			os.Exit(1)
		}
		var tok startTokenResponse
		if decErr := tokRes.Decode(&tok); decErr != nil {
			fmt.Fprintln(os.Stderr, decErr)
			os.Exit(1)
		}
		fmt.Printf("cursor inicial: %s (salve em DRIVE_PAGE_TOKEN para a proxima consulta)\n", tok.StartPageToken)
		return
	}

	changes, _, err := client.ListChanges(ctx, drive.ListChangesParams{
		PageToken: pageToken,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("alteracoes recebidas: log_id=%s bytes=%d\n", changes.LogID, len(changes.Data))
}
