# AuthConfigs (Composio SDK para Go)

Gestão das configurações de autenticação (OAuth, API Key, Basic) usadas para conectar contas externas na Composio.

### AuthConfigs.All

Percorre automaticamente todas as páginas de configurações de autenticação do projeto.

**Quando usar:** Use quando quiser listar todas as configurações sem controlar o cursor manualmente.

**Rota da API:** Iterador local que chama AuthConfigs.List página a página até o fim.

```go
func (s *AuthConfigsService) All(ctx context.Context, opts *AuthConfigListOptions) iter.Seq2[AuthConfigSummary, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.IsComposioManaged` | `string` | Não | Indica se a autenticação usa o aplicativo OAuth gerenciado pela Composio. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.DeprecatedAppID` | `string` | Não | Identificação de deprecated app vinculada a AuthConfigListOptions. |
| `opts.DeprecatedStatus` | `string` | Não | Propriedade deprecated status usada no objeto AuthConfigListOptions da API Composio. |
| `opts.ShowDisabled` | `*bool` | Não | Quando true, inclui itens desabilitados nos resultados. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[AuthConfigSummary, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma configuração de autenticação por vez.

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
for cfg, err := range client.AuthConfigs.All(ctx, &composio.AuthConfigListOptions{ToolkitSlug: "gmail"}) {
	if err != nil {
		return err
	}
	fmt.Println(cfg.ID, cfg.Name)
}
```

### AuthConfigs.Create

Cria uma nova configuração de autenticação para um toolkit no projeto. Não repete automaticamente em falha.

**Quando usar:** Use para registrar um app OAuth próprio ou habilitar autenticação gerenciada para um toolkit.

**Rota da API:** `POST /api/v3.1/auth_configs`

```go
func (s *AuthConfigsService) Create(ctx context.Context, in AuthConfigCreateRequest) (AuthConfigCreateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.AuthConfig.AuthScheme` | `string` | Não | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.AuthConfig.Credentials.Scopes` | `json.RawMessage` | Não | Lista de escopos OAuth solicitados ou cobertos. |
| `in.AuthConfig.Credentials.UserScopes` | `json.RawMessage` | Não | Propriedade user scopes usada no objeto AuthConfigCreateRequestAuthConfigCredentials da API Composio. |
| `in.AuthConfig.IsEnabledForToolRouter` | `*bool` | Não | Indica se esta configuração de autenticação fica visível no Tool Router. |
| `in.AuthConfig.ManagedAppID` | `string` | Não | Identificador do aplicativo gerenciado pela Composio. |
| `in.AuthConfig.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.AuthConfig.ProxyConfig.ProxyAuthKey` | `Secret` | Não | Credencial ou chave de proxy auth key protegida em AuthConfigCreateRequestAuthConfigProxyConfig. |
| `in.AuthConfig.ProxyConfig.ProxyURL` | `string` | Não | Endereço de proxy configurado em AuthConfigCreateRequestAuthConfigProxyConfig. |
| `in.AuthConfig.RestrictToFollowingTools` | `[]string` | Não | Restringe o uso desta configuração apenas às ferramentas listadas. |
| `in.AuthConfig.SealedCredentials` | `json.RawMessage` | Não | Propriedade sealed credentials usada no objeto AuthConfigCreateRequestAuthConfig da API Composio. |
| `in.AuthConfig.SharedConnectionFields` | `json.RawMessage` | Não | Propriedade shared connection fields usada no objeto AuthConfigCreateRequestAuthConfig da API Composio. |
| `in.AuthConfig.SharedCredentials` | `json.RawMessage` | Não | Propriedade shared credentials usada no objeto AuthConfigCreateRequestAuthConfig da API Composio. |
| `in.AuthConfig.ToolAccessConfig.ToolsForConnectedAccountCreation` | `[]string` | Não | Propriedade tools for connected account creation usada no objeto AuthConfigCreateRequestAccessConfig da API Composio. |
| `in.AuthConfig.Type` | `string` | Não | Categoria ou classificação do item. |
| `in.Toolkit.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |

