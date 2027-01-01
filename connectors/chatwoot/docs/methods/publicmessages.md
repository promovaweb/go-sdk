# PublicMessages (Chatwoot SDK para Go)

Envia, lista e atualiza mensagens do cliente final pela API Pública.

### PublicMessages.Create

Envia uma mensagem do contato (cliente final) para dentro de uma conversa ativa pela Client API pública. Atenção: esta chamada entrega a mensagem imediatamente na conversa em andamento e pode acionar agentes e automações. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando o cliente envia uma nova mensagem de texto dentro de uma conversa aberta no chat personalizado.

**Rota da API:** `POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages`

```go
func (s *PublicMessagesService) Create(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, in PublicMessageCreate, opts ...PublicCallOptions) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) que está enviando a mensagem. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde a mensagem será entregue. |
| `in.Content` | `string` | Sim | Texto da mensagem escrita pelo contato. |
| `in.EchoID` | `string` | Não | Identificador opcional de correlação gerado pelo cliente para reconhecer a mensagem nos eventos em tempo real. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(Message, *Response, error)`. Devolve a mensagem entregue na conversa, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a mensagem no Chatwoot. |
| `Content` | `string` | Texto principal da mensagem. |
| `AccountID` | `int64` | Número identificador da conta do Chatwoot à qual a mensagem pertence. |
| `InboxID` | `int64` | Número identificador da caixa de entrada por onde a mensagem passou. |
| `ConversationID` | `int64` | Número identificador da conversa onde esta mensagem foi enviada. |
| `MessageType` | `MessageType` | Direção ou categoria da mensagem (entrada, saída, atividade ou template), aceitando texto ou número vindo da API. |
| `ContentType` | `string` | Formato visual ou interativo da mensagem, como "text" ou "input_select". |
| `ContentAttributes` | `*MessageContentAttributes` | Atributos estruturados ligados ao conteúdo, como referência de resposta a outra mensagem ou marcação de exclusão. |
| `Private` | `bool` | Indica se a mensagem é uma nota interna visível apenas para a equipe, sem chegar ao cliente. |
| `Status` | `string` | Situação de entrega da mensagem, como "sent" (enviada), "delivered" (entregue), "read" (lida) ou "failed" (falhou). |
| `SourceID` | `string` | Identificador externo da mensagem no canal de origem (por exemplo, o ID da mensagem no WhatsApp). |
| `EchoID` | `string` | Código enviado pelo cliente da aplicação para reconhecer a própria mensagem quando ela volta pelos eventos em tempo real. |
| `ProcessedMessageContent` | `string` | Texto da mensagem após o processamento e a renderização feitos pelo servidor. |
| `SenderType` | `string` | Classe de quem enviou a mensagem, como "User" (agente), "Contact" (cliente) ou "AgentBot" (robô). |
| `SenderID` | `*int64` | Número identificador de quem enviou a mensagem, quando informado. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados extras associados à mensagem pelo canal ou pelo sistema. |
| `Conversation` | `json.RawMessage` | Resumo bruto em JSON da conversa, quando incluído na resposta do endpoint. |
| `ExternalSourceIDs` | `json.RawMessage` | Identificadores brutos em JSON atribuídos à mensagem pelo provedor externo do canal. |
| `Sentiment` | `json.RawMessage` | Metadados brutos em JSON com a análise de sentimento da mensagem, quando disponível. |
| `Attachment` | `json.RawMessage` | Objeto JSON bruto de um único anexo, quando o endpoint devolve nesse formato. |
| `Sender` | `json.RawMessage` | Objeto JSON bruto com os dados de quem enviou a mensagem (contato, agente ou robô), decodificável pelos métodos auxiliares de Message. |
| `Attachments` | `[]MessageAttachment` | Lista de arquivos de mídia, documentos, áudios ou localizações anexados à mensagem. |
| `CreatedAt` | `Timestamp` | Data e hora em que a mensagem foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização registrada para a mensagem. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
public, err := chatwoot.NewPublicClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
)
if err != nil {
	return err
}
msg, _, err := public.Messages.Create(ctx, "inbox-exemplo", "contato-exemplo", 42, chatwoot.PublicMessageCreate{
	Content: "Preciso acompanhar meu pedido.",
})
if err != nil {
	return err
}
_ = msg
```

### PublicMessages.List

Lista todas as mensagens de uma conversa pela Client API pública.

**Quando usar:** Para renderizar todas as mensagens trocadas em uma conversa quando o cliente abre o histórico no app.

**Rota da API:** `GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages`

```go
func (s *PublicMessagesService) List(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) ([]Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) dono da conversa. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa cujas mensagens serão listadas. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `([]Message, *Response, error)`. Devolve a lista de mensagens da conversa, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a mensagem no Chatwoot. |
| `Content` | `string` | Texto principal da mensagem. |
| `AccountID` | `int64` | Número identificador da conta do Chatwoot à qual a mensagem pertence. |
| `InboxID` | `int64` | Número identificador da caixa de entrada por onde a mensagem passou. |
| `ConversationID` | `int64` | Número identificador da conversa onde esta mensagem foi enviada. |
| `MessageType` | `MessageType` | Direção ou categoria da mensagem (entrada, saída, atividade ou template), aceitando texto ou número vindo da API. |
| `ContentType` | `string` | Formato visual ou interativo da mensagem, como "text" ou "input_select". |
| `ContentAttributes` | `*MessageContentAttributes` | Atributos estruturados ligados ao conteúdo, como referência de resposta a outra mensagem ou marcação de exclusão. |
| `Private` | `bool` | Indica se a mensagem é uma nota interna visível apenas para a equipe, sem chegar ao cliente. |
| `Status` | `string` | Situação de entrega da mensagem, como "sent" (enviada), "delivered" (entregue), "read" (lida) ou "failed" (falhou). |
| `SourceID` | `string` | Identificador externo da mensagem no canal de origem (por exemplo, o ID da mensagem no WhatsApp). |
| `EchoID` | `string` | Código enviado pelo cliente da aplicação para reconhecer a própria mensagem quando ela volta pelos eventos em tempo real. |
| `ProcessedMessageContent` | `string` | Texto da mensagem após o processamento e a renderização feitos pelo servidor. |
| `SenderType` | `string` | Classe de quem enviou a mensagem, como "User" (agente), "Contact" (cliente) ou "AgentBot" (robô). |
| `SenderID` | `*int64` | Número identificador de quem enviou a mensagem, quando informado. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados extras associados à mensagem pelo canal ou pelo sistema. |
| `Conversation` | `json.RawMessage` | Resumo bruto em JSON da conversa, quando incluído na resposta do endpoint. |
| `ExternalSourceIDs` | `json.RawMessage` | Identificadores brutos em JSON atribuídos à mensagem pelo provedor externo do canal. |
| `Sentiment` | `json.RawMessage` | Metadados brutos em JSON com a análise de sentimento da mensagem, quando disponível. |
| `Attachment` | `json.RawMessage` | Objeto JSON bruto de um único anexo, quando o endpoint devolve nesse formato. |
| `Sender` | `json.RawMessage` | Objeto JSON bruto com os dados de quem enviou a mensagem (contato, agente ou robô), decodificável pelos métodos auxiliares de Message. |
| `Attachments` | `[]MessageAttachment` | Lista de arquivos de mídia, documentos, áudios ou localizações anexados à mensagem. |
| `CreatedAt` | `Timestamp` | Data e hora em que a mensagem foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização registrada para a mensagem. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
public, err := chatwoot.NewPublicClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
)
if err != nil {
	return err
}
msgs, _, err := public.Messages.List(ctx, "inbox-exemplo", "contato-exemplo", 42)
if err != nil {
	return err
}
_ = msgs
```

### PublicMessages.Update

Atualiza uma mensagem pela Client API pública, usado principalmente para enviar respostas de cartões interativos ou de pesquisa de satisfação (CSAT). O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando o cliente responde a uma pesquisa de satisfação (CSAT) ou seleciona uma opção em cartão interativo.

**Rota da API:** `PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages/{message_id}`

```go
func (s *PublicMessagesService) Update(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID, messageID int64, in PublicMessageUpdate, opts ...PublicCallOptions) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) que está respondendo à mensagem. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde a mensagem está localizada. |
| `messageID` | `int64` | Sim | Identificador numérico da mensagem interativa ou de CSAT que será atualizada. |
| `in.SubmittedValues.Name` | `string` | Não | Nome do campo preenchido em um formulário ou cartão interativo. |
| `in.SubmittedValues.Title` | `string` | Não | Rótulo da opção escolhida pelo contato no cartão interativo. |
| `in.SubmittedValues.Value` | `string` | Não | Valor interno da opção escolhida pelo contato no cartão interativo. |
| `in.SubmittedValues.CSATSurveyResponse.Rating` | `int` | Sim | Nota numérica escolhida pelo cliente na pesquisa de satisfação (normalmente de 1 a 5). |
| `in.SubmittedValues.CSATSurveyResponse.FeedbackMessage` | `string` | Não | Comentário livre opcional enviado pelo cliente junto com a nota da pesquisa de satisfação. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(Message, *Response, error)`. Devolve a mensagem atualizada com as respostas registradas, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a mensagem no Chatwoot. |
| `Content` | `string` | Texto principal da mensagem. |
| `AccountID` | `int64` | Número identificador da conta do Chatwoot à qual a mensagem pertence. |
| `InboxID` | `int64` | Número identificador da caixa de entrada por onde a mensagem passou. |
| `ConversationID` | `int64` | Número identificador da conversa onde esta mensagem foi enviada. |
| `MessageType` | `MessageType` | Direção ou categoria da mensagem (entrada, saída, atividade ou template), aceitando texto ou número vindo da API. |
| `ContentType` | `string` | Formato visual ou interativo da mensagem, como "text" ou "input_select". |
| `ContentAttributes` | `*MessageContentAttributes` | Atributos estruturados ligados ao conteúdo, como referência de resposta a outra mensagem ou marcação de exclusão. |
| `Private` | `bool` | Indica se a mensagem é uma nota interna visível apenas para a equipe, sem chegar ao cliente. |
| `Status` | `string` | Situação de entrega da mensagem, como "sent" (enviada), "delivered" (entregue), "read" (lida) ou "failed" (falhou). |
| `SourceID` | `string` | Identificador externo da mensagem no canal de origem (por exemplo, o ID da mensagem no WhatsApp). |
| `EchoID` | `string` | Código enviado pelo cliente da aplicação para reconhecer a própria mensagem quando ela volta pelos eventos em tempo real. |
| `ProcessedMessageContent` | `string` | Texto da mensagem após o processamento e a renderização feitos pelo servidor. |
| `SenderType` | `string` | Classe de quem enviou a mensagem, como "User" (agente), "Contact" (cliente) ou "AgentBot" (robô). |
| `SenderID` | `*int64` | Número identificador de quem enviou a mensagem, quando informado. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados extras associados à mensagem pelo canal ou pelo sistema. |
| `Conversation` | `json.RawMessage` | Resumo bruto em JSON da conversa, quando incluído na resposta do endpoint. |
| `ExternalSourceIDs` | `json.RawMessage` | Identificadores brutos em JSON atribuídos à mensagem pelo provedor externo do canal. |
| `Sentiment` | `json.RawMessage` | Metadados brutos em JSON com a análise de sentimento da mensagem, quando disponível. |
| `Attachment` | `json.RawMessage` | Objeto JSON bruto de um único anexo, quando o endpoint devolve nesse formato. |
| `Sender` | `json.RawMessage` | Objeto JSON bruto com os dados de quem enviou a mensagem (contato, agente ou robô), decodificável pelos métodos auxiliares de Message. |
| `Attachments` | `[]MessageAttachment` | Lista de arquivos de mídia, documentos, áudios ou localizações anexados à mensagem. |
| `CreatedAt` | `Timestamp` | Data e hora em que a mensagem foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização registrada para a mensagem. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
public, err := chatwoot.NewPublicClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
)
if err != nil {
	return err
}
msg, _, err := public.Messages.Update(ctx, "inbox-exemplo", "contato-exemplo", 42, 99, chatwoot.PublicMessageUpdate{
	SubmittedValues: &chatwoot.PublicSubmittedValues{
		CSATSurveyResponse: &chatwoot.PublicCSATSurveyResponse{
			Rating:          5,
			FeedbackMessage: "Atendimento rápido",
		},
	},
})
if err != nil {
	return err
}
_ = msg
```

