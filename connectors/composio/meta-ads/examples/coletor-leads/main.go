// Command coletor-leads downloads paginated leads from a Meta Leadgen Form.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// main executes the lead collector example.
func main() {
	formID := os.Getenv("METAADS_LEAD_FORM_ID")
	if formID == "" {
		log.Fatal("defina METAADS_LEAD_FORM_ID com o ID do formulário ou anúncio de leads")
	}
	client, err := metaads.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente: %v", err)
	}

	res, err := client.FetchLeads(context.Background(), metaads.FetchLeadsRequest{
		SourceObjectID: formID,
		MaxPages:       5,
	})
	if err != nil {
		log.Fatalf("erro ao listar leads: %v", err)
	}
	// LeadsResult.String() mascara automaticamente os dados pessoais dos leads.
	fmt.Println(res.String())
}
