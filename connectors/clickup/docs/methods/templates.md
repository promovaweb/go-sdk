# Templates (ClickUp SDK para Go)

Lista modelos de tarefas, pastas e listas salvos e cria novos itens a partir deles.

### Templates.ListFolderTemplates

Lista os modelos de pasta disponíveis no workspace com seus respectivos nomes e identificadores.

**Quando usar:** Consulte para descobrir o identificador de um modelo antes de criar novas pastas padronizadas para clientes ou projetos.

**Rota da API:** `GET /v2/team/{team_id}/folder_template`

```go
func (s *TemplatesService) ListFolderTemplates(ctx context.Context, workspaceID string) (TemplatesListListTemplatesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(TemplatesListListTemplatesResponse, *Response, error)`. Retorna a lista de modelos de pasta contendo nome e identificador de cada modelo, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Templates` | `[]TemplatesListListTemplatesResponseTemplate` | Relação de modelos de lista encontrados no espaço de trabalho. |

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
res, _, err := client.Templates.ListFolderTemplates(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.Templates))
```

### Templates.ListListTemplates

Recupera os modelos de lista cadastrados no workspace, prontos para serem reutilizados na criação de novas listas.

**Quando usar:** Use antes de criar listas a partir de modelos para selecionar dinamicamente o identificador correto.

**Rota da API:** `GET /v2/team/{team_id}/list_template`

```go
func (s *TemplatesService) ListListTemplates(ctx context.Context, workspaceID string) (TemplatesListListTemplatesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(TemplatesListListTemplatesResponse, *Response, error)`. Retorna os modelos de lista disponíveis com nome e identificador, acompanhados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Templates` | `[]TemplatesListListTemplatesResponseTemplate` | Relação de modelos de lista encontrados no espaço de trabalho. |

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
res, _, err := client.Templates.ListListTemplates(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.Templates))
```

### Templates.ListTaskTemplates

Lista os modelos de tarefa disponíveis no workspace com suporte a paginação.

**Quando usar:** Indicado para exibir modelos reutilizáveis em formulários internos ou localizar o modelo usado em automações de abertura de tarefas.

**Rota da API:** `GET /v2/team/{team_id}/taskTemplate`

```go
func (s *TemplatesService) ListTaskTemplates(ctx context.Context, workspaceID string, opts *TemplatesListTaskTemplatesOptions) (TemplatesListTaskTemplatesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.Page` | `*int64` | Não | Número da página solicitada na listagem de modelos. |

**Retorno:** `(TemplatesListTaskTemplatesResponse, *Response, error)`. Retorna os identificadores de modelos de tarefa da página solicitada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Templates` | `[]string` | Lista de modelos de tarefa retornados pela API. |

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
page := int64(0)
res, _, err := client.Templates.ListTaskTemplates(ctx, "9010001", &clickup.TemplatesListTaskTemplatesOptions{
	Page: &page,
})
if err != nil {
	return err
}
fmt.Println(len(res.Templates))
```

