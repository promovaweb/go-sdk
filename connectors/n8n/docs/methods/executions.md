# Executions (n8n SDK para Go)

Listagem, consulta detalhada, reexecução, interrupção individual ou em lote, tags e exclusão do histórico de execuções.

### Executions.All

Percorre automaticamente todas as páginas do histórico de execuções compatíveis com os filtros.

**Quando usar:** Use para auditar falhas ou exportar histórico de execuções sem gerenciar cursores.

**Rota da API:** Iterador de paginação que chama repetidamente GET /executions até esgotar os cursores.

```go
func (s *ExecutionsService) All(ctx context.Context, opts ExecutionListOptions) iter.Seq2[Execution, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.IncludeData` | `*bool` | Não | Quando ligado, inclui os dados completos de cada nó (desligado por padrão no servidor). |
| `opts.IgnoreDataSizeLimit` | `*bool` | Não | Ignora o teto de tamanho do payload quando ligado. |
| `opts.RedactExecutionData` | `*bool` | Não | Controla redação dos dados devolvidos. |
| `opts.Status` | `ExecutionStatus` | Não | Filtra execuções pelo estado. |
| `opts.WorkflowID` | `string` | Não | Filtra execuções de um workflow específico. |
| `opts.ProjectID` | `string` | Não | Filtra execuções de um projeto específico. |
| `opts.StartedAfter` | `*time.Time` | Não | Traz execuções iniciadas após esta data e hora (RFC 3339). |
| `opts.StartedBefore` | `*time.Time` | Não | Traz execuções iniciadas antes desta data e hora (RFC 3339). |

**Retorno:** `iter.Seq2[Execution, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Execution por vez.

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
for ex, err := range client.Executions.All(ctx, n8n.ExecutionListOptions{Status: n8n.ExecutionStatusError}) {
	if err != nil {
		return err
	}
	fmt.Println(ex.ID, ex.WorkflowID)
}
```

### Executions.Delete

Exclui permanentemente uma execução do histórico. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para apagar execuções antigas ou com dados sensíveis do histórico.

**Rota da API:** `DELETE /executions/{executionID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) Delete(ctx context.Context, executionID string, opts ...CallOption) (*Execution, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Execution, *Response, error)`. Devolve o resumo da Execution excluída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexID` | Identificador único da execução (aceita string ou número). |
| `Finished` | `bool` | Indica se a execução já foi concluída. |
| `Mode` | `ExecutionMode` | Modo de gatilho que iniciou a execução. |
| `Status` | `ExecutionStatus` | Estado atual no ciclo de vida da execução. |
| `WorkflowID` | `string` | Identificador do workflow executado. |
| `WorkflowVersionID` | `string` | Versão do workflow que rodou. |
| `RetryOf` | `FlexID` | ID da execução original quando esta é uma reexecução. |
| `RetrySuccessID` | `FlexID` | ID da reexecução bem-sucedida, se houver. |
| `StoredAt` | `string` | Local onde os dados da execução estão gravados ("db", "fs", "s3" ou "az"). |
| `Data` | `*ExecutionData` | Dados dos nós e metadados de redação quando IncludeData é true. |
| `DataTooLargeToDisplay` | `bool` | Indica se o payload excedeu o limite de exibição. |
| `CustomData` | `json.RawMessage` | Metadados customizados em JSON anexados à execução. |
| `WorkflowData` | `json.RawMessage` | Snapshot JSON do workflow associado. |
| `Annotation` | `*ExecutionAnnotation` | Avaliação (voto e tags) anexada à execução. |
| `TracingContext` | `*ExecutionTracingContext` | Cabeçalhos W3C de rastreamento distribuído, se presentes. |
| `DeduplicationKey` | `string` | Chave de deduplicação usada na execução. |
| `BinaryDataSizeBytes` | `int64` | Tamanho em bytes dos dados binários armazenados. |
| `JSONSizeBytes` | `int64` | Tamanho em bytes dos dados JSON armazenados. |
| `UsedPrivateCredentials` | `bool` | Indica se credenciais privadas foram utilizadas. |
| `CreatedAt` | `*time.Time` | Data e hora de criação do registro. |
| `StartedAt` | `*time.Time` | Data e hora de início da execução. |
| `StoppedAt` | `*time.Time` | Data e hora de término da execução. |
| `WaitTill` | `*time.Time` | Data e hora até quando uma execução em Wait ficará pausada. |
| `DeletedAt` | `*time.Time` | Data e hora de exclusão lógica, se aplicável. |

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
ex, _, err := client.Executions.Delete(ctx, "exec_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ex.ID)
```

