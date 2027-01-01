# Testes e servidor falso

O pacote `hotmarttest` oferece um servidor falso rigoroso em memória (`hotmarttest.NewServer`) que valida:

- o formato OAuth 2.0 `client_credentials` da Hotmart (`Authorization: Basic` + query string);
- o cabeçalho `Authorization: Bearer`;
- caminhos, métodos HTTP, parâmetros obrigatórios de query e decodificação estrita de JSON (`DisallowUnknownFields`).

```go
srv := hotmarttest.NewServer(t)
client := srv.Client()

me, _, err := client.User.Me(t.Context())
```

Para webhooks, use `hotmarttest.WebhookHeaders(hottok)`.

## Contrato OpenAPI e testes de reflexão

Como a Hotmart não publica um arquivo OpenAPI pronto, o repositório mantém um contrato em `openapi/openapi.json` com link para a documentação de cada uma das 55 operações. `contract_test.go` valida por reflexão todas as rotas, campos de requisição/query/resposta (incluindo objetos e listas aninhadas) e a decodificação segura de `null` em todos os tipos de resposta.
