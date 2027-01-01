# Spaces (ClickUp SDK para Go)

Cria, consulta, lista, atualiza e remove espaços (Spaces) de um workspace.

### Spaces.Create

Cria um novo espaço dentro de um workspace no ClickUp, definindo nome, múltiplos responsáveis e recursos habilitados.

**Quando usar:** Ideal ao provisionar uma nova área de departamento ou projeto recém-aprovado de forma automatizada.

**Rota da API:** `POST /v2/team/{team_id}/space`

```go
func (s *SpacesService) Create(ctx context.Context, workspaceID string, req SpaceWriteRequest) (Space, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `string` | Não | Nome do espaço. |
| `req.Color` | `*string` | Não | Cor hexadecimal aplicada ao espaço. |
| `req.Private` | `*bool` | Não | Define se o espaço é privado. |
| `req.AdminCanManage` | `*bool` | Não | Define se administradores do espaço de trabalho podem gerenciar o espaço. |
| `req.MultipleAssignees` | `*bool` | Não | Permite atribuir múltiplos responsáveis por tarefa. |
| `req.Features.DueDates.Enabled` | `bool` | Não | Indica se o uso de datas de vencimento está ativado. |
| `req.Features.DueDates.StartDate` | `bool` | Não | Indica se o campo de data de início está ativado. |
| `req.Features.DueDates.RemapDueDates` | `bool` | Não | Indica se datas de vencimento são recalculadas automaticamente quando dependências mudam. |
| `req.Features.DueDates.RemapClosedDueDate` | `bool` | Não | Indica se datas de vencimento de tarefas concluídas também são recalculadas. |
| `req.Features.Sprints.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.TimeTracking.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Points.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.CustomItems.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Priorities.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Tags.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.TimeEstimates.Enabled` | `bool` | Não | Indica se as estimativas de tempo estão habilitadas. |
| `req.Features.TimeEstimates.Rollup` | `bool` | Não | Indica se as estimativas das subtarefas são somadas na tarefa pai. |
| `req.Features.TimeEstimates.PerAssignee` | `bool` | Não | Indica se cada responsável pode ter sua própria estimativa na tarefa. |
| `req.Features.CheckUnresolved.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Zoom.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Milestones.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.CustomFields.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.RemapDependencies.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.DependencyWarning.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.StatusPies.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.MultipleAssignees.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Emails.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Checklists.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Portfolios.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |

