# Conversations (Chatwoot SDK para Go)

Gerencia conversas de atendimento, filtros, status, atribuição, prioridade, etiquetas e campos personalizados.

### Conversations.All

Percorre automaticamente todas as páginas de conversas da conta que correspondem aos filtros informados.

**Quando usar:** Para coletar todas as conversas abertas ou de um time inteiro em rotinas de auditoria, SLA ou ingestão em data warehouse.

**Rota da API:** Iterador local de paginação que chama Conversations.List até percorrer todas as páginas; não corresponde a um endpoint HTTP próprio.

```go
func (s *ConversationsService) All(ctx context.Context, accountID int64, opts ConversationListOptions) iter.Seq2[Conversation, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.AssigneeType` | `string` | Não | Filtra por atribuição: me (minhas), unassigned (sem responsável), assigned (atribuídas) ou all (todas). |
| `opts.Status` | `ConversationStatus` | Não | Filtra pelo estado da conversa: open, resolved, pending, snoozed ou all. |
| `opts.Query` | `string` | Não | Termo de busca livre para filtrar conversas. |
| `opts.InboxID` | `int64` | Não | Identificador numérico da caixa de entrada para listar apenas conversas daquele canal. |
| `opts.TeamID` | `int64` | Não | Identificador numérico do time para listar apenas conversas atribuídas a ele. |
| `opts.Labels` | `[]string` | Não | Lista de nomes de etiquetas usada para filtrar conversas marcadas. |
| `opts.SortBy` | `string` | Não | Ordem de listagem (por exemplo, last_activity_at_desc ou created_at_asc). |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |

**Retorno:** `iter.Seq2[Conversation, error]`. Devolve um iterador Go (iter.Seq2[Conversation, error]) que entrega cada conversa ou o primeiro erro encontrado.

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
for conv, err := range client.Conversations.All(ctx, 1, chatwoot.ConversationListOptions{Status: chatwoot.ConversationStatusOpen}) {
	if err != nil {
		return err
	}
	_ = conv
}
```

### Conversations.Assign

Atribui ou remove o agente responsável e o time de uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** No roteamento automático de fila, para encaminhar uma conversa ao atendente ou time especializado logo após a triagem.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/assignments`

```go
func (s *ConversationsService) Assign(ctx context.Context, accountID, conversationID int64, in ConversationAssignment) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa que será atribuída. |
| `in.AssigneeID` | `*int64` | Não | Identificador numérico do agente que assume a conversa; enviar 0 ou omitir pode remover a atribuição, dependendo da versão do servidor Chatwoot. |
| `in.TeamID` | `*int64` | Não | Identificador do time responsável pela conversa. |

**Retorno:** `(json.RawMessage, *Response, error)`. Devolve o JSON bruto retornado pelo Chatwoot em json.RawMessage, os metadados da resposta HTTP e um erro se a atribuição falhar.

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
assigneeID := int64(5)
teamID := int64(2)
raw, _, err := client.Conversations.Assign(ctx, 1, 42, chatwoot.ConversationAssignment{
	AssigneeID: &assigneeID,
	TeamID:     &teamID,
})
if err != nil {
	return err
}
_ = raw
```

### Conversations.Create

Cria uma nova conversa na conta. Atenção: quando in.Message é preenchido, o Chatwoot envia imediatamente uma mensagem externa ao cliente final. Esta operação não é repetida automaticamente em caso de falha.

