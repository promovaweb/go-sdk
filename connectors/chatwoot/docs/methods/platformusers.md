# PlatformUsers (Chatwoot SDK para Go)

Cria, consulta, atualiza, remove e gera links de login de usuários pela API de Plataforma.

### PlatformUsers.Create

Cria um novo usuário na instalação do Chatwoot pela Platform API. O SDK protege a senha em logs e nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao cadastrar automaticamente um novo operador no Chatwoot a partir do seu sistema de identidade ou cadastro de clientes.

**Rota da API:** `POST /platform/api/v1/users`

```go
func (s *PlatformUsersService) Create(ctx context.Context, in PlatformUserCreate) (PlatformUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome completo do usuário. |
| `in.DisplayName` | `*string` | Não | Nome público opcional exibido para clientes no atendimento. |
| `in.Email` | `string` | Sim | Endereço de email usado para identificar e autenticar o usuário. |
| `in.Password` | `Secret` | Sim | Senha secreta inicial do usuário, protegida como Secret para não vazar em logs. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa opcional de atributos personalizados anexados ao usuário. |

**Retorno:** `(PlatformUser, *Response, error)`. Devolve o usuário criado com seu identificador e metadados, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário na instalação do Chatwoot. |
| `AccessToken` | `Secret` | Token de acesso do usuário para a Application API quando devolvido pelo servidor, protegido como Secret. |
| `AccountID` | `int64` | Número identificador da conta principal do usuário, quando informado. |
| `Name` | `string` | Nome completo do usuário. |
| `DisplayName` | `string` | Nome público de exibição escolhido pelo usuário. |
| `AvailableName` | `string` | Nome público de atendimento exibido aos clientes quando o usuário está disponível. |
| `AvatarURL` | `string` | Endereço da imagem de perfil do usuário. |
| `Email` | `string` | Endereço de e-mail usado para login e notificações do usuário. |
| `UID` | `string` | Identificador único de autenticação do usuário, geralmente o próprio e-mail. |
| `Provider` | `string` | Provedor de autenticação usado pela conta do usuário, como "email". |
| `Role` | `AgentRole` | Papel do usuário na sua conta principal. |
| `MessageSignature` | `string` | Texto de assinatura adicionado automaticamente às mensagens enviadas pelo usuário. |
| `PubSubToken` | `Secret` | Token secreto usado pelo Action Cable para assinar atualizações em tempo real deste usuário. |
| `UISettings` | `json.RawMessage` | Objeto JSON bruto com preferências de interface salvas para o usuário. |
| `Confirmed` | `bool` | Indica se o endereço de e-mail do usuário já foi confirmado. |
| `HMACIdentifier` | `Secret` | Identificador HMAC do usuário protegido como Secret para não vazar em logs. |
| `InviterID` | `*int64` | Número identificador do usuário que enviou o convite de cadastro, quando houver. |
| `Type` | `string` | Classe do usuário no Chatwoot, como "User" ou "SuperAdmin". |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados associados ao usuário. |
| `Accounts` | `[]ProfileAccount` | Lista de contas às quais este usuário tem acesso e o papel em cada uma. |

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
user, _, err := platform.Users.Create(ctx, chatwoot.PlatformUserCreate{
	Name:     "Ana Silva",
	Email:    "ana@example.com",
	Password: chatwoot.NewSecret("SenhaFicticia123!"),
})
if err != nil {
	return err
}
_ = user
```

### PlatformUsers.CreateToken

Obtém ou renova o token de acesso da Application API para um usuário específico pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando um serviço de backend precisa obter o token de API de um usuário provisionado para agir em nome dele.

**Rota da API:** `POST /platform/api/v1/users/{id}/token`

