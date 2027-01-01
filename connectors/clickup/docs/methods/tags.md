# Tags (ClickUp SDK para Go)

Cria, lista, atualiza, remove etiquetas de espaço e associa ou desassocia etiquetas em tarefas.

### Tags.AddToTask

Associa uma etiqueta existente a uma tarefa específica.

**Quando usar:** Use ao categorizar tarefas automaticamente em fluxos de triagem, suporte ou classificação por cliente.

**Rota da API:** `POST /v2/task/{task_id}/tag/{tag_name}`

```go
func (s *TagsService) AddToTask(ctx context.Context, taskID string, tagName string, opts *TagsAddToTaskOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que receberá a etiqueta. |
| `tagName` | `string` | Sim | Nome exato da etiqueta que será aplicada na tarefa. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP indicando que a etiqueta foi vinculada à tarefa.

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
resp, err := client.Tags.AddToTask(ctx, "86abc1234", "urgente", nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tags.CreateSpaceTag

Cria uma nova etiqueta disponível para uso em todas as tarefas de um espaço, definindo nome e cores de texto e fundo.

**Quando usar:** Indicado ao padronizar rótulos visuais antes de classificar demandas em um espaço recém-estruturado.

**Rota da API:** `POST /v2/space/{space_id}/tag`

```go
func (s *TagsService) CreateSpaceTag(ctx context.Context, spaceID string, req TagsCreateSpaceTagRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço onde a nova etiqueta ficará disponível. |
| `req.Tag.Name` | `string` | Não | Texto exibido na nova etiqueta. |
| `req.Tag.TagFg` | `string` | Não | Cor hexadecimal do texto da etiqueta. |
| `req.Tag.TagBg` | `string` | Não | Cor hexadecimal de fundo da etiqueta. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a criação da etiqueta no espaço.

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
resp, err := client.Tags.CreateSpaceTag(ctx, "90123456", clickup.TagsCreateSpaceTagRequest{
	Tag: clickup.TagsCreateSpaceTagRequestTag{
		Name:  "cliente-vip",
		TagFg: "#FFFFFF",
		TagBg: "#0F766E",
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tags.DeleteSpaceTag

Apaga permanentemente uma etiqueta de um espaço, removendo o rótulo das tarefas associadas. A exclusão não pode ser desfeita e não é repetida automaticamente.

**Quando usar:** Acione durante limpezas de taxonomia para eliminar rótulos obsoletos ou duplicados no espaço.

**Rota da API:** `DELETE /v2/space/{space_id}/tag/{tag_name}`

```go
func (s *TagsService) DeleteSpaceTag(ctx context.Context, spaceID string, tagName string, req TagsDeleteSpaceTagRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço ao qual a etiqueta pertence. |
| `tagName` | `string` | Sim | Nome da etiqueta que será excluída definitivamente. |
| `req.Tag.Name` | `string` | Não | Texto exibido na etiqueta. |
| `req.Tag.TagFg` | `string` | Não | Cor hexadecimal do texto da etiqueta. |
| `req.Tag.TagBg` | `string` | Não | Cor hexadecimal de fundo da etiqueta. |
| `req.Tag.Creator` | `FlexInt` | Não | Identificador numérico do usuário que criou a etiqueta. |
| `req.Tag.ProjectID` | `StringID` | Não | Identificador do espaço dono da etiqueta, quando presente. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando que a etiqueta foi removida do espaço.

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
resp, err := client.Tags.DeleteSpaceTag(ctx, "90123456", "obsoleta", clickup.TagsDeleteSpaceTagRequest{
	Tag: clickup.Tag{
		Name:  "obsoleta",
		TagFg: "#FFFFFF",
		TagBg: "#64748B",
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tags.ListSpaceTags

Recupera todas as etiquetas cadastradas em um espaço, junto com suas cores de destaque e criador.

**Quando usar:** Consulte antes de aplicar etiquetas em tarefas para evitar duplicações ou exibir opções válidas ao usuário.

**Rota da API:** `GET /v2/space/{space_id}/tag`

```go
func (s *TagsService) ListSpaceTags(ctx context.Context, spaceID string) (TagsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço cujas etiquetas serão listadas. |

**Retorno:** `(TagsListResponse, *Response, error)`. Retorna a lista de etiquetas cadastradas no espaço com nome e cores de cada uma, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Tags` | `[]Tag` | Conjunto de etiquetas definidas no espaço consultado. |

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
res, _, err := client.Tags.ListSpaceTags(ctx, "90123456")
if err != nil {
	return err
}
fmt.Println(len(res.Tags))
```

### Tags.RemoveFromTask

Desvincula uma etiqueta de uma tarefa específica sem apagar a etiqueta do espaço. A remoção direta não é repetida automaticamente em caso de falha.

**Quando usar:** Empregue quando uma tarefa mudar de etapa ou deixar de atender a uma regra de triagem.

**Rota da API:** `DELETE /v2/task/{task_id}/tag/{tag_name}`

```go
func (s *TagsService) RemoveFromTask(ctx context.Context, taskID string, tagName string, opts *TagsRemoveFromTaskOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa da qual a etiqueta será removida. |
| `tagName` | `string` | Sim | Nome da etiqueta que será retirada da tarefa. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a retirada da etiqueta da tarefa.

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
resp, err := client.Tags.RemoveFromTask(ctx, "86abc1234", "urgente", nil)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Tags.UpdateSpaceTag

Altera o nome ou as cores de uma etiqueta já existente no espaço, refletindo a mudança nas tarefas que a utilizam.

**Quando usar:** Use para corrigir grafia de rótulos ou atualizar a paleta visual de um fluxo sem recriar etiquetas.

**Rota da API:** `PUT /v2/space/{space_id}/tag/{tag_name}`

```go
func (s *TagsService) UpdateSpaceTag(ctx context.Context, spaceID string, tagName string, req TagsUpdateSpaceTagRequest) (TagResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço dono da etiqueta. |
| `tagName` | `string` | Sim | Nome atual da etiqueta que será modificada. |
| `req.Tag.Name` | `string` | Não | Novo nome exibido para a etiqueta. |
| `req.Tag.FgColor` | `string` | Não | Cor do texto da etiqueta em formato hexadecimal. |
| `req.Tag.BgColor` | `string` | Não | Cor de fundo da etiqueta em formato hexadecimal. |

**Retorno:** `(TagResponse, *Response, error)`. Retorna a etiqueta atualizada com o novo nome e as cores aplicadas, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Tag` | `Tag` | Dados atualizados da etiqueta. |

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
res, _, err := client.Tags.UpdateSpaceTag(ctx, "90123456", "urgente", clickup.TagsUpdateSpaceTagRequest{
	Tag: clickup.TagsUpdateSpaceTagRequestTag{
		Name:    "prioridade-alta",
		FgColor: "#FFFFFF",
		BgColor: "#DC2626",
	},
})
if err != nil {
	return err
}
fmt.Println(res.Tag.Name)
```

