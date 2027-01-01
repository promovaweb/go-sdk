# Labels (Todoist SDK para Go)

Cria, lista, consulta, renomeia, compartilha e remove etiquetas pessoais e compartilhadas.

### Labels.All

Percorre todas as etiquetas pessoais da conta avançando automaticamente por todas as páginas.

**Quando usar:** Prático para montar menus completos de classificação ou sincronizar todas as etiquetas pessoais sem gerenciar cursores de paginação.

**Rota da API:** Iterador de alto nível que encadeia chamadas à listagem paginada de etiquetas pessoais até concluir todas as páginas.

```go
func (s *LabelsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Label, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |

**Retorno:** `iter.Seq2[Label, error]`. Sequência iterável com cada etiqueta pessoal encontrada e eventual erro durante a leitura.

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
for label, err := range client.Labels.All(ctx, todoist.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(label.ID, label.Name)
}
```

### Labels.Create

Cria uma nova etiqueta pessoal na conta autenticada.

**Quando usar:** Use quando o fluxo precisar cadastrar uma categoria de classificação própria, definindo cor e destaque opcional. Por ser uma criação, a solicitação não é repetida automaticamente.

**Rota da API:** `POST /api/v1/labels`

```go
func (s *LabelsService) Create(ctx context.Context, params LabelCreate) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório da nova etiqueta. |
| `params.Color` | `FlexString` | Não | Cor opcional da etiqueta, aceitando nome ou código numérico. |
| `params.OrderKey` | `string` | Não | Chave opcional de ordenação fracionária para definir onde ela aparecerá. |
| `params.IsFavorite` | `*bool` | Não | Quando verdadeiro, marca a etiqueta como favorita já na criação. |

**Retorno:** `(Label, *Response, error)`. A etiqueta criada com seu identificador, os metadados da resposta HTTP e um erro caso a criação falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta na API v1. |
| `Name` | `string` | Texto exibido como nome da etiqueta. |
| `Color` | `string` | Nome ou código da cor exibida na etiqueta. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a etiqueta na lista. |
| `ItemOrder` | `int` | Posição numérica retornada em visualizações de sincronização e modelos. |
| `IsFavorite` | `bool` | Informa se a etiqueta aparece fixada na lista de favoritos. |
| `IsDeleted` | `bool` | Mostra se a etiqueta foi excluída, presente em respostas de sincronização e modelos. |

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
fav := true
label, _, err := client.Labels.Create(ctx, todoist.LabelCreate{
	Name:       "prioridade-financeira",
	Color:      "berry_red",
	IsFavorite: &fav,
})
if err != nil {
	return err
}
fmt.Println(label.ID, label.Name)
```

### Labels.Delete

Exclui permanentemente uma etiqueta pessoal da conta.

**Quando usar:** Voltado para faxina de taxonomias em desuso quando a etiqueta pessoal não deve mais aparecer nas tarefas. A exclusão é definitiva e não conta com repetição automática.

**Rota da API:** `DELETE /api/v1/labels/{label_id}`

```go
func (s *LabelsService) Delete(ctx context.Context, labelID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `labelID` | `string` | Sim | Identificador da etiqueta pessoal que será apagada. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e um erro se a remoção falhar.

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
resp, err := client.Labels.Delete(ctx, "6X2a4bCd6eF8gH0j")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Labels.Get

Recupera os dados de uma etiqueta pessoal pelo seu identificador.

**Quando usar:** Útil para validar se a etiqueta ainda existe ou carregar sua cor e estado de favorito antes de editar seus atributos.

**Rota da API:** `GET /api/v1/labels/{label_id}`

```go
func (s *LabelsService) Get(ctx context.Context, labelID string) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `labelID` | `string` | Sim | Identificador da etiqueta pessoal consultada. |

