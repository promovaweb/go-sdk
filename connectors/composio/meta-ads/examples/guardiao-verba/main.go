// Command guardiao-verba pauses a Meta Ad safely with PauseObject.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// main executes the pause ad example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("operação de escrita: defina COMPOSIO_CONFIRM_WRITE=yes para pausar o anúncio")
	}
	adID := os.Getenv("METAADS_AD_ID")
	if adID == "" {
		log.Fatal("defina METAADS_AD_ID com o ID numérico do anúncio")
	}
	client, err := metaads.NewClientFromEnv()
	if err != nil {
		log.Fatalf("erro ao criar cliente: %v", err)
	}

	res, err := client.PauseObject(context.Background(), metaads.PauseObjectRequest{
		ObjectID: adID,
	})
	if err != nil {
		log.Fatalf("erro ao pausar anúncio: %v", err)
	}
	fmt.Printf("Anúncio %s alterado para %s (log_id=%s)\n", res.ObjectID, res.Status, res.LogID)
}
