# Queue (Orkesio SDK para Go)

Consulta do estado da fila de envio, ajuste do intervalo entre mensagens e cancelamento de mensagens pendentes na fila.

### Queue.Clear

Cancela todas as mensagens pendentes que ainda aguardam na fila de envio da caixa de entrada. Ação irreversível: as mensagens canceladas não serão enviadas. Nunca é repetida automaticamente.

**Quando usar:** Use em emergências para cancelar todas as mensagens pendentes que ainda não saíram da fila.

**Rota da API:** `DELETE /messages/queue` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *QueueService) Clear(ctx context.Context) (QueueClearResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(QueueClearResult, *Response, error)`. Devolve QueueClearResult com o total de mensagens canceladas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Canceled` | `int` | Quantidade de mensagens pendentes que foram canceladas. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Queue.Clear(ctx)
if err != nil {
	return err
}
fmt.Println(res.Canceled)
```

### Queue.Get

Consulta o estado atual da fila de envio da caixa de entrada, incluindo pendentes, em processamento e prontidão da sessão.

**Quando usar:** Use para monitorar quantas mensagens aguardam envio e se a sessão está pronta ou em aquecimento.

**Rota da API:** `GET /messages/queue` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *QueueService) Get(ctx context.Context) (SendQueue, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(SendQueue, *Response, error)`. Devolve SendQueue com contadores da fila e tempo restante de aquecimento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado geral da fila de envio. |
| `Pending` | `int` | Quantidade de mensagens aguardando envio. |
| `Processing` | `int` | Quantidade de mensagens em envio neste instante. |
| `Accepting` | `bool` | Indica se a fila está aceitando novas mensagens. |
| `SessionReady` | `bool` | Indica se a sessão WhatsApp está pronta para enviar. |
| `HistoryReady` | `bool` | Indica se a sincronização inicial de histórico foi concluída. |
| `WarmupRemainingMS` | `int` | Tempo restante em milissegundos de aquecimento após conectar. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
q, _, err := client.Queue.Get(ctx)
if err != nil {
	return err
}
fmt.Println(q.Pending, q.SessionReady)
```

### Queue.Settings

Consulta os intervalos mínimo e máximo de espera configurados entre envios consecutivos na fila.

**Quando usar:** Use para consultar o intervalo mínimo e máximo atual entre envios consecutivos na fila.

**Rota da API:** `GET /messages/queue/settings` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *QueueService) Settings(ctx context.Context) (QueueSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(QueueSettings, *Response, error)`. Devolve QueueSettings com DelayMinSeconds e DelayMaxSeconds.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DelayMinSeconds` | `*int` | Espera mínima em segundos entre duas mensagens. |
| `DelayMaxSeconds` | `*int` | Espera máxima em segundos entre duas mensagens. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
cfg, _, err := client.Queue.Settings(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.DelayMinSeconds != nil)
```

### Queue.UpdateSettings

Atualiza os intervalos mínimo e máximo de espera entre mensagens consecutivas na fila de envio. Nunca é repetida automaticamente.

**Quando usar:** Use para ajustar o ritmo de espera entre mensagens consecutivas na fila de envio.

**Rota da API:** `PATCH /messages/queue/settings` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *QueueService) UpdateSettings(ctx context.Context, params QueueSettings) (QueueSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.DelayMinSeconds` | `*int` | Não | Espera mínima em segundos entre duas mensagens. |
| `params.DelayMaxSeconds` | `*int` | Não | Espera máxima em segundos entre duas mensagens. |

**Retorno:** `(QueueSettings, *Response, error)`. Devolve QueueSettings atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DelayMinSeconds` | `*int` | Espera mínima em segundos entre duas mensagens. |
| `DelayMaxSeconds` | `*int` | Espera máxima em segundos entre duas mensagens. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
minSec, maxSec := 2, 5
cfg, _, err := client.Queue.UpdateSettings(ctx, orkesio.QueueSettings{
	DelayMinSeconds: &minSec,
	DelayMaxSeconds: &maxSec,
})
if err != nil {
	return err
}
fmt.Println(cfg.DelayMinSeconds != nil)
```

