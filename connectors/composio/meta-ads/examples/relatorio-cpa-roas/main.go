// Command relatorio-cpa-roas fetches a 7-day Meta Ads performance report.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// main executes the insights report example.
func main() {
	accountID := os.Getenv("METAADS_ACCOUNT_ID")
	if accountID == "" {
		log.Fatal("defina METAADS_ACCOUNT_ID (ex.: act_123456789)")
	}
	client, err := metaads.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente: %v", err)
	}

	report, err := client.InsightsReport(context.Background(), metaads.InsightsReportRequest{
		ObjectID:   accountID,
		Level:      "campaign",
		DatePreset: "last_7d",
	})
	if err != nil {
		log.Fatalf("erro no relatório: %v", err)
	}

	fmt.Printf("Conta %s (%s, fuso %s, atribuição=%s) — %d linhas:\n",
		report.AccountID, report.Currency, report.Timezone, report.AttributionSource, len(report.Rows))
	for _, row := range report.Rows {
		spend := "n/d"
		if row.Spend != nil {
			spend = *row.Spend
		}
		fmt.Printf("- %s (%s): gasto=%s resultados=%d\n", row.CampaignName, row.CampaignID, spend, len(row.Results))
	}
}
