# Profile (Chatwoot SDK para Go)

Consulta o perfil, disponibilidade e contas acessíveis pelo usuário autenticado.

### Profile.Get

Consulta os dados do perfil do usuário autenticado na requisição atual, incluindo contas acessíveis, papel e preferências.

**Quando usar:** Logo após autenticar um token, para descobrir quem é o usuário dono da credencial e quais contas ele pode acessar.

**Rota da API:** `GET /api/v1/profile`

```go
func (s *ProfileService) Get(ctx context.Context) (Profile, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(Profile, *Response, error)`. Devolve o perfil completo do usuário autenticado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário no Chatwoot. |
| `AccessToken` | `Secret` | Token de API do usuário quando incluído na resposta, protegido como Secret. |
| `AccountID` | `int64` | Número identificador da conta atualmente ativa para o usuário. |
| `AvailableName` | `string` | Nome público de atendimento mostrado aos clientes nas conversas. |
| `AvatarURL` | `string` | Endereço da foto de perfil do usuário. |
| `Thumbnail` | `string` | Endereço da versão em miniatura da foto de perfil, quando enviada em metadados de conversa. |
| `AutoOffline` | `bool` | Indica se o status do agente muda automaticamente para offline quando ele sai ou fica inativo. |
| `AvailabilityStatus` | `string` | Estado atual de disponibilidade do agente (por exemplo, online, ocupado ou offline). |
| `CustomRoleID` | `*int64` | Número identificador do papel personalizado atribuído ao usuário, quando houver. |
| `Confirmed` | `bool` | Indica se o e-mail do usuário já foi confirmado. |
| `DisplayName` | `string` | Nome de exibição opcional escolhido pelo usuário. |
| `Email` | `string` | Endereço de e-mail da conta do usuário. |
| `MessageSignature` | `string` | Texto opcional adicionado automaticamente ao final das mensagens enviadas pelo agente. |
| `Name` | `string` | Nome completo do usuário. |
| `Provider` | `string` | Provedor de autenticação usado no login, como "email". |
| `PubSubToken` | `Secret` | Token secreto usado para assinar eventos em tempo real pelo Action Cable. |
| `HMACIdentifier` | `Secret` | Identificador HMAC do usuário protegido como Secret. |
| `InviterID` | `*int64` | Número identificador de quem convidou este usuário para a conta, quando houver. |
| `Type` | `string` | Classe do usuário no Chatwoot, como "User" ou "SuperAdmin". |
| `Role` | `AgentRole` | Papel do usuário na conta atual (agente ou administrador). |
| `UIFlags` | `json.RawMessage` | Objeto JSON bruto com preferências e sinalizadores de interface do usuário. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados associados ao perfil. |
| `UID` | `string` | Identificador único de login do usuário, normalmente o próprio e-mail. |
| `Accounts` | `[]ProfileAccount` | Lista de todas as contas do Chatwoot às quais este usuário tem acesso. |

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
profile, _, err := client.Profile.Get(ctx)
if err != nil {
	return err
}
_ = profile
```

### Profile.Update

Atualiza dados cadastrais, assinatura de mensagens, preferências de interface ou senha do usuário autenticado. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para alterar a assinatura de atendimento, o nome de exibição ou as preferências do usuário autenticado.

**Rota da API:** `PUT /api/v1/profile`

```go
func (s *ProfileService) Update(ctx context.Context, in ProfileUpdate) (Profile, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `*string` | Não | Novo nome completo do usuário autenticado. |
| `in.DisplayName` | `*string` | Não | Novo nome público exibido aos contatos nas conversas. |
| `in.Email` | `*string` | Não | Novo endereço de email do usuário autenticado. |
| `in.PhoneNumber` | `*string` | Não | Novo número de telefone do usuário autenticado. |
| `in.MessageSignature` | `*string` | Não | Texto de assinatura adicionado automaticamente às mensagens enviadas pelo agente. |
| `in.UISettings` | `map[string]any` | Não | Mapa com preferências visuais e bandeiras de interface do painel do usuário. |
| `in.Password` | `Secret` | Não | Nova senha secreta do usuário (protegida como Secret). |
| `in.PasswordConfirmation` | `Secret` | Não | Confirmação da nova senha (protegida como Secret), exigida junto com a troca de senha. |
| `in.CurrentPassword` | `Secret` | Sim | Senha atual do usuário (protegida como Secret), exigida pela API ao alterar a senha. |
| `in.Profile` | `*ProfileUpdate` | Não | Objeto aninhado opcional com os mesmos campos de atualização de perfil, quando o servidor esperar o formato envelopado. |

**Retorno:** `(Profile, *Response, error)`. Devolve o perfil atualizado do usuário autenticado, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário no Chatwoot. |
| `AccessToken` | `Secret` | Token de API do usuário quando incluído na resposta, protegido como Secret. |
| `AccountID` | `int64` | Número identificador da conta atualmente ativa para o usuário. |
| `AvailableName` | `string` | Nome público de atendimento mostrado aos clientes nas conversas. |
| `AvatarURL` | `string` | Endereço da foto de perfil do usuário. |
| `Thumbnail` | `string` | Endereço da versão em miniatura da foto de perfil, quando enviada em metadados de conversa. |
| `AutoOffline` | `bool` | Indica se o status do agente muda automaticamente para offline quando ele sai ou fica inativo. |
| `AvailabilityStatus` | `string` | Estado atual de disponibilidade do agente (por exemplo, online, ocupado ou offline). |
| `CustomRoleID` | `*int64` | Número identificador do papel personalizado atribuído ao usuário, quando houver. |
| `Confirmed` | `bool` | Indica se o e-mail do usuário já foi confirmado. |
| `DisplayName` | `string` | Nome de exibição opcional escolhido pelo usuário. |
| `Email` | `string` | Endereço de e-mail da conta do usuário. |
| `MessageSignature` | `string` | Texto opcional adicionado automaticamente ao final das mensagens enviadas pelo agente. |
| `Name` | `string` | Nome completo do usuário. |
| `Provider` | `string` | Provedor de autenticação usado no login, como "email". |
| `PubSubToken` | `Secret` | Token secreto usado para assinar eventos em tempo real pelo Action Cable. |
| `HMACIdentifier` | `Secret` | Identificador HMAC do usuário protegido como Secret. |
| `InviterID` | `*int64` | Número identificador de quem convidou este usuário para a conta, quando houver. |
| `Type` | `string` | Classe do usuário no Chatwoot, como "User" ou "SuperAdmin". |
| `Role` | `AgentRole` | Papel do usuário na conta atual (agente ou administrador). |
| `UIFlags` | `json.RawMessage` | Objeto JSON bruto com preferências e sinalizadores de interface do usuário. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados associados ao perfil. |
| `UID` | `string` | Identificador único de login do usuário, normalmente o próprio e-mail. |
| `Accounts` | `[]ProfileAccount` | Lista de todas as contas do Chatwoot às quais este usuário tem acesso. |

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
sig := "Ana Silva | Suporte"
profile, _, err := client.Profile.Update(ctx, chatwoot.ProfileUpdate{
	MessageSignature: &sig,
})
if err != nil {
	return err
}
_ = profile
```

### Profile.UpdateAvatar

Envia uma nova imagem de avatar para o usuário autenticado em streaming via multipart/form-data. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando o próprio usuário ou uma rotina de sincronização de perfil precisa trocar a foto de exibição.

**Rota da API:** `PUT /api/v1/profile`

```go
func (s *ProfileService) UpdateAvatar(ctx context.Context, avatar Attachment, fields map[string]string) (Profile, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `avatar.Filename` | `string` | Não | Nome do arquivo da imagem enviado no cabeçalho multipart; deve ser preenchido e sem caracteres de controle. |
| `avatar.ContentType` | `string` | Não | Tipo MIME opcional da imagem enviada; quando omitido, o SDK usa application/octet-stream. |
| `avatar.Reader` | `io.Reader` | Não | Leitor Go (io.Reader) com os bytes da imagem transmitidos sem carregar tudo em memória; o SDK não fecha o leitor. |
| `fields` | `map[string]string` | Sim | Mapa opcional de campos de texto extras enviados no mesmo formulário multipart. |

**Retorno:** `(Profile, *Response, error)`. Devolve o perfil atualizado com a nova foto, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário no Chatwoot. |
| `AccessToken` | `Secret` | Token de API do usuário quando incluído na resposta, protegido como Secret. |
| `AccountID` | `int64` | Número identificador da conta atualmente ativa para o usuário. |
| `AvailableName` | `string` | Nome público de atendimento mostrado aos clientes nas conversas. |
| `AvatarURL` | `string` | Endereço da foto de perfil do usuário. |
| `Thumbnail` | `string` | Endereço da versão em miniatura da foto de perfil, quando enviada em metadados de conversa. |
| `AutoOffline` | `bool` | Indica se o status do agente muda automaticamente para offline quando ele sai ou fica inativo. |
| `AvailabilityStatus` | `string` | Estado atual de disponibilidade do agente (por exemplo, online, ocupado ou offline). |
| `CustomRoleID` | `*int64` | Número identificador do papel personalizado atribuído ao usuário, quando houver. |
| `Confirmed` | `bool` | Indica se o e-mail do usuário já foi confirmado. |
| `DisplayName` | `string` | Nome de exibição opcional escolhido pelo usuário. |
| `Email` | `string` | Endereço de e-mail da conta do usuário. |
| `MessageSignature` | `string` | Texto opcional adicionado automaticamente ao final das mensagens enviadas pelo agente. |
| `Name` | `string` | Nome completo do usuário. |
| `Provider` | `string` | Provedor de autenticação usado no login, como "email". |
| `PubSubToken` | `Secret` | Token secreto usado para assinar eventos em tempo real pelo Action Cable. |
| `HMACIdentifier` | `Secret` | Identificador HMAC do usuário protegido como Secret. |
| `InviterID` | `*int64` | Número identificador de quem convidou este usuário para a conta, quando houver. |
| `Type` | `string` | Classe do usuário no Chatwoot, como "User" ou "SuperAdmin". |
| `Role` | `AgentRole` | Papel do usuário na conta atual (agente ou administrador). |
| `UIFlags` | `json.RawMessage` | Objeto JSON bruto com preferências e sinalizadores de interface do usuário. |
| `CustomAttributes` | `map[string]any` | Mapa com atributos personalizados associados ao perfil. |
| `UID` | `string` | Identificador único de login do usuário, normalmente o próprio e-mail. |
| `Accounts` | `[]ProfileAccount` | Lista de todas as contas do Chatwoot às quais este usuário tem acesso. |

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
avatar := chatwoot.Attachment{
	Filename:    "avatar.png",
	ContentType: "image/png",
	Reader:      bytes.NewReader([]byte{0x89, 'P', 'N', 'G'}),
}
profile, _, err := client.Profile.UpdateAvatar(ctx, avatar, nil)
if err != nil {
	return err
}
_ = profile
```

