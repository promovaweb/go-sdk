# Transporte HTTP, retries e limites

## Sem retry em operações de escrita

A API do Asaas não oferece chave de idempotência. Para evitar duplicação de
clientes, cobranças, transferências, pagamentos ou estornos, o SDK **nunca**
repete automaticamente requisições `POST`, `PUT`, `PATCH` ou `DELETE`, nem em
erro `5xx` nem em queda de conexão.

Apenas métodos de leitura seguros (`GET`, `HEAD`, `OPTIONS`) sofrem retry
automático em falhas transitórias (erro de rede, `408`, `429`, `502`, `503`,
`504`), conforme a `RetryPolicy` configurada (`DefaultRetryPolicy()` faz até 3
tentativas com backoff exponencial e full jitter; `NoRetry()` desliga).

## Requisições `GET` sem corpo

No Asaas, enviar corpo em uma requisição `GET` resulta em `403 Forbidden`. O
SDK rejeita localmente qualquer `GET` com corpo antes de abrir conexão.

## Limites da API do Asaas (`429` e `403`)

| Limite | Resposta do Asaas | Headers | Comportamento do SDK |
| --- | --- | --- | --- |
| Rate limit por endpoint | `429 Too Many Requests` | `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` (segundos), sem `Retry-After` | Expõe `resp.RateLimit` e `apiErr.RateLimit`; em `GET`, aguarda `RateLimit-Reset` se couber em `MaxDelay` e no deadline do `ctx` |
| Cota de 12 horas (25.000 req/conta) | `429 Too Many Requests` | `RateLimit-*` | Mesmo comportamento; diferencie pela mensagem em `apiErr.Body`/`apiErr.Errors` |
| Concorrência (50 `GET` simultâneos) | `429 Too Many Requests` | Nenhum header `RateLimit-*` nem `Retry-After` | Em `GET`, aplica backoff normal |
| Bloqueio temporário | `403 Forbidden` | `Retry-After` | Não repete; devolve `*APIError` com `apiErr.RetryAfter` preenchido |

## Limite opcional de `GET` simultâneos no cliente

Ative `WithMaxConcurrentGETs` para respeitar o limite de 50 `GET` simultâneos
do Asaas antes mesmo de atingir `429`:

```go
client, err := asaas.NewClient(
	asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(apiKey))),
	asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs), // 50
)
```

Apenas requisições `GET` consomem vagas do semáforo; chamadas `POST`, `PUT` e
`DELETE` passam direto. A vaga é liberada ao fechar o corpo da resposta, nunca
ficando presa durante esperas de retry.

## Timeouts, redirects e tamanho de resposta

- `WithTimeout` define o prazo **por tentativa** (padrão `30s`), cobrindo envio e leitura do corpo. O `context.Context` da chamada limita o tempo total.
- Redirects são seguidos apenas para a mesma origem (máximo 5) e nunca convertem método com corpo em `GET`.
- O corpo de resposta é limitado por `WithMaxResponseBytes` (padrão `10 MiB`), retornando `ErrResponseTooLarge` se exceder.
- `WithHTTPClient` clona o `*http.Client` recebido sem alterá-lo; o transporte padrão é um clone de `http.DefaultTransport`.
