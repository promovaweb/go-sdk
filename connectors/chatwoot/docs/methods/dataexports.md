# DataExports (Chatwoot SDK para Go)

Solicita, consulta e baixa exportações assíncronas de contatos, conversas e relatórios.

### DataExports.Create

Coloca na fila uma nova exportação assíncrona de contatos ou conversas da conta. Como é uma operação de escrita, o SDK nunca repete a chamada automaticamente em caso de falha.

**Quando usar:** Para disparar em segundo plano a geração de um arquivo completo de conversas ou contatos para análise externa ou backup.

**Rota da API:** `POST /api/v1/accounts/{account_id}/data_exports`

```go
func (s *DataExportsService) Create(ctx context.Context, accountID int64, in DataExportCreate) (DataExport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.DataType` | `string` | Sim | Define qual conjunto de dados será exportado: contacts (contatos) ou conversations (conversas). |
| `in.ScopeName` | `*string` | Não | Nome opcional do escopo aplicado à exportação de contatos. |
| `in.Columns` | `[]string` | Não | Lista ordenada com as colunas incluídas na exportação de conversas. |
| `in.ColumnNames` | `[]string` | Não | Lista ordenada com os nomes das colunas incluídas na exportação de contatos. |
| `in.Label` | `*string` | Não | Nome da etiqueta usada para filtrar quais contatos entram na exportação. |
| `in.Payload.AttributeKey` | `string` | Sim | Chave do atributo avaliado no filtro legado de contatos (por exemplo, email ou status). |
| `in.Payload.AttributeModel` | `*string` | Não | Modelo do atributo filtrado (por exemplo, standard para campos padrão ou custom para campos personalizados). |
| `in.Payload.CustomAttributeType` | `*string` | Não | Tipo de valor do atributo personalizado quando o filtro legado usa um campo customizado. |
| `in.Payload.FilterOperator` | `string` | Sim | Operador de comparação aplicado na condição de filtro (por exemplo, equal_to ou contains). |
| `in.Payload.Values` | `[]any` | Sim | Lista de valores comparados contra o atributo na condição de filtro. |
| `in.Payload.QueryOperator` | `string` | Não | Operador lógico que liga esta condição à próxima na lista de filtros (AND ou OR). |
| `in.Payload.Timezone` | `string` | Não | Fuso horário IANA opcional para comparar filtros de data (quando omitido, o padrão é UTC). |
| `in.Filters.AssigneeIDs` | `[]int64` | Não | Lista de identificadores numéricos dos agentes responsáveis pelas conversas que entram na exportação. |
| `in.Filters.CreatedAt.GTE` | `string` | Não | Data ou horário inicial (inclusive, em formato RFC 3339 ou data simples) para incluir registros criados a partir desse momento. |
| `in.Filters.CreatedAt.LT` | `string` | Não | Data ou horário final (exclusivo, em formato RFC 3339 ou data simples) para incluir apenas registros criados antes desse momento. |
| `in.Filters.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada cujos registros entram na exportação. |
| `in.Filters.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar os registros exportados. |
| `in.Filters.Priorities` | `[]string` | Não | Lista de níveis de prioridade usados para filtrar as conversas exportadas (por exemplo, low, medium, high ou urgent). |
| `in.Filters.Statuses` | `[]string` | Não | Lista de estados de conversa usados para filtrar o que será exportado (por exemplo, open, resolved, pending ou snoozed). |
| `in.Filters.TeamIDs` | `[]int64` | Não | Lista de identificadores numéricos das equipes responsáveis pelas conversas incluídas na exportação. |
| `in.IncludeMessageHistory` | `*bool` | Não | Quando verdadeiro, inclui o histórico completo de mensagens das conversas no arquivo exportado. |

