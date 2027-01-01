# Contacts (Chatwoot SDK para Go)

Gerencia contatos, busca, mesclagem, etiquetas, notas, caixas de entrada e conversas vinculadas.

### Contacts.All

Percorre automaticamente todas as páginas de contatos da conta sem precisar controlar o número da página manualmente.

**Quando usar:** Em cargas iniciais de CRM ou sincronizações noturnas que precisam ler toda a base de contatos sem gerenciar páginas manualmente.

**Rota da API:** Iterador local de paginação que chama Contacts.List até o fim da coleção; não corresponde a um endpoint HTTP próprio.

```go
func (s *ContactsService) All(ctx context.Context, accountID int64, opts ContactListOptions) iter.Seq2[Contact, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.Sort` | `string` | Não | Campo de ordenação dos contatos (por exemplo, name ou -last_activity_at para mais recentes primeiro). |

**Retorno:** `iter.Seq2[Contact, error]`. Devolve um iterador Go (iter.Seq2[Contact, error]) que entrega cada contato ou o primeiro erro encontrado.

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
for contact, err := range client.Contacts.All(ctx, 1, chatwoot.ContactListOptions{Sort: "name"}) {
	if err != nil {
		return err
	}
	_ = contact
}
```

### Contacts.ContactableInboxes

Lista as caixas de entrada pelas quais é possível iniciar contato ou enviar mensagens para um contato específico.

**Quando usar:** Antes de abrir uma conversa proativa, para descobrir em quais canais o contato já possui identificador válido para receber mensagens.

**Rota da API:** `GET /api/v1/accounts/{account_id}/contacts/{id}/contactable_inboxes`

```go
func (s *ContactsService) ContactableInboxes(ctx context.Context, accountID, contactID int64) ([]ContactInbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato consultado. |

**Retorno:** `([]ContactInbox, *Response, error)`. Devolve a lista de vínculos em []ContactInbox, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SourceID` | `string` | Identificador do contato específico daquele canal (por exemplo, número de telefone ou código do widget). |
| `Inbox` | `*Inbox` | Dados da caixa de entrada ligada a este vínculo. |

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
inboxes, _, err := client.Contacts.ContactableInboxes(ctx, 1, 42)
if err != nil {
	return err
}
_ = inboxes
```

### Contacts.Conversations

Lista todas as conversas pertencentes a um contato específico na conta.

**Quando usar:** Para mostrar o histórico de atendimentos de um cliente dentro de um ERP ou tela lateral de suporte.

**Rota da API:** `GET /api/v1/accounts/{account_id}/contacts/{id}/conversations`

```go
func (s *ContactsService) Conversations(ctx context.Context, accountID, contactID int64) ([]Conversation, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato cujas conversas serão listadas. |

**Retorno:** `([]Conversation, *Response, error)`. Devolve a lista de conversas em []Conversation, os metadados da resposta HTTP e um erro se a consulta falhar.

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
conversations, _, err := client.Contacts.Conversations(ctx, 1, 42)
if err != nil {
	return err
}
_ = conversations
```

### Contacts.Create

Cadastra um novo contato na conta vinculado a uma caixa de entrada. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Quando um novo cliente se cadastra na sua aplicação e você quer registrá-lo antecipadamente no Chatwoot com os dados do CRM.

**Rota da API:** `POST /api/v1/accounts/{account_id}/contacts`

```go
func (s *ContactsService) Create(ctx context.Context, accountID int64, in ContactCreate) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.InboxID` | `int64` | Sim | Identificador numérico obrigatório da caixa de entrada à qual o contato será associado. |
| `in.Name` | `*string` | Não | Nome de exibição do contato. |
| `in.Email` | `*string` | Não | Endereço de e-mail do contato. |
| `in.PhoneNumber` | `*string` | Não | Número de telefone do contato no formato internacional E.164 (por exemplo, +15550100). |
| `in.Identifier` | `*string` | Não | Identificador externo único do contato no seu sistema (por exemplo, ID do cliente no ERP). |
| `in.Avatar` | `*string` | Não | Conteúdo ou caminho do avatar associado ao contato. |
| `in.AvatarURL` | `*string` | Não | URL pública da imagem usada como foto do contato. |
| `in.Blocked` | `*bool` | Não | Quando ligado (true), já cria o contato marcado como bloqueado na conta. |
| `in.AdditionalAttributes` | `map[string]any` | Não | Mapa com dados extras do canal ou do perfil do contato (como cidade e país). |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa com valores de atributos personalizados definidos na conta. |

**Retorno:** `(Contact, *Response, error)`. Devolve o contato criado em Contact, os metadados da resposta HTTP e um erro se o cadastro falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o contato no Chatwoot. |
| `Name` | `string` | Nome completo do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato no formato internacional E.164 (por exemplo, com código do país). |
| `Identifier` | `string` | Identificador externo opcional (como o ID do cliente no seu sistema) para evitar duplicidade. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado para enviar ou receber interações. |
| `AvailabilityStatus` | `string` | Situação atual de presença online do contato. |
| `Type` | `string` | Tipo de recurso informado nos metadados de listagem de mensagens (por exemplo, "contact"). |
| `AdditionalAttributes` | `*ContactAdditionalAttributes` | Dados complementares estruturados de canal e geolocalização coletados do contato. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para o contato. |
| `ContactInboxes` | `[]ContactInbox` | Lista de vínculos entre este contato e as caixas de entrada onde ele já interagiu. |
| `CreatedAt` | `Timestamp` | Data e hora em que o registro do contato foi criado. |
| `LastActivityAt` | `Timestamp` | Data e hora da última interação registrada do contato. |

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
name := "Ana Souza"
email := "ana@example.com"
phone := "+15550100"
contact, _, err := client.Contacts.Create(ctx, 1, chatwoot.ContactCreate{
	InboxID:     10,
	Name:        &name,
	Email:       &email,
	PhoneNumber: &phone,
})
if err != nil {
	return err
}
_ = contact
```

### Contacts.CreateInbox

Vincula um contato existente a uma caixa de entrada para que ele possa conversar por aquele canal. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao associar um cliente já cadastrado a um novo canal, como WhatsApp ou API, fornecendo o identificador dele naquele canal.

**Rota da API:** `POST /api/v1/accounts/{account_id}/contacts/{id}/contact_inboxes`

```go
func (s *ContactsService) CreateInbox(ctx context.Context, accountID, contactID int64, in ContactCreateInboxRequest) (ContactInbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato que será vinculado à caixa de entrada. |
| `in.InboxID` | `int64` | Sim | Identificador numérico da caixa de entrada de destino. |
| `in.SourceID` | `string` | Não | Identificador opcional do contato dentro do canal específico (por exemplo, número ou source_id do widget). |

**Retorno:** `(ContactInbox, *Response, error)`. Devolve o vínculo criado em ContactInbox, os metadados da resposta HTTP e um erro se a associação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SourceID` | `string` | Identificador do contato específico daquele canal (por exemplo, número de telefone ou código do widget). |
| `Inbox` | `*Inbox` | Dados da caixa de entrada ligada a este vínculo. |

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
link, _, err := client.Contacts.CreateInbox(ctx, 1, 42, chatwoot.ContactCreateInboxRequest{
	InboxID:  10,
	SourceID: "cliente-42",
})
if err != nil {
	return err
}
_ = link
```

### Contacts.Delete

Remove permanentemente um contato da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Para atender uma solicitação de exclusão de dados pessoais (LGPD) ou remover cadastros de teste da conta.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/contacts/{id}`

```go
func (s *ContactsService) Delete(ctx context.Context, accountID, contactID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato que será excluído permanentemente. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a exclusão falhar.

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
if _, err := client.Contacts.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### Contacts.Export

Coloca na fila do Chatwoot uma exportação assíncrona de contatos em CSV, com filtros e colunas opcionais. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Quando um fluxo automatizado precisa gerar um arquivo CSV filtrado de contatos no servidor sem baixar página por página pela API.

**Rota da API:** `POST /api/v1/accounts/{account_id}/contacts/export`

```go
func (s *ContactsService) Export(ctx context.Context, accountID int64, in ContactExportRequest) (DataExport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.ColumnNames` | `[]string` | Não | Lista opcional de nomes de colunas que devem aparecer no arquivo CSV exportado. |
| `in.Label` | `string` | Não | Nome de etiqueta opcional para exportar apenas contatos marcados com ela. |
| `in.Payload.AttributeKey` | `string` | Sim | Chave do atributo avaliado no filtro avançado de exportação (por exemplo, email). |
| `in.Payload.AttributeModel` | `*string` | Não | Modelo do atributo filtrado (por exemplo, standard ou custom). |
| `in.Payload.CustomAttributeType` | `*string` | Não | Tipo de valor do atributo personalizado quando o filtro usa um campo customizado. |
| `in.Payload.FilterOperator` | `string` | Sim | Operador de comparação aplicado na condição do filtro (por exemplo, equal_to ou contains). |
| `in.Payload.Values` | `[]any` | Sim | Lista de valores comparados com o atributo na condição do filtro. |
| `in.Payload.QueryOperator` | `string` | Não | Operador lógico que combina esta condição com a próxima: AND ou OR. |
| `in.Payload.Timezone` | `string` | Não | Fuso horário IANA opcional usado em filtros de data (o padrão é UTC). |
| `in.DataType` | `string` | Não | Tipo de dado exportado (por exemplo, contacts). |
| `in.ScopeName` | `string` | Não | Nome opcional de escopo aplicado à exportação. |

**Retorno:** `(DataExport, *Response, error)`. Devolve o registro da exportação em DataExport, os metadados da resposta HTTP e um erro se o enfileiramento falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o trabalho de exportação. |
| `Name` | `string` | Nome opcional exibido para identificar a tarefa de exportação. |
| `Status` | `string` | Situação atual da tarefa de exportação (por exemplo, "queued", "completed" ou "failed"). |
| `DataType` | `string` | Identifica qual conjunto de dados foi exportado ("contacts" ou "conversations"). |
| `ExportType` | `string` | Identifica o tipo de recurso exportado quando informado pelo servidor. |
| `FileFormat` | `string` | Formato do arquivo final gerado pela exportação ("csv" ou "zip"). |
| `FileURL` | `string` | Endereço web (URL) para baixar o arquivo gerado, quando presente. |
| `Downloadable` | `bool` | Indica se o arquivo gerado já está pronto para download. |
| `CanRetry` | `bool` | Indica se uma exportação com falha ou travada pode ser tentada novamente. |
| `CanRerun` | `bool` | Indica se o endpoint legado de reexecução está disponível para esta exportação. |
| `Stalled` | `bool` | Indica se o trabalho de exportação ficou parado sem avançar. |
| `ProcessedRecords` | `int` | Quantidade de registros já processados até o momento. |
| `TotalRecords` | `int` | Quantidade total de registros prevista para ser exportada. |
| `ErrorMessage` | `string` | Mensagem explicando o motivo da falha quando o processamento não foi concluído. |
| `InitiatedBy` | `*DataExportInitiatedBy` | Dados do usuário que solicitou a geração da exportação. |
| `ExportOptions` | `json.RawMessage` | Objeto JSON bruto com as opções e filtros aplicados na geração da exportação. |
| `StartedAt` | `Timestamp` | Data e hora em que o processamento da exportação começou. |
| `CompletedAt` | `Timestamp` | Data e hora em que o processamento da exportação foi concluído. |
| `ExpiresAt` | `Timestamp` | Data e hora em que o link e o arquivo de download deixam de ficar disponíveis. |
| `ArtifactsExpiredAt` | `Timestamp` | Data e hora em que os arquivos expirados da exportação foram removidos do servidor. |
| `CreatedAt` | `Timestamp` | Data e hora em que o pedido de exportação foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização de progresso ou estado da exportação. |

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
job, _, err := client.Contacts.Export(ctx, 1, chatwoot.ContactExportRequest{
	ColumnNames: []string{"name", "email", "phone_number"},
	Label:       "vip",
})
if err != nil {
	return err
}
_ = job
```

### Contacts.Filter

Busca uma página de contatos usando condições estruturadas de filtro, como atributos padrão, campos personalizados e operadores lógicos.

**Quando usar:** Para consultar uma página de contatos que combinam múltiplos atributos, como país, etiqueta ou campos personalizados do plano.

**Rota da API:** `POST /api/v1/accounts/{account_id}/contacts/filter`

```go
func (s *ContactsService) Filter(ctx context.Context, accountID int64, req FilterRequest, opts PageOptions) (Page[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `req.Payload.AttributeKey` | `string` | Sim | Chave do atributo avaliado na condição (por exemplo, email). |
| `req.Payload.AttributeModel` | `*string` | Não | Modelo do atributo filtrado (por exemplo, standard ou custom). |
| `req.Payload.CustomAttributeType` | `*string` | Não | Tipo do atributo personalizado quando o filtro usa um campo customizado. |
| `req.Payload.FilterOperator` | `string` | Sim | Operador de comparação da condição (por exemplo, equal_to ou contains). |
| `req.Payload.Values` | `[]any` | Sim | Lista de valores usados na comparação da condição. |
| `req.Payload.QueryOperator` | `string` | Não | Operador lógico que combina esta condição com a próxima: AND ou OR. |
| `req.Payload.Timezone` | `string` | Não | Fuso horário IANA opcional para filtros baseados em data (o padrão é UTC). |
| `opts.Page` | `int` | Não | Número da página desejada, começando em 1. Valores menores ou iguais a zero pedem a página 1. |

**Retorno:** `(Page[Contact], *Response, error)`. Devolve uma página em Page[Contact] com os contatos encontrados, os metadados da resposta HTTP e um erro se falhar.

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
page, _, err := client.Contacts.Filter(ctx, 1, chatwoot.FilterRequest{
	Payload: []chatwoot.FilterCondition{
		{
			AttributeKey:   "email",
			FilterOperator: "contains",
			Values:         []any{"@example.com"},
		},
	},
}, chatwoot.PageOptions{Page: 1})
if err != nil {
	return err
}
_ = page
```

### Contacts.FilterAll

Percorre automaticamente todas as páginas de contatos que atendem às condições estruturadas de filtro.

**Quando usar:** Ao processar em lote todos os contatos de um segmento complexo, percorrendo todas as páginas retornadas pelo filtro.

**Rota da API:** Iterador local de paginação que chama Contacts.Filter até esgotar os resultados; não corresponde a um endpoint HTTP próprio.

```go
func (s *ContactsService) FilterAll(ctx context.Context, accountID int64, req FilterRequest, opts PageOptions) iter.Seq2[Contact, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `req.Payload.AttributeKey` | `string` | Sim | Chave do atributo avaliado na condição (por exemplo, email). |
| `req.Payload.AttributeModel` | `*string` | Não | Modelo do atributo filtrado (por exemplo, standard ou custom). |
| `req.Payload.CustomAttributeType` | `*string` | Não | Tipo do atributo personalizado quando o filtro usa um campo customizado. |
| `req.Payload.FilterOperator` | `string` | Sim | Operador de comparação da condição (por exemplo, equal_to ou contains). |
| `req.Payload.Values` | `[]any` | Sim | Lista de valores usados na comparação da condição. |
| `req.Payload.QueryOperator` | `string` | Não | Operador lógico que combina esta condição com a próxima: AND ou OR. |
| `req.Payload.Timezone` | `string` | Não | Fuso horário IANA opcional para filtros baseados em data (o padrão é UTC). |
| `opts.Page` | `int` | Não | Número da página desejada, começando em 1. Valores menores ou iguais a zero pedem a página 1. |

**Retorno:** `iter.Seq2[Contact, error]`. Devolve um iterador Go (iter.Seq2[Contact, error]) que entrega cada contato encontrado ou o primeiro erro ocorrido.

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
			AttributeKey:   "email",
			FilterOperator: "contains",
			Values:         []any{"@example.com"},
		},
	},
}
for contact, err := range client.Contacts.FilterAll(ctx, 1, req, chatwoot.PageOptions{}) {
	if err != nil {
		return err
	}
	_ = contact
}
```

### Contacts.Get

Busca os dados completos de um único contato da conta pelo identificador numérico.

**Quando usar:** Depois de receber um webhook com o ID do contato, para obter e-mail, telefone e atributos personalizados atualizados.

**Rota da API:** `GET /api/v1/accounts/{account_id}/contacts/{id}`

```go
func (s *ContactsService) Get(ctx context.Context, accountID, contactID int64) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato a consultar. |

**Retorno:** `(Contact, *Response, error)`. Devolve o contato em Contact, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o contato no Chatwoot. |
| `Name` | `string` | Nome completo do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato no formato internacional E.164 (por exemplo, com código do país). |
| `Identifier` | `string` | Identificador externo opcional (como o ID do cliente no seu sistema) para evitar duplicidade. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado para enviar ou receber interações. |
| `AvailabilityStatus` | `string` | Situação atual de presença online do contato. |
| `Type` | `string` | Tipo de recurso informado nos metadados de listagem de mensagens (por exemplo, "contact"). |
| `AdditionalAttributes` | `*ContactAdditionalAttributes` | Dados complementares estruturados de canal e geolocalização coletados do contato. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para o contato. |
| `ContactInboxes` | `[]ContactInbox` | Lista de vínculos entre este contato e as caixas de entrada onde ele já interagiu. |
| `CreatedAt` | `Timestamp` | Data e hora em que o registro do contato foi criado. |
| `LastActivityAt` | `Timestamp` | Data e hora da última interação registrada do contato. |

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
contact, _, err := client.Contacts.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = contact
```

### Contacts.List

Lista uma página de contatos da conta, com opção de ordenação.

**Quando usar:** Para popular uma tabela paginada de clientes na sua interface com controle explícito de página e ordenação.

**Rota da API:** `GET /api/v1/accounts/{account_id}/contacts`

```go
func (s *ContactsService) List(ctx context.Context, accountID int64, opts ContactListOptions) (Page[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.Sort` | `string` | Não | Campo de ordenação dos resultados (por exemplo, name ou -last_activity_at). |

**Retorno:** `(Page[Contact], *Response, error)`. Devolve uma página em Page[Contact] com os contatos e o total encontrado, os metadados da resposta HTTP e um erro se falhar.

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
page, _, err := client.Contacts.List(ctx, 1, chatwoot.ContactListOptions{
	Page: 1,
	Sort: "name",
})
if err != nil {
	return err
}
_ = page
```

### Contacts.ListLabels

Lista os nomes das etiquetas aplicadas a um contato específico.

**Quando usar:** Para verificar quais etiquetas já estão marcadas no cliente antes de acrescentar ou remover uma nova classificação.

**Rota da API:** `GET /api/v1/accounts/{account_id}/contacts/{id}/labels`

```go
func (s *ContactsService) ListLabels(ctx context.Context, accountID, contactID int64) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato consultado. |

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
labels, _, err := client.Contacts.ListLabels(ctx, 1, 42)
if err != nil {
	return err
}
_ = labels
```

### Contacts.Merge

Une um contato duplicado dentro de um contato principal, transferindo os dados e removendo o contato duplicado permanentemente. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Em rotinas de higienização de base que detectam dois cadastros da mesma pessoa e consolidam tudo no registro principal.

**Rota da API:** `POST /api/v1/accounts/{account_id}/actions/contact_merge`

```go
func (s *ContactsService) Merge(ctx context.Context, accountID int64, in ContactMergeRequest) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.BaseContactID` | `int64` | Sim | Identificador numérico do contato principal que permanece ativo e recebe os dados mesclados. |
| `in.MergeContactID` | `int64` | Sim | Identificador numérico do contato duplicado que será absorvido e excluído permanentemente. |

**Retorno:** `(Contact, *Response, error)`. Devolve o contato principal resultante em Contact, os metadados da resposta HTTP e um erro se a fusão falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o contato no Chatwoot. |
| `Name` | `string` | Nome completo do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato no formato internacional E.164 (por exemplo, com código do país). |
| `Identifier` | `string` | Identificador externo opcional (como o ID do cliente no seu sistema) para evitar duplicidade. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado para enviar ou receber interações. |
| `AvailabilityStatus` | `string` | Situação atual de presença online do contato. |
| `Type` | `string` | Tipo de recurso informado nos metadados de listagem de mensagens (por exemplo, "contact"). |
| `AdditionalAttributes` | `*ContactAdditionalAttributes` | Dados complementares estruturados de canal e geolocalização coletados do contato. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para o contato. |
| `ContactInboxes` | `[]ContactInbox` | Lista de vínculos entre este contato e as caixas de entrada onde ele já interagiu. |
| `CreatedAt` | `Timestamp` | Data e hora em que o registro do contato foi criado. |
| `LastActivityAt` | `Timestamp` | Data e hora da última interação registrada do contato. |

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
merged, _, err := client.Contacts.Merge(ctx, 1, chatwoot.ContactMergeRequest{
	BaseContactID:  42,
	MergeContactID: 99,
})
if err != nil {
	return err
}
_ = merged
```

### Contacts.RerunExport

Coloca novamente na fila uma exportação de contatos executada anteriormente. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para disparar novamente uma exportação anterior de contatos com os mesmos parâmetros sem remontar o filtro.

**Rota da API:** `POST /api/v1/accounts/{account_id}/data_exports/{id}/rerun`

```go
func (s *ContactsService) RerunExport(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `exportID` | `int64` | Sim | Identificador numérico positivo da exportação anterior que será reexecutada. |

**Retorno:** `(DataExport, *Response, error)`. Devolve o status da nova execução em DataExport, os metadados da resposta HTTP e um erro se o reenfileiramento falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o trabalho de exportação. |
| `Name` | `string` | Nome opcional exibido para identificar a tarefa de exportação. |
| `Status` | `string` | Situação atual da tarefa de exportação (por exemplo, "queued", "completed" ou "failed"). |
| `DataType` | `string` | Identifica qual conjunto de dados foi exportado ("contacts" ou "conversations"). |
| `ExportType` | `string` | Identifica o tipo de recurso exportado quando informado pelo servidor. |
| `FileFormat` | `string` | Formato do arquivo final gerado pela exportação ("csv" ou "zip"). |
| `FileURL` | `string` | Endereço web (URL) para baixar o arquivo gerado, quando presente. |
| `Downloadable` | `bool` | Indica se o arquivo gerado já está pronto para download. |
| `CanRetry` | `bool` | Indica se uma exportação com falha ou travada pode ser tentada novamente. |
| `CanRerun` | `bool` | Indica se o endpoint legado de reexecução está disponível para esta exportação. |
| `Stalled` | `bool` | Indica se o trabalho de exportação ficou parado sem avançar. |
| `ProcessedRecords` | `int` | Quantidade de registros já processados até o momento. |
| `TotalRecords` | `int` | Quantidade total de registros prevista para ser exportada. |
| `ErrorMessage` | `string` | Mensagem explicando o motivo da falha quando o processamento não foi concluído. |
| `InitiatedBy` | `*DataExportInitiatedBy` | Dados do usuário que solicitou a geração da exportação. |
| `ExportOptions` | `json.RawMessage` | Objeto JSON bruto com as opções e filtros aplicados na geração da exportação. |
| `StartedAt` | `Timestamp` | Data e hora em que o processamento da exportação começou. |
| `CompletedAt` | `Timestamp` | Data e hora em que o processamento da exportação foi concluído. |
| `ExpiresAt` | `Timestamp` | Data e hora em que o link e o arquivo de download deixam de ficar disponíveis. |
| `ArtifactsExpiredAt` | `Timestamp` | Data e hora em que os arquivos expirados da exportação foram removidos do servidor. |
| `CreatedAt` | `Timestamp` | Data e hora em que o pedido de exportação foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização de progresso ou estado da exportação. |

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
job, _, err := client.Contacts.RerunExport(ctx, 1, 7)
if err != nil {
	return err
}
_ = job
```

### Contacts.Search

Pesquisa contatos da conta por texto livre, comparando com nome, e-mail, telefone e identificador externo.

**Quando usar:** Para localizar rapidamente um cliente a partir de um termo digitado pelo atendente, como e-mail, telefone ou parte do nome.

**Rota da API:** `GET /api/v1/accounts/{account_id}/contacts/search`

```go
func (s *ContactsService) Search(ctx context.Context, accountID int64, opts ContactSearchOptions) (Page[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Query` | `string` | Não | Texto obrigatório pesquisado em nome, e-mail, telefone e identificador do contato. |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.Sort` | `string` | Não | Campo de ordenação dos contatos retornados na busca. |
| `opts.IncludeContactInboxes` | `bool` | Não | Quando ligado (true), inclui na resposta as caixas de entrada vinculadas a cada contato encontrado. |

**Retorno:** `(Page[Contact], *Response, error)`. Devolve uma página em Page[Contact] com os contatos encontrados, os metadados da resposta HTTP e um erro se a busca falhar.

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
page, _, err := client.Contacts.Search(ctx, 1, chatwoot.ContactSearchOptions{
	Query: "ana@example.com",
	Page:  1,
})
if err != nil {
	return err
}
_ = page
```

### Contacts.SetLabels

Substitui completamente a lista de etiquetas atribuídas a um contato. Enviar uma lista vazia remove todas as etiquetas atuais. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Para sincronizar o conjunto exato de tags do CRM no contato, substituindo qualquer marcação anterior.

**Rota da API:** `POST /api/v1/accounts/{account_id}/contacts/{id}/labels`

```go
func (s *ContactsService) SetLabels(ctx context.Context, accountID, contactID int64, labels []string) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato que terá as etiquetas substituídas. |
| `labels` | `[]string` | Sim | Lista completa de nomes de etiquetas que permanecerão aplicadas ao contato. |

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
labels, _, err := client.Contacts.SetLabels(ctx, 1, 42, []string{"vip", "ativo"})
if err != nil {
	return err
}
_ = labels
```

### Contacts.Update

Atualiza os dados cadastrais, status de bloqueio ou atributos personalizados de um contato. Aceita tanto HTTP 200 com o contato atualizado quanto HTTP 204 sem corpo. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Quando dados do cliente mudam no sistema principal ou você precisa bloquear um contato abusivo mantendo o histórico.

**Rota da API:** `PUT /api/v1/accounts/{account_id}/contacts/{id}`

```go
func (s *ContactsService) Update(ctx context.Context, accountID, contactID int64, in ContactUpdate) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `contactID` | `int64` | Sim | Identificador numérico positivo do contato que será alterado. |
| `in.Name` | `*string` | Não | Novo nome de exibição do contato. |
| `in.Email` | `*string` | Não | Novo endereço de e-mail do contato. |
| `in.PhoneNumber` | `*string` | Não | Novo número de telefone do contato no formato internacional E.164. |
| `in.Identifier` | `*string` | Não | Novo identificador externo único do contato. |
| `in.Avatar` | `*string` | Não | Novo conteúdo ou caminho de avatar do contato. |
| `in.AvatarURL` | `*string` | Não | Nova URL pública da foto do contato. |
| `in.Blocked` | `*bool` | Não | Quando ligado (true), bloqueia o contato; quando desligado (false), desbloqueia. |
| `in.AdditionalAttributes` | `map[string]any` | Não | Mapa atualizado com metadados extras de canal ou localização do contato. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa atualizado com valores de atributos personalizados do contato. |

**Retorno:** `(Contact, *Response, error)`. Devolve o contato atualizado em Contact (quando retornado pelo servidor), os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o contato no Chatwoot. |
| `Name` | `string` | Nome completo do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato no formato internacional E.164 (por exemplo, com código do país). |
| `Identifier` | `string` | Identificador externo opcional (como o ID do cliente no seu sistema) para evitar duplicidade. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado para enviar ou receber interações. |
| `AvailabilityStatus` | `string` | Situação atual de presença online do contato. |
| `Type` | `string` | Tipo de recurso informado nos metadados de listagem de mensagens (por exemplo, "contact"). |
| `AdditionalAttributes` | `*ContactAdditionalAttributes` | Dados complementares estruturados de canal e geolocalização coletados do contato. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados definidos pela empresa para o contato. |
| `ContactInboxes` | `[]ContactInbox` | Lista de vínculos entre este contato e as caixas de entrada onde ele já interagiu. |
| `CreatedAt` | `Timestamp` | Data e hora em que o registro do contato foi criado. |
| `LastActivityAt` | `Timestamp` | Data e hora da última interação registrada do contato. |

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
name := "Ana Paula Souza"
contact, _, err := client.Contacts.Update(ctx, 1, 42, chatwoot.ContactUpdate{
	Name: &name,
	CustomAttributes: map[string]any{
		"plano": "pro",
	},
})
if err != nil {
	return err
}
_ = contact
```

