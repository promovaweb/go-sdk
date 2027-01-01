# HTTP, retry, proxy e logs

## Timeouts e cancelamento

O cliente trabalha com dois prazos independentes:

- **Prazo por tentativa (`WithTimeout`, padrão `30s`)**: aplicado via `context.WithTimeout` em cada tentativa JSON, cobrindo conexão, envio e leitura completa do corpo da resposta. Em uploads (`multipart/form-data`) e downloads em stream, o mesmo valor atua como **timeout de inatividade** (renovado a cada byte transferido), somado ao `ctx` do chamador.
- **Prazo total (`ctx` do chamador)**: limita toda a operação, somando todas as tentativas e as esperas de retry.

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

contact, _, err := client.Contacts.Get(ctx, 1, 42)
```

Se o tempo de espera calculado para o próximo retry ultrapassar o deadline do `ctx`, o cliente devolve o último erro na hora em vez de esperar até o contexto vencer.

## Uploads e downloads em stream

- **Uploads (`Attachment`)**: `Filename` e `ContentType` passam por validação antes de abrir a conexão (sem caracteres de controle ASCII e `ContentType` validado via `mime.ParseMediaType`, com cabeçalho `Content-Disposition` gerado por `multipart.FileContentDisposition`). O SDK nunca fecha `Attachment.Reader` (mesmo que implemente `io.Closer`); o chamador continua responsável por fechá-lo e não deve reutilizá-lo após cancelamento.
- **Downloads (`DownloadOptions`)**: `Reports.DownloadConversationsSummary` aceita `DownloadOptions{MaxBytes}` para ajustar o limite máximo de bytes por chamada sem alterar o cliente.

## Quando o cliente repete uma chamada

Por padrão (`DefaultRetryPolicy`), o cliente faz até 3 tentativas, com backoff exponencial de `200ms` a `5s` e full jitter (valor uniforme entre `0` e o atraso atual).

### Condições de retry

| Situação | Repete? | Observação |
| --- | --- | --- |
| Métodos `GET`, `HEAD`, `OPTIONS`, `PUT`, `DELETE` | Sim | Idempotentes por definição |
| `POST` ou `PATCH` com header `Idempotency-Key` | Sim | `Customers.Create` gera a chave sozinho se vier vazia e reutiliza a mesma chave em todas as tentativas |
| `POST` ou `PATCH` sem `Idempotency-Key` | Não | Evita duplicação silenciosa |
| Status `408`, `429`, `502`, `503`, `504` | Sim | Respeita `Retry-After` (segundos ou data HTTP) até `MaxDelay`; em `429` sem `Retry-After`, usa `RateLimit-Reset` até `MaxDelay`, ou backoff normal se nenhum header vier |
| Status `400`, `401`, `403`, `404`, `409`, `500` | Não | Falha definitiva ou não transitória |
| Erro de rede (`net.Error`, `*net.OpError`, `io.ErrUnexpectedEOF`) | Sim | Inclui timeout da tentativa quando o `ctx` do chamador ainda está ativo |
| `context.Canceled` ou `ctx` do chamador encerrado | Não | Para imediatamente |
| Erro de TLS ou certificado x509 | Não | Problema de confiança ou configuração |
| Redirect bloqueado | Não | Política de mesma origem |
| Erro local do `Authenticator` | Não | Evita multiplicar chamadas no `TokenSource` |

A cada tentativa o corpo JSON é recriado e `Authenticator.Authenticate` roda de novo. Se `Retry-After` (ou `RateLimit-Reset` em um `429` sem `Retry-After`) for maior que `MaxDelay` ou ultrapassar o deadline do `ctx`, o cliente não espera e devolve o `*APIError` imediatamente.

## Limites de cota (`RateLimit-*`)

Em toda resposta HTTP (2xx ou erro), o cliente lê `RateLimit-Limit`, `RateLimit-Remaining` e `RateLimit-Reset` (em segundos) e expõe o resultado em `resp.RateLimit` e `apiErr.RateLimit`. O campo `RateLimit.Present` indica se ao menos um header válido veio na resposta, diferenciando limite ausente de `Remaining == 0`.

### Como desligar ou ajustar o retry

```go
// Desliga totalmente o retry (1 tentativa apenas).
noRetryClient, err := chatwoot.NewClient(
	chatwoot.WithAuth(chatwoot.BearerAuth(secret)),
	chatwoot.WithRetry(chatwoot.NoRetry()),
)

// Personaliza tentativas e janela de espera.
customRetryClient, err := chatwoot.NewClient(
	chatwoot.WithAuth(chatwoot.BearerAuth(secret)),
	chatwoot.WithRetry(chatwoot.RetryPolicy{
		MaxAttempts: 5,
		MinDelay:    100 * time.Millisecond,
		MaxDelay:    3 * time.Second,
	}),
)
```

## Proxy e `http.Transport` próprio

Use `WithHTTPClient` para configurar proxy corporativo, certificados TLS internos ou limites de pool de conexões. O pacote clona a struct `*http.Client` recebida sem alterá-la, mantém `Transport` e `Jar`, e substitui `Timeout` e `CheckRedirect` da cópia pelas regras do pacote.

```go
package main

import (
	"net/http"
	"net/url"
	"time"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// newProxiedClient builds a client that sends requests through a proxy.
func newProxiedClient(proxyAddr string, secret chatwoot.Secret) (*chatwoot.Client, error) {
	proxyURL, err := url.Parse(proxyAddr)
	if err != nil {
		return nil, err
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(proxyURL)
	transport.MaxIdleConnsPerHost = 20

	return chatwoot.NewClient(
		chatwoot.WithAuth(chatwoot.BearerAuth(secret)),
		chatwoot.WithHTTPClient(&http.Client{Transport: transport}),
		chatwoot.WithTimeout(20*time.Second),
	)
}
```

## Redirects

- O cliente segue no máximo 5 redirects.
- Somente redirects para a **mesma origem** (mesmo esquema, host e porta) são aceitos; credenciais nunca são enviadas para outro domínio ou porta.
- Redirects que alteram um método com corpo (como `POST` virando `GET` em 301/302/303) são bloqueados e devolvem erro.

## Limites de corpo, JSON e headers

- **Tamanho máximo da resposta**: `10 MiB` por padrão (`WithMaxResponseBytes`). Acima disso devolve `ErrResponseTooLarge`. Todo corpo é fechado e drenado até `64 KiB` para reaproveitar conexões keep-alive.
- **Corpo de erro**: guardado em `APIError.Body` até `64 KiB`.
- **Respostas vazias**: status `204` ou corpo vazio são aceitos em chamadas sem retorno (como `Delete`) e devolvem erro claro quando a chamada espera JSON.
- **JSON**: campos desconhecidos são aceitos para manter compatibilidade com adições da API; dados extras após o objeto JSON viram erro.
- **Headers**: toda chamada envia `Accept: application/json` e `User-Agent: chatwoot-go/<Version>`. `Content-Type: application/json` vai somente quando há corpo. Cada segmento de caminho é escapado com `url.PathEscape`; IDs vazios, `.` ou `..` falham antes do envio.

## Log estruturado

Com `WithLogger(logger)`, o cliente grava um registro em nível `slog.LevelDebug` para cada tentativa com os campos:

- `method`
- `path` (sem query string)
- `status` (`0` quando há erro de transporte)
- `duration`
- `attempt`
- `request_id`

Headers, corpo da requisição/resposta e query string nunca são registrados. Sem `WithLogger`, nada é escrito.
