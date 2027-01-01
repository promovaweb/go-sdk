# DataTables (n8n SDK para Go)

Gestão de Data Tables do n8n: tabelas, colunas e inserção, consulta, atualização, upsert e exclusão de linhas.

### DataTables.All

Percorre automaticamente todas as páginas de Data Tables compatíveis com o filtro.

**Quando usar:** Use para listar todas as tabelas de dados do n8n sem controlar paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /data-tables até esgotar os cursores.

```go
func (s *DataTablesService) All(ctx context.Context, opts DataTableListOptions) iter.Seq2[DataTable, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Filter` | `string` | Não | Expressão de filtro em JSON. |
| `opts.SortBy` | `string` | Não | Campo e sentido de ordenação (por exemplo, "name:asc"). |

**Retorno:** `iter.Seq2[DataTable, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma DataTable por vez.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for dt, err := range client.DataTables.All(ctx, n8n.DataTableListOptions{ListOptions: n8n.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(dt.ID, dt.Name)
}
```

### DataTables.ClearRows

Apaga permanentemente todas as linhas de uma Data Table (trunca a tabela). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para zerar completamente os registros de uma tabela antes de uma recarga completa.

**Rota da API:** `DELETE /data-tables/{dataTableID}/rows/clear` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) ClearRows(ctx context.Context, dataTableID string, opts ...CallOption) (*DataTableClearResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table a esvaziar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTableClearResult, *Response, error)`. Devolve DataTableClearResult com a quantidade de linhas removidas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DeletedCount` | `int` | Quantidade total de linhas removidas. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DataTables.ClearRows(ctx, "dt_exemplo_001")
if err != nil {
	return err
}
fmt.Println(res.DeletedCount)
```

### DataTables.Create

Cria uma nova Data Table no n8n com suas colunas iniciais ou importada de um CSV.

**Quando usar:** Use para estruturar tabelas auxiliares usadas por workflows sem depender de banco externo.

**Rota da API:** `POST /data-tables` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) Create(ctx context.Context, in DataTableCreate, opts ...CallOption) (*DataTable, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Name` | `string` | Sim | Nome da nova tabela. |
| `in.Columns.ID` | `string` | Não | Identificador único da coluna. |
| `in.Columns.DataTableID` | `string` | Não | Identificador da tabela dona da coluna. |
| `in.Columns.Name` | `string` | Sim | Nome da coluna. |
| `in.Columns.Type` | `DataTableColumnType` | Sim | Tipo de dado da coluna ("string", "number", "boolean" ou "date"). |
| `in.Columns.Index` | `int` | Não | Posição visual baseada em zero. |
| `in.Columns.CSVColumnName` | `string` | Não | Nome da coluna de origem ao importar de CSV. |
| `in.Columns.CreatedAt` | `*time.Time` | Não | Data e hora de criação da coluna. |
| `in.Columns.UpdatedAt` | `*time.Time` | Não | Data e hora da última atualização da coluna. |
| `in.ProjectID` | `string` | Não | Projeto opcional onde a tabela será criada. |
| `in.FileID` | `string` | Não | Identificador opcional de arquivo CSV já enviado para popular a tabela. |
| `in.HasHeaders` | `*bool` | Não | Indica se o CSV referenciado em FileID possui linha de cabeçalho. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTable, *Response, error)`. Devolve a DataTable recém-criada com ID e colunas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tabela. |
| `Name` | `string` | Nome de exibição da tabela. |
| `ProjectID` | `string` | Identificador do projeto dono da tabela. |
| `SizeBytes` | `int64` | Tamanho aproximado ocupado em bytes. |
| `Columns` | `[]DataTableColumn` | Definições das colunas da tabela. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da tabela. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da tabela. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
dt, _, err := client.DataTables.Create(ctx, n8n.DataTableCreate{
	Name: "Clientes Ativos",
	Columns: []n8n.DataTableColumn{
		{Name: "email", Type: n8n.DataTableColumnTypeString},
	},
})
if err != nil {
	return err
}
fmt.Println(dt.ID)
```

