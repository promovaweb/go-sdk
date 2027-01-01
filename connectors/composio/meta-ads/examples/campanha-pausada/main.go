// Command campanha-pausada creates a paused campaign and previews activation.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// main executes the paused campaign and activation dry-run example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("operação de escrita: defina COMPOSIO_CONFIRM_WRITE=yes para criar campanha pausada")
	}
	accountID := os.Getenv("METAADS_ACCOUNT_ID")
	if accountID == "" {
		log.Fatal("defina METAADS_ACCOUNT_ID (ex.: act_123456789)")
	}
	client, err := metaads.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente: %v", err)
	}

	budget, err := metaads.NewMoney(5000, "BRL")
	if err != nil {
		log.Fatalf("orçamento inválido: %v", err)
	}
	res, err := client.CreatePausedCampaign(context.Background(), metaads.CreatePausedCampaignRequest{
		AccountID: accountID,
		Campaign: metaads.PausedCampaignSpec{
			Name:        "Campanha Rascunho Seguro",
			Objective:   "OUTCOME_TRAFFIC",
			DailyBudget: &budget,
		},
		AdSet: &metaads.PausedAdSetSpec{
			Name:             "Conjunto Brasil",
			Targeting:        json.RawMessage(`{"geo_locations":{"countries":["BR"]}}`),
			BillingEvent:     "IMPRESSIONS",
			OptimizationGoal: "LINK_CLICKS",
		},
	})
	if err != nil {
		log.Fatalf("erro ao criar campanha pausada: %v", err)
	}
	fmt.Printf("Criada em %s: campaign_id=%s adset_id=%s (%s)\n", res.Status, res.CampaignID, res.AdSetID, res.Currency)

	preview, err := client.ActivateObject(context.Background(), metaads.ActivateObjectRequest{
		ObjectID:   res.CampaignID,
		ObjectType: "CAMPAIGN",
		AccountID:  res.AccountID,
		DryRun:     true,
	})
	if err != nil {
		log.Fatalf("erro na prévia de ativação: %v", err)
	}
	fmt.Printf("Prévia de ativação: %d conjuntos, %d itens que gastariam, %d pausados\n",
		len(preview.ChildAdSets), len(preview.WillSpendIDs), len(preview.PausedChildren))
}