```go
func (s *PlatformUsersService) CreateToken(ctx context.Context, userID int64) (PlatformUserToken, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `userID` | `int64` | Sim | Identificador numérico do usuário cujo token de API será obtido ou rotacionado. |

**Retorno:** `(PlatformUserToken, *Response, error)`. Devolve o token de acesso gerado (como Secret), eventual data de expiração e dados básicos do usuário, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Token de API gerado ou recuperado para o usuário, protegido como Secret. |
| `Expiry` | `Timestamp` | Data e hora de expiração do token, quando informada pelo servidor. |
| `User` | `*PlatformUserTokenUser` | Resumo dos dados do usuário associado ao token retornado. |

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
tok, _, err := platform.Users.CreateToken(ctx, 7)
if err != nil {
	return err
}
_ = tok
```

### PlatformUsers.Delete

Exclui permanentemente um usuário do Chatwoot pela Platform API. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao remover em definitivo um usuário gerenciado pela plataforma de toda a instalação do Chatwoot.

**Rota da API:** `DELETE /platform/api/v1/users/{id}`

```go
func (s *PlatformUsersService) Delete(ctx context.Context, userID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `userID` | `int64` | Sim | Identificador numérico do usuário que será excluído permanentemente. |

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
_, err = platform.Users.Delete(ctx, 7)
if err != nil {
	return err
}
```

### PlatformUsers.Get

Consulta os dados cadastrais, contas vinculadas e atributos de um usuário pela Platform API.

**Quando usar:** Para consultar as contas associadas e os metadados de um usuário específico no gerenciamento central.

**Rota da API:** `GET /platform/api/v1/users/{id}`

```go
func (s *PlatformUsersService) Get(ctx context.Context, userID int64) (PlatformUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `userID` | `int64` | Sim | Identificador numérico do usuário que você quer consultar. |

**Retorno:** `(PlatformUser, *Response, error)`. Devolve os detalhes do usuário encontrado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário na instalação do Chatwoot. |
| `AccessToken` | `Secret` | Token de acesso do usuário para a Application API quando devolvido pelo servidor, protegido como Secret. |
| `AccountID` | `int64` | Número identificador da conta principal do usuário, quando informado. |
| `Name` | `string` | Nome completo do usuário. |
| `DisplayName` | `string` | Nome público de exibição escolhido pelo usuário. |
| `AvailableName` | `string` | Nome público de atendimento exibido aos clientes quando o usuário está disponível. |
| `AvatarURL` | `string` | Endereço da imagem de perfil do usuário. |
| `Email` | `string` | Endereço de e-mail usado para login e notificações do usuário. |
| `UID` | `string` | Identificador único de autenticação do usuário, geralmente o próprio e-mail. |
| `Provider` | `string` | Provedor de autenticação usado pela conta do usuário, como "email". |
| `Role` | `AgentRole` | Papel do usuário na sua conta principal. |
| `MessageSignature` | `string` | Texto de assinatura adicionado automaticamente às mensagens enviadas pelo usuário. |
| `PubSubToken` | `Secret` | Token secreto usado pelo Action Cable para assinar atualizações em tempo real deste usuário. |
| `UISettings` | `json.RawMessage` | Objeto JSON bruto com preferências de interface salvas para o usuário. |
| `Confirmed` | `bool` | Indica se o endereço de e-mail do usuário já foi confirmado. |
| `HMACIdentifier` | `Secret` | Identificador HMAC do usuário protegido como Secret para não vazar em logs. |
| `InviterID` | `*int64` | Número identificador do usuário que enviou o convite de cadastro, quando houver. |
| `Type` | `string` | Classe do usuário no Chatwoot, como "User" ou "SuperAdmin". |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados associados ao usuário. |
| `Accounts` | `[]ProfileAccount` | Lista de contas às quais este usuário tem acesso e o papel em cada uma. |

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
user, _, err := platform.Users.Get(ctx, 7)
if err != nil {
	return err
}
_ = user
```

### PlatformUsers.LoginURL

Gera um link temporário de acesso único (SSO) para autenticar um usuário diretamente no painel do Chatwoot pela Platform API.

**Quando usar:** Para oferecer acesso em um clique ao painel do Chatwoot a partir do portal da sua aplicação, sem exigir nova senha.

