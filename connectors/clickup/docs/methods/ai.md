# AI (ClickUp SDK para Go)

Gerencia assistentes de IA (Brain), prompts e execuções automatizadas no workspace do ClickUp.

### AI.CreateSkill

Cria uma nova habilidade de inteligência artificial no espaço de trabalho com nome, instruções em Markdown e opções de categoria ou hierarquia.

**Quando usar:** Use para publicar instruções reutilizáveis que orientam agentes e recursos de IA do ClickUp em rotinas da equipe.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/ai/skills`

```go
func (s *AIService) CreateSkill(ctx context.Context, workspaceID string, req AICreateSkillRequest) (AICreateSkillResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `string` | Não | Nome exibido para a habilidade. |
| `req.Instructions` | `string` | Não | Instruções completas da habilidade escritas em Markdown. |
| `req.Summary` | `*string` | Não | Resumo curto explicando o que a habilidade faz; fica vazio se omitido. |
| `req.Category` | `*string` | Não | Categoria da habilidade de nível principal, correspondendo ao nome de uma opção da lista de categorias do workspace. |
| `req.Status` | `*string` | Não | Estado inicial da habilidade, como rascunho visível apenas ao autor ou ativa para uso compartilhado. |
| `req.ParentID` | `*StringID` | Não | Identificador da habilidade pai para criar uma sub-habilidade direta; omitido para criar no nível principal. |

**Retorno:** `(AICreateSkillResponse, *Response, error)`. Os dados completos da habilidade recém-criada, incluindo identificador, versão, status e sub-habilidades, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `AICreateSkillResponseData` | Dados completos da habilidade criada ou recuperada. |

**Erros para tratar:**

- `ErrBadRequest`: Algum campo obrigatório está ausente ou inválido. Verifique o nome, as instruções e a categoria escolhida.
- `ErrUnauthorized`: O token não foi aceito pela API. Confira a credencial configurada.
- `ErrForbidden`: A conta não tem permissão para criar habilidades de IA neste espaço de trabalho. Verifique o plano e o papel do usuário.
- `ErrWriteResponseUnreadable`: O servidor aceitou a criação, mas a resposta não pôde ser lida. Liste as habilidades antes de tentar criar outra para evitar duplicidade.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
summary := "Padroniza respostas de suporte técnico."
res, _, err := client.AI.CreateSkill(ctx, "90123456", clickup.AICreateSkillRequest{
	Name:         "Triagem de Suporte",
	Instructions: "Responda de forma objetiva e peça o número do chamado.",
	Summary:      &summary,
})
if err != nil {
	return err
}
fmt.Println(res.Data.ID, res.Data.Name)
```

### AI.DeleteSkill

Exclui permanentemente uma habilidade de inteligência artificial do espaço de trabalho. Essa remoção não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use quando uma habilidade de IA ficou obsoleta e deve ser removida em definitivo para não ser mais carregada pelos agentes.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}`

```go
func (s *AIService) DeleteSkill(ctx context.Context, workspaceID string, skillID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `skillID` | `string` | Sim | Identificador único da habilidade de IA que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando a exclusão definitiva da habilidade.

**Erros para tratar:**

- `ErrUnauthorized`: A credencial enviada não é válida. Revise o token antes de tentar novamente.
- `ErrForbidden`: A conta não tem permissão para excluir esta habilidade. Confirme se você é o criador ou administrador.
- `ErrNotFound`: A habilidade informada não existe ou já foi removida. Confira o identificador.
- `ErrWriteResponseUnreadable`: O servidor aceitou a exclusão, mas a resposta não pôde ser lida. Consulte a habilidade para confirmar se ela foi removida.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.AI.DeleteSkill(ctx, "90123456", "skill_abc123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### AI.GetCreditUsage

Obtém o resumo mensal de consumo de créditos de inteligência artificial do espaço de trabalho, com totais em créditos e em dólares.

**Quando usar:** Use para acompanhar o gasto mensal de IA, conferir quais recursos entram na contabilização e monitorar o orçamento do time.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/ai_credit_usage`

```go
func (s *AIService) GetCreditUsage(ctx context.Context, workspaceID string, opts *AIGetCreditUsageOptions) (AIGetCreditUsageResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Month` | `string` | Não | Mês de referência do relatório no formato ano e mês em UTC. |

**Retorno:** `(AIGetCreditUsageResponse, *Response, error)`. O período apurado, os recursos cobertos, a taxa de conversão, os totais consumidos e o link para o detalhamento por linha, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `AIGetCreditUsageResponseData` | Resumo de período, escopo, unidades, totais e links do relatório de créditos. |

**Erros para tratar:**

- `ErrBadRequest`: O mês informado não está no formato aceito pela API. Revise o filtro de período enviado.
- `ErrUnauthorized`: Token ausente ou inválido. Verifique a autenticação do cliente.
- `ErrForbidden`: A conta não tem permissão para consultar o consumo de créditos de IA deste espaço de trabalho.
- `ErrRateLimited`: Limite de chamadas excedido. Aguarde antes de consultar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.AI.GetCreditUsage(ctx, "90123456", &clickup.AIGetCreditUsageOptions{Month: "2026-10"})
if err != nil {
	return err
}
fmt.Println(res.Data.Period.Month, res.Data.Totals.Credits, res.Data.Totals.AmountUsd)
```

### AI.GetSkill

Busca os detalhes completos de uma habilidade de inteligência artificial, incluindo suas instruções em Markdown, sub-habilidades e arquivos anexados.

**Quando usar:** Use quando precisar ler o conteúdo integral de uma habilidade específica antes de editá-la ou sincronizá-la com outro sistema.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}`

```go
func (s *AIService) GetSkill(ctx context.Context, workspaceID string, skillID string) (AICreateSkillResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `skillID` | `string` | Sim | Identificador único da habilidade de IA que será consultada. |

**Retorno:** `(AICreateSkillResponse, *Response, error)`. Os dados completos da habilidade encontrada, com instruções, metadados de versão, sub-habilidades diretas e arquivos disponíveis, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `AICreateSkillResponseData` | Dados completos da habilidade criada ou recuperada. |

**Erros para tratar:**

- `ErrUnauthorized`: A credencial informada não foi aceita. Revise o token configurado.
- `ErrForbidden`: A conta não tem permissão para ler esta habilidade, por exemplo quando ela ainda está em rascunho de outra pessoa.
- `ErrNotFound`: Nenhuma habilidade foi encontrada com o identificador informado.
- `ErrRateLimited`: A cota temporária de requisições foi atingida. Espere um momento antes de repetir.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.AI.GetSkill(ctx, "90123456", "skill_abc123")
if err != nil {
	return err
}
fmt.Println(res.Data.Name, res.Data.VersionID)
```

### AI.ListCreditUsageRows

Lista, de forma paginada, o detalhamento de consumo de créditos de IA quebrado por recurso, usuário e agente.

**Quando usar:** Use para identificar quais pessoas, agentes ou funcionalidades estão consumindo mais créditos em um determinado mês.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/ai_credit_usage/rows`

```go
func (s *AIService) ListCreditUsageRows(ctx context.Context, workspaceID string, opts *AIListCreditUsageRowsOptions) (AIListCreditUsageRowsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Month` | `string` | Não | Mês calendário em UTC a consultar. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de linhas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de linhas retornadas por página. |

**Retorno:** `(AIListCreditUsageRowsResponse, *Response, error)`. Uma página de linhas de consumo com recurso, usuário, agente, créditos gastos, valor em dólares e cursor da próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página, ou vazio ao chegar ao fim. |
| `Data` | `[]AIListCreditUsageRowsResponseDataItem` | Linhas detalhadas de consumo por recurso, usuário e agente. |

**Erros para tratar:**

- `ErrBadRequest`: Os filtros de mês, limite ou cursor enviados são inválidos. Revise os parâmetros da consulta.
- `ErrUnauthorized`: A API recusou a autenticação. Verifique se o token é válido.
- `ErrForbidden`: A conta autenticada não pode acessar o relatório detalhado de créditos de IA.
- `ErrRateLimited`: Limite de chamadas atingido. Aguarde o intervalo informado antes de continuar a leitura.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.AI.ListCreditUsageRows(ctx, "90123456", &clickup.AIListCreditUsageRowsOptions{Month: "2026-10", Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### AI.ListSkills

Lista, de forma paginada, as habilidades de inteligência artificial do espaço de trabalho, com filtros opcionais por status, categoria, criador ou texto.

**Quando usar:** Use para montar um catálogo das habilidades disponíveis no espaço de trabalho ou localizar uma habilidade específica pelo nome.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/ai/skills`

```go
func (s *AIService) ListSkills(ctx context.Context, workspaceID string, opts *AIListSkillsOptions) (AIListSkillsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de habilidades. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de habilidades retornadas por página. |
| `opts.Status` | `string` | Não | Filtra habilidades pelo estado atual. |
| `opts.Category` | `string` | Não | Filtra habilidades pela categoria informada. |
| `opts.CreatorID` | `string` | Não | Filtra habilidades criadas pelo usuário com este identificador. |
| `opts.Query` | `string` | Não | Termo de busca textual para localizar habilidades. |

**Retorno:** `(AIListSkillsResponse, *Response, error)`. Uma página com o resumo de cada habilidade encontrada e o cursor para continuar a paginação, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio ao concluir a listagem. |
| `Data` | `[]AIListSkillsResponseDataItem` | Lista resumida das habilidades encontradas. |

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Confirme se o token configurado está ativo.
- `ErrForbidden`: A conta não tem acesso às habilidades de IA deste espaço de trabalho.
- `ErrRateLimited`: Muitas requisições em sequência. Aguarde antes de buscar a próxima página.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.AI.ListSkills(ctx, "90123456", &clickup.AIListSkillsOptions{Status: "active", Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### AI.UpdateSkill

Atualiza campos de uma habilidade de inteligência artificial existente, como nome, instruções em Markdown, resumo, categoria ou status.

**Quando usar:** Use para revisar o texto de instruções de uma habilidade ou promover um rascunho para o estado ativo.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}`

```go
func (s *AIService) UpdateSkill(ctx context.Context, workspaceID string, skillID string, req AIUpdateSkillRequest) (AICreateSkillResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `skillID` | `string` | Sim | Identificador único da habilidade de IA que será atualizada. |
| `req.Name` | `*string` | Não | Novo nome da habilidade. |
| `req.Instructions` | `*string` | Não | Novas instruções em Markdown, substituindo integralmente o conteúdo anterior. |
| `req.Summary` | `*string` | Não | Novo resumo curto da habilidade; enviar texto vazio remove o resumo atual. |
| `req.Category` | `*string` | Não | Nova categoria da habilidade de nível principal, conforme a lista de categorias do workspace. |
| `req.Status` | `*string` | Não | Novo estado da habilidade, como rascunho privado ao criador ou ativa para uso. |

**Retorno:** `(AICreateSkillResponse, *Response, error)`. Os dados atualizados da habilidade após a gravação, incluindo o novo identificador de versão, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `AICreateSkillResponseData` | Dados completos da habilidade criada ou recuperada. |

**Erros para tratar:**

- `ErrBadRequest`: Os valores enviados para atualização não são aceitos pela API. Verifique status, categoria e formato das instruções.
- `ErrForbidden`: A conta não tem permissão para editar esta habilidade ou mudar seu status.
- `ErrNotFound`: A habilidade informada não foi encontrada no espaço de trabalho.
- `ErrWriteResponseUnreadable`: O servidor aceitou a atualização, mas a resposta não pôde ser lida. Consulte a habilidade antes de reenviar.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
status := "active"
instructions := "Responda em português claro e valide o prazo do cliente."
res, _, err := client.AI.UpdateSkill(ctx, "90123456", "skill_abc123", clickup.AIUpdateSkillRequest{
	Instructions: &instructions,
	Status:       &status,
})
if err != nil {
	return err
}
fmt.Println(res.Data.Status, res.Data.VersionID)
```

