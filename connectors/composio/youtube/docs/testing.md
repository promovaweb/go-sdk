# Testes com servidor falso

Toda a suíte do pacote roda offline contra `net/http/httptest` (ou `composiotest.Server` do `composio-sdk-go`), sem chamadas à API real e sem credenciais.

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"successful":true,"log_id":"log_1","data":{"items":[]}}`))
}))
defer srv.Close()

base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret("test-key")),
	composio.WithBaseURL(srv.URL),
)
if err != nil {
	t.Fatal(err)
}
client, err := youtube.NewClient(base)
```

## Conferência por reflexão contra o catálogo

O arquivo `catalog_reflect_test.go` verifica por reflexão que todas as 113 structs `*Params` correspondem ao catálogo oficial do toolkit (nomes de campos, tags JSON, tipos, obrigatoriedade e ausência de `null`). Para executá-lo, informe `COMPOSIO_TOOLKIT_CATALOG` apontando para o JSON do catálogo.

## Comandos locais

```bash
make test
make cover
make check
make lint
```