### DataTables.CreateColumn

Adiciona uma nova coluna com nome e tipo definido a uma Data Table existente.

**Quando usar:** Use para evoluir o schema de uma Data Table já em uso.

**Rota da API:** `POST /data-tables/{dataTableID}/columns` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) CreateColumn(ctx context.Context, dataTableID string, in DataTableColumnCreate, opts ...CallOption) (*DataTableColumn, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `in.Name` | `string` | Sim | Nome da nova coluna. |
| `in.Type` | `DataTableColumnType` | Sim | Tipo de dado da coluna. |
| `in.Index` | `*int` | Não | Posição opcional baseada em zero. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTableColumn, *Response, error)`. Devolve a DataTableColumn criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da coluna. |
| `DataTableID` | `string` | Identificador da tabela dona da coluna. |
| `Name` | `string` | Nome da coluna. |
| `Type` | `DataTableColumnType` | Tipo de dado da coluna ("string", "number", "boolean" ou "date"). |
| `Index` | `int` | Posição visual baseada em zero. |
| `CSVColumnName` | `string` | Nome da coluna de origem ao importar de CSV. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da coluna. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização da coluna. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
col, _, err := client.DataTables.CreateColumn(ctx, "dt_exemplo_001", n8n.DataTableColumnCreate{
	Name: "ativo",
	Type: n8n.DataTableColumnTypeBoolean,
})
if err != nil {
	return err
}
fmt.Println(col.ID, col.Name)
```

### DataTables.Delete

Exclui permanentemente uma Data Table e todas as suas linhas. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após conferir DataTables.Dependencies para remover uma tabela que não é mais usada.

**Rota da API:** `DELETE /data-tables/{dataTableID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) Delete(ctx context.Context, dataTableID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.DataTables.Delete(ctx, "dt_exemplo_001"); err != nil {
	return err
}
```

### DataTables.DeleteColumn

Remove permanentemente uma coluna e todos os valores gravados nela na Data Table. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use quando um campo deixou de existir e pode ser apagado definitivamente.

**Rota da API:** `DELETE /data-tables/{dataTableID}/columns/{columnID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) DeleteColumn(ctx context.Context, dataTableID, columnID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `columnID` | `string` | Sim | Identificador da coluna a remover. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.DataTables.DeleteColumn(ctx, "dt_exemplo_001", "col_exemplo_001"); err != nil {
	return err
}
```

### DataTables.DeleteRows

Remove permanentemente as linhas da Data Table que atendem ao filtro informado (aceita DryRun para prévia). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para limpar registros específicos de uma tabela sem truncá-la inteira.

