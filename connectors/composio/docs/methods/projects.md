# Projects (Composio SDK para Go)

Gestão de projetos da organização, chaves de API de projeto e métricas de uso por projeto.

### Projects.Create

Cria um novo projeto dentro da organização (exige WithOrgAPIKey), podendo gerar uma chave de API inicial. Não repete automaticamente.

**Quando usar:** Use ao provisionar um novo ambiente ou cliente isolado na Composio.

**Rota da API:** `POST /api/v3.1/org/owner/project/new`

```go
func (s *ProjectsService) Create(ctx context.Context, in ProjectCreateRequest) (ProjectCreateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.APIKeyAllowedIPs` | `[]string` | Não | Lista de IPs autorizados para a chave de API criada junto com o projeto. |
| `in.APIKeyPermissions.Access` | `string` | Sim | Propriedade access usada no objeto ProjectCreateRequestAPIKeyPermissionsItem da API Composio. |
| `in.APIKeyPermissions.Preset` | `string` | Sim | Propriedade preset usada no objeto ProjectCreateRequestAPIKeyPermissionsItem da API Composio. |
| `in.Config.DisplayName` | `string` | Não | Nome amigável exibido na interface para o usuário. |
| `in.Config.EnableInstant` | `*bool` | Não | Sinalizador booleano que controla enable instant em ProjectCreateRequestConfig. |
| `in.Config.Is2FaEnabled` | `*bool` | Não | Sinalizador booleano que controla is2 fa enabled em ProjectCreateRequestConfig. |
| `in.Config.IsComposioLinkEnabledForManagedAuth` | `*bool` | Não | Sinalizador booleano que controla is composio link enabled for managed auth em ProjectCreateRequestConfig. |
| `in.Config.LogVisibilitySetting` | `string` | Não | Propriedade log visibility setting usada no objeto ProjectCreateRequestConfig da API Composio. |
| `in.Config.LogoURL` | `string` | Não | Endereço de logo configurado em ProjectCreateRequestConfig. |
| `in.Config.OAuthCallbackVerifierURL` | `string` | Não | Endereço de o auth callback verifier configurado em ProjectCreateRequestConfig. |
| `in.Config.SignedURLFileExpiryInSeconds` | `*float64` | Não | Propriedade signed url file expiry in seconds usada no objeto ProjectCreateRequestConfig da API Composio. |
| `in.Config.Theme` | `json.RawMessage` | Não | Propriedade theme usada no objeto ProjectCreateRequestConfig da API Composio. |
| `in.Config.ZdrEnabled` | `*bool` | Não | Propriedade zdr enabled usada no objeto ProjectCreateRequestConfig da API Composio. |
| `in.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.ShouldCreateAPIKey` | `*bool` | Não | Quando true, cria automaticamente uma chave de API inicial para o novo projeto. |