**Retorno:** `(Space, *Response, error)`. Retorna o espaço recém-criado com seu identificador, nome, status padrão e configurações aplicadas, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do espaço. |
| `Name` | `string` | Nome exibido do espaço. |
| `Private` | `bool` | Indica se o espaço é privado. |
| `Color` | `string` | Cor hexadecimal de identificação do espaço. |
| `Avatar` | `string` | Link da imagem de avatar configurada para o espaço. |
| `AdminCanManage` | `*bool` | Indica se administradores do espaço de trabalho podem gerenciar este espaço. |
| `Archived` | `bool` | Indica se o espaço está arquivado. |
| `MultipleAssignees` | `bool` | Indica se tarefas deste espaço permitem múltiplos responsáveis. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para o espaço. |
| `Features` | `SpaceFeatures` | Conjunto de recursos e módulos ativados ou desativados no espaço. |
| `Members` | `[]Member` | Membros com acesso quando o espaço é privado. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
multi := true
space, _, err := client.Spaces.Create(ctx, "9010001", clickup.SpaceWriteRequest{
	Name:              "Operações Comerciais",
	MultipleAssignees: &multi,
})
if err != nil {
	return err
}
fmt.Println(space.ID, space.Name)
```

### Spaces.Delete

Exclui permanentemente um espaço e todo o conteúdo contido nele. Essa operação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Use apenas quando um projeto ou departamento for encerrado de vez e não houver necessidade de manter pastas, listas ou tarefas arquivadas.

**Rota da API:** `DELETE /v2/space/{space_id}`

```go
func (s *SpacesService) Delete(ctx context.Context, spaceID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço que será removido permanentemente. |

**Retorno:** `(*Response, error)`. Retorna apenas os metadados da resposta HTTP confirmando a remoção definitiva do espaço.

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Spaces.Delete(ctx, "90123456")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Spaces.Get

Busca os detalhes completos de um espaço específico, incluindo status configurados, recursos ativos e visibilidade.

**Quando usar:** Útil antes de alterar configurações de um espaço ou validar quais recursos estão ligados nele.

**Rota da API:** `GET /v2/space/{space_id}`

```go
func (s *SpacesService) Get(ctx context.Context, spaceID string) (Space, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço cujos dados serão consultados. |

**Retorno:** `(Space, *Response, error)`. Retorna os dados detalhados do espaço solicitado, como identificador, nome, privacidade, lista de status e recursos, junto com a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do espaço. |
| `Name` | `string` | Nome exibido do espaço. |
| `Private` | `bool` | Indica se o espaço é privado. |
| `Color` | `string` | Cor hexadecimal de identificação do espaço. |
| `Avatar` | `string` | Link da imagem de avatar configurada para o espaço. |
| `AdminCanManage` | `*bool` | Indica se administradores do espaço de trabalho podem gerenciar este espaço. |
| `Archived` | `bool` | Indica se o espaço está arquivado. |
| `MultipleAssignees` | `bool` | Indica se tarefas deste espaço permitem múltiplos responsáveis. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para o espaço. |
| `Features` | `SpaceFeatures` | Conjunto de recursos e módulos ativados ou desativados no espaço. |
| `Members` | `[]Member` | Membros com acesso quando o espaço é privado. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
space, _, err := client.Spaces.Get(ctx, "90123456")
if err != nil {
	return err
}
fmt.Println(space.Name, space.Private)
```

### Spaces.List

Lista todos os espaços existentes em um workspace, com opção de incluir ou ocultar espaços arquivados.

**Quando usar:** Indispensável para montar menus de navegação, descobrir identificadores de espaços ou auditar a estrutura ativa da conta.

**Rota da API:** `GET /v2/team/{team_id}/space`

```go
func (s *SpacesService) List(ctx context.Context, workspaceID string, opts *SpacesListOptions) (SpacesListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Archived` | `*bool` | Não | Define se a listagem deve retornar espaços arquivados em vez de ativos. |

**Retorno:** `(SpacesListResponse, *Response, error)`. Retorna a coleção de espaços do workspace com nome, identificador e configurações principais de cada item, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Spaces` | `[]Space` | Espaços retornados na consulta. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
archived := false
res, _, err := client.Spaces.List(ctx, "9010001", &clickup.SpacesListOptions{
	Archived: &archived,
})
if err != nil {
	return err
}
fmt.Println(len(res.Spaces))
```

### Spaces.Update

Atualiza as propriedades de um espaço existente, como nome, cor, privacidade e permissão de gerenciamento por administradores.

**Quando usar:** Aplique quando precisar renomear uma área, ajustar cores de identificação visual ou restringir o acesso ao espaço.

**Rota da API:** `PUT /v2/space/{space_id}`

```go
func (s *SpacesService) Update(ctx context.Context, spaceID string, req SpaceWriteRequest) (Space, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço que terá suas configurações alteradas. |
| `req.Name` | `string` | Não | Nome do espaço. |
| `req.Color` | `*string` | Não | Cor hexadecimal aplicada ao espaço. |
| `req.Private` | `*bool` | Não | Define se o espaço é privado. |
| `req.AdminCanManage` | `*bool` | Não | Define se administradores do espaço de trabalho podem gerenciar o espaço. |
| `req.MultipleAssignees` | `*bool` | Não | Permite atribuir múltiplos responsáveis por tarefa. |
| `req.Features.DueDates.Enabled` | `bool` | Não | Indica se o uso de datas de vencimento está ativado. |
| `req.Features.DueDates.StartDate` | `bool` | Não | Indica se o campo de data de início está ativado. |
| `req.Features.DueDates.RemapDueDates` | `bool` | Não | Indica se datas de vencimento são recalculadas automaticamente quando dependências mudam. |
| `req.Features.DueDates.RemapClosedDueDate` | `bool` | Não | Indica se datas de vencimento de tarefas concluídas também são recalculadas. |
| `req.Features.Sprints.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.TimeTracking.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Points.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.CustomItems.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Priorities.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Tags.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.TimeEstimates.Enabled` | `bool` | Não | Indica se as estimativas de tempo estão habilitadas. |
| `req.Features.TimeEstimates.Rollup` | `bool` | Não | Indica se as estimativas das subtarefas são somadas na tarefa pai. |
| `req.Features.TimeEstimates.PerAssignee` | `bool` | Não | Indica se cada responsável pode ter sua própria estimativa na tarefa. |
| `req.Features.CheckUnresolved.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Zoom.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Milestones.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.CustomFields.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.RemapDependencies.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.DependencyWarning.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.StatusPies.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.MultipleAssignees.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Emails.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Checklists.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |
| `req.Features.Portfolios.Enabled` | `bool` | Não | Indica se o recurso está habilitado no espaço. |

**Retorno:** `(Space, *Response, error)`. Retorna o espaço atualizado com as novas configurações persistidas e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do espaço. |
| `Name` | `string` | Nome exibido do espaço. |
| `Private` | `bool` | Indica se o espaço é privado. |
| `Color` | `string` | Cor hexadecimal de identificação do espaço. |
| `Avatar` | `string` | Link da imagem de avatar configurada para o espaço. |
| `AdminCanManage` | `*bool` | Indica se administradores do espaço de trabalho podem gerenciar este espaço. |
| `Archived` | `bool` | Indica se o espaço está arquivado. |
| `MultipleAssignees` | `bool` | Indica se tarefas deste espaço permitem múltiplos responsáveis. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para o espaço. |
| `Features` | `SpaceFeatures` | Conjunto de recursos e módulos ativados ou desativados no espaço. |
| `Members` | `[]Member` | Membros com acesso quando o espaço é privado. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
color := "#2563EB"
priv := false
space, _, err := client.Spaces.Update(ctx, "90123456", clickup.SpaceWriteRequest{
	Name:    "Engenharia de Plataforma",
	Color:   &color,
	Private: &priv,
})
if err != nil {
	return err
}
fmt.Println(space.ID, space.Color)
```

