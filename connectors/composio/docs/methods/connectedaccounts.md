# ConnectedAccounts (Composio SDK para Go)

Ciclo de vida das contas conectadas pelos usuários finais: criação, link de conexão, conclusão OAuth, renovação, revogação e exclusão.

### ConnectedAccounts.All

Percorre automaticamente todas as páginas de contas conectadas que atendem aos filtros.

**Quando usar:** Use para auditar ou sincronizar todas as conexões de usuários sem controlar o cursor manualmente.

**Rota da API:** Iterador local que chama ConnectedAccounts.List página a página até o fim.

```go
func (s *ConnectedAccountsService) All(ctx context.Context, opts *ConnectedAccountListOptions) iter.Seq2[ConnectedAccountSummary, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlugs` | `[]string` | Não | Lista de slugs de toolkits para filtrar. |
| `opts.Statuses` | `[]string` | Não | Propriedade statuses usada no objeto ConnectedAccountListOptions da API Composio. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.UserIDs` | `[]string` | Não | Lista de identificadores de usuários finais. |
| `opts.AuthConfigIDs` | `[]string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.ConnectedAccountIDs` | `[]string` | Não | Lista de identificadores de contas conectadas. |
| `opts.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `opts.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `opts.AccountType` | `string` | Não | Tipo de conta no provedor externo (como produção ou sandbox). |

**Retorno:** `iter.Seq2[ConnectedAccountSummary, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma conta conectada por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
for acc, err := range client.ConnectedAccounts.All(ctx, &composio.ConnectedAccountListOptions{ToolkitSlugs: []string{"gmail"}}) {
	if err != nil {
		return err
	}
	fmt.Println(acc.ID, acc.Status)
}
```

### ConnectedAccounts.CompleteAuth

Conclui o fluxo de autenticação de uma conta conectada a partir da URI de sessão recebida. Não repete automaticamente.

**Quando usar:** Use ao finalizar um fluxo de autenticação iniciado por sessão externa.

**Rota da API:** `POST /api/v3.1/connected_accounts/complete_auth`

```go
func (s *ConnectedAccountsService) CompleteAuth(ctx context.Context, in CompleteAuthRequest) (CompleteAuthResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.SessionURI` | `string` | Sim | URI de sessão retornada no fluxo de autenticação externa. |
| `in.UserID` | `string` | Sim | Identificador do usuário final na sua aplicação. |

**Retorno:** `(CompleteAuthResponse, *Response, error)`. Devolve o resultado da conclusão da autenticação (CompleteAuthResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectedAccountID` | `string` | Identificador da conta conectada que fornecerá credenciais. |
| `ToolkitSlug` | `string` | Slug identificador do toolkit (por exemplo, gmail ou slack). |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.CompleteAuth(ctx, composio.CompleteAuthRequest{
	SessionURI: "https://example.com/session/abc",
	UserID:     "user-001",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### ConnectedAccounts.Create

Inicia ou registra uma nova conta conectada para um usuário usando uma configuração de autenticação. Não repete automaticamente.

**Quando usar:** Use quando quiser criar diretamente uma conexão OAuth ou por chave de API para um usuário.

**Rota da API:** `POST /api/v3.1/connected_accounts`

```go
func (s *ConnectedAccountsService) Create(ctx context.Context, in ConnectedAccountCreateRequest) (ConnectedAccountCreateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.AuthConfig.ID` | `string` | Não | Identificador único do registro na Composio. |
| `in.Connection.Alias` | `string` | Não | Apelido amigável atribuído à conta conectada. |
| `in.Connection.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.Connection.Data` | `json.RawMessage` | Não | Carga útil de dados retornada pela API ou pela ferramenta. |
| `in.Connection.DeprecatedIsV1Rerouted` | `*bool` | Não | Propriedade deprecated is v1 rerouted usada no objeto ConnectedAccountCreateRequestConnection da API Composio. |
| `in.Connection.Experimental.AccountType` | `string` | Não | Tipo de conta no provedor externo (como produção ou sandbox). |
| `in.Connection.Experimental.ACLConfigForShared.AllowAllUsers` | `*bool` | Não | Sinalizador booleano que controla allow all users em ConnectedAccountCreateRequestForShared. |
| `in.Connection.Experimental.ACLConfigForShared.AllowedUserIDs` | `[]string` | Não | Identificação de allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.Connection.Experimental.ACLConfigForShared.NotAllowedUserIDs` | `[]string` | Não | Identificação de not allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.Connection.RedirectURI` | `string` | Não | Endereço de redirect configurado em ConnectedAccountCreateRequestConnection. |
| `in.Connection.State.AuthScheme` | `string` | Sim | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.Connection.State.Val.Companydomain` | `string` | Não | Domínio corporativo usado em provedores multi-tenant. |
| `in.Connection.State.Val.AccountID` | `string` | Não | Identificador da conta no provedor externo. |
| `in.Connection.State.Val.AccountURL` | `string` | Não | Endereço web da conta no provedor externo. |
| `in.Connection.State.Val.APIURL` | `string` | Não | Endereço principal da API do provedor externo. |
| `in.Connection.State.Val.AuthURI` | `string` | Não | Endereço de auth configurado em ConnectedAccountCreateRequestStateVal. |
| `in.Connection.State.Val.BaseURL` | `string` | Não | Endereço base HTTPS da API do provedor. |
| `in.Connection.State.Val.BorneoDashboardURL` | `string` | Não | Endereço do painel Borneo usado em integrações específicas. |
| `in.Connection.State.Val.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.Connection.State.Val.CallbackURLAlt` | `string` | Não | Propriedade callback url alt usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.ConsumerKey` | `string` | Não | Chave de consumidor OAuth 1.0. |
| `in.Connection.State.Val.Dc` | `string` | Não | Sigla do datacenter do provedor (como us1 ou eu1). |
| `in.Connection.State.Val.DisplayName` | `string` | Não | Nome amigável exibido na interface para o usuário. |
| `in.Connection.State.Val.Domain` | `string` | Não | Domínio personalizado da conta ou instância no provedor externo. |
| `in.Connection.State.Val.Error` | `string` | Não | Descrição do erro ocorrido, quando a execução falha. |
| `in.Connection.State.Val.ErrorDescription` | `string` | Não | Propriedade error description usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.ExpiredAt` | `string` | Não | Registro temporal de expired at em ConnectedAccountCreateRequestStateVal. |
| `in.Connection.State.Val.Extension` | `string` | Não | Extensão ou sufixo de domínio do provedor. |
| `in.Connection.State.Val.FormAPIBaseURL` | `string` | Não | Endereço base da API de formulários do provedor. |
| `in.Connection.State.Val.InstanceEndpoint` | `string` | Não | Endereço da instância no provedor externo. |
| `in.Connection.State.Val.InstanceName` | `string` | Não | Nome da instância no provedor externo. |
| `in.Connection.State.Val.OAuthToken` | `Secret` | Não | Token OAuth 1.0/2.0 protegido em Secret. |
| `in.Connection.State.Val.OAuthTokenSecret` | `Secret` | Não | Segredo do token OAuth 1.0 protegido em Secret. |
| `in.Connection.State.Val.OAuthVerifier` | `string` | Não | Propriedade o auth verifier usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.ProxyPassword` | `Secret` | Não | Propriedade proxy password usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.ProxyUsername` | `string` | Não | Propriedade proxy username usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.RedirectURL` | `string` | Não | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `in.Connection.State.Val.Region` | `string` | Não | Região geográfica ou datacenter da conta no provedor externo. |
| `in.Connection.State.Val.ServerLocation` | `string` | Não | Propriedade server location usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.Shop` | `string` | Não | Propriedade shop usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.SiteName` | `string` | Não | Propriedade site name usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.Status` | `string` | Sim | Situação operacional atual do recurso. |
| `in.Connection.State.Val.Subdomain` | `string` | Não | Subdomínio da conta no provedor externo. |
| `in.Connection.State.Val.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `in.Connection.State.Val.YourDomain` | `string` | Não | Propriedade your domain usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.State.Val.YourServer` | `string` | Não | Propriedade your server usada no objeto ConnectedAccountCreateRequestStateVal da API Composio. |
| `in.Connection.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |

**Retorno:** `(ConnectedAccountCreateResponse, *Response, error)`. Devolve a conta criada (ConnectedAccountCreateResponse) com ID e eventual link de redirecionamento, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectionData` | `*ConnectedAccountSummaryState` | Parâmetros iniciais da conexão enviados ao criar um Connect Link. |
| `Experimental` | `*ConnectedAccountSummaryExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `RedirectURI` | `string` | Endereço de redirect configurado em ConnectedAccountCreateResponse. |
| `RedirectURL` | `string` | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `Status` | `string` | Situação operacional atual do recurso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.Create(ctx, composio.ConnectedAccountCreateRequest{
	AuthConfig: &composio.ConnectedAccountCreateRequestAuthConfig{ID: "ac_ficticio123"},
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Status)
```

### ConnectedAccounts.Delete

Remove permanentemente uma conta conectada. Atenção: não pode ser desfeita e o usuário precisará reconectar a conta para voltar a usar o toolkit. Nunca repete automaticamente.

**Quando usar:** Use para excluir definitivamente uma conta conectada do projeto.

**Rota da API:** `DELETE /api/v3.1/connected_accounts/{nanoid}`

```go
func (s *ConnectedAccountsService) Delete(ctx context.Context, nanoID string, opts *ConnectedAccountDeleteOptions) (ConnectedAccountDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `opts.RevokeOnDelete` | `*bool` | Não | Quando true, revoga tokens no provedor externo antes de apagar o registro. |

**Retorno:** `(ConnectedAccountDeleteResponse, *Response, error)`. Devolve a confirmação da exclusão (ConnectedAccountDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RevokeJobID` | `string` | Identificação de revoke job vinculada a ConnectedAccountDeleteResponse. |
| `Success` | `bool` | Indica se a operação foi concluída com sucesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.Delete(ctx, "ca_ficticio123", nil)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### ConnectedAccounts.Get

Consulta os detalhes completos de uma conta conectada pelo nanoID.

**Quando usar:** Use para inspecionar o status atual, dados de conexão e toolkit de uma conta específica.

**Rota da API:** `GET /api/v3.1/connected_accounts/{nanoid}`

```go
func (s *ConnectedAccountsService) Get(ctx context.Context, nanoID string) (ConnectedAccount, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |

**Retorno:** `(ConnectedAccount, *Response, error)`. Devolve os dados completos da conta conectada (ConnectedAccount) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Alias` | `string` | Apelido amigável atribuído à conta conectada. |
| `AuthScheme` | `string` | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `AuthConfig` | `*ConnectedAccountSummaryAuthConfig` | Configuração de autenticação vinculada à operação. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `Experimental` | `*ConnectedAccountSummaryExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `IsDisabled` | `bool` | Sinalizador booleano que controla is disabled em ConnectedAccount. |
| `Params` | `json.RawMessage` | Propriedade params usada no objeto ConnectedAccount da API Composio. |
| `RequestedScopes` | `[]string` | Propriedade requested scopes usada no objeto ConnectedAccount da API Composio. |
| `RequestedUserScopes` | `[]string` | Propriedade requested user scopes usada no objeto ConnectedAccount da API Composio. |
| `State` | `*ConnectedAccountSummaryState` | Propriedade state usada no objeto ConnectedAccount da API Composio. |
| `Status` | `string` | Situação operacional atual do recurso. |
| `StatusReason` | `string` | Propriedade status reason usada no objeto ConnectedAccount da API Composio. |
| `TestRequestEndpoint` | `string` | Propriedade test request endpoint usada no objeto ConnectedAccount da API Composio. |
| `Toolkit` | `*AuthConfigCreateResponseToolkit` | Aplicativo externo integrado associado à operação. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |
| `UserID` | `string` | Identificador do usuário final na sua aplicação. |
| `WordID` | `string` | Identificação de word vinculada a ConnectedAccount. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
acc, _, err := client.ConnectedAccounts.Get(ctx, "ca_ficticio123")
if err != nil {
	return err
}
fmt.Println(acc.ID, acc.Status)
```

### ConnectedAccounts.Link

Gera um link hospedado de conexão (Connect Link) para o usuário final autorizar sua conta externa com segurança. Não repete automaticamente.

**Quando usar:** Use quando quiser redirecionar o usuário final para uma tela pronta de autenticação OAuth ou API Key.

**Rota da API:** `POST /api/v3.1/connected_accounts/link`

```go
func (s *ConnectedAccountsService) Link(ctx context.Context, in ConnectLinkRequest) (ConnectLinkResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Alias` | `string` | Não | Apelido amigável atribuído à conta conectada. |
| `in.AuthConfigID` | `string` | Sim | Identificador da configuração de autenticação. |
| `in.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.ConnectionData.Companydomain` | `string` | Não | Domínio corporativo usado em provedores multi-tenant. |
| `in.ConnectionData.AccessToken` | `Secret` | Não | Token de acesso OAuth protegido em Secret. |
| `in.ConnectionData.AccountID` | `string` | Não | Identificador da conta no provedor externo. |
| `in.ConnectionData.AccountURL` | `string` | Não | Endereço web da conta no provedor externo. |
| `in.ConnectionData.APIKey` | `Secret` | Não | Chave de API protegida em Secret. |
| `in.ConnectionData.APIURL` | `string` | Não | Endereço principal da API do provedor externo. |
| `in.ConnectionData.ApplicationID` | `string` | Não | Identificação de application vinculada a ConnectLinkRequestConnectionData. |
| `in.ConnectionData.AuthURI` | `string` | Não | Endereço de auth configurado em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.AuthedUser.AccessToken` | `Secret` | Não | Token de acesso OAuth protegido em Secret. |
| `in.ConnectionData.AuthedUser.Scope` | `string` | Não | Escopo OAuth em formato texto. |
| `in.ConnectionData.BaseURL` | `string` | Não | Endereço base HTTPS da API do provedor. |
| `in.ConnectionData.BasicEncoded` | `string` | Não | Propriedade basic encoded usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.BearerToken` | `Secret` | Não | Token Bearer de autenticação protegido em Secret. |
| `in.ConnectionData.BorneoDashboardURL` | `string` | Não | Endereço do painel Borneo usado em integrações específicas. |
| `in.ConnectionData.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.ConnectionData.CallbackURLAlt` | `string` | Não | Propriedade callback url alt usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.ClientID` | `string` | Não | Identificador de cliente OAuth ou de integração. |
| `in.ConnectionData.ClientIDIssuedAt` | `*float64` | Não | Registro temporal de client id issued at em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.ClientSecret` | `Secret` | Não | Segredo de cliente OAuth protegido em Secret. |
| `in.ConnectionData.ClientSecretExpiresAt` | `*float64` | Não | Registro temporal de client secret expires at em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.CodeVerifier` | `string` | Não | Propriedade code verifier usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.ComposioLinkRedirectURL` | `string` | Não | Endereço de composio link redirect configurado em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.ConsumerKey` | `string` | Não | Chave de consumidor OAuth 1.0. |
| `in.ConnectionData.CredentialsJSON` | `string` | Não | Propriedade credentials json usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.Dc` | `string` | Não | Sigla do datacenter do provedor (como us1 ou eu1). |
| `in.ConnectionData.DevKey` | `string` | Não | Credencial ou chave de dev key protegida em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.DisplayName` | `string` | Não | Nome amigável exibido na interface para o usuário. |
| `in.ConnectionData.Domain` | `string` | Não | Domínio personalizado da conta ou instância no provedor externo. |
| `in.ConnectionData.Error` | `string` | Não | Descrição do erro ocorrido, quando a execução falha. |
| `in.ConnectionData.ErrorDescription` | `string` | Não | Propriedade error description usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.ExpiredAt` | `string` | Não | Registro temporal de expired at em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.ExpiresAt` | `string` | Não | Data e hora de expiração da credencial, link ou sessão. |
| `in.ConnectionData.ExpiresIn` | `json.RawMessage` | Não | Propriedade expires in usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.Extension` | `string` | Não | Extensão ou sufixo de domínio do provedor. |
| `in.ConnectionData.ExtraTokenData` | `json.RawMessage` | Não | Propriedade extra token data usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.FinalRedirectURI` | `string` | Não | Endereço de final redirect configurado em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.FormAPIBaseURL` | `string` | Não | Endereço base da API de formulários do provedor. |
| `in.ConnectionData.GenericAPIKey` | `Secret` | Não | Credencial ou chave de generic api key protegida em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.IDToken` | `Secret` | Não | Credencial ou chave de id token protegida em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.InstallationID` | `string` | Não | Identificação de installation vinculada a ConnectLinkRequestConnectionData. |
| `in.ConnectionData.InstanceEndpoint` | `string` | Não | Endereço da instância no provedor externo. |
| `in.ConnectionData.InstanceName` | `string` | Não | Nome da instância no provedor externo. |
| `in.ConnectionData.LongRedirectURL` | `*bool` | Não | Endereço de long redirect configurado em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.OAuthToken` | `Secret` | Não | Token OAuth 1.0/2.0 protegido em Secret. |
| `in.ConnectionData.OAuthTokenSecret` | `Secret` | Não | Segredo do token OAuth 1.0 protegido em Secret. |
| `in.ConnectionData.OAuthVerifier` | `string` | Não | Propriedade o auth verifier usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.Password` | `Secret` | Não | Senha de autenticação protegida em Secret. |
| `in.ConnectionData.PrivateKey` | `Secret` | Não | Credencial ou chave de private key protegida em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.ProxyPassword` | `Secret` | Não | Propriedade proxy password usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.ProxyUsername` | `string` | Não | Propriedade proxy username usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.RedirectURL` | `string` | Não | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `in.ConnectionData.RefreshToken` | `Secret` | Não | Token de renovação OAuth protegido em Secret. |
| `in.ConnectionData.Region` | `string` | Não | Região geográfica ou datacenter da conta no provedor externo. |
| `in.ConnectionData.RevokedAt` | `string` | Não | Registro temporal de revoked at em ConnectLinkRequestConnectionData. |
| `in.ConnectionData.Scope` | `json.RawMessage` | Não | Escopo OAuth em formato texto. |
| `in.ConnectionData.ServerLocation` | `string` | Não | Propriedade server location usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.SessionID` | `string` | Não | Identificador único da sessão do Tool Router. |
| `in.ConnectionData.Shop` | `string` | Não | Propriedade shop usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.SiteName` | `string` | Não | Propriedade site name usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.StatePrefix` | `string` | Não | Propriedade state prefix usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.Subdomain` | `string` | Não | Subdomínio da conta no provedor externo. |
| `in.ConnectionData.Token` | `Secret` | Não | Token de autenticação protegido em Secret. |
| `in.ConnectionData.TokenType` | `string` | Não | Propriedade token type usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.Username` | `string` | Não | Nome de usuário usado na autenticação. |
| `in.ConnectionData.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `in.ConnectionData.WebhookSignature` | `string` | Não | Propriedade webhook signature usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.YourDomain` | `string` | Não | Propriedade your domain usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.ConnectionData.YourServer` | `string` | Não | Propriedade your server usada no objeto ConnectLinkRequestConnectionData da API Composio. |
| `in.Experimental.AccountType` | `string` | Não | Tipo de conta no provedor externo (como produção ou sandbox). |
| `in.Experimental.ACLConfigForShared.AllowAllUsers` | `*bool` | Não | Sinalizador booleano que controla allow all users em ConnectedAccountCreateRequestForShared. |
| `in.Experimental.ACLConfigForShared.AllowedUserIDs` | `[]string` | Não | Identificação de allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.Experimental.ACLConfigForShared.NotAllowedUserIDs` | `[]string` | Não | Identificação de not allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.UserID` | `string` | Sim | Identificador do usuário final na sua aplicação. |

**Retorno:** `(ConnectLinkResponse, *Response, error)`. Devolve o link de conexão e o identificador da conta conectada (ConnectLinkResponse), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectedAccountID` | `string` | Identificador da conta conectada que fornecerá credenciais. |
| `Experimental` | `*ConnectedAccountSummaryExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `ExpiresAt` | `string` | Data e hora de expiração da credencial, link ou sessão. |
| `LinkToken` | `Secret` | Credencial ou chave de link token protegida em ConnectLinkResponse. |
| `RedirectURL` | `string` | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.Link(ctx, composio.ConnectLinkRequest{
	AuthConfigID: "ac_ficticio123",
	UserID:       "user-001",
	CallbackURL:  "https://example.com/callback",
})
if err != nil {
	return err
}
fmt.Println(res.ConnectedAccountID, res.RedirectURL)
```

### ConnectedAccounts.List

Lista uma página de contas conectadas pelos usuários finais com filtros por toolkit, status, usuário e auth config.

**Quando usar:** Use para verificar se um usuário já tem conexão ativa em um toolkit antes de executar ferramentas.

**Rota da API:** `GET /api/v3.1/connected_accounts`

```go
func (s *ConnectedAccountsService) List(ctx context.Context, opts *ConnectedAccountListOptions) (Page[ConnectedAccountSummary], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlugs` | `[]string` | Não | Lista de slugs de toolkits para filtrar. |
| `opts.Statuses` | `[]string` | Não | Propriedade statuses usada no objeto ConnectedAccountListOptions da API Composio. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.UserIDs` | `[]string` | Não | Lista de identificadores de usuários finais. |
| `opts.AuthConfigIDs` | `[]string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.ConnectedAccountIDs` | `[]string` | Não | Lista de identificadores de contas conectadas. |
| `opts.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `opts.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `opts.AccountType` | `string` | Não | Tipo de conta no provedor externo (como produção ou sandbox). |

**Retorno:** `(Page[ConnectedAccountSummary], *Response, error)`. Devolve uma página de contas conectadas (Page[ConnectedAccountSummary]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `CurrentPage` | `int` | Número da página atual retornada. |
| `TotalItems` | `int` | Total geral de itens encontrados. |
| `TotalPages` | `int` | Total de páginas disponíveis na consulta. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
page, _, err := client.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{ToolkitSlugs: []string{"gmail"}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### ConnectedAccounts.Refresh

Solicita a renovação das credenciais OAuth de uma conta conectada expirada ou prestes a expirar. Não repete automaticamente.

**Quando usar:** Use quando uma conta conectada precisar renovar tokens no provedor externo.

**Rota da API:** `POST /api/v3.1/connected_accounts/{nanoid}/refresh`

```go
func (s *ConnectedAccountsService) Refresh(ctx context.Context, nanoID string, in AccountRefreshRequest, opts *AccountRefreshOptions) (AccountRefreshResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.RedirectURL` | `string` | Não | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `opts.RedirectURL` | `string` | Não | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |

**Retorno:** `(AccountRefreshResponse, *Response, error)`. Devolve o novo status e eventual URL de reautenticação (AccountRefreshResponse), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do registro na Composio. |
| `RedirectURL` | `string` | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `Status` | `string` | Situação operacional atual do recurso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.Refresh(ctx, "ca_ficticio123", composio.AccountRefreshRequest{
	RedirectURL: "https://example.com/callback",
}, nil)
if err != nil {
	return err
}
fmt.Println(res.ID, res.Status)
```

### ConnectedAccounts.Revoke

Revoga as credenciais ativas de uma conta conectada. Atenção: interrompe imediatamente execuções de ferramentas para esta conta e nunca repete automaticamente.

**Quando usar:** Use quando o usuário desconectar a integração ou revogar consentimento.

**Rota da API:** `POST /api/v3.1/connected_accounts/{nanoid}/revoke`

```go
func (s *ConnectedAccountsService) Revoke(ctx context.Context, nanoID string) (AccountRevokeResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |

**Retorno:** `(AccountRevokeResponse, *Response, error)`. Devolve a confirmação da revogação (AccountRevokeResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectedAccount` | `*AccountRevokeResponseConnectedAccount` | Dados da conta conectada pelo usuário final. |
| `RevokedTokens` | `[]string` | Propriedade revoked tokens usada no objeto AccountRevokeResponse da API Composio. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.Revoke(ctx, "ca_ficticio123")
if err != nil {
	return err
}
fmt.Println(len(res.RevokedTokens))
```

### ConnectedAccounts.Update

Atualiza o apelido ou dados de conexão de uma conta conectada existente. Não repete automaticamente.

**Quando usar:** Use para renomear o apelido da conta ou atualizar parâmetros de conexão.

**Rota da API:** `PATCH /api/v3.1/connected_accounts/{nanoid}`

```go
func (s *ConnectedAccountsService) Update(ctx context.Context, nanoID string, in ConnectedAccountUpdateRequest) (ConnectedAccountUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.Alias` | `string` | Não | Apelido amigável atribuído à conta conectada. |
| `in.Connection.State.AuthScheme` | `string` | Sim | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.Connection.State.Val.APIKey` | `Secret` | Não | Chave de API protegida em Secret. |
| `in.Connection.State.Val.APIKeyPrefix` | `string` | Não | Propriedade api key prefix usada no objeto ConnectedAccountUpdateRequestStateVal da API Composio. |
| `in.Connection.State.Val.ApplicationID` | `string` | Não | Identificação de application vinculada a ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.BasicEncoded` | `string` | Não | Propriedade basic encoded usada no objeto ConnectedAccountUpdateRequestStateVal da API Composio. |
| `in.Connection.State.Val.BearerToken` | `Secret` | Não | Token Bearer de autenticação protegido em Secret. |
| `in.Connection.State.Val.CredentialsJSON` | `string` | Não | Propriedade credentials json usada no objeto ConnectedAccountUpdateRequestStateVal da API Composio. |
| `in.Connection.State.Val.GenericAPIKey` | `Secret` | Não | Credencial ou chave de generic api key protegida em ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.GenericID` | `string` | Não | Identificação de generic vinculada a ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.GenericSecret` | `Secret` | Não | Credencial ou chave de generic secret protegida em ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.GenericToken` | `Secret` | Não | Credencial ou chave de generic token protegida em ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.InstallationID` | `string` | Não | Identificação de installation vinculada a ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.Password` | `Secret` | Não | Senha de autenticação protegida em Secret. |
| `in.Connection.State.Val.PrivateKey` | `Secret` | Não | Credencial ou chave de private key protegida em ConnectedAccountUpdateRequestStateVal. |
| `in.Connection.State.Val.Token` | `Secret` | Não | Token de autenticação protegido em Secret. |
| `in.Connection.State.Val.UserAgent` | `string` | Não | Propriedade user agent usada no objeto ConnectedAccountUpdateRequestStateVal da API Composio. |
| `in.Connection.State.Val.Username` | `string` | Não | Nome de usuário usado na autenticação. |
| `in.Experimental.ACLConfigForShared.AllowAllUsers` | `*bool` | Não | Sinalizador booleano que controla allow all users em ConnectedAccountCreateRequestForShared. |
| `in.Experimental.ACLConfigForShared.AllowedUserIDs` | `[]string` | Não | Identificação de allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.Experimental.ACLConfigForShared.NotAllowedUserIDs` | `[]string` | Não | Identificação de not allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |

**Retorno:** `(ConnectedAccountUpdateResponse, *Response, error)`. Devolve a conta conectada atualizada (ConnectedAccountUpdateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Status` | `string` | Situação operacional atual do recurso. |
| `Success` | `bool` | Indica se a operação foi concluída com sucesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.Update(ctx, "ca_ficticio123", composio.ConnectedAccountUpdateRequest{
	Alias: "Gmail Financeiro",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### ConnectedAccounts.UpdateStatus

Habilita ou desabilita temporariamente uma conta conectada sem apagá-la. Não repete automaticamente.

**Quando usar:** Use para pausar o uso de uma conta conectada sem perder o vínculo OAuth.

**Rota da API:** `PATCH /api/v3.1/connected_accounts/{nanoId}/status`

```go
func (s *ConnectedAccountsService) UpdateStatus(ctx context.Context, nanoID string, in AccountStatusRequest) (SuccessResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.Enabled` | `bool` | Sim | Indica se o recurso está habilitado. |

**Retorno:** `(SuccessResult, *Response, error)`. Devolve o indicador de sucesso (SuccessResult) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se a operação foi concluída com sucesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ConnectedAccounts.UpdateStatus(ctx, "ca_ficticio123", composio.AccountStatusRequest{
	Enabled: false,
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