**Retorno:** `(ProjectCreateResponse, *Response, error)`. Devolve o projeto criado e eventual chave de API inicial (ProjectCreateResponse), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `Secret` | Chave de API protegida em Secret. |
| `ID` | `string` | Identificador único do registro na Composio. |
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
criarChave := true
res, _, err := client.Projects.Create(ctx, composio.ProjectCreateRequest{
	Name:               "Projeto Homologacao",
	ShouldCreateAPIKey: &criarChave,
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Name)
```

### Projects.Delete

Remove permanentemente um projeto da organização. Atenção: ação irreversível que apaga o projeto e pode revogar credenciais vinculadas. Nunca repete automaticamente.

**Quando usar:** Use apenas para encerrar definitivamente um projeto que não está mais em uso.

**Rota da API:** `DELETE /api/v3.1/org/owner/project/{nano_id}`

```go
func (s *ProjectsService) Delete(ctx context.Context, nanoID string, opts *ProjectDeleteOptions) (ProjectDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `opts.RevokeOnDelete` | `*bool` | Não | Quando true, revoga tokens no provedor externo antes de apagar o registro. |

**Retorno:** `(ProjectDeleteResponse, *Response, error)`. Devolve a confirmação da exclusão do projeto (ProjectDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RevokeJobID` | `string` | Identificação de revoke job vinculada a ProjectDeleteResponse. |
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
res, _, err := client.Projects.Delete(ctx, "pr_ficticio123", nil)
if err != nil {
	return err
}
fmt.Println(res)
```

### Projects.Get

Consulta os detalhes e configurações de um projeto específico pelo nanoID.

**Quando usar:** Use para inspecionar nome, configurações de webhook e limites de um projeto.

**Rota da API:** `GET /api/v3.1/org/owner/project/{nano_id}`

```go
func (s *ProjectsService) Get(ctx context.Context, nanoID string) (Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |

**Retorno:** `(Project, *Response, error)`. Devolve os dados completos do projeto (Project) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKeys` | `[]ProjectAPIKeysItem` | Lista de chaves de API. |
| `Config` | `*ProjectConfig` | Objeto de configuração detalhada do recurso. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Deleted` | `bool` | Indica se o recurso foi excluído. |
| `Email` | `string` | Propriedade email usada no objeto Project da API Composio. |
| `EventWebhookURL` | `string` | Endereço de event webhook configurado em Project. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `IsNewWebhook` | `bool` | Sinalizador booleano que controla is new webhook em Project. |
| `LastSubscribedAt` | `string` | Registro temporal de last subscribed at em Project. |
| `Name` | `string` | Nome de exibição do recurso. |
| `OrgID` | `string` | Identificador da organização na Composio. |
| `TriggersEnabled` | `bool` | Propriedade triggers enabled usada no objeto Project da API Composio. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |
| `WebhookSecret` | `Secret` | Credencial ou chave de webhook secret protegida em Project. |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |
| `WebhookVersion` | `string` | Propriedade webhook version usada no objeto Project da API Composio. |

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
proj, _, err := client.Projects.Get(ctx, "pr_ficticio123")
if err != nil {
	return err
}
fmt.Println(proj.ID, proj.Name)
```

### Projects.GetAPIKey

Consulta os detalhes de uma chave de API específica de um projeto.

**Quando usar:** Use para conferir nome, política e IPs permitidos de uma chave antes de atualizá-la.

**Rota da API:** `GET /api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}`

```go
func (s *ProjectsService) GetAPIKey(ctx context.Context, id string, keyID string) (ProjectAPIKey, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |
| `keyID` | `string` | Sim | Identificador da chave de API do projeto. |

**Retorno:** `(ProjectAPIKey, *Response, error)`. Devolve os dados da chave de API (ProjectAPIKey) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedIPs` | `[]string` | Lista de endereços IP ou blocos CIDR autorizados a usar a chave de API. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `CreatedBy` | `string` | Propriedade created by usada no objeto ProjectAPIKey da API Composio. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `KeyPreview` | `string` | Propriedade key preview usada no objeto ProjectAPIKey da API Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `Policy` | `*ProjectAPIKeyPolicy` | Política de permissões e restrições aplicada à chave de API. |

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
k, _, err := client.Projects.GetAPIKey(ctx, "pr_ficticio123", "key_ficticia123")
if err != nil {
	return err
}
fmt.Println(k.ID, k.Name)
```

### Projects.List

Lista os projetos acessíveis na organização.

**Quando usar:** Use para consultar os projetos existentes e obter o nanoID de cada projeto.

**Rota da API:** `GET /api/v3.1/org/project/list`

```go
func (s *ProjectsService) List(ctx context.Context, opts *ProjectListOptions) (ProjectListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ListAllOrgProjects` | `*bool` | Não | Quando true, retorna todos os projetos da organização em vez de apenas os do usuário. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(ProjectListResponse, *Response, error)`. Devolve a lista de projetos (ProjectListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentPage` | `float64` | Número da página atual retornada. |
| `Data` | `[]ProjectSummary` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `TotalItems` | `float64` | Total geral de itens encontrados. |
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
res, _, err := client.Projects.List(ctx, &composio.ProjectListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Projects.ListAPIKeys

Lista as chaves de API cadastradas em um projeto da organização.

**Quando usar:** Use para auditar chaves ativas, IPs permitidos e políticas de acesso do projeto.

**Rota da API:** `GET /api/v3.1/org/owner/project/{id}/api_keys`

```go
func (s *ProjectsService) ListAPIKeys(ctx context.Context, id string, opts *ProjectKeyListOptions) (ProjectKeyListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |

**Retorno:** `(ProjectKeyListResponse, *Response, error)`. Devolve a lista paginada de chaves de API do projeto (ProjectKeyListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]ProjectKeyListResponseItemsItem` | Registros retornados nesta página ou lista. |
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
res, _, err := client.Projects.ListAPIKeys(ctx, "pr_ficticio123", &composio.ProjectKeyListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Projects.ListOwned

Lista os projetos de propriedade da organização autenticada via WithOrgAPIKey.

**Quando usar:** Use em rotinas administrativas com chave de organização para gerenciar todos os projetos próprios.

**Rota da API:** `GET /api/v3.1/org/owner/project/list`

```go
func (s *ProjectsService) ListOwned(ctx context.Context, opts *OwnedProjectListOptions) (OwnedProjectListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(OwnedProjectListResponse, *Response, error)`. Devolve a lista de projetos próprios (OwnedProjectListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentPage` | `float64` | Número da página atual retornada. |
| `Data` | `[]ProjectSummary` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `TotalItems` | `float64` | Total geral de itens encontrados. |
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
res, _, err := client.Projects.ListOwned(ctx, &composio.OwnedProjectListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Projects.RegenerateAPIKey

Regenera a chave de API principal de um projeto. Atenção: invalida a chave anterior e exige atualização imediata nos sistemas que a utilizam. Nunca repete automaticamente.

**Quando usar:** Use em rotação planejada de credenciais ou após suspeita de exposição da chave.

**Rota da API:** `POST /api/v3.1/org/owner/project/{nano_id}/regenerate_api_key`

```go
func (s *ProjectsService) RegenerateAPIKey(ctx context.Context, nanoID string) (ProjectKeyRegenResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |

**Retorno:** `(ProjectKeyRegenResponse, *Response, error)`. Devolve a nova chave gerada encapsulada em Secret (ProjectKeyRegenResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `APIKey` | `*ProjectAPIKeysItem` | Chave de API protegida em Secret. |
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
res, _, err := client.Projects.RegenerateAPIKey(ctx, "pr_ficticio123")
if err != nil {
	return err
}
fmt.Println(res)
```

### Projects.Update

Atualiza as configurações de um projeto existente na organização. Não repete automaticamente.

**Quando usar:** Use para alterar ajustes do projeto (como webhooks, retenção ou políticas).

**Rota da API:** `PATCH /api/v3.1/org/owner/project/{nano_id}`

```go
func (s *ProjectsService) Update(ctx context.Context, nanoID string, in ProjectUpdateRequest) (ProjectUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.Config.CustomerFileStorage.Bucket` | `string` | Sim | Propriedade bucket usada no objeto ProjectUpdateRequestFileStorage da API Composio. |
| `in.Config.CustomerFileStorage.Provider` | `string` | Sim | Propriedade provider usada no objeto ProjectUpdateRequestFileStorage da API Composio. |
| `in.Config.CustomerFileStorage.Region` | `string` | Sim | Região geográfica ou datacenter da conta no provedor externo. |
| `in.Config.CustomerFileStorage.RoleArn` | `string` | Sim | Propriedade role arn usada no objeto ProjectUpdateRequestFileStorage da API Composio. |
| `in.Config.DisplayName` | `string` | Não | Nome amigável exibido na interface para o usuário. |
| `in.Config.EnableInstant` | `*bool` | Não | Sinalizador booleano que controla enable instant em ProjectUpdateRequestConfig. |
| `in.Config.LogoURL` | `json.RawMessage` | Não | Endereço de logo configurado em ProjectUpdateRequestConfig. |
| `in.Config.SignedURLFileExpiryInSeconds` | `*float64` | Não | Propriedade signed url file expiry in seconds usada no objeto ProjectUpdateRequestConfig da API Composio. |
| `in.Config.Theme` | `json.RawMessage` | Não | Propriedade theme usada no objeto ProjectUpdateRequestConfig da API Composio. |

**Retorno:** `(ProjectUpdateResponse, *Response, error)`. Devolve o projeto atualizado (ProjectUpdateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Config` | `*ProjectConfig` | Objeto de configuração detalhada do recurso. |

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
res, _, err := client.Projects.Update(ctx, "pr_ficticio123", composio.ProjectUpdateRequest{
	Config: &composio.ProjectUpdateRequestConfig{DisplayName: "Projeto Principal"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Projects.UpdateAPIKey

Atualiza nome, lista de IPs permitidos ou política de permissões de uma chave de API de projeto. Não repete automaticamente.

**Quando usar:** Use para restringir IPs ou ajustar permissões de uma chave já emitida.

**Rota da API:** `PATCH /api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}`

```go
func (s *ProjectsService) UpdateAPIKey(ctx context.Context, id string, keyID string, in ProjectKeyUpdateRequest) (ProjectAPIKey, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |
| `keyID` | `string` | Sim | Identificador da chave de API do projeto. |
| `in.AllowedIPs` | `[]string` | Não | Lista de endereços IP ou blocos CIDR autorizados a usar a chave de API. |
| `in.Name` | `string` | Não | Nome de exibição do recurso. |
| `in.Policy.Mode` | `string` | Sim | Modo de operação ou execução selecionado. |
| `in.Policy.Permissions.Access` | `string` | Sim | Propriedade access usada no objeto ProjectCreateRequestAPIKeyPermissionsItem da API Composio. |
| `in.Policy.Permissions.Preset` | `string` | Sim | Propriedade preset usada no objeto ProjectCreateRequestAPIKeyPermissionsItem da API Composio. |

**Retorno:** `(ProjectAPIKey, *Response, error)`. Devolve a chave de API atualizada (ProjectAPIKey) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedIPs` | `[]string` | Lista de endereços IP ou blocos CIDR autorizados a usar a chave de API. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `CreatedBy` | `string` | Propriedade created by usada no objeto ProjectAPIKey da API Composio. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `KeyPreview` | `string` | Propriedade key preview usada no objeto ProjectAPIKey da API Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `Policy` | `*ProjectAPIKeyPolicy` | Política de permissões e restrições aplicada à chave de API. |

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
k, _, err := client.Projects.UpdateAPIKey(ctx, "pr_ficticio123", "key_ficticia123", composio.ProjectKeyUpdateRequest{
	Name: "Chave Backend Producao",
})
if err != nil {
	return err
}
fmt.Println(k.ID, k.Name)
```

### Projects.UsageByEntity

Detalha o consumo do projeto agrupado por entidade (como toolkit, ferramenta ou usuário).

**Quando usar:** Use para identificar quais ferramentas ou usuários mais consomem recursos no projeto.

**Rota da API:** `POST /api/v3.1/project/usage/{entity_type}`

```go
func (s *ProjectsService) UsageByEntity(ctx context.Context, entityType string, in ProjectUsageEntityRequest) (UsageByEntity, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `entityType` | `string` | Sim | Tipo de entidade usado para agrupar o relatório de consumo. |
| `in.Filters.SessionID` | `[]string` | Não | Identificador único da sessão do Tool Router. |
| `in.Filters.UserID` | `[]string` | Não | Identificador do usuário final na sua aplicação. |
| `in.From` | `*float64` | Não | Início do intervalo temporal (timestamp numérico). |
| `in.GroupBy` | `string` | Não | Dimensão usada para agrupar as métricas de uso. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de itens retornados por página. |
| `in.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `in.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `in.To` | `*float64` | Não | Fim do intervalo temporal (timestamp numérico). |

**Retorno:** `(UsageByEntity, *Response, error)`. Devolve o detalhamento de consumo agrupado (UsageByEntity) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EntityType` | `string` | Propriedade entity type usada no objeto UsageByEntity da API Composio. |
| `EventCount` | `int64` | Propriedade event count usada no objeto UsageByEntity da API Composio. |
| `Groups` | `[]UsageEntityGroup` | Propriedade groups usada no objeto UsageByEntity da API Composio. |
| `TotalQuantity` | `string` | Propriedade total quantity usada no objeto UsageByEntity da API Composio. |
| `Unit` | `string` | Propriedade unit usada no objeto UsageByEntity da API Composio. |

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
res, _, err := client.Projects.UsageByEntity(ctx, "tool_executions", composio.ProjectUsageEntityRequest{
	GroupBy: "toolkit",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Projects.UsageSummary

Consulta o resumo consolidado de uso do projeto atual por tipo de entidade e período.

**Quando usar:** Use para monitorar o volume de execuções e consumo dentro do projeto.

**Rota da API:** `POST /api/v3.1/project/usage/summary`

```go
func (s *ProjectsService) UsageSummary(ctx context.Context, in ProjectUsageSummaryRequest) (UsageSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.EntityTypes` | `[]string` | Não | Tipos de entidades incluídos no relatório de consumo. |
| `in.Filters.SessionID` | `[]string` | Não | Identificador único da sessão do Tool Router. |
| `in.Filters.UserID` | `[]string` | Não | Identificador do usuário final na sua aplicação. |
| `in.From` | `*float64` | Não | Início do intervalo temporal (timestamp numérico). |
| `in.To` | `*float64` | Não | Fim do intervalo temporal (timestamp numérico). |

**Retorno:** `(UsageSummary, *Response, error)`. Devolve o resumo consolidado de uso do projeto (UsageSummary) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Entities` | `map[string]UsageSummaryEntity` | Propriedade entities usada no objeto UsageSummary da API Composio. |
| `InstantCharge` | `string` | Propriedade instant charge usada no objeto UsageSummary da API Composio. |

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
res, _, err := client.Projects.UsageSummary(ctx, composio.ProjectUsageSummaryRequest{
	EntityTypes: []string{"tool_executions"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

