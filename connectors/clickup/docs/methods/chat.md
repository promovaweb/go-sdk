# Chat (ClickUp SDK para Go)

Gerencia canais, mensagens, respostas, reações e seguidores do ClickUp Chat na API v3.

### Chat.AllChannels

Percorre automaticamente todos os canais de chat de um espaço de trabalho, seguindo cada cursor de paginação da API v3 até o fim.

**Quando usar:** Use quando quiser listar todos os canais disponíveis sem escrever manualmente o laço de paginação por cursor.

**Rota da API:** Iterador de paginação que chama internamente Chat.ListChannels seguindo cada cursor retornado pela API v3 até encerrar a lista.

```go
func (s *ChatService) AllChannels(ctx context.Context, workspaceID string, opts *ChatListChannelsOptions) iter.Seq2[ChatListChannelsResponseDataItem, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.DescriptionFormat` | `string` | Não | Formato desejado para a descrição de cada canal. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de canais. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de canais retornados por página. |
| `opts.IsFollower` | `*bool` | Não | Filtra canais conforme o usuário autenticado os acompanha ou não. |
| `opts.IncludeClosed` | `*bool` | Não | Indica se canais encerrados ou arquivados também devem aparecer. |
| `opts.WithMessageSince` | `*float64` | Não | Retorna apenas canais com mensagens registradas a partir deste instante em milissegundos. |
| `opts.ChannelTypes` | `[]string` | Não | Tipos de canal que devem ser incluídos na listagem. |

**Retorno:** `iter.Seq2[ChatListChannelsResponseDataItem, error]`. Um iterador sequencial que entrega cada canal encontrado e para com erro se alguma página falhar.

**Erros para tratar:**