**Rota da API:** `DELETE /data-tables/{dataTableID}/rows/delete` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) DeleteRows(ctx context.Context, dataTableID string, opts DataTableRowsDeleteOptions, callOpts ...CallOption) (*DataTableRowsMutationResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `opts.Filter` | `string` | Não | Filtro JSON que seleciona as linhas a remover. |
| `opts.ReturnData` | `*bool` | Não | Quando ligado, devolve as linhas removidas na resposta. |
| `opts.DryRun` | `*bool` | Não | Quando ligado, apenas simula sem apagar nenhuma linha. |
| `callOpts` | `...CallOption` | Não | Opções por chamada, como WithIdempotencyKey. |

**Retorno:** `(*DataTableRowsMutationResult, *Response, error)`. Devolve DataTableRowsMutationResult com o resultado da exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
dry := true
res, _, err := client.DataTables.DeleteRows(ctx, "dt_exemplo_001", n8n.DataTableRowsDeleteOptions{
	Filter: `{"type":"and","filters":[{"columnName":"ativo","condition":"eq","value":false}]}`,
	DryRun: &dry,
})
if err != nil {
	return err
}
fmt.Println(res != nil)
```

### DataTables.Dependencies

Lista uma página de workflows ou recursos que dependem de uma Data Table.

**Quando usar:** Use antes de alterar colunas ou apagar uma Data Table para verificar impacto.

**Rota da API:** `GET /data-tables/{dataTableID}/dependencies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) Dependencies(ctx context.Context, dataTableID string, opts ListOptions) (*DependencyList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(*DependencyList, *Response, error)`. Devolve DependencyList com os dependentes e contagem de inacessíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]Dependency` | Dependências acessíveis nesta página. |
| `InaccessibleCount` | `int` | Quantidade de dependências às quais a chave atual não tem acesso. |
| `NextCursor` | `string` | Marcador para a próxima página, se houver. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
deps, _, err := client.DataTables.Dependencies(ctx, "dt_exemplo_001", n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(deps.Data))
```

### DataTables.Get

Busca os metadados e o tamanho de uma Data Table pelo ID.

**Quando usar:** Use para inspecionar colunas e uso de armazenamento de uma tabela específica.

**Rota da API:** `GET /data-tables/{dataTableID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) Get(ctx context.Context, dataTableID string) (*DataTable, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |

**Retorno:** `(*DataTable, *Response, error)`. Devolve a DataTable encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tabela. |
| `Name` | `string` | Nome de exibição da tabela. |
| `ProjectID` | `string` | Identificador do projeto dono da tabela. |
| `SizeBytes` | `int64` | Tamanho aproximado ocupado em bytes. |
| `Columns` | `[]DataTableColumn` | Definições das colunas da tabela. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da tabela. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da tabela. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
dt, _, err := client.DataTables.Get(ctx, "dt_exemplo_001")
if err != nil {
	return err
}
fmt.Println(dt.Name, dt.SizeBytes)
```

### DataTables.InsertRows

Insere uma ou mais linhas em uma Data Table.

**Quando usar:** Use para carregar registros em lote vindos do seu sistema para consumo em workflows.

**Rota da API:** `POST /data-tables/{dataTableID}/rows` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) InsertRows(ctx context.Context, dataTableID string, in DataTableRowsInsertRequest, opts ...CallOption) (*DataTableRowsInsertResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `in.Data` | `[]map[string]any` | Sim | Lista de objetos coluna-valor a inserir. |
| `in.ReturnType` | `string` | Não | Formato da resposta ("all", "count" ou "id"). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTableRowsInsertResult, *Response, error)`. Devolve DataTableRowsInsertResult conforme ReturnType (contagem, IDs ou linhas).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Verdadeiro quando ReturnType é "count" e a inserção funcionou. |
| `InsertedRows` | `int` | Quantidade de linhas inseridas quando ReturnType é "count". |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DataTables.InsertRows(ctx, "dt_exemplo_001", n8n.DataTableRowsInsertRequest{
	Data:       []map[string]any{{"email": "maria@example.com"}},
	ReturnType: "count",
})
if err != nil {
	return err
}
fmt.Println(res.InsertedRows)
```

### DataTables.List

Lista uma página de Data Tables com filtro e ordenação opcionais.

**Quando usar:** Use para consultar tabelas existentes de forma paginada.

**Rota da API:** `GET /data-tables` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) List(ctx context.Context, opts DataTableListOptions) (Page[DataTable], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Filter` | `string` | Não | Expressão de filtro em JSON. |
| `opts.SortBy` | `string` | Não | Campo e sentido de ordenação (por exemplo, "name:asc"). |

**Retorno:** `(Page[DataTable], *Response, error)`. Devolve Page[DataTable] com as tabelas da página e NextCursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.DataTables.List(ctx, n8n.DataTableListOptions{SortBy: "name:asc"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### DataTables.ListColumns

Lista todas as colunas definidas em uma Data Table.

**Quando usar:** Use para conferir nomes, tipos e ordem das colunas antes de inserir ou filtrar linhas.

**Rota da API:** `GET /data-tables/{dataTableID}/columns` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) ListColumns(ctx context.Context, dataTableID string) ([]DataTableColumn, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |

**Retorno:** `([]DataTableColumn, *Response, error)`. Devolve a lista de DataTableColumn da tabela.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da coluna. |
| `DataTableID` | `string` | Identificador da tabela dona da coluna. |
| `Name` | `string` | Nome da coluna. |
| `Type` | `DataTableColumnType` | Tipo de dado da coluna ("string", "number", "boolean" ou "date"). |
| `Index` | `int` | Posição visual baseada em zero. |
| `CSVColumnName` | `string` | Nome da coluna de origem ao importar de CSV. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da coluna. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização da coluna. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cols, _, err := client.DataTables.ListColumns(ctx, "dt_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(cols))
```

### DataTables.ListRows

Consulta uma página de linhas de uma Data Table com filtro, busca e ordenação.

**Quando usar:** Use para ler registros armazenados em uma Data Table.

**Rota da API:** `GET /data-tables/{dataTableID}/rows` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) ListRows(ctx context.Context, dataTableID string, opts DataTableRowsListOptions) (Page[DataTableRow], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Filter` | `string` | Não | Expressão de filtro em JSON. |
| `opts.SortBy` | `string` | Não | Coluna e sentido de ordenação. |
| `opts.Search` | `string` | Não | Busca textual nas linhas da tabela. |

**Retorno:** `(Page[DataTableRow], *Response, error)`. Devolve Page[DataTableRow] com as linhas da página e NextCursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.DataTables.ListRows(ctx, "dt_exemplo_001", n8n.DataTableRowsListOptions{Search: "example.com"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### DataTables.Update

Renomeia uma Data Table existente.

**Quando usar:** Use para atualizar o nome de exibição de uma tabela.

**Rota da API:** `PATCH /data-tables/{dataTableID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) Update(ctx context.Context, dataTableID string, in DataTableUpdate, opts ...CallOption) (*DataTable, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `in.Name` | `string` | Sim | Novo nome de exibição da tabela. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTable, *Response, error)`. Devolve a DataTable atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tabela. |
| `Name` | `string` | Nome de exibição da tabela. |
| `ProjectID` | `string` | Identificador do projeto dono da tabela. |
| `SizeBytes` | `int64` | Tamanho aproximado ocupado em bytes. |
| `Columns` | `[]DataTableColumn` | Definições das colunas da tabela. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da tabela. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da tabela. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
dt, _, err := client.DataTables.Update(ctx, "dt_exemplo_001", n8n.DataTableUpdate{Name: "Clientes VIP"})
if err != nil {
	return err
}
fmt.Println(dt.Name)
```

### DataTables.UpdateColumn

Renomeia ou muda a posição de uma coluna em uma Data Table.

**Quando usar:** Use para ajustar o nome ou a ordem visual de uma coluna existente.

**Rota da API:** `PATCH /data-tables/{dataTableID}/columns/{columnID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) UpdateColumn(ctx context.Context, dataTableID, columnID string, in DataTableColumnUpdate, opts ...CallOption) (*DataTableColumn, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `columnID` | `string` | Sim | Identificador da coluna a atualizar. |
| `in.Name` | `string` | Não | Novo nome da coluna. |
| `in.Index` | `*int` | Não | Nova posição baseada em zero. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTableColumn, *Response, error)`. Devolve a DataTableColumn atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da coluna. |
| `DataTableID` | `string` | Identificador da tabela dona da coluna. |
| `Name` | `string` | Nome da coluna. |
| `Type` | `DataTableColumnType` | Tipo de dado da coluna ("string", "number", "boolean" ou "date"). |
| `Index` | `int` | Posição visual baseada em zero. |
| `CSVColumnName` | `string` | Nome da coluna de origem ao importar de CSV. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da coluna. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização da coluna. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
idx := 0
col, _, err := client.DataTables.UpdateColumn(ctx, "dt_exemplo_001", "col_exemplo_001", n8n.DataTableColumnUpdate{
	Name:  "email_principal",
	Index: &idx,
})
if err != nil {
	return err
}
fmt.Println(col.Name)
```

### DataTables.UpdateRows

Atualiza os valores de todas as linhas da Data Table que atendem ao filtro informado.

**Quando usar:** Use para modificar registros em lote sem sobrescrever linhas fora do filtro.

**Rota da API:** `PATCH /data-tables/{dataTableID}/rows/update` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) UpdateRows(ctx context.Context, dataTableID string, in DataTableRowsMutationRequest, opts ...CallOption) (*DataTableRowsMutationResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `in.Filter.Type` | `string` | Não | Operador lógico ("and" ou "or"). |
| `in.Filter.Filters.ColumnName` | `string` | Sim | Nome da coluna avaliada. |
| `in.Filter.Filters.Condition` | `string` | Sim | Operador de comparação (por exemplo, "eq", "neq" ou "gt"). |
| `in.Filter.Filters.Value` | `any` | Sim | Valor comparado (texto, número, booleano ou null). |
| `in.Data` | `map[string]any` | Sim | Mapa de colunas e valores a gravar. |
| `in.ReturnData` | `*bool` | Não | Quando ligado, devolve as linhas afetadas. |
| `in.DryRun` | `*bool` | Não | Quando ligado, simula a operação sem alterar dados. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTableRowsMutationResult, *Response, error)`. Devolve DataTableRowsMutationResult com o resultado da atualização.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DataTables.UpdateRows(ctx, "dt_exemplo_001", n8n.DataTableRowsMutationRequest{
	Filter: n8n.DataTableRowFilter{
		Type:    "and",
		Filters: []n8n.DataTableRowFilterCondition{{ColumnName: "email", Condition: "eq", Value: "maria@example.com"}},
	},
	Data: map[string]any{"ativo": true},
})
if err != nil {
	return err
}
fmt.Println(res != nil)
```

### DataTables.UpsertRow

Atualiza as linhas compatíveis com o filtro ou insere uma nova linha quando nenhuma corresponde.

**Quando usar:** Use em sincronizações idempotentes de cadastros em Data Tables.

**Rota da API:** `POST /data-tables/{dataTableID}/rows/upsert` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *DataTablesService) UpsertRow(ctx context.Context, dataTableID string, in DataTableRowsMutationRequest, opts ...CallOption) (*DataTableRowsMutationResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `dataTableID` | `string` | Sim | Identificador da Data Table. |
| `in.Filter.Type` | `string` | Não | Operador lógico ("and" ou "or"). |
| `in.Filter.Filters.ColumnName` | `string` | Sim | Nome da coluna avaliada. |
| `in.Filter.Filters.Condition` | `string` | Sim | Operador de comparação (por exemplo, "eq", "neq" ou "gt"). |
| `in.Filter.Filters.Value` | `any` | Sim | Valor comparado (texto, número, booleano ou null). |
| `in.Data` | `map[string]any` | Sim | Mapa de colunas e valores a gravar. |
| `in.ReturnData` | `*bool` | Não | Quando ligado, devolve as linhas afetadas. |
| `in.DryRun` | `*bool` | Não | Quando ligado, simula a operação sem alterar dados. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*DataTableRowsMutationResult, *Response, error)`. Devolve DataTableRowsMutationResult com o resultado do upsert.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DataTables.UpsertRow(ctx, "dt_exemplo_001", n8n.DataTableRowsMutationRequest{
	Filter: n8n.DataTableRowFilter{
		Type:    "and",
		Filters: []n8n.DataTableRowFilterCondition{{ColumnName: "email", Condition: "eq", Value: "maria@example.com"}},
	},
	Data: map[string]any{"email": "maria@example.com", "ativo": true},
})
if err != nil {
	return err
}
fmt.Println(res != nil)
```

