// Command markdown-to-doc creates a formatted Google Document from Markdown
// using CreateFromMarkdown.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// main creates a formatted Google Document from Markdown content.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to confirm creating a document in Google Docs")
	}

	title := strings.TrimSpace(os.Getenv("GOOGLEDOCS_TITLE"))
	if title == "" {
		title = "Pauta da Semana"
	}

	cli, err := docs.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	markdown := "# " + title + "\n\n## Objetivos\n\n- Revisar entregas da semana\n- Definir prioridades do próximo ciclo\n"
	res, _, err := cli.CreateFromMarkdown(context.Background(), docs.CreateFromMarkdownInput{
		Title:    title,
		Markdown: markdown,
	})
	if err != nil {
		log.Fatalf("create from markdown: %v", err)
	}

	fmt.Printf("Documento criado: %s\nURL: %s\nLogID: %s\n", res.DocumentID, res.URL, res.LogID)
}