### Executions.Get

Consulta os detalhes de uma execução específica, podendo incluir os dados completos dos nós quando IncludeData é true.

**Quando usar:** Use para investigar o motivo de uma falha ou ler o payload produzido por um workflow.

**Rota da API:** `GET /executions/{executionID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) Get(ctx context.Context, executionID string, opts ExecutionGetOptions) (*Execution, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução consultada. |
| `opts.IncludeData` | `*bool` | Não | Quando ligado, inclui os dados completos de entrada e saída de cada nó. |
| `opts.IgnoreDataSizeLimit` | `*bool` | Não | Quando ligado, ignora o limite padrão de tamanho do payload. |
| `opts.RedactExecutionData` | `*bool` | Não | Controla se os dados da execução são devolvidos redigidos. |

**Retorno:** `(*Execution, *Response, error)`. Devolve a Execution encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexID` | Identificador único da execução (aceita string ou número). |
| `Finished` | `bool` | Indica se a execução já foi concluída. |
| `Mode` | `ExecutionMode` | Modo de gatilho que iniciou a execução. |
| `Status` | `ExecutionStatus` | Estado atual no ciclo de vida da execução. |
| `WorkflowID` | `string` | Identificador do workflow executado. |
| `WorkflowVersionID` | `string` | Versão do workflow que rodou. |
| `RetryOf` | `FlexID` | ID da execução original quando esta é uma reexecução. |
| `RetrySuccessID` | `FlexID` | ID da reexecução bem-sucedida, se houver. |
| `StoredAt` | `string` | Local onde os dados da execução estão gravados ("db", "fs", "s3" ou "az"). |
| `Data` | `*ExecutionData` | Dados dos nós e metadados de redação quando IncludeData é true. |
| `DataTooLargeToDisplay` | `bool` | Indica se o payload excedeu o limite de exibição. |
| `CustomData` | `json.RawMessage` | Metadados customizados em JSON anexados à execução. |
| `WorkflowData` | `json.RawMessage` | Snapshot JSON do workflow associado. |
| `Annotation` | `*ExecutionAnnotation` | Avaliação (voto e tags) anexada à execução. |
| `TracingContext` | `*ExecutionTracingContext` | Cabeçalhos W3C de rastreamento distribuído, se presentes. |
| `DeduplicationKey` | `string` | Chave de deduplicação usada na execução. |
| `BinaryDataSizeBytes` | `int64` | Tamanho em bytes dos dados binários armazenados. |
| `JSONSizeBytes` | `int64` | Tamanho em bytes dos dados JSON armazenados. |
| `UsedPrivateCredentials` | `bool` | Indica se credenciais privadas foram utilizadas. |
| `CreatedAt` | `*time.Time` | Data e hora de criação do registro. |
| `StartedAt` | `*time.Time` | Data e hora de início da execução. |
| `StoppedAt` | `*time.Time` | Data e hora de término da execução. |
| `WaitTill` | `*time.Time` | Data e hora até quando uma execução em Wait ficará pausada. |
| `DeletedAt` | `*time.Time` | Data e hora de exclusão lógica, se aplicável. |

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
inc := true
ex, _, err := client.Executions.Get(ctx, "exec_exemplo_001", n8n.ExecutionGetOptions{IncludeData: &inc})
if err != nil {
	return err
}
fmt.Println(ex.Status, ex.Finished)
```

### Executions.GetTags

Retorna todas as tags vinculadas a uma execução específica.

**Quando usar:** Use para verificar a classificação de uma execução no histórico.

**Rota da API:** `GET /executions/{executionID}/tags` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) GetTags(ctx context.Context, executionID string) ([]Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução. |

**Retorno:** `([]Tag, *Response, error)`. Devolve a lista de Tag da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |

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
tags, _, err := client.Executions.GetTags(ctx, "exec_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(tags))
```

### Executions.List

Lista uma página de execuções de workflows filtradas por status, workflow, projeto ou período.

**Quando usar:** Use em painéis operacionais paginados para acompanhar execuções recentes.

