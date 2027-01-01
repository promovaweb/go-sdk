// Command backup-from-url uploads a remote file URL directly into a Google
// Drive folder using GOOGLEDRIVE_UPLOAD_FROM_URL.
//
// Set COMPOSIO_CONFIRM_WRITE=yes, DRIVE_SOURCE_URL, DRIVE_FILE_NAME, and
// optionally DRIVE_FOLDER_ID before running.
package main

import (
	"context"
	"fmt"
	"os"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

// main uploads a remote URL directly into Google Drive when COMPOSIO_CONFIRM_WRITE=yes.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "defina COMPOSIO_CONFIRM_WRITE=yes para enviar o backup ao Drive")
		os.Exit(2)
	}

	sourceURL := os.Getenv("DRIVE_SOURCE_URL")
	fileName := os.Getenv("DRIVE_FILE_NAME")
	if sourceURL == "" || fileName == "" {
		fmt.Fprintln(os.Stderr, "defina DRIVE_SOURCE_URL e DRIVE_FILE_NAME")
		os.Exit(2)
	}

	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := client.UploadFromURL(context.Background(), drive.UploadFromURLParams{
		Name:           fileName,
		SourceURL:      sourceURL,
		ParentFolderID: os.Getenv("DRIVE_FOLDER_ID"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("backup concluido: log_id=%s\n", res.LogID)
}
