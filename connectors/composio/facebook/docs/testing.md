# Testes com servidor falso

Todos os testes do pacote são determinísticos e executam contra um servidor HTTP local (`httptest.Server`), sem chamar a Composio nem a Meta.

## Como testar seu código

Aponte o cliente base do Composio para o servidor de teste via `composio.WithBaseURL`:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_1","data":{"id":"123_456"}}`))
}))
defer srv.Close()

base, _ := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
client, _ := facebook.NewClient(base)
```

## Validação contra o catálogo

O arquivo `catalog_reflect_test.go` confere por reflexão todas as 146 structs `*Params` e métodos de `*Client` contra o JSON do catálogo quando `COMPOSIO_TOOLKIT_CATALOG` é definido:

```bash
COMPOSIO_TOOLKIT_CATALOG=/caminho/para/facebook.json go test -v -run TestCatalogReflection ./...
```
