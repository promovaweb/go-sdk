# Folders (Todoist SDK para Go)

Cria, lista, consulta, atualiza e remove pastas usadas para organizar projetos em workspaces.

### Folders.All

Percorre todas as pastas de um espaço de trabalho avançando pelas páginas automaticamente.

**Quando usar:** Escolha este percurso quando precisar carregar o catálogo completo de pastas de uma equipe sem controlar cursores manualmente.

**Rota da API:** Iterador de alto nível que chama a listagem paginada de pastas em sequência até esgotar todas as páginas.

```go
func (s *FoldersService) All(ctx context.Context, opts FolderListOptions) iter.Seq2[Folder, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.WorkspaceID` | `int64` | Sim | Identificador numérico obrigatório do workspace cujas pastas serão consultadas. |

**Retorno:** `iter.Seq2[Folder, error]`. Sequência iterável que entrega cada pasta encontrada e eventual erro de consulta ou paginação.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for folder, err := range client.Folders.All(ctx, todoist.FolderListOptions{
	WorkspaceID: 482910,
}) {
	if err != nil {
		return err
	}
	fmt.Println(folder.ID, folder.Name)
}
```

### Folders.Create

Cria uma nova pasta dentro de um espaço de trabalho.

**Quando usar:** Apropriado ao estruturar áreas de projetos para um novo departamento, cliente ou trimestre em equipes compartilhadas. Como cria um recurso novo, não há reenvio automático em caso de erro.

**Rota da API:** `POST /api/v1/folders`

```go
func (s *FoldersService) Create(ctx context.Context, params FolderCreate) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório da nova pasta. |
| `params.WorkspaceID` | `int64` | Sim | Identificador numérico obrigatório do workspace onde a pasta será criada. |
| `params.DefaultOrderKey` | `string` | Não | Chave opcional de ordenação por indexação fracionária para definir a posição inicial. |

**Retorno:** `(Folder, *Response, error)`. Os dados da pasta recém-criada, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta no workspace. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual a pasta pertence. |
| `ChildOrder` | `int` | Posição relativa entre itens irmãos retornada em respostas Sync e de ingresso em projeto. |
| `DefaultOrder` | `int` | Ordem padrão numérica devolvida em visões Sync e de ingresso. |
| `DefaultOrderKey` | `string` | Chave de ordenação por indexação fracionária da pasta. |
| `IsDeleted` | `bool` | Indica se a pasta foi removida. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Folders.Create(ctx, todoist.FolderCreate{
	Name:        "Operações Trimestrais",
	WorkspaceID: 482910,
})
if err != nil {
	return err
}
fmt.Println(folder.ID, folder.Name)
```

### Folders.Delete

Apaga permanentemente uma pasta de um espaço de trabalho.

**Quando usar:** Aplicável quando uma área de organização deixa de existir e você deseja removê-la do painel da equipe. A operação elimina a pasta de forma definitiva e não tenta novamente por conta própria.

**Rota da API:** `DELETE /api/v1/folders/{folder_id}`

```go
func (s *FoldersService) Delete(ctx context.Context, folderID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta a ser removida. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e um erro caso a exclusão não seja aceita.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Folders.Delete(ctx, "6X5m1nOp3qR7sT2v")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Folders.Get

Busca os detalhes de uma pasta específica pelo identificador.

**Quando usar:** Bom para conferir o nome atual, a ordenação ou o estado de uma pasta antes de exibi-la em tela ou aplicar uma atualização.

**Rota da API:** `GET /api/v1/folders/{folder_id}`

```go
func (s *FoldersService) Get(ctx context.Context, folderID string) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta que se deseja consultar. |

**Retorno:** `(Folder, *Response, error)`. A pasta encontrada, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta no workspace. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual a pasta pertence. |
| `ChildOrder` | `int` | Posição relativa entre itens irmãos retornada em respostas Sync e de ingresso em projeto. |
| `DefaultOrder` | `int` | Ordem padrão numérica devolvida em visões Sync e de ingresso. |
| `DefaultOrderKey` | `string` | Chave de ordenação por indexação fracionária da pasta. |
| `IsDeleted` | `bool` | Indica se a pasta foi removida. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Folders.Get(ctx, "6X5m1nOp3qR7sT2v")
if err != nil {
	return err
}
fmt.Println(folder.Name, folder.WorkspaceID)
```

### Folders.List

Retorna uma página de pastas pertencentes a um espaço de trabalho.

**Quando usar:** Prefira esta chamada quando sua interface exibe pastas sob demanda, página por página, controlando limite e cursor de continuação.

**Rota da API:** `GET /api/v1/folders`

```go
func (s *FoldersService) List(ctx context.Context, opts FolderListOptions) (Page[Folder], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.WorkspaceID` | `int64` | Sim | Identificador numérico obrigatório do workspace cujas pastas serão consultadas. |

**Retorno:** `(Page[Folder], *Response, error)`. Uma página com a lista de pastas e o cursor da próxima página, os metadados da resposta HTTP e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Folders.List(ctx, todoist.FolderListOptions{
	WorkspaceID: 482910,
	ListOptions: todoist.ListOptions{Limit: 25},
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

### Folders.Update

Atualiza o nome ou a chave de ordenação de uma pasta existente.

**Quando usar:** Necessário ao renomear uma frente de trabalho ou reorganizar a posição da pasta na árvore da equipe sem recriá-la. Por modificar o estado remoto, a requisição não se repete automaticamente.

**Rota da API:** `POST /api/v1/folders/{folder_id}`

```go
func (s *FoldersService) Update(ctx context.Context, folderID string, params FolderUpdate) (Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `folderID` | `string` | Sim | Identificador da pasta que será alterada. |
| `params.Name` | `Optional[string]` | Não | Novo nome atribuído à pasta. |
| `params.DefaultOrderKey` | `Optional[string]` | Não | Nova chave de ordenação por indexação fracionária para reposicionar a pasta. |

**Retorno:** `(Folder, *Response, error)`. A pasta com os novos valores aplicados, os metadados da resposta HTTP e um erro se a atualização falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da pasta. |
| `Name` | `string` | Nome exibido da pasta no workspace. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual a pasta pertence. |
| `ChildOrder` | `int` | Posição relativa entre itens irmãos retornada em respostas Sync e de ingresso em projeto. |
| `DefaultOrder` | `int` | Ordem padrão numérica devolvida em visões Sync e de ingresso. |
| `DefaultOrderKey` | `string` | Chave de ordenação por indexação fracionária da pasta. |
| `IsDeleted` | `bool` | Indica se a pasta foi removida. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Folders.Update(ctx, "6X5m1nOp3qR7sT2v", todoist.FolderUpdate{
	Name: todoist.Some("Operações Comerciais"),
})
if err != nil {
	return err
}
fmt.Println(folder.ID, folder.Name)
```

