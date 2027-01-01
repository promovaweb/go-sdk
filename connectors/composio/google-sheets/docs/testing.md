# Testes com servidor falso

Use `composiotest.NewServer(t)` de `github.com/promovaweb/go-sdk/connectors/composio/composiotest` para testar sua aplicação localmente, sem acesso à rede e sem alterar planilhas reais.

## Exemplo de teste unitário

```go
package myapp_test

import (
	"context"
	"encoding/json"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

func TestLerVendas(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleTool(sheets.SlugGetValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_test_1",
			Data: json.RawMessage(`{
				"range": "'Vendas'!A1:B2",
				"majorDimension": "ROWS",
				"values": [
					["Cliente", "Valor"],
					["Ana", 1500]
				]
			}`),
		}
	})

	client, err := sheets.NewClient(srv.Client(), sheets.WithConnectedAccountID("ca_test"))
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.ReadRows(context.Background(), sheets.ReadRowsRequest{
		SpreadsheetID: "sp_test",
		Range:         "'Vendas'!A1:B2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 1 || res.Rows[0]["Cliente"] != "Ana" {
		t.Fatalf("linhas inesperadas: %+v", res.Rows)
	}
}
```

## Simulando erros do Google Sheets

Para testar o tratamento de cota excedida (`429`) ou permissão negada (`403`), devolva `Successful: false` com o payload de erro do Google Sheets:

```go
srv.HandleTool(sheets.SlugUpdateValues, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
	return composio.ToolExecuteResponse{
		Successful: false,
		Error:      "Quota exceeded",
		LogID:      "log_quota",
		Data:       json.RawMessage(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`),
	}
})
```

O cliente devolverá um `*sheets.ProviderError` compatível com `errors.Is(err, sheets.ErrProviderAPI)` e `errors.Is(err, composio.ErrProviderError)`.
