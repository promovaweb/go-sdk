# Branches (Supabase SDK para Go)

Criação, diff, merge, push, reset, restauração e acompanhamento de execuções de Preview Branches.

### Branches.CountActionRuns

Executa HEAD /v1/projects/{ref}/actions para obter a contagem de execuções de ações de branch nos cabeçalhos.

**Quando usar:** Consulte o total de runs sem baixar a lista completa.

**Rota da API:** `HEAD /v1/projects/{ref}/actions`

```go
func (s *BranchesService) CountActionRuns(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna *Response HTTP com os cabeçalhos de contagem.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
resp, err := mgmt.Branches.CountActionRuns(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Branches.CreateBranch

Cria uma nova ramificação de banco de dados vinculada ou não a uma branch Git.

**Quando usar:** Provisione ambientes isolados de banco para revisar pull requests ou testar migrações.

**Rota da API:** `POST /v1/projects/{ref}/branches`

```go
func (s *BranchesService) CreateBranch(ctx context.Context, ref string, body CreateBranchBody) (*BranchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.BranchName` | `string` | Sim | Nome da branch de banco de dados. |
| `body.DesiredInstanceSize` | `*string` | Não | Porte de instância de computação desejado. |
| `body.GitBranch` | `*string` | Não | Nome da branch Git associada à Preview Branch. |
| `body.IsDefault` | `*bool` | Não | Campo de configuração ou resposta referente a is default em create branch. |
| `body.NotifyURL` | `*string` | Não | Endpoint HTTP que recebe notificações de status da branch. |
| `body.Persistent` | `*bool` | Não | Indica se a Preview Branch permanece ativa após o encerramento do PR. |
| `body.PostgresEngine` | `*string` | Não | Campo de configuração ou resposta referente a postgres engine em create branch. |
| `body.Region` | `*string` | Não | Código da região de nuvem em create branch. |
| `body.ReleaseChannel` | `*string` | Não | Campo de configuração ou resposta referente a release channel em create branch. |
| `body.Secrets` | `map[string]Secret` | Não | Campo de configuração ou resposta referente a secrets em create branch. |
| `body.WithData` | `*bool` | Não | Campo de configuração ou resposta referente a with data em create branch. |

**Retorno:** `(*BranchResponse, *Response, error)`. BranchResponse da branch criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em branch. |
| `DeletionScheduledAt` | `string` | Campo de configuração ou resposta referente a deletion scheduled at em branch. |
| `GitBranch` | `string` | Nome da branch Git associada à Preview Branch. |
| `ID` | `string` | Identificador único no contexto de branch. |
| `IsDefault` | `bool` | Campo de configuração ou resposta referente a is default em branch. |
| `LatestCheckRunID` | `float64` | Campo de configuração ou resposta referente a latest check run identificador em branch. |
| `Name` | `string` | Nome exibido em branch. |
| `NotifyURL` | `string` | Endpoint HTTP que recebe notificações de status da branch. |
| `ParentProjectRef` | `string` | Campo de configuração ou resposta referente a parent project ref em branch. |
| `Persistent` | `bool` | Indica se a Preview Branch permanece ativa após o encerramento do PR. |
| `PrNumber` | `int64` | Campo de configuração ou resposta referente a pr number em branch. |
| `PreviewProjectStatus` | `string` | Campo de configuração ou resposta referente a preview project status em branch. |
| `ProjectRef` | `string` | Referência única (project ref) do projeto consultado. |
| `Region` | `string` | Código da região de nuvem em branch. |
| `ReviewRequestedAt` | `string` | Campo de configuração ou resposta referente a review requested at em branch. |
| `Status` | `string` | Estado operacional atual em branch. |
| `UpdatedAt` | `string` | Data e hora da última atualização em branch. |
| `WithData` | `bool` | Campo de configuração ou resposta referente a with data em branch. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
gitBr := "feat/pagamentos"
br, _, err := mgmt.Branches.CreateBranch(ctx, "proj_ref_exemplo", supabase.CreateBranchBody{
	BranchName: "feat-pagamentos",
	GitBranch:  &gitBr,
})
if err != nil {
	return err
}
fmt.Println(br.ID)
```

### Branches.DeleteBranch

Exclui uma ramificação de banco de dados (ou agenda exclusão se force=false), sem repetição automática.

**Quando usar:** Encerre uma Preview Branch após o merge ou descarte do pull request.

**Rota da API:** `DELETE /v1/branches/{branch_id_or_ref}`

```go
func (s *BranchesService) DeleteBranch(ctx context.Context, branchIDOrRef string, params *BranchesDeleteBranchParams) (*BranchDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID da branch ou ref do projeto da branch. |
| `params.Force` | `string` | Não | Quando "true", executa a exclusão imediata sem aguardar carência. |

**Retorno:** `(*BranchDeleteResponse, *Response, error)`. BranchDeleteResponse confirmando a exclusão ou agendamento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em branch delete. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Branches.DeleteBranch(ctx, "branch_exemplo_001", &supabase.BranchesDeleteBranchParams{Force: "true"})
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### Branches.DiffBranch

Gera as diferenças SQL entre o esquema da ramificação e o banco principal.

**Quando usar:** Revise alterações de esquema produzidas em uma branch antes do merge.

**Rota da API:** `GET /v1/branches/{branch_id_or_ref}/diff`

```go
func (s *BranchesService) DiffBranch(ctx context.Context, branchIDOrRef string, params *BranchesDiffBranchParams) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch. |
| `params.IncludedSchemas` | `string` | Não | Lista de schemas Postgres separados por vírgula incluídos na operação. |
| `params.Pgdelta` | `string` | Não | Quando "true", usa pg-delta em vez de Migra para calcular o diff. |

**Retorno:** `(string, *Response, error)`. Script SQL com as diferenças detectadas.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
diff, _, err := mgmt.Branches.DiffBranch(ctx, "branch_exemplo_001", &supabase.BranchesDiffBranchParams{IncludedSchemas: "public"})
if err != nil {
	return err
}
fmt.Println(len(diff))
```

### Branches.DisablePreviewBranching

Desativa o recurso de ramificações de pré-visualização no projeto em chamada única irreversível.

**Quando usar:** Desligue completamente o branching do projeto quando não for mais usado.

**Rota da API:** `DELETE /v1/projects/{ref}/branches`

```go
func (s *BranchesService) DisablePreviewBranching(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a desativação.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Branches.DisablePreviewBranching(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Branches.GetActionRun

Consulta o estado e as etapas de uma execução automatizada de ramificação.

**Quando usar:** Acompanhe o progresso de clone, migração, seed e deploy em uma Preview Branch.

**Rota da API:** `GET /v1/projects/{ref}/actions/{run_id}`

```go
func (s *BranchesService) GetActionRun(ctx context.Context, ref string, runID string) (*ActionRunResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `runID` | `string` | Sim | ID da execução consultada. |

**Retorno:** `(*ActionRunResponse, *Response, error)`. ActionRunResponse com os passos e status.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BranchID` | `string` | Identificador único da Preview Branch. |
| `CheckRunID` | `float64` | Campo de configuração ou resposta referente a check run identificador em action run. |
| `CreatedAt` | `string` | Data e hora de criação registrada em action run. |
| `GitConfig` | `json.RawMessage` | Campo de configuração ou resposta referente a git config em action run. |
| `ID` | `string` | Identificador único no contexto de action run. |
| `RunSteps` | `[]ActionRunResponseRunStepsItem` | Campo de configuração ou resposta referente a run steps em action run. |
| `UpdatedAt` | `string` | Data e hora da última atualização em action run. |
| `Workdir` | `string` | Campo de configuração ou resposta referente a workdir em action run. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
run, _, err := mgmt.Branches.GetActionRun(ctx, "proj_ref_exemplo", "run_exemplo_001")
if err != nil {
	return err
}
fmt.Println(run.ID, len(run.RunSteps))
```

### Branches.GetActionRunLogs

Baixa o log textual de uma execução de ação de branch.

**Quando usar:** Diagnostique falhas de migração ou seed em uma Preview Branch.

**Rota da API:** `GET /v1/projects/{ref}/actions/{run_id}/logs`

```go
func (s *BranchesService) GetActionRunLogs(ctx context.Context, ref string, runID string) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `runID` | `string` | Sim | ID da execução. |

**Retorno:** `(string, *Response, error)`. Conteúdo textual dos logs da execução.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
logs, _, err := mgmt.Branches.GetActionRunLogs(ctx, "proj_ref_exemplo", "run_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(logs))
```

### Branches.GetBranch

Busca os metadados de uma ramificação pelo nome dentro do projeto.

**Quando usar:** Obtenha o ID e status de uma branch conhecendo o projeto e o nome.

**Rota da API:** `GET /v1/projects/{ref}/branches/{name}`

```go
func (s *BranchesService) GetBranch(ctx context.Context, ref string, name string) (*BranchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `name` | `string` | Sim | Nome da branch. |

**Retorno:** `(*BranchResponse, *Response, error)`. BranchResponse encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em branch. |
| `DeletionScheduledAt` | `string` | Campo de configuração ou resposta referente a deletion scheduled at em branch. |
| `GitBranch` | `string` | Nome da branch Git associada à Preview Branch. |
| `ID` | `string` | Identificador único no contexto de branch. |
| `IsDefault` | `bool` | Campo de configuração ou resposta referente a is default em branch. |
| `LatestCheckRunID` | `float64` | Campo de configuração ou resposta referente a latest check run identificador em branch. |
| `Name` | `string` | Nome exibido em branch. |
| `NotifyURL` | `string` | Endpoint HTTP que recebe notificações de status da branch. |
| `ParentProjectRef` | `string` | Campo de configuração ou resposta referente a parent project ref em branch. |
| `Persistent` | `bool` | Indica se a Preview Branch permanece ativa após o encerramento do PR. |
| `PrNumber` | `int64` | Campo de configuração ou resposta referente a pr number em branch. |
| `PreviewProjectStatus` | `string` | Campo de configuração ou resposta referente a preview project status em branch. |
| `ProjectRef` | `string` | Referência única (project ref) do projeto consultado. |
| `Region` | `string` | Código da região de nuvem em branch. |
| `ReviewRequestedAt` | `string` | Campo de configuração ou resposta referente a review requested at em branch. |
| `Status` | `string` | Estado operacional atual em branch. |
| `UpdatedAt` | `string` | Data e hora da última atualização em branch. |
| `WithData` | `bool` | Campo de configuração ou resposta referente a with data em branch. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
br, _, err := mgmt.Branches.GetBranch(ctx, "proj_ref_exemplo", "feat-pagamentos")
if err != nil {
	return err
}
fmt.Println(br.ID, br.Status)
```

### Branches.GetBranchConfig

Obtém dados de conexão (host, porta, credenciais protegidas em Secret) e detalhes de uma ramificação.

**Quando usar:** Conecte ferramentas ou testes automatizados diretamente ao banco da Preview Branch.

**Rota da API:** `GET /v1/branches/{branch_id_or_ref}`

```go
func (s *BranchesService) GetBranchConfig(ctx context.Context, branchIDOrRef string) (*BranchDetailResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch. |

**Retorno:** `(*BranchDetailResponse, *Response, error)`. BranchDetailResponse com host, porta, senha em Secret e status.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DBHost` | `string` | Campo de configuração ou resposta referente a do banco host em branch detail. |
| `DBPass` | `Secret` | Senha inicial do banco Postgres protegida em Secret. |
| `DBPort` | `int64` | Campo de configuração ou resposta referente a do banco port em branch detail. |
| `DBUser` | `string` | Campo de configuração ou resposta referente a do banco user em branch detail. |
| `JWTSecret` | `Secret` | Campo de configuração ou resposta referente a JWT secret em branch detail. |
| `PostgresEngine` | `string` | Campo de configuração ou resposta referente a postgres engine em branch detail. |
| `PostgresVersion` | `string` | Campo de configuração ou resposta referente a postgres version em branch detail. |
| `Ref` | `string` | Código único (project ref) do projeto Supabase. |
| `Region` | `string` | Código da região de nuvem em branch detail. |
| `ReleaseChannel` | `string` | Campo de configuração ou resposta referente a release channel em branch detail. |
| `Status` | `string` | Estado operacional atual em branch detail. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
det, _, err := mgmt.Branches.GetBranchConfig(ctx, "branch_exemplo_001")
if err != nil {
	return err
}
fmt.Println(det.DBHost, det.Status)
```

### Branches.ListActionRuns

Lista o histórico de execuções de ações das branches de um projeto.

**Quando usar:** Acompanhe execuções recentes de CI/CD ligadas às branches do projeto.

**Rota da API:** `GET /v1/projects/{ref}/actions`

```go
func (s *BranchesService) ListActionRuns(ctx context.Context, ref string, params *BranchesListActionRunsParams) ([]ActionRun, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Offset` | `*float64` | Não | Deslocamento inicial de registros para paginação. |
| `params.Limit` | `*float64` | Não | Quantidade máxima de itens retornados por página. |

**Retorno:** `([]ActionRun, *Response, error)`. Slice de ActionRun encontrados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BranchID` | `string` | Identificador único da Preview Branch. |
| `CheckRunID` | `float64` | Campo de configuração ou resposta referente a check run identificador em action run. |
| `CreatedAt` | `string` | Data e hora de criação registrada em action run. |
| `GitConfig` | `json.RawMessage` | Campo de configuração ou resposta referente a git config em action run. |
| `ID` | `string` | Identificador único no contexto de action run. |
| `RunSteps` | `[]ActionRunRunStepsItem` | Campo de configuração ou resposta referente a run steps em action run. |
| `UpdatedAt` | `string` | Data e hora da última atualização em action run. |
| `Workdir` | `string` | Campo de configuração ou resposta referente a workdir em action run. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
lim := float64(20)
runs, _, err := mgmt.Branches.ListActionRuns(ctx, "proj_ref_exemplo", &supabase.BranchesListActionRunsParams{Limit: &lim})
if err != nil {
	return err
}
fmt.Println(len(runs))
```

### Branches.ListBranches

Lista todas as ramificações de banco de dados existentes no projeto.

**Quando usar:** Audite branches ativas, persistentes ou em revisão.

**Rota da API:** `GET /v1/projects/{ref}/branches`

```go
func (s *BranchesService) ListBranches(ctx context.Context, ref string) ([]BranchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]BranchResponse, *Response, error)`. Slice de BranchResponse do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em branch. |
| `DeletionScheduledAt` | `string` | Campo de configuração ou resposta referente a deletion scheduled at em branch. |
| `GitBranch` | `string` | Nome da branch Git associada à Preview Branch. |
| `ID` | `string` | Identificador único no contexto de branch. |
| `IsDefault` | `bool` | Campo de configuração ou resposta referente a is default em branch. |
| `LatestCheckRunID` | `float64` | Campo de configuração ou resposta referente a latest check run identificador em branch. |
| `Name` | `string` | Nome exibido em branch. |
| `NotifyURL` | `string` | Endpoint HTTP que recebe notificações de status da branch. |
| `ParentProjectRef` | `string` | Campo de configuração ou resposta referente a parent project ref em branch. |
| `Persistent` | `bool` | Indica se a Preview Branch permanece ativa após o encerramento do PR. |
| `PrNumber` | `int64` | Campo de configuração ou resposta referente a pr number em branch. |
| `PreviewProjectStatus` | `string` | Campo de configuração ou resposta referente a preview project status em branch. |
| `ProjectRef` | `string` | Referência única (project ref) do projeto consultado. |
| `Region` | `string` | Código da região de nuvem em branch. |
| `ReviewRequestedAt` | `string` | Campo de configuração ou resposta referente a review requested at em branch. |
| `Status` | `string` | Estado operacional atual em branch. |
| `UpdatedAt` | `string` | Data e hora da última atualização em branch. |
| `WithData` | `bool` | Campo de configuração ou resposta referente a with data em branch. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
branches, _, err := mgmt.Branches.ListBranches(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(branches))
```

### Branches.MergeBranch

Aplica as migrações de uma ramificação de banco de dados no banco principal.

**Quando usar:** Promova alterações validadas de uma Preview Branch para produção.

**Rota da API:** `POST /v1/branches/{branch_id_or_ref}/merge`

```go
func (s *BranchesService) MergeBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch a mesclar. |
| `body.MigrationVersion` | `*string` | Não | Campo de configuração ou resposta referente a migration version em branch action. |

**Retorno:** `(*BranchUpdateResponse, *Response, error)`. BranchUpdateResponse com o workflow_run_id iniciado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em branch update. |
| `WorkflowRunID` | `string` | Campo de configuração ou resposta referente a workflow run identificador em branch update. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
ver := "20260101000000"
res, _, err := mgmt.Branches.MergeBranch(ctx, "branch_exemplo_001", supabase.BranchActionBody{MigrationVersion: &ver})
if err != nil {
	return err
}
fmt.Println(res.WorkflowRunID)
```

### Branches.PushBranch

Envia e reaplica migrações pendentes na ramificação de banco de dados.

**Quando usar:** Sincronize novas migrações com uma Preview Branch existente.

**Rota da API:** `POST /v1/branches/{branch_id_or_ref}/push`

```go
func (s *BranchesService) PushBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch. |
| `body.MigrationVersion` | `*string` | Não | Campo de configuração ou resposta referente a migration version em branch action. |

**Retorno:** `(*BranchUpdateResponse, *Response, error)`. BranchUpdateResponse com o identificador da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em branch update. |
| `WorkflowRunID` | `string` | Campo de configuração ou resposta referente a workflow run identificador em branch update. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
ver := "20260101000000"
res, _, err := mgmt.Branches.PushBranch(ctx, "branch_exemplo_001", supabase.BranchActionBody{MigrationVersion: &ver})
if err != nil {
	return err
}
fmt.Println(res.WorkflowRunID)
```

### Branches.ResetBranch

Reinicia o banco de dados de uma ramificação recriando-o do zero a partir das migrações, sem retry.

**Quando usar:** Limpe dados de teste corrompidos em uma Preview Branch descartando o estado atual.

**Rota da API:** `POST /v1/branches/{branch_id_or_ref}/reset`

```go
func (s *BranchesService) ResetBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch a resetar. |
| `body.MigrationVersion` | `*string` | Não | Campo de configuração ou resposta referente a migration version em branch action. |

**Retorno:** `(*BranchUpdateResponse, *Response, error)`. BranchUpdateResponse com o workflow_run_id da recriação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em branch update. |
| `WorkflowRunID` | `string` | Campo de configuração ou resposta referente a workflow run identificador em branch update. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
ver := "20260101000000"
res, _, err := mgmt.Branches.ResetBranch(ctx, "branch_exemplo_001", supabase.BranchActionBody{MigrationVersion: &ver})
if err != nil {
	return err
}
fmt.Println(res.WorkflowRunID)
```

### Branches.RestoreBranch

Cancela a exclusão agendada e recupera uma ramificação ainda dentro da janela de carência.

**Quando usar:** Recupere uma branch marcada para exclusão suave (soft delete) antes que seja apagada.

**Rota da API:** `POST /v1/branches/{branch_id_or_ref}/restore`

```go
func (s *BranchesService) RestoreBranch(ctx context.Context, branchIDOrRef string) (*BranchRestoreResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch. |

**Retorno:** `(*BranchRestoreResponse, *Response, error)`. BranchRestoreResponse confirmando a restauração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em branch restore. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Branches.RestoreBranch(ctx, "branch_exemplo_001")
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### Branches.UpdateActionRunStatus

Atualiza o estado das etapas (clone, migrate, seed, deploy, health) de uma execução de ação.

**Quando usar:** Reporte progresso ou erros de runners externos integrados ao fluxo de branches.

**Rota da API:** `PATCH /v1/projects/{ref}/actions/{run_id}/status`

```go
func (s *BranchesService) UpdateActionRunStatus(ctx context.Context, ref string, runID string, body UpdateRunStatusBody) (*UpdateRunStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `runID` | `string` | Sim | ID da execução a atualizar. |
| `body.APIErrors.Method` | `string` | Sim | Campo de configuração ou resposta referente a method em action run apierror. |
| `body.APIErrors.Path` | `string` | Sim | Campo de configuração ou resposta referente a path em action run apierror. |
| `body.APIErrors.StatusCode` | `int64` | Sim | Campo de configuração ou resposta referente a status code em action run apierror. |
| `body.APIErrors.Step` | `string` | Sim | Campo de configuração ou resposta referente a step em action run apierror. |
| `body.Clone` | `*string` | Não | Campo de configuração ou resposta referente a clone em update run status. |
| `body.Configure` | `*string` | Não | Campo de configuração ou resposta referente a configure em update run status. |
| `body.Deploy` | `*string` | Não | Campo de configuração ou resposta referente a deploy em update run status. |
| `body.Health` | `*string` | Não | Campo de configuração ou resposta referente a health em update run status. |
| `body.Migrate` | `*string` | Não | Campo de configuração ou resposta referente a migrate em update run status. |
| `body.Pull` | `*string` | Não | Campo de configuração ou resposta referente a pull em update run status. |
| `body.Seed` | `*string` | Não | Campo de configuração ou resposta referente a seed em update run status. |

**Retorno:** `(*UpdateRunStatusResponse, *Response, error)`. UpdateRunStatusResponse confirmando a atualização.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em update run status. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
st := "COMPLETED"
res, _, err := mgmt.Branches.UpdateActionRunStatus(ctx, "proj_ref_exemplo", "run_exemplo_001", supabase.UpdateRunStatusBody{Migrate: &st})
if err != nil {
	return err
}
fmt.Println(res.Message)
```

### Branches.UpdateBranchConfig

Altera nome, referência Git associada, URL de notificação ou persistência de uma ramificação.

**Quando usar:** Converta uma Preview Branch em persistente ou atualize o webhook de status.

**Rota da API:** `PATCH /v1/branches/{branch_id_or_ref}`

```go
func (s *BranchesService) UpdateBranchConfig(ctx context.Context, branchIDOrRef string, body UpdateBranchBody) (*BranchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `branchIDOrRef` | `string` | Sim | ID ou ref da branch. |
| `body.BranchName` | `*string` | Não | Nome da branch de banco de dados. |
| `body.GitBranch` | `*string` | Não | Nome da branch Git associada à Preview Branch. |
| `body.NotifyURL` | `*string` | Não | Endpoint HTTP que recebe notificações de status da branch. |
| `body.Persistent` | `*bool` | Não | Indica se a Preview Branch permanece ativa após o encerramento do PR. |
| `body.RequestReview` | `*bool` | Não | Campo de configuração ou resposta referente a request review em update branch. |
| `body.ResetOnPush` | `*bool` | Não | Campo de configuração ou resposta referente a reset on push em update branch. |
| `body.Status` | `*string` | Não | Estado operacional atual em update branch. |

**Retorno:** `(*BranchResponse, *Response, error)`. BranchResponse atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em branch. |
| `DeletionScheduledAt` | `string` | Campo de configuração ou resposta referente a deletion scheduled at em branch. |
| `GitBranch` | `string` | Nome da branch Git associada à Preview Branch. |
| `ID` | `string` | Identificador único no contexto de branch. |
| `IsDefault` | `bool` | Campo de configuração ou resposta referente a is default em branch. |
| `LatestCheckRunID` | `float64` | Campo de configuração ou resposta referente a latest check run identificador em branch. |
| `Name` | `string` | Nome exibido em branch. |
| `NotifyURL` | `string` | Endpoint HTTP que recebe notificações de status da branch. |
| `ParentProjectRef` | `string` | Campo de configuração ou resposta referente a parent project ref em branch. |
| `Persistent` | `bool` | Indica se a Preview Branch permanece ativa após o encerramento do PR. |
| `PrNumber` | `int64` | Campo de configuração ou resposta referente a pr number em branch. |
| `PreviewProjectStatus` | `string` | Campo de configuração ou resposta referente a preview project status em branch. |
| `ProjectRef` | `string` | Referência única (project ref) do projeto consultado. |
| `Region` | `string` | Código da região de nuvem em branch. |
| `ReviewRequestedAt` | `string` | Campo de configuração ou resposta referente a review requested at em branch. |
| `Status` | `string` | Estado operacional atual em branch. |
| `UpdatedAt` | `string` | Data e hora da última atualização em branch. |
| `WithData` | `bool` | Campo de configuração ou resposta referente a with data em branch. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
pers := true
br, _, err := mgmt.Branches.UpdateBranchConfig(ctx, "branch_exemplo_001", supabase.UpdateBranchBody{Persistent: &pers})
if err != nil {
	return err
}
fmt.Println(br.Persistent)
```

