# MasterAccount (Brevo SDK para Go)

Gerencia subcontas, planos, créditos, usuários e chaves na conta principal corporativa da Brevo.

### MasterAccount.AssociateSubAccountIP

Associa um endereço IP dedicado da conta mestre a uma ou mais subcontas corporativas. Envia automaticamente o cabeçalho de chave de parceiro quando configurado no cliente.

**Quando usar:** Ao colocar uma nova subconta em produção e precisar direcionar os envios dela por um endereço IP dedicado da conta mestre.

**Rota da API:** `POST /corporate/subAccount/ip/associate`

```go
func (s *MasterAccountService) AssociateSubAccountIP(ctx context.Context, req AssociateSubAccountIPParams) (map[string]any, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.IDs` | `[]int64` | Sim | Lista de identificadores numéricos das subcontas que passarão a usar o IP informado. |
| `req.IP` | `string` | Sim | Endereço IP dedicado da conta mestre que será associado às subcontas. |

**Retorno:** `(map[string]any, *Response, error)`. Devolve o mapa de resultado da associação retornado pela Brevo, a resposta HTTP e um eventual erro.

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
out, _, err := client.MasterAccount.AssociateSubAccountIP(ctx, brevo.AssociateSubAccountIPParams{
	IP:  "203.0.113.10",
	IDs: []int64{101, 102},
})
if err != nil {
	return err
}
fmt.Println(out)
```

### MasterAccount.CreateGroup

Cria um novo grupo na conta mestre para organizar e administrar subcontas em conjunto.

**Quando usar:** Para separar subcontas por marca, unidade de negócio ou carteira de clientes sob um mesmo agrupamento administrativo.

**Rota da API:** `POST /corporate/group`

```go
func (s *MasterAccountService) CreateGroup(ctx context.Context, req CreateCorporateGroupParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GroupName` | `string` | Sim | Nome escolhido para identificar o novo grupo de subcontas. |
| `req.SubAccountIDs` | `[]int64` | Não | Lista opcional de identificadores numéricos de subcontas que já entram vinculadas ao grupo. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador textual do grupo criado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
out, _, err := client.MasterAccount.CreateGroup(ctx, brevo.CreateCorporateGroupParams{
	GroupName:     "Unidades Sul",
	SubAccountIDs: []int64{101, 102},
})
if err != nil {
	return err
}
fmt.Println(out.ID)
```

### MasterAccount.CreateSSOToken

Gera um token de acesso único (SSO) para autenticar um usuário administrador diretamente no painel da conta mestre.

**Quando usar:** Quando o painel interno da sua empresa oferece um botão para o administrador abrir a conta mestre sem informar login e senha novamente.

**Rota da API:** `POST /corporate/ssoToken`

```go
func (s *MasterAccountService) CreateSSOToken(ctx context.Context, req CorporateCreateSSOTokenParams) (SSOToken, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Email` | `string` | Sim | Endereço de e-mail do usuário administrador para o qual o token de acesso será gerado. |

**Retorno:** `(SSOToken, *Response, error)`. Devolve o token SSO gerado para acesso ao painel, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Token` | `Secret` | Token de sessão protegido por Secret, válido por 15 dias para autenticar o acesso administrativo. |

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
token, _, err := client.MasterAccount.CreateSSOToken(ctx, brevo.CorporateCreateSSOTokenParams{
	Email: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(token)
```

### MasterAccount.CreateSubAccount

Cria uma nova subconta vinculada à conta mestre corporativa, definindo empresa, e-mail, idioma, fuso horário e grupos opcionais.

**Quando usar:** No cadastro automático de um novo cliente ou filial que precisa de ambiente isolado dentro da estrutura corporativa.

**Rota da API:** `POST /corporate/subAccount`

```go
func (s *MasterAccountService) CreateSubAccount(ctx context.Context, req CorporateCreateSubAccountParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.CompanyName` | `string` | Sim | Nome da empresa ou organização dona da nova subconta. |
| `req.Email` | `string` | Sim | Endereço de e-mail principal do responsável pela subconta. |
| `req.GroupIDs` | `[]string` | Não | Lista opcional de identificadores de grupos aos quais a subconta será vinculada. |
| `req.Language` | `string` | Não | Código do idioma padrão da interface da subconta. |
| `req.Timezone` | `string` | Não | Fuso horário padrão configurado para a subconta. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador numérico da nova subconta criada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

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
out, _, err := client.MasterAccount.CreateSubAccount(ctx, brevo.CorporateCreateSubAccountParams{
	CompanyName: "Loja Exemplo Sul",
	Email:       "ana@example.com",
	Language:    "pt",
	Timezone:    "America/Sao_Paulo",
	GroupIDs:    []string{"grp-sul-01"},
})
if err != nil {
	return err
}
fmt.Println(out.ID)
```

### MasterAccount.CreateSubAccountAPIKey

Cria uma nova chave de API com controle de modo de acesso, validade e permissões granulares para uma subconta específica.

**Quando usar:** Para emitir credenciais com prazo de validade e escopo restrito destinadas a uma integração específica de uma subconta.

**Rota da API:** `POST /corporate/subAccount/{subAccountId}/key`

```go
func (s *MasterAccountService) CreateSubAccountAPIKey(ctx context.Context, subAccountID int64, req CorporateCreateSubAccountAPIKeyParams) (CorporateSubAccountAPIKey, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `subAccountID` | `int64` | Sim | Identificador numérico da subconta que receberá a nova chave de API. |
| `req.Name` | `string` | Sim | Nome único para identificar a chave de API dentro da subconta. |
| `req.ExpiryAt` | `string` | Não | Data e hora opcionais de expiração da chave de API. |
| `req.AccessMode` | `string` | Não | Modo de acesso da chave (como acesso total ou restrito a permissões específicas). |
| `req.Privileges.Resource` | `string` | Não | Recurso da API liberado em cada permissão granular quando a chave usa modo de acesso restrito. |
| `req.Privileges.Action` | `string` | Não | Ação permitida em cada permissão granular quando a chave usa modo de acesso restrito. |

**Retorno:** `(CorporateSubAccountAPIKey, *Response, error)`. Devolve os dados da chave de API criada para a subconta, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `Secret` | Valor secreto da chave de API utilizada para autenticação. |
| `Name` | `string` | Nome de identificação atribuído à chave de API. |
| `Identifier` | `*string` | Identificador alfanumérico de 6 caracteres usado como keyId nos endpoints de chaves. |
| `Status` | `string` | Situação atual da chave de API (por exemplo, ativa ou revogada). |
| `Email` | `*string` | Endereço de e-mail da conta que criou a chave de API. |
| `IsMCP` | `bool` | Indica se esta credencial é uma chave do tipo MCP. |
| `MCPKey` | `Secret` | Valor secreto da chave MCP, preenchido apenas para chaves do tipo MCP. |
| `CreatedDate` | `*string` | Data e hora em que a chave de API foi criada. |
| `UpdatedDate` | `*string` | Data e hora da última alteração feita na chave de API. |
| `LastUsedDate` | `*string` | Data e hora do último uso registrado para esta chave. |
| `ExpiryAt` | `*string` | Data e hora de expiração da chave, ou nulo quando a chave não expira. |
| `AccessMode` | `*string` | Modo de acesso configurado para a chave, preenchido quando há documento de privilégios. |
| `Privileges` | `[]CorporateSubAccountAPIKeyPrivilegeItem` | Lista de permissões da chave, preenchida apenas quando access_mode é restricted. |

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
key, _, err := client.MasterAccount.CreateSubAccountAPIKey(ctx, 101, brevo.CorporateCreateSubAccountAPIKeyParams{
	Name:       "integracao-erp",
	AccessMode: "restricted",
	ExpiryAt:   "2027-01-01T00:00:00Z",
	Privileges: []brevo.CorporateCreateSubAccountParamsPrivilegeItem{
		{Resource: "contacts", Action: "read"},
	},
})
if err != nil {
	return err
}
fmt.Println(key)
```

### MasterAccount.CreateSubAccountKey

Cria uma chave de API simples para uma subconta usando o identificador dela no corpo da requisição.

**Quando usar:** Logo após provisionar uma subconta, quando você precisa gerar uma credencial rápida para iniciar as chamadas autenticadas em nome dela.

**Rota da API:** `POST /corporate/subAccount/key`

```go
func (s *MasterAccountService) CreateSubAccountKey(ctx context.Context, req CorporateCreateSubAccountKeyParams) (CorporateCreateSubAccountKeyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ID` | `int64` | Sim | Identificador numérico da subconta para a qual a chave será criada. |
| `req.Name` | `string` | Sim | Nome escolhido para identificar a chave de API na subconta. |

**Retorno:** `(CorporateCreateSubAccountKeyResult, *Response, error)`. Devolve a chave de API gerada para a subconta, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `Secret` | Valor secreto da chave de API gerada para a subconta. |
| `Status` | `string` | Situação retornada pela API indicando o resultado da criação da chave. |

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
out, _, err := client.MasterAccount.CreateSubAccountKey(ctx, brevo.CorporateCreateSubAccountKeyParams{
	ID:   101,
	Name: "chave-principal",
})
if err != nil {
	return err
}
fmt.Println(out)
```

### MasterAccount.CreateSubAccountSSOToken

Gera um token de acesso único (SSO) para abrir o painel de uma subconta específica sem digitar senha novamente.

**Quando usar:** Para oferecer acesso direto ao painel de uma subconta a partir do seu portal SaaS, levando o usuário direto para a área desejada.

**Rota da API:** `POST /corporate/subAccount/ssoToken`

```go
func (s *MasterAccountService) CreateSubAccountSSOToken(ctx context.Context, req CorporateCreateSubAccountSSOTokenParams) (SSOToken, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Email` | `string` | Não | Endereço de e-mail do usuário dentro da organização da subconta. |
| `req.ID` | `int64` | Sim | Identificador numérico da subconta que será acessada. |
| `req.Target` | `string` | Não | Destino interno opcional no painel da Brevo para redirecionar após o login. |
| `req.URL` | `string` | Não | Endereço completo (URL) opcional para onde o usuário será levado depois de autenticado. |

**Retorno:** `(SSOToken, *Response, error)`. Devolve o token SSO gerado para acesso à subconta, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Token` | `Secret` | Token de sessão protegido por Secret, válido por 15 dias para autenticar o acesso administrativo. |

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
token, _, err := client.MasterAccount.CreateSubAccountSSOToken(ctx, brevo.CorporateCreateSubAccountSSOTokenParams{
	ID:     101,
	Email:  "ana@example.com",
	Target: "campaigns",
	URL:    "https://app.example.com/painel",
})
if err != nil {
	return err
}
fmt.Println(token)
```

### MasterAccount.DeleteGroup

Exclui permanentemente um grupo de subcontas da conta mestre. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Ao encerrar uma divisão comercial ou reorganizar a estrutura de grupos que não tem mais utilidade na conta mestre.

**Rota da API:** `DELETE /corporate/group/{id}`

```go
func (s *MasterAccountService) DeleteGroup(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual do grupo de subcontas que será excluído permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão do grupo e um eventual erro.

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
resp, err := client.MasterAccount.DeleteGroup(ctx, "grp-sul-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.DeleteSubAccount

Exclui permanentemente uma subconta da conta mestre corporativa. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** No desligamento definitivo de um cliente ou encerramento de uma filial que não deve mais existir na conta corporativa.

**Rota da API:** `DELETE /corporate/subAccount/{id}`

```go
func (s *MasterAccountService) DeleteSubAccount(ctx context.Context, id int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico da subconta que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da subconta e um eventual erro.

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
resp, err := client.MasterAccount.DeleteSubAccount(ctx, 101)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.DeleteSubAccountKey

Revoga e exclui permanentemente uma chave de API de uma subconta. Integrações que usam essa chave param de funcionar imediatamente; a ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Em rotação de credenciais ou resposta a vazamento, quando uma chave de subconta precisa ser invalidada na hora.

**Rota da API:** `DELETE /corporate/subAccount/{subAccountId}/key/{keyId}`

```go
func (s *MasterAccountService) DeleteSubAccountKey(ctx context.Context, subAccountID int64, keyID string) (CorporateDeleteSubAccountKeyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `subAccountID` | `int64` | Sim | Identificador numérico da subconta dona da chave de API. |
| `keyID` | `string` | Sim | Identificador textual da chave de API que será removida. |

**Retorno:** `(CorporateDeleteSubAccountKeyResult, *Response, error)`. Devolve a confirmação da exclusão da chave, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Indicação retornada pela API confirmando o resultado da exclusão da chave. |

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
out, _, err := client.MasterAccount.DeleteSubAccountKey(ctx, 101, "key-exemplo-01")
if err != nil {
	return err
}
fmt.Println(out)
```

### MasterAccount.DissociateSubAccountIP

Remove a associação de um endereço IP dedicado de uma ou mais subcontas corporativas.

**Quando usar:** Ao retirar uma subconta de um IP dedicado antes de migrá-la para outro endereço ou isolar a reputação de envio.

**Rota da API:** `PUT /corporate/subAccount/ip/dissociate`

```go
func (s *MasterAccountService) DissociateSubAccountIP(ctx context.Context, req DissociateSubAccountIPParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.IDs` | `[]int64` | Sim | Lista de identificadores numéricos das subcontas das quais o IP será desvinculado. |
| `req.IP` | `string` | Sim | Endereço IP dedicado que deixará de ficar associado às subcontas. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a desvinculação do IP e um eventual erro.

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
resp, err := client.MasterAccount.DissociateSubAccountIP(ctx, brevo.DissociateSubAccountIPParams{
	IP:  "203.0.113.10",
	IDs: []int64{101},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.Get

Consulta os dados gerais da conta mestre corporativa, incluindo saldo de créditos e informações de plano.

**Quando usar:** Para conferir o saldo total de créditos disponíveis na conta mestre antes de redistribuir cotas entre as subcontas.

**Rota da API:** `GET /corporate/masterAccount`

```go
func (s *MasterAccountService) Get(ctx context.Context) (CorporateGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(CorporateGetResult, *Response, error)`. Devolve os detalhes da conta mestre, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BillingInfo` | `*CorporateGetResultBillingInfo` | Informações de cobrança e endereço fiscal da conta master. |
| `CompanyName` | `string` | Nome da empresa cadastrada na conta master. |
| `CurrencyCode` | `string` | Código da moeda utilizada pela conta master. |
| `Email` | `string` | Endereço de e-mail principal da conta master. |
| `ID` | `int64` | Identificador numérico único da organização da conta master. |
| `PlanInfo` | `*CorporateGetResultPlanInfo` | Detalhes do plano contratado, recursos, preço e próxima cobrança. |
| `Timezone` | `string` | Fuso horário configurado para a conta master. |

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
account, _, err := client.MasterAccount.Get(ctx)
if err != nil {
	return err
}
fmt.Println(account)
```

### MasterAccount.GetGroup

Consulta os detalhes de um grupo específico da conta mestre, incluindo nome e subcontas vinculadas.

**Quando usar:** Antes de editar ou desvincular subcontas, para verificar quais unidades fazem parte de um grupo específico.

**Rota da API:** `GET /corporate/group/{id}`

```go
func (s *MasterAccountService) GetGroup(ctx context.Context, id string) (CorporateGetGroupResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual do grupo de subcontas que você deseja consultar. |

**Retorno:** `(CorporateGetGroupResult, *Response, error)`. Devolve os dados completos do grupo, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Group` | `*CorporateGetGroupResultGroup` | Informações cadastrais do grupo, como identificador, nome e data de criação. |
| `SubAccounts` | `[]CorporateGetGroupResultSubAccountItem` | Lista de subcontas vinculadas a este grupo. |
| `Users` | `[]CorporateGetGroupResultUserItem` | Lista de usuários administradores associados a este grupo. |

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
group, _, err := client.MasterAccount.GetGroup(ctx, "grp-sul-01")
if err != nil {
	return err
}
fmt.Println(group)
```

### MasterAccount.GetSubAccount

Consulta as informações completas de uma subconta, incluindo plano, créditos alocados e recursos ativos.

**Quando usar:** Para exibir no seu painel administrativo o consumo de créditos, o plano contratado e os módulos ligados de um cliente específico.

**Rota da API:** `GET /corporate/subAccount/{id}`

```go
func (s *MasterAccountService) GetSubAccount(ctx context.Context, id int64) (CorporateGetSubAccountResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico da subconta que você deseja consultar. |

**Retorno:** `(CorporateGetSubAccountResult, *Response, error)`. Devolve os detalhes da subconta solicitada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CompanyName` | `string` | Nome da empresa da subconta. |
| `Email` | `string` | Endereço de e-mail da organização da subconta. |
| `Groups` | `[]CorporateListInvitedUsersResultUserItemGroups` | Lista de grupos corporativos aos quais a subconta pertence. |
| `Name` | `string` | Nome do usuário principal da subconta. |
| `PlanInfo` | `*CorporateGetSubAccountResultPlanInfo` | Informações sobre o plano, créditos e recursos atribuídos à subconta. |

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
sub, _, err := client.MasterAccount.GetSubAccount(ctx, 101)
if err != nil {
	return err
}
fmt.Println(sub)
```

### MasterAccount.GetSubAccountKey

Consulta os metadados, o status e as permissões de uma chave de API específica de uma subconta.

**Quando usar:** Para auditar validade, situação e permissões concedidas a uma credencial já cadastrada em determinada subconta.

**Rota da API:** `GET /corporate/subAccount/{subAccountId}/key/{keyId}`

```go
func (s *MasterAccountService) GetSubAccountKey(ctx context.Context, subAccountID int64, keyID string) (CorporateSubAccountAPIKey, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `subAccountID` | `int64` | Sim | Identificador numérico da subconta dona da chave. |
| `keyID` | `string` | Sim | Identificador textual da chave de API que você deseja consultar. |

**Retorno:** `(CorporateSubAccountAPIKey, *Response, error)`. Devolve os detalhes da chave de API solicitada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `Secret` | Valor secreto da chave de API utilizada para autenticação. |
| `Name` | `string` | Nome de identificação atribuído à chave de API. |
| `Identifier` | `*string` | Identificador alfanumérico de 6 caracteres usado como keyId nos endpoints de chaves. |
| `Status` | `string` | Situação atual da chave de API (por exemplo, ativa ou revogada). |
| `Email` | `*string` | Endereço de e-mail da conta que criou a chave de API. |
| `IsMCP` | `bool` | Indica se esta credencial é uma chave do tipo MCP. |
| `MCPKey` | `Secret` | Valor secreto da chave MCP, preenchido apenas para chaves do tipo MCP. |
| `CreatedDate` | `*string` | Data e hora em que a chave de API foi criada. |
| `UpdatedDate` | `*string` | Data e hora da última alteração feita na chave de API. |
| `LastUsedDate` | `*string` | Data e hora do último uso registrado para esta chave. |
| `ExpiryAt` | `*string` | Data e hora de expiração da chave, ou nulo quando a chave não expira. |
| `AccessMode` | `*string` | Modo de acesso configurado para a chave, preenchido quando há documento de privilégios. |
| `Privileges` | `[]CorporateSubAccountAPIKeyPrivilegeItem` | Lista de permissões da chave, preenchida apenas quando access_mode é restricted. |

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
key, _, err := client.MasterAccount.GetSubAccountKey(ctx, 101, "key-exemplo-01")
if err != nil {
	return err
}
fmt.Println(key)
```

### MasterAccount.GetUserPermissions

Verifica quais permissões e recursos um usuário administrador possui na conta mestre.

**Quando usar:** Em revisões de segurança, para conferir o que um administrador pode visualizar ou alterar na conta corporativa.

**Rota da API:** `GET /corporate/user/{email}/permissions`

```go
func (s *MasterAccountService) GetUserPermissions(ctx context.Context, email string) (CorporateGetUserPermissionsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `email` | `string` | Sim | Endereço de e-mail do usuário administrador cujas permissões serão consultadas. |

**Retorno:** `(CorporateGetUserPermissionsResult, *Response, error)`. Devolve o conjunto de permissões do usuário administrador, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Email` | `string` | Endereço de e-mail do usuário administrador consultado. |
| `FeatureAccess` | `CorporateListInvitedUsersUserItemFeatureAccess` | Permissões granulares concedidas ao usuário para cada funcionalidade da conta master. |
| `Groups` | `[]CorporateListInvitedUsersResultUserItemGroups` | Lista de grupos de subcontas aos quais o usuário tem acesso. |
| `Status` | `string` | Situação atual do convite ou cadastro do usuário administrador. |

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
perms, _, err := client.MasterAccount.GetUserPermissions(ctx, "ana@example.com")
if err != nil {
	return err
}
fmt.Println(perms)
```

### MasterAccount.InviteUser

Envia um convite por e-mail para adicionar um novo usuário administrador à conta mestre com as permissões definidas. Esta ação envia um e-mail real ao convidado e não tem nova tentativa automática.

**Quando usar:** Ao incluir um novo membro da equipe de operações ou suporte com acesso controlado a grupos e recursos da conta mestre.

**Rota da API:** `POST /corporate/user/invitation/send`

```go
func (s *MasterAccountService) InviteUser(ctx context.Context, req CorporateInviteUserParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AllFeaturesAccess` | `bool` | Sim | Quando verdadeiro, libera acesso completo a todos os recursos administrativos para o usuário convidado. |
| `req.Email` | `string` | Sim | Endereço de e-mail da pessoa que receberá o convite para administrar a organização. |
| `req.GroupIDs` | `[]string` | Não | Lista opcional de identificadores dos grupos de subcontas aos quais o usuário terá acesso. |
| `req.Privileges.Feature` | `string` | Não | Nome do recurso administrativo configurado na lista de permissões. |
| `req.Privileges.Permissions` | `[]string` | Não | Lista de ações autorizadas para o recurso administrativo informado. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador do convite enviado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
out, _, err := client.MasterAccount.InviteUser(ctx, brevo.CorporateInviteUserParams{
	Email:             "carla@example.com",
	AllFeaturesAccess: false,
	GroupIDs:          []string{"grp-sul-01"},
	Privileges: []brevo.CorporateInviteUserParamsPrivilegeItem{
		{Feature: "user_management", Permissions: []string{"create", "edit"}},
	},
})
if err != nil {
	return err
}
fmt.Println(out.ID)
```

### MasterAccount.ListGroups

Lista todos os grupos de subcontas criados na conta mestre.

**Quando usar:** Para montar um seletor de grupos ou mapear como as subcontas estão distribuídas na estrutura corporativa.

**Rota da API:** `GET /corporate/groups`

```go
func (s *MasterAccountService) ListGroups(ctx context.Context) ([]CorporateListGroupsResultItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]CorporateListGroupsResultItem, *Response, error)`. Devolve a lista de grupos da conta mestre, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GroupName` | `string` | Nome do grupo que reúne subcontas na conta master. |
| `ID` | `string` | Identificador único do grupo de subcontas. |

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
groups, _, err := client.MasterAccount.ListGroups(ctx)
if err != nil {
	return err
}
fmt.Println(len(groups))
```

### MasterAccount.ListIPs

Lista todos os endereços IP dedicados disponíveis na conta mestre corporativa.

**Quando usar:** Para descobrir quais IPs dedicados estão livres ou ativos na conta mestre antes de atribuir um deles a uma subconta.

**Rota da API:** `GET /corporate/ip`

```go
func (s *MasterAccountService) ListIPs(ctx context.Context) ([]CorporateListIPsResultItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]CorporateListIPsResultItem, *Response, error)`. Devolve a lista de IPs da conta mestre, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Domain` | `string` | Domínio configurado para envio associado a este endereço IP. |
| `IP` | `string` | Endereço IP dedicado pertencente à conta corporativa. |
| `Transactional` | `bool` | Indica se este endereço IP é utilizado para envios de e-mails transacionais. |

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
ips, _, err := client.MasterAccount.ListIPs(ctx)
if err != nil {
	return err
}
fmt.Println(len(ips))
```

### MasterAccount.ListInvitedUsers

Lista os usuários administradores da conta mestre, podendo filtrar por tipo ou situação do convite.

**Quando usar:** Para acompanhar convites pendentes e administradores ativos da conta corporativa em rotinas de governança de acesso.

**Rota da API:** `GET /corporate/invited/users`

```go
func (s *MasterAccountService) ListInvitedUsers(ctx context.Context, opts *CorporateListInvitedUsersOptions) (CorporateListInvitedUsersResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Type` | `string` | Não | Filtro opcional pelo tipo ou status dos usuários administradores listados. |
| `opts.Offset` | `*int64` | Não | Número de registros a pular a partir do início da lista para paginação. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de usuários retornados por página na consulta. |

**Retorno:** `(CorporateListInvitedUsersResult, *Response, error)`. Devolve a lista de usuários administradores e convidados, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Users` | `[]CorporateListInvitedUsersResultUserItem` | Lista de usuários administradores encontrados na conta corporativa. |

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
limit := int64(25)
out, _, err := client.MasterAccount.ListInvitedUsers(ctx, &brevo.CorporateListInvitedUsersOptions{
	Type:  "all",
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(out)
```

### MasterAccount.ListSubAccountKeys

Lista todas as chaves de API cadastradas em uma subconta específica.

**Quando usar:** Em auditorias de integração de uma subconta, para conferir todas as chaves ativas e identificar credenciais antigas.

**Rota da API:** `GET /corporate/subAccount/{subAccountId}/key`

```go
func (s *MasterAccountService) ListSubAccountKeys(ctx context.Context, subAccountID int64) (CorporateSubAccountAPIKeyList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `subAccountID` | `int64` | Sim | Identificador numérico da subconta cujas chaves de API serão listadas. |

**Retorno:** `(CorporateSubAccountAPIKeyList, *Response, error)`. Devolve a relação de chaves de API da subconta, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Keys` | `[]CorporateSubAccountAPIKey` | Lista com os detalhes de cada chave de API da subconta. |
| `Count` | `int64` | Quantidade de chaves de API retornadas na resposta. |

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
keys, _, err := client.MasterAccount.ListSubAccountKeys(ctx, 101)
if err != nil {
	return err
}
fmt.Println(keys)
```

### MasterAccount.ListSubAccounts

Lista todas as subcontas vinculadas à conta mestre corporativa.

**Quando usar:** Para sincronizar o cadastro de subcontas da Brevo com a base interna de clientes da sua aplicação.

**Rota da API:** `GET /corporate/subAccount`

```go
func (s *MasterAccountService) ListSubAccounts(ctx context.Context, opts *CorporateListSubAccountsOptions) (CorporateListSubAccountsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Offset` | `*int64` | Não | Deslocamento inicial de registros usado para navegar entre páginas da listagem. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de subcontas retornadas em uma página da resposta. |

**Retorno:** `(CorporateListSubAccountsResult, *Response, error)`. Devolve a lista de subcontas com a contagem total, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de subcontas cadastradas na conta master. |
| `SubAccounts` | `[]CorporateListSubAccountsResultSubAccountItem` | Lista de subcontas retornadas nesta consulta. |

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
limit := int64(50)
offset := int64(0)
out, _, err := client.MasterAccount.ListSubAccounts(ctx, &brevo.CorporateListSubAccountsOptions{
	Limit:  &limit,
	Offset: &offset,
})
if err != nil {
	return err
}
fmt.Println(out)
```

### MasterAccount.ManageUserInvitation

Reenvia ou cancela um convite pendente de usuário administrador na conta mestre. Dependendo da ação escolhida, pode enviar um novo e-mail ao convidado ou revogar o convite; não tem nova tentativa automática.

**Quando usar:** Quando um convidado não recebeu o e-mail de acesso e precisa de reenvio, ou quando o convite foi enviado para o endereço errado e deve ser cancelado.

**Rota da API:** `PUT /corporate/user/invitation/{action}/{email}`

```go
func (s *MasterAccountService) ManageUserInvitation(ctx context.Context, action string, email string) (MessageResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `action` | `string` | Sim | Ação que será aplicada ao convite pendente (como reenviar ou cancelar). |
| `email` | `string` | Sim | Endereço de e-mail do usuário administrador cujo convite será gerenciado. |

**Retorno:** `(MessageResult, *Response, error)`. Devolve uma mensagem de confirmação da operação, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Texto informativo devolvido pela API confirmando o resultado da operação. |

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
out, _, err := client.MasterAccount.ManageUserInvitation(ctx, "resend", "carla@example.com")
if err != nil {
	return err
}
fmt.Println(out)
```

### MasterAccount.RevokeUser

Revoga permanentemente o acesso de um usuário administrador à conta mestre. Esta ação não pode ser desfeita sem um novo convite e não tem nova tentativa automática.

**Quando usar:** No desligamento de um colaborador ou troca de função, para remover imediatamente o acesso administrativo dele à conta mestre.

**Rota da API:** `DELETE /corporate/user/revoke/{email}`

```go
func (s *MasterAccountService) RevokeUser(ctx context.Context, email string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `email` | `string` | Sim | Endereço de e-mail do usuário administrador que perderá o acesso. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a revogação do acesso e um eventual erro.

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
resp, err := client.MasterAccount.RevokeUser(ctx, "carla@example.com")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.ToggleSubAccountApps

Ativa ou desativa aplicativos e módulos específicos dentro de uma subconta corporativa.

**Quando usar:** Ao liberar ou restringir recursos como automação, campanhas ou e-mail transacional conforme o plano contratado pela subconta.

**Rota da API:** `PUT /corporate/subAccount/{id}/applications/toggle`

```go
func (s *MasterAccountService) ToggleSubAccountApps(ctx context.Context, id int64, req CorporateToggleSubAccountAppsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico da subconta que terá os aplicativos ligados ou desligados. |
| `req.Analytics` | `*bool` | Não | Ativa ou desativa o módulo de análises e relatórios na subconta. |
| `req.Automation` | `*bool` | Não | Ativa ou desativa o módulo de automação de marketing na subconta. |
| `req.Conversations` | `*bool` | Não | Ativa ou desativa o módulo de conversas e atendimento na subconta. |
| `req.CRM` | `*bool` | Não | Ativa ou desativa o módulo de CRM de vendas na subconta. |
| `req.EmailCampaigns` | `*bool` | Não | Ativa ou desativa o módulo de campanhas de e-mail na subconta. |
| `req.FacebookAds` | `*bool` | Não | Ativa ou desativa o módulo de anúncios do Facebook na subconta. |
| `req.Inbox` | `*bool` | Não | Ativa ou desativa o módulo de caixa de entrada (não aplicável em contas ENTv2). |
| `req.LandingPages` | `*bool` | Não | Ativa ou desativa o módulo de páginas de destino na subconta. |
| `req.Meetings` | `*bool` | Não | Ativa ou desativa o módulo de agendamento de reuniões na subconta. |
| `req.SMSCampaigns` | `*bool` | Não | Ativa ou desativa o módulo de campanhas de SMS na subconta. |
| `req.TransactionalEmails` | `*bool` | Não | Ativa ou desativa o envio de e-mails transacionais na subconta. |
| `req.TransactionalSMS` | `*bool` | Não | Ativa ou desativa o envio de SMS transacional na subconta. |
| `req.WebPush` | `*bool` | Não | Ativa ou desativa o módulo de notificações Web Push na subconta. |
| `req.WhatsApp` | `*bool` | Não | Ativa ou desativa o módulo de campanhas de WhatsApp na subconta. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização dos aplicativos da subconta e um eventual erro.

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
enabled := true
disabled := false
resp, err := client.MasterAccount.ToggleSubAccountApps(ctx, 101, brevo.CorporateToggleSubAccountAppsParams{
	EmailCampaigns:      &enabled,
	TransactionalEmails: &enabled,
	FacebookAds:         &disabled,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.UnlinkGroupSubAccounts

Remove o vínculo de uma ou mais subcontas com um grupo da conta mestre, sem excluir as subcontas em si.

**Quando usar:** Ao transferir uma subconta para outra carteira sem apagar a conta do cliente nem interromper os envios dela.

**Rota da API:** `PUT /corporate/group/unlink/{groupId}/subAccounts`

```go
func (s *MasterAccountService) UnlinkGroupSubAccounts(ctx context.Context, groupID string, req CorporateUnlinkGroupSubAccountsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `groupID` | `string` | Sim | Identificador textual do grupo do qual as subcontas serão desvinculadas. |
| `req.SubAccountIDs` | `[]int64` | Sim | Lista de identificadores numéricos das subcontas que sairão do grupo. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a remoção do vínculo e um eventual erro.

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
resp, err := client.MasterAccount.UnlinkGroupSubAccounts(ctx, "grp-sul-01", brevo.CorporateUnlinkGroupSubAccountsParams{
	SubAccountIDs: []int64{101},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.UpdateGroup

Atualiza o nome e a lista de subcontas vinculadas a um grupo existente na conta mestre.

**Quando usar:** Para renomear um grupo administrativo ou redefinir quais subcontas pertencem a ele após uma reestruturação.

**Rota da API:** `PUT /corporate/group/{id}`

```go
func (s *MasterAccountService) UpdateGroup(ctx context.Context, id string, req UpdateCorporateGroupParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual do grupo que será atualizado. |
| `req.GroupName` | `string` | Não | Novo nome atribuído ao grupo de subcontas. |
| `req.SubAccountIDs` | `[]int64` | Não | Lista atualizada de identificadores numéricos das subcontas pertencentes ao grupo. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização do grupo e um eventual erro.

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
resp, err := client.MasterAccount.UpdateGroup(ctx, "grp-sul-01", brevo.UpdateCorporateGroupParams{
	GroupName:     "Unidades Sul e Sudeste",
	SubAccountIDs: []int64{101, 102, 103},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.UpdateSubAccountKey

Atualiza nome, validade, status, modo de acesso ou permissões de uma chave de API existente de uma subconta.

**Quando usar:** Para prorrogar a validade, renomear, pausar ou ajustar os privilégios de uma chave de subconta sem precisar gerar outra.

**Rota da API:** `PUT /corporate/subAccount/{subAccountId}/key/{keyId}`

```go
func (s *MasterAccountService) UpdateSubAccountKey(ctx context.Context, subAccountID int64, keyID string, req CorporateUpdateSubAccountKeyParams) (CorporateSubAccountAPIKey, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `subAccountID` | `int64` | Sim | Identificador numérico da subconta dona da chave. |
| `keyID` | `string` | Sim | Identificador textual da chave de API que será alterada. |
| `req.Name` | `string` | Não | Novo nome único da chave dentro da subconta. |
| `req.ExpiryAt` | `string` | Não | Nova data e hora de expiração da chave, dentro da janela de 7 a 365 dias a partir de agora. |
| `req.AccessMode` | `string` | Não | Novo modo de acesso da chave (como total ou restrito). |
| `req.Privileges.Resource` | `string` | Não | Recurso da API autorizado em cada permissão granular, aplicado apenas quando o modo de acesso é enviado. |
| `req.Privileges.Action` | `string` | Não | Ação autorizada em cada permissão granular, aplicada apenas quando o modo de acesso é enviado. |
| `req.Status` | `string` | Não | Novo status operacional da chave de API (por exemplo, ativa ou desativada). |

**Retorno:** `(CorporateSubAccountAPIKey, *Response, error)`. Devolve os dados atualizados da chave de API da subconta, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `Secret` | Valor secreto da chave de API utilizada para autenticação. |
| `Name` | `string` | Nome de identificação atribuído à chave de API. |
| `Identifier` | `*string` | Identificador alfanumérico de 6 caracteres usado como keyId nos endpoints de chaves. |
| `Status` | `string` | Situação atual da chave de API (por exemplo, ativa ou revogada). |
| `Email` | `*string` | Endereço de e-mail da conta que criou a chave de API. |
| `IsMCP` | `bool` | Indica se esta credencial é uma chave do tipo MCP. |
| `MCPKey` | `Secret` | Valor secreto da chave MCP, preenchido apenas para chaves do tipo MCP. |
| `CreatedDate` | `*string` | Data e hora em que a chave de API foi criada. |
| `UpdatedDate` | `*string` | Data e hora da última alteração feita na chave de API. |
| `LastUsedDate` | `*string` | Data e hora do último uso registrado para esta chave. |
| `ExpiryAt` | `*string` | Data e hora de expiração da chave, ou nulo quando a chave não expira. |
| `AccessMode` | `*string` | Modo de acesso configurado para a chave, preenchido quando há documento de privilégios. |
| `Privileges` | `[]CorporateSubAccountAPIKeyPrivilegeItem` | Lista de permissões da chave, preenchida apenas quando access_mode é restricted. |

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
key, _, err := client.MasterAccount.UpdateSubAccountKey(ctx, 101, "key-exemplo-01", brevo.CorporateUpdateSubAccountKeyParams{
	Name:       "integracao-erp-v2",
	AccessMode: "restricted",
	Status:     "active",
	Privileges: []brevo.CorporateUpdateSubAccountParamsPrivilegeItem{
		{Resource: "contacts", Action: "read"},
	},
})
if err != nil {
	return err
}
fmt.Println(key)
```

### MasterAccount.UpdateSubAccountPlan

Altera os créditos e limites de recursos alocados no plano de uma subconta. Esta ação movimenta créditos da conta mestre e altera diretamente a capacidade contratada da subconta.

**Quando usar:** Após um upgrade, recarga mensal ou ajuste de franquia de um cliente específico, para atualizar créditos e limites dele.

**Rota da API:** `PUT /corporate/subAccount/{id}/plan`

```go
func (s *MasterAccountService) UpdateSubAccountPlan(ctx context.Context, id int64, req CorporateUpdateSubAccountPlanParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `int64` | Sim | Identificador numérico da subconta que terá o plano e os créditos ajustados. |
| `req.Credits.Email` | `*int64` | Não | Quantidade de créditos de e-mail alocados para a subconta (use -1 para ilimitado somente em planos ENTv2). |
| `req.Credits.ExternalFeeds` | `Decimal` | Não | Créditos de feeds externos alocados para a subconta (valores 0 ou 1, disponível somente em planos ENTv2). |
| `req.Credits.SMS` | `Decimal` | Não | Quantidade de créditos de SMS alocados para a subconta (use -1 para ilimitado somente em planos ENTv2). |
| `req.Credits.WhatsApp` | `Decimal` | Não | Quantidade de créditos de WhatsApp alocados para a subconta (use -1 para ilimitado somente em planos ENTv2). |
| `req.Credits.WpSubscribers` | `*int64` | Não | Quantidade de créditos de Web Push alocados para a subconta (valores 0 ou -1, disponível somente em planos ENT-v2). |
| `req.Features.Inbox` | `*int64` | Não | Quantidade de caixas de entrada liberadas para a subconta (não exigido em planos ENTv2). |
| `req.Features.LandingPage` | `*int64` | Não | Quantidade de páginas de destino liberadas para a subconta. |
| `req.Features.SalesUsers` | `*int64` | Não | Quantidade de usuários de vendas e atendimento liberados (disponível somente em planos ENT-v2). |
| `req.Features.Users` | `*int64` | Não | Quantidade de usuários com acesso simultâneo (multiusuários) liberados para a subconta. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização do plano e dos créditos da subconta, e um eventual erro.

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
emailCredits := int64(50000)
users := int64(5)
resp, err := client.MasterAccount.UpdateSubAccountPlan(ctx, 101, brevo.CorporateUpdateSubAccountPlanParams{
	Credits: &brevo.CorporateUpdateSubAccountPlanParamsCredits{
		Email: &emailCredits,
		SMS:   brevo.Decimal("1000"),
	},
	Features: &brevo.CorporateUpdateSubAccountPlanParamsFeatures{
		Users: &users,
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.UpdateSubAccountsPlan

Altera em lote os créditos e limites de recursos de várias subcontas de uma só vez. Esta ação movimenta créditos da conta mestre e altera a capacidade contratada de todas as subcontas informadas.

**Quando usar:** Em viradas de ciclo ou reajustes coletivos de franquia, para aplicar a mesma cota de créditos e recursos a várias subcontas de uma vez.

**Rota da API:** `PUT /corporate/subAccounts/plan`

```go
func (s *MasterAccountService) UpdateSubAccountsPlan(ctx context.Context, req CorporateUpdateSubAccountsPlanParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Credits.Email` | `*int64` | Não | Quantidade de créditos de e-mail aplicada às subcontas selecionadas (use -1 para ilimitado somente em planos ENTv2). |
| `req.Credits.ExternalFeeds` | `Decimal` | Não | Créditos de feeds externos aplicados às subcontas selecionadas (valores 0 ou 1, disponível somente em planos ENTv2). |
| `req.Credits.SMS` | `Decimal` | Não | Quantidade de créditos de SMS aplicada às subcontas selecionadas (use -1 para ilimitado somente em planos ENTv2). |
| `req.Credits.WhatsApp` | `Decimal` | Não | Quantidade de créditos de WhatsApp aplicada às subcontas selecionadas (use -1 para ilimitado somente em planos ENTv2). |
| `req.Credits.WpSubscribers` | `*int64` | Não | Quantidade de créditos de Web Push aplicada às subcontas selecionadas (valores 0 ou -1, disponível somente em planos ENT-v2). |
| `req.Features.LandingPage` | `*int64` | Não | Quantidade de páginas de destino liberadas para as subcontas selecionadas. |
| `req.Features.SalesUsers` | `*int64` | Não | Quantidade de usuários de vendas e atendimento liberados (disponível somente em planos ENT-v2). |
| `req.Features.Users` | `*int64` | Não | Quantidade de usuários com acesso simultâneo (multiusuários) liberados para as subcontas selecionadas. |
| `req.SubAccountIDs` | `[]int64` | Não | Lista de identificadores numéricos das subcontas que receberão a atualização de plano e créditos. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização em lote dos planos e um eventual erro.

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
emailCredits := int64(20000)
users := int64(3)
resp, err := client.MasterAccount.UpdateSubAccountsPlan(ctx, brevo.CorporateUpdateSubAccountsPlanParams{
	SubAccountIDs: []int64{101, 102},
	Credits: &brevo.CorporateUpdateSubAccountsPlanParamsCredits{
		Email: &emailCredits,
	},
	Features: &brevo.CorporateUpdateSubAccountsPlanParamsFeatures{
		Users: &users,
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MasterAccount.UpdateUserPermissions

Altera as permissões de acesso de um usuário administrador existente na conta mestre.

**Quando usar:** Quando um administrador muda de equipe ou assume novas responsabilidades e precisa ampliar ou reduzir o alcance na conta mestre.

**Rota da API:** `PUT /corporate/user/{email}/permissions`

```go
func (s *MasterAccountService) UpdateUserPermissions(ctx context.Context, email string, req CorporateUpdateUserPermissionsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `email` | `string` | Sim | Endereço de e-mail do usuário administrador que terá as permissões atualizadas. |
| `req.AllFeaturesAccess` | `bool` | Sim | Quando verdadeiro, concede acesso total a todos os recursos administrativos para este usuário. |
| `req.Privileges.Feature` | `string` | Não | Nome do recurso administrativo incluído na regra de permissão. |
| `req.Privileges.Permissions` | `[]string` | Não | Lista de ações autorizadas para o recurso administrativo informado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a mudança de permissões e um eventual erro.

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
resp, err := client.MasterAccount.UpdateUserPermissions(ctx, "ana@example.com", brevo.CorporateUpdateUserPermissionsParams{
	AllFeaturesAccess: false,
	Privileges: []brevo.CorporateUpdateUserParamsPrivilegeItem{
		{Feature: "sub_organization_groups", Permissions: []string{"create", "edit"}},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

