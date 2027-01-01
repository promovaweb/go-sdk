# PublicContacts (Chatwoot SDK para Go)

Cria, consulta e atualiza contatos pela API Pública (usada por widgets e canais externos).

### PublicContacts.Create

Cria um novo contato pela Client API pública dentro de uma caixa de entrada, para iniciar atendimento a partir de site ou aplicativo próprio. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** No primeiro acesso de um visitante em um chat próprio, para registrar o contato e obter o source_id da sessão.

**Rota da API:** `POST /public/api/v1/inboxes/{inbox_identifier}/contacts`

```go
func (s *PublicContactsService) Create(ctx context.Context, inboxIdentifier string, in PublicContactCreate) (PublicContact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usado nas rotas da Client API. |
| `in.Identifier` | `*string` | Não | Identificador externo opcional definido pelo seu sistema para reconhecer o contato. |
| `in.IdentifierHash` | `*string` | Não | Resumo criptográfico HMAC-SHA256 do identificador, exigido quando a caixa de entrada tem validação de identidade ativada. |
| `in.Email` | `*string` | Não | Endereço de email do contato. |
| `in.Name` | `*string` | Não | Nome de exibição do contato. |
| `in.Avatar` | `*string` | Não | Conteúdo opcional de imagem ou endereço de avatar para o contato. |
| `in.PhoneNumber` | `*string` | Não | Número de telefone do contato. |
| `in.AvatarURL` | `*string` | Não | Endereço opcional da foto de perfil do contato. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa opcional de atributos personalizados salvos no cadastro do contato. |

**Retorno:** `(PublicContact, *Response, error)`. Devolve o contato público criado (incluindo source_id para chamadas seguintes), a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador do contato no Chatwoot. |
| `AccountID` | `int64` | Número identificador da conta dona do contato, quando informado. |
| `SourceID` | `string` | Código público do contato (contact_identifier) usado nas chamadas seguintes da Client API. |
| `Identifier` | `string` | Identificador externo único do contato no seu sistema. |
| `Name` | `string` | Primeiro nome ou nome completo do contato. |
| `MiddleName` | `string` | Nome do meio do contato. |
| `LastName` | `string` | Sobrenome do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado na conta. |
| `ContactType` | `string` | Categoria do contato, como "visitor", "lead" ou "customer". |
| `CompanyID` | `*int64` | Número identificador da empresa associada ao contato, quando houver. |
| `CountryCode` | `string` | Código ISO do país do contato. |
| `Location` | `string` | Texto descrevendo a localização geográfica do contato. |
| `LabelList` | `[]string` | Lista com os nomes das etiquetas aplicadas ao contato. |
| `PubSubToken` | `Secret` | Token secreto do Action Cable usado para receber eventos em tempo real deste contato. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados adicionais fornecidos pelo canal. |
| `CustomAttributes` | `map[string]any` | Mapa com valores de atributos personalizados salvos no contato. |
| `CreatedAt` | `Timestamp` | Data e hora em que o contato foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização do cadastro do contato. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada do contato. |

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
name := "Carlos Souza"
email := "carlos@example.com"
contact, _, err := public.Contacts.Create(ctx, "inbox-exemplo", chatwoot.PublicContactCreate{
	Name:  &name,
	Email: &email,
})
if err != nil {
	return err
}
_ = contact
```

### PublicContacts.Get

Consulta os dados de um contato específico na Client API pública a partir do identificador da caixa de entrada e do contato.

**Quando usar:** Ao retomar uma sessão salva no cliente, para recuperar o perfil e o token de eventos ao vivo do contato.

**Rota da API:** `GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}`