**Rota da API:** `GET /platform/api/v1/users/{id}/login`

```go
func (s *PlatformUsersService) LoginURL(ctx context.Context, userID int64) (PlatformUserLogin, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `userID` | `int64` | Sim | Identificador numérico do usuário para quem o link de login SSO será gerado. |

**Retorno:** `(PlatformUserLogin, *Response, error)`. Devolve o objeto com a URL de login SSO protegida como Secret, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `URL` | `Secret` | Endereço de login SSO de uso único e validade temporária, tratado como Secret porque contém token de acesso direto. |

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
login, _, err := platform.Users.LoginURL(ctx, 7)
if err != nil {
	return err
}
_ = login
```

### PlatformUsers.Update

Atualiza parcialmente nome, nome público, email, senha ou atributos personalizados de um usuário pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para sincronizar alterações de nome, email ou atributos customizados de um usuário a partir do seu diretório central.

**Rota da API:** `PATCH /platform/api/v1/users/{id}`

```go
func (s *PlatformUsersService) Update(ctx context.Context, userID int64, in PlatformUserUpdate) (PlatformUser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `userID` | `int64` | Sim | Identificador numérico do usuário que será atualizado. |
| `in.Name` | `*string` | Não | Novo nome completo do usuário. |
| `in.DisplayName` | `*string` | Não | Novo nome público exibido nos atendimentos. |
| `in.Email` | `*string` | Não | Novo endereço de email do usuário. |
| `in.Password` | `*Secret` | Não | Ponteiro opcional para a nova senha secreta do usuário, protegida como Secret. |
| `in.CustomAttributes` | `map[string]any` | Não | Mapa atualizado de atributos personalizados do usuário. |

**Retorno:** `(PlatformUser, *Response, error)`. Devolve o usuário atualizado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário na instalação do Chatwoot. |
| `AccessToken` | `Secret` | Token de acesso do usuário para a Application API quando devolvido pelo servidor, protegido como Secret. |
| `AccountID` | `int64` | Número identificador da conta principal do usuário, quando informado. |
| `Name` | `string` | Nome completo do usuário. |
| `DisplayName` | `string` | Nome público de exibição escolhido pelo usuário. |
| `AvailableName` | `string` | Nome público de atendimento exibido aos clientes quando o usuário está disponível. |
| `AvatarURL` | `string` | Endereço da imagem de perfil do usuário. |
| `Email` | `string` | Endereço de e-mail usado para login e notificações do usuário. |
| `UID` | `string` | Identificador único de autenticação do usuário, geralmente o próprio e-mail. |
| `Provider` | `string` | Provedor de autenticação usado pela conta do usuário, como "email". |
| `Role` | `AgentRole` | Papel do usuário na sua conta principal. |
| `MessageSignature` | `string` | Texto de assinatura adicionado automaticamente às mensagens enviadas pelo usuário. |
| `PubSubToken` | `Secret` | Token secreto usado pelo Action Cable para assinar atualizações em tempo real deste usuário. |
| `UISettings` | `json.RawMessage` | Objeto JSON bruto com preferências de interface salvas para o usuário. |
| `Confirmed` | `bool` | Indica se o endereço de e-mail do usuário já foi confirmado. |
| `HMACIdentifier` | `Secret` | Identificador HMAC do usuário protegido como Secret para não vazar em logs. |
| `InviterID` | `*int64` | Número identificador do usuário que enviou o convite de cadastro, quando houver. |
| `Type` | `string` | Classe do usuário no Chatwoot, como "User" ou "SuperAdmin". |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados associados ao usuário. |
| `Accounts` | `[]ProfileAccount` | Lista de contas às quais este usuário tem acesso e o papel em cada uma. |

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
displayName := "Ana S."
user, _, err := platform.Users.Update(ctx, 7, chatwoot.PlatformUserUpdate{
	DisplayName: &displayName,
})
if err != nil {
	return err
}
_ = user
```

