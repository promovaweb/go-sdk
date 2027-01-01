# Testes e servidor falso

O pacote `github.com/promovaweb/go-sdk/connectors/asaas/asaastest` fornece um servidor
HTTP local em memória para testar integrações com o Asaas sem acesso à rede
e sem tocar no Sandbox real.

## Usando `asaastest`

```go
func TestMinhaIntegracao(t *testing.T) {
	srv := asaastest.NewServer(t,
		asaastest.WithAPIKey("chave_ficticia_teste"),
		asaastest.WithCustomers(asaas.Customer{
			ID:      "cus_000000000001",
			Name:    "Maria Silva",
			CPFCNPJ: "12345678909",
		}),
	)

	client, err := srv.Client()
	if err != nil {
		t.Fatal(err)
	}

	customer, _, err := client.Customers.Get(context.Background(), "cus_000000000001")
	if err != nil {
		t.Fatal(err)
	}
	if customer.Name != "Maria Silva" {
		t.Fatalf("nome inesperado: %q", customer.Name)
	}
}
```

- `srv.Handle(pattern, handler)` sobrescreve rotas específicas para simular erros `400`, `403`, `429` ou `503`.
- `srv.Requests()` retorna uma cópia de todas as requisições recebidas (método, caminho, query, headers e corpo).
- `asaastest.WebhookHeaders(token)` monta os headers com `asaas-access-token` para testar handlers de webhook.
- O servidor fecha automaticamente via `t.Cleanup`.

## Testes opcionais contra o Sandbox real

Os testes em `sandbox_test.go` e `sandbox_*_test.go` ficam isolados sob a build tag `sandbox` e
nunca rodam em `make test` ou `make check`. Quando executados com
`make test-sandbox`, exigem `ASAAS_SANDBOX_API_KEY` e recusam qualquer URL ou
ambiente diferente de `Sandbox`. A matriz completa das 224 operações (quais são
testadas, quais dependem de permissão e quais nunca são executadas) está em
[sandbox-coverage.md](sandbox-coverage.md).

- **Leitura (`TestSandboxSmoke` e `TestSandboxRead`)**: consulta endpoints de leitura de clientes, cobranças, parcelamentos, assinaturas, links de pagamento, transferências, financeiro, subcontas, webhooks e `MyAccount` (incluindo `ListDocuments`). Endpoints cujo escopo não está liberado na chave (`403 insufficient_permission`) são pulados com `t.Skip`; falhas reais falham o teste.
- **Ciclo de escrita (`TestSandboxLifecycle`)**: cria e atualiza um cliente de teste com notificações desligadas (`NotificationDisabled: true`), cria cobranças `PIX` (validando QR Code) e `BOLETO` (validando linha digitável), cria uma assinatura mensal `PIX` e verifica erro tipado `*APIError` para cliente inexistente.
- **Limpeza automática**: todo recurso criado (cliente, cobranças e assinatura) é removido automaticamente em `t.Cleanup`, mesmo em caso de falha, sem tocar em registros pré-existentes da conta. Nenhum dado da conta é registrado nos logs do teste.
