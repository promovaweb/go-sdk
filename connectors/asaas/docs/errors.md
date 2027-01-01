# Erros

Toda resposta HTTP fora da faixa `2xx` retorna `*asaas.APIError`.

## Array `errors[]` do Asaas

A API do Asaas devolve erros de validação e negócio no formato:

```json
{
  "errors": [
    {
      "code": "invalid_cpfCnpj",
      "description": "O CPF ou CNPJ informado é inválido"
    }
  ]
}
```

O SDK preenche:

- `apiErr.Errors`: fatia de `ErrorItem` (`Code`, `Description`, `Field`).
- `apiErr.Code` e `apiErr.Message`: primeiro erro da lista, para acesso direto.
- `apiErr.HasCode("invalid_cpfCnpj")`: verifica se o código aparece em qualquer item.
- `apiErr.RateLimit`: metadados `RateLimit-Limit`, `RateLimit-Remaining` e `RateLimit-Reset`.
- `apiErr.RetryAfter`: preenchido quando o servidor envia `Retry-After` (no Asaas, em bloqueios temporários `403 Forbidden`).

## Sentinelas HTTP

Use `errors.Is` para testar a categoria do erro:

| Status HTTP | Sentinela |
| --- | --- |
| `400` | `asaas.ErrBadRequest` |
| `401` | `asaas.ErrUnauthorized` |
| `403` | `asaas.ErrForbidden` |
| `404` | `asaas.ErrNotFound` |
| `409` | `asaas.ErrConflict` |
| `429` | `asaas.ErrRateLimited` |
| `500` a `599` | `asaas.ErrServer` |

Erros locais também têm sentinelas dedicadas: `ErrMissingCredentials`,
`ErrEnvironmentMismatch`, `ErrSandboxOnly`, `ErrResponseTooLarge`,
`ErrNoProgress`, `ErrTooManyPages`, `ErrInvalidWebhookToken`,
`ErrWebhookBodyTooLarge`, `ErrWebhookPayloadMissing`, `ErrInvalidAmount`,
`ErrTooManyDecimals`, `ErrOverflow`, `ErrCurrencyMismatch`, `ErrInvalidDate` e
`ErrEmptyDate`.

## Segurança em logs e serialização JSON

`APIError.Error()` nunca inclui o corpo bruto da resposta nem credenciais,
mascara chaves com prefixo `$aact_` (inclusive legadas em Base64 e sem
diferenciar maiúsculas/minúsculas) e sequências de 13 a 19 dígitos válidas por
Luhn (contíguas, separadas por espaços/hifens ou adjacentes a outros números) e
trunca mensagens longas. Ao montar `*APIError`, o SDK também substitui por
`[REDACTED]` qualquer credencial usada na chamada (`access_token`, headers de
autenticação e campos `Secret` enviados no corpo ou multipart) que o servidor
ecoe em `Code`, `Message`, `Errors`, `RequestID`, `Header` ou `Body` — na forma
crua, escapada para URL (`QueryEscape`/`PathEscape`) e em base64 (mínimo de 6
caracteres para não corromper mensagens comuns). `APIError.Header` remove
`Set-Cookie`.
Erros de rede (`*url.Error`) removem userinfo, query string e fragment da URL.
Requisições de escrita com `Money` ou `MoneyText` em moeda diferente de `BRL`
falham localmente com `ErrCurrencyMismatch`.

O SDK separa o comportamento de **logs** (`fmt` e `log/slog`) do comportamento
de **serialização JSON** (`encoding/json`):

- **Tipos de resposta da API** (`Payment`, `Transfer`, `Bill`, `PixTransaction`,
  `Account`, `CreditCardInfo`, etc.): preservam `json.Marshal` e `json.Unmarshal`
  intactos para que aplicações possam armazenar em cache, enfileirar ou repassar
  respostas em JSON sem perda de dados. Campos sensíveis desses tipos continuam
  mascarados em `fmt.Formatter` e `slog.LogValuer`, evitando vazamento em logs.
- **Segredos (`Secret`) e entradas de cartão de crédito** (`CreditCard`,
  `CreditCardHolderInfo`, `PaymentCreateWithCreditCard`, `WebhookConfigCreate`,
  etc.): mascaram também em `json.Marshal` (`"[REDACTED]"`) para impedir
  serialização acidental de PAN, CVV, tokens ou senhas. O transporte interno do
  SDK envia os valores reais apenas na chamada HTTP para o Asaas.
- **Chave única de subconta (`Account.AccessToken.APIKey` e
  `AccountAccessToken.APIKey`)**: decodifica da resposta JSON para `Secret`.
  Chame `Reveal()` uma única vez para gravar no seu cofre de segredos; qualquer
  `json.Marshal`, `fmt` ou `slog` posterior ocultará o valor.

## Resposta 2xx ambígua (`*ResponseDecodeError`)

Se a API responder com status `2xx` mas o corpo estiver vazio, truncado, `null`,
com JSON inválido ou sem o `id` esperado do recurso, o SDK devolve
`*asaas.ResponseDecodeError` (casável via `errors.As`).

A operação já foi aceita pela API. Não repita uma escrita (cobrança, estorno,
transferência ou pagamento de conta) às cegas: consulte o recurso antes para
confirmar o estado real. `ResponseDecodeError.Error()` nunca inclui o corpo
bruto retido em `ResponseDecodeError.Body`.

## Queda de conexão ou timeout em escritas

A API do Asaas não oferece chave de idempotência em criação de cobranças,
transferências ou estornos. Se uma chamada de escrita falhar por queda de
conexão ou timeout, o resultado no servidor é desconhecido: a operação pode ter
sido concluída mesmo sem a resposta chegar ao cliente.

Antes de reenviar, preencha sempre `ExternalReference` na criação e consulte a
listagem filtrando por `externalReference` (por exemplo,
`client.Payments.List(ctx, asaas.PaymentListOptions{ExternalReference: ref})`)
para verificar se o recurso já foi criado.
