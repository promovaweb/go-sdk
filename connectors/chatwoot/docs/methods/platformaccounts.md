# PlatformAccounts (Chatwoot SDK para Go)

Cria, consulta, atualiza e remove contas do Chatwoot pela API de Plataforma.

### PlatformAccounts.Create

Provisiona uma nova conta no Chatwoot pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** No onboarding de um novo tenant em uma instalação self-hosted, para criar uma conta isolada no Chatwoot.

**Rota da API:** `POST /platform/api/v1/accounts`

```go
func (s *PlatformAccountsService) Create(ctx context.Context, in PlatformAccountCreate) (PlatformAccount, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome da nova conta no Chatwoot. |
| `in.Locale` | `*string` | Não | Código do idioma padrão da conta. |
| `in.Domain` | `*string` | Não | Domínio próprio opcional associado à conta. |
| `in.SupportEmail` | `*string` | Não | Endereço de email de suporte configurado para a conta. |
| `in.Status` | `*string` | Não | Estado inicial da conta (por exemplo, active ou suspended). |
| `in.Limits` | `map[string]any` | Não | Mapa opcional de limites de recursos aplicados à conta. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa opcional de atributos personalizados anexados à conta. |

**Retorno:** `(PlatformAccount, *Response, error)`. Devolve a conta criada com seu identificador e configurações, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a conta na instalação do Chatwoot. |
| `Name` | `string` | Nome da conta exibido no painel do Chatwoot. |
| `Locale` | `string` | Código de idioma padrão configurado para a conta. |
| `Domain` | `string` | Domínio próprio configurado opcionalmente para a conta. |
| `SupportEmail` | `string` | Endereço de e-mail de suporte associado à conta. |
| `Status` | `string` | Situação atual da conta na plataforma, como "active" (ativa) ou "suspended" (suspensa). |
| `Limits` | `map[string]any` | Mapa opcional com limites de recursos aplicados à conta pelo administrador da plataforma. |
| `CustomAttributes` | `map[string]any` | Mapa com metadados personalizados gravados na conta. |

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
locale := "pt_BR"
acc, _, err := platform.Accounts.Create(ctx, chatwoot.PlatformAccountCreate{
	Name:   "Empresa Exemplo",
	Locale: &locale,
})
if err != nil {
	return err
}
_ = acc
```

### PlatformAccounts.Delete

Exclui permanentemente uma conta inteira e todos os seus dados pela Platform API. Esta operação é irreversível e nunca é repetida automaticamente em caso de falha.

**Quando usar:** No encerramento definitivo de um tenant, quando todos os dados da conta devem ser removidos da instalação.

**Rota da API:** `DELETE /platform/api/v1/accounts/{account_id}`

```go
func (s *PlatformAccountsService) Delete(ctx context.Context, accountID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
_, err = platform.Accounts.Delete(ctx, 1)
if err != nil {
	return err
}
```

### PlatformAccounts.Get

Consulta os dados cadastrais, limites e estado de uma conta específica pela Platform API.

**Quando usar:** Para verificar status, limites ou atributos customizados de uma conta administrada pelo seu painel central.

**Rota da API:** `GET /platform/api/v1/accounts/{account_id}`

```go
func (s *PlatformAccountsService) Get(ctx context.Context, accountID int64) (PlatformAccount, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `(PlatformAccount, *Response, error)`. Devolve os detalhes da conta encontrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a conta na instalação do Chatwoot. |
| `Name` | `string` | Nome da conta exibido no painel do Chatwoot. |
| `Locale` | `string` | Código de idioma padrão configurado para a conta. |
| `Domain` | `string` | Domínio próprio configurado opcionalmente para a conta. |
| `SupportEmail` | `string` | Endereço de e-mail de suporte associado à conta. |
| `Status` | `string` | Situação atual da conta na plataforma, como "active" (ativa) ou "suspended" (suspensa). |
| `Limits` | `map[string]any` | Mapa opcional com limites de recursos aplicados à conta pelo administrador da plataforma. |
| `CustomAttributes` | `map[string]any` | Mapa com metadados personalizados gravados na conta. |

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
acc, _, err := platform.Accounts.Get(ctx, 1)
if err != nil {
	return err
}
_ = acc
```

### PlatformAccounts.Update

Atualiza parcialmente nome, idioma, domínio, limites, estado ou atributos personalizados de uma conta pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao alterar plano, suspender acesso ou atualizar domínio e idioma de uma conta provisionada.

**Rota da API:** `PATCH /platform/api/v1/accounts/{account_id}`

```go
func (s *PlatformAccountsService) Update(ctx context.Context, accountID int64, in PlatformAccountUpdate) (PlatformAccount, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `*string` | Não | Novo nome da conta. |
| `in.Locale` | `*string` | Não | Novo código de idioma padrão da conta. |
| `in.Domain` | `*string` | Não | Novo domínio próprio associado à conta. |
| `in.SupportEmail` | `*string` | Não | Novo endereço de email de suporte da conta. |
| `in.Status` | `*string` | Não | Novo estado da conta (por exemplo, active ou suspended). |
| `in.Limits` | `map[string]any` | Não | Mapa atualizado de limites de recursos da conta. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa atualizado de atributos personalizados da conta. |

**Retorno:** `(PlatformAccount, *Response, error)`. Devolve a conta atualizada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a conta na instalação do Chatwoot. |
| `Name` | `string` | Nome da conta exibido no painel do Chatwoot. |
| `Locale` | `string` | Código de idioma padrão configurado para a conta. |
| `Domain` | `string` | Domínio próprio configurado opcionalmente para a conta. |
| `SupportEmail` | `string` | Endereço de e-mail de suporte associado à conta. |
| `Status` | `string` | Situação atual da conta na plataforma, como "active" (ativa) ou "suspended" (suspensa). |
| `Limits` | `map[string]any` | Mapa opcional com limites de recursos aplicados à conta pelo administrador da plataforma. |
| `CustomAttributes` | `map[string]any` | Mapa com metadados personalizados gravados na conta. |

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
platform, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
domain := "suporte.example.com"
acc, _, err := platform.Accounts.Update(ctx, 1, chatwoot.PlatformAccountUpdate{
	Domain: &domain,
})
if err != nil {
	return err
}
_ = acc
```

