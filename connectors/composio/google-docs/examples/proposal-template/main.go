// Command proposal-template copies a Google Docs template and fills
// {{cliente}}, {{valor}}, and {{prazo}} placeholders using FillTemplate.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// main copies a Google Docs template and fills its placeholders.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to confirm copying and editing a document in Google Docs")
	}

	templateID := strings.TrimSpace(os.Getenv("GOOGLEDOCS_TEMPLATE_ID"))
	if templateID == "" {
		log.Fatal("set GOOGLEDOCS_TEMPLATE_ID with the source template document ID")
	}

	title := strings.TrimSpace(os.Getenv("GOOGLEDOCS_TITLE"))
	if title == "" {
		title = "Proposta Comercial - Exemplo"
	}

	cli, err := docs.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	res, _, err := cli.FillTemplate(context.Background(), docs.FillTemplateInput{
		TemplateID: templateID,
		Title:      title,
		Values: map[string]string{
			"cliente": "Empresa Exemplo",
			"valor":   "R$ 12.000,00",
			"prazo":   "30 dias",
		},
	})
	if err != nil && !errors.Is(err, docs.ErrPlaceholdersUnmatched) {
		log.Fatalf("fill template: %v", err)
	}

	fmt.Printf("Documento gerado: %s\nURL: %s\n", res.DocumentID, res.URL)
	for k, n := range res.Replaced {
		fmt.Printf("  %s -> %d ocorrência(s)\n", k, n)
	}
	if len(res.Unmatched) > 0 {
		fmt.Printf("Aviso: marcadores não encontrados: %s\n", strings.Join(res.Unmatched, ", "))
	}
}
