# Messages (Chatwoot SDK para Go)

Envia, lista e remove mensagens e anexos dentro de uma conversa de atendimento.

### Messages.Create

Envia uma nova mensagem em formato JSON dentro de uma conversa. Atenção: quando Private é falso, esta chamada envia a mensagem diretamente ao cliente final no canal externo; quando Private é verdadeiro, cria apenas uma nota interna. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para responder ao cliente em uma conversa aberta ou registrar uma nota privada para outros atendentes.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages`

```go
func (s *MessagesService) Create(ctx context.Context, accountID, conversationID int64, in MessageCreate) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde a mensagem será registrada. |
| `in.Content` | `string` | Sim | Texto principal da mensagem enviada na conversa. |
| `in.MessageType` | `MessageType` | Não | Direção ou categoria da mensagem (por exemplo, outgoing para saída do agente ou incoming para entrada do contato). |
| `in.Private` | `bool` | Não | Quando verdadeiro, grava a mensagem apenas como nota interna para a equipe, sem enviar nada ao cliente final; quando falso, a mensagem é enviada ao cliente. |
| `in.ContentType` | `string` | Não | Formato de exibição da mensagem no chat (por exemplo, text ou input_select). |
| `in.ContentMode` | `*string` | Não | Modo opcional de renderização do conteúdo da mensagem. |
| `in.ContentAttributes` | `map[string]any` | Não | Mapa de atributos estruturados da mensagem, como itens interativos ou referência a outra mensagem respondida. |
| `in.TemplateParams.Name` | `string` | Sim | Nome exato do modelo aprovado no WhatsApp. |
| `in.TemplateParams.Category` | `string` | Não | Categoria do modelo aprovado no WhatsApp (por exemplo, UTILITY ou MARKETING). |
| `in.TemplateParams.Language` | `string` | Sim | Código de idioma BCP-47 do modelo do WhatsApp (por exemplo, pt_BR). |
| `in.TemplateParams.Namespace` | `string` | Não | Namespace opcional do modelo no provedor do WhatsApp. |
| `in.TemplateParams.ContentMode` | `*string` | Não | Modo opcional de renderização do conteúdo do modelo do WhatsApp. |
| `in.TemplateParams.ProcessedParams.Body` | `map[string]string` | Não | Mapa que liga cada marcador do corpo do modelo (como "1" e "2") ao texto final exibido ao cliente. |
| `in.TemplateParams.ProcessedParams.Header.MediaType` | `string` | Não | Tipo de mídia exibida no cabeçalho do modelo do WhatsApp (image, video ou document). |
| `in.TemplateParams.ProcessedParams.Header.MediaURL` | `string` | Não | Endereço público da mídia exibida no cabeçalho do modelo do WhatsApp. |
| `in.TemplateParams.ProcessedParams.Buttons.Type` | `string` | Não | Tipo do parâmetro do botão interativo do modelo (por exemplo, url ou copy_code). |
| `in.TemplateParams.ProcessedParams.Buttons.Parameter` | `string` | Não | Valor dinâmico preenchido no botão interativo do modelo do WhatsApp. |
| `in.TemplateParams.ProcessedParams.Footer` | `map[string]string` | Não | Mapa com os valores dos marcadores opcionais do rodapé do modelo do WhatsApp. |
| `in.SenderType` | `string` | Não | Classe opcional do remetente da mensagem (por exemplo, User ou AgentBot). |
| `in.SenderID` | `*int64` | Não | Identificador numérico opcional para indicar qual usuário enviou a mensagem, quando permitido pela conta. |
| `in.CampaignID` | `*int64` | Não | Identificador numérico opcional da campanha associada à mensagem. |
| `in.SourceID` | `string` | Não | Identificador externo opcional da mensagem no canal de origem. |
| `in.EchoID` | `string` | Não | Identificador opcional gerado pela sua aplicação para correlacionar a mensagem nos eventos em tempo real. |

