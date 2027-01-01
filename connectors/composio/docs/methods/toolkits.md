# Toolkits (Composio SDK para Go)

Catálogo de toolkits integrados (Gmail, Slack, GitHub etc.), escopos recomendados, cobertura e gestão de toolkits personalizados.

### Toolkits.All

Percorre automaticamente todas as páginas do catálogo de toolkits da Composio.

**Quando usar:** Use quando precisar indexar ou filtrar todos os toolkits disponíveis sem gerenciar cursor.

**Rota da API:** Iterador local que chama Toolkits.List página a página até o fim.

```go
func (s *ToolkitsService) All(ctx context.Context, opts *ToolkitListOptions) iter.Seq2[ToolkitSummary, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Category` | `string` | Não | Categoria usada para classificar ou filtrar toolkits. |
| `opts.ManagedBy` | `string` | Não | Filtra toolkits conforme quem gerencia a integração (Composio ou projeto). |
| `opts.Type` | `string` | Não | Categoria ou classificação do item. |
| `opts.SortBy` | `string` | Não | Critério de ordenação aplicado à listagem. |
| `opts.IncludeDeprecated` | `*bool` | Não | Quando true, inclui toolkits descontinuados na listagem. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[ToolkitSummary, error]`. Devolve um iterador Go (iter.Seq2) que entrega um resumo de toolkit por vez.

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
for tk, err := range client.Toolkits.All(ctx, &composio.ToolkitListOptions{Search: "google"}) {
	if err != nil {
		return err
	}
	fmt.Println(tk.Slug, tk.Name)
}
```

### Toolkits.Categories

Lista as categorias de classificação usadas no catálogo de toolkits da Composio.

**Quando usar:** Use para montar filtros de categoria ou agrupar aplicativos na interface.

**Rota da API:** `GET /api/v3.1/toolkits/categories`

