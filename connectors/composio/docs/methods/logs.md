# Logs (Composio SDK para Go)

Consulta e pesquisa nos registros detalhados de execução de ferramentas.

### Logs.GetExecution

Consulta os detalhes completos de um log de execução de ferramenta pelo identificador.

**Quando usar:** Use após localizar o LogID em um erro ou em QueryExecutions para inspecionar entrada e saída.

**Rota da API:** `GET /api/v3.1/logs/tool_execution/{id}`

```go
func (s *LogsService) GetExecution(ctx context.Context, id string) (ExecutionLog, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |

**Retorno:** `(ExecutionLog, *Response, error)`. Devolve o registro completo da execução (ExecutionLog) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Context` | `*ExecutionLogContext` | Propriedade context usada no objeto ExecutionLog da API Composio. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Level` | `string` | Propriedade level usada no objeto ExecutionLog da API Composio. |
| `Message` | `string` | Mensagem explicativa devolvida pela plataforma. |
| `Metadata` | `*ExecutionLogQueryResponseLogsItemMetadata` | Propriedade metadata usada no objeto ExecutionLog da API Composio. |
| `Metrics` | `json.RawMessage` | Propriedade metrics usada no objeto ExecutionLog da API Composio. |
| `Parent` | `*ExecutionLogQueryResponseLogsItemParent` | Propriedade parent usada no objeto ExecutionLog da API Composio. |
| `Source` | `*ExecutionLogSource` | Propriedade source usada no objeto ExecutionLog da API Composio. |
| `Status` | `string` | Situação operacional atual do recurso. |
| `Timestamp` | `string` | Carimbo de data e hora do evento. |
| `Timings` | `*ExecutionLogTimings` | Propriedade timings usada no objeto ExecutionLog da API Composio. |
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
logEntry, _, err := client.Logs.GetExecution(ctx, "log_ficticio123")
if err != nil {
	return err
}
fmt.Println(logEntry.ID, logEntry.Level)
```

### Logs.QueryExecutions

Pesquisa registros de execução de ferramentas com filtros de período, status e ordenação.

**Quando usar:** Use para auditar chamadas de ferramentas, diagnosticar falhas ou localizar o ID de um log.

**Rota da API:** `POST /api/v3.1/logs/tool_execution`

```go
func (s *LogsService) QueryExecutions(ctx context.Context, in ExecutionLogQueryRequest) (ExecutionLogQueryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |
| `in.Filters.Field` | `string` | Sim | Propriedade field usada no objeto ExecutionLogQueryRequestFiltersItem da API Composio. |
| `in.Filters.Operator` | `string` | Sim | Propriedade operator usada no objeto ExecutionLogQueryRequestFiltersItem da API Composio. |
| `in.Filters.Value` | `string` | Sim | Valor concreto armazenado quando o campo Nullable está preenchido e não nulo. |
| `in.Limit` | `*float64` | Não | Quantidade máxima de itens retornados por página. |
| `in.OrderDirection` | `string` | Não | Direção da ordenação (asc ou desc). |
| `in.TimeRange.From` | `float64` | Sim | Início do intervalo temporal (timestamp numérico). |
| `in.TimeRange.To` | `float64` | Sim | Fim do intervalo temporal (timestamp numérico). |

**Retorno:** `(ExecutionLogQueryResponse, *Response, error)`. Devolve a lista paginada de logs de execução (ExecutionLogQueryResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Logs` | `[]ExecutionLogQueryResponseLogsItem` | Propriedade logs usada no objeto ExecutionLogQueryResponse da API Composio. |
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
res, _, err := client.Logs.QueryExecutions(ctx, composio.ExecutionLogQueryRequest{
	OrderDirection: "desc",
})
if err != nil {
	return err
}
fmt.Println(len(res.Logs))
```