**Retorno:** `(Label, *Response, error)`. A etiqueta consultada, os metadados da resposta HTTP e um erro caso não seja encontrada ou ocorra falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta na API v1. |
| `Name` | `string` | Texto exibido como nome da etiqueta. |
| `Color` | `string` | Nome ou código da cor exibida na etiqueta. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a etiqueta na lista. |
| `ItemOrder` | `int` | Posição numérica retornada em visualizações de sincronização e modelos. |
| `IsFavorite` | `bool` | Informa se a etiqueta aparece fixada na lista de favoritos. |
| `IsDeleted` | `bool` | Mostra se a etiqueta foi excluída, presente em respostas de sincronização e modelos. |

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
label, _, err := client.Labels.Get(ctx, "6X2a4bCd6eF8gH0j")
if err != nil {
	return err
}
fmt.Println(label.Name, label.Color)
```

### Labels.List

Lista uma única página das etiquetas pessoais da conta.

**Quando usar:** Recomendado quando você quer controlar o tamanho de cada lote exibido na tela e buscar a página seguinte sob demanda.

**Rota da API:** `GET /api/v1/labels`

```go
func (s *LabelsService) List(ctx context.Context, opts ListOptions) (Page[Label], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |

**Retorno:** `(Page[Label], *Response, error)`. Página com as etiquetas pessoais encontradas e o cursor seguinte, os metadados da resposta HTTP e um erro em caso de falha.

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
page, _, err := client.Labels.List(ctx, todoist.ListOptions{Limit: 50})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

### Labels.ListShared

Lista os nomes de etiquetas compartilhadas em uso nas tarefas da conta.

**Quando usar:** Ajuda a descobrir etiquetas criadas por colaboradores em projetos compartilhados, com opção de esconder as que já existem na sua lista pessoal.

**Rota da API:** `GET /api/v1/labels/shared`

```go
func (s *LabelsService) ListShared(ctx context.Context, opts SharedLabelListOptions) (Page[string], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.OmitPersonal` | `*bool` | Não | Quando verdadeiro, exclui as etiquetas pessoais do resultado retornado. |

**Retorno:** `(Page[string], *Response, error)`. Página contendo os nomes das etiquetas compartilhadas e o cursor da próxima página, os metadados da resposta HTTP e um erro em caso de falha.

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
omitPersonal := true
page, _, err := client.Labels.ListShared(ctx, todoist.SharedLabelListOptions{
	OmitPersonal: &omitPersonal,
	ListOptions:  todoist.ListOptions{Limit: 50},
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

### Labels.RemoveShared

Retira uma etiqueta compartilhada de todas as tarefas ativas.

**Quando usar:** Serve para eliminar em massa uma marcação colaborativa que deixou de fazer sentido no fluxo da equipe. O efeito atinge todas as tarefas ativas e não faz novas tentativas por conta própria.

**Rota da API:** `POST /api/v1/labels/shared/remove`

```go
func (s *LabelsService) RemoveShared(ctx context.Context, params SharedLabelRemove) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Título exato da etiqueta compartilhada que será removida. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e um erro se a remoção não for concluída.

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
resp, err := client.Labels.RemoveShared(ctx, todoist.SharedLabelRemove{
	Name: "aguardando-aprovacao",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Labels.RenameShared

Renomeia todas as ocorrências de uma etiqueta compartilhada nas tarefas.

**Quando usar:** Indicado para padronizar o nome de uma etiqueta usada por várias pessoas sem precisar editar cada tarefa individualmente. A troca em lote não é reenviada automaticamente se houver falha.

**Rota da API:** `POST /api/v1/labels/shared/rename`

```go
func (s *LabelsService) RenameShared(ctx context.Context, params SharedLabelRename) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Título atual da etiqueta compartilhada. |
| `params.NewName` | `string` | Sim | Novo título que substituirá o nome anterior da etiqueta. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e um erro caso a renomeação falhe.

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
resp, err := client.Labels.RenameShared(ctx, todoist.SharedLabelRename{
	Name:    "aguardando-aprovacao",
	NewName: "em-revisao",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Labels.Search

Pesquisa etiquetas pessoais pelo nome usando um termo de busca.

**Quando usar:** Ideal para campos de autocompletar ou filtros rápidos em contas com muitas etiquetas pessoais cadastradas.

**Rota da API:** `GET /api/v1/labels/search`

```go
func (s *LabelsService) Search(ctx context.Context, opts LabelSearchOptions) (Page[Label], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Query` | `string` | Sim | Termo obrigatório usado na pesquisa de etiquetas. |

**Retorno:** `(Page[Label], *Response, error)`. Página com as etiquetas pessoais compatíveis e o cursor seguinte, os metadados da resposta HTTP e um erro caso a busca falhe.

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
page, _, err := client.Labels.Search(ctx, todoist.LabelSearchOptions{
	Query:       "financeiro",
	ListOptions: todoist.ListOptions{Limit: 20},
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

### Labels.Update

Atualiza os dados de uma etiqueta pessoal existente no Todoist, como nome, cor, ordem ou marcação de favorita.

**Quando usar:** Ao renomear uma etiqueta, trocar a cor exibida no aplicativo ou destacar marcadores importantes sem recriar o registro.

**Rota da API:** `POST /api/v1/labels/{label_id}`

```go
func (s *LabelsService) Update(ctx context.Context, labelID string, params LabelUpdate) (Label, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `labelID` | `string` | Sim | Identificador único da etiqueta pessoal que será modificada. |
| `params.Name` | `Optional[string]` | Não | Novo nome a ser atribuído à etiqueta. |
| `params.Color` | `Optional[FlexString]` | Não | Nova cor para substituir a cor atual da etiqueta. |
| `params.OrderKey` | `Optional[string]` | Não | Nova chave de ordenação fracionária para reposicionar a etiqueta. |
| `params.IsFavorite` | `Optional[bool]` | Não | Altera se a etiqueta deve ou não figurar nos favoritos. |

**Retorno:** `(Label, *Response, error)`. Devolve a etiqueta atualizada, os metadados da resposta HTTP e um erro caso a alteração falhe ou o identificador seja inválido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta na API v1. |
| `Name` | `string` | Texto exibido como nome da etiqueta. |
| `Color` | `string` | Nome ou código da cor exibida na etiqueta. |
| `OrderKey` | `string` | Chave de ordenação fracionária usada para posicionar a etiqueta na lista. |
| `ItemOrder` | `int` | Posição numérica retornada em visualizações de sincronização e modelos. |
| `IsFavorite` | `bool` | Informa se a etiqueta aparece fixada na lista de favoritos. |
| `IsDeleted` | `bool` | Mostra se a etiqueta foi excluída, presente em respostas de sincronização e modelos. |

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
label, _, err := client.Labels.Update(ctx, "2156154810", todoist.LabelUpdate{
	Name:       todoist.Some("Prioridade alta"),
	Color:      todoist.Some(todoist.FlexString("berry_red")),
	IsFavorite: todoist.Some(true),
})
if err != nil {
	return err
}
fmt.Println(label.ID, label.Name, label.Color)
```

