# ACLs (ClickUp SDK para Go)

Consulta e atualiza permissões de acesso (ACL) em entidades do ClickUp na API v3.

### ACLs.Get

Consulta as configurações de privacidade e as regras diretas de acesso de um objeto ou local do espaço de trabalho no ClickUp.

**Quando usar:** Use para verificar se uma pasta, lista, espaço ou documento está marcado como privado e qual é o nível padrão de permissão configurado nele.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls`

```go
func (s *ACLsService) Get(ctx context.Context, workspaceID string, entityType string, entityID string) (ACLsGetResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso alvo no espaço de trabalho, como lista, pasta, espaço ou documento. |
| `entityID` | `string` | Sim | Identificador único do objeto ou local cujas regras de acesso serão consultadas. |

**Retorno:** `(ACLsGetResponse, *Response, error)`. Os dados de privacidade do objeto, o nível padrão de permissão, as restrições de compartilhamento e os endereços para consultar as entradas diretas e efetivas, além dos metadados HTTP da resposta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ACLsGetResponseData` | Configuração de permissões, privacidade e compartilhamento do objeto. |

**Erros para tratar:**

- `ErrUnauthorized`: O token informado não foi aceito pela API. Confira se a credencial está ativa e válida.
- `ErrForbidden`: A conta autenticada não tem permissão para ver as configurações de acesso desse objeto. Peça acesso ao responsável ou a um administrador.
- `ErrNotFound`: O espaço de trabalho ou o objeto informado não foi encontrado. Revise os identificadores e o tipo enviado.
- `ErrRateLimited`: O limite de chamadas da API foi atingido. Aguarde o tempo indicado no cabeçalho de espera antes de tentar novamente.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ACLs.Get(ctx, "90123456", "list", "901200012345")
if err != nil {
	return err
}
fmt.Println(res.Data.Private, res.Data.DefaultPermissionLevel)
```

### ACLs.GetEffective

Consulta o acesso efetivo de um objeto ou local, considerando tanto as configurações próprias quanto as regras herdadas de níveis superiores.

**Quando usar:** Use para saber se um recurso acaba ficando privado na prática por causa de um espaço ou pasta pai e qual permissão padrão se aplica aos membros.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective`

```go
func (s *ACLsService) GetEffective(ctx context.Context, workspaceID string, entityType string, entityID string) (ACLsGetEffectiveResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso alvo no espaço de trabalho, como lista, pasta ou espaço. |
| `entityID` | `string` | Sim | Identificador único do objeto ou local avaliado. |

**Retorno:** `(ACLsGetEffectiveResponse, *Response, error)`. O estado efetivo de privacidade, o nível padrão de permissão resultante após herança e o endereço para listar os usuários com acesso efetivo, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `ACLsGetEffectiveResponseData` | Dados do acesso efetivo calculado para o objeto. |

**Erros para tratar:**

- `ErrUnauthorized`: As credenciais enviadas não foram aceitas. Verifique se o token configurado continua válido.
- `ErrForbidden`: A conta não tem permissão para inspecionar o acesso efetivo deste recurso. Solicite permissão a um administrador.
- `ErrNotFound`: O recurso informado não existe ou não está visível para esta conta. Confira o espaço de trabalho e o identificador.
- `ErrRateLimited`: Muitas chamadas foram feitas em pouco tempo. Espere o intervalo de resfriamento e repita a consulta.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ACLs.GetEffective(ctx, "90123456", "folder", "901200054321")
if err != nil {
	return err
}
fmt.Println(res.Data.EffectivePrivate, res.Data.EffectiveDefaultPermissionLevel)
```

### ACLs.ListEffectiveEntries

Lista, de forma paginada, cada pessoa com acesso efetivo a um objeto ou local e indica de onde veio a permissão.

**Quando usar:** Use em auditorias de acesso quando precisar saber exatamente quem consegue ver ou editar um item e se a permissão veio de um grupo, de um nível pai ou do padrão.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective/entries`

```go
func (s *ACLsService) ListEffectiveEntries(ctx context.Context, workspaceID string, entityType string, entityID string, opts *ACLsListEffectiveEntriesOptions) (ACLsListEffectiveEntriesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso no espaço de trabalho, como lista, pasta ou espaço. |
| `entityID` | `string` | Sim | Identificador único do objeto ou local auditado. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de resultados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros retornados por página. |

**Retorno:** `(ACLsListEffectiveEntriesResponse, *Response, error)`. Uma página com as permissões efetivas de cada usuário, a origem da regra e o cursor para buscar a página seguinte, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais registros. |
| `Data` | `[]ACLsListEffectiveEntriesResponseDataItem` | Lista de usuários e seus respectivos níveis de acesso efetivo. |

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação na chamada. Confirme se o token está correto.
- `ErrForbidden`: A conta autenticada não pode listar permissões efetivas neste objeto. Peça acesso elevado a um administrador.
- `ErrNotFound`: O objeto ou espaço de trabalho informado não foi localizado. Revise os identificadores.
- `ErrRateLimited`: A cota de requisições foi excedida. Aguarde antes de consultar a próxima página.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ACLs.ListEffectiveEntries(ctx, "90123456", "list", "901200012345", &clickup.ACLsListEffectiveEntriesOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### ACLs.ListEntries

Lista, de forma paginada, os usuários e grupos com permissão atribuída diretamente a um objeto ou local.

**Quando usar:** Use para conferir com quem um recurso foi compartilhado diretamente, sem misturar regras herdadas de níveis superiores.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/entries`

```go
func (s *ACLsService) ListEntries(ctx context.Context, workspaceID string, entityType string, entityID string, opts *ACLsListEntriesOptions) (ACLsListEntriesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso no espaço de trabalho, como lista, pasta ou espaço. |
| `entityID` | `string` | Sim | Identificador único do objeto ou local consultado. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de resultados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de entradas retornadas por página. |

**Retorno:** `(ACLsListEntriesResponse, *Response, error)`. Uma página com as entradas diretas de acesso por usuário ou grupo, o nível concedido e o cursor para a próxima página, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando a listagem terminar. |
| `Data` | `[]ACLsListEntriesResponseDataItem` | Lista de entradas de acesso atribuídas a usuários ou grupos. |

**Erros para tratar:**

- `ErrUnauthorized`: A autenticação foi recusada. Verifique o token configurado no cliente.
- `ErrForbidden`: Sem autorização para visualizar quem tem acesso direto a este objeto. Solicite permissão ao responsável.
- `ErrNotFound`: O objeto ou o espaço de trabalho não existe. Confira os identificadores passados.
- `ErrRateLimited`: Limite temporário de chamadas atingido. Espere o tempo sugerido antes de continuar a paginação.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ACLs.ListEntries(ctx, "90123456", "list", "901200012345", &clickup.ACLsListEntriesOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

### ACLs.Update

Altera a privacidade e as permissões diretas de usuários ou grupos em um objeto ou local do ClickUp. Como modifica regras de segurança, nunca é repetida automaticamente em caso de falha.

**Quando usar:** Use para tornar um recurso privado ou público, conceder acesso a novos membros ou ajustar e remover níveis de permissão existentes.

**Rota da API:** `PATCH /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls`

```go
func (s *ACLsService) Update(ctx context.Context, workspaceID string, entityType string, entityID string, req ACLsUpdateRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso no espaço de trabalho, como lista, pasta ou espaço. |
| `entityID` | `string` | Sim | Identificador único do objeto ou local cujas permissões serão alteradas. |
| `req.Private` | `*bool` | Não | Define se o objeto ou local deve ficar privado. |
| `req.Entries.Kind` | `string` | Não | Define se o identificador pertence a um usuário individual ou a um grupo de usuários. |
| `req.Entries.ID` | `StringID` | Não | Identificador do usuário ou grupo que terá o acesso atualizado. |
| `req.Entries.PermissionLevel` | `*int64` | Não | Nível de permissão atribuído ao usuário ou grupo: 1 para somente leitura, 3 para comentar, 4 para editar ou 5 para edição completa. |

**Retorno:** `(*Response, error)`. Os metadados HTTP da resposta confirmando a atualização das regras de acesso.

**Erros para tratar:**

- `ErrBadRequest`: Os dados de permissão enviados são inválidos ou incompatíveis com o recurso. Revise os níveis e os identificadores informados.
- `ErrForbidden`: A conta não tem autorização para alterar permissões neste objeto. Apenas responsáveis ou administradores podem fazer essa mudança.
- `ErrNotFound`: O objeto ou o usuário de destino não foi encontrado. Confirme os identificadores antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a mudança, mas não foi possível ler a resposta. Consulte as permissões atuais antes de enviar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
isPrivate := true
level := int64(4)
resp, err := client.ACLs.Update(ctx, "90123456", "list", "901200012345", clickup.ACLsUpdateRequest{
	Private: &isPrivate,
	Entries: []clickup.ACLsUpdateRequestEntrie{
		{Kind: "user", ID: "18345678", PermissionLevel: &level},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

