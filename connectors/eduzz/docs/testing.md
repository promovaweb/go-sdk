# Testes com `eduzztest`

O pacote `eduzztest` sobe um servidor HTTP local em memória (`net/http/httptest`) para testar sua integração com a Eduzz sem rede e sem credenciais reais:

```go
func TestMeuFluxo(t *testing.T) {
	srv := eduzztest.NewServer(t,
		eduzztest.WithAccountUser(eduzz.AccountUser{
			ID:    "u1",
			Name:  "Produtor Teste",
			Email: "produtor@example.com",
		}),
		eduzztest.WithProducts(eduzz.Product{
			ID:   "p1",
			Name: "Curso Go",
		}),
	)

	client := srv.Client()
	me, _, err := client.Accounts.Me(t.Context())
	if err != nil || me.ID != "u1" {
		t.Fatalf("Me() = (%+v, %v)", me, err)
	}
}
```

Para rotas específicas, registre handlers com `srv.HandleFunc(...)` e assine webhooks de teste com `eduzztest.SignWebhook(payload, secret)`.

## Cobertura e contratos

O repositório mantém 100% de cobertura em `.` e `./eduzztest` sem `coverage-allow.txt`, com testes por reflexão para todas as 113 operações do OpenAPI, decodificação de `null` em todos os tipos de resposta e auditoria de campos secretos.
