# Promotions (n8n SDK para Go)

Promoção e aplicação de mudanças entre ambientes com provedores Git/GitLab, previews de diff, checagem de dependências e revisões (Enterprise).

### Promotions.AddProjectToEnvironment

Vincula um projeto a um ambiente de promoção (Enterprise).

**Quando usar:** Use para incluir um projeto no escopo de promoção ou aplicação de um ambiente Git.

**Rota da API:** `POST /promotions/environments/{environmentID}/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) AddProjectToEnvironment(ctx context.Context, environmentID, projectID string, opts ...CallOption) (*PromotionEnvironmentProjectBinding, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente de promoção. |
| `projectID` | `string` | Sim | Identificador do projeto a vincular. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionEnvironmentProjectBinding, *Response, error)`. Devolve PromotionEnvironmentProjectBinding confirmando o vínculo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EnvironmentID` | `string` | UUID do ambiente. |
| `ProjectID` | `string` | Identificador do projeto vinculado. |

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
bind, _, err := client.Promotions.AddProjectToEnvironment(ctx, "env_exemplo_001", "proj_exemplo_001")
if err != nil {
	return err
}
fmt.Println(bind.EnvironmentID, bind.ProjectID)
```

### Promotions.ApplyPackage

Aplica mudanças promovidas do repositório Git em um ambiente de instância (Enterprise). Atenção: altera workflows, credenciais e tabelas em produção; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após revisar o preview em Promotions.GetInstanceApplyChanges para implantar as mudanças.

