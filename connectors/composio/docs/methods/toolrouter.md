# ToolRouter (Composio SDK para Go)

Orquestração de sessões do Tool Router da Composio: busca semântica de ferramentas, execução direta e proxy, links de conta e arquivos montados.

### ToolRouter.AttachSession

Anexa recursos ou opções experimentais a uma sessão existente do Tool Router. Não repete automaticamente.

**Quando usar:** Use quando precisar acoplar recursos adicionais a uma sessão já aberta.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/attach`

```go
func (s *ToolRouterService) AttachSession(ctx context.Context, sessionID string, in RouterAttachRequest) (RouterSession, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.Experimental.CustomToolkits.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomToolkits.Tools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Tools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Tools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Tools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomTools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomTools.ExtendsToolkit` | `string` | Não | Propriedade extends toolkit usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomTools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomTools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |

**Retorno:** `(RouterSession, *Response, error)`. Devolve a sessão atualizada após o vínculo (RouterSession) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Config` | `*RouterSessionConfig` | Objeto de configuração detalhada do recurso. |
| `ConfigVersion` | `int64` | Propriedade config version usada no objeto RouterSession da API Composio. |
| `Experimental` | `*RouterSessionExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `MCP` | `*RouterSessionMCP` | Propriedade mcp usada no objeto RouterSession da API Composio. |
| `SessionID` | `string` | Identificador único da sessão do Tool Router. |
| `ToolRouterTools` | `[]string` | Propriedade tool router tools usada no objeto RouterSession da API Composio. |
| `Warnings` | `[]RouterSessionWarningsItem` | Propriedade warnings usada no objeto RouterSession da API Composio. |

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
sess, _, err := client.ToolRouter.AttachSession(ctx, "sess_ficticia123", composio.RouterAttachRequest{
	Experimental: &composio.RouterAttachRequestExperimental{CustomToolkits: []composio.RouterSessionCreateRequestToolkitsItem{}},
})
if err != nil {
	return err
}
fmt.Println(sess.SessionID)
```

### ToolRouter.ConfigHistory

Lista o histórico de alterações de configuração de uma sessão do Tool Router.

**Quando usar:** Use para auditar mudanças feitas durante o ciclo de vida de uma sessão.

**Rota da API:** `GET /api/v3.1/tool_router/session/{session_id}/config_history`

```go
func (s *ToolRouterService) ConfigHistory(ctx context.Context, sessionID string, opts *RouterHistoryOptions) (Page[RouterHistoryItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[RouterHistoryItem], *Response, error)`. Devolve uma página de registros de histórico (Page[RouterHistoryItem]) e os metadados HTTP.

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
page, _, err := client.ToolRouter.ConfigHistory(ctx, "sess_ficticia123", &composio.RouterHistoryOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### ToolRouter.CreateSession

Abre uma nova sessão do Tool Router para orquestrar busca e execução de ferramentas para um usuário ou agente. Não repete automaticamente.

**Quando usar:** Use no início de uma conversa ou fluxo de agente para isolar contas conectadas, toolkits e arquivos montados.

**Rota da API:** `POST /api/v3.1/tool_router/session`

```go
func (s *ToolRouterService) CreateSession(ctx context.Context, in RouterSessionCreateRequest) (RouterSession, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.AuthConfigs` | `json.RawMessage` | Não | Mapa ou lista de configurações de autenticação usadas na sessão. |
| `in.ConnectedAccounts` | `json.RawMessage` | Não | Mapa ou lista de contas conectadas disponíveis na sessão. |
| `in.Execute.EnableMultiExecute` | `*bool` | Não | Sinalizador booleano que controla enable multi execute em RouterSessionCreateRequestExecute. |
| `in.Experimental.AssistivePromptConfig.UserTimezone` | `string` | Não | Propriedade user timezone usada no objeto RouterSessionCreateRequestPromptConfig da API Composio. |
| `in.Experimental.CustomToolkits.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomToolkits.Tools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Tools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Tools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Tools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomTools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomTools.ExtendsToolkit` | `string` | Não | Propriedade extends toolkit usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomTools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomTools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.DisablePlanSearch` | `*bool` | Não | Propriedade disable plan search usada no objeto RouterSessionCreateRequestExperimental da API Composio. |
| `in.Experimental.FastMode` | `*bool` | Não | Propriedade fast mode usada no objeto RouterSessionCreateRequestExperimental da API Composio. |
| `in.Experimental.LinkURLOverwrite` | `string` | Não | Propriedade link url overwrite usada no objeto RouterSessionCreateRequestExperimental da API Composio. |
| `in.Experimental.NoElicitationSupportFallback` | `string` | Não | Propriedade no elicitation support fallback usada no objeto RouterSessionCreateRequestExperimental da API Composio. |
| `in.Experimental.Permissions.Default` | `string` | Sim | Propriedade default usada no objeto RouterSessionCreateRequestPermissions da API Composio. |
| `in.Experimental.Permissions.Overrides` | `json.RawMessage` | Não | Propriedade overrides usada no objeto RouterSessionCreateRequestPermissions da API Composio. |
| `in.Experimental.RestrictEgressToComposio` | `*bool` | Não | Propriedade restrict egress to composio usada no objeto RouterSessionCreateRequestExperimental da API Composio. |
| `in.Experimental.SessionConfigID` | `string` | Não | Identificador da configuração reutilizável de sessão. |
| `in.Experimental.SubmitFeedback.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Hooks.AppliesTo.Toolkits` | `[]string` | Não | Lista de toolkits incluídos ou filtrados. |
| `in.Hooks.Handler.Action` | `string` | Sim | Propriedade action usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.Condition` | `string` | Sim | Propriedade condition usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.FallbackAction` | `string` | Sim | Propriedade fallback action usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.TimeoutMs` | `*int64` | Não | Propriedade timeout ms usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.Type` | `string` | Sim | Categoria ou classificação do item. |
| `in.Hooks.ID` | `string` | Sim | Identificador único do registro na Composio. |
| `in.Hooks.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.Hooks.Type` | `string` | Sim | Categoria ou classificação do item. |
| `in.Instant.ReturnInstantCharge` | `*bool` | Não | Propriedade return instant charge usada no objeto InstantConfig da API Composio. |
| `in.Instant.ReturnPricesInSearch` | `*bool` | Não | Propriedade return prices in search usada no objeto InstantConfig da API Composio. |
| `in.Instant.Toolkits.Enable` | `[]string` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Instant.Toolkits.Disable` | `[]string` | Não | Propriedade disable usada no objeto InstantToolkitFilter da API Composio. |
| `in.Instant.Toolkits.Enabled` | `[]string` | Não | Indica se o recurso está habilitado. |
| `in.Instant.Toolkits.Disabled` | `[]string` | Não | Indica se o recurso está desativado. |
| `in.Instant.Tools` | `map[string]InstantToolkitFilter` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.Instant.Supported` | `*bool` | Não | Propriedade supported usada no objeto InstantConfig da API Composio. |
| `in.Instant.Price.Amount` | `string` | Não | Propriedade amount usada no objeto InstantPrice da API Composio. |
| `in.Instant.Price.Currency` | `string` | Não | Propriedade currency usada no objeto InstantPrice da API Composio. |
| `in.Instant.Price.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.Instant.Price.Discount` | `string` | Não | Propriedade discount usada no objeto InstantPrice da API Composio. |
| `in.ManageConnections.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.ManageConnections.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.ManageConnections.EnableConnectionRemoval` | `*bool` | Não | Sinalizador booleano que controla enable connection removal em RouterSessionCreateRequestManageConnections. |
| `in.ManageConnections.EnableWaitForConnections` | `*bool` | Não | Sinalizador booleano que controla enable wait for connections em RouterSessionCreateRequestManageConnections. |
| `in.MultiAccount.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.MultiAccount.MaxAccountsPerToolkit` | `*int64` | Não | Propriedade max accounts per toolkit usada no objeto RouterSessionCreateRequestMultiAccount da API Composio. |
| `in.MultiAccount.RequireExplicitSelection` | `*bool` | Não | Propriedade require explicit selection usada no objeto RouterSessionCreateRequestMultiAccount da API Composio. |
| `in.Preload.Tools` | `json.RawMessage` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.ProxyExecute.Enable` | `bool` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Search.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Tags.Enable` | `[]string` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Tags.Disable` | `[]string` | Não | Propriedade disable usada no objeto TagsFilter da API Composio. |
| `in.Tags.Enabled` | `[]string` | Não | Indica se o recurso está habilitado. |
| `in.Tags.Disabled` | `[]string` | Não | Indica se o recurso está desativado. |
| `in.Tags.RequireApproval` | `[]string` | Não | Propriedade require approval usada no objeto TagsFilter da API Composio. |
| `in.Toolkits.Disable` | `[]string` | Sim | Propriedade disable usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Toolkits.Enable` | `[]string` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Toolkits.RequireApproval` | `[]string` | Sim | Propriedade require approval usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Tools` | `json.RawMessage` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.UserID` | `string` | Sim | Identificador do usuário final na sua aplicação. |
| `in.Workbench.AutoOffloadThreshold` | `*float64` | Não | Sinalizador booleano que controla auto offload threshold em RouterSessionCreateRequestWorkbench. |
| `in.Workbench.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Workbench.EnableProxyExecution` | `*bool` | Não | Sinalizador booleano que controla enable proxy execution em RouterSessionCreateRequestWorkbench. |
| `in.Workbench.EnableToolExecution` | `*bool` | Não | Sinalizador booleano que controla enable tool execution em RouterSessionCreateRequestWorkbench. |
| `in.Workbench.SandboxSize` | `string` | Não | Propriedade sandbox size usada no objeto RouterSessionCreateRequestWorkbench da API Composio. |

**Retorno:** `(RouterSession, *Response, error)`. Devolve a sessão criada (RouterSession) com session_id e endpoints MCP, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Config` | `*RouterSessionConfig` | Objeto de configuração detalhada do recurso. |
| `ConfigVersion` | `int64` | Propriedade config version usada no objeto RouterSession da API Composio. |
| `Experimental` | `*RouterSessionExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `MCP` | `*RouterSessionMCP` | Propriedade mcp usada no objeto RouterSession da API Composio. |
| `SessionID` | `string` | Identificador único da sessão do Tool Router. |
| `ToolRouterTools` | `[]string` | Propriedade tool router tools usada no objeto RouterSession da API Composio. |
| `Warnings` | `[]RouterSessionWarningsItem` | Propriedade warnings usada no objeto RouterSession da API Composio. |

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
sess, _, err := client.ToolRouter.CreateSession(ctx, composio.RouterSessionCreateRequest{
	AuthConfigs: json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(sess.SessionID)
```

### ToolRouter.CreateSessionConfig

Cria uma configuração reutilizável de sessão para o Tool Router da Composio. Não repete automaticamente em falha.

**Quando usar:** Use quando vários usuários ou agentes compartilham o mesmo conjunto de toolkits, regras e hooks.

**Rota da API:** `POST /api/v3.1/session_configs`

```go
func (s *ToolRouterService) CreateSessionConfig(ctx context.Context, in SessionConfigCreateRequest) (SessionConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Config.Tags.Enable` | `[]string` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Config.Tags.Disable` | `[]string` | Não | Propriedade disable usada no objeto TagsFilter da API Composio. |
| `in.Config.Tags.Enabled` | `[]string` | Não | Indica se o recurso está habilitado. |
| `in.Config.Tags.Disabled` | `[]string` | Não | Indica se o recurso está desativado. |
| `in.Config.Tags.RequireApproval` | `[]string` | Não | Propriedade require approval usada no objeto TagsFilter da API Composio. |
| `in.Config.Toolkits.Disable` | `[]string` | Sim | Propriedade disable usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Config.Toolkits.Enable` | `[]string` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Config.Toolkits.RequireApproval` | `[]string` | Sim | Propriedade require approval usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Config.Tools` | `json.RawMessage` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.Name` | `string` | Sim | Nome de exibição do recurso. |

**Retorno:** `(SessionConfig, *Response, error)`. Devolve a configuração de sessão criada (SessionConfig) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Archived` | `bool` | Filtra configurações arquivadas (true) ou ativas (false). |
| `Config` | `*SessionConfigSettings` | Objeto de configuração detalhada do recurso. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Description` | `string` | Texto explicativo sobre a finalidade do recurso. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |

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
cfg, _, err := client.ToolRouter.CreateSessionConfig(ctx, composio.SessionConfigCreateRequest{
	Name:        "Assistente Comercial",
	Description: "Configuracao padrao para agentes de vendas",
})
if err != nil {
	return err
}
fmt.Println(cfg.ID, cfg.Name)
```

### ToolRouter.DeleteMountItem

Remove permanentemente um arquivo de um ponto de montagem da sessão do Tool Router. Não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use para limpar arquivos temporários ou sensíveis dentro da sessão.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/delete`

```go
func (s *ToolRouterService) DeleteMountItem(ctx context.Context, sessionID string, mountID string, in MountDeleteRequest) (MountDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `mountID` | `string` | Sim | Identificador do ponto de montagem de arquivos na sessão. |
| `in.MountRelativePath` | `string` | Sim | Caminho relativo do arquivo dentro do ponto de montagem da sessão. |

**Retorno:** `(MountDeleteResponse, *Response, error)`. Devolve a confirmação da remoção (MountDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MountRelativePath` | `string` | Caminho relativo do arquivo dentro do ponto de montagem da sessão. |
| `SandboxMountPrefix` | `string` | Propriedade sandbox mount prefix usada no objeto MountDeleteResponse da API Composio. |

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
res, _, err := client.ToolRouter.DeleteMountItem(ctx, "sess_ficticia123", "mnt_ficticio", composio.MountDeleteRequest{
	MountRelativePath: "entrada/dados.csv",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### ToolRouter.DeleteSession

Encerra e remove permanentemente uma sessão do Tool Router. Atenção: ação irreversível que descarta o estado da sessão. Nunca repete automaticamente.

**Quando usar:** Use ao finalizar definitivamente o fluxo de um agente ou usuário.

**Rota da API:** `DELETE /api/v3.1/tool_router/session/{session_id}`

```go
func (s *ToolRouterService) DeleteSession(ctx context.Context, sessionID string) (RouterSessionDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |

**Retorno:** `(RouterSessionDeleteResponse, *Response, error)`. Devolve a confirmação da remoção da sessão (RouterSessionDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `SessionID` | `string` | Identificador único da sessão do Tool Router. |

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
res, _, err := client.ToolRouter.DeleteSession(ctx, "sess_ficticia123")
if err != nil {
	return err
}
fmt.Println(res)
```

### ToolRouter.Execute

Executa uma ferramenta dentro do contexto de uma sessão do Tool Router. Atenção: executa ações reais no aplicativo conectado (como enviar e-mails ou alterar registros) e nunca repete automaticamente.

**Quando usar:** Use para rodar ferramentas selecionadas pelo agente aproveitando as contas e regras da sessão.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/execute`

```go
func (s *ToolRouterService) Execute(ctx context.Context, sessionID string, in RouterExecuteRequest) (RouterExecuteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.Account` | `string` | Não | Propriedade account usada no objeto RouterExecuteRequest da API Composio. |
| `in.Arguments` | `json.RawMessage` | Não | Argumentos JSON passados para a execução da ferramenta. |
| `in.EnableAutoWorkbenchOffload` | `*bool` | Não | Quando true, transfere saídas grandes automaticamente para o workbench da sessão. |
| `in.Experimental.CustomToolkits.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomToolkits.Tools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Tools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Tools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Tools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomTools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomTools.ExtendsToolkit` | `string` | Não | Propriedade extends toolkit usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomTools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomTools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.InputResponses` | `map[string]RouterExecuteRequestInputResponsesEntry` | Não | Respostas fornecidas pelo usuário a perguntas de entrada pendentes na execução. |
| `in.RequestState` | `string` | Não | Estado intermediário da requisição retornado em execuções interativas. |
| `in.ToolSlug` | `string` | Sim | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |

**Retorno:** `(RouterExecuteResponse, *Response, error)`. Devolve o resultado da execução da ferramenta (RouterExecuteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `Error` | `string` | Descrição do erro ocorrido, quando a execução falha. |
| `HookResults` | `[]RouterExecuteResponseHookResultsItem` | Propriedade hook results usada no objeto RouterExecuteResponse da API Composio. |
| `InputRequests` | `map[string]RouterExecuteResponseInputRequestsEntry` | Propriedade input requests usada no objeto RouterExecuteResponse da API Composio. |
| `InstantCharge` | `*RouterExecuteResponseInstantCharge` | Propriedade instant charge usada no objeto RouterExecuteResponse da API Composio. |
| `LogID` | `string` | Identificador do registro de log gerado para a execução. |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
| `Reason` | `*RouterExecuteResponseReason` | Propriedade reason usada no objeto RouterExecuteResponse da API Composio. |
| `RequestState` | `string` | Estado intermediário da requisição retornado em execuções interativas. |
| `ResultType` | `string` | Propriedade result type usada no objeto RouterExecuteResponse da API Composio. |

**Erros para tratar:**

- `ErrToolExecution`: A ferramenta retornou erro na execução. Inspecione ToolExecutionError.Message e LogID.
- `ErrProviderError`: O aplicativo externo rejeitou a ação. Verifique ProviderCode e ProviderStatus.
- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.ToolRouter.Execute(ctx, "sess_ficticia123", composio.RouterExecuteRequest{
	Arguments: json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### ToolRouter.ExecuteMeta

Executa uma meta-ferramenta da própria sessão do Tool Router (como busca, conexão ou utilitários internos). Não repete automaticamente.

**Quando usar:** Use quando o agente acionar meta-ações gerenciadas pelo próprio Tool Router.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/execute_meta`

```go
func (s *ToolRouterService) ExecuteMeta(ctx context.Context, sessionID string, in RouterExecuteMetaRequest) (RouterExecuteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.Arguments` | `json.RawMessage` | Não | Argumentos JSON passados para a execução da ferramenta. |
| `in.Experimental.CustomToolkits.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomToolkits.Tools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Tools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Tools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Tools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomTools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomTools.ExtendsToolkit` | `string` | Não | Propriedade extends toolkit usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomTools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomTools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.InputResponses` | `map[string]RouterExecuteRequestInputResponsesEntry` | Não | Respostas fornecidas pelo usuário a perguntas de entrada pendentes na execução. |
| `in.RequestState` | `string` | Não | Estado intermediário da requisição retornado em execuções interativas. |
| `in.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |

**Retorno:** `(RouterExecuteResponse, *Response, error)`. Devolve a resposta da meta-ferramenta (RouterExecuteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `Error` | `string` | Descrição do erro ocorrido, quando a execução falha. |
| `HookResults` | `[]RouterExecuteResponseHookResultsItem` | Propriedade hook results usada no objeto RouterExecuteResponse da API Composio. |
| `InputRequests` | `map[string]RouterExecuteResponseInputRequestsEntry` | Propriedade input requests usada no objeto RouterExecuteResponse da API Composio. |
| `InstantCharge` | `*RouterExecuteResponseInstantCharge` | Propriedade instant charge usada no objeto RouterExecuteResponse da API Composio. |
| `LogID` | `string` | Identificador do registro de log gerado para a execução. |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
| `Reason` | `*RouterExecuteResponseReason` | Propriedade reason usada no objeto RouterExecuteResponse da API Composio. |
| `RequestState` | `string` | Estado intermediário da requisição retornado em execuções interativas. |
| `ResultType` | `string` | Propriedade result type usada no objeto RouterExecuteResponse da API Composio. |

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
res, _, err := client.ToolRouter.ExecuteMeta(ctx, "sess_ficticia123", composio.RouterExecuteMetaRequest{
	Slug:      "COMPOSIO_SEARCH_TOOLS",
	Arguments: json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### ToolRouter.GetSession

Consulta o estado atual de uma sessão do Tool Router pelo identificador.

**Quando usar:** Use para recuperar a configuração ativa e os metadados de uma sessão em andamento.

**Rota da API:** `GET /api/v3.1/tool_router/session/{session_id}`

```go
func (s *ToolRouterService) GetSession(ctx context.Context, sessionID string) (RouterSession, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |

**Retorno:** `(RouterSession, *Response, error)`. Devolve os dados completos da sessão (RouterSession) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Config` | `*RouterSessionConfig` | Objeto de configuração detalhada do recurso. |
| `ConfigVersion` | `int64` | Propriedade config version usada no objeto RouterSession da API Composio. |
| `Experimental` | `*RouterSessionExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `MCP` | `*RouterSessionMCP` | Propriedade mcp usada no objeto RouterSession da API Composio. |
| `SessionID` | `string` | Identificador único da sessão do Tool Router. |
| `ToolRouterTools` | `[]string` | Propriedade tool router tools usada no objeto RouterSession da API Composio. |
| `Warnings` | `[]RouterSessionWarningsItem` | Propriedade warnings usada no objeto RouterSession da API Composio. |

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
sess, _, err := client.ToolRouter.GetSession(ctx, "sess_ficticia123")
if err != nil {
	return err
}
fmt.Println(sess.SessionID)
```

### ToolRouter.GetSessionConfig

Consulta os detalhes de uma configuração de sessão do Tool Router pelo identificador.

**Quando usar:** Use para inspecionar toolkits, permissões e versão de uma configuração existente.

**Rota da API:** `GET /api/v3.1/session_configs/{session_config_id}`

```go
func (s *ToolRouterService) GetSessionConfig(ctx context.Context, sessionConfigID string) (SessionConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionConfigID` | `string` | Sim | Identificador da configuração reutilizável de sessão. |

**Retorno:** `(SessionConfig, *Response, error)`. Devolve a configuração completa (SessionConfig) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Archived` | `bool` | Filtra configurações arquivadas (true) ou ativas (false). |
| `Config` | `*SessionConfigSettings` | Objeto de configuração detalhada do recurso. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Description` | `string` | Texto explicativo sobre a finalidade do recurso. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |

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
cfg, _, err := client.ToolRouter.GetSessionConfig(ctx, "sc_ficticio123")
if err != nil {
	return err
}
fmt.Println(cfg.ID, cfg.Name)
```

### ToolRouter.LinkAccount

Gera um link de autenticação para conectar uma conta de toolkit diretamente dentro de uma sessão do Tool Router. Não repete automaticamente.

**Quando usar:** Use quando o agente detectar que o usuário ainda não conectou um aplicativo necessário na sessão.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/link`

```go
func (s *ToolRouterService) LinkAccount(ctx context.Context, sessionID string, in RouterLinkRequest) (RouterLinkResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.Alias` | `string` | Não | Apelido amigável atribuído à conta conectada. |
| `in.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.Experimental.AccountType` | `string` | Não | Tipo de conta no provedor externo (como produção ou sandbox). |
| `in.Experimental.ACLConfigForShared.AllowAllUsers` | `*bool` | Não | Sinalizador booleano que controla allow all users em ConnectedAccountCreateRequestForShared. |
| `in.Experimental.ACLConfigForShared.AllowedUserIDs` | `[]string` | Não | Identificação de allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.Experimental.ACLConfigForShared.NotAllowedUserIDs` | `[]string` | Não | Identificação de not allowed user i ds vinculada a ConnectedAccountCreateRequestForShared. |
| `in.Toolkit` | `string` | Sim | Aplicativo externo integrado associado à operação. |

**Retorno:** `(RouterLinkResponse, *Response, error)`. Devolve a URL de redirecionamento e o identificador da conexão (RouterLinkResponse), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectedAccountID` | `string` | Identificador da conta conectada que fornecerá credenciais. |
| `Experimental` | `*ConnectedAccountSummaryExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `LinkToken` | `Secret` | Credencial ou chave de link token protegida em RouterLinkResponse. |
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
res, _, err := client.ToolRouter.LinkAccount(ctx, "sess_ficticia123", composio.RouterLinkRequest{
	Toolkit:     "gmail",
	CallbackURL: "https://example.com/callback",
})
if err != nil {
	return err
}
fmt.Println(res.RedirectURL)
```

### ToolRouter.ListMountItems

Lista os arquivos e pastas presentes em um ponto de montagem (mount) de uma sessão do Tool Router.

**Quando usar:** Use para inspecionar arquivos manipulados pelo agente dentro da sessão.

**Rota da API:** `GET /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/items`

```go
func (s *ToolRouterService) ListMountItems(ctx context.Context, sessionID string, mountID string, opts *MountItemListOptions) (MountItemListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `mountID` | `string` | Sim | Identificador do ponto de montagem de arquivos na sessão. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.MountRelativePrefix` | `string` | Não | Prefixo de pasta usado para filtrar arquivos no ponto de montagem. |

**Retorno:** `(MountItemListResponse, *Response, error)`. Devolve a lista de itens do mount (MountItemListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]MountItemListResponseItemsItem` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |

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
res, _, err := client.ToolRouter.ListMountItems(ctx, "sess_ficticia123", "mnt_ficticio", &composio.MountItemListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### ToolRouter.ListSessionConfigs

Lista as configurações reutilizáveis de sessão do Tool Router cadastradas no projeto.

**Quando usar:** Use para descobrir o identificador de uma configuração antes de criar sessões.

**Rota da API:** `GET /api/v3.1/session_configs`

```go
func (s *ToolRouterService) ListSessionConfigs(ctx context.Context, opts *SessionConfigListOptions) (SessionConfigListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Archived` | `*bool` | Não | Filtra configurações arquivadas (true) ou ativas (false). |
| `opts.IncludeArchived` | `*bool` | Não | Quando true, inclui configurações arquivadas na listagem. |
| `opts.IncludeSummary` | `*bool` | Não | Quando true, inclui resumo adicional em cada configuração. |

**Retorno:** `(SessionConfigListResponse, *Response, error)`. Devolve a lista paginada de configurações de sessão (SessionConfigListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]SessionConfigListResponseItemsItem` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |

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
res, _, err := client.ToolRouter.ListSessionConfigs(ctx, &composio.SessionConfigListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### ToolRouter.ListToolkits

Lista os toolkits disponíveis em uma sessão do Tool Router, indicando quais já estão conectados.

**Quando usar:** Use para mostrar ao agente ou ao usuário quais aplicativos estão prontos para uso na sessão.

**Rota da API:** `GET /api/v3.1/tool_router/session/{session_id}/toolkits`

```go
func (s *ToolRouterService) ListToolkits(ctx context.Context, sessionID string, opts *RouterToolkitListOptions) (Page[RouterToolkit], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `opts.Toolkits` | `[]string` | Não | Lista de toolkits incluídos ou filtrados. |
| `opts.IsConnected` | `*bool` | Não | Filtra ou indica se o toolkit já tem conta conectada na sessão. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |

**Retorno:** `(Page[RouterToolkit], *Response, error)`. Devolve uma página de toolkits da sessão (Page[RouterToolkit]) e os metadados HTTP.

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
page, _, err := client.ToolRouter.ListToolkits(ctx, "sess_ficticia123", &composio.RouterToolkitListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### ToolRouter.ListTools

Lista as ferramentas disponíveis dentro de uma sessão do Tool Router.

**Quando usar:** Use para inspecionar o catálogo efetivo de ferramentas liberadas para o agente na sessão.

**Rota da API:** `GET /api/v3.1/tool_router/session/{session_id}/tools`

```go
func (s *ToolRouterService) ListTools(ctx context.Context, sessionID string, opts *RouterToolListOptions) (Page[RouterTool], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[RouterTool], *Response, error)`. Devolve uma página de ferramentas da sessão (Page[RouterTool]) e os metadados HTTP.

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
page, _, err := client.ToolRouter.ListTools(ctx, "sess_ficticia123", &composio.RouterToolListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### ToolRouter.MountDownloadURL

Gera uma URL pré-assinada temporária para baixar um arquivo de um ponto de montagem da sessão.

**Quando usar:** Use para recuperar arquivos gerados ou processados pelo agente durante a sessão.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/download_url`

```go
func (s *ToolRouterService) MountDownloadURL(ctx context.Context, sessionID string, mountID string, in MountDownloadRequest) (MountDownloadResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `mountID` | `string` | Sim | Identificador do ponto de montagem de arquivos na sessão. |
| `in.MountRelativePath` | `string` | Sim | Caminho relativo do arquivo dentro do ponto de montagem da sessão. |

**Retorno:** `(MountDownloadResponse, *Response, error)`. Devolve a URL temporária de download (MountDownloadResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DownloadURL` | `string` | URL temporária pré-assinada para baixar o arquivo. |
| `ExpiresAt` | `string` | Data e hora de expiração da credencial, link ou sessão. |
| `MountRelativePath` | `string` | Caminho relativo do arquivo dentro do ponto de montagem da sessão. |
| `SandboxMountPrefix` | `string` | Propriedade sandbox mount prefix usada no objeto MountDownloadResponse da API Composio. |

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
res, _, err := client.ToolRouter.MountDownloadURL(ctx, "sess_ficticia123", "mnt_ficticio", composio.MountDownloadRequest{
	MountRelativePath: "saida/relatorio.pdf",
})
if err != nil {
	return err
}
fmt.Println(res.DownloadURL)
```

### ToolRouter.MountUploadURL

Gera uma URL pré-assinada para enviar um arquivo para um ponto de montagem da sessão do Tool Router. Não repete automaticamente.

**Quando usar:** Use antes de Client.PutPresigned para disponibilizar um arquivo ao agente na sessão.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/upload_url`

```go
func (s *ToolRouterService) MountUploadURL(ctx context.Context, sessionID string, mountID string, in MountUploadRequest) (MountUploadResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `mountID` | `string` | Sim | Identificador do ponto de montagem de arquivos na sessão. |
| `in.Mimetype` | `string` | Não | Tipo MIME do arquivo (por exemplo, application/pdf). |
| `in.MountRelativePath` | `string` | Sim | Caminho relativo do arquivo dentro do ponto de montagem da sessão. |

**Retorno:** `(MountUploadResponse, *Response, error)`. Devolve a URL pré-assinada de upload (MountUploadResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ExpiresAt` | `string` | Data e hora de expiração da credencial, link ou sessão. |
| `MountRelativePath` | `string` | Caminho relativo do arquivo dentro do ponto de montagem da sessão. |
| `SandboxMountPrefix` | `string` | Propriedade sandbox mount prefix usada no objeto MountUploadResponse da API Composio. |
| `UploadURL` | `string` | URL temporária pré-assinada para enviar o arquivo. |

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
res, _, err := client.ToolRouter.MountUploadURL(ctx, "sess_ficticia123", "mnt_ficticio", composio.MountUploadRequest{
	MountRelativePath: "entrada/dados.csv",
	Mimetype:          "text/csv",
})
if err != nil {
	return err
}
fmt.Println(res.UploadURL)
```

### ToolRouter.ProxyExecute

Envia uma requisição HTTP personalizada através da sessão do Tool Router usando as credenciais da conta conectada. Atenção: pode alterar dados ou executar ações no provedor externo e nunca repete automaticamente.

**Quando usar:** Use quando precisar chamar um endpoint do provedor externo que ainda não possui ferramenta pronta.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/proxy_execute`

```go
func (s *ToolRouterService) ProxyExecute(ctx context.Context, sessionID string, in RouterProxyRequest) (RouterProxyResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.BinaryBody.Base64` | `string` | Sim | Propriedade base64 usada no objeto RouterProxyRequestBinaryBody da API Composio. |
| `in.BinaryBody.ContentType` | `string` | Não | Tipo de conteúdo HTTP (Content-Type) enviado no upload. |
| `in.BinaryBody.URL` | `string` | Sim | Endereço web associado ao recurso. |
| `in.Body` | `json.RawMessage` | Não | Corpo enviado ou retornado em chamadas proxy HTTP. |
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
| `in.ToolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |

**Retorno:** `(RouterProxyResponse, *Response, error)`. Devolve o status e o corpo retornado pelo provedor externo (RouterProxyResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BinaryData` | `*RouterProxyResponseBinaryData` | Propriedade binary data usada no objeto RouterProxyResponse da API Composio. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `Headers` | `json.RawMessage` | Cabeçalhos HTTP associados à requisição ou resposta. |
| `HookResults` | `[]RouterExecuteResponseHookResultsItem` | Propriedade hook results usada no objeto RouterProxyResponse da API Composio. |
| `InputRequests` | `map[string]RouterExecuteResponseInputRequestsEntry` | Propriedade input requests usada no objeto RouterProxyResponse da API Composio. |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
| `Reason` | `*RouterExecuteResponseReason` | Propriedade reason usada no objeto RouterProxyResponse da API Composio. |
| `RequestState` | `string` | Estado intermediário da requisição retornado em execuções interativas. |
| `ResultType` | `string` | Propriedade result type usada no objeto RouterProxyResponse da API Composio. |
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
res, _, err := client.ToolRouter.ProxyExecute(ctx, "sess_ficticia123", composio.RouterProxyRequest{
	Method:   "GET",
	Endpoint: "/users/me",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### ToolRouter.SearchTools

Pesquisa semanticamente as ferramentas mais adequadas para uma intenção dentro de uma sessão do Tool Router.

**Quando usar:** Use para o agente descobrir dinamicamente quais ferramentas chamar a partir de uma tarefa em linguagem natural.

**Rota da API:** `POST /api/v3.1/tool_router/session/{session_id}/search`

```go
func (s *ToolRouterService) SearchTools(ctx context.Context, sessionID string, in RouterSearchRequest) (RouterSearchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.Experimental.CustomToolkits.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomToolkits.Tools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomToolkits.Tools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomToolkits.Tools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem da API Composio. |
| `in.Experimental.CustomToolkits.Tools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomToolkits.Tools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Experimental.CustomTools.Description` | `string` | Sim | Texto explicativo sobre a finalidade do recurso. |
| `in.Experimental.CustomTools.ExtendsToolkit` | `string` | Não | Propriedade extends toolkit usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.InputSchema` | `json.RawMessage` | Sim | Propriedade input schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Experimental.CustomTools.OutputSchema` | `json.RawMessage` | Não | Propriedade output schema usada no objeto RouterSessionCreateRequestToolsItem2 da API Composio. |
| `in.Experimental.CustomTools.Preload` | `*bool` | Não | Controla o pré-carregamento antecipado de ferramentas ou metadados na sessão. |
| `in.Experimental.CustomTools.Slug` | `string` | Sim | Identificador curto em formato slug usado nas rotas e referências. |
| `in.Model` | `string` | Não | Identificador do modelo usado para auxiliar a busca ou geração de entrada. |
| `in.Queries.KnownFields` | `string` | Não | Propriedade known fields usada no objeto RouterSearchRequestQueriesItem da API Composio. |
| `in.Queries.UseCase` | `string` | Sim | Descrição curta em linguagem natural do objetivo da ferramenta buscada. |
| `in.SearchStrategy` | `string` | Não | Estratégia usada pelo Tool Router para classificar ferramentas na busca. |

**Retorno:** `(RouterSearchResponse, *Response, error)`. Devolve os resultados da busca de ferramentas (RouterSearchResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `string` | Descrição do erro ocorrido, quando a execução falha. |
| `NextStepsGuidance` | `[]string` | Propriedade next steps guidance usada no objeto RouterSearchResponse da API Composio. |
| `Results` | `[]RouterSearchResponseResultsItem` | Lista de resultados produzidos pela busca ou consulta. |
| `Session` | `*RouterSearchResponseSession` | Propriedade session usada no objeto RouterSearchResponse da API Composio. |
| `Success` | `bool` | Indica se a operação foi concluída com sucesso. |
| `TimeInfo` | `*RouterSearchResponseTimeInfo` | Propriedade time info usada no objeto RouterSearchResponse da API Composio. |
| `ToolSchemas` | `map[string]RouterSearchResponseToolSchemasEntry` | Propriedade tool schemas usada no objeto RouterSearchResponse da API Composio. |
| `ToolkitConnectionStatuses` | `[]RouterSearchResponseStatusesItem` | Propriedade toolkit connection statuses usada no objeto RouterSearchResponse da API Composio. |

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
res, _, err := client.ToolRouter.SearchTools(ctx, "sess_ficticia123", composio.RouterSearchRequest{
	Queries: []composio.RouterSearchRequestQueriesItem{{UseCase: "enviar email"}},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### ToolRouter.UpdateSession

Atualiza contas conectadas, hooks ou configurações de uma sessão ativa do Tool Router. Não repete automaticamente.

**Quando usar:** Use para ajustar a sessão durante a conversa sem precisar encerrá-la.

**Rota da API:** `PATCH /api/v3.1/tool_router/session/{session_id}`

```go
func (s *ToolRouterService) UpdateSession(ctx context.Context, sessionID string, in RouterSessionUpdateRequest) (RouterSession, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionID` | `string` | Sim | Identificador da sessão do Tool Router. |
| `in.AuthConfigs` | `json.RawMessage` | Não | Mapa ou lista de configurações de autenticação usadas na sessão. |
| `in.ConnectedAccounts` | `json.RawMessage` | Não | Mapa ou lista de contas conectadas disponíveis na sessão. |
| `in.Execute.EnableMultiExecute` | `*bool` | Não | Sinalizador booleano que controla enable multi execute em RouterSessionCreateRequestExecute. |
| `in.ExpectedConfigVersion` | `*int64` | Não | Versão esperada da configuração para evitar sobrescrita concorrente. |
| `in.Experimental.DisablePlanSearch` | `*bool` | Não | Propriedade disable plan search usada no objeto RouterSessionUpdateRequestExperimental da API Composio. |
| `in.Experimental.FastMode` | `*bool` | Não | Propriedade fast mode usada no objeto RouterSessionUpdateRequestExperimental da API Composio. |
| `in.Experimental.LinkURLOverwrite` | `string` | Não | Propriedade link url overwrite usada no objeto RouterSessionUpdateRequestExperimental da API Composio. |
| `in.Experimental.NoElicitationSupportFallback` | `string` | Não | Propriedade no elicitation support fallback usada no objeto RouterSessionUpdateRequestExperimental da API Composio. |
| `in.Experimental.Permissions.Default` | `string` | Sim | Propriedade default usada no objeto RouterSessionCreateRequestPermissions da API Composio. |
| `in.Experimental.Permissions.Overrides` | `json.RawMessage` | Não | Propriedade overrides usada no objeto RouterSessionCreateRequestPermissions da API Composio. |
| `in.Experimental.SessionConfigID` | `string` | Não | Identificador da configuração reutilizável de sessão. |
| `in.Experimental.SubmitFeedback.Enable` | `bool` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Hooks.AppliesTo.Toolkits` | `[]string` | Não | Lista de toolkits incluídos ou filtrados. |
| `in.Hooks.Handler.Action` | `string` | Sim | Propriedade action usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.Condition` | `string` | Sim | Propriedade condition usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.FallbackAction` | `string` | Sim | Propriedade fallback action usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.TimeoutMs` | `*int64` | Não | Propriedade timeout ms usada no objeto RouterSessionCreateRequestHooksItemHandler da API Composio. |
| `in.Hooks.Handler.Type` | `string` | Sim | Categoria ou classificação do item. |
| `in.Hooks.ID` | `string` | Sim | Identificador único do registro na Composio. |
| `in.Hooks.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.Hooks.Type` | `string` | Sim | Categoria ou classificação do item. |
| `in.Instant.ReturnInstantCharge` | `*bool` | Não | Propriedade return instant charge usada no objeto InstantConfig da API Composio. |
| `in.Instant.ReturnPricesInSearch` | `*bool` | Não | Propriedade return prices in search usada no objeto InstantConfig da API Composio. |
| `in.Instant.Toolkits.Enable` | `[]string` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Instant.Toolkits.Disable` | `[]string` | Não | Propriedade disable usada no objeto InstantToolkitFilter da API Composio. |
| `in.Instant.Toolkits.Enabled` | `[]string` | Não | Indica se o recurso está habilitado. |
| `in.Instant.Toolkits.Disabled` | `[]string` | Não | Indica se o recurso está desativado. |
| `in.Instant.Tools` | `map[string]InstantToolkitFilter` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.Instant.Supported` | `*bool` | Não | Propriedade supported usada no objeto InstantConfig da API Composio. |
| `in.Instant.Price.Amount` | `string` | Não | Propriedade amount usada no objeto InstantPrice da API Composio. |
| `in.Instant.Price.Currency` | `string` | Não | Propriedade currency usada no objeto InstantPrice da API Composio. |
| `in.Instant.Price.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.Instant.Price.Discount` | `string` | Não | Propriedade discount usada no objeto InstantPrice da API Composio. |
| `in.ManageConnections.CallbackURL` | `string` | Não | URL de retorno para onde o usuário é redirecionado após autorizar a conexão. |
| `in.ManageConnections.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.ManageConnections.EnableConnectionRemoval` | `*bool` | Não | Sinalizador booleano que controla enable connection removal em RouterSessionCreateRequestManageConnections. |
| `in.ManageConnections.EnableWaitForConnections` | `*bool` | Não | Sinalizador booleano que controla enable wait for connections em RouterSessionCreateRequestManageConnections. |
| `in.MultiAccount.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.MultiAccount.MaxAccountsPerToolkit` | `*int64` | Não | Propriedade max accounts per toolkit usada no objeto RouterSessionCreateRequestMultiAccount da API Composio. |
| `in.MultiAccount.RequireExplicitSelection` | `*bool` | Não | Propriedade require explicit selection usada no objeto RouterSessionCreateRequestMultiAccount da API Composio. |
| `in.Preload.Tools` | `json.RawMessage` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.ProxyExecute.Enable` | `bool` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Search.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Tags.Enable` | `[]string` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Tags.Disable` | `[]string` | Não | Propriedade disable usada no objeto TagsFilter da API Composio. |
| `in.Tags.Enabled` | `[]string` | Não | Indica se o recurso está habilitado. |
| `in.Tags.Disabled` | `[]string` | Não | Indica se o recurso está desativado. |
| `in.Tags.RequireApproval` | `[]string` | Não | Propriedade require approval usada no objeto TagsFilter da API Composio. |
| `in.Toolkits.Disable` | `[]string` | Sim | Propriedade disable usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Toolkits.Enable` | `[]string` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Toolkits.RequireApproval` | `[]string` | Sim | Propriedade require approval usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Tools` | `json.RawMessage` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.Workbench.AutoOffloadThreshold` | `*float64` | Não | Sinalizador booleano que controla auto offload threshold em RouterSessionCreateRequestWorkbench. |
| `in.Workbench.Enable` | `*bool` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Workbench.EnableProxyExecution` | `*bool` | Não | Sinalizador booleano que controla enable proxy execution em RouterSessionCreateRequestWorkbench. |
| `in.Workbench.EnableToolExecution` | `*bool` | Não | Sinalizador booleano que controla enable tool execution em RouterSessionCreateRequestWorkbench. |
| `in.Workbench.SandboxSize` | `string` | Não | Propriedade sandbox size usada no objeto RouterSessionCreateRequestWorkbench da API Composio. |

**Retorno:** `(RouterSession, *Response, error)`. Devolve a sessão atualizada (RouterSession) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Config` | `*RouterSessionConfig` | Objeto de configuração detalhada do recurso. |
| `ConfigVersion` | `int64` | Propriedade config version usada no objeto RouterSession da API Composio. |
| `Experimental` | `*RouterSessionExperimental` | Opções experimentais adicionais aceitas pela API Composio. |
| `MCP` | `*RouterSessionMCP` | Propriedade mcp usada no objeto RouterSession da API Composio. |
| `SessionID` | `string` | Identificador único da sessão do Tool Router. |
| `ToolRouterTools` | `[]string` | Propriedade tool router tools usada no objeto RouterSession da API Composio. |
| `Warnings` | `[]RouterSessionWarningsItem` | Propriedade warnings usada no objeto RouterSession da API Composio. |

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
sess, _, err := client.ToolRouter.UpdateSession(ctx, "sess_ficticia123", composio.RouterSessionUpdateRequest{
	AuthConfigs: json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(sess.SessionID)
```

### ToolRouter.UpdateSessionConfig

Atualiza nome, descrição ou especificação de uma configuração de sessão do Tool Router. Não repete automaticamente.

**Quando usar:** Use para ajustar regras ou toolkits de uma configuração de sessão já criada.

**Rota da API:** `PATCH /api/v3.1/session_configs/{session_config_id}`

```go
func (s *ToolRouterService) UpdateSessionConfig(ctx context.Context, sessionConfigID string, in SessionConfigUpdateRequest) (SessionConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `sessionConfigID` | `string` | Sim | Identificador da configuração reutilizável de sessão. |
| `in.Config.Tags.Enable` | `[]string` | Não | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Config.Tags.Disable` | `[]string` | Não | Propriedade disable usada no objeto TagsFilter da API Composio. |
| `in.Config.Tags.Enabled` | `[]string` | Não | Indica se o recurso está habilitado. |
| `in.Config.Tags.Disabled` | `[]string` | Não | Indica se o recurso está desativado. |
| `in.Config.Tags.RequireApproval` | `[]string` | Não | Propriedade require approval usada no objeto TagsFilter da API Composio. |
| `in.Config.Toolkits.Disable` | `[]string` | Sim | Propriedade disable usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Config.Toolkits.Enable` | `[]string` | Sim | Ativa ou desativa esta funcionalidade na configuração. |
| `in.Config.Toolkits.RequireApproval` | `[]string` | Sim | Propriedade require approval usada no objeto SessionConfigSpecToolkits da API Composio. |
| `in.Config.Tools` | `json.RawMessage` | Não | Lista de ferramentas incluídas, permitidas ou analisadas. |
| `in.Description` | `string` | Não | Texto explicativo sobre a finalidade do recurso. |
| `in.Name` | `string` | Sim | Nome de exibição do recurso. |

**Retorno:** `(SessionConfig, *Response, error)`. Devolve a configuração atualizada (SessionConfig) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Archived` | `bool` | Filtra configurações arquivadas (true) ou ativas (false). |
| `Config` | `*SessionConfigSettings` | Objeto de configuração detalhada do recurso. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Description` | `string` | Texto explicativo sobre a finalidade do recurso. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |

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
cfg, _, err := client.ToolRouter.UpdateSessionConfig(ctx, "sc_ficticio123", composio.SessionConfigUpdateRequest{
	Name: "Assistente Comercial v2",
})
if err != nil {
	return err
}
fmt.Println(cfg.ID, cfg.Name)
```

