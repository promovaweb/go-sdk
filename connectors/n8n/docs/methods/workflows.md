# Workflows (n8n SDK para Go)

Ciclo completo de workflows: criação, edição, publicação/despublicação, ativação legada v2, versões, tags, dependências, transferência e testes de avaliação.

### Workflows.Activate

Ativa um workflow usando a rota de compatibilidade da v2 (em instâncias modernas prefira Workflows.Publish). Atenção: liga gatilhos em produção; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use apenas em instâncias n8n v2 que ainda não possuem a rota /publish.

**Rota da API:** `POST /workflows/{workflowID}/activate` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Activate(ctx context.Context, workflowID string, in *WorkflowPublishRequest, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a ativar. |
| `in.VersionID` | `string` | Não | Versão específica opcional a publicar. |
| `in.Name` | `string` | Não | Nome opcional da versão publicada. |
| `in.Description` | `string` | Não | Descrição opcional da publicação. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow atualizado com Active verdadeiro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Activate(ctx, "wf_exemplo_001", nil)
if err != nil {
	return err
}
fmt.Println(wf.ID, wf.Active)
```

### Workflows.All

Percorre automaticamente todas as páginas de workflows compatíveis com os filtros informados.

**Quando usar:** Use para listar, auditar ou exportar todos os workflows sem controlar cursores.

**Rota da API:** Iterador de paginação que chama repetidamente GET /workflows até esgotar os cursores.

```go
func (s *WorkflowsService) All(ctx context.Context, opts WorkflowListOptions) iter.Seq2[Workflow, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Offset` | `int` | Não | Deslocamento numérico de paginação quando suportado. |
| `opts.Active` | `*bool` | Não | Filtra workflows ativos (true) ou inativos (false). |
| `opts.IsArchived` | `*bool` | Não | Filtra workflows arquivados (true) ou ativos (false). |
| `opts.Tags` | `string` | Não | Filtra por nomes de tags separados por vírgula. |
| `opts.Name` | `string` | Não | Filtra workflows pelo nome. |
| `opts.ProjectID` | `string` | Não | Filtra workflows pertencentes a um projeto. |
| `opts.ExcludePinnedData` | `*bool` | Não | Omite pinData dos workflows devolvidos quando ligado. |
| `opts.IncludeParentFolder` | `*bool` | Não | Inclui metadados de parentFolder quando ligado. |
| `opts.SortBy` | `string` | Não | Campo de ordenação (por exemplo, "name" ou "updatedAt"). |
| `opts.SortOrder` | `string` | Não | Sentido da ordenação ("asc" ou "desc"). |

**Retorno:** `iter.Seq2[Workflow, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Workflow por vez.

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
active := true
for wf, err := range client.Workflows.All(ctx, n8n.WorkflowListOptions{Active: &active}) {
	if err != nil {
		return err
	}
	fmt.Println(wf.ID, wf.Name)
}
```

### Workflows.Archive

Arquiva um workflow retirando-o da lista ativa sem excluir seu histórico.

**Quando usar:** Use para guardar workflows antigos sem removê-los definitivamente.

**Rota da API:** `POST /workflows/{workflowID}/archive` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Archive(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a arquivar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow atualizado com IsArchived verdadeiro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Archive(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(wf.ID, wf.IsArchived)
```

### Workflows.CancelTestRun

Cancela uma rodada de avaliação (test run) de workflow em andamento.

**Quando usar:** Use para interromper um teste de avaliação demorado ou disparado por engano.

**Rota da API:** `POST /workflows/{workflowID}/test-runs/{runID}/cancel` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) CancelTestRun(ctx context.Context, workflowID, runID string, opts ...CallOption) (*WorkflowTestRun, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `runID` | `string` | Sim | Identificador da rodada de teste em execução. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*WorkflowTestRun, *Response, error)`. Devolve o WorkflowTestRun atualizado com status cancelado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da rodada de teste. |
| `Status` | `string` | Estado da rodada ("new", "running", "completed", "error" ou "cancelled"). |
| `FinalResult` | `string` | Resultado final ("success", "error", "warning" ou vazio). |
| `TestCaseCount` | `int` | Quantidade total de casos de teste na rodada. |
| `Metrics` | `json.RawMessage` | Métricas JSON agregadas da avaliação. |
| `ErrorCode` | `string` | Código de erro em caso de falha. |
| `ErrorDetails` | `json.RawMessage` | Detalhes JSON estruturados do erro. |
| `RunAt` | `*time.Time` | Data e hora de início da rodada. |
| `CompletedAt` | `*time.Time` | Data e hora de conclusão da rodada. |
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
run, _, err := client.Workflows.CancelTestRun(ctx, "wf_exemplo_001", "run_exemplo_001")
if err != nil {
	return err
}
fmt.Println(run.Status)
```

### Workflows.Create

Cria um novo workflow omitindo campos somente leitura na raiz e preservando extensões em nós e configurações.

**Quando usar:** Use para provisionar novos fluxos de automação a partir de templates em Go.

**Rota da API:** `POST /workflows` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Create(ctx context.Context, in Workflow, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único do workflow. |
| `in.Name` | `string` | Sim | Nome de exibição do workflow. |
| `in.Description` | `string` | Não | Descrição opcional do workflow. |
| `in.Active` | `bool` | Não | Indica se o workflow está ativo/publicado. |
| `in.IsArchived` | `bool` | Não | Indica se o workflow está arquivado. |
| `in.Nodes.ID` | `string` | Não | Identificador único do nó no workflow. |
| `in.Nodes.Name` | `string` | Não | Nome de exibição do nó no editor. |
| `in.Nodes.Type` | `string` | Não | Tipo técnico do nó (por exemplo, "n8n-nodes-base.webhook"). |
| `in.Nodes.TypeVersion` | `float64` | Não | Versão do tipo do nó. |
| `in.Nodes.Position` | `[]float64` | Não | Coordenadas [x, y] do nó no canvas. |
| `in.Nodes.Parameters` | `json.RawMessage` | Não | Parâmetros JSON específicos do nó. |
| `in.Nodes.Credentials` | `json.RawMessage` | Não | Referências JSON de credenciais usadas pelo nó. |
| `in.Nodes.Disabled` | `bool` | Não | Indica se o nó está desativado. |
| `in.Nodes.Notes` | `string` | Não | Anotações de documentação do nó. |
| `in.Nodes.NotesInFlow` | `bool` | Não | Exibe as anotações diretamente no canvas quando ligado. |
| `in.Nodes.ExecuteOnce` | `bool` | Não | Executa o nó apenas uma vez para todos os itens de entrada. |
| `in.Nodes.AlwaysOutputData` | `bool` | Não | Emite um item vazio mesmo quando o nó não produz dados. |
| `in.Nodes.ContinueOnFail` | `bool` | Não | Continua o fluxo mesmo se o nó falhar. |
| `in.Nodes.OnError` | `string` | Não | Estratégia de tratamento de erro configurada no nó. |
| `in.Nodes.RetryOnFail` | `bool` | Não | Repete a execução do nó automaticamente em caso de falha. |
| `in.Nodes.MaxTries` | `int` | Não | Número máximo de tentativas do nó. |
| `in.Nodes.WaitBetweenTries` | `int` | Não | Espera em milissegundos entre tentativas do nó. |
| `in.Nodes.WebhookID` | `string` | Não | Identificador de webhook em nós gatilho. |
| `in.Nodes.ExtendsCredential` | `string` | Não | Tipo de credencial base estendido em HTTP Auth customizada. |
| `in.Nodes.CustomTelemetryTags.Tag` | `[]string` | Não | Lista de valores de tag do nó. |
| `in.Nodes.CreatedAt` | `*time.Time` | Não | Data e hora de criação do nó, quando presente. |
| `in.Nodes.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração do nó, quando presente. |
| `in.Connections` | `json.RawMessage` | Sim | Grafo JSON de conexões entre os nós. |
| `in.Settings.AvailableInMCP` | `*bool` | Não | Expõe o workflow como ferramenta MCP quando ligado. |
| `in.Settings.BinaryMode` | `string` | Não | Modo de armazenamento binário ("separate" ou "combined"). |
| `in.Settings.CallerIds` | `string` | Não | IDs de workflows autorizados a chamar este, separados por vírgula. |
| `in.Settings.CallerPolicy` | `string` | Não | Política de quem pode chamar este workflow ("any", "none", "workflowsFromAList" ou "workflowsFromSameOwner"). |
| `in.Settings.CredentialResolverID` | `string` | Não | Identificador de resolvedor customizado de credenciais. |
| `in.Settings.CustomTelemetryTags.Key` | `string` | Sim | Nome da chave da tag de telemetria. |
| `in.Settings.CustomTelemetryTags.Value` | `string` | Sim | Valor associado à chave. |
| `in.Settings.EngineType` | `string` | Não | Tipo de motor de execução do workflow, se definido. |
| `in.Settings.ErrorWorkflow` | `string` | Não | ID do workflow acionado automaticamente em caso de falha. |
| `in.Settings.ExecutionOrder` | `string` | Não | Ordem de execução dos ramos (por exemplo, "v1"). |
| `in.Settings.ExecutionTimeout` | `*int` | Não | Tempo limite máximo de execução em segundos. |
| `in.Settings.RedactCallerExecutions` | `*bool` | Não | Redige dados de execução para workflows chamadores. |
| `in.Settings.RedactionPolicy` | `string` | Não | Política de redação ("none", "non-manual", "manual-only" ou "all"). |
| `in.Settings.SaveDataErrorExecution` | `string` | Não | Gravação de execuções com erro ("DEFAULT", "all" ou "none"). |
| `in.Settings.SaveDataSuccessExecution` | `string` | Não | Gravação de execuções bem-sucedidas ("DEFAULT", "all" ou "none"). |
| `in.Settings.SaveExecutionProgress.Bool` | `bool` | Não | Valor booleano quando IsDefault é falso e Set é verdadeiro. |
| `in.Settings.SaveExecutionProgress.Default` | `string` | Não | String literal (como "DEFAULT") quando IsDefault é verdadeiro. |
| `in.Settings.SaveExecutionProgress.IsDefault` | `bool` | Não | Indica que o valor é uma string em vez de booleano. |
| `in.Settings.SaveExecutionProgress.Set` | `bool` | Não | Indica que um valor não nulo foi informado. |
| `in.Settings.SaveManualExecutions.Bool` | `bool` | Não | Valor booleano quando IsDefault é falso e Set é verdadeiro. |
| `in.Settings.SaveManualExecutions.Default` | `string` | Não | String literal (como "DEFAULT") quando IsDefault é verdadeiro. |
| `in.Settings.SaveManualExecutions.IsDefault` | `bool` | Não | Indica que o valor é uma string em vez de booleano. |
| `in.Settings.SaveManualExecutions.Set` | `bool` | Não | Indica que um valor não nulo foi informado. |
| `in.Settings.TimeSavedMode` | `string` | Não | Modo de cálculo de tempo economizado ("fixed" ou "dynamic"). |
| `in.Settings.TimeSavedPerExecution` | `*float64` | Não | Minutos estimados economizados por execução. |
| `in.Settings.Timezone` | `string` | Não | Fuso horário IANA usado por gatilhos agendados. |
| `in.StaticData` | `json.RawMessage` | Não | Dados estáticos persistidos entre execuções. |
| `in.PinData` | `json.RawMessage` | Não | Dados de teste fixados nos nós. |
| `in.Meta.InstanceID` | `string` | Não | Identificador da instância n8n. |
| `in.Meta.OnboardingID` | `string` | Não | Identificador de fluxo de onboarding, se houver. |
| `in.Meta.TemplateCredsSetupCompleted` | `bool` | Não | Indica se a configuração inicial de credenciais do template terminou. |
| `in.Meta.TemplateID` | `string` | Não | ID do template que originou o workflow. |
| `in.NodeGroups.ID` | `string` | Sim | Identificador único do grupo de nós. |
| `in.NodeGroups.Name` | `string` | Sim | Nome exibido no grupo. |
| `in.NodeGroups.Description` | `string` | Não | Descrição opcional do grupo. |
| `in.NodeGroups.NodeIDs` | `[]string` | Sim | IDs dos nós contidos neste grupo. |
| `in.Tags.ID` | `string` | Não | Identificador único da tag. |
| `in.Tags.Name` | `string` | Sim | Nome de exibição da tag. |
| `in.Tags.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Tags.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Shared.Role` | `string` | Sim | Papel concedido ao projeto sobre o workflow. |
| `in.Shared.WorkflowID` | `string` | Sim | Identificador do workflow. |
| `in.Shared.ProjectID` | `string` | Sim | Identificador do projeto. |
| `in.Shared.Project.ID` | `string` | Sim | Identificador do projeto. |
| `in.Shared.Project.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Shared.Project.Type` | `string` | Sim | Tipo ("personal" ou "team"). |
| `in.Shared.Project.Description` | `string` | Não | Descrição opcional. |
| `in.Shared.Project.CreatorID` | `string` | Não | Identificador do criador. |
| `in.Shared.Project.Icon.Type` | `string` | Não | Tipo ("emoji" ou "icon"). |
| `in.Shared.Project.Icon.Value` | `string` | Não | Emoji ou nome do ícone. |
| `in.Shared.Project.CustomTelemetryTags` | `json.RawMessage` | Não | Tags JSON de telemetria. |
| `in.Shared.Project.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Shared.Project.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Shared.CreatedAt` | `*time.Time` | Não | Data e hora do compartilhamento. |
| `in.Shared.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.ParentFolder.ID` | `string` | Sim | Identificador da pasta pai. |
| `in.ParentFolderID` | `string` | Não | Pasta pai ao criar um workflow. |
| `in.ProjectID` | `string` | Não | Projeto destino ao criar um workflow. |
| `in.ActiveVersion.VersionID` | `string` | Sim | Identificador único da versão. |
| `in.ActiveVersion.WorkflowID` | `string` | Sim | Identificador do workflow dono. |
| `in.ActiveVersion.Name` | `string` | Não | Nome opcional da versão. |
| `in.ActiveVersion.Description` | `string` | Não | Descrição opcional da versão. |
| `in.ActiveVersion.Authors` | `string` | Não | Resumo dos autores desta versão. |
| `in.ActiveVersion.Autosaved` | `bool` | Não | Indica se a versão foi gravada por salvamento automático. |
| `in.ActiveVersion.Nodes.ID` | `string` | Não | Identificador único do nó no workflow. |
| `in.ActiveVersion.Nodes.Name` | `string` | Não | Nome de exibição do nó no editor. |
| `in.ActiveVersion.Nodes.Type` | `string` | Não | Tipo técnico do nó (por exemplo, "n8n-nodes-base.webhook"). |
| `in.ActiveVersion.Nodes.TypeVersion` | `float64` | Não | Versão do tipo do nó. |
| `in.ActiveVersion.Nodes.Position` | `[]float64` | Não | Coordenadas [x, y] do nó no canvas. |
| `in.ActiveVersion.Nodes.Parameters` | `json.RawMessage` | Não | Parâmetros JSON específicos do nó. |
| `in.ActiveVersion.Nodes.Credentials` | `json.RawMessage` | Não | Referências JSON de credenciais usadas pelo nó. |
| `in.ActiveVersion.Nodes.Disabled` | `bool` | Não | Indica se o nó está desativado. |
| `in.ActiveVersion.Nodes.Notes` | `string` | Não | Anotações de documentação do nó. |
| `in.ActiveVersion.Nodes.NotesInFlow` | `bool` | Não | Exibe as anotações diretamente no canvas quando ligado. |
| `in.ActiveVersion.Nodes.ExecuteOnce` | `bool` | Não | Executa o nó apenas uma vez para todos os itens de entrada. |
| `in.ActiveVersion.Nodes.AlwaysOutputData` | `bool` | Não | Emite um item vazio mesmo quando o nó não produz dados. |
| `in.ActiveVersion.Nodes.ContinueOnFail` | `bool` | Não | Continua o fluxo mesmo se o nó falhar. |
| `in.ActiveVersion.Nodes.OnError` | `string` | Não | Estratégia de tratamento de erro configurada no nó. |
| `in.ActiveVersion.Nodes.RetryOnFail` | `bool` | Não | Repete a execução do nó automaticamente em caso de falha. |
| `in.ActiveVersion.Nodes.MaxTries` | `int` | Não | Número máximo de tentativas do nó. |
| `in.ActiveVersion.Nodes.WaitBetweenTries` | `int` | Não | Espera em milissegundos entre tentativas do nó. |
| `in.ActiveVersion.Nodes.WebhookID` | `string` | Não | Identificador de webhook em nós gatilho. |
| `in.ActiveVersion.Nodes.ExtendsCredential` | `string` | Não | Tipo de credencial base estendido em HTTP Auth customizada. |
| `in.ActiveVersion.Nodes.CustomTelemetryTags.Tag` | `[]string` | Não | Lista de valores de tag do nó. |
| `in.ActiveVersion.Nodes.CreatedAt` | `*time.Time` | Não | Data e hora de criação do nó, quando presente. |
| `in.ActiveVersion.Nodes.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração do nó, quando presente. |
| `in.ActiveVersion.Connections` | `json.RawMessage` | Não | Conexões JSON presentes nesta versão. |
| `in.ActiveVersion.NodeGroups.ID` | `string` | Sim | Identificador único do grupo de nós. |
| `in.ActiveVersion.NodeGroups.Name` | `string` | Sim | Nome exibido no grupo. |
| `in.ActiveVersion.NodeGroups.Description` | `string` | Não | Descrição opcional do grupo. |
| `in.ActiveVersion.NodeGroups.NodeIDs` | `[]string` | Sim | IDs dos nós contidos neste grupo. |
| `in.ActiveVersion.WorkflowPublishHistory.ID` | `FlexID` | Sim | Identificador do evento de histórico. |
| `in.ActiveVersion.WorkflowPublishHistory.WorkflowID` | `string` | Sim | Identificador do workflow. |
| `in.ActiveVersion.WorkflowPublishHistory.VersionID` | `string` | Não | Versão associada ao evento. |
| `in.ActiveVersion.WorkflowPublishHistory.Event` | `string` | Sim | Tipo de evento ("activated" ou "deactivated"). |
| `in.ActiveVersion.WorkflowPublishHistory.UserID` | `string` | Não | Usuário que disparou o evento, se conhecido. |
| `in.ActiveVersion.WorkflowPublishHistory.CreatedAt` | `*time.Time` | Não | Data e hora do evento. |
| `in.ActiveVersion.CreatedAt` | `*time.Time` | Não | Data e hora de criação da versão. |
| `in.ActiveVersion.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração da versão. |
| `in.ActiveVersionID` | `string` | Não | Identificador da versão publicada atual. |
| `in.VersionID` | `string` | Não | Identificador da versão atual do workflow. |
| `in.VersionCounter` | `int` | Não | Contador incremental de revisões salvas. |
| `in.TriggerCount` | `int` | Não | Quantidade de nós gatilho ativos no workflow. |
| `in.SourceWorkflowID` | `string` | Não | ID do workflow original quando clonado ou promovido. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow criado com ID e versão inicial.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Create(ctx, n8n.Workflow{
	Name:        "Sincronização de Pedidos",
	Nodes:       []n8n.WorkflowNode{},
	Connections: json.RawMessage(`{}`),
})
if err != nil {
	return err
}
fmt.Println(wf.ID)
```

### Workflows.CreateTestRun

Inicia uma nova rodada de testes de avaliação (Evaluation) para um workflow. Atenção: executa o workflow; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use em esteiras de CI ou validação após editar um workflow de IA ou automação.

**Rota da API:** `POST /workflows/{workflowID}/test-runs` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) CreateTestRun(ctx context.Context, workflowID string, opts ...CallOption) (*WorkflowTestRun, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow avaliado. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*WorkflowTestRun, *Response, error)`. Devolve o WorkflowTestRun iniciado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da rodada de teste. |
| `Status` | `string` | Estado da rodada ("new", "running", "completed", "error" ou "cancelled"). |
| `FinalResult` | `string` | Resultado final ("success", "error", "warning" ou vazio). |
| `TestCaseCount` | `int` | Quantidade total de casos de teste na rodada. |
| `Metrics` | `json.RawMessage` | Métricas JSON agregadas da avaliação. |
| `ErrorCode` | `string` | Código de erro em caso de falha. |
| `ErrorDetails` | `json.RawMessage` | Detalhes JSON estruturados do erro. |
| `RunAt` | `*time.Time` | Data e hora de início da rodada. |
| `CompletedAt` | `*time.Time` | Data e hora de conclusão da rodada. |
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
run, _, err := client.Workflows.CreateTestRun(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(run.ID, run.Status)
```

### Workflows.Deactivate

Desativa um workflow pela rota de compatibilidade v2 (em instâncias modernas prefira Workflows.Unpublish).

**Quando usar:** Use apenas em instâncias n8n v2 que ainda não possuem a rota /unpublish.

**Rota da API:** `POST /workflows/{workflowID}/deactivate` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Deactivate(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a desativar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow atualizado com Active falso.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Deactivate(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(wf.Active)
```

### Workflows.Delete

Exclui permanentemente um workflow. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após conferir Workflows.Dependencies para remover um workflow descontinuado.

**Rota da API:** `DELETE /workflows/{workflowID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Delete(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o resumo do Workflow excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Delete(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(wf.ID)
```

### Workflows.Dependencies

Lista uma página de credenciais, tabelas, agentes ou sub-workflows que se relacionam com o workflow.

**Quando usar:** Use antes de apagar, exportar ou transferir um workflow para checar dependências.

**Rota da API:** `GET /workflows/{workflowID}/dependencies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Dependencies(ctx context.Context, workflowID string, opts ListOptions) (*DependencyList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow consultado. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(*DependencyList, *Response, error)`. Devolve DependencyList com os recursos dependentes.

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
deps, _, err := client.Workflows.Dependencies(ctx, "wf_exemplo_001", n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(deps.Data))
```

### Workflows.Get

Busca a definição completa (nós, conexões, configurações e tags) de um workflow pelo ID.

**Quando usar:** Use antes de Workflows.Update para ler o workflow atual e evitar sobrescrever nós.

**Rota da API:** `GET /workflows/{workflowID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Get(ctx context.Context, workflowID string, excludePinnedData *bool) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `excludePinnedData` | `*bool` | Não | Quando ligado, omite dados fixados de teste (pinData) para reduzir o tamanho da resposta. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow completo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
noPin := true
wf, _, err := client.Workflows.Get(ctx, "wf_exemplo_001", &noPin)
if err != nil {
	return err
}
fmt.Println(wf.Name, len(wf.Nodes))
```

### Workflows.GetDeprecatedVersion

Busca uma versão específica de workflow pela rota legada /workflows/{workflowId}/{workflowVersionId}. Prefira Workflows.GetVersion.

**Quando usar:** Use apenas em instâncias antigas que ainda não suportam a rota canônica /versions/{workflowVersionId}.

**Rota da API:** `GET /workflows/{workflowID}/{versionID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) GetDeprecatedVersion(ctx context.Context, workflowID, versionID string) (*WorkflowVersion, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `versionID` | `string` | Sim | Identificador da versão consultada. |

**Retorno:** `(*WorkflowVersion, *Response, error)`. Devolve o WorkflowVersion encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `VersionID` | `string` | Identificador único da versão. |
| `WorkflowID` | `string` | Identificador do workflow dono. |
| `Name` | `string` | Nome opcional da versão. |
| `Description` | `string` | Descrição opcional da versão. |
| `Authors` | `string` | Resumo dos autores desta versão. |
| `Autosaved` | `bool` | Indica se a versão foi gravada por salvamento automático. |
| `Nodes` | `[]WorkflowNode` | Nós presentes nesta versão. |
| `Connections` | `json.RawMessage` | Conexões JSON presentes nesta versão. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Grupos visuais presentes nesta versão. |
| `WorkflowPublishHistory` | `[]WorkflowPublishHistoryEntry` | Histórico de ativações e desativações desta versão. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da versão. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da versão. |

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
ver, _, err := client.Workflows.GetDeprecatedVersion(ctx, "wf_exemplo_001", "ver_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ver.VersionID)
```

### Workflows.GetTags

Lista todas as tags atualmente vinculadas a um workflow.

**Quando usar:** Use para consultar a classificação de um workflow específico.

**Rota da API:** `GET /workflows/{workflowID}/tags` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) GetTags(ctx context.Context, workflowID string) ([]Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |

**Retorno:** `([]Tag, *Response, error)`. Devolve a lista de Tag do workflow.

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
tags, _, err := client.Workflows.GetTags(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(tags))
```

### Workflows.GetTestRun

Consulta o status, resultado final e métricas agregadas de uma rodada de avaliação do workflow.

**Quando usar:** Use para aguardar a conclusão e ler o resultado de uma rodada iniciada por Workflows.CreateTestRun.

**Rota da API:** `GET /workflows/{workflowID}/test-runs/{runID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) GetTestRun(ctx context.Context, workflowID, runID string) (*WorkflowTestRun, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `runID` | `string` | Sim | Identificador da rodada de teste. |

**Retorno:** `(*WorkflowTestRun, *Response, error)`. Devolve o WorkflowTestRun com status e métricas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da rodada de teste. |
| `Status` | `string` | Estado da rodada ("new", "running", "completed", "error" ou "cancelled"). |
| `FinalResult` | `string` | Resultado final ("success", "error", "warning" ou vazio). |
| `TestCaseCount` | `int` | Quantidade total de casos de teste na rodada. |
| `Metrics` | `json.RawMessage` | Métricas JSON agregadas da avaliação. |
| `ErrorCode` | `string` | Código de erro em caso de falha. |
| `ErrorDetails` | `json.RawMessage` | Detalhes JSON estruturados do erro. |
| `RunAt` | `*time.Time` | Data e hora de início da rodada. |
| `CompletedAt` | `*time.Time` | Data e hora de conclusão da rodada. |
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
run, _, err := client.Workflows.GetTestRun(ctx, "wf_exemplo_001", "run_exemplo_001")
if err != nil {
	return err
}
fmt.Println(run.Status, run.FinalResult)
```

### Workflows.GetVersion

Busca o snapshot completo (nós, conexões e histórico de publicação) de uma versão salva pela rota canônica.

**Quando usar:** Use para inspecionar ou restaurar uma versão anterior do workflow.

**Rota da API:** `GET /workflows/{workflowID}/versions/{versionID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) GetVersion(ctx context.Context, workflowID, versionID string) (*WorkflowVersion, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `versionID` | `string` | Sim | Identificador da versão consultada. |

**Retorno:** `(*WorkflowVersion, *Response, error)`. Devolve o WorkflowVersion completo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `VersionID` | `string` | Identificador único da versão. |
| `WorkflowID` | `string` | Identificador do workflow dono. |
| `Name` | `string` | Nome opcional da versão. |
| `Description` | `string` | Descrição opcional da versão. |
| `Authors` | `string` | Resumo dos autores desta versão. |
| `Autosaved` | `bool` | Indica se a versão foi gravada por salvamento automático. |
| `Nodes` | `[]WorkflowNode` | Nós presentes nesta versão. |
| `Connections` | `json.RawMessage` | Conexões JSON presentes nesta versão. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Grupos visuais presentes nesta versão. |
| `WorkflowPublishHistory` | `[]WorkflowPublishHistoryEntry` | Histórico de ativações e desativações desta versão. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da versão. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da versão. |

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
ver, _, err := client.Workflows.GetVersion(ctx, "wf_exemplo_001", "ver_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ver.Name, len(ver.Nodes))
```

### Workflows.History

Lista uma página do histórico de versões salvas de um workflow.

**Quando usar:** Use para auditar alterações recentes ou escolher uma versão anterior para publicar.

**Rota da API:** `GET /workflows/{workflowID}/history` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) History(ctx context.Context, workflowID string, opts ListOptions) (Page[WorkflowVersion], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[WorkflowVersion], *Response, error)`. Devolve Page[WorkflowVersion] com as versões e NextCursor.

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
page, _, err := client.Workflows.History(ctx, "wf_exemplo_001", n8n.ListOptions{Limit: 10})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Workflows.List

Lista uma página de workflows com filtros por estado ativo, arquivado, tags, nome ou projeto.

**Quando usar:** Use em painéis paginados ou para localizar um workflow pelo nome.

**Rota da API:** `GET /workflows` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) List(ctx context.Context, opts WorkflowListOptions) (Page[Workflow], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Offset` | `int` | Não | Deslocamento numérico de paginação quando suportado. |
| `opts.Active` | `*bool` | Não | Filtra workflows ativos (true) ou inativos (false). |
| `opts.IsArchived` | `*bool` | Não | Filtra workflows arquivados (true) ou ativos (false). |
| `opts.Tags` | `string` | Não | Filtra por nomes de tags separados por vírgula. |
| `opts.Name` | `string` | Não | Filtra workflows pelo nome. |
| `opts.ProjectID` | `string` | Não | Filtra workflows pertencentes a um projeto. |
| `opts.ExcludePinnedData` | `*bool` | Não | Omite pinData dos workflows devolvidos quando ligado. |
| `opts.IncludeParentFolder` | `*bool` | Não | Inclui metadados de parentFolder quando ligado. |
| `opts.SortBy` | `string` | Não | Campo de ordenação (por exemplo, "name" ou "updatedAt"). |
| `opts.SortOrder` | `string` | Não | Sentido da ordenação ("asc" ou "desc"). |

**Retorno:** `(Page[Workflow], *Response, error)`. Devolve Page[Workflow] com os workflows e NextCursor.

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
page, _, err := client.Workflows.List(ctx, n8n.WorkflowListOptions{Name: "Pedidos", ListOptions: n8n.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Workflows.ListTestCases

Lista uma página dos casos de teste individuais executados em uma rodada de avaliação.

**Quando usar:** Use para identificar exatamente quais casos falharam em um WorkflowTestRun.

**Rota da API:** `GET /workflows/{workflowID}/test-runs/{runID}/test-cases` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) ListTestCases(ctx context.Context, workflowID, runID string, opts ListOptions) (Page[WorkflowTestCase], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `runID` | `string` | Sim | Identificador da rodada de teste. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[WorkflowTestCase], *Response, error)`. Devolve Page[WorkflowTestCase] com os resultados por caso.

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
page, _, err := client.Workflows.ListTestCases(ctx, "wf_exemplo_001", "run_exemplo_001", n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Workflows.ListTestRuns

Lista uma página das rodadas de avaliação já executadas para um workflow.

**Quando usar:** Use para acompanhar o histórico de regressões e qualidade do workflow.

**Rota da API:** `GET /workflows/{workflowID}/test-runs` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) ListTestRuns(ctx context.Context, workflowID string, opts WorkflowTestRunsListOptions) (Page[WorkflowTestRun], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Status` | `string` | Não | Filtra rodadas por estado ("new", "running", "completed", "error" ou "cancelled"). |

**Retorno:** `(Page[WorkflowTestRun], *Response, error)`. Devolve Page[WorkflowTestRun] com as rodadas e NextCursor.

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
page, _, err := client.Workflows.ListTestRuns(ctx, "wf_exemplo_001", n8n.WorkflowTestRunsListOptions{Status: "completed"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Workflows.PublicationStatus

Consulta o estado detalhado de publicação e ativação de cada nó gatilho do workflow (v3+).

**Quando usar:** Use logo após Workflows.Publish para confirmar que todos os gatilhos ficaram ativos sem falha.

**Rota da API:** `GET /workflows/{workflowID}/publication-status` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) PublicationStatus(ctx context.Context, workflowID string) (*WorkflowPublicationStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |

**Retorno:** `(*WorkflowPublicationStatus, *Response, error)`. Devolve WorkflowPublicationStatus com status geral e estado individual dos gatilhos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado geral ("in_progress", "published", "partial", "failed" ou "not_published"). |
| `VersionID` | `string` | Versão consultada, se houver. |
| `LiveVersionID` | `string` | Versão atualmente em produção, se houver. |
| `PendingVersionID` | `string` | Versão aguardando publicação, se houver. |
| `ErrorMessage` | `string` | Detalhe do erro quando Status é "failed". |
| `Triggers` | `[]WorkflowTriggerStatus` | Estado individual de ativação de cada nó gatilho. |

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
st, _, err := client.Workflows.PublicationStatus(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(st.Status, len(st.Triggers))
```

### Workflows.Publish

Publica um workflow e ativa seus gatilhos (padrão no n8n v2.x e v3.x). Atenção: coloca automações em produção; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para colocar uma versão de workflow no ar em produção.

**Rota da API:** `POST /workflows/{workflowID}/publish` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Publish(ctx context.Context, workflowID string, in *WorkflowPublishRequest, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a publicar. |
| `in.VersionID` | `string` | Não | Versão específica opcional a publicar. |
| `in.Name` | `string` | Não | Nome opcional da versão publicada. |
| `in.Description` | `string` | Não | Descrição opcional da publicação. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow publicado com ActiveVersionID atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Publish(ctx, "wf_exemplo_001", &n8n.WorkflowPublishRequest{
	Name: "Release v1.0",
})
if err != nil {
	return err
}
fmt.Println(wf.ActiveVersionID)
```

### Workflows.Transfer

Transfere um workflow para outro projeto (exige licença Enterprise).

**Quando usar:** Use ao mover um workflow de espaço pessoal para um projeto de equipe.

**Rota da API:** `PUT /workflows/{workflowID}/transfer` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Transfer(ctx context.Context, workflowID string, in TransferRequest, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a transferir. |
| `in.DestinationProjectID` | `string` | Sim | Identificador do projeto que receberá o recurso. |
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
if _, err := client.Workflows.Transfer(ctx, "wf_exemplo_001", n8n.TransferRequest{
	DestinationProjectID: "proj_exemplo_002",
}); err != nil {
	return err
}
```

### Workflows.Unarchive

Restaura um workflow arquivado de volta para a lista ativa.

**Quando usar:** Use quando quiser voltar a trabalhar ou republicar um workflow arquivado.

**Rota da API:** `POST /workflows/{workflowID}/unarchive` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Unarchive(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a desarquivar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow atualizado com IsArchived falso.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Unarchive(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(wf.IsArchived)
```

### Workflows.Unpublish

Despublica um workflow e desativa seus gatilhos (padrão no n8n v2.x e v3.x).

**Quando usar:** Use para pausar imediatamente um workflow em produção sem excluí-lo.

**Rota da API:** `POST /workflows/{workflowID}/unpublish` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Unpublish(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a despublicar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow atualizado sem gatilhos ativos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Unpublish(ctx, "wf_exemplo_001")
if err != nil {
	return err
}
fmt.Println(wf.Active)
```

### Workflows.Update

Substitui a definição de um workflow existente preservando campos desconhecidos em nós e configurações para fluxo Get-modify-Update seguro.

**Quando usar:** Use após Workflows.Get para salvar alterações; passe WithPublishIfActive(false) para salvar rascunho sem republicar.

**Rota da API:** `PUT /workflows/{workflowID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) Update(ctx context.Context, workflowID string, in Workflow, opts ...CallOption) (*Workflow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow a atualizar. |
| `in.ID` | `string` | Não | Identificador único do workflow. |
| `in.Name` | `string` | Sim | Nome de exibição do workflow. |
| `in.Description` | `string` | Não | Descrição opcional do workflow. |
| `in.Active` | `bool` | Não | Indica se o workflow está ativo/publicado. |
| `in.IsArchived` | `bool` | Não | Indica se o workflow está arquivado. |
| `in.Nodes.ID` | `string` | Não | Identificador único do nó no workflow. |
| `in.Nodes.Name` | `string` | Não | Nome de exibição do nó no editor. |
| `in.Nodes.Type` | `string` | Não | Tipo técnico do nó (por exemplo, "n8n-nodes-base.webhook"). |
| `in.Nodes.TypeVersion` | `float64` | Não | Versão do tipo do nó. |
| `in.Nodes.Position` | `[]float64` | Não | Coordenadas [x, y] do nó no canvas. |
| `in.Nodes.Parameters` | `json.RawMessage` | Não | Parâmetros JSON específicos do nó. |
| `in.Nodes.Credentials` | `json.RawMessage` | Não | Referências JSON de credenciais usadas pelo nó. |
| `in.Nodes.Disabled` | `bool` | Não | Indica se o nó está desativado. |
| `in.Nodes.Notes` | `string` | Não | Anotações de documentação do nó. |
| `in.Nodes.NotesInFlow` | `bool` | Não | Exibe as anotações diretamente no canvas quando ligado. |
| `in.Nodes.ExecuteOnce` | `bool` | Não | Executa o nó apenas uma vez para todos os itens de entrada. |
| `in.Nodes.AlwaysOutputData` | `bool` | Não | Emite um item vazio mesmo quando o nó não produz dados. |
| `in.Nodes.ContinueOnFail` | `bool` | Não | Continua o fluxo mesmo se o nó falhar. |
| `in.Nodes.OnError` | `string` | Não | Estratégia de tratamento de erro configurada no nó. |
| `in.Nodes.RetryOnFail` | `bool` | Não | Repete a execução do nó automaticamente em caso de falha. |
| `in.Nodes.MaxTries` | `int` | Não | Número máximo de tentativas do nó. |
| `in.Nodes.WaitBetweenTries` | `int` | Não | Espera em milissegundos entre tentativas do nó. |
| `in.Nodes.WebhookID` | `string` | Não | Identificador de webhook em nós gatilho. |
| `in.Nodes.ExtendsCredential` | `string` | Não | Tipo de credencial base estendido em HTTP Auth customizada. |
| `in.Nodes.CustomTelemetryTags.Tag` | `[]string` | Não | Lista de valores de tag do nó. |
| `in.Nodes.CreatedAt` | `*time.Time` | Não | Data e hora de criação do nó, quando presente. |
| `in.Nodes.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração do nó, quando presente. |
| `in.Connections` | `json.RawMessage` | Sim | Grafo JSON de conexões entre os nós. |
| `in.Settings.AvailableInMCP` | `*bool` | Não | Expõe o workflow como ferramenta MCP quando ligado. |
| `in.Settings.BinaryMode` | `string` | Não | Modo de armazenamento binário ("separate" ou "combined"). |
| `in.Settings.CallerIds` | `string` | Não | IDs de workflows autorizados a chamar este, separados por vírgula. |
| `in.Settings.CallerPolicy` | `string` | Não | Política de quem pode chamar este workflow ("any", "none", "workflowsFromAList" ou "workflowsFromSameOwner"). |
| `in.Settings.CredentialResolverID` | `string` | Não | Identificador de resolvedor customizado de credenciais. |
| `in.Settings.CustomTelemetryTags.Key` | `string` | Sim | Nome da chave da tag de telemetria. |
| `in.Settings.CustomTelemetryTags.Value` | `string` | Sim | Valor associado à chave. |
| `in.Settings.EngineType` | `string` | Não | Tipo de motor de execução do workflow, se definido. |
| `in.Settings.ErrorWorkflow` | `string` | Não | ID do workflow acionado automaticamente em caso de falha. |
| `in.Settings.ExecutionOrder` | `string` | Não | Ordem de execução dos ramos (por exemplo, "v1"). |
| `in.Settings.ExecutionTimeout` | `*int` | Não | Tempo limite máximo de execução em segundos. |
| `in.Settings.RedactCallerExecutions` | `*bool` | Não | Redige dados de execução para workflows chamadores. |
| `in.Settings.RedactionPolicy` | `string` | Não | Política de redação ("none", "non-manual", "manual-only" ou "all"). |
| `in.Settings.SaveDataErrorExecution` | `string` | Não | Gravação de execuções com erro ("DEFAULT", "all" ou "none"). |
| `in.Settings.SaveDataSuccessExecution` | `string` | Não | Gravação de execuções bem-sucedidas ("DEFAULT", "all" ou "none"). |
| `in.Settings.SaveExecutionProgress.Bool` | `bool` | Não | Valor booleano quando IsDefault é falso e Set é verdadeiro. |
| `in.Settings.SaveExecutionProgress.Default` | `string` | Não | String literal (como "DEFAULT") quando IsDefault é verdadeiro. |
| `in.Settings.SaveExecutionProgress.IsDefault` | `bool` | Não | Indica que o valor é uma string em vez de booleano. |
| `in.Settings.SaveExecutionProgress.Set` | `bool` | Não | Indica que um valor não nulo foi informado. |
| `in.Settings.SaveManualExecutions.Bool` | `bool` | Não | Valor booleano quando IsDefault é falso e Set é verdadeiro. |
| `in.Settings.SaveManualExecutions.Default` | `string` | Não | String literal (como "DEFAULT") quando IsDefault é verdadeiro. |
| `in.Settings.SaveManualExecutions.IsDefault` | `bool` | Não | Indica que o valor é uma string em vez de booleano. |
| `in.Settings.SaveManualExecutions.Set` | `bool` | Não | Indica que um valor não nulo foi informado. |
| `in.Settings.TimeSavedMode` | `string` | Não | Modo de cálculo de tempo economizado ("fixed" ou "dynamic"). |
| `in.Settings.TimeSavedPerExecution` | `*float64` | Não | Minutos estimados economizados por execução. |
| `in.Settings.Timezone` | `string` | Não | Fuso horário IANA usado por gatilhos agendados. |
| `in.StaticData` | `json.RawMessage` | Não | Dados estáticos persistidos entre execuções. |
| `in.PinData` | `json.RawMessage` | Não | Dados de teste fixados nos nós. |
| `in.Meta.InstanceID` | `string` | Não | Identificador da instância n8n. |
| `in.Meta.OnboardingID` | `string` | Não | Identificador de fluxo de onboarding, se houver. |
| `in.Meta.TemplateCredsSetupCompleted` | `bool` | Não | Indica se a configuração inicial de credenciais do template terminou. |
| `in.Meta.TemplateID` | `string` | Não | ID do template que originou o workflow. |
| `in.NodeGroups.ID` | `string` | Sim | Identificador único do grupo de nós. |
| `in.NodeGroups.Name` | `string` | Sim | Nome exibido no grupo. |
| `in.NodeGroups.Description` | `string` | Não | Descrição opcional do grupo. |
| `in.NodeGroups.NodeIDs` | `[]string` | Sim | IDs dos nós contidos neste grupo. |
| `in.Tags.ID` | `string` | Não | Identificador único da tag. |
| `in.Tags.Name` | `string` | Sim | Nome de exibição da tag. |
| `in.Tags.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Tags.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Shared.Role` | `string` | Sim | Papel concedido ao projeto sobre o workflow. |
| `in.Shared.WorkflowID` | `string` | Sim | Identificador do workflow. |
| `in.Shared.ProjectID` | `string` | Sim | Identificador do projeto. |
| `in.Shared.Project.ID` | `string` | Sim | Identificador do projeto. |
| `in.Shared.Project.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Shared.Project.Type` | `string` | Sim | Tipo ("personal" ou "team"). |
| `in.Shared.Project.Description` | `string` | Não | Descrição opcional. |
| `in.Shared.Project.CreatorID` | `string` | Não | Identificador do criador. |
| `in.Shared.Project.Icon.Type` | `string` | Não | Tipo ("emoji" ou "icon"). |
| `in.Shared.Project.Icon.Value` | `string` | Não | Emoji ou nome do ícone. |
| `in.Shared.Project.CustomTelemetryTags` | `json.RawMessage` | Não | Tags JSON de telemetria. |
| `in.Shared.Project.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Shared.Project.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Shared.CreatedAt` | `*time.Time` | Não | Data e hora do compartilhamento. |
| `in.Shared.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.ParentFolder.ID` | `string` | Sim | Identificador da pasta pai. |
| `in.ParentFolderID` | `string` | Não | Pasta pai ao criar um workflow. |
| `in.ProjectID` | `string` | Não | Projeto destino ao criar um workflow. |
| `in.ActiveVersion.VersionID` | `string` | Sim | Identificador único da versão. |
| `in.ActiveVersion.WorkflowID` | `string` | Sim | Identificador do workflow dono. |
| `in.ActiveVersion.Name` | `string` | Não | Nome opcional da versão. |
| `in.ActiveVersion.Description` | `string` | Não | Descrição opcional da versão. |
| `in.ActiveVersion.Authors` | `string` | Não | Resumo dos autores desta versão. |
| `in.ActiveVersion.Autosaved` | `bool` | Não | Indica se a versão foi gravada por salvamento automático. |
| `in.ActiveVersion.Nodes.ID` | `string` | Não | Identificador único do nó no workflow. |
| `in.ActiveVersion.Nodes.Name` | `string` | Não | Nome de exibição do nó no editor. |
| `in.ActiveVersion.Nodes.Type` | `string` | Não | Tipo técnico do nó (por exemplo, "n8n-nodes-base.webhook"). |
| `in.ActiveVersion.Nodes.TypeVersion` | `float64` | Não | Versão do tipo do nó. |
| `in.ActiveVersion.Nodes.Position` | `[]float64` | Não | Coordenadas [x, y] do nó no canvas. |
| `in.ActiveVersion.Nodes.Parameters` | `json.RawMessage` | Não | Parâmetros JSON específicos do nó. |
| `in.ActiveVersion.Nodes.Credentials` | `json.RawMessage` | Não | Referências JSON de credenciais usadas pelo nó. |
| `in.ActiveVersion.Nodes.Disabled` | `bool` | Não | Indica se o nó está desativado. |
| `in.ActiveVersion.Nodes.Notes` | `string` | Não | Anotações de documentação do nó. |
| `in.ActiveVersion.Nodes.NotesInFlow` | `bool` | Não | Exibe as anotações diretamente no canvas quando ligado. |
| `in.ActiveVersion.Nodes.ExecuteOnce` | `bool` | Não | Executa o nó apenas uma vez para todos os itens de entrada. |
| `in.ActiveVersion.Nodes.AlwaysOutputData` | `bool` | Não | Emite um item vazio mesmo quando o nó não produz dados. |
| `in.ActiveVersion.Nodes.ContinueOnFail` | `bool` | Não | Continua o fluxo mesmo se o nó falhar. |
| `in.ActiveVersion.Nodes.OnError` | `string` | Não | Estratégia de tratamento de erro configurada no nó. |
| `in.ActiveVersion.Nodes.RetryOnFail` | `bool` | Não | Repete a execução do nó automaticamente em caso de falha. |
| `in.ActiveVersion.Nodes.MaxTries` | `int` | Não | Número máximo de tentativas do nó. |
| `in.ActiveVersion.Nodes.WaitBetweenTries` | `int` | Não | Espera em milissegundos entre tentativas do nó. |
| `in.ActiveVersion.Nodes.WebhookID` | `string` | Não | Identificador de webhook em nós gatilho. |
| `in.ActiveVersion.Nodes.ExtendsCredential` | `string` | Não | Tipo de credencial base estendido em HTTP Auth customizada. |
| `in.ActiveVersion.Nodes.CustomTelemetryTags.Tag` | `[]string` | Não | Lista de valores de tag do nó. |
| `in.ActiveVersion.Nodes.CreatedAt` | `*time.Time` | Não | Data e hora de criação do nó, quando presente. |
| `in.ActiveVersion.Nodes.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração do nó, quando presente. |
| `in.ActiveVersion.Connections` | `json.RawMessage` | Não | Conexões JSON presentes nesta versão. |
| `in.ActiveVersion.NodeGroups.ID` | `string` | Sim | Identificador único do grupo de nós. |
| `in.ActiveVersion.NodeGroups.Name` | `string` | Sim | Nome exibido no grupo. |
| `in.ActiveVersion.NodeGroups.Description` | `string` | Não | Descrição opcional do grupo. |
| `in.ActiveVersion.NodeGroups.NodeIDs` | `[]string` | Sim | IDs dos nós contidos neste grupo. |
| `in.ActiveVersion.WorkflowPublishHistory.ID` | `FlexID` | Sim | Identificador do evento de histórico. |
| `in.ActiveVersion.WorkflowPublishHistory.WorkflowID` | `string` | Sim | Identificador do workflow. |
| `in.ActiveVersion.WorkflowPublishHistory.VersionID` | `string` | Não | Versão associada ao evento. |
| `in.ActiveVersion.WorkflowPublishHistory.Event` | `string` | Sim | Tipo de evento ("activated" ou "deactivated"). |
| `in.ActiveVersion.WorkflowPublishHistory.UserID` | `string` | Não | Usuário que disparou o evento, se conhecido. |
| `in.ActiveVersion.WorkflowPublishHistory.CreatedAt` | `*time.Time` | Não | Data e hora do evento. |
| `in.ActiveVersion.CreatedAt` | `*time.Time` | Não | Data e hora de criação da versão. |
| `in.ActiveVersion.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração da versão. |
| `in.ActiveVersionID` | `string` | Não | Identificador da versão publicada atual. |
| `in.VersionID` | `string` | Não | Identificador da versão atual do workflow. |
| `in.VersionCounter` | `int` | Não | Contador incremental de revisões salvas. |
| `in.TriggerCount` | `int` | Não | Quantidade de nós gatilho ativos no workflow. |
| `in.SourceWorkflowID` | `string` | Não | ID do workflow original quando clonado ou promovido. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Workflow, *Response, error)`. Devolve o Workflow atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do workflow. |
| `Name` | `string` | Nome de exibição do workflow. |
| `Description` | `string` | Descrição opcional do workflow. |
| `Active` | `bool` | Indica se o workflow está ativo/publicado. |
| `IsArchived` | `bool` | Indica se o workflow está arquivado. |
| `Nodes` | `[]WorkflowNode` | Lista de nós que compõem o workflow. |
| `Connections` | `json.RawMessage` | Grafo JSON de conexões entre os nós. |
| `Settings` | `*WorkflowSettings` | Configurações de execução, timeout, salvamento e telemetria. |
| `StaticData` | `json.RawMessage` | Dados estáticos persistidos entre execuções. |
| `PinData` | `json.RawMessage` | Dados de teste fixados nos nós. |
| `Meta` | `*WorkflowMeta` | Metadados de instância e template. |
| `NodeGroups` | `[]WorkflowNodeGroup` | Agrupamentos visuais de nós no editor. |
| `Tags` | `[]Tag` | Tags vinculadas ao workflow. |
| `Shared` | `[]SharedWorkflow` | Vínculos de compartilhamento com projetos. |
| `ParentFolder` | `*WorkflowParentFolder` | Referência à pasta pai quando includeParentFolder é ligado. |
| `ParentFolderID` | `string` | Pasta pai ao criar um workflow. |
| `ProjectID` | `string` | Projeto destino ao criar um workflow. |
| `ActiveVersion` | `*WorkflowVersion` | Snapshot da versão publicada atual. |
| `ActiveVersionID` | `string` | Identificador da versão publicada atual. |
| `VersionID` | `string` | Identificador da versão atual do workflow. |
| `VersionCounter` | `int` | Contador incremental de revisões salvas. |
| `TriggerCount` | `int` | Quantidade de nós gatilho ativos no workflow. |
| `SourceWorkflowID` | `string` | ID do workflow original quando clonado ou promovido. |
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
wf, _, err := client.Workflows.Update(ctx, "wf_exemplo_001", n8n.Workflow{
	Name:        "Sincronização de Pedidos v2",
	Nodes:       []n8n.WorkflowNode{},
	Connections: json.RawMessage(`{}`),
}, n8n.WithPublishIfActive(false))
if err != nil {
	return err
}
fmt.Println(wf.VersionCounter)
```

### Workflows.UpdateTags

Substitui todas as tags vinculadas a um workflow pela lista informada.

**Quando usar:** Use para classificar ou recategorizar um workflow.

**Rota da API:** `PUT /workflows/{workflowID}/tags` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *WorkflowsService) UpdateTags(ctx context.Context, workflowID string, tags []TagRef, opts ...CallOption) ([]Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `workflowID` | `string` | Sim | Identificador do workflow. |
| `tags.ID` | `string` | Sim | Identificador único da tag. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `([]Tag, *Response, error)`. Devolve a lista atualizada de Tag do workflow.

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
tags, _, err := client.Workflows.UpdateTags(ctx, "wf_exemplo_001", []n8n.TagRef{{ID: "tag_exemplo_001"}})
if err != nil {
	return err
}
fmt.Println(len(tags))
```

