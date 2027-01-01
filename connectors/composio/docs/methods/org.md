# Org (Composio SDK para Go)

Listagem de organizações do usuário e relatórios consolidados de uso por entidade na organização.

### Org.List

Lista as organizações acessíveis pela chave de usuário configurada em WithUserAPIKey.

**Quando usar:** Use para descobrir o identificador da organização antes de gerenciar projetos ou consultar uso.

**Rota da API:** `GET /api/v3.1/org/list`

```go
func (s *OrgService) List(ctx context.Context, opts *OrgListOptions) (OrgListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(OrgListResponse, *Response, error)`. Devolve a lista de organizações (OrgListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentPage` | `float64` | Número da página atual retornada. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `Organizations` | `[]OrgListResponseOrganizationsItem` | Propriedade organizations usada no objeto OrgListResponse da API Composio. |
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
res, _, err := client.Org.List(ctx, &composio.OrgListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(res.Organizations))
```

### Org.UsageByEntity

Detalha o consumo da organização agrupado por entidade (como projeto, toolkit ou usuário). Exige WithOrgAPIKey.

**Quando usar:** Use para identificar quais projetos ou toolkits mais consomem quota na organização.

**Rota da API:** `POST /api/v3.1/org/usage/{entity_type}`

```go
func (s *OrgService) UsageByEntity(ctx context.Context, entityType string, in OrgUsageEntityRequest) (UsageByEntity, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `entityType` | `string` | Sim | Tipo de entidade usado para agrupar o relatório de consumo. |
| `in.Filters.ProjectID` | `[]string` | Não | Identificador do projeto na Composio. |
| `in.Filters.SessionID` | `[]string` | Não | Identificador único da sessão do Tool Router. |
| `in.Filters.UserID` | `[]string` | Não | Identificador do usuário final na sua aplicação. |
| `in.From` | `*float64` | Não | Início do intervalo temporal (timestamp numérico). |
| `in.GroupBy` | `string` | Não | Dimensão usada para agrupar as métricas de uso. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de itens retornados por página. |
| `in.OrderBy` | `string` | Não | Campo usado para ordenar os resultados. |
| `in.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `in.To` | `*float64` | Não | Fim do intervalo temporal (timestamp numérico). |

**Retorno:** `(UsageByEntity, *Response, error)`. Devolve o detalhamento de uso agrupado (UsageByEntity) e os metadados HTTP.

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
res, _, err := client.Org.UsageByEntity(ctx, "tool_executions", composio.OrgUsageEntityRequest{
	GroupBy: "toolkit",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Org.UsageSummary

Consulta o resumo consolidado de consumo da organização por tipo de entidade e período (exige WithOrgAPIKey).

**Quando usar:** Use para acompanhar volume total de chamadas, gatilhos e consumo da organização.

**Rota da API:** `POST /api/v3.1/org/usage/summary`

```go
func (s *OrgService) UsageSummary(ctx context.Context, in OrgUsageSummaryRequest) (UsageSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.EntityTypes` | `[]string` | Não | Tipos de entidades incluídos no relatório de consumo. |
| `in.Filters.ProjectID` | `[]string` | Não | Identificador do projeto na Composio. |
| `in.Filters.SessionID` | `[]string` | Não | Identificador único da sessão do Tool Router. |
| `in.Filters.UserID` | `[]string` | Não | Identificador do usuário final na sua aplicação. |
| `in.From` | `*float64` | Não | Início do intervalo temporal (timestamp numérico). |
| `in.To` | `*float64` | Não | Fim do intervalo temporal (timestamp numérico). |

**Retorno:** `(UsageSummary, *Response, error)`. Devolve o resumo consolidado de uso (UsageSummary) e os metadados HTTP.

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
res, _, err := client.Org.UsageSummary(ctx, composio.OrgUsageSummaryRequest{
	EntityTypes: []string{"tool_executions"},
})
if err != nil {
	return err
}
fmt.Println(res)
```

