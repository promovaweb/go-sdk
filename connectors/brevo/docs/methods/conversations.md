# Conversations (Brevo SDK para Go)

Envia e gerencia mensagens de atendimento ao vivo, agentes e conversas de suporte na Brevo.

### Conversations.AgentOnlinePing

Mantém o status de um atendente como online no chat da Brevo por 2 a 3 minutos. A documentação da Brevo recomenda repetir o sinal a cada minuto enquanto o atendente estiver disponível.

**Quando usar:** Manter um operador visível como disponível no chat enquanto o painel de atendimento dele estiver aberto.

**Rota da API:** `POST /conversations/agentOnlinePing`

```go
func (s *ConversationsService) AgentOnlinePing(ctx context.Context, req ConversationAgentOnlinePingParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AgentEmail` | `string` | Não | Endereço de e-mail do atendente, usado junto com o nome e o marcador de origem quando o identificador do atendente não é informado. |
| `req.AgentID` | `string` | Não | Identificador único do atendente no Conversations; pode ser enviado sozinho no lugar dos outros dados. |
| `req.AgentName` | `string` | Não | Nome de exibição do atendente exibido aos visitantes na janela de chat. |
| `req.ReceivedFrom` | `string` | Não | Rótulo opcional que identifica a origem das mensagens criadas por esta integração. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o status online do atendente e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Conversations.AgentOnlinePing(ctx, brevo.ConversationAgentOnlinePingParams{
	AgentID:    "agent_01",
	AgentName:  "Ana Silva",
	AgentEmail: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Conversations.AssignVisitorGroup

Define qual grupo de atendimento fica responsável por um visitante no chat ou remove a atribuição atual.

**Quando usar:** Encaminhar um visitante do chat para a fila de um departamento específico ou retirar o atendimento do grupo atual.

**Rota da API:** `PUT /conversations/visitorGroup`

```go
func (s *ConversationsService) AssignVisitorGroup(ctx context.Context, req ConversationAssignVisitorGroupParams) (ConversationAssignVisitorGroupResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GroupID` | `json.RawMessage` | Sim | Identificador do grupo de atendentes que receberá o visitante (ou valor vazio para remover o grupo atual). |

**Retorno:** `(ConversationAssignVisitorGroupResult, *Response, error)`. Devolve o resultado da atribuição do grupo ao visitante, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GroupID` | `json.RawMessage` | Identificador do grupo de atendimento ao qual o visitante foi vinculado. |
| `VisitorID` | `json.RawMessage` | Identificador do visitante atribuído ao grupo. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Conversations.AssignVisitorGroup(ctx, brevo.ConversationAssignVisitorGroupParams{
	GroupID: json.RawMessage(`"group_suporte"`),
})
if err != nil {
	return err
}
fmt.Println(string(res.GroupID))
```

### Conversations.CreateMessage

Envia uma mensagem real ao visitante ou cliente final em uma conversa de chat, em nome de um atendente. Esta operação envia mensagem externa ao cliente e não é repetida automaticamente em caso de falha.

**Quando usar:** Responder diretamente a um cliente no chat a partir de um painel próprio ou integração de suporte.

**Rota da API:** `POST /conversations/messages`

```go
func (s *ConversationsService) CreateMessage(ctx context.Context, req ConversationCreateMessageParams) (ConversationMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AgentEmail` | `string` | Não | Endereço de e-mail do atendente remetente quando o identificador do atendente não é informado diretamente. |
| `req.AgentID` | `string` | Não | Identificador único do atendente que assina o envio da mensagem. |
| `req.AgentName` | `string` | Não | Nome do atendente exibido ao cliente final no histórico do chat. |
| `req.ReceivedFrom` | `string` | Não | Marcador opcional para diferenciar mensagens enviadas pela sua integração de outras mensagens da conta. |
| `req.Text` | `string` | Sim | Conteúdo em texto da mensagem que será entregue ao visitante na conversa. |
| `req.VisitorID` | `string` | Sim | Identificador único do visitante que receberá a mensagem no chat. |

**Retorno:** `(ConversationMessage, *Response, error)`. Devolve os dados da mensagem enviada na conversa, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do atendente em nome do qual a mensagem foi enviada (preenchido apenas em mensagens de atendentes). |
| `AgentName` | `string` | Nome do atendente exibido para o visitante durante a conversa. |
| `AgentUserpic` | `string` | Endereço da foto de perfil do atendente, preenchido somente quando o atendente enviou uma imagem. |
| `Attachments` | `[]ConversationMessageAttachmentItem` | Lista de arquivos anexados à mensagem da conversa. |
| `Bcc` | `[]EmailAddressResult` | Lista de destinatários em cópia oculta (CCO), aplicável apenas a mensagens em conversas por e-mail. |
| `Cc` | `[]EmailAddressResult` | Lista de destinatários em cópia (CC), aplicável apenas a mensagens em conversas por e-mail. |
| `CreatedAt` | `int64` | Carimbo de data e hora da criação da mensagem, expresso em milissegundos. |
| `File` | `*ConversationMessageAttachmentItem` | Arquivo principal vinculado diretamente à mensagem, quando houver um anexo único. |
| `ForwardedToSourceStatus` | `*ConversationMessageForwardedToSourceStatus` | Situação do encaminhamento desta mensagem de volta ao canal ou integração de origem. |
| `From` | `*EmailAddressResult` | Dados do remetente do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `HTML` | `string` | Conteúdo da mensagem formatado em HTML tratado para exibição. |
| `ID` | `string` | Identificador único da mensagem na conversa. |
| `Integrations` | `map[string]any` | Metadados das integrações associadas ao envio ou recebimento da mensagem. |
| `IsBot` | `bool` | Indica com true que a mensagem foi gerada automaticamente por um bot de inteligência artificial. |
| `IsMissed` | `bool` | Indica com true que se trata de uma mensagem perdida ou recebida fora do horário de atendimento. |
| `IsMissedByVisitor` | `bool` | Indica com true que a mensagem enviada pelo atendente ficou sem leitura pelo visitante em um chat encerrado. |
| `IsPushed` | `bool` | Indica com true que a mensagem foi enviada como mensagem automática empurrada (pushed). |
| `IsTrigger` | `bool` | Indica com true que a mensagem veio de gatilhos automáticos de chat direcionado ou da API de mensagem automática. |
| `RawUnsafeHTML` | `string` | Conteúdo HTML bruto da mensagem sem escape, podendo conter trechos não sanitizados. |
| `ReceivedFrom` | `string` | Marcação de origem usada em integrações bidirecionais via API REST para filtrar mensagens em webhooks e evitar loops infinitos. |
| `ReplyTo` | `*EmailAddressResult` | Endereço de resposta (Reply-To) do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `SourceMessageID` | `string` | Identificador atribuído à mensagem pelo canal ou sistema externo de origem. |
| `Subject` | `string` | Linha de assunto do e-mail, preenchida apenas em mensagens de conversas por e-mail. |
| `Text` | `string` | Texto simples da mensagem ou nome do arquivo anexado. |
| `To` | `[]EmailAddressResult` | Lista de destinatários principais do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `Type` | `string` | Indica quem enviou a mensagem: "agent" para atendentes ou "visitor" para visitantes. |
| `IsSentViaJsAPI` | `bool` | Indica com true que a mensagem foi disparada por meio da API JavaScript do widget. |
| `MessageType` | `string` | Categoria do conteúdo da mensagem trocada na conversa. |
| `IsForward` | `bool` | Indica com true que a mensagem foi encaminhada de outra conversa ou canal. |
| `Source` | `map[string]any` | Informações estruturadas sobre o canal de origem de onde a mensagem chegou. |
| `VisitorID` | `string` | Identificador do visitante participante da conversa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
msg, _, err := client.Conversations.CreateMessage(ctx, brevo.ConversationCreateMessageParams{
	VisitorID: "vis_901",
	AgentID:   "agent_01",
	Text:      "Seu pedido foi atualizado.",
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

### Conversations.CreatePushedMessage

Envia uma mensagem automática (proativa) para um visitante no chat, como avisos de pedido ou novidades do aplicativo. Esta operação envia mensagem externa ao cliente final e não é repetida automaticamente em caso de falha.

**Quando usar:** Disparar um aviso proativo no chat do site para comunicar uma mudança de entrega ou uma oferta contextual.

**Rota da API:** `POST /conversations/pushedMessages`

```go
func (s *ConversationsService) CreatePushedMessage(ctx context.Context, req ConversationCreatePushedMessageParams) (ConversationMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AgentID` | `string` | Não | Identificador único do atendente em nome de quem a mensagem automática será exibida. |
| `req.GroupID` | `string` | Não | Identificador do grupo de atendimento associado à mensagem automática. |
| `req.Text` | `string` | Sim | Texto da mensagem automática que aparecerá para o visitante. |
| `req.VisitorID` | `string` | Sim | Identificador único do visitante destinatário da mensagem automática. |

**Retorno:** `(ConversationMessage, *Response, error)`. Devolve os dados da mensagem automática enviada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do atendente em nome do qual a mensagem foi enviada (preenchido apenas em mensagens de atendentes). |
| `AgentName` | `string` | Nome do atendente exibido para o visitante durante a conversa. |
| `AgentUserpic` | `string` | Endereço da foto de perfil do atendente, preenchido somente quando o atendente enviou uma imagem. |
| `Attachments` | `[]ConversationMessageAttachmentItem` | Lista de arquivos anexados à mensagem da conversa. |
| `Bcc` | `[]EmailAddressResult` | Lista de destinatários em cópia oculta (CCO), aplicável apenas a mensagens em conversas por e-mail. |
| `Cc` | `[]EmailAddressResult` | Lista de destinatários em cópia (CC), aplicável apenas a mensagens em conversas por e-mail. |
| `CreatedAt` | `int64` | Carimbo de data e hora da criação da mensagem, expresso em milissegundos. |
| `File` | `*ConversationMessageAttachmentItem` | Arquivo principal vinculado diretamente à mensagem, quando houver um anexo único. |
| `ForwardedToSourceStatus` | `*ConversationMessageForwardedToSourceStatus` | Situação do encaminhamento desta mensagem de volta ao canal ou integração de origem. |
| `From` | `*EmailAddressResult` | Dados do remetente do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `HTML` | `string` | Conteúdo da mensagem formatado em HTML tratado para exibição. |
| `ID` | `string` | Identificador único da mensagem na conversa. |
| `Integrations` | `map[string]any` | Metadados das integrações associadas ao envio ou recebimento da mensagem. |
| `IsBot` | `bool` | Indica com true que a mensagem foi gerada automaticamente por um bot de inteligência artificial. |
| `IsMissed` | `bool` | Indica com true que se trata de uma mensagem perdida ou recebida fora do horário de atendimento. |
| `IsMissedByVisitor` | `bool` | Indica com true que a mensagem enviada pelo atendente ficou sem leitura pelo visitante em um chat encerrado. |
| `IsPushed` | `bool` | Indica com true que a mensagem foi enviada como mensagem automática empurrada (pushed). |
| `IsTrigger` | `bool` | Indica com true que a mensagem veio de gatilhos automáticos de chat direcionado ou da API de mensagem automática. |
| `RawUnsafeHTML` | `string` | Conteúdo HTML bruto da mensagem sem escape, podendo conter trechos não sanitizados. |
| `ReceivedFrom` | `string` | Marcação de origem usada em integrações bidirecionais via API REST para filtrar mensagens em webhooks e evitar loops infinitos. |
| `ReplyTo` | `*EmailAddressResult` | Endereço de resposta (Reply-To) do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `SourceMessageID` | `string` | Identificador atribuído à mensagem pelo canal ou sistema externo de origem. |
| `Subject` | `string` | Linha de assunto do e-mail, preenchida apenas em mensagens de conversas por e-mail. |
| `Text` | `string` | Texto simples da mensagem ou nome do arquivo anexado. |
| `To` | `[]EmailAddressResult` | Lista de destinatários principais do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `Type` | `string` | Indica quem enviou a mensagem: "agent" para atendentes ou "visitor" para visitantes. |
| `IsSentViaJsAPI` | `bool` | Indica com true que a mensagem foi disparada por meio da API JavaScript do widget. |
| `MessageType` | `string` | Categoria do conteúdo da mensagem trocada na conversa. |
| `IsForward` | `bool` | Indica com true que a mensagem foi encaminhada de outra conversa ou canal. |
| `Source` | `map[string]any` | Informações estruturadas sobre o canal de origem de onde a mensagem chegou. |
| `VisitorID` | `string` | Identificador do visitante participante da conversa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
msg, _, err := client.Conversations.CreatePushedMessage(ctx, brevo.ConversationCreatePushedMessageParams{
	VisitorID: "vis_901",
	AgentID:   "agent_01",
	Text:      "O item da sua lista voltou ao estoque.",
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

### Conversations.DeleteMessage

Exclui permanentemente uma mensagem enviada por um atendente em uma conversa. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Retirar da conversa uma resposta enviada por engano ou com informação desatualizada.

**Rota da API:** `DELETE /conversations/messages/{id}`

```go
func (s *ConversationsService) DeleteMessage(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da mensagem de conversa que será excluída. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da mensagem e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Conversations.DeleteMessage(ctx, "msg_101")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Conversations.DeletePushedMessage

Exclui permanentemente uma mensagem automática enviada anteriormente a um visitante. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Cancelar e apagar uma notificação proativa que não faz mais sentido exibir ao visitante no chat.

**Rota da API:** `DELETE /conversations/pushedMessages/{id}`

```go
func (s *ConversationsService) DeletePushedMessage(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da mensagem automática que será removida. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da mensagem automática e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Conversations.DeletePushedMessage(ctx, "pmsg_202")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Conversations.GetMessage

Consulta o conteúdo e os metadados de uma mensagem específica enviada em uma conversa.

**Quando usar:** Auditar o texto, o autor e os anexos de uma mensagem específica recebida em um evento de atendimento.

**Rota da API:** `GET /conversations/messages/{id}`

```go
func (s *ConversationsService) GetMessage(ctx context.Context, id string) (ConversationMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da mensagem de conversa que se deseja consultar. |

**Retorno:** `(ConversationMessage, *Response, error)`. Devolve os dados da mensagem encontrada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do atendente em nome do qual a mensagem foi enviada (preenchido apenas em mensagens de atendentes). |
| `AgentName` | `string` | Nome do atendente exibido para o visitante durante a conversa. |
| `AgentUserpic` | `string` | Endereço da foto de perfil do atendente, preenchido somente quando o atendente enviou uma imagem. |
| `Attachments` | `[]ConversationMessageAttachmentItem` | Lista de arquivos anexados à mensagem da conversa. |
| `Bcc` | `[]EmailAddressResult` | Lista de destinatários em cópia oculta (CCO), aplicável apenas a mensagens em conversas por e-mail. |
| `Cc` | `[]EmailAddressResult` | Lista de destinatários em cópia (CC), aplicável apenas a mensagens em conversas por e-mail. |
| `CreatedAt` | `int64` | Carimbo de data e hora da criação da mensagem, expresso em milissegundos. |
| `File` | `*ConversationMessageAttachmentItem` | Arquivo principal vinculado diretamente à mensagem, quando houver um anexo único. |
| `ForwardedToSourceStatus` | `*ConversationMessageForwardedToSourceStatus` | Situação do encaminhamento desta mensagem de volta ao canal ou integração de origem. |
| `From` | `*EmailAddressResult` | Dados do remetente do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `HTML` | `string` | Conteúdo da mensagem formatado em HTML tratado para exibição. |
| `ID` | `string` | Identificador único da mensagem na conversa. |
| `Integrations` | `map[string]any` | Metadados das integrações associadas ao envio ou recebimento da mensagem. |
| `IsBot` | `bool` | Indica com true que a mensagem foi gerada automaticamente por um bot de inteligência artificial. |
| `IsMissed` | `bool` | Indica com true que se trata de uma mensagem perdida ou recebida fora do horário de atendimento. |
| `IsMissedByVisitor` | `bool` | Indica com true que a mensagem enviada pelo atendente ficou sem leitura pelo visitante em um chat encerrado. |
| `IsPushed` | `bool` | Indica com true que a mensagem foi enviada como mensagem automática empurrada (pushed). |
| `IsTrigger` | `bool` | Indica com true que a mensagem veio de gatilhos automáticos de chat direcionado ou da API de mensagem automática. |
| `RawUnsafeHTML` | `string` | Conteúdo HTML bruto da mensagem sem escape, podendo conter trechos não sanitizados. |
| `ReceivedFrom` | `string` | Marcação de origem usada em integrações bidirecionais via API REST para filtrar mensagens em webhooks e evitar loops infinitos. |
| `ReplyTo` | `*EmailAddressResult` | Endereço de resposta (Reply-To) do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `SourceMessageID` | `string` | Identificador atribuído à mensagem pelo canal ou sistema externo de origem. |
| `Subject` | `string` | Linha de assunto do e-mail, preenchida apenas em mensagens de conversas por e-mail. |
| `Text` | `string` | Texto simples da mensagem ou nome do arquivo anexado. |
| `To` | `[]EmailAddressResult` | Lista de destinatários principais do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `Type` | `string` | Indica quem enviou a mensagem: "agent" para atendentes ou "visitor" para visitantes. |
| `IsSentViaJsAPI` | `bool` | Indica com true que a mensagem foi disparada por meio da API JavaScript do widget. |
| `MessageType` | `string` | Categoria do conteúdo da mensagem trocada na conversa. |
| `IsForward` | `bool` | Indica com true que a mensagem foi encaminhada de outra conversa ou canal. |
| `Source` | `map[string]any` | Informações estruturadas sobre o canal de origem de onde a mensagem chegou. |
| `VisitorID` | `string` | Identificador do visitante participante da conversa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
msg, _, err := client.Conversations.GetMessage(ctx, "msg_101")
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

### Conversations.GetPushedMessage

Consulta os detalhes de uma mensagem automática específica enviada pelo Conversations.

**Quando usar:** Conferir o conteúdo e os dados de entrega de uma mensagem proativa disparada anteriormente.

**Rota da API:** `GET /conversations/pushedMessages/{id}`

```go
func (s *ConversationsService) GetPushedMessage(ctx context.Context, id string) (ConversationMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da mensagem automática que se deseja consultar. |

**Retorno:** `(ConversationMessage, *Response, error)`. Devolve os dados da mensagem automática encontrada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do atendente em nome do qual a mensagem foi enviada (preenchido apenas em mensagens de atendentes). |
| `AgentName` | `string` | Nome do atendente exibido para o visitante durante a conversa. |
| `AgentUserpic` | `string` | Endereço da foto de perfil do atendente, preenchido somente quando o atendente enviou uma imagem. |
| `Attachments` | `[]ConversationMessageAttachmentItem` | Lista de arquivos anexados à mensagem da conversa. |
| `Bcc` | `[]EmailAddressResult` | Lista de destinatários em cópia oculta (CCO), aplicável apenas a mensagens em conversas por e-mail. |
| `Cc` | `[]EmailAddressResult` | Lista de destinatários em cópia (CC), aplicável apenas a mensagens em conversas por e-mail. |
| `CreatedAt` | `int64` | Carimbo de data e hora da criação da mensagem, expresso em milissegundos. |
| `File` | `*ConversationMessageAttachmentItem` | Arquivo principal vinculado diretamente à mensagem, quando houver um anexo único. |
| `ForwardedToSourceStatus` | `*ConversationMessageForwardedToSourceStatus` | Situação do encaminhamento desta mensagem de volta ao canal ou integração de origem. |
| `From` | `*EmailAddressResult` | Dados do remetente do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `HTML` | `string` | Conteúdo da mensagem formatado em HTML tratado para exibição. |
| `ID` | `string` | Identificador único da mensagem na conversa. |
| `Integrations` | `map[string]any` | Metadados das integrações associadas ao envio ou recebimento da mensagem. |
| `IsBot` | `bool` | Indica com true que a mensagem foi gerada automaticamente por um bot de inteligência artificial. |
| `IsMissed` | `bool` | Indica com true que se trata de uma mensagem perdida ou recebida fora do horário de atendimento. |
| `IsMissedByVisitor` | `bool` | Indica com true que a mensagem enviada pelo atendente ficou sem leitura pelo visitante em um chat encerrado. |
| `IsPushed` | `bool` | Indica com true que a mensagem foi enviada como mensagem automática empurrada (pushed). |
| `IsTrigger` | `bool` | Indica com true que a mensagem veio de gatilhos automáticos de chat direcionado ou da API de mensagem automática. |
| `RawUnsafeHTML` | `string` | Conteúdo HTML bruto da mensagem sem escape, podendo conter trechos não sanitizados. |
| `ReceivedFrom` | `string` | Marcação de origem usada em integrações bidirecionais via API REST para filtrar mensagens em webhooks e evitar loops infinitos. |
| `ReplyTo` | `*EmailAddressResult` | Endereço de resposta (Reply-To) do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `SourceMessageID` | `string` | Identificador atribuído à mensagem pelo canal ou sistema externo de origem. |
| `Subject` | `string` | Linha de assunto do e-mail, preenchida apenas em mensagens de conversas por e-mail. |
| `Text` | `string` | Texto simples da mensagem ou nome do arquivo anexado. |
| `To` | `[]EmailAddressResult` | Lista de destinatários principais do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `Type` | `string` | Indica quem enviou a mensagem: "agent" para atendentes ou "visitor" para visitantes. |
| `IsSentViaJsAPI` | `bool` | Indica com true que a mensagem foi disparada por meio da API JavaScript do widget. |
| `MessageType` | `string` | Categoria do conteúdo da mensagem trocada na conversa. |
| `IsForward` | `bool` | Indica com true que a mensagem foi encaminhada de outra conversa ou canal. |
| `Source` | `map[string]any` | Informações estruturadas sobre o canal de origem de onde a mensagem chegou. |
| `VisitorID` | `string` | Identificador do visitante participante da conversa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
msg, _, err := client.Conversations.GetPushedMessage(ctx, "pmsg_202")
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

### Conversations.UpdateMessage

Altera o texto de uma mensagem já enviada por um atendente na conversa, atualizando o que o cliente vê no chat. Esta operação não é repetida automaticamente em caso de falha.

**Quando usar:** Corrigir um erro de digitação ou atualizar um link em uma mensagem que o atendente já publicou no chat.

**Rota da API:** `PUT /conversations/messages/{id}`

```go
func (s *ConversationsService) UpdateMessage(ctx context.Context, id string, req ConversationUpdateMessageParams) (ConversationMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da mensagem de conversa que terá o texto alterado. |
| `req.Text` | `string` | Sim | Novo texto que substituirá o conteúdo anterior da mensagem na conversa. |

**Retorno:** `(ConversationMessage, *Response, error)`. Devolve a mensagem já atualizada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do atendente em nome do qual a mensagem foi enviada (preenchido apenas em mensagens de atendentes). |
| `AgentName` | `string` | Nome do atendente exibido para o visitante durante a conversa. |
| `AgentUserpic` | `string` | Endereço da foto de perfil do atendente, preenchido somente quando o atendente enviou uma imagem. |
| `Attachments` | `[]ConversationMessageAttachmentItem` | Lista de arquivos anexados à mensagem da conversa. |
| `Bcc` | `[]EmailAddressResult` | Lista de destinatários em cópia oculta (CCO), aplicável apenas a mensagens em conversas por e-mail. |
| `Cc` | `[]EmailAddressResult` | Lista de destinatários em cópia (CC), aplicável apenas a mensagens em conversas por e-mail. |
| `CreatedAt` | `int64` | Carimbo de data e hora da criação da mensagem, expresso em milissegundos. |
| `File` | `*ConversationMessageAttachmentItem` | Arquivo principal vinculado diretamente à mensagem, quando houver um anexo único. |
| `ForwardedToSourceStatus` | `*ConversationMessageForwardedToSourceStatus` | Situação do encaminhamento desta mensagem de volta ao canal ou integração de origem. |
| `From` | `*EmailAddressResult` | Dados do remetente do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `HTML` | `string` | Conteúdo da mensagem formatado em HTML tratado para exibição. |
| `ID` | `string` | Identificador único da mensagem na conversa. |
| `Integrations` | `map[string]any` | Metadados das integrações associadas ao envio ou recebimento da mensagem. |
| `IsBot` | `bool` | Indica com true que a mensagem foi gerada automaticamente por um bot de inteligência artificial. |
| `IsMissed` | `bool` | Indica com true que se trata de uma mensagem perdida ou recebida fora do horário de atendimento. |
| `IsMissedByVisitor` | `bool` | Indica com true que a mensagem enviada pelo atendente ficou sem leitura pelo visitante em um chat encerrado. |
| `IsPushed` | `bool` | Indica com true que a mensagem foi enviada como mensagem automática empurrada (pushed). |
| `IsTrigger` | `bool` | Indica com true que a mensagem veio de gatilhos automáticos de chat direcionado ou da API de mensagem automática. |
| `RawUnsafeHTML` | `string` | Conteúdo HTML bruto da mensagem sem escape, podendo conter trechos não sanitizados. |
| `ReceivedFrom` | `string` | Marcação de origem usada em integrações bidirecionais via API REST para filtrar mensagens em webhooks e evitar loops infinitos. |
| `ReplyTo` | `*EmailAddressResult` | Endereço de resposta (Reply-To) do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `SourceMessageID` | `string` | Identificador atribuído à mensagem pelo canal ou sistema externo de origem. |
| `Subject` | `string` | Linha de assunto do e-mail, preenchida apenas em mensagens de conversas por e-mail. |
| `Text` | `string` | Texto simples da mensagem ou nome do arquivo anexado. |
| `To` | `[]EmailAddressResult` | Lista de destinatários principais do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `Type` | `string` | Indica quem enviou a mensagem: "agent" para atendentes ou "visitor" para visitantes. |
| `IsSentViaJsAPI` | `bool` | Indica com true que a mensagem foi disparada por meio da API JavaScript do widget. |
| `MessageType` | `string` | Categoria do conteúdo da mensagem trocada na conversa. |
| `IsForward` | `bool` | Indica com true que a mensagem foi encaminhada de outra conversa ou canal. |
| `Source` | `map[string]any` | Informações estruturadas sobre o canal de origem de onde a mensagem chegou. |
| `VisitorID` | `string` | Identificador do visitante participante da conversa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
msg, _, err := client.Conversations.UpdateMessage(ctx, "msg_101", brevo.ConversationUpdateMessageParams{
	Text: "Seu pedido saiu para entrega.",
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

### Conversations.UpdatePushedMessage

Altera o texto de uma mensagem automática já enviada a um visitante no chat. Esta operação não é repetida automaticamente em caso de falha.

**Quando usar:** Ajustar o texto de um aviso proativo já enviado ao visitante sem precisar criar outro disparo.

**Rota da API:** `PUT /conversations/pushedMessages/{id}`

```go
func (s *ConversationsService) UpdatePushedMessage(ctx context.Context, id string, req ConversationUpdatePushedMessageParams) (ConversationMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da mensagem automática que será editada. |
| `req.Text` | `string` | Sim | Novo texto que substituirá o conteúdo da mensagem automática. |

**Retorno:** `(ConversationMessage, *Response, error)`. Devolve a mensagem automática já atualizada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AgentID` | `string` | Identificador do atendente em nome do qual a mensagem foi enviada (preenchido apenas em mensagens de atendentes). |
| `AgentName` | `string` | Nome do atendente exibido para o visitante durante a conversa. |
| `AgentUserpic` | `string` | Endereço da foto de perfil do atendente, preenchido somente quando o atendente enviou uma imagem. |
| `Attachments` | `[]ConversationMessageAttachmentItem` | Lista de arquivos anexados à mensagem da conversa. |
| `Bcc` | `[]EmailAddressResult` | Lista de destinatários em cópia oculta (CCO), aplicável apenas a mensagens em conversas por e-mail. |
| `Cc` | `[]EmailAddressResult` | Lista de destinatários em cópia (CC), aplicável apenas a mensagens em conversas por e-mail. |
| `CreatedAt` | `int64` | Carimbo de data e hora da criação da mensagem, expresso em milissegundos. |
| `File` | `*ConversationMessageAttachmentItem` | Arquivo principal vinculado diretamente à mensagem, quando houver um anexo único. |
| `ForwardedToSourceStatus` | `*ConversationMessageForwardedToSourceStatus` | Situação do encaminhamento desta mensagem de volta ao canal ou integração de origem. |
| `From` | `*EmailAddressResult` | Dados do remetente do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `HTML` | `string` | Conteúdo da mensagem formatado em HTML tratado para exibição. |
| `ID` | `string` | Identificador único da mensagem na conversa. |
| `Integrations` | `map[string]any` | Metadados das integrações associadas ao envio ou recebimento da mensagem. |
| `IsBot` | `bool` | Indica com true que a mensagem foi gerada automaticamente por um bot de inteligência artificial. |
| `IsMissed` | `bool` | Indica com true que se trata de uma mensagem perdida ou recebida fora do horário de atendimento. |
| `IsMissedByVisitor` | `bool` | Indica com true que a mensagem enviada pelo atendente ficou sem leitura pelo visitante em um chat encerrado. |
| `IsPushed` | `bool` | Indica com true que a mensagem foi enviada como mensagem automática empurrada (pushed). |
| `IsTrigger` | `bool` | Indica com true que a mensagem veio de gatilhos automáticos de chat direcionado ou da API de mensagem automática. |
| `RawUnsafeHTML` | `string` | Conteúdo HTML bruto da mensagem sem escape, podendo conter trechos não sanitizados. |
| `ReceivedFrom` | `string` | Marcação de origem usada em integrações bidirecionais via API REST para filtrar mensagens em webhooks e evitar loops infinitos. |
| `ReplyTo` | `*EmailAddressResult` | Endereço de resposta (Reply-To) do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `SourceMessageID` | `string` | Identificador atribuído à mensagem pelo canal ou sistema externo de origem. |
| `Subject` | `string` | Linha de assunto do e-mail, preenchida apenas em mensagens de conversas por e-mail. |
| `Text` | `string` | Texto simples da mensagem ou nome do arquivo anexado. |
| `To` | `[]EmailAddressResult` | Lista de destinatários principais do e-mail, aplicável apenas a mensagens em conversas por e-mail. |
| `Type` | `string` | Indica quem enviou a mensagem: "agent" para atendentes ou "visitor" para visitantes. |
| `IsSentViaJsAPI` | `bool` | Indica com true que a mensagem foi disparada por meio da API JavaScript do widget. |
| `MessageType` | `string` | Categoria do conteúdo da mensagem trocada na conversa. |
| `IsForward` | `bool` | Indica com true que a mensagem foi encaminhada de outra conversa ou canal. |
| `Source` | `map[string]any` | Informações estruturadas sobre o canal de origem de onde a mensagem chegou. |
| `VisitorID` | `string` | Identificador do visitante participante da conversa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
msg, _, err := client.Conversations.UpdatePushedMessage(ctx, "pmsg_202", brevo.ConversationUpdatePushedMessageParams{
	Text: "Seu cupom de boas-vindas vence hoje.",
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

