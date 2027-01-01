# Testes com servidor falso

O módulo base (`github.com/promovaweb/go-sdk/connectors/composio/composiotest`) fornece um servidor HTTP em memória pronto para testar integrações com o pacote `linkedin` sem rede externa e sem risco de publicar em contas reais.

## Exemplo básico com `composiotest.NewServer`

```go
package app_test

import (
	"encoding/json"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

func TestPublishPost(t *testing.T) {
	t.Parallel()

	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("slug") != linkedin.SlugCreatePost {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_test_1",
			Data:       json.RawMessage(`{"id":"urn:li:share:123"}`),
		})
	})

	li, err := linkedin.NewClient(srv.Client(),
		linkedin.WithConnectedAccountID("ca_test"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	res, _, err := li.CreatePost(t.Context(), linkedin.CreatePostParams{
		Author:     "urn:li:person:abc",
		Commentary: "Teste determinístico",
	})
	if err != nil {
		t.Fatalf("CreatePost() error = %v", err)
	}
	if res.LogID != "log_test_1" {
		t.Fatalf("LogID = %q, want log_test_1", res.LogID)
	}
}
```

## Simular erro da API do LinkedIn

```go
srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
		Successful: false,
		LogID:      "log_403",
		Error:      "Not enough permissions to access: POST /posts",
		Data:       json.RawMessage(`{"serviceErrorCode":100,"status":403}`),
	})
})
```

Ao executar qualquer ação contra essa resposta, o cliente devolve `*linkedin.ProviderError` (`errors.Is(err, linkedin.ErrProviderAPI) == true`).

## Testar polling sem esperar tempo real (`testing/synctest`)

Os atalhos `PublishImagePost`, `PublishVideoPost` e `UploadDocumentAndWait` usam `time.NewTimer` respeitando o contexto. Com `testing/synctest` (Go 1.26+) e um `http.RoundTripper` em memória, os testes de polling executam em milissegundos sem usar `time.Sleep`. Veja exemplos completos em `linkedin_test.go`.
