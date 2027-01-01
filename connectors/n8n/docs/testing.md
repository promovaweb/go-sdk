# Testes e servidor falso (`n8ntest`)

O pacote `github.com/promovaweb/go-sdk/connectors/n8n/n8ntest` fornece um servidor HTTP local em memória (`*n8ntest.Server`) sobre `net/http/httptest` para testar aplicações Go sem rede e sem credenciais reais.

## Uso básico

```go
func TestSyncWorkflows(t *testing.T) {
	srv := n8ntest.NewServer(t,
		n8ntest.WithAPIKey(n8n.NewSecret("n8n_test_key_123")),
		n8ntest.WithBasePath("/n8n"),
		n8ntest.WithWorkflows(n8n.Workflow{
			ID:   "wf_1",
			Name: "Daily Sync",
		}),
	)

	client := srv.Client()
	wf, _, err := client.Workflows.Get(t.Context(), "wf_1", nil)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if wf.Name != "Daily Sync" {
		t.Fatalf("got %q", wf.Name)
	}
}
```

## Recursos do `n8ntest.Server`

- Validação de `X-N8N-API-KEY` nas rotas `/api/v1/...`;
- Suporte a subcaminho (`WithBasePath("/n8n")`), paginação por cursor (`data` + `nextCursor`), `Idempotency-Key` e `RateLimit-*` (`WithRateLimit`);
- Sobrescrita de qualquer rota ou webhook com `srv.Handle` / `srv.HandleFunc`;
- Inspeção imutável das requisições recebidas via `srv.Requests()` e `srv.ResetRequests()`.