**Rota da API:** `GET /executions` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) List(ctx context.Context, opts ExecutionListOptions) (Page[Execution], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.IncludeData` | `*bool` | Não | Quando ligado, inclui os dados completos de cada nó (desligado por padrão no servidor). |
| `opts.IgnoreDataSizeLimit` | `*bool` | Não | Ignora o teto de tamanho do payload quando ligado. |
| `opts.RedactExecutionData` | `*bool` | Não | Controla redação dos dados devolvidos. |
| `opts.Status` | `ExecutionStatus` | Não | Filtra execuções pelo estado. |
| `opts.WorkflowID` | `string` | Não | Filtra execuções de um workflow específico. |
| `opts.ProjectID` | `string` | Não | Filtra execuções de um projeto específico. |
| `opts.StartedAfter` | `*time.Time` | Não | Traz execuções iniciadas após esta data e hora (RFC 3339). |
| `opts.StartedBefore` | `*time.Time` | Não | Traz execuções iniciadas antes desta data e hora (RFC 3339). |

**Retorno:** `(Page[Execution], *Response, error)`. Devolve Page[Execution] com as execuções e NextCursor.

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
page, _, err := client.Executions.List(ctx, n8n.ExecutionListOptions{WorkflowID: "wf_exemplo_001"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Executions.Retry

Reexecuta uma execução que falhou. Atenção: dispara novamente o workflow com possíveis efeitos externos; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após corrigir uma falha temporária ou atualizar o workflow com LoadWorkflow igual a true.

**Rota da API:** `POST /executions/{executionID}/retry` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) Retry(ctx context.Context, executionID string, in *ExecutionRetryRequest, opts ...CallOption) (*Execution, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução com falha. |
| `in.LoadWorkflow` | `*bool` | Não | Quando ligado, usa a definição atual do workflow em vez da versão salva na falha. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Execution, *Response, error)`. Devolve a nova Execution criada pela reexecução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexID` | Identificador único da execução (aceita string ou número). |
| `Finished` | `bool` | Indica se a execução já foi concluída. |
| `Mode` | `ExecutionMode` | Modo de gatilho que iniciou a execução. |
| `Status` | `ExecutionStatus` | Estado atual no ciclo de vida da execução. |
| `WorkflowID` | `string` | Identificador do workflow executado. |
| `WorkflowVersionID` | `string` | Versão do workflow que rodou. |
| `RetryOf` | `FlexID` | ID da execução original quando esta é uma reexecução. |
| `RetrySuccessID` | `FlexID` | ID da reexecução bem-sucedida, se houver. |
| `StoredAt` | `string` | Local onde os dados da execução estão gravados ("db", "fs", "s3" ou "az"). |
| `Data` | `*ExecutionData` | Dados dos nós e metadados de redação quando IncludeData é true. |
| `DataTooLargeToDisplay` | `bool` | Indica se o payload excedeu o limite de exibição. |
| `CustomData` | `json.RawMessage` | Metadados customizados em JSON anexados à execução. |
| `WorkflowData` | `json.RawMessage` | Snapshot JSON do workflow associado. |
| `Annotation` | `*ExecutionAnnotation` | Avaliação (voto e tags) anexada à execução. |
| `TracingContext` | `*ExecutionTracingContext` | Cabeçalhos W3C de rastreamento distribuído, se presentes. |
| `DeduplicationKey` | `string` | Chave de deduplicação usada na execução. |
| `BinaryDataSizeBytes` | `int64` | Tamanho em bytes dos dados binários armazenados. |
| `JSONSizeBytes` | `int64` | Tamanho em bytes dos dados JSON armazenados. |
| `UsedPrivateCredentials` | `bool` | Indica se credenciais privadas foram utilizadas. |
| `CreatedAt` | `*time.Time` | Data e hora de criação do registro. |
| `StartedAt` | `*time.Time` | Data e hora de início da execução. |
| `StoppedAt` | `*time.Time` | Data e hora de término da execução. |
| `WaitTill` | `*time.Time` | Data e hora até quando uma execução em Wait ficará pausada. |
| `DeletedAt` | `*time.Time` | Data e hora de exclusão lógica, se aplicável. |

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
loadLatest := true
ex, _, err := client.Executions.Retry(ctx, "exec_exemplo_001", &n8n.ExecutionRetryRequest{LoadWorkflow: &loadLatest})
if err != nil {
	return err
}
fmt.Println(ex.ID, ex.Status)
```

### Executions.Stop

Interrompe uma execução que está rodando ou aguardando. Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para abortar uma execução presa ou em loop.

**Rota da API:** `POST /executions/{executionID}/stop` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) Stop(ctx context.Context, executionID string, opts ...CallOption) (*Execution, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução a interromper. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Execution, *Response, error)`. Devolve a Execution atualizada após a interrupção.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexID` | Identificador único da execução (aceita string ou número). |
| `Finished` | `bool` | Indica se a execução já foi concluída. |
| `Mode` | `ExecutionMode` | Modo de gatilho que iniciou a execução. |
| `Status` | `ExecutionStatus` | Estado atual no ciclo de vida da execução. |
| `WorkflowID` | `string` | Identificador do workflow executado. |
| `WorkflowVersionID` | `string` | Versão do workflow que rodou. |
| `RetryOf` | `FlexID` | ID da execução original quando esta é uma reexecução. |
| `RetrySuccessID` | `FlexID` | ID da reexecução bem-sucedida, se houver. |
| `StoredAt` | `string` | Local onde os dados da execução estão gravados ("db", "fs", "s3" ou "az"). |
| `Data` | `*ExecutionData` | Dados dos nós e metadados de redação quando IncludeData é true. |
| `DataTooLargeToDisplay` | `bool` | Indica se o payload excedeu o limite de exibição. |
| `CustomData` | `json.RawMessage` | Metadados customizados em JSON anexados à execução. |
| `WorkflowData` | `json.RawMessage` | Snapshot JSON do workflow associado. |
| `Annotation` | `*ExecutionAnnotation` | Avaliação (voto e tags) anexada à execução. |
| `TracingContext` | `*ExecutionTracingContext` | Cabeçalhos W3C de rastreamento distribuído, se presentes. |
| `DeduplicationKey` | `string` | Chave de deduplicação usada na execução. |
| `BinaryDataSizeBytes` | `int64` | Tamanho em bytes dos dados binários armazenados. |
| `JSONSizeBytes` | `int64` | Tamanho em bytes dos dados JSON armazenados. |
| `UsedPrivateCredentials` | `bool` | Indica se credenciais privadas foram utilizadas. |
| `CreatedAt` | `*time.Time` | Data e hora de criação do registro. |
| `StartedAt` | `*time.Time` | Data e hora de início da execução. |
| `StoppedAt` | `*time.Time` | Data e hora de término da execução. |
| `WaitTill` | `*time.Time` | Data e hora até quando uma execução em Wait ficará pausada. |
| `DeletedAt` | `*time.Time` | Data e hora de exclusão lógica, se aplicável. |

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
ex, _, err := client.Executions.Stop(ctx, "exec_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ex.Status)
```

### Executions.StopMany

Interrompe em lote várias execuções rodando, na fila ou aguardando conforme os filtros. Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use em incidentes para frear rapidamente execuções acumuladas de um workflow.

**Rota da API:** `POST /executions/stop` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) StopMany(ctx context.Context, in ExecutionStopManyRequest, opts ...CallOption) (*ExecutionStopManyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Status` | `[]ExecutionStatus` | Sim | Lista de estados alvo ("queued", "running" ou "waiting"). |
| `in.WorkflowID` | `string` | Não | Restringe a interrupção a um workflow específico. |
| `in.StartedAfter` | `*time.Time` | Não | Restringe a execuções iniciadas após esta data e hora. |
| `in.StartedBefore` | `*time.Time` | Não | Restringe a execuções iniciadas antes desta data e hora. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*ExecutionStopManyResult, *Response, error)`. Devolve ExecutionStopManyResult com a quantidade de execuções interrompidas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Stopped` | `int` | Quantidade de execuções interrompidas. |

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
res, _, err := client.Executions.StopMany(ctx, n8n.ExecutionStopManyRequest{
	Status:     []n8n.ExecutionStatus{n8n.ExecutionStatusQueued, n8n.ExecutionStatusRunning},
	WorkflowID: "wf_exemplo_001",
})
if err != nil {
	return err
}
fmt.Println(res.Stopped)
```

### Executions.UpdateTags

Substitui a lista de tags vinculadas a uma execução.

**Quando usar:** Use para etiquetar execuções revisadas ou triadas pela equipe.

**Rota da API:** `PUT /executions/{executionID}/tags` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionsService) UpdateTags(ctx context.Context, executionID string, tags []TagRef, opts ...CallOption) ([]Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução. |
| `tags.ID` | `string` | Sim | Identificador único da tag. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `([]Tag, *Response, error)`. Devolve a lista atualizada de Tag da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |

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
tags, _, err := client.Executions.UpdateTags(ctx, "exec_exemplo_001", []n8n.TagRef{{ID: "tag_exemplo_001"}})
if err != nil {
	return err
}
fmt.Println(len(tags))
```

