# Autenticação

Todas as credenciais são representadas pelo tipo `brevo.Secret`, que emite `[REDACTED]` em `fmt`, `slog`, `MarshalText` e `MarshalJSON`. O valor real só é obtido por `Reveal()` ou enviado no fio pelo próprio `Client`, que clona apenas os trechos com `Secret`, ativa a marca interna de fio na cópia e delega a codificação ao `encoding/json` padrão (preservando tags, `[]byte`, `json.RawMessage` e `Extra`). Um `Secret` mantido apenas em campo não exportado de um tipo com `MarshalJSON` próprio não é alcançável por reflexão e não é revelado.

## Chave de API (`api-key`)

Método principal da API v3 da Brevo:

```go
client, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret(os.Getenv("BREVO_API_KEY"))),
)
```

A chave `api-key` é enviada somente para a origem configurada (por padrão `https://api.brevo.com/v3`). Redirecionamentos entre origens são sempre bloqueados, e escritas nunca seguem redirecionamentos.

## Chave Partner (`partner-key`) para Master Account

Para contas Master / Reseller, configure `WithPartnerKey`:

```go
client, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret(os.Getenv("BREVO_API_KEY"))),
	brevo.WithPartnerKey(brevo.NewSecret(os.Getenv("BREVO_PARTNER_KEY"))),
)
```

O cabeçalho `partner-key` é anexado **exclusivamente** nas 31 rotas `/corporate/*` (`MasterAccountService`) e nunca é enviado nos demais serviços.

## OAuth 2.0 Client Credentials

A especificação pública OpenAPI v3 da Brevo autentica via `api-key` e `partner-key` e não publica um endpoint genérico de token OAuth 2.0 para contas comuns (o fluxo OAuth 2.0 da Brevo é voltado a integrações de parceiros). Por isso o repositório não inclui um exemplo executável de OAuth com endereço fixo.

Caso você possua uma integração de parceiro ou servidor-servidor com endpoint de token fornecido pela Brevo, o SDK continua oferecendo `ClientCredentials` + `TokenAuth`:

```go
ts, err := brevo.ClientCredentials(brevo.ClientCredentialsConfig{
	TokenURL:     tokenURL,
	ClientID:     clientID,
	ClientSecret: brevo.NewSecret(clientSecret),
})
client, err := brevo.NewClient(brevo.WithAuth(brevo.TokenAuth(ts)))
```

Quando o servidor devolve HTTP `401`, o token rejeitado é descartado somente se ainda for o token atual no cache (impedindo que um `401` atrasado apague um token novo). Leituras repetem uma vez com token renovado; escritas nunca repetem sozinhas.

Ao salvar um `Token` em armazenamento compartilhado, nunca serialize `Token` diretamente com `json.Marshal` (pois `AccessToken` sairia como `"[REDACTED]"`). Extraia explicitamente com `tok.AccessToken.Reveal()` ao cifrar/gravar e recrie com `brevo.NewSecret(...)` ao carregar.

## Proteção contra eco de credenciais

Qualquer credencial com pelo menos 6 caracteres ecoada pelo servidor em respostas de erro (crua, codificada para URL, escapada em JSON ou em base64) é substituída por `[REDACTED]` em `Code`, `Message`, `Errors`, `RequestID`, `Header`, `Body` e `Error()`. Credenciais menores que 6 caracteres não são substituídas para evitar corromper mensagens comuns.
