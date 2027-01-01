# Events (Orkesio SDK para Go)

Consumo em tempo real de eventos da caixa de entrada por streaming SSE (Server-Sent Events) com deduplicação e reconexão automática.

### Events.Stream

Abre uma conexão contínua SSE (GET /events) enviando token e inboxid apenas em cabeçalhos HTTP, deduplicando eventos por ID e reconectando automaticamente quando configurado. Como a Orkesio não reenvia eventos perdidos durante desconexões, o primeiro evento após reconectar vem com Reconnected igual a true.

**Quando usar:** Use em workers ou servidores internos que precisam receber eventos em tempo real sem expor webhook público.

**Rota da API:** `GET /events` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *EventsService) Stream(ctx context.Context, opts StreamOptions) iter.Seq2[StreamEvent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Events` | `[]EventType` | Não | Tipos de evento assinados no stream; vazio usa o conjunto padrão do servidor. |
| `opts.Exclude` | `[]string` | Não | Categorias ignoradas no stream (prefira "sent_by_api" em vez de "out"). |
| `opts.Reconnect` | `bool` | Não | Quando ligado, reconecta automaticamente após desconexões transitórias. |
| `opts.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem receber bytes antes de considerar a conexão inativa (padrão 90s). |
| `opts.MinReconnectDelay` | `time.Duration` | Não | Espera inicial antes da primeira reconexão. |
| `opts.MaxReconnectDelay` | `time.Duration` | Não | Espera máxima entre tentativas de reconexão. |
| `opts.MinHealthyDuration` | `time.Duration` | Não | Tempo de conexão estável necessário para zerar o recuo de reconexão. |
| `opts.DedupWindow` | `int` | Não | Quantidade de IDs recentes mantidos para evitar duplicatas (padrão 1024). |
| `opts.MaxEventBytes` | `int` | Não | Tamanho máximo em bytes de um único evento SSE (padrão 4 MiB). |

**Retorno:** `iter.Seq2[StreamEvent, error]`. Devolve um iterador Go (iter.Seq2) que entrega cada StreamEvent decodificado até o contexto ser cancelado ou ocorrer erro fatal.

**Erros para tratar:**

- `ErrStreamClosed`: O servidor encerrou o stream com Reconnect desligado. Reabra a conexão ou ligue Reconnect.
- `ErrStreamIdleTimeout`: Nenhum dado chegou dentro do IdleTimeout com Reconnect desligado. Verifique a rede ou ligue Reconnect.
- `ErrUnexpectedContentType`: O servidor não respondeu com text/event-stream. Confira a URL base e possíveis proxies intermediários.
- `ErrInvalidEvent`: O evento recebido não pôde ser decodificado como JSON válido. Registre o erro e inspecione a versão da API.
- `ErrEventTooLarge`: Um evento ultrapassou MaxEventBytes. Aumente MaxEventBytes se payloads maiores forem esperados.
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
for item, err := range client.Events.Stream(ctx, orkesio.StreamOptions{
	Events:    []orkesio.EventType{orkesio.EventMessageReceived},
	Reconnect: true,
}) {
	if err != nil {
		return err
	}
	fmt.Println(item.Event.ID, item.Event.Type)
	break
}
```