**Retorno:** `(Message, *Response, error)`. Devolve a mensagem registrada com seu identificador e estado de entrega, a resposta HTTP e um erro se a chamada falhar.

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
msg, _, err := client.Messages.Create(ctx, 1, 42, chatwoot.MessageCreate{
	Content:     "Recebemos sua solicitação e já estamos analisando.",
	MessageType: chatwoot.MessageTypeOutgoing,
})
if err != nil {
	return err
}
_ = msg
```

### Messages.CreateWithAttachments

Envia uma mensagem com um ou mais arquivos anexados em streaming (multipart/form-data) dentro de uma conversa. Atenção: quando Private é falso, esta chamada envia a mensagem e os arquivos diretamente ao cliente final no canal externo; quando Private é verdadeiro, grava apenas como nota interna. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando a resposta ou nota interna precisa incluir boletos, imagens ou comprovantes enviados como arquivo.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages`

```go
func (s *MessagesService) CreateWithAttachments(ctx context.Context, accountID, conversationID int64, in MessageCreate, attachments []Attachment) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde a mensagem e os arquivos serão enviados. |
| `in.Content` | `string` | Sim | Texto opcional enviado junto com os arquivos anexados. |
| `in.MessageType` | `MessageType` | Não | Direção ou categoria da mensagem enviada no formulário multipart (por exemplo, outgoing ou incoming). |
| `in.Private` | `bool` | Não | Quando verdadeiro, registra a mensagem e os anexos apenas como nota interna da equipe; quando falso, envia a mensagem e os arquivos ao cliente final. |
| `in.ContentType` | `string` | Não | Formato de exibição da mensagem enviado no formulário multipart (por exemplo, text). |
| `in.ContentMode` | `*string` | Não | Modo de renderização presente na estrutura de entrada; nesta chamada multipart o SDK envia apenas conteúdo, tipo de mensagem, nota privada, tipo de conteúdo e identificador de eco. |
| `in.ContentAttributes` | `map[string]any` | Não | Atributos estruturados presentes na estrutura de entrada; nesta chamada multipart o SDK envia apenas conteúdo, tipo de mensagem, nota privada, tipo de conteúdo e identificador de eco. |
| `in.TemplateParams.Name` | `string` | Sim | Nome de modelo do WhatsApp presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.Category` | `string` | Não | Categoria de modelo do WhatsApp presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.Language` | `string` | Sim | Idioma de modelo do WhatsApp presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.Namespace` | `string` | Não | Namespace de modelo do WhatsApp presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ContentMode` | `*string` | Não | Modo de renderização de modelo presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ProcessedParams.Body` | `map[string]string` | Não | Variáveis do corpo do modelo presentes na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ProcessedParams.Header.MediaType` | `string` | Não | Tipo de mídia do cabeçalho do modelo presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ProcessedParams.Header.MediaURL` | `string` | Não | Endereço de mídia do cabeçalho do modelo presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ProcessedParams.Buttons.Type` | `string` | Não | Tipo de botão do modelo presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ProcessedParams.Buttons.Parameter` | `string` | Não | Valor dinâmico de botão do modelo presente na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.TemplateParams.ProcessedParams.Footer` | `map[string]string` | Não | Variáveis do rodapé do modelo presentes na estrutura de entrada; nesta chamada multipart o SDK não serializa parâmetros de modelo. |
| `in.SenderType` | `string` | Não | Tipo de remetente presente na estrutura de entrada; nesta chamada multipart o SDK envia apenas conteúdo, tipo de mensagem, nota privada, tipo de conteúdo e identificador de eco. |
| `in.SenderID` | `*int64` | Não | Identificador de remetente presente na estrutura de entrada; nesta chamada multipart o SDK envia apenas conteúdo, tipo de mensagem, nota privada, tipo de conteúdo e identificador de eco. |
| `in.CampaignID` | `*int64` | Não | Identificador opcional de campanha presente na estrutura de entrada; nesta chamada multipart o SDK envia apenas conteúdo, tipo de mensagem, nota privada, tipo de conteúdo e identificador de eco. |
| `in.SourceID` | `string` | Não | Identificador externo presente na estrutura de entrada; nesta chamada multipart o SDK envia apenas conteúdo, tipo de mensagem, nota privada, tipo de conteúdo e identificador de eco. |
| `in.EchoID` | `string` | Não | Identificador opcional de correlação enviado no formulário multipart e devolvido nos eventos em tempo real. |
| `attachments.Filename` | `string` | Não | Nome do arquivo informado no envio multipart; deve ser preenchido e sem caracteres de controle. |
| `attachments.ContentType` | `string` | Não | Tipo MIME opcional do arquivo anexado; quando omitido, o SDK usa application/octet-stream. |
| `attachments.Reader` | `io.Reader` | Não | Leitor Go (io.Reader) de onde os bytes do arquivo são transmitidos sem carregar tudo em memória; o SDK não fecha o leitor. |

**Retorno:** `(Message, *Response, error)`. Devolve a mensagem criada com os anexos vinculados, a resposta HTTP e um erro se a chamada falhar.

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
att := chatwoot.Attachment{
	Filename:    "comprovante.txt",
	ContentType: "text/plain",
	Reader:      strings.NewReader("comprovante ficticio"),
}
msg, _, err := client.Messages.CreateWithAttachments(ctx, 1, 42, chatwoot.MessageCreate{
	Content:     "Segue o comprovante solicitado.",
	MessageType: chatwoot.MessageTypeOutgoing,
}, []chatwoot.Attachment{att})
if err != nil {
	return err
}
_ = msg
```

