// Command check-placeholders reads a Google Document as plain text with
// ReadText and checks whether any {{...}} placeholders are still unfilled.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// placeholderPattern matches unfilled {{...}} template placeholders.
var placeholderPattern = regexp.MustCompile(`\{\{[^{}]+\}\}`)

// main reads a Google Document and reports any remaining template placeholders.
func main() {
	docID := strings.TrimSpace(os.Getenv("GOOGLEDOCS_DOCUMENT_ID"))
	if docID == "" {
		log.Fatal("set GOOGLEDOCS_DOCUMENT_ID with the document ID to inspect")
	}

	cli, err := docs.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	res, _, err := cli.ReadText(context.Background(), docs.ReadTextInput{
		DocumentID: docID,
	})
	if err != nil {
		log.Fatalf("read text: %v", err)
	}

	remaining := placeholderPattern.FindAllString(res.Text, -1)
	if len(remaining) == 0 {
		fmt.Printf("Documento %s pronto: nenhum marcador pendente (%d caracteres).\n", res.DocumentID, len(res.Text))
		return
	}

	fmt.Printf("Documento %s ainda possui %d marcador(es) pendente(s): %s\n",
		res.DocumentID, len(remaining), strings.Join(remaining, ", "))
}
