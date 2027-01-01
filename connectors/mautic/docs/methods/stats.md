# Stats (Mautic SDK para Go)

Consulta direta às tabelas internas de estatísticas do Mautic.

### Stats.GetTable

Consulta linhas diretamente de uma tabela interna de estatísticas do Mautic (como email_stats ou page_hits).

**Quando usar:** Extraia registros granulares de entregas, aberturas ou acessos para data warehouses.

**Rota da API:** `GET /api/stats/{table}`

```go
func (s *StatsService) GetTable(ctx context.Context, table string, opts StatsQueryOptions) (StatsRowsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `table` | `string` | Sim | Nome da tabela obtido em Stats.ListTables (por exemplo, "email_stats"). |
| `opts.Start` | `int` | Não | Deslocamento inicial de linhas. |
| `opts.Limit` | `int` | Não | Quantidade máxima de linhas retornadas. |
| `opts.Order` | `string` | Não | Expressão serializada de ordenação aceita pelo Mautic. |
| `opts.Where` | `string` | Não | Expressão serializada de filtro WHERE aceita pelo Mautic. |

**Retorno:** `(StatsRowsResponse, *Response, error)`. StatsRowsResponse com total e linhas em JSON bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `FlexInt` | Contagem total de registros correspondentes na tabela. |
| `Stats` | `[]json.RawMessage` | Lista de linhas em JSON bruto. |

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
res, _, err := client.Stats.GetTable(ctx, "email_stats", mautic.StatsQueryOptions{Start: 0, Limit: 100})
if err != nil {
	return err
}
fmt.Println(res.Total, len(res.Stats))
```

### Stats.ListTables

Lista todas as tabelas de estatísticas consultáveis via API e suas colunas disponíveis.

**Quando usar:** Descubra os nomes exatos de tabelas e colunas antes de chamar Stats.GetTable.

**Rota da API:** `GET /api/stats`

```go
func (s *StatsService) ListTables(ctx context.Context) (StatsTablesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(StatsTablesResponse, *Response, error)`. StatsTablesResponse com AvailableTables e mapa TableColumns.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AvailableTables` | `[]string` | Nomes das tabelas aceitas por Stats.GetTable. |
| `TableColumns` | `json.RawMessage` | Mapa JSON das colunas disponíveis em cada tabela. |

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
res, _, err := client.Stats.ListTables(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.AvailableTables))
```

