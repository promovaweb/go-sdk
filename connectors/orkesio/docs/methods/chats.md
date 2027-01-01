# Chats (Orkesio SDK para Go)

Listagem, busca, contagem, edição, resolução, notas, foto de perfil, sincronização de histórico, presença e exclusão de conversas.

### Chats.All

Percorre automaticamente todas as páginas de conversas que atendem aos filtros informados.

**Quando usar:** Use para percorrer todas as conversas compatíveis com seus filtros sem controlar cursor manualmente.

**Rota da API:** Iterador de paginação que chama repetidamente GET /chats até esgotar os cursores.

```go
func (s *ChatsService) All(ctx context.Context, params ChatListParams) iter.Seq2[Chat, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Texto buscado no nome, telefone ou conteúdo da conversa. |
| `params.Type` | `string` | Não | Tipo de conversa ("direct", "group", "newsletter", "broadcast", "status" ou "channel"). |
| `params.Archived` | `*bool` | Não | Filtra conversas arquivadas (true) ou não arquivadas (false). |
| `params.Pinned` | `*bool` | Não | Filtra conversas fixadas (true) ou não fixadas (false). |
| `params.Unread` | `*bool` | Não | Filtra conversas com mensagens não lidas (true) ou já lidas (false). |
| `params.Blocked` | `*bool` | Não | Filtra contatos bloqueados (true) ou ativos (false). |
| `params.LabelID` | `string` | Não | Filtra por identificador de etiqueta do WhatsApp Business. |
| `params.AwaitingReply` | `*bool` | Não | Filtra conversas aguardando resposta (true) ou já respondidas (false). |
| `params.LeadStatus` | `string` | Não | Filtra pelo estágio do lead no funil do CRM. |
| `params.AssignedTo` | `string` | Não | Filtra pelo identificador do atendente responsável. |
| `params.TicketOpen` | `*bool` | Não | Filtra por chamado aberto (true) ou fechado (false). |
| `params.Tag` | `string` | Não | Filtra por tag do CRM. |
| `params.Sort` | `string` | Não | Critério de ordenação das conversas. |
| `params.Filter` | `string` | Não | Expressão de filtro avançado. |
| `params.Match` | `string` | Não | Modo de combinação dos filtros. |
| `params.Total` | `*bool` | Não | Quando ligado, solicita o cálculo do total de conversas encontradas. |

**Retorno:** `iter.Seq2[Chat, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Chat por vez.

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
unread := true
for chat, err := range client.Chats.All(ctx, orkesio.ChatListParams{Unread: &unread, ListOptions: orkesio.ListOptions{Limit: 25}}) {
	if err != nil {
		return err
	}
	fmt.Println(chat.ID, chat.Name)
}
```

### Chats.Count

Consulta a contagem consolidada de conversas (totais, abertas, arquivadas, grupos, bloqueadas, por etiqueta, atendente e tag).

**Quando usar:** Use para montar indicadores de atendimento (abertas, não lidas, por etiqueta ou atendente) sem listar todas as conversas.

**Rota da API:** `GET /chats/count` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) Count(ctx context.Context) (ChatCount, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(ChatCount, *Response, error)`. Devolve ChatCount com os totais e contadores de não lidas por categoria.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TotalChats` | `*ChatCountBucket` | Totais gerais de conversas e não lidas. |
| `OpenChats` | `*ChatCountBucket` | Totais de conversas abertas e não lidas. |
| `ArchivedChats` | `*ChatCountBucket` | Totais de conversas arquivadas e não lidas. |
| `GroupChats` | `*ChatCountBucket` | Totais de conversas em grupo e não lidas. |
| `BlockedChats` | `*ChatCountBucket` | Totais de conversas bloqueadas e não lidas. |
| `LabelCounts` | `[]ChatNamedCount` | Contagem de conversas agrupada por etiqueta do WhatsApp Business. |
| `AttendantCounts` | `[]ChatNamedCount` | Contagem de conversas agrupada por atendente. |
| `TagCounts` | `[]ChatTagCount` | Contagem de conversas agrupada por tag do CRM. |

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
cnt, _, err := client.Chats.Count(ctx)
if err != nil {
	return err
}
fmt.Println(cnt.TotalChats != nil)
```

### Chats.Delete

Exclui uma conversa e suas mensagens no WhatsApp, no armazenamento local da Orkesio ou em ambos. Ação irreversível: o histórico apagado não pode ser recuperado. Nunca é repetida automaticamente.

**Quando usar:** Use quando precisar remover definitivamente o histórico de uma conversa na Orkesio ou no WhatsApp.

**Rota da API:** `DELETE /chats/{chat_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) Delete(ctx context.Context, chatID string, params ChatDeleteParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `chatID` | `string` | Sim | Identificador da conversa a excluir. |
| `params.WhatsApp` | `*bool` | Não | Quando ligado, exclui a conversa também no WhatsApp vinculado. |
| `params.Local` | `*bool` | Não | Quando ligado, exclui a conversa do armazenamento local da Orkesio. |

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
localOnly := true
if _, err := client.Chats.Delete(ctx, "chat_exemplo_001", orkesio.ChatDeleteParams{
	Local: &localOnly,
}); err != nil {
	return err
}
```

### Chats.Get

Busca os detalhes completos de uma conversa específica, incluindo dados do lead e última mensagem.

**Quando usar:** Use para carregar os metadados completos de uma conversa antes de responder ou atualizar o atendimento.

**Rota da API:** `GET /chats/{chat_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) Get(ctx context.Context, chatID string, includePicture bool) (Chat, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `chatID` | `string` | Sim | Identificador da conversa consultada. |
| `includePicture` | `bool` | Sim | Quando ligado, solicita a inclusão da URL da foto de perfil na resposta. |

**Retorno:** `(Chat, *Response, error)`. Devolve o objeto Chat encontrado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da conversa (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). |
| `LID` | `string` | Identificador vinculado (LID) do contato no WhatsApp, quando disponível. |
| `Type` | `string` | Tipo da conversa ("direct", "group", "newsletter", "broadcast", "status" ou "channel"). |
| `Name` | `string` | Nome de exibição da conversa. |
| `ContactName` | `string` | Nome salvo na agenda do WhatsApp. |
| `PushName` | `string` | Nome público configurado pelo contato no WhatsApp. |
| `Username` | `string` | Identificador @username do contato no WhatsApp, quando disponível. |
| `Phone` | `string` | Número de telefone do contato, quando disponível. |
| `LeadID` | `string` | Identificador do lead no CRM associado a conversas diretas. |
| `Lead` | `*Lead` | Dados completos do lead no CRM quando devolvidos junto com a conversa. |
| `AssignedTo` | `string` | Identificador do atendente responsável pela conversa. |
| `AssignedUser` | `*AssignedUser` | Detalhes do atendente atribuído, quando presente. |
| `TicketOpen` | `bool` | Indica se há chamado de atendimento aberto nesta conversa. |
| `AwaitingReply` | `bool` | Indica se a conversa está aguardando resposta da equipe. |
| `ReplyWindowUntil` | `string` | Data e hora em UTC de término da janela de resposta, quando aplicável. |
| `Archived` | `bool` | Indica se a conversa está arquivada. |
| `Pinned` | `bool` | Indica se a conversa está fixada no topo. |
| `MutedUntil` | `string` | Data e hora em UTC até quando as notificações estão silenciadas. |
| `UnreadCount` | `int` | Quantidade de mensagens não lidas na conversa. |
| `Blocked` | `bool` | Indica se o contato está bloqueado. |
| `EphemeralSeconds` | `int` | Duração em segundos das mensagens temporárias na conversa. |
| `Labels` | `[]string` | Lista de identificadores de etiquetas do WhatsApp Business aplicadas. |
| `PictureURL` | `string` | URL da foto de perfil em resolução completa. |
| `PicturePreviewURL` | `string` | URL da miniatura da foto de perfil. |
| `LastMessageAt` | `*time.Time` | Data e hora em UTC da mensagem mais recente. |
| `LastMessageID` | `string` | Identificador da mensagem mais recente. |
| `LastMessagePreview` | `string` | Trecho resumido da última mensagem. |
| `LastMessageType` | `string` | Tipo de conteúdo da última mensagem. |
| `LastMessageDirection` | `string` | Direção da última mensagem ("in" recebida ou "out" enviada). |
| `LastMessageAuthor` | `*Participant` | Autor da última mensagem da conversa. |
| `Group` | `*ChatGroupInfo` | Resumo de metadados de grupo quando a conversa é um grupo. |
| `IsBusiness` | `bool` | Indica se o contato usa conta WhatsApp Business. |
| `BusinessName` | `string` | Nome comercial verificado do contato, quando presente. |
| `CommonGroups` | `[]ChatCommonGroup` | Grupos em comum com este contato. |
| `Notes` | `string` | Anotações do WhatsApp Business registradas na conversa. |
| `Ad` | `*ChatAdReferral` | Dados de origem de anúncio Click-to-WhatsApp, quando presentes. |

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
chat, _, err := client.Chats.Get(ctx, "chat_exemplo_001", false)
if err != nil {
	return err
}
fmt.Println(chat.Name, chat.AwaitingReply)
```

### Chats.List

Lista uma página de conversas da caixa de entrada com filtros de atendimento, etiquetas e CRM.

**Quando usar:** Use para montar filas de atendimento paginadas filtrando por não lidas, aguardando resposta, etiqueta ou responsável.

**Rota da API:** `GET /chats` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) List(ctx context.Context, params ChatListParams) (Page[Chat], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Texto buscado no nome, telefone ou conteúdo da conversa. |
| `params.Type` | `string` | Não | Tipo de conversa ("direct", "group", "newsletter", "broadcast", "status" ou "channel"). |
| `params.Archived` | `*bool` | Não | Filtra conversas arquivadas (true) ou não arquivadas (false). |
| `params.Pinned` | `*bool` | Não | Filtra conversas fixadas (true) ou não fixadas (false). |
| `params.Unread` | `*bool` | Não | Filtra conversas com mensagens não lidas (true) ou já lidas (false). |
| `params.Blocked` | `*bool` | Não | Filtra contatos bloqueados (true) ou ativos (false). |
| `params.LabelID` | `string` | Não | Filtra por identificador de etiqueta do WhatsApp Business. |
| `params.AwaitingReply` | `*bool` | Não | Filtra conversas aguardando resposta (true) ou já respondidas (false). |
| `params.LeadStatus` | `string` | Não | Filtra pelo estágio do lead no funil do CRM. |
| `params.AssignedTo` | `string` | Não | Filtra pelo identificador do atendente responsável. |
| `params.TicketOpen` | `*bool` | Não | Filtra por chamado aberto (true) ou fechado (false). |
| `params.Tag` | `string` | Não | Filtra por tag do CRM. |
| `params.Sort` | `string` | Não | Critério de ordenação das conversas. |
| `params.Filter` | `string` | Não | Expressão de filtro avançado. |
| `params.Match` | `string` | Não | Modo de combinação dos filtros. |
| `params.Total` | `*bool` | Não | Quando ligado, solicita o cálculo do total de conversas encontradas. |

**Retorno:** `(Page[Chat], *Response, error)`. Devolve Page[Chat] com as conversas da página e o cursor da próxima.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `NextCursor` | `string` | Marcador para solicitar a próxima página, ou vazio quando acabou. |
| `Total` | `*int` | Total estimado de registros quando solicitado ou suportado pelo endpoint. |
| `TotalCapped` | `bool` | Indica se o valor de Total atingiu o teto de contagem do servidor. |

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
awaiting := true
page, _, err := client.Chats.List(ctx, orkesio.ChatListParams{AwaitingReply: &awaiting, ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Chats.Picture

Obtém a URL da foto de perfil de uma conversa ou grupo.

**Quando usar:** Use para obter ou atualizar o avatar de um contato ou grupo sob demanda.

**Rota da API:** `GET /chats/{chat_id}/picture` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) Picture(ctx context.Context, chatID string, params ChatPictureParams) (ChatPicture, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `chatID` | `string` | Sim | Identificador da conversa consultada. |
| `params.Size` | `string` | Não | Tamanho desejado ("preview" ou "full"). |
| `params.Force` | `*bool` | Não | Quando ligado, ignora cache e busca a foto atual no WhatsApp. |

**Retorno:** `(ChatPicture, *Response, error)`. Devolve ChatPicture contendo a URL da foto de perfil.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `URL` | `string` | Endereço da imagem de perfil retornada. |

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
pic, _, err := client.Chats.Picture(ctx, "chat_exemplo_001", orkesio.ChatPictureParams{Size: "preview"})
if err != nil {
	return err
}
fmt.Println(pic.URL)
```

### Chats.RefreshNotes

Recarrega as anotações do WhatsApp Business associadas a uma conversa. Nunca é repetida automaticamente.

**Quando usar:** Use para buscar novamente as anotações salvas no WhatsApp Business para uma conversa específica.

**Rota da API:** `POST /chats/notes/refresh` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) RefreshNotes(ctx context.Context, params ChatRefreshNotesParams) (ChatNotes, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.ChatID` | `string` | Sim | Identificador da conversa alvo. |
| `params.Force` | `*bool` | Não | Quando ligado, força nova busca direta no WhatsApp. |

**Retorno:** `(ChatNotes, *Response, error)`. Devolve ChatNotes com o texto atualizado das anotações e a origem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Notes` | `string` | Texto atual das anotações da conversa. |
| `Source` | `string` | Origem dos dados carregados (por exemplo, whatsapp). |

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
force := true
notes, _, err := client.Chats.RefreshNotes(ctx, orkesio.ChatRefreshNotesParams{
	ChatID: "chat_exemplo_001",
	Force:  &force,
})
if err != nil {
	return err
}
fmt.Println(notes.Notes)
```

### Chats.RequestHistory

Solicita mensagens mais antigas de uma conversa diretamente ao aparelho vinculado. Nunca é repetida automaticamente.

**Quando usar:** Use quando precisar puxar mensagens mais antigas de uma conversa diretamente do celular vinculado.

**Rota da API:** `POST /chats/history-sync` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) RequestHistory(ctx context.Context, params ChatHistorySyncParams) (ChatHistorySyncResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.ChatID` | `string` | Sim | Identificador da conversa alvo. |
| `params.Count` | `*int` | Não | Quantidade de mensagens antigas pedidas neste lote. |
| `params.BeforeID` | `string` | Não | ID da mensagem mais antiga já conhecida como ponto de corte. |
| `params.BeforeAt` | `string` | Não | Data e hora em UTC usadas como ponto de corte. |
| `params.BeforeDirection` | `string` | Não | Direção da mensagem âncora ("in" ou "out"). |
| `params.RequestID` | `string` | Não | Identificador de uma solicitação anterior para continuar a busca. |
| `params.Mode` | `string` | Não | Modo de sincronização aceito pela API. |
| `params.Wait` | `*bool` | Não | Quando ligado, aguarda o lote chegar antes de encerrar a chamada. |
| `params.TimeoutMS` | `*int` | Não | Tempo máximo de espera em milissegundos quando Wait está ligado. |

**Retorno:** `(ChatHistorySyncResult, *Response, error)`. Devolve ChatHistorySyncResult com status, mensagens recebidas e parâmetros do próximo lote.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RequestID` | `string` | Identificador desta solicitação de histórico. |
| `Status` | `string` | Situação atual da sincronização solicitada. |
| `HasMore` | `*bool` | Indica se ainda existem mensagens mais antigas disponíveis. |
| `HistoryAccess` | `string` | Estado da permissão de acesso ao histórico no aparelho. |
| `ReceivedMessages` | `int` | Quantidade de mensagens recebidas neste lote. |
| `Messages` | `[]Message` | Mensagens devolvidas na resposta quando Wait está ligado. |
| `NextRequest` | `json.RawMessage` | Parâmetros JSON brutos para solicitar o próximo lote mais antigo. |
| `Error` | `string` | Mensagem de erro caso a sincronização tenha falhado. |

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
count := 20
res, _, err := client.Chats.RequestHistory(ctx, orkesio.ChatHistorySyncParams{
	ChatID: "chat_exemplo_001",
	Count:  &count,
})
if err != nil {
	return err
}
fmt.Println(res.Status, res.ReceivedMessages)
```

### Chats.Resolve

Marca uma ou mais conversas que estavam aguardando resposta como resolvidas. Nunca é repetida automaticamente.

**Quando usar:** Use ao concluir um atendimento para tirar uma ou mais conversas da fila de aguardando resposta.

**Rota da API:** `POST /chats/resolve` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) Resolve(ctx context.Context, params ChatResolveParams) (ChatResolveResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Chats.ChatID` | `string` | Sim | Identificador da conversa a resolver. |
| `params.Chats.LastMessageAt` | `string` | Não | Data e hora em UTC opcionais para limitar a resolução até esta mensagem. |

**Retorno:** `(ChatResolveResult, *Response, error)`. Devolve ChatResolveResult com a quantidade de conversas resolvidas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Resolved` | `int` | Quantidade de conversas marcadas como resolvidas. |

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
res, _, err := client.Chats.Resolve(ctx, orkesio.ChatResolveParams{
	Chats: []orkesio.ChatResolveItem{{ChatID: "chat_exemplo_001"}},
})
if err != nil {
	return err
}
fmt.Println(res.Resolved)
```

### Chats.SendPresence

Envia um indicador de presença (digitando, gravando áudio ou pausado) para uma conversa. Atenção: o status aparece em tempo real para o cliente final no WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para mostrar "digitando" ou "gravando áudio" enquanto o sistema prepara uma resposta ao cliente.

**Rota da API:** `POST /chats/presence` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) SendPresence(ctx context.Context, params ChatPresenceParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.ChatID` | `string` | Sim | Identificador da conversa destino. |
| `params.State` | `string` | Sim | Presença exibida ao contato ("composing", "recording" ou "paused"). |
| `params.DurationMS` | `*int` | Não | Duração opcional em milissegundos para manter o indicador. |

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
dur := 3000
if _, err := client.Chats.SendPresence(ctx, orkesio.ChatPresenceParams{
	ChatID:     "chat_exemplo_001",
	State:      "composing",
	DurationMS: &dur,
}); err != nil {
	return err
}
```

### Chats.Update

Atualiza atributos de atendimento e organização de uma conversa (responsável, chamado, arquivamento, fixação, silenciamento, mensagens temporárias, etiquetas e notas). Nunca é repetida automaticamente.

**Quando usar:** Use para atribuir atendente, abrir ou fechar chamado, arquivar, fixar ou alterar etiquetas de uma conversa.

**Rota da API:** `PATCH /chats` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ChatsService) Update(ctx context.Context, params ChatUpdateParams) (Chat, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.ChatID` | `string` | Sim | Identificador da conversa a atualizar. |
| `params.AssignedTo` | `*string` | Não | Atribui a conversa a um atendente específico. |
| `params.TicketOpen` | `*bool` | Não | Abre (true) ou fecha (false) o chamado de atendimento. |
| `params.Archived` | `*bool` | Não | Arquiva (true) ou desarquiva (false) a conversa. |
| `params.Pinned` | `*bool` | Não | Fixa (true) ou desfixa (false) a conversa no topo. |
| `params.MutedUntil` | `*string` | Não | Define data e hora em UTC para silenciar ou vazio para reativar. |
| `params.Unread` | `*bool` | Não | Marca a conversa como não lida (true) ou lida (false). |
| `params.EphemeralSeconds` | `*int` | Não | Define o tempo em segundos das mensagens temporárias. |
| `params.Labels` | `[]string` | Não | Substitui todas as etiquetas do WhatsApp Business da conversa. |
| `params.AddLabels` | `[]string` | Não | Adiciona etiquetas sem remover as atuais. |
| `params.RemoveLabels` | `[]string` | Não | Remove etiquetas específicas da conversa. |
| `params.Notes` | `*string` | Não | Atualiza as anotações do WhatsApp Business da conversa. |

**Retorno:** `(Chat, *Response, error)`. Devolve o objeto Chat atualizado e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da conversa (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). |
| `LID` | `string` | Identificador vinculado (LID) do contato no WhatsApp, quando disponível. |
| `Type` | `string` | Tipo da conversa ("direct", "group", "newsletter", "broadcast", "status" ou "channel"). |
| `Name` | `string` | Nome de exibição da conversa. |
| `ContactName` | `string` | Nome salvo na agenda do WhatsApp. |
| `PushName` | `string` | Nome público configurado pelo contato no WhatsApp. |
| `Username` | `string` | Identificador @username do contato no WhatsApp, quando disponível. |
| `Phone` | `string` | Número de telefone do contato, quando disponível. |
| `LeadID` | `string` | Identificador do lead no CRM associado a conversas diretas. |
| `Lead` | `*Lead` | Dados completos do lead no CRM quando devolvidos junto com a conversa. |
| `AssignedTo` | `string` | Identificador do atendente responsável pela conversa. |
| `AssignedUser` | `*AssignedUser` | Detalhes do atendente atribuído, quando presente. |
| `TicketOpen` | `bool` | Indica se há chamado de atendimento aberto nesta conversa. |
| `AwaitingReply` | `bool` | Indica se a conversa está aguardando resposta da equipe. |
| `ReplyWindowUntil` | `string` | Data e hora em UTC de término da janela de resposta, quando aplicável. |
| `Archived` | `bool` | Indica se a conversa está arquivada. |
| `Pinned` | `bool` | Indica se a conversa está fixada no topo. |
| `MutedUntil` | `string` | Data e hora em UTC até quando as notificações estão silenciadas. |
| `UnreadCount` | `int` | Quantidade de mensagens não lidas na conversa. |
| `Blocked` | `bool` | Indica se o contato está bloqueado. |
| `EphemeralSeconds` | `int` | Duração em segundos das mensagens temporárias na conversa. |
| `Labels` | `[]string` | Lista de identificadores de etiquetas do WhatsApp Business aplicadas. |
| `PictureURL` | `string` | URL da foto de perfil em resolução completa. |
| `PicturePreviewURL` | `string` | URL da miniatura da foto de perfil. |
| `LastMessageAt` | `*time.Time` | Data e hora em UTC da mensagem mais recente. |
| `LastMessageID` | `string` | Identificador da mensagem mais recente. |
| `LastMessagePreview` | `string` | Trecho resumido da última mensagem. |
| `LastMessageType` | `string` | Tipo de conteúdo da última mensagem. |
| `LastMessageDirection` | `string` | Direção da última mensagem ("in" recebida ou "out" enviada). |
| `LastMessageAuthor` | `*Participant` | Autor da última mensagem da conversa. |
| `Group` | `*ChatGroupInfo` | Resumo de metadados de grupo quando a conversa é um grupo. |
| `IsBusiness` | `bool` | Indica se o contato usa conta WhatsApp Business. |
| `BusinessName` | `string` | Nome comercial verificado do contato, quando presente. |
| `CommonGroups` | `[]ChatCommonGroup` | Grupos em comum com este contato. |
| `Notes` | `string` | Anotações do WhatsApp Business registradas na conversa. |
| `Ad` | `*ChatAdReferral` | Dados de origem de anúncio Click-to-WhatsApp, quando presentes. |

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
archived := true
chat, _, err := client.Chats.Update(ctx, orkesio.ChatUpdateParams{
	ChatID:   "chat_exemplo_001",
	Archived: &archived,
})
if err != nil {
	return err
}
fmt.Println(chat.Archived)
```

