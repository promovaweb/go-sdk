# ExecutionLimits (n8n SDK para Go)

Configuração de limites e consulta de consumo de execuções por instância, projeto, política e escopo padrão (v3+, Enterprise).

### ExecutionLimits.AssignPolicyProjects

Vincula um ou mais projetos a uma política de limite de execuções (v3+, Enterprise).

**Quando usar:** Use para aplicar a mesma cota de execuções a um conjunto de projetos.

**Rota da API:** `POST /execution-limits/policies/{policyID}/projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) AssignPolicyProjects(ctx context.Context, policyID string, in ExecutionLimitPolicyProjectsRequest, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política de limite de execuções. |
| `in.ProjectIDs` | `[]string` | Sim | Identificadores dos projetos atribuídos à política. |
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
if _, err := client.ExecutionLimits.AssignPolicyProjects(ctx, "pol_exemplo_001", n8n.ExecutionLimitPolicyProjectsRequest{
	ProjectIDs: []string{"proj_exemplo_001"},
}); err != nil {
	return err
}
```

### ExecutionLimits.CreatePolicy

Cria uma política reutilizável de limite de execuções por período (v3+, Enterprise).

**Quando usar:** Use para padronizar cotas diárias, semanais ou mensais aplicadas a vários projetos.

**Rota da API:** `POST /execution-limits/policies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) CreatePolicy(ctx context.Context, in ExecutionLimitPolicy, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | UUID único da política. |
| `in.Name` | `string` | Sim | Nome de exibição da política. |
| `in.MaxExecutions.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.MaxExecutions.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.MaxExecutions.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.PeriodUnit` | `string` | Sim | Unidade da janela de cota ("day", "week" ou "month"). |
| `in.ProjectCount` | `int` | Não | Quantidade de projetos atualmente vinculados. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*ExecutionLimitPolicy, *Response, error)`. Devolve a ExecutionLimitPolicy criada com UUID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da política. |
| `Name` | `string` | Nome de exibição da política. |
| `MaxExecutions` | `Nullable[int]` | Teto de execuções no período (null significa ilimitado). |
| `PeriodUnit` | `string` | Unidade da janela de cota ("day", "week" ou "month"). |
| `ProjectCount` | `int` | Quantidade de projetos atualmente vinculados. |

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
pol, _, err := client.ExecutionLimits.CreatePolicy(ctx, n8n.ExecutionLimitPolicy{
	Name:          "Plano Padrão",
	MaxExecutions: n8n.Value(10000),
	PeriodUnit:    "month",
})
if err != nil {
	return err
}
fmt.Println(pol.ID)
```

### ExecutionLimits.DeletePolicy

Exclui permanentemente uma política de limite de execuções (v3+, Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover uma política de cota descontinuada.

**Rota da API:** `DELETE /execution-limits/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) DeletePolicy(ctx context.Context, policyID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política a excluir. |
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
if _, err := client.ExecutionLimits.DeletePolicy(ctx, "pol_exemplo_001"); err != nil {
	return err
}
```

### ExecutionLimits.DeleteProjectLimit

Remove a sobrescrita de limite de execuções configurada em um projeto (v3+, Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para devolver o projeto ao comportamento sem limite próprio.

**Rota da API:** `DELETE /execution-limits/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) DeleteProjectLimit(ctx context.Context, projectID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto alvo. |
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
if _, err := client.ExecutionLimits.DeleteProjectLimit(ctx, "proj_exemplo_001"); err != nil {
	return err
}
```

### ExecutionLimits.DuplicatePolicy

Cria uma cópia de uma política de limite de execuções existente com novo nome (v3+, Enterprise).

**Quando usar:** Use para derivar uma nova faixa de cota a partir de uma política já configurada.

**Rota da API:** `POST /execution-limits/policies/{policyID}/duplicate` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) DuplicatePolicy(ctx context.Context, policyID string, in ExecutionLimitPolicyDuplicateRequest, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política de origem. |
| `in.Name` | `string` | Sim | Nome da nova cópia da política. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*ExecutionLimitPolicy, *Response, error)`. Devolve a nova ExecutionLimitPolicy duplicada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da política. |
| `Name` | `string` | Nome de exibição da política. |
| `MaxExecutions` | `Nullable[int]` | Teto de execuções no período (null significa ilimitado). |
| `PeriodUnit` | `string` | Unidade da janela de cota ("day", "week" ou "month"). |
| `ProjectCount` | `int` | Quantidade de projetos atualmente vinculados. |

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
pol, _, err := client.ExecutionLimits.DuplicatePolicy(ctx, "pol_exemplo_001", n8n.ExecutionLimitPolicyDuplicateRequest{
	Name: "Plano Padrão Cópia",
})
if err != nil {
	return err
}
fmt.Println(pol.ID)
```

### ExecutionLimits.GetInstanceLimit

Consulta o limite global de execuções configurado na instância n8n (v3+, Enterprise).

**Quando usar:** Use para conferir o teto global vigente e a janela de período.

**Rota da API:** `GET /execution-limits/instance` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) GetInstanceLimit(ctx context.Context) (*InstanceExecutionLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*InstanceExecutionLimit, *Response, error)`. Devolve InstanceExecutionLimit com o limite máximo e unidade de período.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxExecutions` | `Nullable[int]` | Máximo de execuções no período (null para ilimitado). |
| `PeriodUnit` | `string` | Janela de cota ("day", "week" ou "month"). |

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
lim, _, err := client.ExecutionLimits.GetInstanceLimit(ctx)
if err != nil {
	return err
}
fmt.Println(lim.PeriodUnit, lim.MaxExecutions.Val)
```

### ExecutionLimits.GetInstanceUsage

Consulta o consumo atual da cota global de execuções da instância (v3+, Enterprise).

**Quando usar:** Use em painéis de monitoramento para alertar antes de atingir o limite global.

**Rota da API:** `GET /execution-limits/instance/usage` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) GetInstanceUsage(ctx context.Context) (*ExecutionLimitUsage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*ExecutionLimitUsage, *Response, error)`. Devolve ExecutionLimitUsage com consumo, saldo restante e data de reset.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectID` | `string` | Identificador do projeto (vazio no uso global da instância). |
| `Source` | `string` | Origem do limite no projeto ("none", "project" ou "policy"). |
| `PolicyID` | `string` | UUID da política quando Source é "policy". |
| `PolicyName` | `string` | Nome da política quando Source é "policy". |
| `MaxExecutions` | `*int` | Teto de execuções configurado, quando existe. |
| `WorkflowExecutions` | `*int` | Quantidade de execuções já consumidas no período. |
| `Remaining` | `*int` | Saldo restante de execuções no período. |
| `PeriodUnit` | `string` | Janela de cota ("day", "week", "month" ou vazio). |
| `PeriodStart` | `string` | Data de início do período atual (AAAA-MM-DD). |
| `ResetsAt` | `*time.Time` | Data e hora em que a cota será reiniciada. |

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
usage, _, err := client.ExecutionLimits.GetInstanceUsage(ctx)
if err != nil {
	return err
}
fmt.Println(usage.PeriodStart, usage.Remaining != nil)
```

### ExecutionLimits.GetPolicy

Busca os detalhes de uma política de limite de execuções pelo UUID (v3+, Enterprise).

**Quando usar:** Use para inspecionar o limite, o período e quantos projetos usam a política.

**Rota da API:** `GET /execution-limits/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) GetPolicy(ctx context.Context, policyID string) (*ExecutionLimitPolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política consultada. |

**Retorno:** `(*ExecutionLimitPolicy, *Response, error)`. Devolve a ExecutionLimitPolicy encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da política. |
| `Name` | `string` | Nome de exibição da política. |
| `MaxExecutions` | `Nullable[int]` | Teto de execuções no período (null significa ilimitado). |
| `PeriodUnit` | `string` | Unidade da janela de cota ("day", "week" ou "month"). |
| `ProjectCount` | `int` | Quantidade de projetos atualmente vinculados. |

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
pol, _, err := client.ExecutionLimits.GetPolicy(ctx, "pol_exemplo_001")
if err != nil {
	return err
}
fmt.Println(pol.Name, pol.ProjectCount)
```

### ExecutionLimits.GetProjectLimit

Consulta se um projeto usa limite próprio, política vinculada ou nenhum limite (v3+, Enterprise).

**Quando usar:** Use antes de alterar a cota de um projeto.

**Rota da API:** `GET /execution-limits/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) GetProjectLimit(ctx context.Context, projectID string) (*ProjectExecutionLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto consultado. |

**Retorno:** `(*ProjectExecutionLimit, *Response, error)`. Devolve ProjectExecutionLimit com a origem e valores vigentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Source` | `string` | Origem do limite ("none", "project" ou "policy"). |
| `PolicyID` | `string` | UUID da política quando Source é "policy". |
| `PolicyName` | `string` | Nome da política vinculada. |
| `MaxExecutions` | `Nullable[int]` | Teto próprio do projeto quando Source é "project". |
| `PeriodUnit` | `string` | Janela de cota quando Source é "project". |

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
lim, _, err := client.ExecutionLimits.GetProjectLimit(ctx, "proj_exemplo_001")
if err != nil {
	return err
}
fmt.Println(lim.Source, lim.PolicyName)
```

### ExecutionLimits.GetProjectUsage

Consulta o consumo atual da cota de execuções de um projeto específico (v3+, Enterprise).

**Quando usar:** Use para monitorar o uso individual de um cliente ou departamento.

**Rota da API:** `GET /execution-limits/projects/{projectID}/usage` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) GetProjectUsage(ctx context.Context, projectID string) (*ExecutionLimitUsage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto consultado. |

**Retorno:** `(*ExecutionLimitUsage, *Response, error)`. Devolve ExecutionLimitUsage do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectID` | `string` | Identificador do projeto (vazio no uso global da instância). |
| `Source` | `string` | Origem do limite no projeto ("none", "project" ou "policy"). |
| `PolicyID` | `string` | UUID da política quando Source é "policy". |
| `PolicyName` | `string` | Nome da política quando Source é "policy". |
| `MaxExecutions` | `*int` | Teto de execuções configurado, quando existe. |
| `WorkflowExecutions` | `*int` | Quantidade de execuções já consumidas no período. |
| `Remaining` | `*int` | Saldo restante de execuções no período. |
| `PeriodUnit` | `string` | Janela de cota ("day", "week", "month" ou vazio). |
| `PeriodStart` | `string` | Data de início do período atual (AAAA-MM-DD). |
| `ResetsAt` | `*time.Time` | Data e hora em que a cota será reiniciada. |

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
usage, _, err := client.ExecutionLimits.GetProjectUsage(ctx, "proj_exemplo_001")
if err != nil {
	return err
}
fmt.Println(usage.ProjectID, usage.Source)
```

### ExecutionLimits.GetScopePolicy

Consulta a política de limite padrão aplicada automaticamente a um escopo ("newProjects" ou "personalProjects") (v3+, Enterprise).

**Quando usar:** Use para verificar qual cota padrão projetos novos ou pessoais recebem.

**Rota da API:** `GET /execution-limits/scopes/{scope}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) GetScopePolicy(ctx context.Context, scope string) (*ExecutionLimitScopePolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `scope` | `string` | Sim | Escopo consultado ("newProjects" ou "personalProjects"). |

**Retorno:** `(*ExecutionLimitScopePolicy, *Response, error)`. Devolve ExecutionLimitScopePolicy com o UUID e nome da política padrão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PolicyID` | `Nullable[string]` | UUID da política padrão atribuída (ou null para limpar). |
| `PolicyName` | `string` | Nome de exibição da política atribuída. |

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
sp, _, err := client.ExecutionLimits.GetScopePolicy(ctx, "newProjects")
if err != nil {
	return err
}
fmt.Println(sp.PolicyName)
```

### ExecutionLimits.ListPolicies

Lista uma página de políticas de limite de execuções cadastradas (v3+, Enterprise).

**Quando usar:** Use para exibir todas as políticas de cota disponíveis na instância.

**Rota da API:** `GET /execution-limits/policies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) ListPolicies(ctx context.Context, opts ListOptions) (Page[ExecutionLimitPolicy], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[ExecutionLimitPolicy], *Response, error)`. Devolve Page[ExecutionLimitPolicy] com as políticas e NextCursor.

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
page, _, err := client.ExecutionLimits.ListPolicies(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### ExecutionLimits.ListPolicyProjects

Lista uma página dos projetos atualmente vinculados a uma política de limite (v3+, Enterprise).

**Quando usar:** Use para conferir quais projetos serão afetados antes de editar ou apagar uma política.

**Rota da API:** `GET /execution-limits/policies/{policyID}/projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) ListPolicyProjects(ctx context.Context, policyID string, opts ListOptions) (Page[ExecutionLimitPolicyProject], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política consultada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[ExecutionLimitPolicyProject], *Response, error)`. Devolve Page[ExecutionLimitPolicyProject] com os projetos vinculados.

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
page, _, err := client.ExecutionLimits.ListPolicyProjects(ctx, "pol_exemplo_001", n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### ExecutionLimits.ListProjectUsage

Lista uma página com o consumo de cota de execuções de todos os projetos (v3+, Enterprise).

**Quando usar:** Use em relatórios consolidados de consumo por equipe.

**Rota da API:** `GET /execution-limits/projects/usage` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) ListProjectUsage(ctx context.Context, opts ListOptions) (Page[ExecutionLimitUsage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[ExecutionLimitUsage], *Response, error)`. Devolve Page[ExecutionLimitUsage] com o uso de cada projeto.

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
page, _, err := client.ExecutionLimits.ListProjectUsage(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### ExecutionLimits.PutInstanceLimit

Define ou remove o limite global de execuções da instância (v3+, Enterprise).

**Quando usar:** Use para ajustar o teto mensal, semanal ou diário da instância inteira.

**Rota da API:** `PUT /execution-limits/instance` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) PutInstanceLimit(ctx context.Context, in InstanceExecutionLimit, opts ...CallOption) (*InstanceExecutionLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.MaxExecutions.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.MaxExecutions.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.MaxExecutions.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.PeriodUnit` | `string` | Sim | Janela de cota ("day", "week" ou "month"). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*InstanceExecutionLimit, *Response, error)`. Devolve InstanceExecutionLimit salvo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxExecutions` | `Nullable[int]` | Máximo de execuções no período (null para ilimitado). |
| `PeriodUnit` | `string` | Janela de cota ("day", "week" ou "month"). |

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
lim, _, err := client.ExecutionLimits.PutInstanceLimit(ctx, n8n.InstanceExecutionLimit{
	MaxExecutions: n8n.Value(100000),
	PeriodUnit:    "month",
})
if err != nil {
	return err
}
fmt.Println(lim.PeriodUnit)
```

### ExecutionLimits.PutProjectLimit

Configura um limite próprio para um projeto ou vincula o projeto a uma política existente (v3+, Enterprise).

**Quando usar:** Use para conceder uma cota diferenciada a um projeto específico.

**Rota da API:** `PUT /execution-limits/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) PutProjectLimit(ctx context.Context, projectID string, in ProjectExecutionLimit, opts ...CallOption) (*ProjectExecutionLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto alvo. |
| `in.Source` | `string` | Sim | Origem do limite ("none", "project" ou "policy"). |
| `in.PolicyID` | `string` | Não | UUID da política quando Source é "policy". |
| `in.PolicyName` | `string` | Não | Nome da política vinculada. |
| `in.MaxExecutions.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.MaxExecutions.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.MaxExecutions.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.PeriodUnit` | `string` | Não | Janela de cota quando Source é "project". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*ProjectExecutionLimit, *Response, error)`. Devolve ProjectExecutionLimit salvo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Source` | `string` | Origem do limite ("none", "project" ou "policy"). |
| `PolicyID` | `string` | UUID da política quando Source é "policy". |
| `PolicyName` | `string` | Nome da política vinculada. |
| `MaxExecutions` | `Nullable[int]` | Teto próprio do projeto quando Source é "project". |
| `PeriodUnit` | `string` | Janela de cota quando Source é "project". |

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
lim, _, err := client.ExecutionLimits.PutProjectLimit(ctx, "proj_exemplo_001", n8n.ProjectExecutionLimit{
	Source:        "project",
	MaxExecutions: n8n.Value(5000),
	PeriodUnit:    "month",
})
if err != nil {
	return err
}
fmt.Println(lim.Source)
```

### ExecutionLimits.PutScopePolicy

Define ou limpa a política padrão de limite aplicada ao escopo "newProjects" ou "personalProjects" (v3+, Enterprise).

**Quando usar:** Use para garantir que todo novo projeto já nasça com uma cota controlada.

**Rota da API:** `PUT /execution-limits/scopes/{scope}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) PutScopePolicy(ctx context.Context, scope string, in ExecutionLimitScopePolicy, opts ...CallOption) (*ExecutionLimitScopePolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `scope` | `string` | Sim | Escopo alvo ("newProjects" ou "personalProjects"). |
| `in.PolicyID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.PolicyID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.PolicyID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.PolicyName` | `string` | Não | Nome de exibição da política atribuída. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*ExecutionLimitScopePolicy, *Response, error)`. Devolve ExecutionLimitScopePolicy salvo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PolicyID` | `Nullable[string]` | UUID da política padrão atribuída (ou null para limpar). |
| `PolicyName` | `string` | Nome de exibição da política atribuída. |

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
sp, _, err := client.ExecutionLimits.PutScopePolicy(ctx, "newProjects", n8n.ExecutionLimitScopePolicy{
	PolicyID: n8n.Value("pol_exemplo_001"),
})
if err != nil {
	return err
}
fmt.Println(sp.PolicyName)
```

### ExecutionLimits.UnassignPolicyProjects

Desvincula um ou mais projetos de uma política de limite de execuções (v3+, Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use ao retirar projetos de uma política antes de realocá-los ou apagá-la.

**Rota da API:** `DELETE /execution-limits/policies/{policyID}/projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) UnassignPolicyProjects(ctx context.Context, policyID string, projectIDs []string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política. |
| `projectIDs` | `[]string` | Sim | Lista de IDs de projetos a desvincular. |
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
if _, err := client.ExecutionLimits.UnassignPolicyProjects(ctx, "pol_exemplo_001", []string{"proj_exemplo_001"}); err != nil {
	return err
}
```

### ExecutionLimits.UpdatePolicy

Atualiza nome, limite máximo ou período de uma política de limite de execuções (v3+, Enterprise).

**Quando usar:** Use para reajustar a cota de todos os projetos ligados à política de uma vez.

**Rota da API:** `PATCH /execution-limits/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ExecutionLimitsService) UpdatePolicy(ctx context.Context, policyID string, in ExecutionLimitPolicy, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | UUID da política a atualizar. |
| `in.ID` | `string` | Não | UUID único da política. |
| `in.Name` | `string` | Sim | Nome de exibição da política. |
| `in.MaxExecutions.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.MaxExecutions.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.MaxExecutions.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.PeriodUnit` | `string` | Sim | Unidade da janela de cota ("day", "week" ou "month"). |
| `in.ProjectCount` | `int` | Não | Quantidade de projetos atualmente vinculados. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*ExecutionLimitPolicy, *Response, error)`. Devolve a ExecutionLimitPolicy atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da política. |
| `Name` | `string` | Nome de exibição da política. |
| `MaxExecutions` | `Nullable[int]` | Teto de execuções no período (null significa ilimitado). |
| `PeriodUnit` | `string` | Unidade da janela de cota ("day", "week" ou "month"). |
| `ProjectCount` | `int` | Quantidade de projetos atualmente vinculados. |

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
pol, _, err := client.ExecutionLimits.UpdatePolicy(ctx, "pol_exemplo_001", n8n.ExecutionLimitPolicy{
	Name:          "Plano Crescimento",
	MaxExecutions: n8n.Value(25000),
	PeriodUnit:    "month",
})
if err != nil {
	return err
}
fmt.Println(pol.Name)
```