**Rota da API:** `POST /promotions/environments/{environmentID}/apply` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ApplyPackage(ctx context.Context, environmentID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente de destino. |
| `in.ExpectedPreviewRevision` | `string` | Sim | Token de revisão obtido na prévia de mudanças. |
| `in.ExpectedSource.EnvironmentID` | `string` | Sim | UUID do ambiente. |
| `in.ExpectedSource.BranchName` | `string` | Sim | Nome esperado da branch Git. |
| `in.ExpectedSource.CommitSHA` | `string` | Sim | Hash esperado do commit Git. |
| `in.ConfirmDestructiveChanges` | `*bool` | Não | Confirma alterações destrutivas de schema ao continuar a aplicação. |
| `in.ConfirmMissingDependencies` | `*bool` | Não | Confirma prosseguir mesmo com dependências ausentes. |
| `in.WorkflowIDs` | `[]string` | Não | Workflows selecionados em aplicação por projeto. |
| `in.CredentialIDs` | `[]string` | Não | Credenciais selecionadas em aplicação por projeto. |
| `in.FolderIDs` | `[]string` | Não | Pastas selecionadas em aplicação por projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionApplyResult, *Response, error)`. Devolve PromotionApplyResult com status (applied, blocked, source-changed ou preview-changed) e contadores.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Resultado ("applied", "blocked", "source-changed" ou "preview-changed"). |
| `EnvironmentID` | `string` | UUID do ambiente de promoção. |
| `Git` | `*PromotionGitRef` | Branch e commit SHA aplicados ou inspecionados. |
| `Counts` | `*PromotionApplyCounts` | Contadores de recursos aplicados quando Status é "applied". |
| `Check` | `*PromotionApplyCheck` | Conflitos bloqueantes quando Status é "blocked". |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes relatadas após aplicar. |
| `Warnings` | `[]PromotionApplyWarning` | Avisos não bloqueantes relatados após aplicar. |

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
res, _, err := client.Promotions.ApplyPackage(ctx, "env_exemplo_001", n8n.PromotionApplyRequest{
	ExpectedPreviewRevision: "rev_exemplo_001",
	ExpectedSource:          n8n.PromotionExpectedSource{EnvironmentID: "env_exemplo_001", BranchName: "main", CommitSHA: "abc1234"},
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Promotions.ApplyProjectSelection

Aplica recursos promovidos selecionados em um projeto específico (Enterprise). Atenção: modifica workflows e pastas do projeto; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para aplicar apenas workflows, credenciais ou pastas escolhidos no preview do projeto.

**Rota da API:** `POST /promotions/projects/{projectID}/apply` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ApplyProjectSelection(ctx context.Context, projectID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto destino. |
| `in.ExpectedPreviewRevision` | `string` | Sim | Token de revisão obtido na prévia de mudanças. |
| `in.ExpectedSource.EnvironmentID` | `string` | Sim | UUID do ambiente. |
| `in.ExpectedSource.BranchName` | `string` | Sim | Nome esperado da branch Git. |
| `in.ExpectedSource.CommitSHA` | `string` | Sim | Hash esperado do commit Git. |
| `in.ConfirmDestructiveChanges` | `*bool` | Não | Confirma alterações destrutivas de schema ao continuar a aplicação. |
| `in.ConfirmMissingDependencies` | `*bool` | Não | Confirma prosseguir mesmo com dependências ausentes. |
| `in.WorkflowIDs` | `[]string` | Não | Workflows selecionados em aplicação por projeto. |
| `in.CredentialIDs` | `[]string` | Não | Credenciais selecionadas em aplicação por projeto. |
| `in.FolderIDs` | `[]string` | Não | Pastas selecionadas em aplicação por projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionApplyResult, *Response, error)`. Devolve PromotionApplyResult com o desfecho da aplicação seletiva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Resultado ("applied", "blocked", "source-changed" ou "preview-changed"). |
| `EnvironmentID` | `string` | UUID do ambiente de promoção. |
| `Git` | `*PromotionGitRef` | Branch e commit SHA aplicados ou inspecionados. |
| `Counts` | `*PromotionApplyCounts` | Contadores de recursos aplicados quando Status é "applied". |
| `Check` | `*PromotionApplyCheck` | Conflitos bloqueantes quando Status é "blocked". |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes relatadas após aplicar. |
| `Warnings` | `[]PromotionApplyWarning` | Avisos não bloqueantes relatados após aplicar. |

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
res, _, err := client.Promotions.ApplyProjectSelection(ctx, "proj_exemplo_001", n8n.PromotionApplyRequest{
	ExpectedPreviewRevision: "rev_exemplo_001",
	ExpectedSource:          n8n.PromotionExpectedSource{EnvironmentID: "env_exemplo_001", BranchName: "main", CommitSHA: "abc1234"},
	WorkflowIDs:             []string{"wf_exemplo_001"},
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Promotions.ConnectCheckout

Inicializa ou conecta o checkout Git local usado por um ambiente de promoção (Enterprise).

**Quando usar:** Use após criar ou reconfigurar um ambiente para preparar o repositório local de promoções.

**Rota da API:** `POST /promotions/environments/{environmentID}/connect` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ConnectCheckout(ctx context.Context, environmentID string, opts ...CallOption) (*PromotionCheckoutStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente de promoção. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionCheckoutStatus, *Response, error)`. Devolve PromotionCheckoutStatus com branch e estado do checkout.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EnvironmentID` | `string` | UUID do ambiente. |
| `Direction` | `string` | Sentido do ambiente ("apply" ou "promote"). |
| `BranchName` | `string` | Branch atualmente carregada no checkout. |
| `HasCheckout` | `bool` | Indica se o checkout local está ativo. |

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
st, _, err := client.Promotions.ConnectCheckout(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(st.HasCheckout, st.BranchName)
```

### Promotions.ContinueApplyPackage

Continua uma aplicação em ambiente de instância após confirmar avisos ou mudanças destrutivas (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use quando Promotions.ApplyPackage retornar bloqueio que exige confirmação explícita.

**Rota da API:** `POST /promotions/environments/{environmentID}/apply/continue` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ContinueApplyPackage(ctx context.Context, environmentID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente de destino. |
| `in.ExpectedPreviewRevision` | `string` | Sim | Token de revisão obtido na prévia de mudanças. |
| `in.ExpectedSource.EnvironmentID` | `string` | Sim | UUID do ambiente. |
| `in.ExpectedSource.BranchName` | `string` | Sim | Nome esperado da branch Git. |
| `in.ExpectedSource.CommitSHA` | `string` | Sim | Hash esperado do commit Git. |
| `in.ConfirmDestructiveChanges` | `*bool` | Não | Confirma alterações destrutivas de schema ao continuar a aplicação. |
| `in.ConfirmMissingDependencies` | `*bool` | Não | Confirma prosseguir mesmo com dependências ausentes. |
| `in.WorkflowIDs` | `[]string` | Não | Workflows selecionados em aplicação por projeto. |
| `in.CredentialIDs` | `[]string` | Não | Credenciais selecionadas em aplicação por projeto. |
| `in.FolderIDs` | `[]string` | Não | Pastas selecionadas em aplicação por projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionApplyResult, *Response, error)`. Devolve PromotionApplyResult com o resultado final da aplicação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Resultado ("applied", "blocked", "source-changed" ou "preview-changed"). |
| `EnvironmentID` | `string` | UUID do ambiente de promoção. |
| `Git` | `*PromotionGitRef` | Branch e commit SHA aplicados ou inspecionados. |
| `Counts` | `*PromotionApplyCounts` | Contadores de recursos aplicados quando Status é "applied". |
| `Check` | `*PromotionApplyCheck` | Conflitos bloqueantes quando Status é "blocked". |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes relatadas após aplicar. |
| `Warnings` | `[]PromotionApplyWarning` | Avisos não bloqueantes relatados após aplicar. |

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
confirm := true
res, _, err := client.Promotions.ContinueApplyPackage(ctx, "env_exemplo_001", n8n.PromotionApplyRequest{
	ExpectedPreviewRevision:   "rev_exemplo_001",
	ExpectedSource:            n8n.PromotionExpectedSource{EnvironmentID: "env_exemplo_001", BranchName: "main", CommitSHA: "abc1234"},
	ConfirmDestructiveChanges: &confirm,
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Promotions.ContinueApplyProjectSelection

Continua uma aplicação seletiva em projeto após confirmar avisos ou alterações destrutivas (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após Promotions.ApplyProjectSelection exigir confirmação de dependências ausentes ou mudanças destrutivas.

**Rota da API:** `POST /promotions/projects/{projectID}/apply/continue` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ContinueApplyProjectSelection(ctx context.Context, projectID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto destino. |
| `in.ExpectedPreviewRevision` | `string` | Sim | Token de revisão obtido na prévia de mudanças. |
| `in.ExpectedSource.EnvironmentID` | `string` | Sim | UUID do ambiente. |
| `in.ExpectedSource.BranchName` | `string` | Sim | Nome esperado da branch Git. |
| `in.ExpectedSource.CommitSHA` | `string` | Sim | Hash esperado do commit Git. |
| `in.ConfirmDestructiveChanges` | `*bool` | Não | Confirma alterações destrutivas de schema ao continuar a aplicação. |
| `in.ConfirmMissingDependencies` | `*bool` | Não | Confirma prosseguir mesmo com dependências ausentes. |
| `in.WorkflowIDs` | `[]string` | Não | Workflows selecionados em aplicação por projeto. |
| `in.CredentialIDs` | `[]string` | Não | Credenciais selecionadas em aplicação por projeto. |
| `in.FolderIDs` | `[]string` | Não | Pastas selecionadas em aplicação por projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionApplyResult, *Response, error)`. Devolve PromotionApplyResult com o resultado final.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Resultado ("applied", "blocked", "source-changed" ou "preview-changed"). |
| `EnvironmentID` | `string` | UUID do ambiente de promoção. |
| `Git` | `*PromotionGitRef` | Branch e commit SHA aplicados ou inspecionados. |
| `Counts` | `*PromotionApplyCounts` | Contadores de recursos aplicados quando Status é "applied". |
| `Check` | `*PromotionApplyCheck` | Conflitos bloqueantes quando Status é "blocked". |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes relatadas após aplicar. |
| `Warnings` | `[]PromotionApplyWarning` | Avisos não bloqueantes relatados após aplicar. |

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
confirm := true
res, _, err := client.Promotions.ContinueApplyProjectSelection(ctx, "proj_exemplo_001", n8n.PromotionApplyRequest{
	ExpectedPreviewRevision:    "rev_exemplo_001",
	ExpectedSource:             n8n.PromotionExpectedSource{EnvironmentID: "env_exemplo_001", BranchName: "main", CommitSHA: "abc1234"},
	ConfirmMissingDependencies: &confirm,
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Promotions.CreateEnvironment

Cria um ambiente de promoção configurado para promover ou aplicar mudanças via Git (Enterprise).

**Quando usar:** Use ao configurar a esteira entre homologação e produção no n8n.

**Rota da API:** `POST /promotions/environments` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) CreateEnvironment(ctx context.Context, in PromotionEnvironment, opts ...CallOption) (*PromotionEnvironment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | UUID único do ambiente. |
| `in.Name` | `string` | Sim | Nome de exibição do ambiente. |
| `in.Scope` | `string` | Não | Escopo do ambiente ("instance" ou "projects"). |
| `in.Direction` | `string` | Não | Sentido do ambiente ("apply" ou "promote"). |
| `in.ProviderID` | `string` | Não | ID do provedor Git ao criar ou editar. |
| `in.Provider.ID` | `string` | Sim | Identificador único do provedor. |
| `in.Provider.Name` | `string` | Sim | Nome de exibição do provedor. |
| `in.Provider.Type` | `string` | Sim | Tipo do provedor ("git" ou "gitlab"). |
| `in.Provider.AuthType` | `string` | Sim | Método de autenticação ("ssh-key" ou "token"). |
| `in.Provider.Config.SchemaVersion` | `int` | Não | Versão do schema de configuração (1). |
| `in.Provider.Config.BaseURL` | `string` | Não | URL base customizada do GitLab, quando aplicável. |
| `in.Provider.Config.KeyType` | `string` | Não | Algoritmo da chave SSH ("ed25519" ou "rsa"). |
| `in.Provider.Config.PublicKey` | `string` | Não | Chave pública SSH gerada (material público). |
| `in.Provider.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Provider.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Remote.RemoteURL` | `string` | Sim | URL remota do repositório Git. |
| `in.Remote.RepositoryPath` | `string` | Não | Caminho do repositório dentro do provedor. |
| `in.Remote.SchemaVersion` | `int` | Sim | Versão do schema (1). |
| `in.Settings.BranchName` | `string` | Não | Branch alvo para ambientes do tipo "apply". |
| `in.Settings.BaseBranchName` | `string` | Não | Branch base para ambientes do tipo "promote". |
| `in.Settings.CreateBranchOnPromotion` | `*bool` | Não | Quando ligado, cria uma nova branch a cada promoção. |
| `in.Settings.SchemaVersion` | `int` | Sim | Versão do schema de configuração (1). |
| `in.Projects.ID` | `string` | Sim | Identificador do recurso. |
| `in.Projects.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Checkout.HasCheckout` | `bool` | Sim | Indica se existe checkout local. |
| `in.Checkout.MatchesEnvironment` | `bool` | Sim | Indica se o checkout corresponde ao remoto configurado. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última atualização. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionEnvironment, *Response, error)`. Devolve o PromotionEnvironment criado com UUID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único do ambiente. |
| `Name` | `string` | Nome de exibição do ambiente. |
| `Scope` | `string` | Escopo do ambiente ("instance" ou "projects"). |
| `Direction` | `string` | Sentido do ambiente ("apply" ou "promote"). |
| `ProviderID` | `string` | ID do provedor Git ao criar ou editar. |
| `Provider` | `*PromotionProvider` | Metadados do provedor Git vinculado. |
| `Remote` | `PromotionRemote` | Configuração da URL remota Git. |
| `Settings` | `PromotionEnvironmentSettings` | Configurações de branch e versão de schema. |
| `Projects` | `[]PromotionNamedRef` | Projetos vinculados ao ambiente. |
| `Checkout` | `*PromotionEnvironmentCheckout` | Estado do checkout Git local. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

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
env, _, err := client.Promotions.CreateEnvironment(ctx, n8n.PromotionEnvironment{
	Name:       "Produção",
	Scope:      "instance",
	Direction:  "apply",
	ProviderID: "prov_exemplo_001",
	Remote:     n8n.PromotionRemote{RemoteURL: "git@example.com:org/n8n-prod.git", SchemaVersion: 1},
	Settings:   n8n.PromotionEnvironmentSettings{BranchName: "main", SchemaVersion: 1},
})
if err != nil {
	return err
}
fmt.Println(env.ID)
```

### Promotions.CreateProvider

Cria um provedor Git ou GitLab com autenticação por chave SSH ou token para promoções (Enterprise).

**Quando usar:** Use antes de criar ambientes de promoção para cadastrar o acesso ao repositório Git.

**Rota da API:** `POST /promotions/providers` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) CreateProvider(ctx context.Context, in PromotionProviderCreate, opts ...CallOption) (*PromotionProviderCreateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Name` | `string` | Sim | Nome de exibição do provedor. |
| `in.Type` | `string` | Sim | Tipo ("git" ou "gitlab"). |
| `in.Auth.AuthType` | `string` | Sim | Método de autenticação ("ssh-key" ou "token"). |
| `in.Auth.KeyType` | `string` | Não | Algoritmo da chave SSH ("ed25519" ou "rsa"). |
| `in.Auth.Username` | `string` | Não | Usuário Git quando AuthType é "token". |
| `in.Auth.Password` | `Secret` | Não | Token ou senha Git protegido em Secret. |
| `in.Config.SchemaVersion` | `int` | Não | Versão do schema de configuração (1). |
| `in.Config.BaseURL` | `string` | Não | URL base customizada do GitLab, quando aplicável. |
| `in.Config.KeyType` | `string` | Não | Algoritmo da chave SSH ("ed25519" ou "rsa"). |
| `in.Config.PublicKey` | `string` | Não | Chave pública SSH gerada (material público). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionProviderCreateResponse, *Response, error)`. Devolve PromotionProviderCreateResponse com o provedor criado e a chave pública SSH quando authType é ssh-key.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Provider` | `PromotionProvider` | Provedor recém-criado. |
| `PublicKey` | `string` | Chave pública SSH gerada para cadastrar no repositório Git. |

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
res, _, err := client.Promotions.CreateProvider(ctx, n8n.PromotionProviderCreate{
	Name: "Git Corporativo",
	Type: "git",
	Auth: n8n.PromotionProviderAuth{AuthType: "ssh-key", KeyType: "ed25519"},
})
if err != nil {
	return err
}
fmt.Println(res.Provider.ID, res.PublicKey != "")
```

### Promotions.DeleteEnvironment

Exclui permanentemente um ambiente de promoção (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para desativar um ambiente de promoção que não será mais utilizado.

**Rota da API:** `DELETE /promotions/environments/{environmentID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) DeleteEnvironment(ctx context.Context, environmentID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente a excluir. |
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
if _, err := client.Promotions.DeleteEnvironment(ctx, "env_exemplo_001"); err != nil {
	return err
}
```

### Promotions.DeleteProvider

Exclui permanentemente um provedor Git de promoções (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após remover os ambientes ligados ao provedor.

**Rota da API:** `DELETE /promotions/providers/{providerID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) DeleteProvider(ctx context.Context, providerID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `providerID` | `string` | Sim | Identificador do provedor a excluir. |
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
if _, err := client.Promotions.DeleteProvider(ctx, "prov_exemplo_001"); err != nil {
	return err
}
```

### Promotions.DisconnectCheckout

Desconecta o checkout Git local de um ambiente de promoção (Enterprise).

**Quando usar:** Use para desligar o clone local antes de trocar de branch ou remover o ambiente.

**Rota da API:** `POST /promotions/environments/{environmentID}/disconnect` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) DisconnectCheckout(ctx context.Context, environmentID string, opts ...CallOption) (*PromotionCheckoutStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente de promoção. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionCheckoutStatus, *Response, error)`. Devolve PromotionCheckoutStatus atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EnvironmentID` | `string` | UUID do ambiente. |
| `Direction` | `string` | Sentido do ambiente ("apply" ou "promote"). |
| `BranchName` | `string` | Branch atualmente carregada no checkout. |
| `HasCheckout` | `bool` | Indica se o checkout local está ativo. |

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
st, _, err := client.Promotions.DisconnectCheckout(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(st.HasCheckout)
```

### Promotions.GetEnvironment

Busca os detalhes, remoto Git, projetos vinculados e estado de checkout de um ambiente de promoção (Enterprise).

**Quando usar:** Use para inspecionar a configuração atual de um ambiente.

**Rota da API:** `GET /promotions/environments/{environmentID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetEnvironment(ctx context.Context, environmentID string) (*PromotionEnvironment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente consultado. |

**Retorno:** `(*PromotionEnvironment, *Response, error)`. Devolve o PromotionEnvironment encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único do ambiente. |
| `Name` | `string` | Nome de exibição do ambiente. |
| `Scope` | `string` | Escopo do ambiente ("instance" ou "projects"). |
| `Direction` | `string` | Sentido do ambiente ("apply" ou "promote"). |
| `ProviderID` | `string` | ID do provedor Git ao criar ou editar. |
| `Provider` | `*PromotionProvider` | Metadados do provedor Git vinculado. |
| `Remote` | `PromotionRemote` | Configuração da URL remota Git. |
| `Settings` | `PromotionEnvironmentSettings` | Configurações de branch e versão de schema. |
| `Projects` | `[]PromotionNamedRef` | Projetos vinculados ao ambiente. |
| `Checkout` | `*PromotionEnvironmentCheckout` | Estado do checkout Git local. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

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
env, _, err := client.Promotions.GetEnvironment(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(env.Name, env.Direction)
```

### Promotions.GetEnvironmentProjects

Lista os identificadores de projetos vinculados a um ambiente de promoção (Enterprise).

**Quando usar:** Use para conferir quais projetos participam de um ambiente com escopo de projetos.

**Rota da API:** `GET /promotions/environments/{environmentID}/projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetEnvironmentProjects(ctx context.Context, environmentID string) (*PromotionEnvironmentProjectsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente consultado. |

**Retorno:** `(*PromotionEnvironmentProjectsResponse, *Response, error)`. Devolve PromotionEnvironmentProjectsResponse com a lista de ProjectIDs.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectIDs` | `[]string` | Identificadores dos projetos vinculados. |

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
res, _, err := client.Promotions.GetEnvironmentProjects(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(res.ProjectIDs))
```

### Promotions.GetInstanceApplyChangeDetails

Busca o diff detalhado (antes e depois) das chaves de recurso selecionadas no preview de aplicação de instância (Enterprise).

**Quando usar:** Use para revisar exatamente quais nós, credenciais ou colunas mudaram antes de chamar ApplyPackage.

**Rota da API:** `POST /promotions/environments/{environmentID}/changes/details` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetInstanceApplyChangeDetails(ctx context.Context, environmentID string, in PromotionChangeDetailsRequest, opts ...CallOption) (*PromotionResourceDetailsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente consultado. |
| `in.Keys` | `[]string` | Sim | Lista de chaves de recursos para comparar antes e depois. |
| `in.CommitSHA` | `string` | Não | SHA de commit opcional para fixar a consulta. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionResourceDetailsResponse, *Response, error)`. Devolve PromotionResourceDetailsResponse com snapshots Before e After.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Details` | `[]PromotionResourceDetail` | Detalhes antes e depois de cada recurso encontrado. |
| `MissingKeys` | `[]string` | Chaves solicitadas que não foram encontradas. |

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
res, _, err := client.Promotions.GetInstanceApplyChangeDetails(ctx, "env_exemplo_001", n8n.PromotionChangeDetailsRequest{
	Keys: []string{"workflow:wf_exemplo_001"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Details))
```

### Promotions.GetInstanceApplyChanges

Gera a prévia das mudanças pendentes para aplicar em um ambiente de instância, incluindo conflitos e token Revision (Enterprise).

**Quando usar:** Use obrigatoriamente antes de ApplyPackage para revisar conflitos e obter Revision e CommitSHA.

**Rota da API:** `GET /promotions/environments/{environmentID}/changes` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetInstanceApplyChanges(ctx context.Context, environmentID string) (*PromotionChangesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente consultado. |

**Retorno:** `(*PromotionChangesResponse, *Response, error)`. Devolve PromotionChangesResponse com revisão, recursos alterados e checagens.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Revision` | `string` | Token de revisão que deve ser enviado ao aplicar ou promover. |
| `CommitSHA` | `string` | SHA do commit Git inspecionado. |
| `Environment` | `PromotionChangeEnvironment` | Resumo do ambiente alvo. |
| `Source` | `*PromotionChangeSource` | Ambiente e branch de origem. |
| `Blocker` | `*PromotionChangeBlocker` | Revisão aberta bloqueando mudanças, se houver. |
| `Check` | `*PromotionApplyCheck` | Checagens de conflitos e vínculos de aplicação. |
| `Resources` | `[]PromotionResource` | Lista de recursos alterados na prévia. |
| `Dependencies` | `[]PromotionChangeDependency` | Relação de dependências entre workflows e recursos. |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes. |
| `Warnings` | `[]PromotionDependencyWarning` | Avisos não bloqueantes de dependências. |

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
chg, _, err := client.Promotions.GetInstanceApplyChanges(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(chg.Revision, len(chg.Resources))
```

### Promotions.GetMissingProjects

Lista projetos referenciados na branch de promoção que ainda não existem na instância local (Enterprise).

**Quando usar:** Use antes de aplicar mudanças para saber quais projetos precisam ser criados no destino.

**Rota da API:** `GET /promotions/environments/{environmentID}/missing-projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetMissingProjects(ctx context.Context, environmentID string) (*PromotionMissingProjectsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente consultado. |

**Retorno:** `(*PromotionMissingProjectsResponse, *Response, error)`. Devolve PromotionMissingProjectsResponse com os projetos ausentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EnvironmentID` | `string` | UUID do ambiente consultado. |
| `Git` | `*PromotionGitRef` | Branch e commit inspecionados. |
| `Data` | `[]PromotionMissingProject` | Projetos que faltam localmente. |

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
res, _, err := client.Promotions.GetMissingProjects(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Promotions.GetProjectChangeDetails

Busca o diff detalhado (antes e depois) de recursos selecionados em uma prévia de promoção de projeto (Enterprise).

**Quando usar:** Use para inspecionar mudanças linha a linha antes de promover ou aplicar recursos de um projeto.

**Rota da API:** `POST /promotions/projects/{projectID}/changes/{direction}/details` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetProjectChangeDetails(ctx context.Context, projectID, direction string, in PromotionChangeDetailsRequest, opts ...CallOption) (*PromotionResourceDetailsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `direction` | `string` | Sim | Sentido da operação ("apply" ou "promote"). |
| `in.Keys` | `[]string` | Sim | Lista de chaves de recursos para comparar antes e depois. |
| `in.CommitSHA` | `string` | Não | SHA de commit opcional para fixar a consulta. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionResourceDetailsResponse, *Response, error)`. Devolve PromotionResourceDetailsResponse com os detalhes por chave.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Details` | `[]PromotionResourceDetail` | Detalhes antes e depois de cada recurso encontrado. |
| `MissingKeys` | `[]string` | Chaves solicitadas que não foram encontradas. |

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
res, _, err := client.Promotions.GetProjectChangeDetails(ctx, "proj_exemplo_001", "apply", n8n.PromotionChangeDetailsRequest{
	Keys: []string{"workflow:wf_exemplo_001"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Details))
```

### Promotions.GetProjectChanges

Gera a prévia das mudanças pendentes de um projeto para aplicar ou promover (Enterprise).

**Quando usar:** Use antes de ApplyProjectSelection ou PromoteProjectSelection para conferir dependências e obter Revision.

**Rota da API:** `GET /promotions/projects/{projectID}/changes/{direction}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetProjectChanges(ctx context.Context, projectID, direction string) (*PromotionChangesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `direction` | `string` | Sim | Sentido consultado ("apply" ou "promote"). |

**Retorno:** `(*PromotionChangesResponse, *Response, error)`. Devolve PromotionChangesResponse com recursos alterados e checagens.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Revision` | `string` | Token de revisão que deve ser enviado ao aplicar ou promover. |
| `CommitSHA` | `string` | SHA do commit Git inspecionado. |
| `Environment` | `PromotionChangeEnvironment` | Resumo do ambiente alvo. |
| `Source` | `*PromotionChangeSource` | Ambiente e branch de origem. |
| `Blocker` | `*PromotionChangeBlocker` | Revisão aberta bloqueando mudanças, se houver. |
| `Check` | `*PromotionApplyCheck` | Checagens de conflitos e vínculos de aplicação. |
| `Resources` | `[]PromotionResource` | Lista de recursos alterados na prévia. |
| `Dependencies` | `[]PromotionChangeDependency` | Relação de dependências entre workflows e recursos. |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes. |
| `Warnings` | `[]PromotionDependencyWarning` | Avisos não bloqueantes de dependências. |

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
chg, _, err := client.Promotions.GetProjectChanges(ctx, "proj_exemplo_001", "promote")
if err != nil {
	return err
}
fmt.Println(chg.Revision, len(chg.Resources))
```

### Promotions.GetPromoteCheck

Verifica dependências ausentes e avisos antes de promover mudanças de um ambiente para o Git (Enterprise).

**Quando usar:** Use antes de PromotePackage para detectar credenciais ou workflows faltantes e obter o Revision.

**Rota da API:** `GET /promotions/environments/{environmentID}/promote/check` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetPromoteCheck(ctx context.Context, environmentID string) (*PromotionPromoteCheckResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente consultado. |

**Retorno:** `(*PromotionPromoteCheckResponse, *Response, error)`. Devolve PromotionPromoteCheckResponse com Revision, dependências ausentes e avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Revision` | `string` | Token de revisão para passar em PromotePackage. |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências faltantes. |
| `Warnings` | `[]PromotionDependencyWarning` | Avisos não bloqueantes. |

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
chk, _, err := client.Promotions.GetPromoteCheck(ctx, "env_exemplo_001")
if err != nil {
	return err
}
fmt.Println(chk.Revision, len(chk.MissingDependencies))
```

### Promotions.GetProvider

Consulta a configuração de um provedor Git ou GitLab pelo ID (Enterprise).

**Quando usar:** Use para verificar o tipo de autenticação e a chave pública de um provedor.

**Rota da API:** `GET /promotions/providers/{providerID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetProvider(ctx context.Context, providerID string) (*PromotionProvider, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `providerID` | `string` | Sim | Identificador do provedor consultado. |

**Retorno:** `(*PromotionProvider, *Response, error)`. Devolve o PromotionProvider encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do provedor. |
| `Name` | `string` | Nome de exibição do provedor. |
| `Type` | `string` | Tipo do provedor ("git" ou "gitlab"). |
| `AuthType` | `string` | Método de autenticação ("ssh-key" ou "token"). |
| `Config` | `*PromotionProviderConfig` | Configurações específicas do provedor. |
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
prov, _, err := client.Promotions.GetProvider(ctx, "prov_exemplo_001")
if err != nil {
	return err
}
fmt.Println(prov.Name, prov.Type)
```

### Promotions.GetReview

Consulta os detalhes, estado de aprovação e conflitos de uma revisão (merge request) de promoção (v3+, Enterprise).

**Quando usar:** Use para acompanhar se uma promoção já foi aprovada e mesclada no provedor Git.

**Rota da API:** `GET /promotions/reviews/{reviewID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetReview(ctx context.Context, reviewID string) (*PromotionReview, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `reviewID` | `string` | Sim | UUID da revisão consultada. |

**Retorno:** `(*PromotionReview, *Response, error)`. Devolve o PromotionReview encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da revisão. |
| `Title` | `string` | Título da revisão. |
| `State` | `string` | Estado aberto ou fechado ("open" ou "closed"). |
| `ReviewState` | `string` | Andamento detalhado ("open", "changes_requested", "merged" ou "closed"). |
| `ReviewType` | `string` | Tipo de revisão do provedor (por exemplo, "gitlab"). |
| `EnvironmentName` | `string` | Nome do ambiente de promoção. |
| `BranchName` | `string` | Nome da branch Git da revisão. |
| `HeadCommitSHA` | `string` | SHA do commit mais recente na branch. |
| `RunCommitSHA` | `string` | SHA avaliado na última verificação. |
| `HasConflicts` | `bool` | Indica se há conflitos de merge no Git. |
| `RemoteError` | `string` | Código de erro de comunicação com o provedor, se houver. |
| `WebURL` | `string` | Link da revisão no navegador do provedor Git. |
| `Requester` | `*PromotionReviewUser` | Usuário que abriu a revisão. |
| `Approver` | `*PromotionReviewUser` | Usuário que aprovou a revisão, se houver. |
| `CreatedAt` | `string` | Data e hora de abertura. |
| `UpdatedAt` | `string` | Data e hora da última atualização. |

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
rev, _, err := client.Promotions.GetReview(ctx, "rev_exemplo_001")
if err != nil {
	return err
}
fmt.Println(rev.ReviewState, rev.HasConflicts)
```

### Promotions.GetSettings

Consulta as regras globais de permissão e aprovação exigidas para promoções na instância (Enterprise).

**Quando usar:** Use para verificar quem pode promover, aplicar e aprovar revisões.

**Rota da API:** `GET /promotions/settings` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) GetSettings(ctx context.Context) (*PromotionSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*PromotionSettings, *Response, error)`. Devolve PromotionSettings vigente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectEnvironments` | `*bool` | Habilita ambientes de promoção em nível de projeto. |
| `ReviewsEnabled` | `*bool` | Habilita fluxo de revisão por merge/pull request. |
| `RequireApproval` | `string` | Exigência de aprovação ("whenConfigured" ou "alwaysRequired"). |
| `WhoCanPromote` | `string` | Quem pode promover ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `WhoCanApply` | `string` | Quem pode aplicar ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `WhoCanApprove` | `string` | Quem pode aprovar revisões ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |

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
st, _, err := client.Promotions.GetSettings(ctx)
if err != nil {
	return err
}
fmt.Println(st.RequireApproval, st.WhoCanPromote)
```

### Promotions.ListEnvironments

Lista uma página de ambientes de promoção filtrados por escopo, direção ou provedor (Enterprise).

**Quando usar:** Use para listar os ambientes configurados na instância.

**Rota da API:** `GET /promotions/environments` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ListEnvironments(ctx context.Context, opts PromotionEnvironmentListOptions) (Page[PromotionEnvironment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Scope` | `string` | Não | Filtra por "instance" ou "projects". |
| `opts.Direction` | `string` | Não | Filtra por "apply" ou "promote". |
| `opts.ProviderID` | `string` | Não | Filtra pelo identificador do provedor Git. |

**Retorno:** `(Page[PromotionEnvironment], *Response, error)`. Devolve Page[PromotionEnvironment] com os ambientes e NextCursor.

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
page, _, err := client.Promotions.ListEnvironments(ctx, n8n.PromotionEnvironmentListOptions{Direction: "apply"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Promotions.ListProviderRepositories

Lista repositórios acessíveis através de um provedor Git/GitLab configurado (Enterprise).

**Quando usar:** Use ao configurar um ambiente para escolher o repositório remoto disponível.

**Rota da API:** `GET /promotions/providers/{providerID}/repositories` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ListProviderRepositories(ctx context.Context, providerID string, opts PromotionSearchOptions) (Page[PromotionRepository], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `providerID` | `string` | Sim | Identificador do provedor. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Search` | `string` | Não | Trecho de texto para filtrar repositórios ou branches. |

**Retorno:** `(Page[PromotionRepository], *Response, error)`. Devolve Page[PromotionRepository] com os repositórios encontrados.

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
page, _, err := client.Promotions.ListProviderRepositories(ctx, "prov_exemplo_001", n8n.PromotionSearchOptions{Search: "n8n"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Promotions.ListProviderRepositoryBranches

Lista branches de um repositório acessível pelo provedor Git/GitLab (Enterprise).

**Quando usar:** Use para selecionar a branch alvo ou base ao configurar um ambiente de promoção.

**Rota da API:** `GET /promotions/providers/{providerID}/repositories/{repositoryID}/branches` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ListProviderRepositoryBranches(ctx context.Context, providerID, repositoryID string, opts PromotionSearchOptions) (Page[PromotionBranch], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `providerID` | `string` | Sim | Identificador do provedor. |
| `repositoryID` | `string` | Sim | Identificador do repositório no provedor. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Search` | `string` | Não | Trecho de texto para filtrar repositórios ou branches. |

**Retorno:** `(Page[PromotionBranch], *Response, error)`. Devolve Page[PromotionBranch] com as branches encontradas.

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
page, _, err := client.Promotions.ListProviderRepositoryBranches(ctx, "prov_exemplo_001", "repo_exemplo_001", n8n.PromotionSearchOptions{Search: "main"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Promotions.ListProviders

Lista uma página dos provedores Git/GitLab configurados para promoções (Enterprise).

**Quando usar:** Use para consultar quais provedores já estão prontos para vincular a ambientes.

**Rota da API:** `GET /promotions/providers` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ListProviders(ctx context.Context, opts ListOptions) (Page[PromotionProvider], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[PromotionProvider], *Response, error)`. Devolve Page[PromotionProvider] com os provedores e NextCursor.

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
page, _, err := client.Promotions.ListProviders(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Promotions.ListReviews

Lista uma página de revisões de promoção filtradas por estado aberto ou fechado (v3+, Enterprise).

**Quando usar:** Use para exibir revisões pendentes de aprovação na esteira de entrega.

**Rota da API:** `GET /promotions/reviews` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) ListReviews(ctx context.Context, opts PromotionReviewListOptions) (Page[PromotionReview], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.State` | `string` | Não | Filtra revisões por "open" ou "closed". |

**Retorno:** `(Page[PromotionReview], *Response, error)`. Devolve Page[PromotionReview] com as revisões.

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
page, _, err := client.Promotions.ListReviews(ctx, n8n.PromotionReviewListOptions{State: "open"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Promotions.PromotePackage

Promove as mudanças da instância para o repositório Git do ambiente (Enterprise).

**Quando usar:** Use após Promotions.GetPromoteCheck para enviar as alterações para a branch ou abrir revisão.

**Rota da API:** `POST /promotions/environments/{environmentID}/promote` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) PromotePackage(ctx context.Context, environmentID string, in PromotionPromoteRequest, opts ...CallOption) (*PromotionPromoteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente de promoção. |
| `in.CommitMessage` | `string` | Sim | Mensagem de commit gravada no Git. |
| `in.ExpectedPreviewRevision` | `string` | Não | Token de revisão obtido na checagem prévia. |
| `in.ConfirmMissingDependencies` | `*bool` | Não | Confirma promover mesmo com dependências ausentes. |
| `in.Force` | `*bool` | Não | Força a promoção em nível de instância quando ligado. |
| `in.WorkflowIDs` | `[]string` | Não | Workflows selecionados em promoção de projeto. |
| `in.CredentialIDs` | `[]string` | Não | Credenciais selecionadas em promoção de projeto. |
| `in.FolderIDs` | `[]string` | Não | Pastas selecionadas em promoção de projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionPromoteResult, *Response, error)`. Devolve PromotionPromoteResult com status, commit criado e revisão opcional.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Desfecho ("promoted", "preview-changed" ou "missing-dependencies"). |
| `EnvironmentID` | `string` | UUID do ambiente. |
| `Git` | `*PromotionGitRef` | Branch e commit gerados quando Status é "promoted". |
| `Counts` | `*PromotionPromoteCounts` | Contadores de recursos promovidos. |
| `Review` | `*PromotionReviewRef` | Metadados do merge/pull request aberto quando revisões estão ativas. |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes. |
| `DependencyWarnings` | `[]PromotionDependencyWarning` | Avisos de dependências quando bloqueado por faltantes. |
| `Warnings` | `[]PromotionWarningLink` | Avisos não bloqueantes com link de ajuda. |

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
res, _, err := client.Promotions.PromotePackage(ctx, "env_exemplo_001", n8n.PromotionPromoteRequest{
	CommitMessage:           "Promover fluxo de cobrança",
	ExpectedPreviewRevision: "rev_exemplo_001",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Promotions.PromoteProjectSelection

Promove um conjunto selecionado de workflows, credenciais e pastas de um projeto (Enterprise).

**Quando usar:** Use quando quiser publicar no Git apenas recursos específicos de um projeto.

**Rota da API:** `POST /promotions/projects/{projectID}/promote` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) PromoteProjectSelection(ctx context.Context, projectID string, in PromotionPromoteRequest, opts ...CallOption) (*PromotionPromoteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `in.CommitMessage` | `string` | Sim | Mensagem de commit gravada no Git. |
| `in.ExpectedPreviewRevision` | `string` | Não | Token de revisão obtido na checagem prévia. |
| `in.ConfirmMissingDependencies` | `*bool` | Não | Confirma promover mesmo com dependências ausentes. |
| `in.Force` | `*bool` | Não | Força a promoção em nível de instância quando ligado. |
| `in.WorkflowIDs` | `[]string` | Não | Workflows selecionados em promoção de projeto. |
| `in.CredentialIDs` | `[]string` | Não | Credenciais selecionadas em promoção de projeto. |
| `in.FolderIDs` | `[]string` | Não | Pastas selecionadas em promoção de projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionPromoteResult, *Response, error)`. Devolve PromotionPromoteResult com o commit e os contadores promovidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Desfecho ("promoted", "preview-changed" ou "missing-dependencies"). |
| `EnvironmentID` | `string` | UUID do ambiente. |
| `Git` | `*PromotionGitRef` | Branch e commit gerados quando Status é "promoted". |
| `Counts` | `*PromotionPromoteCounts` | Contadores de recursos promovidos. |
| `Review` | `*PromotionReviewRef` | Metadados do merge/pull request aberto quando revisões estão ativas. |
| `MissingDependencies` | `[]PromotionMissingDependency` | Dependências ausentes. |
| `DependencyWarnings` | `[]PromotionDependencyWarning` | Avisos de dependências quando bloqueado por faltantes. |
| `Warnings` | `[]PromotionWarningLink` | Avisos não bloqueantes com link de ajuda. |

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
res, _, err := client.Promotions.PromoteProjectSelection(ctx, "proj_exemplo_001", n8n.PromotionPromoteRequest{
	CommitMessage: "Promover fluxo principal",
	WorkflowIDs:   []string{"wf_exemplo_001"},
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Promotions.RemoveProjectFromEnvironment

Desvincula um projeto de um ambiente de promoção (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para retirar um projeto do fluxo de promoção daquele ambiente.

**Rota da API:** `DELETE /promotions/environments/{environmentID}/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) RemoveProjectFromEnvironment(ctx context.Context, environmentID, projectID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente. |
| `projectID` | `string` | Sim | Identificador do projeto a desvincular. |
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
if _, err := client.Promotions.RemoveProjectFromEnvironment(ctx, "env_exemplo_001", "proj_exemplo_001"); err != nil {
	return err
}
```

### Promotions.UpdateEnvironment

Atualiza nome, remoto ou configurações de branch de um ambiente de promoção (Enterprise).

**Quando usar:** Use para trocar a branch alvo ou renomear um ambiente existente.

**Rota da API:** `PUT /promotions/environments/{environmentID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) UpdateEnvironment(ctx context.Context, environmentID string, in PromotionEnvironment, opts ...CallOption) (*PromotionEnvironment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `environmentID` | `string` | Sim | UUID do ambiente a atualizar. |
| `in.ID` | `string` | Não | UUID único do ambiente. |
| `in.Name` | `string` | Sim | Nome de exibição do ambiente. |
| `in.Scope` | `string` | Não | Escopo do ambiente ("instance" ou "projects"). |
| `in.Direction` | `string` | Não | Sentido do ambiente ("apply" ou "promote"). |
| `in.ProviderID` | `string` | Não | ID do provedor Git ao criar ou editar. |
| `in.Provider.ID` | `string` | Sim | Identificador único do provedor. |
| `in.Provider.Name` | `string` | Sim | Nome de exibição do provedor. |
| `in.Provider.Type` | `string` | Sim | Tipo do provedor ("git" ou "gitlab"). |
| `in.Provider.AuthType` | `string` | Sim | Método de autenticação ("ssh-key" ou "token"). |
| `in.Provider.Config.SchemaVersion` | `int` | Não | Versão do schema de configuração (1). |
| `in.Provider.Config.BaseURL` | `string` | Não | URL base customizada do GitLab, quando aplicável. |
| `in.Provider.Config.KeyType` | `string` | Não | Algoritmo da chave SSH ("ed25519" ou "rsa"). |
| `in.Provider.Config.PublicKey` | `string` | Não | Chave pública SSH gerada (material público). |
| `in.Provider.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.Provider.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `in.Remote.RemoteURL` | `string` | Sim | URL remota do repositório Git. |
| `in.Remote.RepositoryPath` | `string` | Não | Caminho do repositório dentro do provedor. |
| `in.Remote.SchemaVersion` | `int` | Sim | Versão do schema (1). |
| `in.Settings.BranchName` | `string` | Não | Branch alvo para ambientes do tipo "apply". |
| `in.Settings.BaseBranchName` | `string` | Não | Branch base para ambientes do tipo "promote". |
| `in.Settings.CreateBranchOnPromotion` | `*bool` | Não | Quando ligado, cria uma nova branch a cada promoção. |
| `in.Settings.SchemaVersion` | `int` | Sim | Versão do schema de configuração (1). |
| `in.Projects.ID` | `string` | Sim | Identificador do recurso. |
| `in.Projects.Name` | `string` | Sim | Nome de exibição do recurso. |
| `in.Checkout.HasCheckout` | `bool` | Sim | Indica se existe checkout local. |
| `in.Checkout.MatchesEnvironment` | `bool` | Sim | Indica se o checkout corresponde ao remoto configurado. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última atualização. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionEnvironment, *Response, error)`. Devolve o PromotionEnvironment atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único do ambiente. |
| `Name` | `string` | Nome de exibição do ambiente. |
| `Scope` | `string` | Escopo do ambiente ("instance" ou "projects"). |
| `Direction` | `string` | Sentido do ambiente ("apply" ou "promote"). |
| `ProviderID` | `string` | ID do provedor Git ao criar ou editar. |
| `Provider` | `*PromotionProvider` | Metadados do provedor Git vinculado. |
| `Remote` | `PromotionRemote` | Configuração da URL remota Git. |
| `Settings` | `PromotionEnvironmentSettings` | Configurações de branch e versão de schema. |
| `Projects` | `[]PromotionNamedRef` | Projetos vinculados ao ambiente. |
| `Checkout` | `*PromotionEnvironmentCheckout` | Estado do checkout Git local. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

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
env, _, err := client.Promotions.UpdateEnvironment(ctx, "env_exemplo_001", n8n.PromotionEnvironment{
	Name:     "Produção Principal",
	Remote:   n8n.PromotionRemote{RemoteURL: "git@example.com:org/n8n-prod.git", SchemaVersion: 1},
	Settings: n8n.PromotionEnvironmentSettings{BranchName: "main", SchemaVersion: 1},
})
if err != nil {
	return err
}
fmt.Println(env.Name)
```

### Promotions.UpdateProvider

Atualiza nome, credenciais ou URL base de um provedor Git/GitLab de promoções (Enterprise).

**Quando usar:** Use para rotacionar o token de acesso do provedor Git sem recriar os ambientes.

**Rota da API:** `PUT /promotions/providers/{providerID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) UpdateProvider(ctx context.Context, providerID string, in PromotionProviderUpdate, opts ...CallOption) (*PromotionProvider, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `providerID` | `string` | Sim | Identificador do provedor a atualizar. |
| `in.Name` | `string` | Não | Novo nome de exibição. |
| `in.Auth.AuthType` | `string` | Sim | Método de autenticação ("ssh-key" ou "token"). |
| `in.Auth.KeyType` | `string` | Não | Algoritmo da chave SSH ("ed25519" ou "rsa"). |
| `in.Auth.Username` | `string` | Não | Usuário Git quando AuthType é "token". |
| `in.Auth.Password` | `Secret` | Não | Token ou senha Git protegido em Secret. |
| `in.Config.SchemaVersion` | `int` | Não | Versão do schema de configuração (1). |
| `in.Config.BaseURL` | `string` | Não | URL base customizada do GitLab, quando aplicável. |
| `in.Config.KeyType` | `string` | Não | Algoritmo da chave SSH ("ed25519" ou "rsa"). |
| `in.Config.PublicKey` | `string` | Não | Chave pública SSH gerada (material público). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionProvider, *Response, error)`. Devolve o PromotionProvider atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do provedor. |
| `Name` | `string` | Nome de exibição do provedor. |
| `Type` | `string` | Tipo do provedor ("git" ou "gitlab"). |
| `AuthType` | `string` | Método de autenticação ("ssh-key" ou "token"). |
| `Config` | `*PromotionProviderConfig` | Configurações específicas do provedor. |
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
prov, _, err := client.Promotions.UpdateProvider(ctx, "prov_exemplo_001", n8n.PromotionProviderUpdate{
	Name: "GitLab Interno",
})
if err != nil {
	return err
}
fmt.Println(prov.Name)
```

### Promotions.UpdateSettings

Atualiza as configurações globais de permissões e aprovação de promoções da instância (Enterprise).

**Quando usar:** Use para habilitar revisões obrigatórias ou restringir quem pode aplicar em produção.

**Rota da API:** `PATCH /promotions/settings` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PromotionsService) UpdateSettings(ctx context.Context, in PromotionSettings, opts ...CallOption) (*PromotionSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ProjectEnvironments` | `*bool` | Não | Habilita ambientes de promoção em nível de projeto. |
| `in.ReviewsEnabled` | `*bool` | Não | Habilita fluxo de revisão por merge/pull request. |
| `in.RequireApproval` | `string` | Não | Exigência de aprovação ("whenConfigured" ou "alwaysRequired"). |
| `in.WhoCanPromote` | `string` | Não | Quem pode promover ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `in.WhoCanApply` | `string` | Não | Quem pode aplicar ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `in.WhoCanApprove` | `string` | Não | Quem pode aprovar revisões ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PromotionSettings, *Response, error)`. Devolve PromotionSettings atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectEnvironments` | `*bool` | Habilita ambientes de promoção em nível de projeto. |
| `ReviewsEnabled` | `*bool` | Habilita fluxo de revisão por merge/pull request. |
| `RequireApproval` | `string` | Exigência de aprovação ("whenConfigured" ou "alwaysRequired"). |
| `WhoCanPromote` | `string` | Quem pode promover ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `WhoCanApply` | `string` | Quem pode aplicar ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |
| `WhoCanApprove` | `string` | Quem pode aprovar revisões ("instanceAdmins", "projectAdmins" ou "projectAdminsAndEditors"). |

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
enabled := true
st, _, err := client.Promotions.UpdateSettings(ctx, n8n.PromotionSettings{
	ReviewsEnabled:  &enabled,
	RequireApproval: "alwaysRequired",
	WhoCanApply:     "instanceAdmins",
})
if err != nil {
	return err
}
fmt.Println(st.RequireApproval)
```