```go
func (s *ToolkitsService) Categories(ctx context.Context) (Page[ToolkitSummaryMetaCategoriesItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `(Page[ToolkitSummaryMetaCategoriesItem], *Response, error)`. Devolve uma página de categorias de toolkits e os metadados HTTP.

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
page, _, err := client.Toolkits.Categories(ctx)
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Toolkits.Changelog

Consulta o histórico de versões e alterações publicadas nos toolkits da Composio.

**Quando usar:** Use para acompanhar atualizações e mudanças de versão nos toolkits usados pelo seu sistema.

**Rota da API:** `GET /api/v3.1/toolkits/changelog`

```go
func (s *ToolkitsService) Changelog(ctx context.Context, opts *ToolkitChangelogOptions) (ToolkitChangelogResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |

**Retorno:** `(ToolkitChangelogResponse, *Response, error)`. Devolve o histórico de mudanças de versões (ToolkitChangelogResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]ToolkitChangelogResponseItemsItem` | Registros retornados nesta página ou lista. |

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
res, _, err := client.Toolkits.Changelog(ctx, nil)
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Toolkits.CreateCustom

Cadastra um toolkit personalizado no projeto apontando para um servidor MCP ou API própria. Não repete automaticamente.

**Quando usar:** Use para integrar uma API interna da sua empresa no ecossistema da Composio.

**Rota da API:** `POST /api/v3.1/custom/toolkits`

```go
func (s *ToolkitsService) CreateCustom(ctx context.Context, in CustomToolkitCreateRequest) (CustomToolkitCreateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.AuthSchemes.AdditionalFields.GenericID.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.AuthSchemes.AdditionalFields.GenericID.DisplayName` | `string` | Sim | Nome amigável exibido na interface para o usuário. |
| `in.AuthSchemes.APIKeyField.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.AuthSchemes.APIKeyField.DisplayName` | `string` | Sim | Nome amigável exibido na interface para o usuário. |
| `in.AuthSchemes.DiscoveryURL` | `string` | Sim | Endereço de discovery configurado em CustomToolkitCreateRequestAuthSchemesItem. |
| `in.AuthSchemes.Headers` | `json.RawMessage` | Sim | Cabeçalhos HTTP associados à requisição ou resposta. |
| `in.AuthSchemes.Mode` | `string` | Sim | Modo de operação ou execução selecionado. |
| `in.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.LogoFile.Content` | `string` | Sim | Propriedade content usada no objeto CustomToolkitCreateRequestLogoFile da API Composio. |
| `in.LogoFile.MIMEType` | `string` | Sim | Propriedade mime type usada no objeto CustomToolkitCreateRequestLogoFile da API Composio. |
| `in.MCPURL` | `string` | Sim | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `in.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.UserID` | `string` | Sim | Identificador do usuário final na sua aplicação. |

**Retorno:** `(CustomToolkitCreateResponse, *Response, error)`. Devolve o toolkit personalizado criado (CustomToolkitCreateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectLink` | `*CustomToolkitCreateResponseConnectLink` | Propriedade connect link usada no objeto CustomToolkitCreateResponse da API Composio. |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |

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
res, _, err := client.Toolkits.CreateCustom(ctx, composio.CustomToolkitCreateRequest{
	Name:   "ERP Interno",
	MCPURL: "https://erp.example.com/mcp",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.DeleteCustom

Remove permanentemente um toolkit personalizado. Atenção: não pode ser desfeita e pode revogar contas vinculadas. Nunca repete automaticamente.

**Quando usar:** Use para apagar definitivamente um toolkit customizado descontinuado.

**Rota da API:** `DELETE /api/v3.1/custom/toolkits/{slug}`

```go
func (s *ToolkitsService) DeleteCustom(ctx context.Context, slug string, opts *CustomToolkitDeleteOptions) (CustomToolkitDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `slug` | `string` | Sim | Slug identificador do recurso na rota da API. |
| `opts.RevokeOnDelete` | `*bool` | Não | Quando true, revoga tokens no provedor externo antes de apagar o registro. |

**Retorno:** `(CustomToolkitDeleteResponse, *Response, error)`. Devolve a confirmação da exclusão (CustomToolkitDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthConfigsDeleted` | `float64` | Propriedade auth configs deleted usada no objeto CustomToolkitDeleteResponse da API Composio. |
| `ConnectedAccountsDeleted` | `float64` | Propriedade connected accounts deleted usada no objeto CustomToolkitDeleteResponse da API Composio. |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `RevokeJobIDs` | `[]string` | Identificação de revoke job i ds vinculada a CustomToolkitDeleteResponse. |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |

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
res, _, err := client.Toolkits.DeleteCustom(ctx, "erp-interno", nil)
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.Get

Consulta os detalhes completos de um toolkit pelo slug, incluindo esquemas de autenticação e metadados.

**Quando usar:** Use para ver como autenticar e configurar um aplicativo específico.

**Rota da API:** `GET /api/v3.1/toolkits/{slug}`

```go
func (s *ToolkitsService) Get(ctx context.Context, slug string, opts *ToolkitOptions) (Toolkit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `slug` | `string` | Sim | Slug identificador do recurso na rota da API. |
| `opts.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |

**Retorno:** `(Toolkit, *Response, error)`. Devolve os detalhes completos do toolkit (Toolkit) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Access` | `string` | Propriedade access usada no objeto Toolkit da API Composio. |
| `AuthConfigDetails` | `[]ToolkitAuthConfigDetailsItem` | Propriedade auth config details usada no objeto Toolkit da API Composio. |
| `AuthGuideURL` | `string` | Endereço de auth guide configurado em Toolkit. |
| `BaseURL` | `string` | Endereço base HTTPS da API do provedor. |
| `ComposioManagedAuth` | `[]ToolkitComposioManagedAuthItem` | Propriedade composio managed auth usada no objeto Toolkit da API Composio. |
| `ComposioManagedAuthSchemes` | `[]string` | Propriedade composio managed auth schemes usada no objeto Toolkit da API Composio. |
| `Deprecated` | `*ToolkitDeprecated` | Propriedade deprecated usada no objeto Toolkit da API Composio. |
| `DocsURL` | `string` | Endereço de docs configurado em Toolkit. |
| `Enabled` | `bool` | Indica se o recurso está habilitado. |
| `GetCurrentUserEndpoint` | `string` | Propriedade get current user endpoint usada no objeto Toolkit da API Composio. |
| `GetCurrentUserEndpointMethod` | `string` | Propriedade get current user endpoint method usada no objeto Toolkit da API Composio. |
| `Instant` | `*ToolkitSummaryInstant` | Opções de ativação imediata e pré-carregamento no Tool Router. |
| `IsLocalToolkit` | `bool` | Sinalizador booleano que controla is local toolkit em Toolkit. |
| `Meta` | `*ToolkitMeta` | Propriedade meta usada no objeto Toolkit da API Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |
| `ToolkitType` | `string` | Propriedade toolkit type usada no objeto Toolkit da API Composio. |
| `Type` | `string` | Categoria ou classificação do item. |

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
tk, _, err := client.Toolkits.Get(ctx, "gmail", nil)
if err != nil {
	return err
}
fmt.Println(tk.Slug, tk.Name)
```

### Toolkits.List

Lista uma página de toolkits disponíveis na Composio com filtros por categoria, busca e tipo.

**Quando usar:** Use para explorar aplicativos integráveis e descobrir seus slugs.

**Rota da API:** `GET /api/v3.1/toolkits`

```go
func (s *ToolkitsService) List(ctx context.Context, opts *ToolkitListOptions) (Page[ToolkitSummary], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Category` | `string` | Não | Categoria usada para classificar ou filtrar toolkits. |
| `opts.ManagedBy` | `string` | Não | Filtra toolkits conforme quem gerencia a integração (Composio ou projeto). |
| `opts.Type` | `string` | Não | Categoria ou classificação do item. |
| `opts.SortBy` | `string` | Não | Critério de ordenação aplicado à listagem. |
| `opts.IncludeDeprecated` | `*bool` | Não | Quando true, inclui toolkits descontinuados na listagem. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[ToolkitSummary], *Response, error)`. Devolve uma página de resumos de toolkits (Page[ToolkitSummary]) e os metadados HTTP.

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
page, _, err := client.Toolkits.List(ctx, &composio.ToolkitListOptions{Search: "gmail"})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Toolkits.ListMulti

Busca em uma única chamada um conjunto específico de toolkits informando seus slugs.

**Quando usar:** Use quando já sabe os slugs exatos dos aplicativos e quer carregar todos de uma vez.

**Rota da API:** `POST /api/v3.1/toolkits/multi`

```go
func (s *ToolkitsService) ListMulti(ctx context.Context, in ToolkitMultiRequest) (Page[ToolkitSummary], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Category` | `string` | Não | Categoria usada para classificar ou filtrar toolkits. |
| `in.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `in.Limit` | `*float64` | Não | Quantidade máxima de itens retornados por página. |
| `in.ManagedBy` | `string` | Não | Filtra toolkits conforme quem gerencia a integração (Composio ou projeto). |
| `in.SortBy` | `string` | Não | Critério de ordenação aplicado à listagem. |
| `in.Toolkits` | `[]string` | Não | Lista de toolkits incluídos ou filtrados. |

**Retorno:** `(Page[ToolkitSummary], *Response, error)`. Devolve uma página com os toolkits solicitados (Page[ToolkitSummary]) e os metadados HTTP.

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
page, _, err := client.Toolkits.ListMulti(ctx, composio.ToolkitMultiRequest{
	Toolkits: []string{"gmail", "slack"},
})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Toolkits.ListScopes

Lista os escopos de permissão suportados por um toolkit para um esquema de autenticação.

**Quando usar:** Use para escolher exatamente quais permissões OAuth solicitar ao usuário final.

**Rota da API:** `GET /api/v3.1/toolkits/{toolkit_slug}/scopes`

```go
func (s *ToolkitsService) ListScopes(ctx context.Context, toolkitSlug string, opts *ToolkitScopesOptions) (ToolkitScopesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.AuthScheme` | `string` | Não | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `opts.ToolkitVersion` | `string` | Não | Versão específica do toolkit a consultar ou executar. |

**Retorno:** `(ToolkitScopesResponse, *Response, error)`. Devolve a lista de escopos disponíveis (ToolkitScopesResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthScheme` | `string` | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `Scopes` | `[]ToolkitScopesResponseScopesItem` | Lista de escopos OAuth solicitados ou cobertos. |
| `ToolkitVersion` | `string` | Versão específica do toolkit a consultar ou executar. |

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
res, _, err := client.Toolkits.ListScopes(ctx, "gmail", &composio.ToolkitScopesOptions{AuthScheme: "OAUTH2"})
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.RecommendScopes

Sugere o conjunto mínimo de escopos recomendados para um toolkit conforme o uso pretendido.

**Quando usar:** Use para pedir apenas as permissões estritamente necessárias no consentimento OAuth.

**Rota da API:** `POST /api/v3.1/toolkits/{toolkit_slug}/scopes/recommended`

```go
func (s *ToolkitsService) RecommendScopes(ctx context.Context, toolkitSlug string, in RecommendScopesRequest) (RecommendScopesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `in.AuthScheme` | `string` | Não | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.AvailableScopes` | `[]string` | Não | Lista de escopos disponíveis para seleção na recomendação. |
| `in.Exclude` | `[]string` | Não | Itens ou escopos excluídos explicitamente do cálculo. |
| `in.GrantContext` | `json.RawMessage` | Não | Contexto adicional em JSON usado na recomendação de escopos. |
| `in.Include` | `[]string` | Não | Itens ou escopos incluídos explicitamente no cálculo. |
| `in.ToolkitVersion` | `string` | Não | Versão específica do toolkit a consultar ou executar. |
| `in.Tools` | `[]string` | Sim | Lista de ferramentas incluídas, permitidas ou analisadas. |

**Retorno:** `(RecommendScopesResponse, *Response, error)`. Devolve os escopos recomendados (RecommendScopesResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthScheme` | `string` | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `GrantContext` | `json.RawMessage` | Contexto adicional em JSON usado na recomendação de escopos. |
| `Scopes` | `*RecommendScopesResponseScopes` | Lista de escopos OAuth solicitados ou cobertos. |
| `ToolkitVersion` | `string` | Versão específica do toolkit a consultar ou executar. |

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
res, _, err := client.Toolkits.RecommendScopes(ctx, "gmail", composio.RecommendScopesRequest{
	AuthScheme: "OAUTH2",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.ScopeCoverage

Verifica quais ferramentas de um toolkit ficam cobertas por uma lista informada de escopos.

**Quando usar:** Use para validar antes de conectar se os escopos escolhidos atendem às ferramentas desejadas.

**Rota da API:** `POST /api/v3.1/toolkits/{toolkit_slug}/scopes/coverage`

```go
func (s *ToolkitsService) ScopeCoverage(ctx context.Context, toolkitSlug string, in ScopeCoverageRequest) (ScopeCoverageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `in.AuthScheme` | `string` | Não | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `in.Scopes` | `[]string` | Sim | Lista de escopos OAuth solicitados ou cobertos. |
| `in.ToolkitVersion` | `string` | Não | Versão específica do toolkit a consultar ou executar. |

**Retorno:** `(ScopeCoverageResponse, *Response, error)`. Devolve o relatório de cobertura de ferramentas (ScopeCoverageResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthScheme` | `string` | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `CoveredTools` | `[]string` | Propriedade covered tools usada no objeto ScopeCoverageResponse da API Composio. |
| `PartiallyCoveredTools` | `[]ScopeCoverageResponseToolsItem` | Propriedade partially covered tools usada no objeto ScopeCoverageResponse da API Composio. |
| `ToolkitVersion` | `string` | Versão específica do toolkit a consultar ou executar. |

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
res, _, err := client.Toolkits.ScopeCoverage(ctx, "gmail", composio.ScopeCoverageRequest{
	AuthScheme: "OAUTH2",
	Scopes:     []string{"https://www.googleapis.com/auth/gmail.readonly"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.ScopeGrantContext

Consulta o contexto de concessão de escopos de um toolkit para orientar o fluxo de autorização.

**Quando usar:** Use quando precisar entender restrições ou pré-requisitos de escopos de um provedor.

**Rota da API:** `GET /api/v3.1/toolkits/{toolkit_slug}/scopes/grant_context`

```go
func (s *ToolkitsService) ScopeGrantContext(ctx context.Context, toolkitSlug string, opts *ScopeGrantContextOptions) (ScopeGrantContextResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `toolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.AuthScheme` | `string` | Não | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `opts.ToolkitVersion` | `string` | Não | Versão específica do toolkit a consultar ou executar. |

**Retorno:** `(ScopeGrantContextResponse, *Response, error)`. Devolve o contexto de concessão de escopos (ScopeGrantContextResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AuthScheme` | `string` | Esquema de autenticação adotado pelo toolkit (como OAUTH2, API_KEY ou BEARER_TOKEN). |
| `DefaultGrantContext` | `json.RawMessage` | Propriedade default grant context usada no objeto ScopeGrantContextResponse da API Composio. |
| `GrantContextDimensions` | `[]ScopeGrantContextResponseDimensionsItem` | Propriedade grant context dimensions usada no objeto ScopeGrantContextResponse da API Composio. |
| `ToolkitVersion` | `string` | Versão específica do toolkit a consultar ou executar. |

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
res, _, err := client.Toolkits.ScopeGrantContext(ctx, "gmail", &composio.ScopeGrantContextOptions{AuthScheme: "OAUTH2"})
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.SyncCustom

Sincroniza as ferramentas expostas por um toolkit personalizado conectado. Não repete automaticamente.

**Quando usar:** Use após publicar novas operações no seu servidor MCP ou API customizada.

**Rota da API:** `POST /api/v3.1/custom/toolkits/sync`

```go
func (s *ToolkitsService) SyncCustom(ctx context.Context, in CustomToolkitSyncRequest) (CustomToolkitSyncResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.ConnectedAccountID` | `string` | Não | Identificador da conta conectada que fornecerá credenciais. |
| `in.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |

**Retorno:** `(CustomToolkitSyncResponse, *Response, error)`. Devolve o resultado da sincronização (CustomToolkitSyncResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |
| `SyncedCount` | `float64` | Propriedade synced count usada no objeto CustomToolkitSyncResponse da API Composio. |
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
res, _, err := client.Toolkits.SyncCustom(ctx, composio.CustomToolkitSyncRequest{
	Slug:               "erp-interno",
	ConnectedAccountID: "ca_ficticio123",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Toolkits.UpdateCustom

Atualiza nome, logotipo ou configuração de chave de um toolkit personalizado. Não repete automaticamente.

**Quando usar:** Use para ajustar metadados de um toolkit customizado já registrado.

**Rota da API:** `PATCH /api/v3.1/custom/toolkits/{slug}`

```go
func (s *ToolkitsService) UpdateCustom(ctx context.Context, slug string, in CustomToolkitUpdateRequest) (SuccessResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `slug` | `string` | Sim | Slug identificador do recurso na rota da API. |
| `in.APIKeyField.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.APIKeyField.DisplayName` | `string` | Sim | Nome amigável exibido na interface para o usuário. |
| `in.LogoFile.Content` | `string` | Sim | Propriedade content usada no objeto CustomToolkitCreateRequestLogoFile da API Composio. |
| `in.LogoFile.MIMEType` | `string` | Sim | Propriedade mime type usada no objeto CustomToolkitCreateRequestLogoFile da API Composio. |
| `in.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |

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
res, _, err := client.Toolkits.UpdateCustom(ctx, "erp-interno", composio.CustomToolkitUpdateRequest{
	Name: "ERP Interno v2",
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Toolkits.UpsertCustom

Cria ou atualiza de forma declarativa um toolkit personalizado a partir do slug e da configuração. Não repete automaticamente.

**Quando usar:** Use em automações de deploy para manter o toolkit personalizado sincronizado com o repositório.

**Rota da API:** `POST /api/v3.1/custom/toolkits/upsert`

```go
func (s *ToolkitsService) UpsertCustom(ctx context.Context, in CustomToolkitUpsertRequest) (CustomToolkitUpsertResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.ToolkitConfig.AuthSchemes.AdditionalFields.GenericID.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.ToolkitConfig.AuthSchemes.AdditionalFields.GenericID.DisplayName` | `string` | Sim | Nome amigável exibido na interface para o usuário. |
| `in.ToolkitConfig.AuthSchemes.APIKeyField.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.ToolkitConfig.AuthSchemes.APIKeyField.DisplayName` | `string` | Sim | Nome amigável exibido na interface para o usuário. |
| `in.ToolkitConfig.AuthSchemes.DiscoveryURL` | `string` | Sim | Endereço de discovery configurado em CustomToolkitCreateRequestAuthSchemesItem. |
| `in.ToolkitConfig.AuthSchemes.Headers` | `json.RawMessage` | Sim | Cabeçalhos HTTP associados à requisição ou resposta. |
| `in.ToolkitConfig.AuthSchemes.Mode` | `string` | Sim | Modo de operação ou execução selecionado. |
| `in.ToolkitConfig.LogoFile.Content` | `string` | Sim | Propriedade content usada no objeto CustomToolkitCreateRequestLogoFile da API Composio. |
| `in.ToolkitConfig.LogoFile.MIMEType` | `string` | Sim | Propriedade mime type usada no objeto CustomToolkitCreateRequestLogoFile da API Composio. |
| `in.ToolkitConfig.MCPURL` | `string` | Não | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `in.ToolkitConfig.Name` | `string` | Não | Nome de exibição do recurso. |

**Retorno:** `(CustomToolkitUpsertResponse, *Response, error)`. Devolve o resultado do upsert (CustomToolkitUpsertResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |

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
res, _, err := client.Toolkits.UpsertCustom(ctx, composio.CustomToolkitUpsertRequest{
	Slug: "erp-interno",
})
if err != nil {
	return err
}
fmt.Println(res)
```