```go
func (s *PublicContactsService) Get(ctx context.Context, inboxIdentifier, contactIdentifier string) (PublicContact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usado nas rotas da Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) na caixa de entrada. |

**Retorno:** `(PublicContact, *Response, error)`. Devolve os dados públicos do contato encontrado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador do contato no Chatwoot. |
| `AccountID` | `int64` | Número identificador da conta dona do contato, quando informado. |
| `SourceID` | `string` | Código público do contato (contact_identifier) usado nas chamadas seguintes da Client API. |
| `Identifier` | `string` | Identificador externo único do contato no seu sistema. |
| `Name` | `string` | Primeiro nome ou nome completo do contato. |
| `MiddleName` | `string` | Nome do meio do contato. |
| `LastName` | `string` | Sobrenome do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado na conta. |
| `ContactType` | `string` | Categoria do contato, como "visitor", "lead" ou "customer". |
| `CompanyID` | `*int64` | Número identificador da empresa associada ao contato, quando houver. |
| `CountryCode` | `string` | Código ISO do país do contato. |
| `Location` | `string` | Texto descrevendo a localização geográfica do contato. |
| `LabelList` | `[]string` | Lista com os nomes das etiquetas aplicadas ao contato. |
| `PubSubToken` | `Secret` | Token secreto do Action Cable usado para receber eventos em tempo real deste contato. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados adicionais fornecidos pelo canal. |
| `CustomAttributes` | `map[string]any` | Mapa com valores de atributos personalizados salvos no contato. |
| `CreatedAt` | `Timestamp` | Data e hora em que o contato foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização do cadastro do contato. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada do contato. |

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
contact, _, err := public.Contacts.Get(ctx, "inbox-exemplo", "contato-exemplo")
if err != nil {
	return err
}
_ = contact
```

### PublicContacts.Update

Atualiza parcialmente os dados cadastrais, foto ou atributos personalizados de um contato pela Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando o cliente preenche dados adicionais durante o uso do app, como telefone ou atributos do plano.

**Rota da API:** `PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}`

```go
func (s *PublicContactsService) Update(ctx context.Context, inboxIdentifier, contactIdentifier string, in PublicContactUpdate) (PublicContact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `inboxIdentifier` | `string` | Sim | Identificador público da caixa de entrada usado nas rotas da Client API. |
| `contactIdentifier` | `string` | Sim | Identificador público do contato (source_id) que será atualizado. |
| `in.Identifier` | `*string` | Não | Novo identificador externo do contato no seu sistema. |
| `in.IdentifierHash` | `*string` | Não | Resumo criptográfico HMAC-SHA256 usado para validar a identidade do contato. |
| `in.Email` | `*string` | Não | Novo endereço de email do contato. |
| `in.Name` | `*string` | Não | Novo nome de exibição do contato. |
| `in.PhoneNumber` | `*string` | Não | Novo número de telefone do contato. |
| `in.Avatar` | `*string` | Não | Novo conteúdo de imagem ou endereço de avatar do contato. |
| `in.AvatarURL` | `*string` | Não | Novo endereço da imagem de avatar do contato. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa atualizado de atributos personalizados do contato. |

**Retorno:** `(PublicContact, *Response, error)`. Devolve os dados atualizados do contato público, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número identificador do contato no Chatwoot. |
| `AccountID` | `int64` | Número identificador da conta dona do contato, quando informado. |
| `SourceID` | `string` | Código público do contato (contact_identifier) usado nas chamadas seguintes da Client API. |
| `Identifier` | `string` | Identificador externo único do contato no seu sistema. |
| `Name` | `string` | Primeiro nome ou nome completo do contato. |
| `MiddleName` | `string` | Nome do meio do contato. |
| `LastName` | `string` | Sobrenome do contato. |
| `Email` | `string` | Endereço de e-mail do contato. |
| `PhoneNumber` | `string` | Número de telefone do contato. |
| `Blocked` | `bool` | Indica se o contato está bloqueado na conta. |
| `ContactType` | `string` | Categoria do contato, como "visitor", "lead" ou "customer". |
| `CompanyID` | `*int64` | Número identificador da empresa associada ao contato, quando houver. |
| `CountryCode` | `string` | Código ISO do país do contato. |
| `Location` | `string` | Texto descrevendo a localização geográfica do contato. |
| `LabelList` | `[]string` | Lista com os nomes das etiquetas aplicadas ao contato. |
| `PubSubToken` | `Secret` | Token secreto do Action Cable usado para receber eventos em tempo real deste contato. |
| `AdditionalAttributes` | `map[string]any` | Mapa com metadados adicionais fornecidos pelo canal. |
| `CustomAttributes` | `map[string]any` | Mapa com valores de atributos personalizados salvos no contato. |
| `CreatedAt` | `Timestamp` | Data e hora em que o contato foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização do cadastro do contato. |
| `LastActivityAt` | `Timestamp` | Data e hora da última atividade registrada do contato. |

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
phone := "+15550100"
contact, _, err := public.Contacts.Update(ctx, "inbox-exemplo", "contato-exemplo", chatwoot.PublicContactUpdate{
	PhoneNumber: &phone,
})
if err != nil {
	return err
}
_ = contact
```

