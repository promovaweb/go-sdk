// Command simulador-publico estimates reach for a Meta Ads targeting spec.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// main executes the audience reach estimation example.
func main() {
	accountID := os.Getenv("METAADS_ACCOUNT_ID")
	if accountID == "" {
		log.Fatal("defina METAADS_ACCOUNT_ID (ex.: act_123456789)")
	}
	client, err := metaads.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente: %v", err)
	}

	targeting := json.RawMessage(`{"geo_locations":{"countries":["BR"]},"age_min":25,"age_max":45}`)
	res, _, err := client.EstimateTargetingReach(context.Background(), metaads.EstimateTargetingReachParams{
		AdAccountID:   accountID,
		TargetingSpec: targeting,
	})
	if err != nil {
		log.Fatalf("erro ao estimar alcance: %v", err)
	}
	fmt.Printf("Estimativa (log_id=%s): %s\n", res.LogID, string(res.Data))
}
