# Testes e servidor falso (`clickuptest`)

O pacote `github.com/promovaweb/go-sdk/connectors/clickup/clickuptest` fornece um servidor
falso rigoroso em memória para testar integrações sem rede nem credenciais
reais.

## Uso básico

```go
func TestSyncWorkspaces(t *testing.T) {
	srv := clickuptest.NewServer(t)
	srv.Handle(http.MethodGet, "/api/v2/team", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"teams":[{"id":"9001","name":"Promovaweb"}]}`))
	})

	client := srv.Client(t)
	res, _, err := client.Workspaces.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Teams) != 1 || res.Teams[0].ID != "9001" {
		t.Fatalf("unexpected workspaces: %+v", res.Teams)
	}
}
```

## O que `clickuptest.Server` valida

- Todas as **211 rotas** documentadas das APIs v2 e v3 (retorna `404` para
  caminho desconhecido e `405` para método errado).
- Cabeçalho `Authorization`: aceita `PersonalToken` (sem `Bearer`) ou
  `Bearer <OAuthToken>`, rejeitando ausência ou token incorreto com `401`
  (exceto `POST /api/v2/oauth/token` e `GET /api/v3/utils/oidc/jwks`).
- `Content-Type` e JSON válido em escritas JSON; `multipart/form-data` válido
  em uploads de anexo.
- `clickuptest.SignWebhook(payload, secret)` gera o header `X-Signature`
  compatível com `clickup.VerifyWebhook` e `clickup.ParseWebhook`.

## Validações do repositório

- `make check`: `fmt-check`, `vet`, `test -race -shuffle=on`, `comments`,
  `links`, `spec-check`, `openapi-check`, `openapi-fields` (v2 + v3 +
  overrides), `skills-check` e `tidy`.
- `make cover`: exige **100%** de cobertura em `.` e `./clickuptest`.
- `make lint`: `golangci-lint`.
