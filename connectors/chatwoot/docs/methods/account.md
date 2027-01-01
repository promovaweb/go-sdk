# Account (Chatwoot SDK para Go)

Consulta e atualiza configurações da conta no Chatwoot.

### Account.Get

Consulta os dados e configurações da conta no Chatwoot, como nome, idioma, fuso horário e regras de encerramento automático.

**Quando usar:** Ao carregar o perfil inicial da conta para conferir fuso horário, idioma padrão ou prazo de encerramento antes de exibir preferências no painel.

**Rota da API:** `GET /api/v1/accounts/{account_id}`

```go
func (s *AccountService) Get(ctx context.Context, accountID int64) (Account, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `(Account, *Response, error)`. Devolve os dados da conta em Account, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a conta no Chatwoot. |
| `Name` | `string` | Nome da empresa ou organização exibido na conta. |
| `Locale` | `string` | Código do idioma padrão da conta (por exemplo, "pt_BR" ou "en"). |
| `Domain` | `string` | Domínio web opcional vinculado à conta da empresa. |
| `SupportEmail` | `string` | Endereço de e-mail usado pela conta para contato e suporte aos clientes. |
| `Status` | `string` | Estado atual do ciclo de vida da conta no Chatwoot. |
| `AutoResolveDuration` | `*int` | Número de dias de inatividade após os quais o Chatwoot encerra uma conversa automaticamente, quando essa regra está configurada. |
| `Features` | `json.RawMessage` | Objeto JSON livre indicando quais recursos e funcionalidades opcionais estão ativados na conta. |
| `Settings` | `*AccountSettings` | Configurações estruturadas que controlam o encerramento automático de conversas paradas. |
| `CustomAttributes` | `*AccountCustomAttributes` | Metadados estruturados da conta, incluindo porte da empresa, setor, fuso horário e situação da assinatura. |
| `CacheKeys` | `json.RawMessage` | Objeto JSON livre enviado pelo servidor com datas de atualização usadas para invalidar caches locais. |
| `LatestChatwootVersion` | `string` | Texto com a versão mais recente do Chatwoot disponível no servidor. |
| `SubscribedFeatures` | `json.RawMessage` | Lista em JSON com os recursos de plano ou edição corporativa liberados para a conta. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conta foi criada no Chatwoot. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração registrada nos dados da conta. |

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
account, _, err := client.Account.Get(ctx, 1)
if err != nil {
	return err
}
_ = account
```

### Account.Update

Atualiza dados cadastrais e configurações de encerramento automático da conta no Chatwoot. Por alterar dados no servidor, esta chamada não é repetida automaticamente em caso de falha.

**Quando usar:** Quando a equipe ajusta nome da empresa, e-mail de suporte ou política de encerramento por inatividade a partir de um painel administrativo próprio.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}`

```go
func (s *AccountService) Update(ctx context.Context, accountID int64, in AccountUpdate) (Account, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `*string` | Não | Novo nome de exibição da conta no Chatwoot. |
| `in.Locale` | `*string` | Não | Código do idioma padrão da conta (por exemplo, pt_BR ou en). |
| `in.Domain` | `*string` | Não | Domínio principal associado à conta no Chatwoot. |
| `in.SupportEmail` | `*string` | Não | Endereço de e-mail de suporte exibido e usado pela conta. |
| `in.AutoResolveDuration` | `*int` | Não | Tempo de inatividade, em dias, após o qual o Chatwoot encerra conversas abertas automaticamente. |
| `in.AutoResolveAfter` | `*int` | Não | Tempo de inatividade, em minutos, após o qual o Chatwoot encerra conversas abertas automaticamente. |
| `in.AutoResolveIgnoreWaiting` | `*bool` | Não | Quando ligado (true), impede que conversas aguardando resposta sejam encerradas automaticamente por inatividade. |
| `in.AutoResolveMessage` | `*string` | Não | Texto da mensagem enviada na conversa quando ela é encerrada automaticamente por inatividade. |
| `in.CompanySize` | `*string` | Não | Faixa de tamanho da empresa registrada nos metadados da conta. |
| `in.Industry` | `*string` | Não | Setor de atuação da empresa registrado nos metadados da conta. |
| `in.Timezone` | `*string` | Não | Identificador do fuso horário padrão da conta. |
| `in.Settings` | `map[string]any` | Não | Mapa com configurações adicionais da conta enviadas no objeto settings. |

**Retorno:** `(Account, *Response, error)`. Devolve a conta atualizada em Account, os metadados da resposta HTTP e um erro se a gravação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a conta no Chatwoot. |
| `Name` | `string` | Nome da empresa ou organização exibido na conta. |
| `Locale` | `string` | Código do idioma padrão da conta (por exemplo, "pt_BR" ou "en"). |
| `Domain` | `string` | Domínio web opcional vinculado à conta da empresa. |
| `SupportEmail` | `string` | Endereço de e-mail usado pela conta para contato e suporte aos clientes. |
| `Status` | `string` | Estado atual do ciclo de vida da conta no Chatwoot. |
| `AutoResolveDuration` | `*int` | Número de dias de inatividade após os quais o Chatwoot encerra uma conversa automaticamente, quando essa regra está configurada. |
| `Features` | `json.RawMessage` | Objeto JSON livre indicando quais recursos e funcionalidades opcionais estão ativados na conta. |
| `Settings` | `*AccountSettings` | Configurações estruturadas que controlam o encerramento automático de conversas paradas. |
| `CustomAttributes` | `*AccountCustomAttributes` | Metadados estruturados da conta, incluindo porte da empresa, setor, fuso horário e situação da assinatura. |
| `CacheKeys` | `json.RawMessage` | Objeto JSON livre enviado pelo servidor com datas de atualização usadas para invalidar caches locais. |
| `LatestChatwootVersion` | `string` | Texto com a versão mais recente do Chatwoot disponível no servidor. |
| `SubscribedFeatures` | `json.RawMessage` | Lista em JSON com os recursos de plano ou edição corporativa liberados para a conta. |
| `CreatedAt` | `Timestamp` | Data e hora em que a conta foi criada no Chatwoot. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração registrada nos dados da conta. |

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
name := "Empresa Exemplo"
supportEmail := "suporte@example.com"
account, _, err := client.Account.Update(ctx, 1, chatwoot.AccountUpdate{
	Name:         &name,
	SupportEmail: &supportEmail,
})
if err != nil {
	return err
}
_ = account
```

