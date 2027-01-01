# Folders (ClickUp SDK para Go)

Cria, consulta, lista, atualiza e remove pastas dentro de espaços no ClickUp.

### Folders.Create

Cria uma nova pasta dentro de um espaço, podendo também criá-la como subpasta de outra pasta existente no mesmo espaço.

**Quando usar:** Use para estruturar um novo projeto, cliente ou trimestre antes de criar as listas de tarefas correspondentes.

**Rota da API:** `POST /v2/space/{space_id}/folder`

```go
func (s *FoldersService) Create(ctx context.Context, spaceID string, req FoldersCreateRequest) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço onde a nova pasta será criada. |
| `req.Name` | `string` | Não | Nome da nova pasta. |
| `req.ParentFolderID` | `*StringID` | Não | Identificador de uma pasta existente no mesmo espaço para criar a nova pasta como subpasta. |

**Retorno:** `(Folder, *Response, error)`. A pasta recém-criada com identificador, nome e configuração inicial, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da pasta na exibição. |
| `OverrideStatuses` | `bool` | Indica se a pasta usa status próprios em vez dos definidos no espaço. |
| `Hidden` | `bool` | Indica se a pasta está oculta na interface. |
| `Space` | `SpaceRef` | Referência resumida ao espaço que contém a pasta. |
| `TaskCount` | `FlexInt` | Quantidade total de tarefas presentes na pasta. |
| `Archived` | `bool` | Indica se a pasta está arquivada. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para a pasta. |
| `Lists` | `[]List` | Listas contidas dentro da pasta. |
| `Folders` | `[]Folder` | Subpastas aninhadas dentro desta pasta, quando retornadas. |
| `Content` | `string` | Descrição opcional da pasta em respostas de hierarquia compartilhada. |
| `DueDate` | `EpochMillis` | Prazo opcional da pasta em milissegundos, presente em respostas de hierarquia compartilhada. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a pasta. |
| `ParentFolder` | `StringID` | Identificador da pasta pai quando há aninhamento de pastas. |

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
folder, _, err := client.Folders.Create(ctx, "3216549", clickup.FoldersCreateRequest{
	Name: "Projetos Q3",
})
if err != nil {
	return err
}
fmt.Println(folder.ID, folder.Name)
```

### Folders.CreateFromTemplate

Cria uma nova pasta dentro de um espaço copiando a estrutura de um modelo de pasta já salvo.

**Quando usar:** Use ao iniciar projetos recorrentes, como implantações de clientes, preservando listas, tarefas e configurações do modelo.

**Rota da API:** `POST /v2/space/{space_id}/folder_template/{template_id}`

```go
func (s *FoldersService) CreateFromTemplate(ctx context.Context, spaceID string, templateID string, req FoldersCreateFromTemplateRequest) (FolderResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço de destino onde a pasta será criada. |
| `templateID` | `string` | Sim | Identificador do modelo de pasta que servirá de base. |
| `req.Name` | `string` | Não | Nome da nova pasta. |
| `req.ParentFolderID` | `*StringID` | Não | Identificador de uma pasta existente no mesmo espaço para criar a nova pasta como subpasta. |
| `req.Options.ReturnImmediately` | `*bool` | Não | Devolve o identificador da pasta criada sem aguardar o término da cópia assíncrona dos itens internos. |
| `req.Options.Content` | `*string` | Não | Descrição aplicada ao recurso criado a partir do modelo. |
| `req.Options.TimeEstimate` | `*bool` | Não | Define se as estimativas de tempo das tarefas são importadas. |
| `req.Options.Automation` | `*bool` | Não | Define se as automações do modelo são importadas. |
| `req.Options.IncludeViews` | `*bool` | Não | Define se as visualizações configuradas no modelo são importadas. |
| `req.Options.OldDueDate` | `*bool` | Não | Define se os prazos originais das tarefas são preservados. |
| `req.Options.OldStartDate` | `*bool` | Não | Define se as datas iniciais originais das tarefas são preservadas. |
| `req.Options.OldFollowers` | `*bool` | Não | Define se os observadores originais das tarefas são mantidos. |
| `req.Options.CommentAttachments` | `*bool` | Não | Define se os anexos dos comentários são copiados. |
| `req.Options.RecurSettings` | `*bool` | Não | Define se as regras de recorrência das tarefas são importadas. |
| `req.Options.OldTags` | `*bool` | Não | Define se as etiquetas originais das tarefas são importadas. |
| `req.Options.OldStatuses` | `*bool` | Não | Define se a configuração de status do modelo é importada. |
| `req.Options.Subtasks` | `*bool` | Não | Define se as subtarefas do modelo são importadas. |
| `req.Options.CustomType` | `*bool` | Não | Define se os tipos personalizados das tarefas são importados. |
| `req.Options.OldAssignees` | `*bool` | Não | Define se os responsáveis originais das tarefas são mantidos. |
| `req.Options.Attachments` | `*bool` | Não | Define se os anexos das tarefas são copiados. |
| `req.Options.Comment` | `*bool` | Não | Define se os comentários das tarefas são copiados. |
| `req.Options.OldStatus` | `*bool` | Não | Define se o status atual de cada tarefa é preservado. |
| `req.Options.ExternalDependencies` | `*bool` | Não | Define se dependências externas das tarefas são importadas. |
| `req.Options.InternalDependencies` | `*bool` | Não | Define se dependências internas entre tarefas são importadas. |
| `req.Options.Priority` | `*bool` | Não | Define se as prioridades das tarefas são importadas. |
| `req.Options.CustomFields` | `*bool` | Não | Define se os campos personalizados das tarefas são importados. |
| `req.Options.OldChecklists` | `*bool` | Não | Define se as listas de verificação das tarefas são importadas. |
| `req.Options.Relationships` | `*bool` | Não | Define se os relacionamentos entre tarefas são importados. |
| `req.Options.OldSubtaskAssignees` | `*bool` | Não | Define se os responsáveis das subtarefas são mantidos. |
| `req.Options.StartDate` | `*EpochMillis` | Não | Data inicial de referência usada para recalcular o cronograma. |
| `req.Options.DueDate` | `*EpochMillis` | Não | Data final de referência usada para recalcular os prazos das tarefas. |
| `req.Options.RemapStartDate` | `*bool` | Não | Define se as datas de início devem ser recalculadas com base nas novas datas do projeto. |
| `req.Options.SkipWeekends` | `*bool` | Não | Ignora fins de semana ao recalcular as datas das tarefas. |
| `req.Options.Archived` | `*int64` | Não | Controla se tarefas arquivadas do modelo entram na cópia. |

**Retorno:** `(FolderResponse, *Response, error)`. O identificador e os dados da pasta criada a partir do modelo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da pasta criada. |
| `Folder` | `Folder` | Dados completos da pasta recém-criada. |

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
res, _, err := client.Folders.CreateFromTemplate(ctx, "3216549", "tmpl_folder_01", clickup.FoldersCreateFromTemplateRequest{
	Name: "Implantação Empresa Aurora",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Folder.Name)
```

