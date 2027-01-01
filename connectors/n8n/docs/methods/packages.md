# Packages (n8n SDK para Go)

Exportação de pacotes gzip e importação completa ou seletiva de workflows, agentes, pastas, projetos, skills e preferências.

### Packages.Export

Exporta workflows, agentes, pastas, projetos, skills e preferências selecionados em um arquivo gzip.

**Quando usar:** Use para gerar backups portáteis ou transportar automações entre instâncias n8n.

**Rota da API:** `POST /n8n-packages/export` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PackagesService) Export(ctx context.Context, in PackageExportRequest, opts PackageExportOptions) ([]byte, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.WorkflowIDs` | `[]string` | Não | IDs de workflows incluídos no pacote. |
| `in.AgentIDs` | `[]string` | Não | IDs de agentes incluídos no pacote. |
| `in.FolderIDs` | `[]string` | Não | IDs de pastas incluídas no pacote. |
| `in.ProjectIDs` | `[]string` | Não | IDs de projetos incluídos no pacote. |
| `in.SkillIDs` | `[]string` | Não | IDs de skills incluídas no pacote. |
| `in.PreferenceIDs` | `[]string` | Não | UUIDs de preferências de IA incluídas no pacote. |
| `in.IncludeArchived` | `*bool` | Não | Inclui workflows arquivados quando ligado. |
| `in.IncludePreferences` | `*bool` | Não | Inclui preferências de IA quando ligado. |
| `in.IncludeSkills` | `*bool` | Não | Inclui skills quando ligado. |
| `in.IncludeTags` | `*bool` | Não | Inclui tags quando ligado. |
| `in.IncludeVariableValues` | `*bool` | Não | Inclui os valores das variáveis quando ligado. |
| `in.CredentialExportPolicy` | `string` | Não | Política de exportação de credenciais ("expression-values-only", "expressions-and-settings" ou "no-values"). |
| `in.DependencyPolicy` | `string` | Não | Tratamento de dependências ("fail", "reference-only" ou "include-in-package"). |
| `in.VersionPolicy` | `string` | Não | Versão de workflow exportada ("published-strict", "prefer-published", "ignore-unpublished" ou "latest"). |
| `opts.MaxBytes` | `int64` | Não | Tamanho máximo em bytes aceito para o arquivo gzip. |
| `opts.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem receber bytes durante o download (padrão 30s). |
| `opts.CallOptions` | `[]CallOption` | Não | Opções extras da chamada, como WithIdempotencyKey. |

**Retorno:** `([]byte, *Response, error)`. Devolve os bytes do pacote gzip gerado e metadados HTTP.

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
data, _, err := client.Packages.Export(ctx, n8n.PackageExportRequest{
	WorkflowIDs: []string{"wf_exemplo_001"},
}, n8n.PackageExportOptions{MaxBytes: 32 << 20})
if err != nil {
	return err
}
fmt.Println(len(data))
```

### Packages.Import

Importa um pacote gzip n8n via upload multipart em streaming. Atenção: pode criar, sobrescrever, publicar ou apagar workflows; nunca repete sozinha.

**Quando usar:** Use para restaurar ou implantar um pacote completo em outra instância n8n.

**Rota da API:** `POST /n8n-packages/import` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PackagesService) Import(ctx context.Context, in PackageImportRequest, opts ...CallOption) (*PackageImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Package` | `io.Reader` | Não | Stream io.Reader com os bytes do pacote gzip. |
| `in.FileName` | `string` | Não | Nome do arquivo enviado no multipart (padrão "package.tar.gz"). |
| `in.ContentType` | `string` | Não | Tipo MIME da parte do arquivo (padrão "application/gzip"). |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem progresso durante o upload (padrão 30s). |
| `in.Bindings` | `string` | Não | Objeto JSON opcional mapeando IDs de origem para destino. |
| `in.ConflictPolicy` | `string` | Não | Resolução de conflito de workflow ("new-version", "fail" ou "skip"). |
| `in.CredentialConflictPolicy` | `string` | Não | Conflito de credencial ("keep-existing", "overwrite" ou "fail"). |
| `in.CredentialMatchingMode` | `string` | Não | Critério de correspondência de credenciais ("id-only", "name-and-type" ou "type-only"). |
| `in.CredentialMissingMode` | `string` | Não | Tratamento de credencial ausente ("must-preexist", "create-stub" ou "create-with-values"). |
| `in.DataTableMatchingMode` | `string` | Não | Critério de correspondência de Data Tables ("by-id"). |
| `in.DataTableMissingMode` | `string` | Não | Tratamento de Data Table ausente ("create", "must-preexist" ou "do-nothing"). |
| `in.DataTableSchemaConflictPolicy` | `string` | Não | Conflito de schema de tabela ("keep-existing", "fail", "overwrite" ou "overwrite-non-destructive"). |
| `in.DeletedPreferenceIDs` | `string` | Não | Array JSON com IDs de preferências a remover. |
| `in.DeletedSkillIDs` | `string` | Não | Array JSON com IDs de skills a remover. |
| `in.FolderConflictPolicy` | `string` | Não | Conflito de pasta ("merge", "fail" ou "overwrite"). |
| `in.FolderID` | `string` | Não | Pasta de destino específica. |
| `in.IDPolicy` | `string` | Não | Política de atribuição de IDs ("source"). |
| `in.MissingNodeTypeMode` | `string` | Não | Tratamento de tipo de nó ausente ("fail" ou "import-anyway"). |
| `in.OverwriteDeletionPolicy` | `string` | Não | Modo de exclusão em sobrescrita ("archive" ou "hard-delete"). |
| `in.PreferenceConflictPolicy` | `string` | Não | Conflito de preferências ("fail", "skip" ou "replace"). |
| `in.ProjectConflictPolicy` | `string` | Não | Conflito de projeto ("merge", "fail" ou "overwrite"). |
| `in.ProjectID` | `string` | Não | Projeto de destino específico. |
| `in.PublishingPolicy` | `string` | Não | Política de publicação pós-importação ("preserve-published-state", "match-source", "publish-all" ou "unpublish-all"). |
| `in.SkillIDs` | `string` | Não | Filtro de IDs de skills a importar. |
| `in.TagConflictPolicy` | `string` | Não | Conflito de tag ("skip", "fail" ou "rename"). |
| `in.TagMissingMode` | `string` | Não | Tratamento de tag ausente ("create" ou "do-nothing"). |
| `in.VariableConflictPolicy` | `string` | Não | Conflito de variável ("keep-existing", "overwrite" ou "fail"). |
| `in.VariableMissingMode` | `string` | Não | Tratamento de variável ausente ("do-nothing", "must-preexist", "create-stub" ou "create-with-value"). |
| `in.VariableParentPolicy` | `string` | Não | Escopo padrão de variáveis ("project" ou "global"). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PackageImportResult, *Response, error)`. Devolve PackageImportResult com contadores, mapeamentos de ID e eventuais itens removidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Package` | `*PackageImportMetadata` | Metadados da origem do pacote. |
| `Workflows` | `[]PackageImportWorkflowEntry` | Resumo dos workflows importados. |
| `Agents` | `[]PackageImportAgentEntry` | Resumo dos agentes importados. |
| `Projects` | `[]PackageImportProjectEntry` | Resumo dos projetos importados. |
| `Folders` | `[]PackageImportFolderEntry` | Resumo das pastas importadas. |
| `Skills` | `[]PackageImportSkillEntry` | Resumo das skills importadas. |
| `Preferences` | `[]PackageImportPreferenceEntry` | Resumo das preferências importadas. |
| `Credentials` | `*PackageImportCredentialsSummary` | Resumo da resolução de credenciais. |
| `DataTables` | `*PackageImportDataTablesSummary` | Contadores de Data Tables importadas. |
| `Tags` | `*PackageImportTagsSummary` | Resumo da resolução de tags. |
| `Variables` | `*PackageImportVariablesSummary` | Resumo da resolução de variáveis. |
| `Bindings` | `*PackageImportBindings` | Mapeamento final de IDs origem para destino. |
| `Counts` | `*PackageImportCounts` | Contadores consolidados de agentes, skills e preferências. |
| `RemovedFolders` | `[]PackageImportRemovedFolder` | Pastas removidas durante sobrescrita. |
| `RemovedWorkflows` | `[]PackageImportRemovedWorkflow` | Workflows arquivados ou apagados durante sobrescrita. |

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
res, _, err := client.Packages.Import(ctx, n8n.PackageImportRequest{
	Package:        strings.NewReader("conteudo-gzip-exemplo"),
	FileName:       "pacote.tar.gz",
	ConflictPolicy: "new-version",
})
if err != nil {
	return err
}
fmt.Println(len(res.Workflows))
```

### Packages.ImportSelection

Importa apenas um subconjunto selecionado de recursos de um pacote gzip via multipart em streaming. Atenção: pode alterar ou remover workflows selecionados; nunca repete sozinha.

**Quando usar:** Use quando quiser importar apenas workflows, skills ou preferências específicos de um pacote maior.

**Rota da API:** `POST /n8n-packages/import-selection` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PackagesService) ImportSelection(ctx context.Context, in PackageImportSelectionRequest, opts ...CallOption) (*PackageImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Package` | `io.Reader` | Não | Stream io.Reader com os bytes do pacote gzip. |
| `in.FileName` | `string` | Não | Nome do arquivo no multipart (padrão "package.tar.gz"). |
| `in.ContentType` | `string` | Não | Tipo MIME do arquivo (padrão "application/gzip"). |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo máximo de inatividade no upload (padrão 30s). |
| `in.ConflictPolicy` | `string` | Não | Resolução de conflito de workflow ("new-version", "fail" ou "skip"). |
| `in.DeletedPreferenceIDs` | `string` | Não | Array JSON de preferências a remover. |
| `in.DeletedSkillIDs` | `string` | Não | Array JSON de skills a remover. |
| `in.DeletedWorkflowIDs` | `string` | Não | Array JSON de workflows a remover. |
| `in.IDPolicy` | `string` | Não | Política de IDs ("source"). |
| `in.OverwriteDeletionPolicy` | `string` | Não | Modo de exclusão ("archive" ou "hard-delete"). |
| `in.PreferenceConflictPolicy` | `string` | Não | Conflito de preferências ("fail", "skip" ou "replace"). |
| `in.SelectedPreferenceIDs` | `string` | Não | Array JSON com os IDs de preferências escolhidas. |
| `in.SelectedProjectID` | `string` | Não | Projeto de destino da seleção. |
| `in.SelectedSkillIDs` | `string` | Não | Array JSON com os IDs de skills escolhidas. |
| `in.SelectedWorkflowIDs` | `string` | Não | Array JSON com os IDs de workflows escolhidos. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PackageImportResult, *Response, error)`. Devolve PackageImportResult com o resumo dos itens importados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Package` | `*PackageImportMetadata` | Metadados da origem do pacote. |
| `Workflows` | `[]PackageImportWorkflowEntry` | Resumo dos workflows importados. |
| `Agents` | `[]PackageImportAgentEntry` | Resumo dos agentes importados. |
| `Projects` | `[]PackageImportProjectEntry` | Resumo dos projetos importados. |
| `Folders` | `[]PackageImportFolderEntry` | Resumo das pastas importadas. |
| `Skills` | `[]PackageImportSkillEntry` | Resumo das skills importadas. |
| `Preferences` | `[]PackageImportPreferenceEntry` | Resumo das preferências importadas. |
| `Credentials` | `*PackageImportCredentialsSummary` | Resumo da resolução de credenciais. |
| `DataTables` | `*PackageImportDataTablesSummary` | Contadores de Data Tables importadas. |
| `Tags` | `*PackageImportTagsSummary` | Resumo da resolução de tags. |
| `Variables` | `*PackageImportVariablesSummary` | Resumo da resolução de variáveis. |
| `Bindings` | `*PackageImportBindings` | Mapeamento final de IDs origem para destino. |
| `Counts` | `*PackageImportCounts` | Contadores consolidados de agentes, skills e preferências. |
| `RemovedFolders` | `[]PackageImportRemovedFolder` | Pastas removidas durante sobrescrita. |
| `RemovedWorkflows` | `[]PackageImportRemovedWorkflow` | Workflows arquivados ou apagados durante sobrescrita. |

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
res, _, err := client.Packages.ImportSelection(ctx, n8n.PackageImportSelectionRequest{
	Package:             strings.NewReader("conteudo-gzip-exemplo"),
	SelectedWorkflowIDs: `["wf_exemplo_001"]`,
})
if err != nil {
	return err
}
fmt.Println(len(res.Workflows))
```