- `ErrUnauthorized`: A autenticação falhou durante a leitura dos canais. Confira o token configurado.
- `ErrForbidden`: A conta não tem permissão para listar canais de chat neste espaço de trabalho.
- `ErrRateLimited`: Limite de chamadas atingido ao avançar as páginas. Aguarde antes de retomar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for ch, err := range client.Chat.AllChannels(ctx, "90123456", nil) {
	if err != nil {
		return err
	}
	fmt.Println(ch.ID, ch.Name)
}
```

### Chat.AllMessages

Percorre automaticamente todas as mensagens de um canal de chat, avançando pelos cursores da API v3 até o final do histórico.

**Quando usar:** Use para ler ou exportar o histórico completo de conversas de um canal sem controlar manualmente o cursor de cada página.

**Rota da API:** Iterador de paginação que chama internamente Chat.ListMessages seguindo cada cursor retornado pela API v3 até terminar.

```go
func (s *ChatService) AllMessages(ctx context.Context, workspaceID, channelID string, opts *ChatListMessagesOptions) iter.Seq2[ChatListMessagesResponseDataItem, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal de chat cujas mensagens serão percorridas. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de mensagens. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de mensagens retornadas por página. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo das mensagens retornadas. |

**Retorno:** `iter.Seq2[ChatListMessagesResponseDataItem, error]`. Um iterador sequencial que entrega cada mensagem do canal e interrompe com erro se alguma chamada falhar.

**Erros para tratar:**

- `ErrUnauthorized`: O token não foi aceito pela API. Verifique a credencial usada.
- `ErrForbidden`: A conta não tem acesso às mensagens deste canal.
- `ErrNotFound`: O canal informado não existe ou não está visível para esta conta.
- `ErrRateLimited`: Cota de requisições atingida durante a leitura. Espere antes de continuar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for msg, err := range client.Chat.AllMessages(ctx, "90123456", "chan_001", nil) {
	if err != nil {
		return err
	}
	fmt.Println(msg.ID, msg.Content)
}
```

### Chat.CreateChannel

Cria um novo canal de chat no espaço de trabalho com nome, descrição, tópico, visibilidade e participantes iniciais.

**Quando usar:** Use para abrir um canal dedicado a um projeto, equipe ou assunto específico dentro do ClickUp Chat.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/channels`

```go
func (s *ChatService) CreateChannel(ctx context.Context, workspaceID string, req ChatCreateChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Description` | `*string` | Não | Descrição explicativa do propósito do canal. |
| `req.Name` | `string` | Não | Nome do canal a ser criado. |
| `req.Topic` | `*string` | Não | Assunto ou tópico exibido no cabeçalho do canal. |
| `req.UserIDs` | `[]string` | Não | Identificadores únicos dos usuários convidados inicialmente, até 100 participantes. |
| `req.Visibility` | `*string` | Não | Visibilidade do canal, assumindo acesso público quando omitida. |

**Retorno:** `(ChatCreateChannelResponse, *Response, error)`. Os dados do canal recém-criado, incluindo identificador, nome, visibilidade e links para membros e seguidores, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelsResponseDataItem` | Dados completos do canal de chat. |

**Erros para tratar:**

- `ErrBadRequest`: Algum campo do canal está inválido, como nome vazio ou visibilidade desconhecida. Revise os dados enviados.
- `ErrForbidden`: A conta não tem permissão para criar canais neste espaço de trabalho.
- `ErrWriteResponseUnreadable`: O canal foi aceito pelo servidor, mas a resposta não pôde ser lida. Liste os canais antes de criar outro.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
desc := "Alinhamento diário de entregas."
vis := "PUBLIC"
res, _, err := client.Chat.CreateChannel(ctx, "90123456", clickup.ChatCreateChannelRequest{
	Name:        "operacao-diaria",
	Description: &desc,
	Visibility:  &vis,
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Name)
```

### Chat.CreateDirectMessageChannel

Abre um canal de mensagem direta entre os usuários informados, ou um espaço pessoal de anotações quando nenhum participante é enviado.

**Quando usar:** Use para iniciar uma conversa privada direta com uma pessoa ou pequeno grupo de até 15 participantes antes de enviar mensagens.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/channels/direct_message`

```go
func (s *ChatService) CreateDirectMessageChannel(ctx context.Context, workspaceID string, req ChatCreateDirectMessageChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.UserIDs` | `[]string` | Não | Identificadores únicos dos participantes da conversa direta, até 15 usuários; lista vazia cria uma conversa consigo mesmo. |

**Retorno:** `(ChatCreateChannelResponse, *Response, error)`. Os dados do canal de mensagem direta criado ou reutilizado, com identificador e metadados da sala, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelsResponseDataItem` | Dados completos do canal de chat. |

**Erros para tratar:**

- `ErrBadRequest`: A lista de participantes é inválida ou ultrapassa o limite de 15 usuários. Confira os identificadores informados.
- `ErrForbidden`: A conta não pode iniciar conversas diretas com um ou mais usuários informados.
- `ErrWriteResponseUnreadable`: O servidor aceitou a criação da conversa direta, mas a resposta não pôde ser lida. Consulte os canais antes de repetir.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
res, _, err := client.Chat.CreateDirectMessageChannel(ctx, "90123456", clickup.ChatCreateDirectMessageChannelRequest{
	UserIDs: []string{"18345678", "18345679"},
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Type)
```

### Chat.CreateLocationChannel

Cria um canal de chat vinculado a um espaço, pasta ou lista específica do espaço de trabalho.

**Quando usar:** Use quando quiser associar a conversa diretamente a um local da hierarquia do ClickUp para manter mensagens e tarefas no mesmo contexto.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/channels/location`

```go
func (s *ChatService) CreateLocationChannel(ctx context.Context, workspaceID string, req ChatCreateLocationChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Description` | `*string` | Não | Descrição do canal vinculado ao local. |
| `req.Topic` | `*string` | Não | Tópico principal do canal. |
| `req.UserIDs` | `[]string` | Não | Identificadores únicos de usuários incluídos no canal, até 100 participantes. |
| `req.Visibility` | `*string` | Não | Visibilidade do canal, assumindo acesso público quando omitida. |
| `req.Location.ID` | `StringID` | Não | Identificador do objeto pai, no formato correspondente ao seu tipo. |
| `req.Location.Type` | `string` | Não | Categoria do objeto pai, como tarefa, espaço, pasta, lista ou visão geral do espaço de trabalho. |

**Retorno:** `(ChatCreateChannelResponse, *Response, error)`. Os dados do canal criado no local indicado, incluindo identificador, parentesco e visibilidade, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelsResponseDataItem` | Dados completos do canal de chat. |

**Erros para tratar:**

- `ErrBadRequest`: O local informado está incompleto ou usa um tipo inválido. Confira o tipo e o identificador do espaço, pasta ou lista.
- `ErrForbidden`: A conta não tem permissão para criar um canal neste local.
- `ErrNotFound`: O espaço, pasta ou lista informado não foi encontrado.
- `ErrWriteResponseUnreadable`: O servidor aceitou a criação, mas não foi possível ler a resposta. Liste os canais para verificar se o canal já existe.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
topic := "Discussões da sprint atual"
res, _, err := client.Chat.CreateLocationChannel(ctx, "90123456", clickup.ChatCreateLocationChannelRequest{
	Topic: &topic,
	Location: clickup.DocsCreateRequestParent{
		ID:   "901200012345",
		Type: "LIST",
	},
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Topic)
```

### Chat.CreateMessage

Envia imediatamente uma mensagem ou publicação em um canal de chat, notificando as pessoas que acompanham o canal. Nunca é repetida automaticamente para evitar envios duplicados.

**Quando usar:** Use para publicar avisos, alertas de sistema ou atualizações diretamente para a equipe em um canal do ClickUp Chat.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages`

```go
func (s *ChatService) CreateMessage(ctx context.Context, workspaceID string, channelID string, req ChatCreateMessageRequest) (ChatCreateMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal onde a mensagem será publicada e entregue aos participantes. |
| `req.Assignee` | `*string` | Não | Identificador do usuário responsável atribuído à mensagem, quando houver. |
| `req.GroupAssignee` | `*string` | Não | Identificador do grupo responsável atribuído à mensagem, quando houver. |
| `req.TriagedAction` | `*float64` | Não | Código da ação de triagem aplicada à mensagem. |
| `req.TriagedObjectID` | `*StringID` | Não | Identificador do objeto resultante da ação de triagem. |
| `req.TriagedObjectType` | `*float64` | Não | Código numérico do tipo de objeto resultante da triagem. |
| `req.Type` | `string` | Não | Define se o envio é uma mensagem comum de chat ou uma postagem estruturada. |
| `req.Content` | `string` | Não | Conteúdo completo da mensagem; em Markdown permite referenciar anexos e formatação rica. |
| `req.Reactions.Date` | `float64` | Não | Momento em que a reação foi adicionada em milissegundos desde a época Unix. |
| `req.Reactions.Reaction` | `string` | Não | Nome ou código do emoji usado na reação. |
| `req.Reactions.UserID` | `StringID` | Não | Identificador do usuário que adicionou a reação. |
| `req.Followers` | `[]string` | Não | Identificadores dos usuários que acompanharão a mensagem. |
| `req.ContentFormat` | `*string` | Não | Formato do texto enviado no conteúdo, com Markdown como padrão. |
| `req.PostData.Subtype.ID` | `StringID` | Não | Identificador único do registro de tempo criado. |
| `req.PostData.Title` | `*string` | Não | Título exibido no topo da postagem. |

**Retorno:** `(ChatCreateMessageResponse, *Response, error)`. Os dados da mensagem publicada, com identificador, conteúdo, autor, data e links de reações e respostas, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PostData` | `ChatCreateMessageResponsePostData` | Título e subtipo da mensagem quando se trata de uma postagem. |
| `Assignee` | `string` | Identificador do usuário responsável pela mensagem, quando houver. |
| `AssignedBy` | `string` | Identificador do usuário que atribuiu a mensagem. |
| `Content` | `string` | Conteúdo completo da mensagem publicada. |
| `Date` | `float64` | Momento de criação da mensagem em milissegundos desde a época Unix. |
| `DateAssigned` | `float64` | Momento em que a mensagem foi atribuída, em milissegundos desde a época Unix. |
| `DateResolved` | `float64` | Momento em que a mensagem foi marcada como resolvida, em milissegundos desde a época Unix. |
| `DateUpdated` | `float64` | Momento da última edição da mensagem em milissegundos desde a época Unix. |
| `GroupAssignee` | `string` | Identificador do grupo responsável pela mensagem, quando houver. |
| `ID` | `StringID` | Identificador único da mensagem. |
| `ParentChannel` | `string` | Identificador do canal de chat ao qual a mensagem pertence. |
| `ParentMessage` | `string` | Identificador da mensagem original quando esta for uma resposta. |
| `Resolved` | `bool` | Indica se a mensagem atribuída foi marcada como resolvida. |
| `ResolvedBy` | `string` | Identificador do usuário que resolveu a mensagem. |
| `TriagedAction` | `float64` | Código da ação de triagem aplicada à mensagem. |
| `TriagedObjectID` | `StringID` | Identificador do objeto gerado pela triagem da mensagem. |
| `TriagedObjectType` | `float64` | Código numérico do tipo de objeto gerado pela triagem. |
| `Type` | `string` | Indica se o registro é uma mensagem comum ou uma postagem de chat. |
| `UserID` | `StringID` | Identificador do usuário autor da mensagem. |
| `Links` | `ChatListMessagesResponseDataItemLinks` | Endereços para consultar reações, respostas e usuários marcados na mensagem. |
| `RepliesCount` | `float64` | Quantidade de respostas registradas na conversa desta mensagem. |

**Erros para tratar:**

- `ErrBadRequest`: O conteúdo ou o tipo da mensagem está inválido. Revise o texto e o formato informados.
- `ErrForbidden`: A conta não tem permissão para publicar mensagens neste canal.
- `ErrNotFound`: O canal informado não foi encontrado.
- `ErrWriteResponseUnreadable`: A mensagem foi aceita pelo servidor e pode já ter sido entregue às pessoas, mas a resposta não pôde ser lida. Consulte o canal antes de reenviar.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
res, _, err := client.Chat.CreateMessage(ctx, "90123456", "chan_001", clickup.ChatCreateMessageRequest{
	Type:    "message",
	Content: "Publicação concluída sem alertas.",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Content)
```

### Chat.CreateReaction

Adiciona uma reação de emoji a uma mensagem existente no ClickUp Chat.

**Quando usar:** Use para sinalizar recebimento, aprovação rápida ou destaque visual em uma mensagem de forma automatizada.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions`

```go
func (s *ChatService) CreateReaction(ctx context.Context, workspaceID string, messageID string, req ChatCreateReactionRequest) (ChatCreateMessageRequestReaction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem que receberá a reação. |
| `req.Reaction` | `string` | Não | Nome do emoji a ser aplicado como reação. |

**Retorno:** `(ChatCreateMessageRequestReaction, *Response, error)`. Os dados da reação registrada, com o nome do emoji, o autor e o horário da criação, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Date` | `float64` | Momento em que a reação foi adicionada em milissegundos desde a época Unix. |
| `Reaction` | `string` | Nome ou código do emoji usado na reação. |
| `UserID` | `StringID` | Identificador do usuário que adicionou a reação. |

**Erros para tratar:**

- `ErrBadRequest`: O nome do emoji enviado não é reconhecido pela API. Confira o identificador da reação.
- `ErrForbidden`: A conta não tem permissão para reagir a esta mensagem.
- `ErrNotFound`: A mensagem informada não foi encontrada.
- `ErrWriteResponseUnreadable`: A reação foi aceita, mas a resposta não pôde ser lida. Liste as reações da mensagem antes de repetir.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
res, _, err := client.Chat.CreateReaction(ctx, "90123456", "msg_001", clickup.ChatCreateReactionRequest{
	Reaction: "thumbsup",
})
if err != nil {
	return err
}
fmt.Println(res.Reaction, res.UserID)
```

### Chat.CreateReplyMessage

Envia uma resposta no tópico de uma mensagem existente no ClickUp Chat, notificando os participantes da conversa e, opcionalmente, o canal inteiro. Nunca é repetida automaticamente.

**Quando usar:** Use para responder a um aviso ou pergunta dentro da mesma conversa sem poluir o fluxo principal do canal.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies`

```go
func (s *ChatService) CreateReplyMessage(ctx context.Context, workspaceID string, messageID string, req ChatCreateReplyMessageRequest) (ChatCreateReplyMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem original à qual esta resposta será vinculada. |
| `req.Assignee` | `*string` | Não | Identificador do usuário responsável atribuído à resposta, quando houver. |
| `req.GroupAssignee` | `*string` | Não | Identificador do grupo responsável atribuído à resposta, quando houver. |
| `req.TriagedAction` | `*float64` | Não | Código da ação de triagem aplicada à resposta. |
| `req.TriagedObjectID` | `*StringID` | Não | Identificador do objeto gerado pela ação de triagem. |
| `req.TriagedObjectType` | `*float64` | Não | Código numérico do tipo de objeto gerado pela triagem. |
| `req.Type` | `string` | Não | Define se a resposta é uma mensagem comum ou uma postagem. |
| `req.Content` | `string` | Não | Conteúdo completo da resposta; em Markdown permite incluir anexos e formatação. |
| `req.Reactions.Date` | `float64` | Não | Momento em que a reação foi adicionada em milissegundos desde a época Unix. |
| `req.Reactions.Reaction` | `string` | Não | Nome ou código do emoji usado na reação. |
| `req.Reactions.UserID` | `StringID` | Não | Identificador do usuário que adicionou a reação. |
| `req.Followers` | `[]string` | Não | Identificadores dos usuários que acompanharão a resposta. |
| `req.ContentFormat` | `*string` | Não | Formato do texto enviado no conteúdo, com Markdown como padrão. |
| `req.PostData.Subtype.ID` | `StringID` | Não | Identificador único do registro de tempo criado. |
| `req.PostData.Title` | `*string` | Não | Título exibido no topo da postagem. |
| `req.SendReplyToChannel` | `*bool` | Não | Indica se a resposta também deve aparecer no feed principal do canal, além da conversa encadeada. |

**Retorno:** `(ChatCreateReplyMessageResponse, *Response, error)`. Os dados da resposta publicada, incluindo identificador, mensagem pai, conteúdo e autor, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PostData` | `ChatCreateMessageResponsePostData` | Título e subtipo da resposta quando publicada como postagem. |
| `Assignee` | `string` | Identificador do usuário responsável pela resposta, quando houver. |
| `AssignedBy` | `string` | Identificador do usuário que atribuiu a resposta. |
| `Content` | `string` | Conteúdo completo da resposta publicada. |
| `Date` | `float64` | Momento de criação da resposta em milissegundos desde a época Unix. |
| `DateAssigned` | `float64` | Momento em que a resposta foi atribuída, em milissegundos desde a época Unix. |
| `DateResolved` | `float64` | Momento em que a resposta foi resolvida, em milissegundos desde a época Unix. |
| `DateUpdated` | `float64` | Momento da última alteração da resposta em milissegundos desde a época Unix. |
| `GroupAssignee` | `string` | Identificador do grupo responsável pela resposta, quando houver. |
| `ID` | `StringID` | Identificador único da resposta. |
| `ParentChannel` | `string` | Identificador do canal ao qual a resposta pertence. |
| `ParentMessage` | `string` | Identificador da mensagem principal à qual esta resposta está vinculada. |
| `Resolved` | `bool` | Indica se a resposta foi marcada como resolvida. |
| `ResolvedBy` | `string` | Identificador do usuário que resolveu a resposta. |
| `TriagedAction` | `float64` | Código da ação de triagem aplicada à resposta. |
| `TriagedObjectID` | `StringID` | Identificador do objeto gerado pela triagem. |
| `TriagedObjectType` | `float64` | Código numérico do tipo de objeto gerado pela triagem. |
| `Type` | `string` | Indica se o registro é uma mensagem comum ou uma postagem. |
| `UserID` | `StringID` | Identificador do usuário autor da resposta. |
| `Links` | `ChatListMessageRepliesResponseDataItemLinks` | Endereços para consultar reações e usuários marcados nesta resposta. |

**Erros para tratar:**

- `ErrBadRequest`: O texto ou o tipo da resposta é inválido. Revise o conteúdo enviado.
- `ErrForbidden`: A conta não tem permissão para responder neste canal ou mensagem.
- `ErrNotFound`: A mensagem original não foi localizada.
- `ErrWriteResponseUnreadable`: A resposta foi aceita pelo servidor e pode já ter notificado os participantes, mas o corpo da resposta não pôde ser lido. Verifique o tópico antes de reenviar.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
res, _, err := client.Chat.CreateReplyMessage(ctx, "90123456", "msg_001", clickup.ChatCreateReplyMessageRequest{
	Type:    "message",
	Content: "Confirmado, iniciando a verificação agora.",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.ParentMessage)
```

### Chat.CreateScheduledMessage

Agenda uma mensagem para envio futuro em um canal de chat, que será entregue e notificará os participantes no horário marcado. Nunca é repetida automaticamente.

**Quando usar:** Use para programar lembretes, avisos de rotina ou comunicados que devem chegar ao time em uma data e hora específicas, entre 1 minuto e 30 dias à frente.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages`

```go
func (s *ChatService) CreateScheduledMessage(ctx context.Context, workspaceID string, channelID string, req ChatCreateScheduledMessageRequest) (ChatCreateScheduledMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal onde a mensagem agendada será entregue. |
| `req.Assignee` | `*string` | Não | Identificador do usuário responsável atribuído à mensagem agendada. |
| `req.GroupAssignee` | `*string` | Não | Identificador do grupo responsável atribuído à mensagem agendada. |
| `req.TriagedAction` | `*float64` | Não | Código da ação de triagem aplicada à mensagem. |
| `req.TriagedObjectID` | `*StringID` | Não | Identificador do objeto resultante da triagem. |
| `req.TriagedObjectType` | `*float64` | Não | Código numérico do tipo de objeto resultante da triagem. |
| `req.Type` | `string` | Não | Define se o envio agendado é uma mensagem comum ou uma postagem. |
| `req.Content` | `string` | Não | Conteúdo completo da mensagem que será enviada no horário programado. |
| `req.Followers` | `[]string` | Não | Identificadores dos usuários que acompanharão a mensagem. |
| `req.ContentFormat` | `*string` | Não | Formato do texto enviado no conteúdo, com Markdown como padrão. |
| `req.PostData.Subtype.ID` | `StringID` | Não | Identificador único do registro de tempo criado. |
| `req.PostData.Title` | `*string` | Não | Título exibido no topo da postagem. |
| `req.ScheduledAt` | `EpochMillis` | Não | Data e hora programadas para envio em milissegundos desde a época Unix, entre 1 minuto e 30 dias no futuro. |

**Retorno:** `(ChatCreateScheduledMessageResponse, *Response, error)`. Os dados da mensagem agendada, com identificador, canal, conteúdo, horário previsto e status de entrega, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelScheduledMessagesResponseDataItem` | Dados da mensagem agendada. |

**Erros para tratar:**

- `ErrBadRequest`: O horário de agendamento está fora da janela permitida ou o conteúdo é inválido. Escolha uma data entre 1 minuto e 30 dias no futuro.
- `ErrForbidden`: A conta não tem permissão para agendar mensagens neste canal.
- `ErrNotFound`: O canal informado não existe.
- `ErrWriteResponseUnreadable`: O agendamento foi aceito pelo servidor, mas a resposta não pôde ser lida. Liste as mensagens agendadas antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
sendAt := clickup.EpochMillisFromTime(time.Now().Add(2 * time.Hour))
res, _, err := client.Chat.CreateScheduledMessage(ctx, "90123456", "chan_001", clickup.ChatCreateScheduledMessageRequest{
	Type:        "message",
	Content:     "Lembrete: reunião de planejamento em 15 minutos.",
	ScheduledAt: sendAt,
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Status)
```

### Chat.DeleteChannel

Exclui permanentemente um canal de chat do espaço de trabalho. A operação não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use para encerrar e remover em definitivo um canal temporário ou criado por engano.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}`

```go
func (s *ChatService) DeleteChannel(ctx context.Context, workspaceID string, channelID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal que será excluído em definitivo. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando a exclusão permanente do canal.

**Erros para tratar:**

- `ErrUnauthorized`: A credencial não foi aceita. Revise o token configurado.
- `ErrForbidden`: A conta não tem permissão para excluir este canal.
- `ErrNotFound`: O canal informado não existe ou já foi excluído.
- `ErrWriteResponseUnreadable`: O servidor aceitou a exclusão, mas a resposta não pôde ser lida. Consulte o canal para confirmar se ele foi removido.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Chat.DeleteChannel(ctx, "90123456", "chan_001")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Chat.DeleteMessage

Exclui permanentemente uma mensagem do ClickUp Chat. A remoção não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use para apagar uma mensagem enviada por engano ou remover informações sensíveis publicadas indevidamente em um canal.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}`

```go
func (s *ChatService) DeleteMessage(ctx context.Context, workspaceID string, messageID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando a remoção definitiva da mensagem.

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Confira se o token continua válido.
- `ErrForbidden`: A conta não tem permissão para excluir esta mensagem.
- `ErrNotFound`: A mensagem informada não foi encontrada ou já havia sido apagada.
- `ErrWriteResponseUnreadable`: O servidor aceitou a exclusão, mas a resposta não pôde ser lida. Consulte a mensagem para confirmar a remoção.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Chat.DeleteMessage(ctx, "90123456", "msg_001")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Chat.DeleteReaction

Remove permanentemente uma reação de emoji aplicada a uma mensagem do ClickUp Chat. Nunca é repetida automaticamente.

**Quando usar:** Use para desfazer uma reação adicionada anteriormente em uma mensagem quando o estado da aprovação ou do aviso mudar.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions/{reaction}`

```go
func (s *ChatService) DeleteReaction(ctx context.Context, workspaceID string, messageID string, reaction string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem da qual a reação será removida. |
| `reaction` | `string` | Sim | Nome do emoji cuja reação será retirada da mensagem. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando a retirada da reação.

**Erros para tratar:**

- `ErrUnauthorized`: As credenciais enviadas não foram aceitas.
- `ErrForbidden`: A conta não tem permissão para remover esta reação.
- `ErrNotFound`: A mensagem ou a reação informada não foi encontrada.
- `ErrWriteResponseUnreadable`: A remoção foi aceita pelo servidor, mas a resposta não pôde ser lida. Liste as reações para confirmar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Chat.DeleteReaction(ctx, "90123456", "msg_001", "thumbsup")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Chat.DeleteScheduledMessage

Cancela e exclui permanentemente uma mensagem agendada antes do envio. A exclusão não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use quando um comunicado programado não deve mais ser enviado ao canal.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}`

```go
func (s *ChatService) DeleteScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `scheduledMessageID` | `string` | Sim | Identificador único da mensagem agendada que será excluída. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando o cancelamento definitivo da mensagem agendada.

**Erros para tratar:**

- `ErrUnauthorized`: O token configurado não foi aceito.
- `ErrForbidden`: A conta não tem permissão para cancelar esta mensagem agendada.
- `ErrNotFound`: A mensagem agendada não foi encontrada ou já foi enviada.
- `ErrWriteResponseUnreadable`: O cancelamento foi aceito pelo servidor, mas a resposta não pôde ser lida. Consulte as mensagens agendadas para confirmar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Chat.DeleteScheduledMessage(ctx, "90123456", "sched_001")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Chat.FollowChannel

Inscreve um usuário como seguidor de um canal de chat para que passe a acompanhar suas atualizações.

**Quando usar:** Use durante o onboarding de um membro ou ao automatizar a entrada de pessoas em canais relevantes para sua área.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}`

```go
func (s *ChatService) FollowChannel(ctx context.Context, workspaceID string, channelID string, userID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal que o usuário passará a seguir. |
| `userID` | `string` | Sim | Identificador único do usuário inscrito como seguidor. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando que o usuário passou a seguir o canal.

**Erros para tratar:**

- `ErrForbidden`: A conta não tem permissão para adicionar seguidores neste canal.
- `ErrNotFound`: O canal ou o usuário informado não foi encontrado.
- `ErrWriteResponseUnreadable`: A inscrição foi aceita pelo servidor, mas a resposta não pôde ser lida. Liste os seguidores do canal para conferir.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Chat.FollowChannel(ctx, "90123456", "chan_001", "18345678")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Chat.GetChannel

Consulta os detalhes de um canal de chat específico, como nome, descrição, tópico, visibilidade e contadores de leitura.

**Quando usar:** Use quando você já tem o identificador do canal e precisa exibir seus metadados ou checar se ele está arquivado.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}`

```go
func (s *ChatService) GetChannel(ctx context.Context, workspaceID string, channelID string, opts *ChatGetChannelOptions) (ChatCreateChannelResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal que será consultado. |
| `opts.DescriptionFormat` | `string` | Não | Formato desejado para a descrição retornada do canal. |

**Retorno:** `(ChatCreateChannelResponse, *Response, error)`. Os dados completos do canal consultado, incluindo visibilidade, criador, contadores e links relacionados, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelsResponseDataItem` | Dados completos do canal de chat. |

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Verifique o token configurado.
- `ErrForbidden`: A conta não tem acesso a este canal.
- `ErrNotFound`: O canal informado não foi encontrado.
- `ErrRateLimited`: Limite de chamadas atingido. Espere antes de tentar novamente.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Chat.GetChannel(ctx, "90123456", "chan_001", &clickup.ChatGetChannelOptions{DescriptionFormat: "text/md"})
if err != nil {
	return err
}
fmt.Println(res.Data.Name, res.Data.Visibility)
```

### Chat.GetMessage

Busca uma mensagem específica do ClickUp Chat pelo identificador, no formato de conteúdo desejado.

**Quando usar:** Use para recuperar o texto completo, o status de resolução e a contagem de respostas de uma mensagem referenciada em um alerta ou log.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}`

```go
func (s *ChatService) GetMessage(ctx context.Context, workspaceID string, messageID string, opts *ChatGetMessageOptions) (ChatGetMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem consultada. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo retornado da mensagem. |

**Retorno:** `(ChatGetMessageResponse, *Response, error)`. Os dados completos da mensagem, com conteúdo, autor, datas, status de resolução e links de reações e respostas, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListMessagesResponseDataItem` | Dados da mensagem recuperada. |

**Erros para tratar:**

- `ErrUnauthorized`: As credenciais enviadas não foram aceitas.
- `ErrForbidden`: A conta não tem permissão para visualizar esta mensagem.
- `ErrNotFound`: A mensagem informada não foi encontrada.
- `ErrRateLimited`: Cota de requisições atingida. Aguarde antes de consultar novamente.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Chat.GetMessage(ctx, "90123456", "msg_001", &clickup.ChatGetMessageOptions{ContentFormat: "text/md"})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Content)
```

### Chat.GetScheduledMessage

Consulta os detalhes de uma mensagem agendada específica, incluindo o conteúdo, o horário programado e o status de entrega.

**Quando usar:** Use para conferir se uma mensagem programada ainda aguarda envio ou se apresentou falha no disparo.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}`

```go
func (s *ChatService) GetScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string, opts *ChatGetScheduledMessageOptions) (ChatCreateScheduledMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `scheduledMessageID` | `string` | Sim | Identificador único da mensagem agendada consultada. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo da mensagem agendada. |

**Retorno:** `(ChatCreateScheduledMessageResponse, *Response, error)`. Os dados da mensagem agendada, com canal de destino, conteúdo, horário previsto e status atual, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelScheduledMessagesResponseDataItem` | Dados da mensagem agendada. |

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Confira o token configurado.
- `ErrForbidden`: A conta não tem permissão para ver esta mensagem agendada.
- `ErrNotFound`: A mensagem agendada não existe ou já foi removida.
- `ErrRateLimited`: Limite de chamadas atingido. Espere antes de repetir.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Chat.GetScheduledMessage(ctx, "90123456", "sched_001", &clickup.ChatGetScheduledMessageOptions{ContentFormat: "text/md"})
if err != nil {
	return err
}
fmt.Println(res.Data.Status, res.Data.Content)
```

### Chat.ListChannelFollowers

Lista, de forma paginada, os usuários que seguem um canal de chat.

**Quando usar:** Use para verificar quem recebe atualizações de um canal antes de publicar um aviso importante ou ajustar inscrições.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers`

```go
func (s *ChatService) ListChannelFollowers(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelFollowersOptions) (ChatListChannelFollowersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal cujos seguidores serão listados. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de seguidores. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de seguidores retornados por página. |

**Retorno:** `(ChatListChannelFollowersResponse, *Response, error)`. Uma página com os seguidores do canal, incluindo identificador, nome, iniciais e e-mail, e o cursor da próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais registros. |
| `Data` | `[]ChatListChannelFollowersResponseDataItem` | Lista de usuários retornados na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: Token inválido ou expirado.
- `ErrForbidden`: A conta não tem acesso à lista de seguidores deste canal.
- `ErrNotFound`: O canal informado não foi encontrado.
- `ErrRateLimited`: Limite de requisições excedido. Aguarde antes de pedir a próxima página.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.Chat.ListChannelFollowers(ctx, "90123456", "chan_001", &clickup.ChatListChannelFollowersOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListChannelMembers

Lista, de forma paginada, os membros que têm acesso a um canal de chat.

**Quando usar:** Use para conferir quem faz parte de um canal privado ou sincronizar participantes com outro diretório da equipe.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/members`

```go
func (s *ChatService) ListChannelMembers(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelMembersOptions) (ChatListChannelFollowersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal cujos membros serão listados. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de membros. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de membros retornados por página. |

**Retorno:** `(ChatListChannelFollowersResponse, *Response, error)`. Uma página com os membros do canal, seus dados básicos de perfil e o cursor para a página seguinte, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais registros. |
| `Data` | `[]ChatListChannelFollowersResponseDataItem` | Lista de usuários retornados na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: A API recusou a autenticação.
- `ErrForbidden`: Sem permissão para listar os membros deste canal.
- `ErrNotFound`: O canal informado não existe.
- `ErrRateLimited`: Limite de chamadas atingido. Espere antes de continuar a paginação.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.Chat.ListChannelMembers(ctx, "90123456", "chan_001", &clickup.ChatListChannelMembersOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListChannelScheduledMessages

Lista, de forma paginada, as mensagens agendadas para envio futuro em um canal de chat específico.

**Quando usar:** Use para revisar a fila de comunicados programados de um único canal antes de editar ou cancelar algum agendamento.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages`

```go
func (s *ChatService) ListChannelScheduledMessages(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelScheduledMessagesOptions) (ChatListChannelScheduledMessagesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal cujas mensagens agendadas serão listadas. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de mensagens agendadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo das mensagens retornadas. |

**Retorno:** `(ChatListChannelScheduledMessagesResponse, *Response, error)`. Uma página com as mensagens agendadas do canal, seus horários previstos, status e cursor para a próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página, ou vazio quando a listagem terminar. |
| `Data` | `[]ChatListChannelScheduledMessagesResponseDataItem` | Lista de mensagens agendadas encontradas na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: Credencial inválida ou ausente.
- `ErrForbidden`: A conta não tem permissão para consultar mensagens agendadas neste canal.
- `ErrNotFound`: O canal informado não foi localizado.
- `ErrRateLimited`: Limite de chamadas excedido. Aguarde antes de consultar novamente.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Chat.ListChannelScheduledMessages(ctx, "90123456", "chan_001", &clickup.ChatListChannelScheduledMessagesOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListChannels

Lista uma página de canais de chat do espaço de trabalho, com filtros por tipo, participação, canais fechados e atividade recente.

**Quando usar:** Use quando quiser buscar canais de chat sob demanda com controle explícito de filtros e paginação por cursor.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/channels`

```go
func (s *ChatService) ListChannels(ctx context.Context, workspaceID string, opts *ChatListChannelsOptions) (ChatListChannelsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.DescriptionFormat` | `string` | Não | Formato desejado para a descrição de cada canal. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de canais. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de canais retornados por página. |
| `opts.IsFollower` | `*bool` | Não | Filtra canais conforme o usuário autenticado os acompanha ou não. |
| `opts.IncludeClosed` | `*bool` | Não | Indica se canais encerrados ou arquivados também devem aparecer. |
| `opts.WithMessageSince` | `*float64` | Não | Retorna apenas canais com mensagens registradas a partir deste instante em milissegundos. |
| `opts.ChannelTypes` | `[]string` | Não | Tipos de canal que devem ser incluídos na listagem. |

**Retorno:** `(ChatListChannelsResponse, *Response, error)`. Uma página com os canais encontrados e o cursor para solicitar a página seguinte, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais canais. |
| `Data` | `[]ChatListChannelsResponseDataItem` | Lista de canais retornados na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: O token configurado não foi aceito pela API.
- `ErrForbidden`: A conta não tem permissão para listar canais neste espaço de trabalho.
- `ErrRateLimited`: Limite de requisições atingido. Espere antes de buscar a próxima página.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Chat.ListChannels(ctx, "90123456", &clickup.ChatListChannelsOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListCommentSubtypes

Lista, de forma paginada, os subtipos disponíveis para um tipo de publicação ou comentário no espaço de trabalho.

**Quando usar:** Use para descobrir os identificadores de subtipo válidos antes de criar uma mensagem do tipo publicação no ClickUp Chat.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/comments/types/{comment_type}/subtypes`

```go
func (s *ChatService) ListCommentSubtypes(ctx context.Context, workspaceID string, commentType string, opts *ChatListCommentSubtypesOptions) (ChatListCommentSubtypesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `commentType` | `string` | Sim | Tipo de comentário ou publicação cujos subtipos serão consultados. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de subtipos. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de subtipos retornados por página. |

**Retorno:** `(ChatListCommentSubtypesResponse, *Response, error)`. Uma página com o identificador e o nome de cada subtipo encontrado e o cursor para a próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais itens. |
| `Data` | `[]ChatListMessagesResponseDataItemPostDataSubtype` | Lista de subtipos de postagem encontrados. |

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Confira o token configurado.
- `ErrForbidden`: A conta não tem acesso aos tipos de publicação deste espaço de trabalho.
- `ErrNotFound`: O tipo informado não foi encontrado.
- `ErrRateLimited`: Muitas chamadas em sequência. Aguarde antes de repetir.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Chat.ListCommentSubtypes(ctx, "90123456", "post", &clickup.ChatListCommentSubtypesOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListMessageReactions

Lista, de forma paginada, as reações de emoji registradas em uma mensagem do ClickUp Chat.

**Quando usar:** Use para contabilizar votos, confirmações de leitura ou aprovações expressas por emoji em uma mensagem.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions`

```go
func (s *ChatService) ListMessageReactions(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageReactionsOptions) (ChatListMessageReactionsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem cujas reações serão consultadas. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de reações. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de reações retornadas por página. |

**Retorno:** `(ChatListMessageReactionsResponse, *Response, error)`. Uma página com cada reação, o autor, o horário e o cursor para a próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio ao concluir. |
| `Data` | `[]ChatCreateMessageRequestReaction` | Lista de reações aplicadas à mensagem. |

**Erros para tratar:**

- `ErrUnauthorized`: As credenciais enviadas não foram aceitas.
- `ErrForbidden`: A conta não pode consultar reações desta mensagem.
- `ErrNotFound`: A mensagem informada não foi encontrada.
- `ErrRateLimited`: Limite temporário atingido. Espere antes de continuar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.Chat.ListMessageReactions(ctx, "90123456", "msg_001", &clickup.ChatListMessageReactionsOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListMessageReplies

Lista, de forma paginada, as respostas publicadas no tópico de uma mensagem do ClickUp Chat.

**Quando usar:** Use para ler o desdobramento de uma discussão iniciada em uma mensagem específica sem carregar o canal inteiro.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies`

```go
func (s *ChatService) ListMessageReplies(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageRepliesOptions) (ChatListMessageRepliesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem principal cujo tópico será lido. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de respostas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de respostas retornadas por página. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo das respostas retornadas. |

**Retorno:** `(ChatListMessageRepliesResponse, *Response, error)`. Uma página com as mensagens de resposta do tópico e o cursor para continuar a leitura, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio ao terminar. |
| `Data` | `[]ChatListMessageRepliesResponseDataItem` | Lista de mensagens de resposta da página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: Token inválido ou recusado.
- `ErrForbidden`: A conta não tem acesso às respostas desta mensagem.
- `ErrNotFound`: A mensagem principal não foi encontrada.
- `ErrRateLimited`: Limite de chamadas atingido. Espere antes de buscar a próxima página.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.Chat.ListMessageReplies(ctx, "90123456", "msg_001", &clickup.ChatListMessageRepliesOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListMessageTaggedUsers

Lista, de forma paginada, os usuários mencionados em uma mensagem do ClickUp Chat.

**Quando usar:** Use para descobrir quem foi citado em um aviso ou pedido para encaminhar acompanhamentos ou registros internos.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/tagged_users`

```go
func (s *ChatService) ListMessageTaggedUsers(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageTaggedUsersOptions) (ChatListChannelFollowersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem cujas menções serão consultadas. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de usuários marcados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de usuários retornados por página. |

**Retorno:** `(ChatListChannelFollowersResponse, *Response, error)`. Uma página com os usuários mencionados na mensagem, seus dados básicos de perfil e o cursor da próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais registros. |
| `Data` | `[]ChatListChannelFollowersResponseDataItem` | Lista de usuários retornados na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: A autenticação falhou. Verifique o token configurado.
- `ErrForbidden`: A conta não tem permissão para consultar esta mensagem.
- `ErrNotFound`: A mensagem informada não foi encontrada.
- `ErrRateLimited`: Limite de chamadas excedido. Aguarde antes de repetir.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.Chat.ListMessageTaggedUsers(ctx, "90123456", "msg_001", &clickup.ChatListMessageTaggedUsersOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListMessages

Lista uma página de mensagens de um canal de chat, permitindo escolher o formato do texto e o limite de itens.

**Quando usar:** Use quando quiser buscar mensagens recentes de um canal com controle manual de paginação por cursor.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages`

```go
func (s *ChatService) ListMessages(ctx context.Context, workspaceID string, channelID string, opts *ChatListMessagesOptions) (ChatListMessagesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal cujas mensagens serão listadas. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de mensagens. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de mensagens retornadas por página. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo das mensagens retornadas. |

**Retorno:** `(ChatListMessagesResponse, *Response, error)`. Uma página com as mensagens do canal e o cursor para solicitar a página seguinte, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais mensagens. |
| `Data` | `[]ChatListMessagesResponseDataItem` | Lista de mensagens retornadas na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Confira o token usado.
- `ErrForbidden`: A conta não tem permissão para ler mensagens neste canal.
- `ErrNotFound`: O canal informado não existe.
- `ErrRateLimited`: Cota de requisições atingida. Espere antes de buscar mais mensagens.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(30)
res, _, err := client.Chat.ListMessages(ctx, "90123456", "chan_001", &clickup.ChatListMessagesOptions{Limit: &limit, ContentFormat: "text/md"})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.ListScheduledMessages

Lista, de forma paginada, todas as mensagens agendadas no espaço de trabalho visíveis para a conta autenticada.

**Quando usar:** Use para ter uma visão consolidada de todos os envios programados em vários canais de uma só vez.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/chat/scheduled_messages`

```go
func (s *ChatService) ListScheduledMessages(ctx context.Context, workspaceID string, opts *ChatListScheduledMessagesOptions) (ChatListChannelScheduledMessagesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de mensagens agendadas retornadas por página. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo das mensagens agendadas. |

**Retorno:** `(ChatListChannelScheduledMessagesResponse, *Response, error)`. Uma página com as mensagens agendadas, seus canais de destino, horários previstos, status e cursor para a próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página, ou vazio quando a listagem terminar. |
| `Data` | `[]ChatListChannelScheduledMessagesResponseDataItem` | Lista de mensagens agendadas encontradas na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: As credenciais enviadas não foram aceitas.
- `ErrForbidden`: A conta não tem permissão para listar mensagens agendadas neste espaço de trabalho.
- `ErrRateLimited`: Limite de chamadas atingido. Aguarde antes de continuar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.Chat.ListScheduledMessages(ctx, "90123456", &clickup.ChatListScheduledMessagesOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### Chat.UnfollowChannel

Remove um usuário da lista de seguidores de um canal de chat. A operação não é repetida automaticamente em caso de falha.

**Quando usar:** Use quando alguém muda de equipe ou não precisa mais acompanhar as notificações daquele canal.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}`

```go
func (s *ChatService) UnfollowChannel(ctx context.Context, workspaceID string, channelID string, userID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal do qual o seguidor será removido. |
| `userID` | `string` | Sim | Identificador único do usuário que deixará de seguir o canal. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando que o usuário deixou de seguir o canal.

**Erros para tratar:**

- `ErrUnauthorized`: A autenticação foi recusada. Confira o token.
- `ErrForbidden`: A conta não tem permissão para remover seguidores deste canal.
- `ErrNotFound`: O canal ou o usuário informado não foi encontrado.
- `ErrWriteResponseUnreadable`: A remoção foi aceita pelo servidor, mas a resposta não pôde ser lida. Liste os seguidores para confirmar.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Chat.UnfollowChannel(ctx, "90123456", "chan_001", "18345678")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Chat.UpdateChannel

Atualiza metadados de um canal de chat existente, como nome, descrição, tópico, visibilidade ou local associado.

**Quando usar:** Use para renomear um canal, ajustar seu objetivo no tópico ou mudar sua visibilidade entre pública e privada.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}`

```go
func (s *ChatService) UpdateChannel(ctx context.Context, workspaceID string, channelID string, req ChatUpdateChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `channelID` | `string` | Sim | Identificador único do canal que será atualizado. |
| `req.ContentFormat` | `*string` | Não | Formato utilizado nos campos de texto enviados, com Markdown como padrão. |
| `req.Description` | `*string` | Não | Nova descrição do canal. |
| `req.Location.ID` | `StringID` | Não | Identificador do objeto pai, no formato correspondente ao seu tipo. |
| `req.Location.Type` | `string` | Não | Categoria do objeto pai, como tarefa, espaço, pasta, lista ou visão geral do espaço de trabalho. |
| `req.Name` | `*string` | Não | Novo nome do canal. |
| `req.Topic` | `*string` | Não | Novo tópico exibido no cabeçalho do canal. |
| `req.Visibility` | `*string` | Não | Nova visibilidade de acesso do canal. |

**Retorno:** `(ChatCreateChannelResponse, *Response, error)`. Os dados atualizados do canal após a alteração, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelsResponseDataItem` | Dados completos do canal de chat. |

**Erros para tratar:**

- `ErrBadRequest`: Algum campo enviado para atualização é inválido. Revise nome, visibilidade e formato.
- `ErrForbidden`: A conta não tem permissão para editar este canal.
- `ErrNotFound`: O canal informado não foi encontrado.
- `ErrWriteResponseUnreadable`: A atualização foi aceita pelo servidor, mas a resposta não pôde ser lida. Consulte o canal antes de reenviar.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
topic := "Avisos oficiais de implantação"
res, _, err := client.Chat.UpdateChannel(ctx, "90123456", "chan_001", clickup.ChatUpdateChannelRequest{
	Topic: &topic,
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Topic)
```

### Chat.UpdateMessage

Edita o conteúdo, o responsável ou o status de resolução de uma mensagem já publicada no ClickUp Chat.

**Quando usar:** Use para corrigir uma informação enviada em um canal ou marcar uma mensagem como resolvida após o atendimento.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}`

```go
func (s *ChatService) UpdateMessage(ctx context.Context, workspaceID string, messageID string, req ChatUpdateMessageRequest) (ChatUpdateMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `messageID` | `string` | Sim | Identificador único da mensagem que será editada. |
| `req.Assignee` | `*string` | Não | Identificador do usuário responsável pela mensagem. |
| `req.GroupAssignee` | `*string` | Não | Identificador do grupo responsável pela mensagem. |
| `req.Content` | `*string` | Não | Novo conteúdo completo da mensagem. |
| `req.ContentFormat` | `*string` | Não | Formato do texto enviado no conteúdo, com Markdown como padrão. |
| `req.PostData.Subtype.ID` | `StringID` | Não | Identificador único do registro de tempo criado. |
| `req.PostData.Title` | `*string` | Não | Título exibido no topo da postagem. |
| `req.Resolved` | `*bool` | Não | Define se a mensagem está marcada como resolvida. |

**Retorno:** `(ChatUpdateMessageResponse, *Response, error)`. Os dados atualizados da mensagem, incluindo novo conteúdo, data de atualização e status de resolução, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PostData` | `ChatCreateMessageResponsePostData` | Título e subtipo atualizados quando a mensagem for uma postagem. |
| `Assignee` | `string` | Identificador do usuário responsável pela mensagem, quando houver. |
| `AssignedBy` | `string` | Identificador do usuário que atribuiu a mensagem. |
| `Content` | `string` | Conteúdo atualizado da mensagem. |
| `Date` | `float64` | Momento original de criação da mensagem em milissegundos desde a época Unix. |
| `DateAssigned` | `float64` | Momento em que a mensagem foi atribuída, em milissegundos desde a época Unix. |
| `DateResolved` | `float64` | Momento em que a mensagem foi marcada como resolvida, em milissegundos desde a época Unix. |
| `DateUpdated` | `float64` | Momento desta atualização em milissegundos desde a época Unix. |
| `GroupAssignee` | `string` | Identificador do grupo responsável pela mensagem, quando houver. |
| `ID` | `StringID` | Identificador único da mensagem. |
| `ParentChannel` | `string` | Identificador do canal ao qual a mensagem pertence. |
| `ParentMessage` | `string` | Identificador da mensagem original quando esta for uma resposta. |
| `Resolved` | `bool` | Indica se a mensagem está marcada como resolvida. |
| `ResolvedBy` | `string` | Identificador do usuário que resolveu a mensagem. |
| `TriagedAction` | `float64` | Código da ação de triagem aplicada à mensagem. |
| `TriagedObjectID` | `StringID` | Identificador do objeto gerado pela triagem. |
| `TriagedObjectType` | `float64` | Código numérico do tipo de objeto gerado pela triagem. |
| `Type` | `string` | Indica se o registro é uma mensagem comum ou uma postagem. |
| `UserID` | `StringID` | Identificador do usuário autor da mensagem. |
| `RepliesCount` | `float64` | Quantidade de respostas vinculadas à mensagem. |
| `Links` | `ChatListMessagesResponseDataItemLinks` | Endereços para consultar reações, respostas e usuários marcados. |

**Erros para tratar:**

- `ErrBadRequest`: Os campos enviados para edição são inválidos. Revise o texto e o formato escolhidos.
- `ErrForbidden`: A conta não tem permissão para editar esta mensagem.
- `ErrNotFound`: A mensagem informada não foi encontrada.
- `ErrWriteResponseUnreadable`: A edição foi aceita pelo servidor, mas a resposta não pôde ser lida. Consulte a mensagem antes de repetir.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
content := "Publicação concluída e validada em produção."
resolved := true
res, _, err := client.Chat.UpdateMessage(ctx, "90123456", "msg_001", clickup.ChatUpdateMessageRequest{
	Content:  &content,
	Resolved: &resolved,
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Resolved)
```

### Chat.UpdateScheduledMessage

Altera o texto, o formato ou a data e hora de envio de uma mensagem agendada antes que ela seja disparada.

**Quando usar:** Use para corrigir o conteúdo ou adiar o horário de entrega de um comunicado já programado.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}`

```go
func (s *ChatService) UpdateScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string, req ChatUpdateScheduledMessageRequest) (ChatCreateScheduledMessageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `scheduledMessageID` | `string` | Sim | Identificador único da mensagem agendada que será alterada. |
| `req.Content` | `*string` | Não | Novo conteúdo da mensagem agendada. |
| `req.ContentFormat` | `*string` | Não | Formato do texto enviado no conteúdo, com Markdown como padrão. |
| `req.ScheduledAt` | `*EpochMillis` | Não | Novo instante de envio em milissegundos desde a época Unix, entre 1 minuto e 30 dias no futuro. |

**Retorno:** `(ChatCreateScheduledMessageResponse, *Response, error)`. Os dados atualizados da mensagem agendada, com novo conteúdo, horário previsto e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ChatListChannelScheduledMessagesResponseDataItem` | Dados da mensagem agendada. |

**Erros para tratar:**

- `ErrBadRequest`: O novo horário está fora da janela aceita ou o conteúdo é inválido. Escolha uma data entre 1 minuto e 30 dias à frente.
- `ErrForbidden`: A conta não tem permissão para editar esta mensagem agendada.
- `ErrNotFound`: A mensagem agendada não foi encontrada ou já foi entregue.
- `ErrWriteResponseUnreadable`: A alteração foi aceita pelo servidor, mas a resposta não pôde ser lida. Consulte o agendamento antes de reenviar.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
content := "Lembrete atualizado: reunião transferida para as 16h."
newTime := clickup.EpochMillisFromTime(time.Now().Add(3 * time.Hour))
res, _, err := client.Chat.UpdateScheduledMessage(ctx, "90123456", "sched_001", clickup.ChatUpdateScheduledMessageRequest{
	Content:     &content,
	ScheduledAt: &newTime,
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Content)
```