**Retorno:** `(AuthConfigCreateResponse, *Response, error)`. Devolve a configuração recém-criada (AuthConfigCreateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthConfig` | `*AuthConfigCreateResponseAuthConfig` | Configuração de autenticação vinculada à operação. |
| `Toolkit` | `*AuthConfigCreateResponseToolkit` | Aplicativo externo integrado associado à operação. |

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
res, _, err := client.AuthConfigs.Create(ctx, composio.AuthConfigCreateRequest{
	Toolkit: &composio.AuthConfigCreateRequestToolkit{Slug: "gmail"},
})
if err != nil {
	return err
}
fmt.Println(res.AuthConfig.ID)
```

### AuthConfigs.Delete

Remove permanentemente uma configuração de autenticação. Atenção: não pode ser desfeita e pode revogar contas ligadas a ela quando RevokeOnDelete for true. Nunca repete automaticamente.

**Quando usar:** Use para excluir definitivamente uma configuração de autenticação que não será mais utilizada.

**Rota da API:** `DELETE /api/v3.1/auth_configs/{nanoid}`

```go
func (s *AuthConfigsService) Delete(ctx context.Context, nanoID string, opts *AuthConfigDeleteOptions) (AuthConfigDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `opts.RevokeOnDelete` | `*bool` | Não | Quando true, revoga tokens no provedor externo antes de apagar o registro. |

**Retorno:** `(AuthConfigDeleteResponse, *Response, error)`. Devolve a confirmação da remoção (AuthConfigDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
| `RevokeJobID` | `string` | Identificação de revoke job vinculada a AuthConfigDeleteResponse. |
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
res, _, err := client.AuthConfigs.Delete(ctx, "ac_ficticio123", nil)
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### AuthConfigs.Get

Consulta os detalhes completos de uma configuração de autenticação pelo nanoID.

**Quando usar:** Use quando já possui o identificador e precisa inspecionar escopos, status ou credenciais.

**Rota da API:** `GET /api/v3.1/auth_configs/{nanoid}`

```go
func (s *AuthConfigsService) Get(ctx context.Context, nanoID string) (AuthConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |

**Retorno:** `(AuthConfig, *Response, error)`. Devolve a configuração de autenticação completa (AuthConfig) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthScheme` | `string` | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `CreatedBy` | `string` | Propriedade created by usada no objeto AuthConfig da API Composio. |
| `Credentials` | `json.RawMessage` | Credenciais da configuração de autenticação. |
| `ExpectedInputFields` | `[]AuthConfigSummaryExpectedInputFieldsItem` | Propriedade expected input fields usada no objeto AuthConfig da API Composio. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `IsComposioManaged` | `bool` | Indica se a autenticação usa o aplicativo OAuth gerenciado pela Composio. |
| `IsEnabledForToolRouter` | `bool` | Indica se esta configuração de autenticação fica visível no Tool Router. |
| `KeyringRouted` | `bool` | Propriedade keyring routed usada no objeto AuthConfig da API Composio. |
| `LastUpdatedAt` | `string` | Registro temporal de last updated at em AuthConfig. |
| `ManagedAppID` | `string` | Identificador do aplicativo gerenciado pela Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `NoOfConnections` | `float64` | Propriedade no of connections usada no objeto AuthConfig da API Composio. |
| `ProxyConfig` | `*AuthConfigSummaryProxyConfig` | Configuração de proxy HTTP para as chamadas do toolkit. |
| `RestrictToFollowingTools` | `[]string` | Restringe o uso desta configuração apenas às ferramentas listadas. |
| `SharedConnectionFields` | `json.RawMessage` | Propriedade shared connection fields usada no objeto AuthConfig da API Composio. |
| `SharedCredentials` | `json.RawMessage` | Propriedade shared credentials usada no objeto AuthConfig da API Composio. |
| `Status` | `string` | Situação operacional atual do recurso. |
| `ToolAccessConfig` | `*AuthConfigSummaryToolAccessConfig` | Propriedade tool access config usada no objeto AuthConfig da API Composio. |
| `Toolkit` | `*AuthConfigSummaryToolkit` | Aplicativo externo integrado associado à operação. |
| `Type` | `string` | Categoria ou classificação do item. |
| `UUID` | `string` | Identificador UUID único do recurso. |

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
cfg, _, err := client.AuthConfigs.Get(ctx, "ac_ficticio123")
if err != nil {
	return err
}
fmt.Println(cfg.ID, cfg.Name)
```

### AuthConfigs.List

Lista uma página de configurações de autenticação (OAuth, API Key etc.) cadastradas no projeto.

**Quando usar:** Use para descobrir o nanoID da configuração de autenticação de um toolkit antes de conectar contas.

**Rota da API:** `GET /api/v3.1/auth_configs`

```go
func (s *AuthConfigsService) List(ctx context.Context, opts *AuthConfigListOptions) (Page[AuthConfigSummary], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.IsComposioManaged` | `string` | Não | Indica se a autenticação usa o aplicativo OAuth gerenciado pela Composio. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.DeprecatedAppID` | `string` | Não | Identificação de deprecated app vinculada a AuthConfigListOptions. |
| `opts.DeprecatedStatus` | `string` | Não | Propriedade deprecated status usada no objeto AuthConfigListOptions da API Composio. |
| `opts.ShowDisabled` | `*bool` | Não | Quando true, inclui itens desabilitados nos resultados. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[AuthConfigSummary], *Response, error)`. Devolve uma página de configurações de autenticação (Page[AuthConfigSummary]) e os metadados HTTP.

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
page, _, err := client.AuthConfigs.List(ctx, &composio.AuthConfigListOptions{ToolkitSlug: "gmail"})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### AuthConfigs.Update

Atualiza nome, credenciais, escopos ou ferramentas permitidas de uma configuração de autenticação. Não repete automaticamente.

**Quando usar:** Use para rotacionar credenciais OAuth ou restringir ferramentas autorizadas em uma configuração existente.

**Rota da API:** `PATCH /api/v3.1/auth_configs/{nanoid}`

```go
func (s *AuthConfigsService) Update(ctx context.Context, nanoID string, in AuthConfigUpdateRequest) (AuthConfigUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.Credentials.Scopes` | `json.RawMessage` | Não | Lista de escopos OAuth solicitados ou cobertos. |
| `in.Credentials.UserScopes` | `json.RawMessage` | Não | Propriedade user scopes usada no objeto AuthConfigCreateRequestAuthConfigCredentials da API Composio. |
| `in.IsEnabledForToolRouter` | `*bool` | Não | Indica se esta configuração de autenticação fica visível no Tool Router. |
| `in.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.ProxyConfig.ProxyAuthKey` | `Secret` | Não | Credencial ou chave de proxy auth key protegida em AuthConfigCreateRequestAuthConfigProxyConfig. |
| `in.ProxyConfig.ProxyURL` | `string` | Não | Endereço de proxy configurado em AuthConfigCreateRequestAuthConfigProxyConfig. |
| `in.RestrictToFollowingTools` | `[]string` | Não | Restringe o uso desta configuração apenas às ferramentas listadas. |
| `in.Scopes` | `json.RawMessage` | Não | Lista de escopos OAuth solicitados ou cobertos. |
| `in.SealedCredentials` | `json.RawMessage` | Não | Propriedade sealed credentials usada no objeto AuthConfigUpdateRequest da API Composio. |
| `in.SharedConnectionFields` | `json.RawMessage` | Não | Propriedade shared connection fields usada no objeto AuthConfigUpdateRequest da API Composio. |
| `in.SharedCredentials` | `json.RawMessage` | Não | Propriedade shared credentials usada no objeto AuthConfigUpdateRequest da API Composio. |
| `in.ToolAccessConfig.ToolsAvailableForExecution` | `[]string` | Não | Propriedade tools available for execution usada no objeto AuthConfigUpdateRequestToolAccessConfig da API Composio. |
| `in.ToolAccessConfig.ToolsForConnectedAccountCreation` | `[]string` | Não | Propriedade tools for connected account creation usada no objeto AuthConfigUpdateRequestToolAccessConfig da API Composio. |
| `in.Type` | `string` | Sim | Categoria ou classificação do item. |
| `in.UserScopes` | `json.RawMessage` | Não | Propriedade user scopes usada no objeto AuthConfigUpdateRequest da API Composio. |

**Retorno:** `(AuthConfigUpdateResponse, *Response, error)`. Devolve a confirmação da atualização (AuthConfigUpdateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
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
res, _, err := client.AuthConfigs.Update(ctx, "ac_ficticio123", composio.AuthConfigUpdateRequest{
	Name: "Gmail Producao",
})
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### AuthConfigs.UpdateStatus

Altera o status de uma configuração de autenticação (por exemplo, habilitada ou desabilitada). Não repete automaticamente.

**Quando usar:** Use para pausar ou reativar uma configuração de autenticação sem apagá-la.

**Rota da API:** `PATCH /api/v3.1/auth_configs/{nanoid}/{status}`

```go
func (s *AuthConfigsService) UpdateStatus(ctx context.Context, nanoID string, status string) (AuthConfigUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `status` | `string` | Sim | Novo status aplicado à configuração de autenticação. |

**Retorno:** `(AuthConfigUpdateResponse, *Response, error)`. Devolve a confirmação da alteração de status (AuthConfigUpdateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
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
res, _, err := client.AuthConfigs.UpdateStatus(ctx, "ac_ficticio123", "DISABLED")
if err != nil {
	return err
}
fmt.Println(res.Message)
```

