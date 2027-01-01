# PublicConversations (Chatwoot SDK para Go)

Cria, lista, consulta, resolve e controla digitação de conversas pela API Pública.

### PublicConversations.Create

Abre uma nova conversa em nome do cliente final pela Client API pública. Atenção: iniciar a conversa notifica os agentes na caixa de entrada e dispara automações configuradas (incluindo eventuais respostas automáticas ao cliente). O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando o cliente final clica para iniciar um novo atendimento em um widget ou aplicativo personalizado.

**Rota da API:** `POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations`

```go
func (s *PublicConversationsService) Create(ctx context.Context, inboxIdentifier, contactIdentifier string, in PublicConversationCreate, opts ...PublicCallOptions) (PublicConversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) que está abrindo a conversa. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa opcional de atributos personalizados anexados à nova conversa. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(PublicConversation, *Response, error)`. Devolve a conversa pública criada com identificador e estado inicial, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador da conversa. |
| `UUID` | `string` | Identificador universal (UUID) único da conversa. |
| `InboxID` | `int64` | Número identificador da caixa de entrada onde a conversa acontece. |
| `Status` | `ConversationStatus` | Situação atual da conversa (por exemplo, aberta, pendente ou resolvida). |
| `Messages` | `[]Message` | Lista de mensagens já incluídas na resposta da conversa. |
| `Contact` | `*PublicContact` | Dados do contato participante da conversa retornados pela Client API. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados anexados à conversa. |
| `AgentLastSeenAt` | `Timestamp` | Data e hora da última vez em que um agente visualizou a conversa. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora da última vez em que o cliente visualizou a conversa. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |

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
conv, _, err := public.Conversations.Create(ctx, "inbox-exemplo", "contato-exemplo", chatwoot.PublicConversationCreate{
	CustomAttributes: map[string]any{"origem": "app-mobile"},
})
if err != nil {
	return err
}
_ = conv
```

### PublicConversations.Get

Consulta uma conversa específica de um contato pela Client API pública, incluindo estado e mensagens embutidas.

**Quando usar:** Para abrir a tela de detalhes de uma conversa específica no aplicativo do cliente com seu estado atual.

**Rota da API:** `GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}`

```go
func (s *PublicConversationsService) Get(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (PublicConversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) dono da conversa. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa que você quer consultar. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(PublicConversation, *Response, error)`. Devolve os detalhes da conversa pública encontrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador da conversa. |
| `UUID` | `string` | Identificador universal (UUID) único da conversa. |
| `InboxID` | `int64` | Número identificador da caixa de entrada onde a conversa acontece. |
| `Status` | `ConversationStatus` | Situação atual da conversa (por exemplo, aberta, pendente ou resolvida). |
| `Messages` | `[]Message` | Lista de mensagens já incluídas na resposta da conversa. |
| `Contact` | `*PublicContact` | Dados do contato participante da conversa retornados pela Client API. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados anexados à conversa. |
| `AgentLastSeenAt` | `Timestamp` | Data e hora da última vez em que um agente visualizou a conversa. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora da última vez em que o cliente visualizou a conversa. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |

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
conv, _, err := public.Conversations.Get(ctx, "inbox-exemplo", "contato-exemplo", 42)
if err != nil {
	return err
}
_ = conv
```

### PublicConversations.List

Lista todas as conversas pertencentes a um contato em uma caixa de entrada pela Client API pública.

**Quando usar:** Para exibir no aplicativo do cliente o histórico de atendimentos abertos e anteriores daquele contato.

**Rota da API:** `GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations`

```go
func (s *PublicConversationsService) List(ctx context.Context, inboxIdentifier, contactIdentifier string, opts ...PublicCallOptions) ([]PublicConversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) cujas conversas serão listadas. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `([]PublicConversation, *Response, error)`. Devolve a lista de conversas públicas do contato, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador da conversa. |
| `UUID` | `string` | Identificador universal (UUID) único da conversa. |
| `InboxID` | `int64` | Número identificador da caixa de entrada onde a conversa acontece. |
| `Status` | `ConversationStatus` | Situação atual da conversa (por exemplo, aberta, pendente ou resolvida). |
| `Messages` | `[]Message` | Lista de mensagens já incluídas na resposta da conversa. |
| `Contact` | `*PublicContact` | Dados do contato participante da conversa retornados pela Client API. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados anexados à conversa. |
| `AgentLastSeenAt` | `Timestamp` | Data e hora da última vez em que um agente visualizou a conversa. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora da última vez em que o cliente visualizou a conversa. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |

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
convs, _, err := public.Conversations.List(ctx, "inbox-exemplo", "contato-exemplo")
if err != nil {
	return err
}
_ = convs
```

### PublicConversations.ToggleStatus

Alterna ou marca como resolvida a situação de uma conversa do contato pela Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando o próprio cliente encerra o atendimento ou reabre uma conversa resolvida pelo widget.

**Rota da API:** `POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_status`

```go
func (s *PublicConversationsService) ToggleStatus(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (PublicConversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) participante da conversa. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa cujo estado será alternado. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(PublicConversation, *Response, error)`. Devolve a conversa pública com o novo estado aplicado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador da conversa. |
| `UUID` | `string` | Identificador universal (UUID) único da conversa. |
| `InboxID` | `int64` | Número identificador da caixa de entrada onde a conversa acontece. |
| `Status` | `ConversationStatus` | Situação atual da conversa (por exemplo, aberta, pendente ou resolvida). |
| `Messages` | `[]Message` | Lista de mensagens já incluídas na resposta da conversa. |
| `Contact` | `*PublicContact` | Dados do contato participante da conversa retornados pela Client API. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados anexados à conversa. |
| `AgentLastSeenAt` | `Timestamp` | Data e hora da última vez em que um agente visualizou a conversa. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora da última vez em que o cliente visualizou a conversa. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |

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
conv, _, err := public.Conversations.ToggleStatus(ctx, "inbox-exemplo", "contato-exemplo", 42)
if err != nil {
	return err
}
_ = conv
```

### PublicConversations.ToggleTyping

Liga ou desliga o indicador de digitação do contato em uma conversa pela Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para mostrar em tempo real ao atendente que o cliente está escrevendo ou parou de digitar no chat.

**Rota da API:** `POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_typing`

```go
func (s *PublicConversationsService) ToggleTyping(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, status TypingStatus, opts ...PublicCallOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) que está digitando. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa onde o indicador será exibido. |
| `status` | `TypingStatus` | Sim | Estado do indicador de digitação: on para mostrar que está digitando ou off para encerrar. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da atualização do indicador e um erro se a chamada falhar.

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
_, err = public.Conversations.ToggleTyping(ctx, "inbox-exemplo", "contato-exemplo", 42, chatwoot.TypingStatusOn)
if err != nil {
	return err
}
```

### PublicConversations.UpdateLastSeen

Marca as mensagens de uma conversa como lidas pelo contato na Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Assim que o cliente visualiza a janela da conversa, para atualizar o marcador de leitura no painel dos agentes.

**Rota da API:** `POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/update_last_seen`

```go
func (s *PublicConversationsService) UpdateLastSeen(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usada na Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) que leu as mensagens. |
| `conversationID` | `int64` | Sim | Identificador numérico da conversa marcada como lida. |
| `opts.IdentifierHash` | `string` | Não | Resumo HMAC-SHA256 opcional enviado na query string quando a caixa de entrada exige validação de identidade. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da confirmação de leitura e um erro se a chamada falhar.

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
_, err = public.Conversations.UpdateLastSeen(ctx, "inbox-exemplo", "contato-exemplo", 42)
if err != nil {
	return err
}
```

