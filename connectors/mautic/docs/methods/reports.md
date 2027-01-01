# Reports (Mautic SDK para Go)

Relatórios personalizados do Mautic com leitura paginada por faixa de datas.

### Reports.All

Percorre todas as definições de relatórios personalizados cadastrados na instância.

**Quando usar:** Inventarie todos os relatórios disponíveis para exportação.

**Rota da API:** Iterador Go que pagina Reports.List automaticamente.

```go
func (s *ReportsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Report, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `iter.Seq2[Report, error]`. iter.Seq2[Report, error] entregando cada relatório.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
for rpt, err := range client.Reports.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(rpt.ID, rpt.Source)
}
```

### Reports.BatchCreate

Cadastra vários relatórios personalizados em uma chamada.

**Quando usar:** Provisione painéis de relatórios padrão em uma nova instância Mautic.

**Rota da API:** `POST /api/reports/batch/new`

```go
func (s *ReportsService) BatchCreate(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do relatório alvo em lotes. |
| `items.Name` | `*string` | Não | Título do relatório. |
| `items.Description` | `*string` | Não | Resumo da finalidade do relatório. |
| `items.Source` | `*string` | Não | Chave da fonte de dados. |
| `items.IsPublished` | `*bool` | Não | Publica ou oculta o relatório. |
| `items.Columns` | `[]string` | Não | Lista de colunas incluídas. |
| `items.Filters.Column` | `string` | Não | Chave da coluna filtrada. |
| `items.Filters.Glue` | `string` | Não | Combinação lógica ("and" ou "or"). |
| `items.Filters.Condition` | `string` | Não | Operador de comparação ("eq", "neq", "gt", "lt", "like", etc.). |
| `items.Filters.Value.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Dynamic` | `*bool` | Não | Permite sobrescrever o valor do filtro na hora da consulta. |

**Retorno:** `(BatchResult[Report], *Response, error)`. BatchResult[Report] com os relatórios salvos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Envios Mensais"
src := "emails"
res, _, err := client.Reports.BatchCreate(ctx, []mautic.ReportInput{{Name: &n, Source: &src}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Reports.BatchDelete

Apaga definitivamente os relatórios listados em ids.

**Quando usar:** Remova relatórios duplicados ou antigos em lote.

**Rota da API:** `DELETE /api/reports/batch/delete`

```go
func (s *ReportsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Report], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos relatórios a apagar. |

**Retorno:** `(BatchResult[Report], *Response, error)`. BatchResult[Report] confirmando a exclusão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.Reports.BatchDelete(ctx, []int{3, 4})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Reports.BatchReplace

Substitui inteiramente vários relatórios via PUT.

**Quando usar:** Reenvie colunas e filtros completos de múltiplos relatórios.

**Rota da API:** `PUT /api/reports/batch/edit`

