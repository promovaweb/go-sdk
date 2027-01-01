# Calls (Orkesio SDK para Go)

Realização e rejeição de chamadas no WhatsApp, listagem de agentes conectados e emissão de token temporário do motor de chamadas.

### Calls.CreateToken

Emite um token temporário para conectar um navegador ao motor de chamadas WebRTC/SIP da Orkesio (rota em preview na API 3.1.8). Nunca é repetida automaticamente.

**Quando usar:** Use no backend para gerar a credencial curta que o navegador do operador usará ao conectar no WebSocket de voz.

**Rota da API:** `POST /calls/token` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CallsService) CreateToken(ctx context.Context, params CallTokenParams) (CallToken, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.TTLSeconds` | `*int` | Não | Tempo de validade em segundos do token emitido. |

**Retorno:** `(CallToken, *Response, error)`. Devolve CallToken com o segredo temporário, o prazo de expiração e a URL WebSocket.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Token` | `Secret` | Segredo temporário usado na autenticação do WebSocket de chamadas. |
| `ExpiresAt` | `*time.Time` | Data e hora em UTC de expiração do token. |
| `URL` | `string` | Endereço WebSocket pronto para conexão do navegador. |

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
ttl := 300
tok, _, err := client.Calls.CreateToken(ctx, orkesio.CallTokenParams{
	TTLSeconds: &ttl,
})
if err != nil {
	return err
}
fmt.Println(tok.URL)
```

### Calls.ListAgents

Lista os operadores atualmente conectados ao motor de chamadas da caixa de entrada (rota em preview na API 3.1.8).

**Quando usar:** Use para conferir se há operadores conectados ao motor de chamadas antes de rotear uma ligação.

**Rota da API:** `GET /calls/agents` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CallsService) ListAgents(ctx context.Context) ([]CallAgent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]CallAgent, *Response, error)`. Devolve a lista de CallAgent conectados e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do operador. |
| `Name` | `string` | Nome de exibição do operador. |
| `Principal` | `bool` | Indica se a conexão usa o token principal da caixa de entrada. |
| `InboxID` | `string` | Identificador da caixa de entrada em que o operador está conectado. |
| `Connections` | `int` | Quantidade de abas ou conexões de navegador ativas para este operador. |
| `Servers` | `int` | Quantidade de relays de servidor vinculados a este operador. |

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
agents, _, err := client.Calls.ListAgents(ctx)
if err != nil {
	return err
}
fmt.Println(len(agents))
```

### Calls.Make

Inicia uma chamada de voz no WhatsApp para um contato. Atenção: toca no telefone de uma pessoa real no WhatsApp e não pode ser desfeita depois de disparada. Nunca é repetida automaticamente.

**Quando usar:** Use quando a operação precisa disparar uma ligação de voz pelo WhatsApp para um cliente.

**Rota da API:** `POST /calls` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CallsService) Make(ctx context.Context, params CallMakeParams) (CallMakeResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.To` | `string` | Sim | Telefone com código do país ou JID do destinatário. |
| `params.MaxSeconds` | `*int` | Não | Tempo máximo em segundos de toque ou duração da chamada. |
| `params.URL` | `string` | Não | Endereço público de um áudio opcional para tocar na ligação. |
| `params.Base64` | `string` | Não | Áudio opcional em base64 para tocar na ligação. |

**Retorno:** `(CallMakeResult, *Response, error)`. Devolve CallMakeResult com o registro da chamada iniciada e o status da fila de áudio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Call` | `*Call` | Registro da chamada iniciada. |
| `Audio` | `*CallAudioStatus` | Estado do enfileiramento do áudio opcional. |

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
maxSec := 30
res, _, err := client.Calls.Make(ctx, orkesio.CallMakeParams{
	To:         "5511999990001",
	MaxSeconds: &maxSec,
})
if err != nil {
	return err
}
fmt.Println(res.Call != nil)
```

### Calls.Reject

Recusa uma chamada recebida no WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use em automações de atendimento que recusam chamadas recebidas e respondem por texto.

**Rota da API:** `POST /calls/reject` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CallsService) Reject(ctx context.Context, params CallRejectParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.CallID` | `string` | Sim | Identificador da chamada recebida a recusar. |
| `params.ChatID` | `string` | Não | Identificador da conversa do chamador. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Calls.Reject(ctx, orkesio.CallRejectParams{
	CallID: "call_exemplo_001",
	ChatID: "chat_exemplo_001",
}); err != nil {
	return err
}
```

