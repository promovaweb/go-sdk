// Command document-upload uploads a PDF/PPTX/DOCX file to LinkedIn through
// Composio and waits until the asset reaches AVAILABLE without publishing.
//
// Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow uploading.
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main runs UploadDocumentAndWait using LINKEDIN_DOCUMENT_PATH.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "upload refused: set COMPOSIO_CONFIRM_WRITE=yes to confirm")
		os.Exit(1)
	}

	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	f, err := os.Open(os.Getenv("LINKEDIN_DOCUMENT_PATH")) //nolint:gosec // example opens a local file path chosen by the user
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = f.Close() }()

	res, err := li.UploadDocumentAndWait(context.Background(), linkedin.UploadDocumentRequest{
		Owner:       os.Getenv("LINKEDIN_AUTHOR_URN"),
		Body:        f,
		ContentType: "application/pdf",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error (document=%s status=%s): %v\n", res.DocumentURN, res.Status, err)
		os.Exit(1)
	}

	fmt.Printf("document=%s status=%s\n", res.DocumentURN, res.Status)
}