```go
func (s *ReportsService) BatchReplace(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do relatório alvo em lotes. |
| `items.Name` | `*string` | Não | Título do relatório. |
| `items.Description` | `*string` | Não | Resumo da finalidade do relatório. |
| `items.Source` | `*string` | Não | Chave da fonte de dados. |
| `items.IsPublished` | `*bool` | Não | Publica ou oculta o relatório. |
| `items.Columns` | `[]string` | Não | Lista de colunas incluídas. |
| `items.Filters.Column` | `string` | Não | Chave da coluna filtrada. |
| `items.Filters.Glue` | `string` | Não | Combinação lógica ("and" ou "or"). |
| `items.Filters.Condition` | `string` | Não | Operador de comparação ("eq", "neq", "gt", "lt", "like", etc.). |
| `items.Filters.Value.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Dynamic` | `*bool` | Não | Permite sobrescrever o valor do filtro na hora da consulta. |

**Retorno:** `(BatchResult[Report], *Response, error)`. BatchResult[Report] após PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 3
n := "Envios Consolidados"
res, _, err := client.Reports.BatchReplace(ctx, []mautic.ReportInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Reports.BatchUpdate

Atualiza parcialmente múltiplos relatórios via PATCH.

**Quando usar:** Ajuste nome ou publicação de vários relatórios mantendo colunas e filtros.

**Rota da API:** `PATCH /api/reports/batch/edit`

```go
func (s *ReportsService) BatchUpdate(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do relatório alvo em lotes. |
| `items.Name` | `*string` | Não | Título do relatório. |
| `items.Description` | `*string` | Não | Resumo da finalidade do relatório. |
| `items.Source` | `*string` | Não | Chave da fonte de dados. |
| `items.IsPublished` | `*bool` | Não | Publica ou oculta o relatório. |
| `items.Columns` | `[]string` | Não | Lista de colunas incluídas. |
| `items.Filters.Column` | `string` | Não | Chave da coluna filtrada. |
| `items.Filters.Glue` | `string` | Não | Combinação lógica ("and" ou "or"). |
| `items.Filters.Condition` | `string` | Não | Operador de comparação ("eq", "neq", "gt", "lt", "like", etc.). |
| `items.Filters.Value.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Dynamic` | `*bool` | Não | Permite sobrescrever o valor do filtro na hora da consulta. |

**Retorno:** `(BatchResult[Report], *Response, error)`. BatchResult[Report] modificado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 3
pub := true
res, _, err := client.Reports.BatchUpdate(ctx, []mautic.ReportInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Reports.Create

Cria um novo relatório personalizado escolhendo fonte de dados, colunas e filtros.

**Quando usar:** Defina consultas recorrentes sobre leads, e-mails ou páginas.

**Rota da API:** `POST /api/reports/new`

```go
func (s *ReportsService) Create(ctx context.Context, in ReportInput) (Report, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do relatório alvo em lotes. |
| `in.Name` | `*string` | Não | Título do relatório. |
| `in.Description` | `*string` | Não | Resumo da finalidade do relatório. |
| `in.Source` | `*string` | Não | Chave da fonte de dados. |
| `in.IsPublished` | `*bool` | Não | Publica ou oculta o relatório. |
| `in.Columns` | `[]string` | Não | Lista de colunas incluídas. |
| `in.Filters.Column` | `string` | Não | Chave da coluna filtrada. |
| `in.Filters.Glue` | `string` | Não | Combinação lógica ("and" ou "or"). |
| `in.Filters.Condition` | `string` | Não | Operador de comparação ("eq", "neq", "gt", "lt", "like", etc.). |
| `in.Filters.Value.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Dynamic` | `*bool` | Não | Permite sobrescrever o valor do filtro na hora da consulta. |

**Retorno:** `(Report, *Response, error)`. Report criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do relatório. |
| `Name` | `string` | Título do relatório. |
| `Description` | `string` | Notas sobre o propósito da consulta. |
| `Source` | `string` | Fonte de dados consultada (ex.: "emails" ou "leads"). |
| `IsPublished` | `bool` | Indica se o relatório está publicado. |
| `Columns` | `[]string` | Chaves de colunas selecionadas no relatório. |
| `Filters` | `ListMap[ReportFilter]` | Regras de filtro aplicadas ao relatório. |
| `DateAdded` | `Timestamp` | Data de criação do relatório. |
| `DateModified` | `Timestamp` | Data da última revisão do relatório. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Leads por Origem"
src := "leads"
rpt, _, err := client.Reports.Create(ctx, mautic.ReportInput{Name: &n, Source: &src, Columns: []string{"l.email", "l.date_added"}})
if err != nil {
	return err
}
fmt.Println(rpt.ID)
```

### Reports.Delete

Exclui permanentemente um relatório pelo ID.

**Quando usar:** Apague um relatório que não é mais utilizado.

**Rota da API:** `DELETE /api/reports/{id}/delete`

```go
func (s *ReportsService) Delete(ctx context.Context, id int) (Report, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do relatório. |

**Retorno:** `(Report, *Response, error)`. Report removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do relatório. |
| `Name` | `string` | Título do relatório. |
| `Description` | `string` | Notas sobre o propósito da consulta. |
| `Source` | `string` | Fonte de dados consultada (ex.: "emails" ou "leads"). |
| `IsPublished` | `bool` | Indica se o relatório está publicado. |
| `Columns` | `[]string` | Chaves de colunas selecionadas no relatório. |
| `Filters` | `ListMap[ReportFilter]` | Regras de filtro aplicadas ao relatório. |
| `DateAdded` | `Timestamp` | Data de criação do relatório. |
| `DateModified` | `Timestamp` | Data da última revisão do relatório. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
rpt, _, err := client.Reports.Delete(ctx, 3)
if err != nil {
	return err
}
fmt.Println(rpt.Name)
```

### Reports.Get

Busca a definição e os dados de um relatório com intervalo opcional de datas e paginação.

**Quando usar:** Extraia linhas de um relatório para BI ou exportações periódicas.

**Rota da API:** `GET /api/reports/{id}`

```go
func (s *ReportsService) Get(ctx context.Context, id int, opts ...ReportGetOptions) (Report, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do relatório. |
| `opts.DateFrom` | `string` | Não | Data inicial (YYYY-MM-DD). |
| `opts.DateTo` | `string` | Não | Data final (YYYY-MM-DD). |
| `opts.Page` | `int` | Não | Número da página baseado em 1. |
| `opts.Limit` | `int` | Não | Máximo de linhas devolvidas por página. |

**Retorno:** `(Report, *Response, error)`. Report contendo definição e linhas retornadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do relatório. |
| `Name` | `string` | Título do relatório. |
| `Description` | `string` | Notas sobre o propósito da consulta. |
| `Source` | `string` | Fonte de dados consultada (ex.: "emails" ou "leads"). |
| `IsPublished` | `bool` | Indica se o relatório está publicado. |
| `Columns` | `[]string` | Chaves de colunas selecionadas no relatório. |
| `Filters` | `ListMap[ReportFilter]` | Regras de filtro aplicadas ao relatório. |
| `DateAdded` | `Timestamp` | Data de criação do relatório. |
| `DateModified` | `Timestamp` | Data da última revisão do relatório. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
rpt, _, err := client.Reports.Get(ctx, 3, mautic.ReportGetOptions{DateFrom: "2026-01-01", DateTo: "2026-01-31", Page: 1, Limit: 100})
if err != nil {
	return err
}
fmt.Println(rpt.Name, rpt.Source)
```

### Reports.List

Lista uma página de relatórios configurados na instância.

**Quando usar:** Consulte relatórios com busca por nome ou fonte de dados.

**Rota da API:** `GET /api/reports`

```go
func (s *ReportsService) List(ctx context.Context, opts ListOptions) (Page[Report], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[Report], *Response, error)`. Page[Report] da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.Reports.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Reports.Replace

Sobrescreve integralmente um relatório via PUT.

**Quando usar:** Reenvie fonte, colunas e filtros completos de um relatório.

**Rota da API:** `PUT /api/reports/{id}/edit`

```go
func (s *ReportsService) Replace(ctx context.Context, id int, in ReportInput) (Report, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do relatório. |
| `in.ID` | `*int` | Não | ID do relatório alvo em lotes. |
| `in.Name` | `*string` | Não | Título do relatório. |
| `in.Description` | `*string` | Não | Resumo da finalidade do relatório. |
| `in.Source` | `*string` | Não | Chave da fonte de dados. |
| `in.IsPublished` | `*bool` | Não | Publica ou oculta o relatório. |
| `in.Columns` | `[]string` | Não | Lista de colunas incluídas. |
| `in.Filters.Column` | `string` | Não | Chave da coluna filtrada. |
| `in.Filters.Glue` | `string` | Não | Combinação lógica ("and" ou "or"). |
| `in.Filters.Condition` | `string` | Não | Operador de comparação ("eq", "neq", "gt", "lt", "like", etc.). |
| `in.Filters.Value.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Dynamic` | `*bool` | Não | Permite sobrescrever o valor do filtro na hora da consulta. |

**Retorno:** `(Report, *Response, error)`. Report gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do relatório. |
| `Name` | `string` | Título do relatório. |
| `Description` | `string` | Notas sobre o propósito da consulta. |
| `Source` | `string` | Fonte de dados consultada (ex.: "emails" ou "leads"). |
| `IsPublished` | `bool` | Indica se o relatório está publicado. |
| `Columns` | `[]string` | Chaves de colunas selecionadas no relatório. |
| `Filters` | `ListMap[ReportFilter]` | Regras de filtro aplicadas ao relatório. |
| `DateAdded` | `Timestamp` | Data de criação do relatório. |
| `DateModified` | `Timestamp` | Data da última revisão do relatório. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Leads Completo"
src := "leads"
rpt, _, err := client.Reports.Replace(ctx, 3, mautic.ReportInput{Name: &n, Source: &src})
if err != nil {
	return err
}
fmt.Println(rpt.Name)
```

### Reports.Update

Edita parcialmente nome, colunas ou publicação de um relatório via PATCH.

**Quando usar:** Ajuste detalhes do relatório preservando os filtros configurados.

**Rota da API:** `PATCH /api/reports/{id}/edit`

```go
func (s *ReportsService) Update(ctx context.Context, id int, in ReportInput) (Report, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do relatório. |
| `in.ID` | `*int` | Não | ID do relatório alvo em lotes. |
| `in.Name` | `*string` | Não | Título do relatório. |
| `in.Description` | `*string` | Não | Resumo da finalidade do relatório. |
| `in.Source` | `*string` | Não | Chave da fonte de dados. |
| `in.IsPublished` | `*bool` | Não | Publica ou oculta o relatório. |
| `in.Columns` | `[]string` | Não | Lista de colunas incluídas. |
| `in.Filters.Column` | `string` | Não | Chave da coluna filtrada. |
| `in.Filters.Glue` | `string` | Não | Combinação lógica ("and" ou "or"). |
| `in.Filters.Condition` | `string` | Não | Operador de comparação ("eq", "neq", "gt", "lt", "like", etc.). |
| `in.Filters.Value.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Dynamic` | `*bool` | Não | Permite sobrescrever o valor do filtro na hora da consulta. |

**Retorno:** `(Report, *Response, error)`. Report atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do relatório. |
| `Name` | `string` | Título do relatório. |
| `Description` | `string` | Notas sobre o propósito da consulta. |
| `Source` | `string` | Fonte de dados consultada (ex.: "emails" ou "leads"). |
| `IsPublished` | `bool` | Indica se o relatório está publicado. |
| `Columns` | `[]string` | Chaves de colunas selecionadas no relatório. |
| `Filters` | `ListMap[ReportFilter]` | Regras de filtro aplicadas ao relatório. |
| `DateAdded` | `Timestamp` | Data de criação do relatório. |
| `DateModified` | `Timestamp` | Data da última revisão do relatório. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
desc := "Relatório semanal de leads"
rpt, _, err := client.Reports.Update(ctx, 3, mautic.ReportInput{Description: &desc})
if err != nil {
	return err
}
fmt.Println(rpt.ID)
```

