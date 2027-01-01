# Comments (Todoist SDK para Go)

Cria, lista, consulta, edita e remove comentários anexados a tarefas e projetos.

### Comments.AddReaction

Adiciona uma reação com emoji a um comentário existente, sem reenvio automático em caso de falha na requisição.

**Quando usar:** Para registrar confirmação rápida ou reconhecimento de um membro da equipe em comentários de tarefas e projetos.

**Rota da API:** `POST /api/v1/comments/{comment_id}/reactions`

```go
func (s *CommentsService) AddReaction(ctx context.Context, commentID string, params CommentReaction) (Comment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário que receberá a reação. |
| `params.Reaction` | `string` | Sim | Emoji obrigatório que será adicionado ou retirado do comentário. |

**Retorno:** `(Comment, *Response, error)`. Comentário atualizado com o mapa de reações, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 único do comentário. |
| `ItemID` | `string` | Identificador da tarefa associada, preenchido quando o comentário pertence a uma tarefa. |
| `ProjectID` | `string` | Identificador do projeto associado, preenchido quando o comentário é de nível de projeto. |
| `Content` | `string` | Texto do comentário escrito com suporte a Markdown. |
| `PostedAt` | `string` | Data e hora de publicação do comentário em formato RFC 3339. |
| `PostedUID` | `string` | Identificador do usuário que enviou o comentário. |
| `IsDeleted` | `bool` | Informa se o comentário foi excluído. |
| `FileAttachment` | `*CommentAttachment` | Metadados do arquivo ou link anexado ao comentário, quando houver. |
| `Reactions` | `map[string][]string` | Mapa de emojis para a lista de identificadores de usuários que reagiram com cada emoji. |
| `UIDsToNotify` | `[]string` | Lista de usuários notificados no momento em que o comentário foi publicado. |
| `Attribution` | `map[string]AttributionEntry` | Mapa que associa tipos de evento aos dados de autoria ou agente responsável. |

**Erros para tratar:**

- `ErrNotFound`: Quando o comentário informado não existe ou não está acessível pela conta.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
comment, _, err := client.Comments.AddReaction(ctx, "6X7r9k2mPq4n", todoist.CommentReaction{
	Reaction: "👍",
})
if err != nil {
	return err
}
fmt.Println(comment.ID, len(comment.Reactions))
```

### Comments.All

Percorre todos os comentários de uma tarefa ou projeto em sequência, buscando automaticamente todas as páginas disponíveis.

**Quando usar:** Para exportar discussões completas, indexar comentários em busca interna ou analisar todo o histórico de uma tarefa sem lidar com paginação manual.

**Rota da API:** Iterador de paginação que chama a listagem de comentários sucessivamente até não haver mais páginas.

```go
func (s *CommentsService) All(ctx context.Context, opts CommentListOptions) iter.Seq2[Comment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Não | Lista os comentários vinculados diretamente a este projeto. |
| `opts.TaskID` | `string` | Não | Lista os comentários anexados a esta tarefa específica. |
| `opts.PublicKey` | `string` | Não | Chave opcional de compartilhamento público para leitura de projetos abertos. |

**Retorno:** `iter.Seq2[Comment, error]`. Sequência iterável que devolve cada comentário encontrado ou um erro se a leitura de alguma página falhar.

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
for comment, err := range client.Comments.All(ctx, todoist.CommentListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	TaskID:      "6X7r9k2mPq4n",
}) {
	if err != nil {
		return err
	}
	fmt.Println(comment.ID, comment.Content)
}
```

### Comments.Create

Publica um novo comentário em uma tarefa ou projeto, podendo incluir anexo e disparar notificações para colaboradores em projetos compartilhados, sem reenvio automático após erro.

**Quando usar:** Para registrar atualizações de andamento, anexar documentos ou avisar colegas diretamente na conversa de uma tarefa ou projeto.

**Rota da API:** `POST /api/v1/comments`

