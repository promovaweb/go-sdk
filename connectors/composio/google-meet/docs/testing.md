# Testes com servidor falso

Todos os testes do pacote rodam localmente com `composiotest.Server` do [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio), sem chave real, sem rede externa e com resultado determinístico.

## Exemplo de teste unitário

```go
package meuapp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

func TestLatestConference(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/"+meet.SlugListConferenceRecords, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"successful": true,
			"log_id":     "log_test_1",
			"data": map[string]any{
				"conferenceRecords": []map[string]any{
					{
						"name":      "conferenceRecords/conf_1",
						"space":     "spaces/sp_1",
						"startTime": "2027-01-01T10:00:00Z",
						"endTime":   "2027-01-01T11:00:00Z",
					},
				},
			},
		})
	})

	client, err := meet.NewClient(srv.Client())
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.LatestConference(context.Background(), meet.LatestConferenceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Conference.ID != "conf_1" {
		t.Fatalf("esperado conf_1, veio %q", res.Conference.ID)
	}
}
```

## Rodando a suíte do pacote

```bash
make test
make cover
make lint
```
