# Account (Orkesio SDK para Go)

Consulta e ajuste de privacidade da conta WhatsApp, dispositivos vinculados, sincronização inicial de histórico e limites de novas conversas.

### Account.GetPrivacy

Consulta as configurações atuais de privacidade da conta WhatsApp vinculada à caixa de entrada.

**Quando usar:** Use antes de alterar a privacidade da conta para conferir as regras vigentes de visto por último, grupos e leitura.

**Rota da API:** `GET /inbox/privacy` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccountService) GetPrivacy(ctx context.Context) (InboxPrivacy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(InboxPrivacy, *Response, error)`. Devolve InboxPrivacy com as regras de visto por último, foto, recados, grupos, chamadas e confirmações de leitura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GroupAdd` | `string` | Regra de quem pode adicionar a conta a grupos. |
| `LastSeen` | `string` | Regra de quem pode ver o horário de visto por último. |
| `Status` | `string` | Regra de quem pode ver as atualizações de Status. |
| `ProfilePicture` | `string` | Regra de quem pode ver a foto de perfil. |
| `ReadReceipts` | `string` | Configuração de confirmações de leitura ("all" ou "none"). |
| `Online` | `string` | Visibilidade de presença online ("all" ou "match_last_seen"). |
| `CallAdd` | `string` | Regra de quem pode ligar para a conta. |
| `DefaultEphemeralSeconds` | `*int` | Duração padrão em segundos das mensagens temporárias em novas conversas. |
| `LinkPreviews` | `string` | Configuração de exibição automática de prévias de links. |
| `Messages` | `string` | Regra de quem pode enviar mensagens para a conta. |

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
priv, _, err := client.Account.GetPrivacy(ctx)
if err != nil {
	return err
}
fmt.Println(priv.ReadReceipts, priv.GroupAdd)
```

### Account.HistorySyncStatus

Consulta o andamento e o diagnóstico da sincronização inicial de histórico após o pareamento da caixa de entrada.

**Quando usar:** Use após parear uma caixa de entrada para acompanhar o progresso da sincronização inicial de mensagens e webhooks.

**Rota da API:** `GET /inbox/history-sync` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccountService) HistorySyncStatus(ctx context.Context) (HistorySyncStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(HistorySyncStatus, *Response, error)`. Devolve HistorySyncStatus com percentual de progresso, contadores recebidos e entregas em webhooks.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RequestID` | `string` | Identificador da solicitação de sincronização ativa, quando houver. |
| `Progress` | `int` | Percentual de conclusão da sincronização (0 a 100). |
| `ProcessingStopped` | `bool` | Indica se o processamento da sincronização foi interrompido. |
| `ProcessingComplete` | `bool` | Indica se o processamento da sincronização foi concluído. |
| `PendingEmissions` | `int` | Quantidade de lotes de histórico ainda aguardando emissão. |
| `TotalBatches` | `int` | Quantidade total de lotes de histórico previstos. |
| `DeliveryStatus` | `string` | Estado geral da entrega dos eventos de histórico. |
| `PairedAt` | `*string` | Data e hora em UTC do pareamento da caixa de entrada, quando conhecida. |
| `Diagnosis` | `[]string` | Lista de mensagens de diagnóstico sobre o andamento da sincronização. |
| `NoWebhookConfigured` | `bool` | Indica se não há nenhum webhook configurado para receber eventos de histórico. |
| `SerializationFailures` | `int` | Quantidade de falhas ao serializar registros de histórico. |
| `Received` | `*HistorySyncReceived` | Contadores detalhados de registros recebidos do WhatsApp. |
| `Emitted` | `map[string]HistorySyncEmittedCount` | Contadores de eventos de histórico emitidos, agrupados por tipo de evento. |
| `Webhooks` | `[]HistorySyncWebhookSummary` | Resumo de entrega de histórico para cada webhook configurado. |
| `Events` | `[]HistorySyncEvent` | Lista de eventos recentes de diagnóstico da sincronização. |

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
syncStatus, _, err := client.Account.HistorySyncStatus(ctx)
if err != nil {
	return err
}
fmt.Println(syncStatus.Progress, syncStatus.ProcessingComplete)
```

### Account.ListDevices

Lista todos os dispositivos vinculados à conta WhatsApp da caixa de entrada.

**Quando usar:** Use para auditar quais aparelhos e sessões estão conectados à conta WhatsApp da caixa de entrada.

**Rota da API:** `GET /inbox/devices` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccountService) ListDevices(ctx context.Context) (InboxDevices, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(InboxDevices, *Response, error)`. Devolve InboxDevices com o identificador da conta, o dispositivo atual e a lista de dispositivos vinculados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccountID` | `string` | Identificador da conta WhatsApp pareada. |
| `SelfDevice` | `int` | Identificador numérico do dispositivo correspondente à sessão atual. |
| `Devices` | `[]LinkedDevice` | Lista de todos os dispositivos vinculados à conta. |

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
devs, _, err := client.Account.ListDevices(ctx)
if err != nil {
	return err
}
fmt.Println(devs.AccountID, len(devs.Devices))
```

### Account.MessageLimits

Consulta os limites e eventuais restrições ativas do WhatsApp para iniciar novas conversas a partir da caixa de entrada.

**Quando usar:** Use antes de iniciar prospecções ou campanhas para verificar se há bloqueio temporário ou cota de novas conversas.

**Rota da API:** `GET /inbox/limits` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccountService) MessageLimits(ctx context.Context) (WhatsAppMessageLimits, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(WhatsAppMessageLimits, *Response, error)`. Devolve WhatsAppMessageLimits indicando se a conta pode abrir novas conversas, a cota usada e eventual restrição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CanStartChats` | `bool` | Indica se a conta pode iniciar novas conversas neste momento. |
| `Restriction` | `*MessageLimitRestriction` | Detalhes da restrição ativa, quando existir. |
| `Quota` | `*MessageLimitQuota` | Dados de uso e teto da cota atual, quando disponíveis. |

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
limits, _, err := client.Account.MessageLimits(ctx)
if err != nil {
	return err
}
fmt.Println(limits.CanStartChats)
```

### Account.UpdatePrivacy

Atualiza uma ou mais configurações de privacidade da conta WhatsApp vinculada à caixa de entrada. Envie apenas os campos que deseja mudar. Nunca é repetida automaticamente.

**Quando usar:** Use para ajustar quem pode ver foto, recados, status online ou adicionar o número em grupos.

**Rota da API:** `PATCH /inbox/privacy` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *AccountService) UpdatePrivacy(ctx context.Context, params InboxPrivacyUpdateParams) (InboxPrivacy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.GroupAdd` | `*string` | Não | Atualiza quem pode adicionar a conta a grupos. |
| `params.LastSeen` | `*string` | Não | Atualiza quem pode ver o visto por último. |
| `params.Status` | `*string` | Não | Atualiza quem pode ver as atualizações de Status. |
| `params.ProfilePicture` | `*string` | Não | Atualiza quem pode ver a foto de perfil. |
| `params.ReadReceipts` | `*string` | Não | Atualiza o envio de confirmações de leitura ("all" ou "none"). |
| `params.Online` | `*string` | Não | Atualiza a visibilidade de online ("all" ou "match_last_seen"). |
| `params.CallAdd` | `*string` | Não | Atualiza quem pode ligar para a conta. |
| `params.DefaultEphemeralSeconds` | `*int` | Não | Atualiza o tempo padrão em segundos das mensagens temporárias. |
| `params.LinkPreviews` | `*string` | Não | Atualiza a geração automática de prévias de links. |
| `params.Messages` | `*string` | Não | Atualiza quem pode enviar mensagens para a conta. |

**Retorno:** `(InboxPrivacy, *Response, error)`. Devolve InboxPrivacy com as configurações atualizadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GroupAdd` | `string` | Regra de quem pode adicionar a conta a grupos. |
| `LastSeen` | `string` | Regra de quem pode ver o horário de visto por último. |
| `Status` | `string` | Regra de quem pode ver as atualizações de Status. |
| `ProfilePicture` | `string` | Regra de quem pode ver a foto de perfil. |
| `ReadReceipts` | `string` | Configuração de confirmações de leitura ("all" ou "none"). |
| `Online` | `string` | Visibilidade de presença online ("all" ou "match_last_seen"). |
| `CallAdd` | `string` | Regra de quem pode ligar para a conta. |
| `DefaultEphemeralSeconds` | `*int` | Duração padrão em segundos das mensagens temporárias em novas conversas. |
| `LinkPreviews` | `string` | Configuração de exibição automática de prévias de links. |
| `Messages` | `string` | Regra de quem pode enviar mensagens para a conta. |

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
rr := "all"
priv, _, err := client.Account.UpdatePrivacy(ctx, orkesio.InboxPrivacyUpdateParams{
	ReadReceipts: &rr,
})
if err != nil {
	return err
}
fmt.Println(priv.ReadReceipts)
```