```go
func (s *CommentsService) Create(ctx context.Context, params CommentCreate) (Comment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Content` | `string` | Sim | Texto obrigatório do comentário a ser publicado. |
| `params.TaskID` | `string` | Não | Identificador da tarefa de destino onde o comentário será inserido. |
| `params.ProjectID` | `string` | Não | Identificador do projeto de destino, usado quando o comentário não é de tarefa. |
| `params.Attachment.FileName` | `string` | Não | Nome original do arquivo anexado. |
| `params.Attachment.FileSize` | `*int64` | Não | Tamanho do arquivo em bytes. |
| `params.Attachment.FileType` | `string` | Não | Tipo MIME que identifica o formato do arquivo enviado. |
| `params.Attachment.FileURL` | `string` | Não | Endereço onde o arquivo hospedado pode ser acessado ou baixado. |
| `params.Attachment.ResourceType` | `string` | Não | Categoria do anexo, como file, image ou website. |
| `params.Attachment.UploadState` | `string` | Não | Situação do envio do arquivo, normalmente pending ou completed. |
| `params.Attachment.Image` | `string` | Não | URL da miniatura ou prévia visual do anexo, quando disponível. |
| `params.Attachment.ImageWidth` | `*int` | Não | Largura da imagem de prévia em pixels. |
| `params.Attachment.ImageHeight` | `*int` | Não | Altura da imagem de prévia em pixels. |
| `params.Attachment.Title` | `string` | Não | Título da página ou recurso exibido em anexos de website. |
| `params.Attachment.URL` | `string` | Não | Endereço de destino apontado por um anexo de website. |
| `params.Attachment.SiteName` | `string` | Não | Nome do site de origem exibido em anexos de link. |
| `params.UIDsToNotify` | `[]int64` | Não | Identificadores numéricos dos colaboradores que devem receber notificação deste comentário. |