**Quando usar:** Ao iniciar um atendimento proativo a partir de um evento do sistema, como falha de pagamento ou entrega atrasada.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations`

```go
func (s *ConversationsService) Create(ctx context.Context, accountID int64, in ConversationCreate) (Conversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.SourceID` | `string` | Não | Identificador de origem do contato dentro da caixa de entrada escolhida. |
| `in.InboxID` | `int64` | Não | Identificador numérico da caixa de entrada onde a conversa será aberta. |
| `in.ContactID` | `int64` | Não | Identificador numérico de um contato já cadastrado na conta. |
| `in.Status` | `ConversationStatus` | Não | Estado inicial da conversa ao ser criada (por exemplo, open, pending ou snoozed). |
| `in.AssigneeID` | `*int64` | Não | Identificador numérico do agente já atribuído na abertura da conversa. |
| `in.TeamID` | `*int64` | Não | Identificador numérico do time atribuído na criação da conversa. |
| `in.SnoozedUntil` | `*int64` | Não | Timestamp Unix em segundos até quando a conversa permanece adiada (snoozed). |
| `in.AdditionalAttributes` | `map[string]any` | Não | Mapa com metadados adicionais específicos do canal da conversa. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa com valores de atributos personalizados vinculados à conversa. |
| `in.Message.Content` | `string` | Sim | Texto da mensagem inicial enviada ao cliente final ao criar a conversa. |
| `in.Message.TemplateParams.Name` | `string` | Sim | Nome exato do modelo aprovado no WhatsApp. |
| `in.Message.TemplateParams.Category` | `string` | Não | Categoria do modelo de WhatsApp aprovado (por exemplo, UTILITY ou MARKETING). |
| `in.Message.TemplateParams.Language` | `string` | Sim | Código de idioma BCP-47 do modelo de WhatsApp (por exemplo, pt_BR). |
| `in.Message.TemplateParams.Namespace` | `string` | Não | Namespace opcional do modelo no provedor de WhatsApp. |
| `in.Message.TemplateParams.ContentMode` | `*string` | Não | Modo opcional de renderização do conteúdo do modelo. |
| `in.Message.TemplateParams.ProcessedParams.Body` | `map[string]string` | Não | Mapa de variáveis preenchidas no corpo do modelo (por exemplo, chaves 1 e 2). |
| `in.Message.TemplateParams.ProcessedParams.Header.MediaType` | `string` | Não | Tipo da mídia exibida no cabeçalho do modelo: image, video ou document. |
| `in.Message.TemplateParams.ProcessedParams.Header.MediaURL` | `string` | Não | URL pública do arquivo de mídia usado no cabeçalho do modelo. |
| `in.Message.TemplateParams.ProcessedParams.Buttons.Type` | `string` | Não | Tipo de parâmetro do botão interativo (por exemplo, url ou copy_code). |
| `in.Message.TemplateParams.ProcessedParams.Buttons.Parameter` | `string` | Não | Valor dinâmico preenchido no botão interativo do modelo. |
| `in.Message.TemplateParams.ProcessedParams.Footer` | `map[string]string` | Não | Mapa de variáveis opcionais do rodapé do modelo. |

**Retorno:** `(Conversation, *Response, error)`. Devolve a conversa criada em Conversation, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número sequencial de exibição da conversa usado nas rotas da API REST. |
| `UUID` | `string` | Identificador universal único (UUID) da conversa quando devolvido pelo servidor. |
| `AccountID` | `int64` | Identificador da conta à qual a conversa pertence. |
| `InboxID` | `int64` | Identificador da caixa de entrada em que a conversa foi recebida. |
| `Status` | `ConversationStatus` | Estado atual do ciclo de vida da conversa (como aberta, pendente, adiada ou resolvida). |
| `Priority` | `ConversationPriority` | Nível de urgência atribuído à conversa. |
| `UnreadCount` | `int` | Quantidade de mensagens ainda não lidas na conversa. |
| `CanReply` | `*bool` | Indica se um agente pode responder à conversa no momento atual (por exemplo, conforme janelas do canal). |
| `Muted` | `bool` | Indica se as notificações desta conversa estão silenciadas. |
| `Labels` | `[]string` | Lista com os nomes das etiquetas aplicadas à conversa. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados específicos do canal onde a conversa acontece. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para a conversa. |
| `Meta` | `*ConversationMeta` | Metadados estruturados com dados do cliente remetente, agente responsável e canal. |
| `Messages` | `[]Message` | Lista de mensagens recentes incluídas diretamente nas respostas de listagem ou detalhe. |
| `LastNonActivityMessage` | `*Message` | Última mensagem real trocada na conversa, ignorando avisos automáticos de atividade, quando embutida na resposta. |
| `AppliedSLA` | `json.RawMessage` | Objeto JSON bruto com detalhes da política de SLA aplicada à conversa, quando houver. |
| `SLAPolicyID` | `*int64` | Identificador da política de SLA ativa na conversa, quando houver. |
| `SLAEvents` | `json.RawMessage` | Objeto JSON bruto com os eventos registrados de cumprimento ou violação de SLA. |
| `SnoozedUntil` | `Timestamp` | Data e hora até a qual a conversa permanece adiada (snoozed). |
| `AgentLastSeenAt` | `Timestamp` | Data e hora em que qualquer agente visualizou a conversa pela última vez. |
| `AssigneeLastSeenAt` | `Timestamp` | Data e hora em que o agente responsável pela conversa a visualizou pela última vez. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora em que o cliente visualizou a conversa pela última vez. |
| `FirstReplyCreatedAt` | `Timestamp` | Data e hora em que a primeira resposta de um agente foi enviada. |
| `LastMessageAt` | `Timestamp` | Data e hora em que a mensagem mais recente foi enviada. |
| `WaitingSince` | `Timestamp` | Data e hora desde quando o cliente aguarda uma resposta da equipe. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização nos dados da conversa. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada na conversa. |
| `Timestamp` | `Timestamp` | Campo legado com a data e hora da última atividade da conversa. |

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
conv, _, err := client.Conversations.Create(ctx, 1, chatwoot.ConversationCreate{
	SourceID:  "cliente-42",
	InboxID:   10,
	ContactID: 42,
	Status:    chatwoot.ConversationStatusOpen,
})
if err != nil {
	return err
}
_ = conv
```

### Conversations.DestroyCustomAttributes

Apaga permanentemente as chaves de atributos personalizados informadas de uma conversa. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Para remover chaves temporárias de contexto da conversa que não devem mais aparecer para o atendente após o fim de um fluxo.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/destroy_custom_attributes`

```go
func (s *ConversationsService) DestroyCustomAttributes(ctx context.Context, accountID, conversationID int64, keys []string) (map[string]any, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa da qual os atributos serão apagados. |
| `keys` | `[]string` | Sim | Lista com os nomes exatos das chaves de atributos personalizados que devem ser excluídas. |

**Retorno:** `(map[string]any, *Response, error)`. Devolve o mapa dos atributos personalizados que permaneceram na conversa, os metadados da resposta HTTP e um erro se falhar.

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
attrs, _, err := client.Conversations.DestroyCustomAttributes(ctx, 1, 42, []string{"token_temporario"})
if err != nil {
	return err
}
_ = attrs
```

### Conversations.Filter

Consulta uma página de conversas aplicando condições estruturadas de filtro e ordenação.

**Quando usar:** Quando os filtros simples de listagem não bastam e você precisa combinar operadores sobre status, prioridade ou atributos personalizados.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/filter`

```go
func (s *ConversationsService) Filter(ctx context.Context, accountID int64, req FilterRequest, opts ConversationFilterOptions) (Page[Conversation], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `req.Payload.AttributeKey` | `string` | Sim | Chave do atributo avaliado na condição (por exemplo, status). |
| `req.Payload.AttributeModel` | `*string` | Não | Modelo do atributo filtrado (por exemplo, standard ou custom). |
| `req.Payload.CustomAttributeType` | `*string` | Não | Tipo do valor quando o filtro usa um atributo personalizado. |
| `req.Payload.FilterOperator` | `string` | Sim | Operador de comparação da condição (por exemplo, equal_to ou contains). |
| `req.Payload.Values` | `[]any` | Sim | Lista de valores comparados com o atributo na condição. |
| `req.Payload.QueryOperator` | `string` | Não | Operador lógico que une esta condição à próxima: AND ou OR. |
| `req.Payload.Timezone` | `string` | Não | Fuso horário IANA opcional aplicado a filtros de data (o padrão é UTC). |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.SortBy` | `string` | Não | Ordem dos resultados filtrados (por exemplo, last_activity_at_desc). |

**Retorno:** `(Page[Conversation], *Response, error)`. Devolve uma página em Page[Conversation] com as conversas encontradas, os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de recursos retornados nesta página. |
| `Page` | `int` | Número desta página na listagem, começando em 1. |
| `TotalCount` | `int` | Quantidade total de registros que atendem à consulta segundo o servidor, quando disponível. |
| `HasMore` | `bool` | Indica se pode existir outra página de resultados depois desta. |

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
page, _, err := client.Conversations.Filter(ctx, 1, chatwoot.FilterRequest{
	Payload: []chatwoot.FilterCondition{
		{
			AttributeKey:   "status",
			FilterOperator: "equal_to",
			Values:         []any{"open"},
		},
	},
}, chatwoot.ConversationFilterOptions{Page: 1})
if err != nil {
	return err
}
_ = page
```

### Conversations.FilterAll

Percorre automaticamente todas as páginas de conversas que atendem às condições estruturadas de filtro.

**Quando usar:** Para iterar sobre todas as conversas que satisfazem uma consulta avançada sem controlar manualmente o avanço de páginas.

**Rota da API:** Iterador local de paginação que chama Conversations.Filter até o término da busca; não corresponde a um endpoint HTTP próprio.

```go
func (s *ConversationsService) FilterAll(ctx context.Context, accountID int64, req FilterRequest, opts ConversationFilterOptions) iter.Seq2[Conversation, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `req.Payload.AttributeKey` | `string` | Sim | Chave do atributo avaliado na condição (por exemplo, status). |
| `req.Payload.AttributeModel` | `*string` | Não | Modelo do atributo filtrado (por exemplo, standard ou custom). |
| `req.Payload.CustomAttributeType` | `*string` | Não | Tipo do valor quando o filtro usa um atributo personalizado. |
| `req.Payload.FilterOperator` | `string` | Sim | Operador de comparação da condição (por exemplo, equal_to ou contains). |
| `req.Payload.Values` | `[]any` | Sim | Lista de valores comparados com o atributo na condição. |
| `req.Payload.QueryOperator` | `string` | Não | Operador lógico que une esta condição à próxima: AND ou OR. |
| `req.Payload.Timezone` | `string` | Não | Fuso horário IANA opcional aplicado a filtros de data (o padrão é UTC). |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.SortBy` | `string` | Não | Ordem dos resultados filtrados (por exemplo, last_activity_at_desc). |

**Retorno:** `iter.Seq2[Conversation, error]`. Devolve um iterador Go (iter.Seq2[Conversation, error]) que entrega cada conversa encontrada ou o primeiro erro ocorrido.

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
req := chatwoot.FilterRequest{
	Payload: []chatwoot.FilterCondition{
		{
			AttributeKey:   "status",
			FilterOperator: "equal_to",
			Values:         []any{"open"},
		},
	},
}
for conv, err := range client.Conversations.FilterAll(ctx, 1, req, chatwoot.ConversationFilterOptions{}) {
	if err != nil {
		return err
	}
	_ = conv
}
```

### Conversations.Get

Busca os detalhes completos de uma conversa específica da conta, incluindo status, prioridade, etiquetas e metadados.

**Quando usar:** Para carregar o estado atual de uma conversa específica antes de tomar uma decisão em um bot ou responder a um webhook.

**Rota da API:** `GET /api/v1/accounts/{account_id}/conversations/{conversation_id}`

```go
func (s *ConversationsService) Get(ctx context.Context, accountID, conversationID int64) (Conversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa a consultar. |

**Retorno:** `(Conversation, *Response, error)`. Devolve a conversa em Conversation, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número sequencial de exibição da conversa usado nas rotas da API REST. |
| `UUID` | `string` | Identificador universal único (UUID) da conversa quando devolvido pelo servidor. |
| `AccountID` | `int64` | Identificador da conta à qual a conversa pertence. |
| `InboxID` | `int64` | Identificador da caixa de entrada em que a conversa foi recebida. |
| `Status` | `ConversationStatus` | Estado atual do ciclo de vida da conversa (como aberta, pendente, adiada ou resolvida). |
| `Priority` | `ConversationPriority` | Nível de urgência atribuído à conversa. |
| `UnreadCount` | `int` | Quantidade de mensagens ainda não lidas na conversa. |
| `CanReply` | `*bool` | Indica se um agente pode responder à conversa no momento atual (por exemplo, conforme janelas do canal). |
| `Muted` | `bool` | Indica se as notificações desta conversa estão silenciadas. |
| `Labels` | `[]string` | Lista com os nomes das etiquetas aplicadas à conversa. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados específicos do canal onde a conversa acontece. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para a conversa. |
| `Meta` | `*ConversationMeta` | Metadados estruturados com dados do cliente remetente, agente responsável e canal. |
| `Messages` | `[]Message` | Lista de mensagens recentes incluídas diretamente nas respostas de listagem ou detalhe. |
| `LastNonActivityMessage` | `*Message` | Última mensagem real trocada na conversa, ignorando avisos automáticos de atividade, quando embutida na resposta. |
| `AppliedSLA` | `json.RawMessage` | Objeto JSON bruto com detalhes da política de SLA aplicada à conversa, quando houver. |
| `SLAPolicyID` | `*int64` | Identificador da política de SLA ativa na conversa, quando houver. |
| `SLAEvents` | `json.RawMessage` | Objeto JSON bruto com os eventos registrados de cumprimento ou violação de SLA. |
| `SnoozedUntil` | `Timestamp` | Data e hora até a qual a conversa permanece adiada (snoozed). |
| `AgentLastSeenAt` | `Timestamp` | Data e hora em que qualquer agente visualizou a conversa pela última vez. |
| `AssigneeLastSeenAt` | `Timestamp` | Data e hora em que o agente responsável pela conversa a visualizou pela última vez. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora em que o cliente visualizou a conversa pela última vez. |
| `FirstReplyCreatedAt` | `Timestamp` | Data e hora em que a primeira resposta de um agente foi enviada. |
| `LastMessageAt` | `Timestamp` | Data e hora em que a mensagem mais recente foi enviada. |
| `WaitingSince` | `Timestamp` | Data e hora desde quando o cliente aguarda uma resposta da equipe. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização nos dados da conversa. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada na conversa. |
| `Timestamp` | `Timestamp` | Campo legado com a data e hora da última atividade da conversa. |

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
conv, _, err := client.Conversations.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = conv
```

### Conversations.List

Lista uma página de conversas da conta com filtros por responsável, status, caixa de entrada, time, etiquetas e busca.

**Quando usar:** Para construir uma fila paginada de atendimentos filtrada por status, caixa de entrada, time ou etiquetas.

**Rota da API:** `GET /api/v1/accounts/{account_id}/conversations`

```go
func (s *ConversationsService) List(ctx context.Context, accountID int64, opts ConversationListOptions) (Page[Conversation], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.AssigneeType` | `string` | Não | Filtra por atribuição: me, unassigned, assigned ou all. |
| `opts.Status` | `ConversationStatus` | Não | Filtra pelo estado da conversa: open, resolved, pending, snoozed ou all. |
| `opts.Query` | `string` | Não | Texto de busca livre para filtrar conversas. |
| `opts.InboxID` | `int64` | Não | Identificador numérico da caixa de entrada para restringir a listagem. |
| `opts.TeamID` | `int64` | Não | Identificador numérico do time para listar apenas conversas dele. |
| `opts.Labels` | `[]string` | Não | Lista de nomes de etiquetas que as conversas devem possuir. |
| `opts.SortBy` | `string` | Não | Ordem de listagem (por exemplo, last_activity_at_desc ou created_at_asc). |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |

**Retorno:** `(Page[Conversation], *Response, error)`. Devolve uma página em Page[Conversation] com as conversas e o total encontrado, os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de recursos retornados nesta página. |
| `Page` | `int` | Número desta página na listagem, começando em 1. |
| `TotalCount` | `int` | Quantidade total de registros que atendem à consulta segundo o servidor, quando disponível. |
| `HasMore` | `bool` | Indica se pode existir outra página de resultados depois desta. |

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
page, _, err := client.Conversations.List(ctx, 1, chatwoot.ConversationListOptions{
	Status: chatwoot.ConversationStatusOpen,
	Page:   1,
})
if err != nil {
	return err
}
_ = page
```

### Conversations.ListLabels

Lista os nomes das etiquetas aplicadas a uma conversa específica.

**Quando usar:** Para ler as etiquetas atuais de um atendimento antes de adicionar outra ou decidir um desvio em automações.

**Rota da API:** `GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels`

```go
func (s *ConversationsService) ListLabels(ctx context.Context, accountID, conversationID int64) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa consultada. |

**Retorno:** `([]string, *Response, error)`. Devolve a lista de etiquetas em []string, os metadados da resposta HTTP e um erro se a consulta falhar.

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
labels, _, err := client.Conversations.ListLabels(ctx, 1, 42)
if err != nil {
	return err
}
_ = labels
```

### Conversations.Meta

Retorna os contadores de conversas (minhas, atribuídas, sem responsável e total) conforme os filtros informados.

**Quando usar:** Para alimentar badges e contadores de fila em um painel de supervisão sem precisar baixar a lista inteira de conversas.

**Rota da API:** `GET /api/v1/accounts/{account_id}/conversations/meta`

```go
func (s *ConversationsService) Meta(ctx context.Context, accountID int64, opts ConversationListOptions) (ConversationCounts, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.AssigneeType` | `string` | Não | Campo presente na struct de opções, embora o endpoint /conversations/meta filtre apenas por status, busca, caixa de entrada, time e etiquetas. |
| `opts.Status` | `ConversationStatus` | Não | Estado das conversas contabilizadas: open, resolved, pending, snoozed ou all. |
| `opts.Query` | `string` | Não | Termo de busca livre aplicado aos contadores. |
| `opts.InboxID` | `int64` | Não | Identificador numérico da caixa de entrada para contar apenas conversas dela. |
| `opts.TeamID` | `int64` | Não | Identificador numérico do time para contar apenas conversas dele. |
| `opts.Labels` | `[]string` | Não | Lista de etiquetas usada para restringir a contagem de conversas. |
| `opts.SortBy` | `string` | Não | Campo presente na struct de opções; não altera a contagem retornada por /conversations/meta. |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |

**Retorno:** `(ConversationCounts, *Response, error)`. Devolve os contadores em ConversationCounts, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MineCount` | `int` | Quantidade de conversas atribuídas ao agente autenticado na requisição. |
| `AssignedCount` | `int` | Quantidade de conversas atualmente atribuídas a algum agente. |
| `UnassignedCount` | `int` | Quantidade de conversas ainda sem nenhum agente atribuído. |
| `AllCount` | `int` | Total geral de conversas que correspondem aos filtros consultados. |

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
counts, _, err := client.Conversations.Meta(ctx, 1, chatwoot.ConversationListOptions{
	Status: chatwoot.ConversationStatusOpen,
})
if err != nil {
	return err
}
_ = counts
```

### Conversations.ReportingEvents

Lista os eventos de relatório registrados para uma conversa, como tempo da primeira resposta e resolução.

**Quando usar:** Para auditar tempos de primeira resposta e resolução de um atendimento específico ao investigar violações de SLA.

**Rota da API:** `GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/reporting_events`

```go
func (s *ConversationsService) ReportingEvents(ctx context.Context, accountID, conversationID int64) ([]ReportingEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa cujos eventos de relatório serão consultados. |

**Retorno:** `([]ReportingEvent, *Response, error)`. Devolve a lista de eventos em []ReportingEvent, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o evento de relatório. |
| `Name` | `string` | Nome do evento medido, como "first_response" ou "conversation_resolved". |
| `Value` | `float64` | Valor numérico medido para o evento (normalmente em segundos). |
| `ValueInBusinessHours` | `float64` | Valor numérico medido considerando apenas o tempo dentro do horário comercial. |
| `AccountID` | `int64` | Número identificador da conta onde o evento ocorreu. |
| `InboxID` | `int64` | Número identificador da caixa de entrada onde o evento aconteceu. |
| `UserID` | `int64` | Número identificador do agente associado ao evento. |
| `ConversationID` | `int64` | Número identificador da conversa medida pelo evento. |
| `EventStartTime` | `Timestamp` | Data e hora em que o evento medido começou. |
| `EventEndTime` | `Timestamp` | Data e hora em que o evento medido terminou. |
| `CreatedAt` | `Timestamp` | Data e hora em que o registro do evento foi gravado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização do evento. |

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
events, _, err := client.Conversations.ReportingEvents(ctx, 1, 42)
if err != nil {
	return err
}
_ = events
```

### Conversations.SetCustomAttributes

Grava ou mescla atributos personalizados em uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para anexar dados de negócio à conversa, como número do pedido ou plano contratado, visíveis no painel do atendente.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/custom_attributes`

```go
func (s *ConversationsService) SetCustomAttributes(ctx context.Context, accountID, conversationID int64, in ConversationCustomAttributesRequest) (map[string]any, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa que receberá os atributos. |
| `in.CustomAttributes` | `map[string]any` | Sim | Mapa com as chaves e valores de atributos personalizados a gravar. |
| `in.Merge` | `*bool` | Não | Quando ligado (true), mescla as novas chaves com os atributos existentes; quando desligado (false), substitui todos os atributos atuais. |

**Retorno:** `(map[string]any, *Response, error)`. Devolve o mapa atualizado de atributos personalizados, os metadados da resposta HTTP e um erro se a gravação falhar.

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
merge := true
attrs, _, err := client.Conversations.SetCustomAttributes(ctx, 1, 42, chatwoot.ConversationCustomAttributesRequest{
	CustomAttributes: map[string]any{
		"pedido_id": "PED-1042",
	},
	Merge: &merge,
})
if err != nil {
	return err
}
_ = attrs
```

### Conversations.SetLabels

Substitui completamente as etiquetas aplicadas a uma conversa. Enviar uma lista vazia remove todas as etiquetas atuais. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para classificar uma conversa com o conjunto definitivo de etiquetas após a triagem ou o encerramento.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels`

```go
func (s *ConversationsService) SetLabels(ctx context.Context, accountID, conversationID int64, labels []string) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa que terá as etiquetas substituídas. |
| `labels` | `[]string` | Sim | Lista completa de nomes de etiquetas que permanecerão na conversa. |

**Retorno:** `([]string, *Response, error)`. Devolve a lista final de etiquetas em []string, os metadados da resposta HTTP e um erro se a gravação falhar.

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
labels, _, err := client.Conversations.SetLabels(ctx, 1, 42, []string{"financeiro", "urgente"})
if err != nil {
	return err
}
_ = labels
```

### Conversations.TogglePriority

Define ou remove o nível de prioridade de uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao escalar rapidamente um chamado crítico para prioridade alta ou urgente a partir de um alerta de monitoramento.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_priority`

```go
func (s *ConversationsService) TogglePriority(ctx context.Context, accountID, conversationID int64, priority ConversationPriority) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa que terá a prioridade alterada. |
| `priority` | `ConversationPriority` | Sim | Nível de prioridade desejado: none (sem prioridade), low, medium, high ou urgent. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a alteração falhar.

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
if _, err := client.Conversations.TogglePriority(ctx, 1, 42, chatwoot.PriorityHigh); err != nil {
	return err
}
```

### Conversations.ToggleStatus

Altera o status de uma conversa (por exemplo, para aberta, resolvida, pendente ou adiada). Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para encerrar, reabrir ou adiar uma conversa automaticamente ao concluir um fluxo de bot ou integração externa.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_status`

```go
func (s *ConversationsService) ToggleStatus(ctx context.Context, accountID, conversationID int64, in ConversationToggleStatusRequest) (ConversationToggleStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa que terá o status alterado. |
| `in.Status` | `ConversationStatus` | Sim | Novo status da conversa: open, resolved, pending ou snoozed. |
| `in.SnoozedUntil` | `*int64` | Não | Timestamp Unix em segundos até quando a conversa fica adiada quando o status for snoozed. |

**Retorno:** `(ConversationToggleStatusResponse, *Response, error)`. Devolve a confirmação e o novo status em ConversationToggleStatusResponse, os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Meta` | `json.RawMessage` | Objeto JSON bruto com metadados extras retornados pelo servidor. |
| `Payload` | `struct { 	// Success reports whether the status transition succeeded. 	Success bool `json:"success"` 	// CurrentStatus is the new conversation status. 	CurrentStatus ConversationStatus `json:"current_status"` 	// ConversationID is the updated conversation identifier. 	ConversationID int64 `json:"conversation_id"` 	// AccountID is the owning account identifier. 	AccountID int64 `json:"account_id"` }` | Bloco com o resultado da operação, trazendo confirmação de sucesso, estado atual e identificadores da conversa e da conta. |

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
res, _, err := client.Conversations.ToggleStatus(ctx, 1, 42, chatwoot.ConversationToggleStatusRequest{
	Status: chatwoot.ConversationStatusResolved,
})
if err != nil {
	return err
}
_ = res
```

### Conversations.ToggleTyping

Liga ou desliga o indicador de digitação em uma conversa. Quando IsPrivate é falso, o indicador aparece para o cliente no canal; quando verdadeiro, indica nota interna. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Enquanto um bot ou assistente de IA processa a resposta, para sinalizar ao cliente que alguém está digitando.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_typing_status`

```go
func (s *ConversationsService) ToggleTyping(ctx context.Context, accountID, conversationID int64, in ConversationToggleTypingRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa onde o indicador será alterado. |
| `in.TypingStatus` | `TypingStatus` | Sim | Estado do indicador de digitação: on para ativar ou off para desativar. |
| `in.IsPrivate` | `bool` | Não | Quando ligado (true), indica digitação de nota interna privada visível apenas para agentes. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a chamada falhar.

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
if _, err := client.Conversations.ToggleTyping(ctx, 1, 42, chatwoot.ConversationToggleTypingRequest{
	TypingStatus: chatwoot.TypingStatusOn,
}); err != nil {
	return err
}
```

### Conversations.Update

Atualiza a prioridade ou a política de SLA de uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para ajustar a prioridade ou vincular outra política de SLA diretamente nos metadados da conversa.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}`

```go
func (s *ConversationsService) Update(ctx context.Context, accountID, conversationID int64, in ConversationUpdate) (Conversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa que será atualizada. |
| `in.Priority` | `*ConversationPriority` | Não | Novo nível de prioridade da conversa: none, low, medium, high ou urgent. |
| `in.SLAPolicyID` | `*int64` | Não | Identificador numérico da política de SLA aplicada à conversa. |

**Retorno:** `(Conversation, *Response, error)`. Devolve a conversa atualizada em Conversation (quando retornada pelo servidor), os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número sequencial de exibição da conversa usado nas rotas da API REST. |
| `UUID` | `string` | Identificador universal único (UUID) da conversa quando devolvido pelo servidor. |
| `AccountID` | `int64` | Identificador da conta à qual a conversa pertence. |
| `InboxID` | `int64` | Identificador da caixa de entrada em que a conversa foi recebida. |
| `Status` | `ConversationStatus` | Estado atual do ciclo de vida da conversa (como aberta, pendente, adiada ou resolvida). |
| `Priority` | `ConversationPriority` | Nível de urgência atribuído à conversa. |
| `UnreadCount` | `int` | Quantidade de mensagens ainda não lidas na conversa. |
| `CanReply` | `*bool` | Indica se um agente pode responder à conversa no momento atual (por exemplo, conforme janelas do canal). |
| `Muted` | `bool` | Indica se as notificações desta conversa estão silenciadas. |
| `Labels` | `[]string` | Lista com os nomes das etiquetas aplicadas à conversa. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados específicos do canal onde a conversa acontece. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para a conversa. |
| `Meta` | `*ConversationMeta` | Metadados estruturados com dados do cliente remetente, agente responsável e canal. |
| `Messages` | `[]Message` | Lista de mensagens recentes incluídas diretamente nas respostas de listagem ou detalhe. |
| `LastNonActivityMessage` | `*Message` | Última mensagem real trocada na conversa, ignorando avisos automáticos de atividade, quando embutida na resposta. |
| `AppliedSLA` | `json.RawMessage` | Objeto JSON bruto com detalhes da política de SLA aplicada à conversa, quando houver. |
| `SLAPolicyID` | `*int64` | Identificador da política de SLA ativa na conversa, quando houver. |
| `SLAEvents` | `json.RawMessage` | Objeto JSON bruto com os eventos registrados de cumprimento ou violação de SLA. |
| `SnoozedUntil` | `Timestamp` | Data e hora até a qual a conversa permanece adiada (snoozed). |
| `AgentLastSeenAt` | `Timestamp` | Data e hora em que qualquer agente visualizou a conversa pela última vez. |
| `AssigneeLastSeenAt` | `Timestamp` | Data e hora em que o agente responsável pela conversa a visualizou pela última vez. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora em que o cliente visualizou a conversa pela última vez. |
| `FirstReplyCreatedAt` | `Timestamp` | Data e hora em que a primeira resposta de um agente foi enviada. |
| `LastMessageAt` | `Timestamp` | Data e hora em que a mensagem mais recente foi enviada. |
| `WaitingSince` | `Timestamp` | Data e hora desde quando o cliente aguarda uma resposta da equipe. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização nos dados da conversa. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada na conversa. |
| `Timestamp` | `Timestamp` | Campo legado com a data e hora da última atividade da conversa. |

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
priority := chatwoot.PriorityMedium
conv, _, err := client.Conversations.Update(ctx, 1, 42, chatwoot.ConversationUpdate{
	Priority: &priority,
})
if err != nil {
	return err
}
_ = conv
```

### Conversations.UpdateLastSeen

Marca a conversa como visualizada pelo agente autenticado, atualizando o horário de última leitura. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Em clientes customizados de atendimento, para zerar o contador de não lidas assim que o agente abre a conversa.

**Rota da API:** `POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/update_last_seen`

```go
func (s *ConversationsService) UpdateLastSeen(ctx context.Context, accountID, conversationID int64) (Conversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `conversationID` | `int64` | Sim | Identificador numérico positivo da conversa marcada como lida. |

**Retorno:** `(Conversation, *Response, error)`. Devolve a conversa atualizada em Conversation (quando retornada pelo servidor), os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número sequencial de exibição da conversa usado nas rotas da API REST. |
| `UUID` | `string` | Identificador universal único (UUID) da conversa quando devolvido pelo servidor. |
| `AccountID` | `int64` | Identificador da conta à qual a conversa pertence. |
| `InboxID` | `int64` | Identificador da caixa de entrada em que a conversa foi recebida. |
| `Status` | `ConversationStatus` | Estado atual do ciclo de vida da conversa (como aberta, pendente, adiada ou resolvida). |
| `Priority` | `ConversationPriority` | Nível de urgência atribuído à conversa. |
| `UnreadCount` | `int` | Quantidade de mensagens ainda não lidas na conversa. |
| `CanReply` | `*bool` | Indica se um agente pode responder à conversa no momento atual (por exemplo, conforme janelas do canal). |
| `Muted` | `bool` | Indica se as notificações desta conversa estão silenciadas. |
| `Labels` | `[]string` | Lista com os nomes das etiquetas aplicadas à conversa. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados específicos do canal onde a conversa acontece. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para a conversa. |
| `Meta` | `*ConversationMeta` | Metadados estruturados com dados do cliente remetente, agente responsável e canal. |
| `Messages` | `[]Message` | Lista de mensagens recentes incluídas diretamente nas respostas de listagem ou detalhe. |
| `LastNonActivityMessage` | `*Message` | Última mensagem real trocada na conversa, ignorando avisos automáticos de atividade, quando embutida na resposta. |
| `AppliedSLA` | `json.RawMessage` | Objeto JSON bruto com detalhes da política de SLA aplicada à conversa, quando houver. |
| `SLAPolicyID` | `*int64` | Identificador da política de SLA ativa na conversa, quando houver. |
| `SLAEvents` | `json.RawMessage` | Objeto JSON bruto com os eventos registrados de cumprimento ou violação de SLA. |
| `SnoozedUntil` | `Timestamp` | Data e hora até a qual a conversa permanece adiada (snoozed). |
| `AgentLastSeenAt` | `Timestamp` | Data e hora em que qualquer agente visualizou a conversa pela última vez. |
| `AssigneeLastSeenAt` | `Timestamp` | Data e hora em que o agente responsável pela conversa a visualizou pela última vez. |
| `ContactLastSeenAt` | `Timestamp` | Data e hora em que o cliente visualizou a conversa pela última vez. |
| `FirstReplyCreatedAt` | `Timestamp` | Data e hora em que a primeira resposta de um agente foi enviada. |
| `LastMessageAt` | `Timestamp` | Data e hora em que a mensagem mais recente foi enviada. |
| `WaitingSince` | `Timestamp` | Data e hora desde quando o cliente aguarda uma resposta da equipe. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conversa foi aberta. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização nos dados da conversa. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada na conversa. |
| `Timestamp` | `Timestamp` | Campo legado com a data e hora da última atividade da conversa. |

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
conv, _, err := client.Conversations.UpdateLastSeen(ctx, 1, 42)
if err != nil {
	return err
}
_ = conv
```