### Messages.Delete

Exclui permanentemente o conteúdo de uma mensagem de uma conversa. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Para apagar uma mensagem enviada por engano ou remover conteúdo sensível do histórico da conversa.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}`

```go
func (s *MessagesService) Delete(ctx context.Context, accountID, conversationID, messageID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde a mensagem está localizada. |
| `messageID` | `int64` | Sim | Identificador numérico da mensagem que será excluída. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da exclusão e um erro se a chamada falhar.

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
_, err := client.Messages.Delete(ctx, 1, 42, 99)
if err != nil {
	return err
}
```

### Messages.List

Lista as mensagens de uma conversa usando paginação por cursor (antes ou depois de uma mensagem específica), junto com metadados da conversa e do contato.

**Quando usar:** Para carregar o histórico de uma conversa em lotes, avançando ou voltando a partir de um ID de mensagem.

**Rota da API:** `GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages`

```go
func (s *MessagesService) List(ctx context.Context, accountID, conversationID int64, opts MessageListOptions) (MessageListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa cujas mensagens serão listadas. |
| `opts.Before` | `int64` | Não | Identificador numérico de mensagem usado para buscar apenas mensagens mais antigas que ela. |
| `opts.After` | `int64` | Não | Identificador numérico de mensagem usado para buscar apenas mensagens mais recentes que ela. |

**Retorno:** `(MessageListResult, *Response, error)`. Devolve as mensagens da página solicitada e os metadados da conversa, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Meta` | `*ConversationMeta` | Metadados da conversa, do contato e do agente responsável retornados junto com as mensagens. |
| `Payload` | `[]Message` | Lista com as mensagens retornadas pela consulta. |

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
result, _, err := client.Messages.List(ctx, 1, 42, chatwoot.MessageListOptions{
	Before: 120,
})
if err != nil {
	return err
}
_ = result
```

### Messages.Update

Atualiza o estado de entrega de uma mensagem na conversa e, quando necessário, registra o motivo de erro externo. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Em canais customizados via API, para informar ao Chatwoot que uma mensagem foi entregue ou falhou no provedor externo.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}`

```go
func (s *MessagesService) Update(ctx context.Context, accountID, conversationID, messageID int64, in MessageUpdate) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde a mensagem está registrada. |
| `messageID` | `int64` | Sim | Identificador numérico da mensagem que será atualizada. |
| `in.Status` | `string` | Não | Novo estado de entrega da mensagem (por exemplo, delivered ou failed). |
| `in.ExternalError` | `string` | Não | Texto opcional descrevendo a falha de entrega retornada pelo provedor externo. |

**Retorno:** `(Message, *Response, error)`. Devolve a mensagem atualizada, a resposta HTTP e um erro se a chamada falhar.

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
msg, _, err := client.Messages.Update(ctx, 1, 42, 99, chatwoot.MessageUpdate{
	Status:        "failed",
	ExternalError: "destino indisponível",
})
if err != nil {
	return err
}
_ = msg
```

