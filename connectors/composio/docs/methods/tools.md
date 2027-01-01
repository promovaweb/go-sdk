# Tools (Composio SDK para Go)

Descoberta, geração de parâmetros, execução direta, proxy autenticado e escopos exigidos pelas ferramentas.

### Tools.All

Percorre automaticamente todas as páginas de ferramentas que atendem aos filtros.

**Quando usar:** Use para carregar todas as ferramentas de um toolkit sem gerenciar cursor.

**Rota da API:** Iterador local que chama Tools.List página a página até o fim.

```go
func (s *ToolsService) All(ctx context.Context, opts *ToolListOptions) iter.Seq2[ToolSummary, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.ToolSlugs` | `string` | Não | Lista de slugs de ferramentas separados por vírgula. |
| `opts.AuthConfigIDs` | `string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.Important` | `string` | Não | Filtra ferramentas marcadas como principais no toolkit. |
| `opts.Tags` | `[]string` | Não | Etiquetas de classificação do recurso. |
| `opts.Scopes` | `[]string` | Não | Lista de escopos OAuth solicitados ou cobertos. |
| `opts.Query` | `string` | Não | Propriedade query usada no objeto ToolListOptions da API Composio. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.IncludeDeprecated` | `*bool` | Não | Quando true, inclui toolkits descontinuados na listagem. |
| `opts.IncludePricing` | `*bool` | Não | Quando true, inclui informações de preço na resposta da ferramenta. |
| `opts.ToolkitVersions` | `string` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |
| `opts.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[ToolSummary, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma ferramenta por vez.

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
for tool, err := range client.Tools.All(ctx, &composio.ToolListOptions{ToolkitSlug: "gmail"}) {
	if err != nil {
		return err
	}
	fmt.Println(tool.Slug)
}
```

### Tools.Enum

Retorna a lista completa com os slugs de todas as ferramentas disponíveis.

**Quando usar:** Use para validação rápida de slugs ou autocompletar leve sem baixar schemas completos.

**Rota da API:** `GET /api/v3.1/tools/enum`

```go
func (s *ToolsService) Enum(ctx context.Context) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `([]string, *Response, error)`. Devolve a lista de slugs (slice de string) e os metadados HTTP.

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
slugs, _, err := client.Tools.Enum(ctx)
if err != nil {
	return err
}
fmt.Println(len(slugs))
```

### Tools.Execute

Executa uma ferramenta da Composio na conta conectada informada. Atenção: realiza ações reais no aplicativo externo (enviar mensagens, criar ou apagar dados) e nunca repete automaticamente. Se a API responder HTTP 200 com successful false, devolve *ToolExecutionError.

**Quando usar:** Use para acionar diretamente uma ação de um toolkit (como enviar e-mail no Gmail ou criar issue no GitHub).

**Rota da API:** `POST /api/v3.1/tools/execute/{tool_slug}`

```go
func (s *ToolsService) Execute(ctx context.Context, toolSlug string, in ToolExecuteRequest) (ToolExecuteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolSlug` | `string` | Sim | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |
| `in.AllowTracing` | `*bool` | Não | Quando true, habilita rastreamento detalhado da execução. |
| `in.Arguments` | `json.RawMessage` | Não | Argumentos JSON passados para a execução da ferramenta. |
| `in.ConnectedAccountID` | `string` | Não | Identificador da conta conectada que fornecerá credenciais. |
| `in.CustomAuthParams.BaseURL` | `string` | Não | Endereço base HTTPS da API do provedor. |
| `in.CustomAuthParams.Body` | `json.RawMessage` | Não | Corpo enviado ou retornado em chamadas proxy HTTP. |
| `in.CustomAuthParams.Parameters.In` | `string` | Sim | Propriedade in usada no objeto ToolExecuteRequestParametersItem da API Composio. |
| `in.CustomAuthParams.Parameters.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.CustomAuthParams.Parameters.Value` | `json.RawMessage` | Sim | Valor concreto armazenado quando o campo Nullable está preenchido e não nulo. |
| `in.CustomConnectionData.AuthScheme` | `string` | Sim | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.CustomConnectionData.ToolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `in.CustomConnectionData.Val.Companydomain` | `string` | Não | Domínio corporativo usado em provedores multi-tenant. |
| `in.CustomConnectionData.Val.AccessToken` | `Secret` | Sim | Token de acesso OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.AccountID` | `string` | Não | Identificador da conta no provedor externo. |
| `in.CustomConnectionData.Val.AccountURL` | `string` | Não | Endereço web da conta no provedor externo. |
| `in.CustomConnectionData.Val.APIKey` | `Secret` | Não | Chave de API protegida em Secret. |
| `in.CustomConnectionData.Val.APIURL` | `string` | Não | Endereço principal da API do provedor externo. |
| `in.CustomConnectionData.Val.ApplicationID` | `string` | Não | Identificação de application vinculada a RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.AuthedUser.AccessToken` | `Secret` | Não | Token de acesso OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.AuthedUser.Scope` | `string` | Não | Escopo OAuth em formato texto. |
| `in.CustomConnectionData.Val.BaseURL` | `string` | Não | Endereço base HTTPS da API do provedor. |
| `in.CustomConnectionData.Val.BasicEncoded` | `string` | Não | Propriedade basic encoded usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.BearerToken` | `Secret` | Não | Token Bearer de autenticação protegido em Secret. |
| `in.CustomConnectionData.Val.BorneoDashboardURL` | `string` | Não | Endereço do painel Borneo usado em integrações específicas. |
| `in.CustomConnectionData.Val.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.CustomConnectionData.Val.ClientID` | `string` | Não | Identificador de cliente OAuth ou de integração. |
| `in.CustomConnectionData.Val.ClientIDIssuedAt` | `*float64` | Não | Registro temporal de client id issued at em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.ClientSecret` | `Secret` | Não | Segredo de cliente OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.ClientSecretExpiresAt` | `*float64` | Não | Registro temporal de client secret expires at em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.ConsumerKey` | `string` | Não | Chave de consumidor OAuth 1.0. |
| `in.CustomConnectionData.Val.CredentialsJSON` | `string` | Não | Propriedade credentials json usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Dc` | `string` | Não | Sigla do datacenter do provedor (como us1 ou eu1). |
| `in.CustomConnectionData.Val.DisplayName` | `string` | Não | Nome amigável exibido na interface para o usuário. |
| `in.CustomConnectionData.Val.Domain` | `string` | Não | Domínio personalizado da conta ou instância no provedor externo. |
| `in.CustomConnectionData.Val.ExpiresAt` | `string` | Não | Data e hora de expiração da credencial, link ou sessão. |
| `in.CustomConnectionData.Val.ExpiresIn` | `json.RawMessage` | Não | Propriedade expires in usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Extension` | `string` | Não | Extensão ou sufixo de domínio do provedor. |
| `in.CustomConnectionData.Val.ExtraTokenData` | `json.RawMessage` | Não | Propriedade extra token data usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.FormAPIBaseURL` | `string` | Não | Endereço base da API de formulários do provedor. |
| `in.CustomConnectionData.Val.GenericAPIKey` | `Secret` | Não | Credencial ou chave de generic api key protegida em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.IDToken` | `Secret` | Não | Credencial ou chave de id token protegida em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.InstallationID` | `string` | Não | Identificação de installation vinculada a RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.InstanceEndpoint` | `string` | Não | Endereço da instância no provedor externo. |
| `in.CustomConnectionData.Val.InstanceName` | `string` | Não | Nome da instância no provedor externo. |
| `in.CustomConnectionData.Val.LongRedirectURL` | `*bool` | Não | Endereço de long redirect configurado em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.OAuthToken` | `Secret` | Não | Token OAuth 1.0/2.0 protegido em Secret. |
| `in.CustomConnectionData.Val.OAuthTokenSecret` | `Secret` | Não | Segredo do token OAuth 1.0 protegido em Secret. |
| `in.CustomConnectionData.Val.OAuthVerifier` | `string` | Não | Propriedade o auth verifier usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Password` | `Secret` | Não | Senha de autenticação protegida em Secret. |
| `in.CustomConnectionData.Val.PrivateKey` | `Secret` | Não | Credencial ou chave de private key protegida em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.ProxyPassword` | `Secret` | Não | Propriedade proxy password usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.ProxyUsername` | `string` | Não | Propriedade proxy username usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.RedirectURL` | `string` | Não | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `in.CustomConnectionData.Val.RefreshToken` | `Secret` | Não | Token de renovação OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.Region` | `string` | Não | Região geográfica ou datacenter da conta no provedor externo. |
| `in.CustomConnectionData.Val.Scope` | `json.RawMessage` | Não | Escopo OAuth em formato texto. |
| `in.CustomConnectionData.Val.ServerLocation` | `string` | Não | Propriedade server location usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Shop` | `string` | Não | Propriedade shop usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.SiteName` | `string` | Não | Propriedade site name usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.StatePrefix` | `string` | Não | Propriedade state prefix usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Subdomain` | `string` | Não | Subdomínio da conta no provedor externo. |
| `in.CustomConnectionData.Val.Token` | `Secret` | Não | Token de autenticação protegido em Secret. |
| `in.CustomConnectionData.Val.TokenType` | `string` | Não | Propriedade token type usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Username` | `string` | Não | Nome de usuário usado na autenticação. |
| `in.CustomConnectionData.Val.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `in.CustomConnectionData.Val.WebhookSignature` | `string` | Não | Propriedade webhook signature usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.YourDomain` | `string` | Não | Propriedade your domain usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.YourServer` | `string` | Não | Propriedade your server usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.EntityID` | `string` | Não | Identificador da entidade ou usuário final dono da conexão. |
| `in.Text` | `string` | Não | Instrução em linguagem natural usada para gerar argumentos da ferramenta. |
| `in.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |
| `in.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |

**Retorno:** `(ToolExecuteResponse, *Response, error)`. Devolve o resultado da ferramenta (ToolExecuteResponse) com Data e LogID, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `Error` | `string` | Descrição do erro ocorrido, quando a execução falha. |
| `LogID` | `string` | Identificador do registro de log gerado para a execução. |
| `SessionInfo` | `json.RawMessage` | Propriedade session info usada no objeto ToolExecuteResponse da API Composio. |
| `Successful` | `bool` | Indica se a ferramenta executou sem erro. |

**Erros para tratar:**

- `ErrToolExecution`: A API retornou HTTP 200 com successful igual a false. Leia ToolExecutionError.Message e LogID.
- `ErrProviderError`: A falha partiu do provedor externo. Confira ProviderCode, ProviderSubcode e ProviderStatus.
- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Tools.Execute(ctx, "GMAIL_FETCH_EMAILS", composio.ToolExecuteRequest{
	ConnectedAccountID: "ca_ficticio123",
	Arguments:          json.RawMessage(`{"max_results":5}`),
})
if err != nil {
	return err
}
fmt.Println(res.Successful, res.LogID)
```

### Tools.GenerateInput

Usa a Composio para gerar argumentos JSON estruturados para uma ferramenta a partir de texto em linguagem natural.

**Quando usar:** Use quando quiser transformar um comando livre do usuário nos parâmetros esperados pelo schema da ferramenta.

**Rota da API:** `POST /api/v3.1/tools/execute/{tool_slug}/input`

```go
func (s *ToolsService) GenerateInput(ctx context.Context, toolSlug string, in ToolInputRequest) (ToolInputResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolSlug` | `string` | Sim | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |
| `in.CustomDescription` | `string` | Não | Descrição complementar da ferramenta para orientar a geração de argumentos. |
| `in.SystemPrompt` | `string` | Não | Instrução de sistema adicional enviada ao gerador de argumentos. |
| `in.Text` | `string` | Sim | Instrução em linguagem natural usada para gerar argumentos da ferramenta. |
| `in.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |

**Retorno:** `(ToolInputResponse, *Response, error)`. Devolve os argumentos gerados (ToolInputResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Arguments` | `json.RawMessage` | Argumentos JSON passados para a execução da ferramenta. |
| `Error` | `string` | Descrição do erro ocorrido, quando a execução falha. |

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
res, _, err := client.Tools.GenerateInput(ctx, "GMAIL_FETCH_EMAILS", composio.ToolInputRequest{
	Text: "buscar os ultimos 5 emails nao lidos",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Tools.Get

Consulta os detalhes e o schema de entrada e saída de uma ferramenta específica pelo slug.

**Quando usar:** Use para inspecionar parâmetros obrigatórios, versão e escopos de uma ferramenta.

**Rota da API:** `GET /api/v3.1/tools/{tool_slug}`

```go
func (s *ToolsService) Get(ctx context.Context, toolSlug string, opts *ToolOptions) (ToolSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolSlug` | `string` | Sim | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |
| `opts.IncludePricing` | `*bool` | Não | Quando true, inclui informações de preço na resposta da ferramenta. |
| `opts.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `opts.ToolkitVersions` | `string` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |

**Retorno:** `(ToolSummary, *Response, error)`. Devolve a definição completa da ferramenta (ToolSummary) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AvailableVersions` | `[]string` | Propriedade available versions usada no objeto ToolSummary da API Composio. |
| `Deprecated` | `*RouterToolDeprecated` | Propriedade deprecated usada no objeto ToolSummary da API Composio. |
| `Description` | `string` | Texto explicativo sobre a finalidade do recurso. |
| `HumanDescription` | `string` | Propriedade human description usada no objeto ToolSummary da API Composio. |
| `InputParameters` | `json.RawMessage` | Propriedade input parameters usada no objeto ToolSummary da API Composio. |
| `Instant` | `*ToolSummaryInstant` | Opções de ativação imediata e pré-carregamento no Tool Router. |
| `IsDeprecated` | `bool` | Sinalizador booleano que controla is deprecated em ToolSummary. |
| `Name` | `string` | Nome de exibição do recurso. |
| `NoAuth` | `bool` | Propriedade no auth usada no objeto ToolSummary da API Composio. |
| `OutputParameters` | `json.RawMessage` | Propriedade output parameters usada no objeto ToolSummary da API Composio. |
| `ScopeRequirements` | `*RouterToolScopeRequirements` | Propriedade scope requirements usada no objeto ToolSummary da API Composio. |
| `Scopes` | `[]string` | Lista de escopos OAuth solicitados ou cobertos. |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |
| `Tags` | `[]string` | Etiquetas de classificação do recurso. |
| `Toolkit` | `*RouterToolToolkit` | Aplicativo externo integrado associado à operação. |
| `Version` | `string` | Versão do esquema, toolkit ou configuração. |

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
tool, _, err := client.Tools.Get(ctx, "GMAIL_SEND_EMAIL", nil)
if err != nil {
	return err
}
fmt.Println(tool.Slug, tool.Name)
```

### Tools.List

Lista uma página de ferramentas disponíveis na Composio com filtros por toolkit, tags e escopos.

**Quando usar:** Use para descobrir os slugs e os schemas de entrada das ferramentas antes de executá-las.

**Rota da API:** `GET /api/v3.1/tools`

```go
func (s *ToolsService) List(ctx context.Context, opts *ToolListOptions) (Page[ToolSummary], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.ToolSlugs` | `string` | Não | Lista de slugs de ferramentas separados por vírgula. |
| `opts.AuthConfigIDs` | `string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.Important` | `string` | Não | Filtra ferramentas marcadas como principais no toolkit. |
| `opts.Tags` | `[]string` | Não | Etiquetas de classificação do recurso. |
| `opts.Scopes` | `[]string` | Não | Lista de escopos OAuth solicitados ou cobertos. |
| `opts.Query` | `string` | Não | Propriedade query usada no objeto ToolListOptions da API Composio. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.IncludeDeprecated` | `*bool` | Não | Quando true, inclui toolkits descontinuados na listagem. |
| `opts.IncludePricing` | `*bool` | Não | Quando true, inclui informações de preço na resposta da ferramenta. |
| `opts.ToolkitVersions` | `string` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |
| `opts.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[ToolSummary], *Response, error)`. Devolve uma página de ferramentas (Page[ToolSummary]) e os metadados HTTP.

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
page, _, err := client.Tools.List(ctx, &composio.ToolListOptions{ToolkitSlug: "gmail"})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Tools.ProxyExecute

Executa uma chamada HTTP direta ao provedor externo usando as credenciais da conta conectada na Composio. Atenção: pode alterar dados no provedor externo e nunca repete automaticamente.

**Quando usar:** Use para acessar rotas específicas de um provedor que ainda não possuem ferramenta dedicada.

**Rota da API:** `POST /api/v3.1/tools/execute/proxy`

```go
func (s *ToolsService) ProxyExecute(ctx context.Context, in ToolProxyRequest) (ToolProxyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.BinaryBody.Base64` | `string` | Sim | Propriedade base64 usada no objeto RouterProxyRequestBinaryBody da API Composio. |
| `in.BinaryBody.ContentType` | `string` | Não | Tipo de conteúdo HTTP (Content-Type) enviado no upload. |
| `in.BinaryBody.URL` | `string` | Sim | Endereço web associado ao recurso. |
| `in.Body` | `json.RawMessage` | Não | Corpo enviado ou retornado em chamadas proxy HTTP. |
| `in.ConnectedAccountID` | `string` | Não | Identificador da conta conectada que fornecerá credenciais. |
| `in.CustomConnectionData.AuthScheme` | `string` | Sim | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.CustomConnectionData.ToolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `in.CustomConnectionData.Val.Companydomain` | `string` | Não | Domínio corporativo usado em provedores multi-tenant. |
| `in.CustomConnectionData.Val.AccessToken` | `Secret` | Sim | Token de acesso OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.AccountID` | `string` | Não | Identificador da conta no provedor externo. |
| `in.CustomConnectionData.Val.AccountURL` | `string` | Não | Endereço web da conta no provedor externo. |
| `in.CustomConnectionData.Val.APIKey` | `Secret` | Não | Chave de API protegida em Secret. |
| `in.CustomConnectionData.Val.APIURL` | `string` | Não | Endereço principal da API do provedor externo. |
| `in.CustomConnectionData.Val.ApplicationID` | `string` | Não | Identificação de application vinculada a RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.AuthedUser.AccessToken` | `Secret` | Não | Token de acesso OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.AuthedUser.Scope` | `string` | Não | Escopo OAuth em formato texto. |
| `in.CustomConnectionData.Val.BaseURL` | `string` | Não | Endereço base HTTPS da API do provedor. |
| `in.CustomConnectionData.Val.BasicEncoded` | `string` | Não | Propriedade basic encoded usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.BearerToken` | `Secret` | Não | Token Bearer de autenticação protegido em Secret. |
| `in.CustomConnectionData.Val.BorneoDashboardURL` | `string` | Não | Endereço do painel Borneo usado em integrações específicas. |
| `in.CustomConnectionData.Val.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.CustomConnectionData.Val.ClientID` | `string` | Não | Identificador de cliente OAuth ou de integração. |
| `in.CustomConnectionData.Val.ClientIDIssuedAt` | `*float64` | Não | Registro temporal de client id issued at em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.ClientSecret` | `Secret` | Não | Segredo de cliente OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.ClientSecretExpiresAt` | `*float64` | Não | Registro temporal de client secret expires at em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.ConsumerKey` | `string` | Não | Chave de consumidor OAuth 1.0. |
| `in.CustomConnectionData.Val.CredentialsJSON` | `string` | Não | Propriedade credentials json usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Dc` | `string` | Não | Sigla do datacenter do provedor (como us1 ou eu1). |
| `in.CustomConnectionData.Val.DisplayName` | `string` | Não | Nome amigável exibido na interface para o usuário. |
| `in.CustomConnectionData.Val.Domain` | `string` | Não | Domínio personalizado da conta ou instância no provedor externo. |
| `in.CustomConnectionData.Val.ExpiresAt` | `string` | Não | Data e hora de expiração da credencial, link ou sessão. |
| `in.CustomConnectionData.Val.ExpiresIn` | `json.RawMessage` | Não | Propriedade expires in usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Extension` | `string` | Não | Extensão ou sufixo de domínio do provedor. |
| `in.CustomConnectionData.Val.ExtraTokenData` | `json.RawMessage` | Não | Propriedade extra token data usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.FormAPIBaseURL` | `string` | Não | Endereço base da API de formulários do provedor. |
| `in.CustomConnectionData.Val.GenericAPIKey` | `Secret` | Não | Credencial ou chave de generic api key protegida em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.IDToken` | `Secret` | Não | Credencial ou chave de id token protegida em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.InstallationID` | `string` | Não | Identificação de installation vinculada a RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.InstanceEndpoint` | `string` | Não | Endereço da instância no provedor externo. |
| `in.CustomConnectionData.Val.InstanceName` | `string` | Não | Nome da instância no provedor externo. |
| `in.CustomConnectionData.Val.LongRedirectURL` | `*bool` | Não | Endereço de long redirect configurado em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.OAuthToken` | `Secret` | Não | Token OAuth 1.0/2.0 protegido em Secret. |
| `in.CustomConnectionData.Val.OAuthTokenSecret` | `Secret` | Não | Segredo do token OAuth 1.0 protegido em Secret. |
| `in.CustomConnectionData.Val.OAuthVerifier` | `string` | Não | Propriedade o auth verifier usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Password` | `Secret` | Não | Senha de autenticação protegida em Secret. |
| `in.CustomConnectionData.Val.PrivateKey` | `Secret` | Não | Credencial ou chave de private key protegida em RouterProxyRequestCustomConnectionDataVal. |
| `in.CustomConnectionData.Val.ProxyPassword` | `Secret` | Não | Propriedade proxy password usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.ProxyUsername` | `string` | Não | Propriedade proxy username usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.RedirectURL` | `string` | Não | Endereço de redirecionamento usado no fluxo OAuth ou Connect Link. |
| `in.CustomConnectionData.Val.RefreshToken` | `Secret` | Não | Token de renovação OAuth protegido em Secret. |
| `in.CustomConnectionData.Val.Region` | `string` | Não | Região geográfica ou datacenter da conta no provedor externo. |
| `in.CustomConnectionData.Val.Scope` | `json.RawMessage` | Não | Escopo OAuth em formato texto. |
| `in.CustomConnectionData.Val.ServerLocation` | `string` | Não | Propriedade server location usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Shop` | `string` | Não | Propriedade shop usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.SiteName` | `string` | Não | Propriedade site name usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.StatePrefix` | `string` | Não | Propriedade state prefix usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Subdomain` | `string` | Não | Subdomínio da conta no provedor externo. |
| `in.CustomConnectionData.Val.Token` | `Secret` | Não | Token de autenticação protegido em Secret. |
| `in.CustomConnectionData.Val.TokenType` | `string` | Não | Propriedade token type usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.Username` | `string` | Não | Nome de usuário usado na autenticação. |
| `in.CustomConnectionData.Val.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `in.CustomConnectionData.Val.WebhookSignature` | `string` | Não | Propriedade webhook signature usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.YourDomain` | `string` | Não | Propriedade your domain usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.CustomConnectionData.Val.YourServer` | `string` | Não | Propriedade your server usada no objeto RouterProxyRequestCustomConnectionDataVal da API Composio. |
| `in.Endpoint` | `string` | Sim | Caminho ou URL relativa do endpoint chamado no provedor externo. |
| `in.Method` | `string` | Sim | Verbo HTTP (GET, POST, PUT, PATCH ou DELETE) enviado na chamada proxy. |
| `in.Parameters.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Parameters.Type` | `string` | Sim | Categoria ou classificação do item. |
| `in.Parameters.Value` | `string` | Sim | Valor concreto armazenado quando o campo Nullable está preenchido e não nulo. |
| `in.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |

**Retorno:** `(ToolProxyResponse, *Response, error)`. Devolve status HTTP, cabeçalhos e corpo retornados pelo provedor (ToolProxyResponse), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BinaryData` | `*RouterProxyResponseBinaryData` | Propriedade binary data usada no objeto ToolProxyResponse da API Composio. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `Headers` | `json.RawMessage` | Cabeçalhos HTTP associados à requisição ou resposta. |
| `Status` | `float64` | Situação operacional atual do recurso. |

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
res, _, err := client.Tools.ProxyExecute(ctx, composio.ToolProxyRequest{
	ConnectedAccountID: "ca_ficticio123",
	Method:             "GET",
	Endpoint:           "/gmail/v1/users/me/profile",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Tools.RequiredScopes

Informa os escopos OAuth necessários para executar uma lista específica de ferramentas.

**Quando usar:** Use antes de criar uma AuthConfig para solicitar exatamente as permissões exigidas pelas ferramentas escolhidas.

**Rota da API:** `POST /api/v3.1/tools/scopes/required`

```go
func (s *ToolsService) RequiredScopes(ctx context.Context, in ToolScopesRequest) (ToolScopesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Tools` | `[]string` | Sim | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |

**Retorno:** `(ToolScopesResponse, *Response, error)`. Devolve o mapeamento de escopos obrigatórios por ferramenta (ToolScopesResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PerToolRequirements` | `[]ToolScopesResponsePerToolRequirementsItem` | Propriedade per tool requirements usada no objeto ToolScopesResponse da API Composio. |
| `ScopesRequired` | `[]string` | Propriedade scopes required usada no objeto ToolScopesResponse da API Composio. |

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
res, _, err := client.Tools.RequiredScopes(ctx, composio.ToolScopesRequest{
	Tools: []string{"GMAIL_SEND_EMAIL"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

