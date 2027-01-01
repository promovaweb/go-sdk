# MCP (Composio SDK para Go)

Criação, geração, atualização e remoção de servidores MCP e suas instâncias hospedadas na Composio.

### MCP.Create

Cria um novo servidor MCP na Composio associando configurações de autenticação e ferramentas permitidas. Não repete automaticamente.

**Quando usar:** Use para provisionar um endpoint MCP hospedado para seus agentes de IA.

**Rota da API:** `POST /api/v3.1/mcp/servers`

```go
func (s *MCPService) Create(ctx context.Context, in MCPServerCreateRequest) (MCPServer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.AllowedTools` | `[]string` | Não | Lista de slugs de ferramentas liberadas para execução. |
| `in.AuthConfigIDs` | `[]string` | Sim | Lista de identificadores de configurações de autenticação. |
| `in.ManagedAuthViaComposio` | `*bool` | Não | Quando true, utiliza a autenticação gerenciada pela Composio no servidor MCP. |
| `in.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.NoAuthApps` | `[]string` | Não | Lista de aplicativos sem autenticação habilitados no servidor MCP. |

**Retorno:** `(MCPServer, *Response, error)`. Devolve o servidor MCP criado (MCPServer) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedTools` | `[]string` | Lista de slugs de ferramentas liberadas para execução. |
| `AuthConfigIDs` | `[]string` | Lista de identificadores de configurações de autenticação. |
| `Commands` | `*MCPServerCommands` | Propriedade commands usada no objeto MCPServer da API Composio. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ManagedAuthViaComposio` | `bool` | Quando true, utiliza a autenticação gerenciada pela Composio no servidor MCP. |
| `MCPURL` | `string` | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `Name` | `string` | Nome de exibição do recurso. |
| `ServerInstanceCount` | `float64` | Propriedade server instance count usada no objeto MCPServer da API Composio. |
| `ToolkitIcons` | `json.RawMessage` | Propriedade toolkit icons usada no objeto MCPServer da API Composio. |
| `Toolkits` | `[]string` | Lista de toolkits incluídos ou filtrados. |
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
srv, _, err := client.MCP.Create(ctx, composio.MCPServerCreateRequest{
	Name:          "MCP Suporte",
	AuthConfigIDs: []string{"ac_ficticio123"},
})
if err != nil {
	return err
}
fmt.Println(srv.ID, srv.Name)
```

### MCP.CreateCustom

Cria um servidor MCP personalizado combinando toolkits e ferramentas customizadas. Não repete automaticamente.

**Quando usar:** Use quando precisar montar um servidor MCP com uma seleção sob medida de ferramentas.

**Rota da API:** `POST /api/v3.1/mcp/servers/custom`

```go
func (s *MCPService) CreateCustom(ctx context.Context, in MCPCustomCreateRequest) (MCPCustomCreateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.AllowedTools` | `[]string` | Não | Lista de slugs de ferramentas liberadas para execução. |
| `in.AuthConfigIDs` | `[]string` | Não | Lista de identificadores de configurações de autenticação. |
| `in.CustomTools` | `[]string` | Não | Ferramentas personalizadas incluídas no servidor MCP. |
| `in.ManagedAuthViaComposio` | `*bool` | Não | Quando true, utiliza a autenticação gerenciada pela Composio no servidor MCP. |
| `in.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Toolkits` | `[]string` | Não | Lista de toolkits incluídos ou filtrados. |

**Retorno:** `(MCPCustomCreateResponse, *Response, error)`. Devolve os dados do servidor MCP personalizado criado (MCPCustomCreateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedTools` | `[]string` | Lista de slugs de ferramentas liberadas para execução. |
| `AuthConfigIDs` | `[]string` | Lista de identificadores de configurações de autenticação. |
| `Commands` | `*MCPServerCommands` | Propriedade commands usada no objeto MCPCustomCreateResponse da API Composio. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `MCPURL` | `string` | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `Name` | `string` | Nome de exibição do recurso. |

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
res, _, err := client.MCP.CreateCustom(ctx, composio.MCPCustomCreateRequest{
	Name:     "MCP Custom",
	Toolkits: []string{"gmail"},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### MCP.CreateInstance

Cria uma instância dedicada de um servidor MCP para um usuário específico. Não repete automaticamente.

**Quando usar:** Use ao provisionar um endereço MCP isolado para um novo usuário final.

**Rota da API:** `POST /api/v3.1/mcp/servers/{serverId}/instances`

```go
func (s *MCPService) CreateInstance(ctx context.Context, serverID string, in MCPInstanceCreateRequest) (MCPInstance, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `serverID` | `string` | Sim | Identificador do servidor MCP. |
| `in.UserID` | `string` | Sim | Identificador do usuário final na sua aplicação. |

**Retorno:** `(MCPInstance, *Response, error)`. Devolve a instância criada (MCPInstance) com sua URL de acesso, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `InstanceID` | `string` | Identificação de instance vinculada a MCPInstance. |
| `MCPServerID` | `string` | Identificador do servidor MCP na Composio. |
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
inst, _, err := client.MCP.CreateInstance(ctx, "mcp_ficticio123", composio.MCPInstanceCreateRequest{
	UserID: "user-001",
})
if err != nil {
	return err
}
fmt.Println(inst.ID)
```

### MCP.Delete

Remove permanentemente um servidor MCP. Atenção: não pode ser desfeita e desconecta agentes que usam este servidor. Nunca repete automaticamente.

**Quando usar:** Use para encerrar definitivamente um servidor MCP que não será mais utilizado.

**Rota da API:** `DELETE /api/v3.1/mcp/{id}`

```go
func (s *MCPService) Delete(ctx context.Context, id string) (MCPServerDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |

**Retorno:** `(MCPServerDeleteResponse, *Response, error)`. Devolve a confirmação da exclusão (MCPServerDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `ID` | `string` | Identificador único do registro na Composio. |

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
res, _, err := client.MCP.Delete(ctx, "mcp_ficticio123")
if err != nil {
	return err
}
fmt.Println(res.Deleted)
```

### MCP.DeleteInstance

Remove permanentemente uma instância de usuário em um servidor MCP. Atenção: ação irreversível que corta o acesso daquela instância. Nunca repete automaticamente.

**Quando usar:** Use ao desativar o acesso MCP de um usuário específico.

**Rota da API:** `DELETE /api/v3.1/mcp/servers/{serverId}/instances/{instanceId}`

```go
func (s *MCPService) DeleteInstance(ctx context.Context, serverID string, instanceID string) (MCPInstanceDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `serverID` | `string` | Sim | Identificador do servidor MCP. |
| `instanceID` | `string` | Sim | Identificador da instância de usuário no servidor MCP. |

**Retorno:** `(MCPInstanceDeleteResponse, *Response, error)`. Devolve a confirmação da exclusão da instância (MCPInstanceDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DeletedConnectedAccounts` | `float64` | Propriedade deleted connected accounts usada no objeto MCPInstanceDeleteResponse da API Composio. |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |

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
res, _, err := client.MCP.DeleteInstance(ctx, "mcp_ficticio123", "inst_ficticia123")
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### MCP.Generate

Gera URLs de acesso MCP prontas para conectar clientes ou usuários a um servidor MCP existente. Não repete automaticamente.

**Quando usar:** Use para obter a URL MCP personalizada por usuário ou conta conectada.

**Rota da API:** `POST /api/v3.1/mcp/servers/generate`

```go
func (s *MCPService) Generate(ctx context.Context, in MCPGenerateRequest) (MCPGenerateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.ConnectedAccountIDs` | `[]string` | Não | Lista de identificadores de contas conectadas. |
| `in.ManagedAuthByComposio` | `*bool` | Não | Quando true, delega o fluxo de autenticação para a Composio. |
| `in.MCPServerID` | `string` | Sim | Identificador do servidor MCP na Composio. |
| `in.UserIDs` | `[]string` | Não | Lista de identificadores de usuários finais. |

**Retorno:** `(MCPGenerateResponse, *Response, error)`. Devolve as URLs geradas do servidor MCP (MCPGenerateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectedAccountURLs` | `[]string` | Propriedade connected account ur ls usada no objeto MCPGenerateResponse da API Composio. |
| `MCPURL` | `string` | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `UserIDsURL` | `[]string` | Endereço de user i ds configurado em MCPGenerateResponse. |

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
res, _, err := client.MCP.Generate(ctx, composio.MCPGenerateRequest{
	MCPServerID: "mcp_ficticio123",
	UserIDs:     []string{"user-001"},
})
if err != nil {
	return err
}
fmt.Println(res.MCPURL)
```

### MCP.Get

Consulta os detalhes de um servidor MCP específico pelo identificador.

**Quando usar:** Use para inspecionar ferramentas permitidas, toolkits e URLs de um servidor MCP.

**Rota da API:** `GET /api/v3.1/mcp/{id}`

```go
func (s *MCPService) Get(ctx context.Context, id string) (MCPServer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |

**Retorno:** `(MCPServer, *Response, error)`. Devolve a definição completa do servidor MCP (MCPServer) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedTools` | `[]string` | Lista de slugs de ferramentas liberadas para execução. |
| `AuthConfigIDs` | `[]string` | Lista de identificadores de configurações de autenticação. |
| `Commands` | `*MCPServerCommands` | Propriedade commands usada no objeto MCPServer da API Composio. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ManagedAuthViaComposio` | `bool` | Quando true, utiliza a autenticação gerenciada pela Composio no servidor MCP. |
| `MCPURL` | `string` | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `Name` | `string` | Nome de exibição do recurso. |
| `ServerInstanceCount` | `float64` | Propriedade server instance count usada no objeto MCPServer da API Composio. |
| `ToolkitIcons` | `json.RawMessage` | Propriedade toolkit icons usada no objeto MCPServer da API Composio. |
| `Toolkits` | `[]string` | Lista de toolkits incluídos ou filtrados. |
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
srv, _, err := client.MCP.Get(ctx, "mcp_ficticio123")
if err != nil {
	return err
}
fmt.Println(srv.ID, srv.Name)
```

### MCP.List

Lista os servidores MCP configurados na conta Composio com filtros e ordenação.

**Quando usar:** Use para consultar servidores MCP ativos e obter seus identificadores.

**Rota da API:** `GET /api/v3.1/mcp/servers`

```go
func (s *MCPService) List(ctx context.Context, opts *MCPServerListOptions) (MCPServerListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Name` | `string` | Não | Nome de exibição do recurso. |
| `opts.Toolkits` | `string` | Não | Lista de toolkits incluídos ou filtrados. |
| `opts.AuthConfigIDs` | `string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `opts.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `opts.PageNo` | `int` | Não | Número da página desejada na listagem. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |

**Retorno:** `(MCPServerListResponse, *Response, error)`. Devolve a lista de servidores MCP (MCPServerListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentPage` | `float64` | Número da página atual retornada. |
| `Items` | `[]MCPServer` | Registros retornados nesta página ou lista. |
| `TotalPages` | `float64` | Total de páginas disponíveis na consulta. |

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
res, _, err := client.MCP.List(ctx, &composio.MCPServerListOptions{Name: "suporte"})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### MCP.ListByApp

Lista servidores MCP filtrados por chave de aplicativo ou toolkit.

**Quando usar:** Use para encontrar servidores MCP que expõem ferramentas de um aplicativo específico.

**Rota da API:** `GET /api/v3.1/mcp/app/{appKey}`

```go
func (s *MCPService) ListByApp(ctx context.Context, appKey string, opts *MCPAppListOptions) (MCPAppListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `appKey` | `string` | Sim | Chave identificadora do aplicativo ou toolkit. |
| `opts.Name` | `string` | Não | Nome de exibição do recurso. |
| `opts.Toolkits` | `string` | Não | Lista de toolkits incluídos ou filtrados. |
| `opts.AuthConfigIDs` | `string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `opts.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `opts.PageNo` | `int` | Não | Número da página desejada na listagem. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |

**Retorno:** `(MCPAppListResponse, *Response, error)`. Devolve a lista de servidores MCP do aplicativo (MCPAppListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentPage` | `float64` | Número da página atual retornada. |
| `Items` | `[]MCPServer` | Registros retornados nesta página ou lista. |
| `TotalPages` | `float64` | Total de páginas disponíveis na consulta. |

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
res, _, err := client.MCP.ListByApp(ctx, "gmail", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### MCP.ListInstances

Lista as instâncias de usuários criadas para um servidor MCP.

**Quando usar:** Use para acompanhar quais usuários têm instâncias ativas em um servidor MCP.

**Rota da API:** `GET /api/v3.1/mcp/servers/{serverId}/instances`

```go
func (s *MCPService) ListInstances(ctx context.Context, serverID string, opts *MCPInstanceListOptions) (MCPInstanceListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `serverID` | `string` | Sim | Identificador do servidor MCP. |
| `opts.PageNo` | `float64` | Não | Número da página desejada na listagem. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Search` | `string` | Não | Termo de busca textual para filtrar resultados. |
| `opts.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `opts.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |

**Retorno:** `(MCPInstanceListResponse, *Response, error)`. Devolve a lista paginada de instâncias do servidor MCP (MCPInstanceListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentPage` | `float64` | Número da página atual retornada. |
| `Instances` | `[]MCPInstance` | Propriedade instances usada no objeto MCPInstanceListResponse da API Composio. |
| `ServerID` | `string` | Identificação de server vinculada a MCPInstanceListResponse. |
| `ServerName` | `string` | Propriedade server name usada no objeto MCPInstanceListResponse da API Composio. |
| `TotalPages` | `float64` | Total de páginas disponíveis na consulta. |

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
res, _, err := client.MCP.ListInstances(ctx, "mcp_ficticio123", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Instances))
```

### MCP.Update

Atualiza nome, toolkits ou ferramentas permitidas de um servidor MCP existente. Não repete automaticamente.

**Quando usar:** Use para ajustar o conjunto de ferramentas exposto por um servidor MCP já publicado.

**Rota da API:** `PATCH /api/v3.1/mcp/{id}`

```go
func (s *MCPService) Update(ctx context.Context, id string, in MCPServerUpdateRequest) (MCPServer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |
| `in.AllowedTools` | `[]string` | Não | Lista de slugs de ferramentas liberadas para execução. |
| `in.AuthConfigIDs` | `[]string` | Não | Lista de identificadores de configurações de autenticação. |
| `in.ManagedAuthViaComposio` | `*bool` | Não | Quando true, utiliza a autenticação gerenciada pela Composio no servidor MCP. |
| `in.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.Toolkits` | `[]string` | Não | Lista de toolkits incluídos ou filtrados. |

**Retorno:** `(MCPServer, *Response, error)`. Devolve o servidor MCP atualizado (MCPServer) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedTools` | `[]string` | Lista de slugs de ferramentas liberadas para execução. |
| `AuthConfigIDs` | `[]string` | Lista de identificadores de configurações de autenticação. |
| `Commands` | `*MCPServerCommands` | Propriedade commands usada no objeto MCPServer da API Composio. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ManagedAuthViaComposio` | `bool` | Quando true, utiliza a autenticação gerenciada pela Composio no servidor MCP. |
| `MCPURL` | `string` | Endereço HTTPS do servidor MCP para conectar clientes e agentes. |
| `Name` | `string` | Nome de exibição do recurso. |
| `ServerInstanceCount` | `float64` | Propriedade server instance count usada no objeto MCPServer da API Composio. |
| `ToolkitIcons` | `json.RawMessage` | Propriedade toolkit icons usada no objeto MCPServer da API Composio. |
| `Toolkits` | `[]string` | Lista de toolkits incluídos ou filtrados. |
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
srv, _, err := client.MCP.Update(ctx, "mcp_ficticio123", composio.MCPServerUpdateRequest{
	Name: "MCP Suporte v2",
})
if err != nil {
	return err
}
fmt.Println(srv.ID, srv.Name)
```