**Retorno:** `(DataExport, *Response, error)`. Devolve os dados iniciais da tarefa de exportação criada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o trabalho de exportação. |
| `Name` | `string` | Nome opcional exibido para identificar a tarefa de exportação. |
| `Status` | `string` | Situação atual da tarefa de exportação (por exemplo, "queued", "completed" ou "failed"). |
| `DataType` | `string` | Identifica qual conjunto de dados foi exportado ("contacts" ou "conversations"). |
| `ExportType` | `string` | Identifica o tipo de recurso exportado quando informado pelo servidor. |
| `FileFormat` | `string` | Formato do arquivo final gerado pela exportação ("csv" ou "zip"). |
| `FileURL` | `string` | Endereço web (URL) para baixar o arquivo gerado, quando presente. |
| `Downloadable` | `bool` | Indica se o arquivo gerado já está pronto para download. |
| `CanRetry` | `bool` | Indica se uma exportação com falha ou travada pode ser tentada novamente. |
| `CanRerun` | `bool` | Indica se o endpoint legado de reexecução está disponível para esta exportação. |
| `Stalled` | `bool` | Indica se o trabalho de exportação ficou parado sem avançar. |
| `ProcessedRecords` | `int` | Quantidade de registros já processados até o momento. |
| `TotalRecords` | `int` | Quantidade total de registros prevista para ser exportada. |
| `ErrorMessage` | `string` | Mensagem explicando o motivo da falha quando o processamento não foi concluído. |
| `InitiatedBy` | `*DataExportInitiatedBy` | Dados do usuário que solicitou a geração da exportação. |
| `ExportOptions` | `json.RawMessage` | Objeto JSON bruto com as opções e filtros aplicados na geração da exportação. |
| `StartedAt` | `Timestamp` | Data e hora em que o processamento da exportação começou. |
| `CompletedAt` | `Timestamp` | Data e hora em que o processamento da exportação foi concluído. |
| `ExpiresAt` | `Timestamp` | Data e hora em que o link e o arquivo de download deixam de ficar disponíveis. |
| `ArtifactsExpiredAt` | `Timestamp` | Data e hora em que os arquivos expirados da exportação foram removidos do servidor. |
| `CreatedAt` | `Timestamp` | Data e hora em que o pedido de exportação foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização de progresso ou estado da exportação. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
includeHistory := false
job, _, err := client.DataExports.Create(ctx, 1, chatwoot.DataExportCreate{
	DataType:              "conversations",
	Columns:               []string{"id", "status", "created_at"},
	IncludeMessageHistory: &includeHistory,
})
if err != nil {
	return err
}
_ = job
```

### DataExports.Download

Obtém o endereço temporário assinado para baixar o arquivo de uma exportação de dados já concluída.

**Quando usar:** Assim que a exportação termina, para obter o link temporário e baixar o CSV ou ZIP gerado pelo Chatwoot.

**Rota da API:** `GET /api/v1/accounts/{account_id}/data_exports/{id}/download`

```go
func (s *DataExportsService) Download(ctx context.Context, accountID, exportID int64) (DataExportDownload, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `exportID` | `int64` | Sim | Identificador numérico da tarefa de exportação concluída cujo arquivo será baixado. |

**Retorno:** `(DataExportDownload, *Response, error)`. Devolve o objeto com o link temporário de download da exportação, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DownloadURL` | `string` | Endereço web (URL) temporário usado para baixar o arquivo gerado pela exportação. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
dl, _, err := client.DataExports.Download(ctx, 1, 42)
if err != nil {
	return err
}
_ = dl.DownloadURL
```

### DataExports.Get

Consulta o andamento e os detalhes de uma tarefa específica de exportação de dados, incluindo estado, quantidade processada e eventual mensagem de erro.

**Quando usar:** Durante o polling de uma exportação assíncrona, para saber se o arquivo já ficou pronto para download ou se houve falha.

**Rota da API:** `GET /api/v1/accounts/{account_id}/data_exports/{id}`

```go
func (s *DataExportsService) Get(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `exportID` | `int64` | Sim | Identificador numérico da tarefa de exportação que você quer consultar. |

**Retorno:** `(DataExport, *Response, error)`. Devolve os detalhes atualizados da tarefa de exportação, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o trabalho de exportação. |
| `Name` | `string` | Nome opcional exibido para identificar a tarefa de exportação. |
| `Status` | `string` | Situação atual da tarefa de exportação (por exemplo, "queued", "completed" ou "failed"). |
| `DataType` | `string` | Identifica qual conjunto de dados foi exportado ("contacts" ou "conversations"). |
| `ExportType` | `string` | Identifica o tipo de recurso exportado quando informado pelo servidor. |
| `FileFormat` | `string` | Formato do arquivo final gerado pela exportação ("csv" ou "zip"). |
| `FileURL` | `string` | Endereço web (URL) para baixar o arquivo gerado, quando presente. |
| `Downloadable` | `bool` | Indica se o arquivo gerado já está pronto para download. |
| `CanRetry` | `bool` | Indica se uma exportação com falha ou travada pode ser tentada novamente. |
| `CanRerun` | `bool` | Indica se o endpoint legado de reexecução está disponível para esta exportação. |
| `Stalled` | `bool` | Indica se o trabalho de exportação ficou parado sem avançar. |
| `ProcessedRecords` | `int` | Quantidade de registros já processados até o momento. |
| `TotalRecords` | `int` | Quantidade total de registros prevista para ser exportada. |
| `ErrorMessage` | `string` | Mensagem explicando o motivo da falha quando o processamento não foi concluído. |
| `InitiatedBy` | `*DataExportInitiatedBy` | Dados do usuário que solicitou a geração da exportação. |
| `ExportOptions` | `json.RawMessage` | Objeto JSON bruto com as opções e filtros aplicados na geração da exportação. |
| `StartedAt` | `Timestamp` | Data e hora em que o processamento da exportação começou. |
| `CompletedAt` | `Timestamp` | Data e hora em que o processamento da exportação foi concluído. |
| `ExpiresAt` | `Timestamp` | Data e hora em que o link e o arquivo de download deixam de ficar disponíveis. |
| `ArtifactsExpiredAt` | `Timestamp` | Data e hora em que os arquivos expirados da exportação foram removidos do servidor. |
| `CreatedAt` | `Timestamp` | Data e hora em que o pedido de exportação foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização de progresso ou estado da exportação. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
job, _, err := client.DataExports.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = job
```

### DataExports.List

Lista as tarefas de exportação de dados da conta junto com os contadores de capacidade e limite de exportações simultâneas.

**Quando usar:** Antes de enfileirar novas exportações, para conferir o histórico recente e checar se ainda há cota simultânea disponível.

**Rota da API:** `GET /api/v1/accounts/{account_id}/data_exports`

```go
func (s *DataExportsService) List(ctx context.Context, accountID int64, opts DataExportListOptions) (DataExportListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Status` | `string` | Não | Filtra a listagem pelo estado da tarefa de exportação (por exemplo, queued, completed ou failed). |
| `opts.BeforeID` | `int64` | Não | Identificador numérico usado como cursor para buscar apenas exportações mais antigas que esse registro. |

**Retorno:** `(DataExportListResult, *Response, error)`. Devolve a lista de exportações, a indicação se há itens mais antigos e os dados de capacidade da conta, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Payload` | `[]DataExport` | Lista com os trabalhos de exportação retornados nesta consulta. |
| `HasMore` | `bool` | Indica se existem exportações mais antigas disponíveis antes do último item listado. |
| `Capacity` | `*DataExportCapacity` | Contadores de uso e limite de exportações simultâneas devolvidos pelo Chatwoot. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DataExports.List(ctx, 1, chatwoot.DataExportListOptions{
	Status: "completed",
})
if err != nil {
	return err
}
_ = res
```

### DataExports.Preview

Gera uma prévia da exportação de dados com linhas de amostra e o formato final esperado do arquivo (csv ou zip), sem enfileirar a exportação completa.

**Quando usar:** Antes de rodar uma exportação pesada, para conferir algumas linhas de amostra e confirmar se o resultado sairá em CSV ou ZIP.

**Rota da API:** `POST /api/v1/accounts/{account_id}/data_exports/preview`

```go
func (s *DataExportsService) Preview(ctx context.Context, accountID int64, in DataExportPreviewRequest) (DataExportPreviewResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.DataType` | `string` | Não | Conjunto de dados consultado na prévia: conversations (conversas) ou contacts (contatos). |
| `in.Columns` | `[]string` | Não | Lista ordenada com as colunas exibidas na prévia da exportação. |
| `in.Filters.AssigneeIDs` | `[]int64` | Não | Lista de identificadores numéricos dos agentes responsáveis pelas conversas que entram na exportação. |
| `in.Filters.CreatedAt.GTE` | `string` | Não | Data ou horário inicial (inclusive, em formato RFC 3339 ou data simples) para incluir registros criados a partir desse momento. |
| `in.Filters.CreatedAt.LT` | `string` | Não | Data ou horário final (exclusivo, em formato RFC 3339 ou data simples) para incluir apenas registros criados antes desse momento. |
| `in.Filters.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada cujos registros entram na exportação. |
| `in.Filters.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar os registros exportados. |
| `in.Filters.Priorities` | `[]string` | Não | Lista de níveis de prioridade usados para filtrar as conversas exportadas (por exemplo, low, medium, high ou urgent). |
| `in.Filters.Statuses` | `[]string` | Não | Lista de estados de conversa usados para filtrar o que será exportado (por exemplo, open, resolved, pending ou snoozed). |
| `in.Filters.TeamIDs` | `[]int64` | Não | Lista de identificadores numéricos das equipes responsáveis pelas conversas incluídas na exportação. |
| `in.IncludeMessageHistory` | `*bool` | Não | Quando verdadeiro, indica na prévia que o histórico de mensagens será incluído na exportação. |

**Retorno:** `(DataExportPreviewResult, *Response, error)`. Devolve o formato de arquivo previsto e até 5 linhas de amostra em JSON bruto, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileFormat` | `string` | Formato do arquivo que será gerado na exportação definitiva ("csv" ou "zip"). |
| `Rows` | `[]json.RawMessage` | Amostra com até 5 linhas de exemplo no formato JSON bruto. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
preview, _, err := client.DataExports.Preview(ctx, 1, chatwoot.DataExportPreviewRequest{
	DataType: "conversations",
	Columns:  []string{"id", "status"},
})
if err != nil {
	return err
}
_ = preview
```

### DataExports.Retry

Solicita uma nova tentativa para uma tarefa de exportação que falhou ou ficou travada. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Quando uma exportação anterior falhou ou travou no servidor e precisa ser reprocessada mantendo a mesma configuração.

**Rota da API:** `POST /api/v1/accounts/{account_id}/data_exports/{id}/retry`

```go
func (s *DataExportsService) Retry(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `exportID` | `int64` | Sim | Identificador numérico da tarefa de exportação que falhou ou travou e deve ser executada novamente. |

**Retorno:** `(DataExport, *Response, error)`. Devolve os dados atualizados da tarefa de exportação recolocada em execução, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o trabalho de exportação. |
| `Name` | `string` | Nome opcional exibido para identificar a tarefa de exportação. |
| `Status` | `string` | Situação atual da tarefa de exportação (por exemplo, "queued", "completed" ou "failed"). |
| `DataType` | `string` | Identifica qual conjunto de dados foi exportado ("contacts" ou "conversations"). |
| `ExportType` | `string` | Identifica o tipo de recurso exportado quando informado pelo servidor. |
| `FileFormat` | `string` | Formato do arquivo final gerado pela exportação ("csv" ou "zip"). |
| `FileURL` | `string` | Endereço web (URL) para baixar o arquivo gerado, quando presente. |
| `Downloadable` | `bool` | Indica se o arquivo gerado já está pronto para download. |
| `CanRetry` | `bool` | Indica se uma exportação com falha ou travada pode ser tentada novamente. |
| `CanRerun` | `bool` | Indica se o endpoint legado de reexecução está disponível para esta exportação. |
| `Stalled` | `bool` | Indica se o trabalho de exportação ficou parado sem avançar. |
| `ProcessedRecords` | `int` | Quantidade de registros já processados até o momento. |
| `TotalRecords` | `int` | Quantidade total de registros prevista para ser exportada. |
| `ErrorMessage` | `string` | Mensagem explicando o motivo da falha quando o processamento não foi concluído. |
| `InitiatedBy` | `*DataExportInitiatedBy` | Dados do usuário que solicitou a geração da exportação. |
| `ExportOptions` | `json.RawMessage` | Objeto JSON bruto com as opções e filtros aplicados na geração da exportação. |
| `StartedAt` | `Timestamp` | Data e hora em que o processamento da exportação começou. |
| `CompletedAt` | `Timestamp` | Data e hora em que o processamento da exportação foi concluído. |
| `ExpiresAt` | `Timestamp` | Data e hora em que o link e o arquivo de download deixam de ficar disponíveis. |
| `ArtifactsExpiredAt` | `Timestamp` | Data e hora em que os arquivos expirados da exportação foram removidos do servidor. |
| `CreatedAt` | `Timestamp` | Data e hora em que o pedido de exportação foi criado. |
| `UpdatedAt` | `Timestamp` | Data e hora da última atualização de progresso ou estado da exportação. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
job, _, err := client.DataExports.Retry(ctx, 1, 42)
if err != nil {
	return err
}
_ = job
```

