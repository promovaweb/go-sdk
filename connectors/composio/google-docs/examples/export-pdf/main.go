// Command export-pdf exports a Google Document as PDF using ExportPDF and
// writes the decoded bytes locally when returned inline.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// main exports a Google Document as PDF and writes it locally when inline.
func main() {
	docID := strings.TrimSpace(os.Getenv("GOOGLEDOCS_DOCUMENT_ID"))
	if docID == "" {
		log.Fatal("set GOOGLEDOCS_DOCUMENT_ID with the document ID to export")
	}

	outFile := filepath.Base(strings.TrimSpace(os.Getenv("GOOGLEDOCS_PDF_OUT")))
	if outFile == "" || outFile == "." || outFile == string(filepath.Separator) {
		outFile = "documento.pdf"
	}

	cli, err := docs.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	out, err := os.OpenFile(outFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) //nolint:gosec // outFile is restricted to filepath.Base.
	if err != nil {
		log.Fatalf("create pdf file: %v", err)
	}
	defer func() { _ = out.Close() }()

	res, _, err := cli.ExportPDFTo(context.Background(), docs.ExportPDFInput{
		DocumentID: docID,
		Filename:   outFile,
	}, out)
	if err != nil {
		log.Fatalf("export pdf: %v", err)
	}

	fmt.Printf("PDF salvo em %s (%d bytes, LogID=%s)\n", outFile, res.BytesWritten, res.LogID)
}
