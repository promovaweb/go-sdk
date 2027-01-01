# Testes com servidor falso

Você pode testar toda integração com Instagram sem rede, sem chave real e sem
publicar nada na Meta usando o servidor falso `composiotest` (do módulo
`github.com/promovaweb/go-sdk/connectors/composio/composiotest`) e `testing/synctest`
para avançar o relógio de polling instantaneamente.

## Testando uma chamada simples com `composiotest`

```go
package minhaapp_test

import (
	"encoding/json"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

func TestGetProfile(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleTool(instagram.SlugGetUserInfo, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_1",
			Data:       json.RawMessage(`{"id":"17841400000000001","username":"promovaweb"}`),
		}
	})

	ig, err := instagram.NewClient(srv.Client(), instagram.WithConnectedAccountID("ca_test"))
	if err != nil {
		t.Fatal(err)
	}

	res, _, err := ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{})
	if err != nil {
		t.Fatal(err)
	}

	var user struct {
		Username string `json:"username"`
	}
	if err := res.Decode(&user); err != nil {
		t.Fatal(err)
	}
	if user.Username != "promovaweb" {
		t.Fatalf("username = %q, want promovaweb", user.Username)
	}
}
```

## Simulando erro da Meta

```go
srv.HandleTool(instagram.SlugPublishMedia, func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
	return composio.ToolExecuteResponse{
		Successful: false,
		LogID:      "log_meta_9007",
		Error:      "Media ID is not available",
		Data:       json.RawMessage(`{"status":400,"error":{"code":9007,"type":"OAuthException","fbtrace_id":"trace_1"}}`),
	}
})
```

A chamada retornará um `*instagram.ProviderError` que casa com `instagram.ErrProviderAPI`
e `composio.ErrProviderError`.

## Testando polling sem `time.Sleep`

Nos testes do pacote (`instagram_test.go`), o polling de `PublishPhoto`,
`PublishVideo` e `PublishCarousel` é validado com `testing/synctest` e um
`http.RoundTripper` em memória, avançando vários segundos virtuais em
milissegundos reais e provando que nenhuma publicação acontece fora de `FINISHED`.
