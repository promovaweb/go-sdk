# Autenticação

A API do Asaas autentica todas as requisições por meio de uma chave de API
enviada no header `access_token`.

## Configurando a chave

Envolva a chave em `asaas.NewSecret` e passe `asaas.APIKeyAuth` em `WithAuth`:

```go
client, err := asaas.NewClient(
	asaas.WithEnvironment(asaas.Sandbox),
	asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(apiKey))),
	asaas.WithApplicationName("minha-aplicacao/1.0"),
)
```

Ao usar `NewClientFromEnv`, o SDK lê `ASAAS_API_KEY` automaticamente e aplica
`APIKeyAuth`. Se nem a variável nem `WithAuth` forem informados,
`NewClientFromEnv` retorna `ErrMissingCredentials`.

## Proteção de credenciais com `Secret`

`Secret` mascara o valor real em `fmt`, `slog`, `json.Marshal` e
`MarshalText`, impedindo que a chave apareça em logs ou mensagens de erro.
Use `secret.Reveal()` apenas quando precisar passar o valor a outro sistema.

O SDK também recusa `access_token` e `Authorization` em `WithHeader`, exigindo
que credenciais passem por `WithAuth`.

## Header `User-Agent`

Para novas contas raiz criadas a partir de 13/06/2024, o Asaas exige o envio
do header `User-Agent`. O SDK sempre envia `asaas-go/<Version>` por padrão e
oferece duas opções para identificar a sua aplicação:

- `WithApplicationName("minha-aplicacao/1.0")`: envia `minha-aplicacao/1.0 asaas-go/<Version>`.
- `WithUserAgent("minha-aplicacao/1.0")`: substitui o header completo.
- Variável `ASAAS_USER_AGENT` quando usado com `NewClientFromEnv`.

## Chaves de Sandbox e Produção

As chaves de Sandbox (`$aact_hmlg_...`) e Produção (`$aact_prod_...`) são
independentes. Usar uma chave no ambiente errado retorna `401 Unauthorized`
com código `invalid_environment`.