### Folders.Delete

Exclui permanentemente uma pasta e todo o conteúdo que ela contém. A ação não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use somente quando uma pasta inteira não for mais necessária e puder ser removida em definitivo.

**Rota da API:** `DELETE /v2/folder/{folder_id}`

```go
func (s *FoldersService) Delete(ctx context.Context, folderID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta que será excluída. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente da pasta.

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
resp, err := client.Folders.Delete(ctx, "4567890")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Folders.Get

Busca os detalhes completos de uma pasta específica, incluindo suas listas e, opcionalmente, suas subpastas.

**Quando usar:** Use quando já tiver o identificador da pasta e precisar consultar nome, status próprios, listas internas ou contagem de tarefas.

**Rota da API:** `GET /v2/folder/{folder_id}`

```go
func (s *FoldersService) Get(ctx context.Context, folderID string, opts *FoldersGetOptions) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta a consultar. |
| `opts.IncludeSubfolders` | `*bool` | Não | Define se as subpastas aninhadas devem ser incluídas na resposta. |

**Retorno:** `(Folder, *Response, error)`. Os dados completos da pasta solicitada, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da pasta na exibição. |
| `OverrideStatuses` | `bool` | Indica se a pasta usa status próprios em vez dos definidos no espaço. |
| `Hidden` | `bool` | Indica se a pasta está oculta na interface. |
| `Space` | `SpaceRef` | Referência resumida ao espaço que contém a pasta. |
| `TaskCount` | `FlexInt` | Quantidade total de tarefas presentes na pasta. |
| `Archived` | `bool` | Indica se a pasta está arquivada. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para a pasta. |
| `Lists` | `[]List` | Listas contidas dentro da pasta. |
| `Folders` | `[]Folder` | Subpastas aninhadas dentro desta pasta, quando retornadas. |
| `Content` | `string` | Descrição opcional da pasta em respostas de hierarquia compartilhada. |
| `DueDate` | `EpochMillis` | Prazo opcional da pasta em milissegundos, presente em respostas de hierarquia compartilhada. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a pasta. |
| `ParentFolder` | `StringID` | Identificador da pasta pai quando há aninhamento de pastas. |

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
folder, _, err := client.Folders.Get(ctx, "4567890", nil)
if err != nil {
	return err
}
fmt.Println(folder.ID, folder.Name)
```

### Folders.List

Lista todas as pastas pertencentes a um espaço, com opção de consultar apenas as arquivadas.

**Quando usar:** Use para descobrir a estrutura de pastas de um espaço antes de navegar pelas listas ou sincronizar projetos.

**Rota da API:** `GET /v2/space/{space_id}/folder`

```go
func (s *FoldersService) List(ctx context.Context, spaceID string, opts *FoldersListOptions) (FoldersListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `spaceID` | `string` | Sim | Identificador do espaço cujas pastas serão listadas. |
| `opts.Archived` | `*bool` | Não | Define se a listagem deve trazer pastas arquivadas em vez de ativas. |

**Retorno:** `(FoldersListResponse, *Response, error)`. A coleção de pastas do espaço informado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Folders` | `[]Folder` | Pastas encontradas no espaço consultado. |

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
res, _, err := client.Folders.List(ctx, "3216549", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Folders))
```

### Folders.Move

Move uma pasta para outro espaço, aninha a pasta dentro de outra pasta ou altera sua posição entre as irmãs.

**Quando usar:** Use ao reorganizar a hierarquia de projetos entre espaços ou reordenar pastas no menu lateral.

**Rota da API:** `PUT /v2/folder/{folder_id}/position`

```go
func (s *FoldersService) Move(ctx context.Context, folderID string, req FoldersMoveRequest) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta que será movida. |
| `req.ParentFolderID` | `*StringID` | Não | Identificador da pasta de destino para transformar a pasta movida em subpasta no mesmo espaço de trabalho. |
| `req.SpaceID` | `*StringID` | Não | Identificador do espaço de destino quando a pasta for movida para o nível principal, ignorado se uma pasta pai for informada. |
| `req.Position` | `*int64` | Não | Posição da pasta entre suas irmãs no destino, assumindo o topo quando omitida. |
| `req.CustomTypeMap` | `map[string]int64` | Não | Mapeamento entre identificadores de tipos de tarefa da origem e do destino após a movimentação. |

**Retorno:** `(Folder, *Response, error)`. A pasta atualizada refletindo o novo destino e a nova posição, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da pasta na exibição. |
| `OverrideStatuses` | `bool` | Indica se a pasta usa status próprios em vez dos definidos no espaço. |
| `Hidden` | `bool` | Indica se a pasta está oculta na interface. |
| `Space` | `SpaceRef` | Referência resumida ao espaço que contém a pasta. |
| `TaskCount` | `FlexInt` | Quantidade total de tarefas presentes na pasta. |
| `Archived` | `bool` | Indica se a pasta está arquivada. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para a pasta. |
| `Lists` | `[]List` | Listas contidas dentro da pasta. |
| `Folders` | `[]Folder` | Subpastas aninhadas dentro desta pasta, quando retornadas. |
| `Content` | `string` | Descrição opcional da pasta em respostas de hierarquia compartilhada. |
| `DueDate` | `EpochMillis` | Prazo opcional da pasta em milissegundos, presente em respostas de hierarquia compartilhada. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a pasta. |
| `ParentFolder` | `StringID` | Identificador da pasta pai quando há aninhamento de pastas. |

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
destino := clickup.StringID("3216550")
pos := int64(0)
folder, _, err := client.Folders.Move(ctx, "4567890", clickup.FoldersMoveRequest{
	SpaceID:  &destino,
	Position: &pos,
})
if err != nil {
	return err
}
fmt.Println(folder.ID, folder.Name)
```

### Folders.Update

Altera o nome de uma pasta existente.

**Quando usar:** Use quando precisar renomear uma pasta após mudança de escopo, ciclo ou nome de cliente.

**Rota da API:** `PUT /v2/folder/{folder_id}`

```go
func (s *FoldersService) Update(ctx context.Context, folderID string, req FoldersUpdateRequest) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta a ser renomeada. |
| `req.Name` | `string` | Não | Novo nome atribuído à pasta. |

**Retorno:** `(Folder, *Response, error)`. A pasta atualizada com o novo nome, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta. |
| `Orderindex` | `OrderIndex` | Posição de ordenação da pasta na exibição. |
| `OverrideStatuses` | `bool` | Indica se a pasta usa status próprios em vez dos definidos no espaço. |
| `Hidden` | `bool` | Indica se a pasta está oculta na interface. |
| `Space` | `SpaceRef` | Referência resumida ao espaço que contém a pasta. |
| `TaskCount` | `FlexInt` | Quantidade total de tarefas presentes na pasta. |
| `Archived` | `bool` | Indica se a pasta está arquivada. |
| `Statuses` | `[]Status` | Status de fluxo de trabalho configurados para a pasta. |
| `Lists` | `[]List` | Listas contidas dentro da pasta. |
| `Folders` | `[]Folder` | Subpastas aninhadas dentro desta pasta, quando retornadas. |
| `Content` | `string` | Descrição opcional da pasta em respostas de hierarquia compartilhada. |
| `DueDate` | `EpochMillis` | Prazo opcional da pasta em milissegundos, presente em respostas de hierarquia compartilhada. |
| `PermissionLevel` | `string` | Nível de permissão do usuário autenticado sobre a pasta. |
| `ParentFolder` | `StringID` | Identificador da pasta pai quando há aninhamento de pastas. |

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
folder, _, err := client.Folders.Update(ctx, "4567890", clickup.FoldersUpdateRequest{
	Name: "Projetos Q4",
})
if err != nil {
	return err
}
fmt.Println(folder.ID, folder.Name)
```