**Retorno:** `(Comment, *Response, error)`. Comentário recém-criado com identificador, data de publicação e anexos, além da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 único do comentário. |
| `ItemID` | `string` | Identificador da tarefa associada, preenchido quando o comentário pertence a uma tarefa. |
| `ProjectID` | `string` | Identificador do projeto associado, preenchido quando o comentário é de nível de projeto. |
| `Content` | `string` | Texto do comentário escrito com suporte a Markdown. |
| `PostedAt` | `string` | Data e hora de publicação do comentário em formato RFC 3339. |
| `PostedUID` | `string` | Identificador do usuário que enviou o comentário. |
| `IsDeleted` | `bool` | Informa se o comentário foi excluído. |
| `FileAttachment` | `*CommentAttachment` | Metadados do arquivo ou link anexado ao comentário, quando houver. |
| `Reactions` | `map[string][]string` | Mapa de emojis para a lista de identificadores de usuários que reagiram com cada emoji. |
| `UIDsToNotify` | `[]string` | Lista de usuários notificados no momento em que o comentário foi publicado. |
| `Attribution` | `map[string]AttributionEntry` | Mapa que associa tipos de evento aos dados de autoria ou agente responsável. |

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
comment, _, err := client.Comments.Create(ctx, todoist.CommentCreate{
	TaskID:       "6X7r9k2mPq4n",
	Content:      "Revisar orçamento às 15h com a equipe financeira.",
	UIDsToNotify: []int64{482910},
})
if err != nil {
	return err
}
fmt.Println(comment.ID, comment.PostedAt)
```

### Comments.Delete

Remove um comentário de forma definitiva na conta, sem possibilidade de recuperação e sem nova tentativa automática em caso de falha.

**Quando usar:** Quando um comentário foi publicado por engano ou contém informações que precisam ser apagadas permanentemente da tarefa ou do projeto.

**Rota da API:** `DELETE /api/v1/comments/{comment_id}`

```go
func (s *CommentsService) Delete(ctx context.Context, commentID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário que será excluído permanentemente. |

**Retorno:** `(*Response, error)`. Resposta HTTP confirmando a exclusão e eventual erro.

**Erros para tratar:**

- `ErrNotFound`: Quando o comentário informado não existe ou já foi removido.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Comments.Delete(ctx, "6X7r9k2mPq4n")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Comments.Get

Recupera os dados completos de um comentário específico pelo seu identificador, incluindo texto, autor, anexo e reações.

**Quando usar:** Ao receber um evento de webhook ou abrir um link direto para um comentário e precisar exibir seu conteúdo atualizado.

**Rota da API:** `GET /api/v1/comments/{comment_id}`

```go
func (s *CommentsService) Get(ctx context.Context, commentID string) (Comment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário a ser consultado. |

**Retorno:** `(Comment, *Response, error)`. Comentário encontrado com todos os seus metadados, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 único do comentário. |
| `ItemID` | `string` | Identificador da tarefa associada, preenchido quando o comentário pertence a uma tarefa. |
| `ProjectID` | `string` | Identificador do projeto associado, preenchido quando o comentário é de nível de projeto. |
| `Content` | `string` | Texto do comentário escrito com suporte a Markdown. |
| `PostedAt` | `string` | Data e hora de publicação do comentário em formato RFC 3339. |
| `PostedUID` | `string` | Identificador do usuário que enviou o comentário. |
| `IsDeleted` | `bool` | Informa se o comentário foi excluído. |
| `FileAttachment` | `*CommentAttachment` | Metadados do arquivo ou link anexado ao comentário, quando houver. |
| `Reactions` | `map[string][]string` | Mapa de emojis para a lista de identificadores de usuários que reagiram com cada emoji. |
| `UIDsToNotify` | `[]string` | Lista de usuários notificados no momento em que o comentário foi publicado. |
| `Attribution` | `map[string]AttributionEntry` | Mapa que associa tipos de evento aos dados de autoria ou agente responsável. |

**Erros para tratar:**

- `ErrNotFound`: Quando nenhum comentário corresponde ao identificador informado.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
comment, _, err := client.Comments.Get(ctx, "6X7r9k2mPq4n")
if err != nil {
	return err
}
fmt.Println(comment.ID, comment.Content)
```

### Comments.List

Lista uma única página de comentários pertencentes a uma tarefa ou a um projeto.

**Quando usar:** Para carregar comentários sob demanda em listas paginadas ou buscar apenas o lote mais recente de mensagens de um item.

**Rota da API:** `GET /api/v1/comments`

```go
func (s *CommentsService) List(ctx context.Context, opts CommentListOptions) (Page[Comment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ProjectID` | `string` | Não | Lista os comentários vinculados diretamente a este projeto. |
| `opts.TaskID` | `string` | Não | Lista os comentários anexados a esta tarefa específica. |
| `opts.PublicKey` | `string` | Não | Chave opcional de compartilhamento público para leitura de projetos abertos. |

**Retorno:** `(Page[Comment], *Response, error)`. Página contendo os comentários e o cursor da página seguinte, junto com a resposta HTTP e eventual erro.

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
page, _, err := client.Comments.List(ctx, todoist.CommentListOptions{
	ListOptions: todoist.ListOptions{Limit: 30},
	ProjectID:   "6X7r9k2mPq4n",
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

### Comments.RemoveReaction

Retira uma reação com emoji anteriormente adicionada pelo usuário a um comentário, sem tentar novamente de forma automática caso ocorra erro.

**Quando usar:** Quando o usuário desmarca um emoji em um comentário de tarefa ou projeto.

**Rota da API:** `POST /api/v1/comments/{comment_id}/reactions/remove`

```go
func (s *CommentsService) RemoveReaction(ctx context.Context, commentID string, params CommentReaction) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário de onde a reação será removida. |
| `params.Reaction` | `string` | Sim | Emoji obrigatório que será adicionado ou retirado do comentário. |

**Retorno:** `(*Response, error)`. Resposta HTTP confirmando a remoção da reação e eventual erro.

**Erros para tratar:**

- `ErrNotFound`: Quando o comentário informado não é encontrado.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Comments.RemoveReaction(ctx, "6X7r9k2mPq4n", todoist.CommentReaction{
	Reaction: "👍",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Comments.Update

Altera o texto de um comentário existente em uma tarefa ou projeto.

**Quando usar:** Ideal para corrigir uma anotação já publicada ou complementar um recado sem criar um novo comentário no histórico. Como altera dados remotos, a chamada não é repetida de forma automática se ocorrer falha de rede.

**Rota da API:** `POST /api/v1/comments/{comment_id}`

```go
func (s *CommentsService) Update(ctx context.Context, commentID string, params CommentUpdate) (*Comment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário que terá o conteúdo alterado. |
| `params.Content` | `Optional[string]` | Não | Novo texto em Markdown que substitui o conteúdo anterior do comentário. |

**Retorno:** `(*Comment, *Response, error)`. O comentário atualizado (ou valor nulo quando o serviço entende que nada precisou mudar), os metadados da resposta HTTP e um erro caso a requisição falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 único do comentário. |
| `ItemID` | `string` | Identificador da tarefa associada, preenchido quando o comentário pertence a uma tarefa. |
| `ProjectID` | `string` | Identificador do projeto associado, preenchido quando o comentário é de nível de projeto. |
| `Content` | `string` | Texto do comentário escrito com suporte a Markdown. |
| `PostedAt` | `string` | Data e hora de publicação do comentário em formato RFC 3339. |
| `PostedUID` | `string` | Identificador do usuário que enviou o comentário. |
| `IsDeleted` | `bool` | Informa se o comentário foi excluído. |
| `FileAttachment` | `*CommentAttachment` | Metadados do arquivo ou link anexado ao comentário, quando houver. |
| `Reactions` | `map[string][]string` | Mapa de emojis para a lista de identificadores de usuários que reagiram com cada emoji. |
| `UIDsToNotify` | `[]string` | Lista de usuários notificados no momento em que o comentário foi publicado. |
| `Attribution` | `map[string]AttributionEntry` | Mapa que associa tipos de evento aos dados de autoria ou agente responsável. |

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
comment, _, err := client.Comments.Update(ctx, "6X7r9kLm2pQ4vW8z", todoist.CommentUpdate{
	Content: todoist.Some("Revisão concluída com a equipe de produto."),
})
if err != nil {
	return err
}
if comment != nil {
	fmt.Println(comment.ID, comment.Content)
}
```

