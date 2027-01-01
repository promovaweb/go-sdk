# Comments (ClickUp SDK para Go)

Cria, lista, edita e remove comentários e respostas em tarefas, listas e visualizações.

### Comments.AllChatViewComments

Percorre todos os comentários de uma visualização de chat, buscando página por página automaticamente até o fim do histórico.

**Quando usar:** Use quando quiser ler ou exportar todo o histórico de mensagens de um chat sem controlar marcadores de paginação manualmente.

**Rota da API:** Iterador auxiliar em memória que encadeia chamadas paginadas à listagem de comentários da visualização de chat usando data e identificador do último comentário.

```go
func (s *CommentsService) AllChatViewComments(ctx context.Context, viewID string, opts *CommentsListChatViewCommentsOptions) iter.Seq2[Comment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização de chat cujos comentários serão percorridos. |
| `opts.Start` | `*int64` | Não | Instante em milissegundos a partir do qual buscar comentários anteriores. |
| `opts.StartID` | `string` | Não | Identificador do comentário usado como ponto de referência para paginar resultados. |

**Retorno:** `iter.Seq2[Comment, error]`. Uma sequência que entrega cada comentário encontrado na visualização de chat e interrompe com erro se alguma página falhar.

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
for comment, err := range client.Comments.AllChatViewComments(ctx, "view_chat_01", nil) {
	if err != nil {
		return err
	}
	fmt.Println(comment.ID, comment.CommentText)
}
```

### Comments.AllTaskComments

Percorre todos os comentários de uma tarefa, avançando automaticamente pelas páginas do histórico até concluir.

**Quando usar:** Use quando precisar auditar, arquivar ou processar toda a conversa de uma tarefa sem montar o laço de paginação por conta própria.

**Rota da API:** Iterador auxiliar em memória que encadeia chamadas paginadas à listagem de comentários da tarefa usando data e identificador do último registro.

```go
func (s *CommentsService) AllTaskComments(ctx context.Context, taskID string, opts *CommentsListTaskCommentsOptions) iter.Seq2[Comment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa cujos comentários serão percorridos. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.Start` | `*int64` | Não | Instante em milissegundos a partir do qual buscar comentários anteriores. |
| `opts.StartID` | `string` | Não | Identificador do comentário usado como ponto de referência para paginar resultados. |

**Retorno:** `iter.Seq2[Comment, error]`. Uma sequência que entrega cada comentário da tarefa em ordem e sinaliza erro caso alguma requisição falhe.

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
for comment, err := range client.Comments.AllTaskComments(ctx, "86a1b2c3d", nil) {
	if err != nil {
		return err
	}
	fmt.Println(comment.ID, comment.CommentText)
}
```

### Comments.CreateChatViewComment

Publica um novo comentário em uma visualização de chat. A operação notifica os participantes e observadores da visualização e, quando a notificação geral está ativada, também avisa quem publicou; não é repetida automaticamente em falhas de rede.

**Quando usar:** Use para enviar avisos automáticos, resumos diários ou alertas de sistema diretamente em um canal de chat do ClickUp.

**Rota da API:** `POST /v2/view/{view_id}/comment`

```go
func (s *CommentsService) CreateChatViewComment(ctx context.Context, viewID string, req CommentsCreateChatViewCommentRequest) (CreateCommentResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização de chat que receberá a mensagem. |
| `req.CommentText` | `string` | Não | Texto do comentário a ser publicado. |
| `req.NotifyAll` | `bool` | Não | Indica se o autor do comentário também deve ser notificado, além dos demais responsáveis e observadores da visualização. |

**Retorno:** `(CreateCommentResponse, *Response, error)`. O identificador, o registro de histórico e a data de criação do comentário publicado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do comentário criado. |
| `HistID` | `StringID` | Identificador do evento de histórico gerado para o comentário. |
| `Date` | `EpochMillis` | Instante de criação do comentário em milissegundos. |
| `Version` | `*CommentVersion` | Metadados de versão do comentário, quando devolvidos pela plataforma. |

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
res, _, err := client.Comments.CreateChatViewComment(ctx, "view_chat_01", clickup.CommentsCreateChatViewCommentRequest{
	CommentText: "Publicação concluída sem falhas.",
	NotifyAll:   true,
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Comments.CreateListComment

Publica um novo comentário diretamente em uma lista, podendo atribuí-lo a um responsável. A operação envia notificações aos responsáveis e observadores da lista e, com a notificação geral ativada, também avisa o autor; não é repetida automaticamente.

**Quando usar:** Use para registrar decisões de planejamento ou avisos que valem para toda a lista, e não apenas para uma tarefa isolada.

**Rota da API:** `POST /v2/list/{list_id}/comment`

```go
func (s *CommentsService) CreateListComment(ctx context.Context, listID string, req CommentsCreateListCommentRequest) (CreateCommentResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista onde o comentário será publicado. |
| `req.CommentText` | `string` | Não | Texto do comentário a ser publicado. |
| `req.Assignee` | `int64` | Não | Identificador numérico do usuário atribuído ao comentário. |
| `req.NotifyAll` | `bool` | Não | Indica se o autor do comentário também deve ser notificado, além dos demais responsáveis e observadores da lista. |

**Retorno:** `(CreateCommentResponse, *Response, error)`. O identificador, o registro de histórico e a data do comentário criado na lista, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do comentário criado. |
| `HistID` | `StringID` | Identificador do evento de histórico gerado para o comentário. |
| `Date` | `EpochMillis` | Instante de criação do comentário em milissegundos. |
| `Version` | `*CommentVersion` | Metadados de versão do comentário, quando devolvidos pela plataforma. |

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
res, _, err := client.Comments.CreateListComment(ctx, "90120045", clickup.CommentsCreateListCommentRequest{
	CommentText: "Prioridades da semana revisadas com o time.",
	NotifyAll:   true,
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Comments.CreateReply

Publica uma resposta encadeada dentro de um comentário existente, aceitando texto simples ou formatação Markdown. Envia notificações aos envolvidos na conversa e, com a notificação geral ativada, também ao autor; não é repetida automaticamente.

**Quando usar:** Use para responder uma dúvida específica ou registrar um retorno de automação dentro da mesma linha de discussão.

**Rota da API:** `POST /v2/comment/{comment_id}/reply`

```go
func (s *CommentsService) CreateReply(ctx context.Context, commentID string, req CreateCommentRequest) (CreateCommentResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário principal que receberá a resposta. |
| `req.CommentText` | `*string` | Não | Texto simples da resposta ao comentário. |
| `req.CommentMarkdown` | `*string` | Não | Texto da resposta formatado em Markdown. |
| `req.Assignee` | `*int64` | Não | Identificador numérico do usuário atribuído ao comentário. |
| `req.GroupAssignee` | `*string` | Não | Identificador do grupo de usuários atribuído ao comentário. |
| `req.NotifyAll` | `*bool` | Não | Indica se todos os responsáveis e observadores devem ser notificados. |

**Retorno:** `(CreateCommentResponse, *Response, error)`. O identificador, o registro de histórico e a data de criação da resposta publicada, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do comentário criado. |
| `HistID` | `StringID` | Identificador do evento de histórico gerado para o comentário. |
| `Date` | `EpochMillis` | Instante de criação do comentário em milissegundos. |
| `Version` | `*CommentVersion` | Metadados de versão do comentário, quando devolvidos pela plataforma. |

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
texto := "Ajuste aplicado e validado em homologação."
notificar := true
res, _, err := client.Comments.CreateReply(ctx, "9012009988", clickup.CreateCommentRequest{
	CommentText: &texto,
	NotifyAll:   &notificar,
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Comments.CreateTaskComment

Publica um novo comentário em uma tarefa, em texto simples ou Markdown, com opção de atribuir a uma pessoa ou grupo. Envia notificações aos responsáveis e observadores da tarefa e, com a notificação geral ativada, também ao autor; não é repetida automaticamente.

**Quando usar:** Use para deixar atualizações de andamento, resultados de testes ou pedidos de revisão diretamente na linha do tempo da tarefa.

**Rota da API:** `POST /v2/task/{task_id}/comment`

```go
func (s *CommentsService) CreateTaskComment(ctx context.Context, taskID string, req CommentsCreateTaskCommentRequest, opts *CommentsCreateTaskCommentOptions) (CreateCommentResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa onde o comentário será adicionado. |
| `req.CommentText` | `*string` | Não | Conteúdo do comentário em texto simples; não deve ser enviado junto com o conteúdo em Markdown. |
| `req.CommentMarkdown` | `*string` | Não | Conteúdo do comentário em Markdown, convertido em formatação rica; não deve ser enviado junto com o texto simples. |
| `req.Assignee` | `*int64` | Não | Identificador numérico do usuário atribuído ao comentário. |
| `req.GroupAssignee` | `*string` | Não | Identificador do grupo atribuído ao comentário. |
| `req.NotifyAll` | `bool` | Não | Indica se o autor do comentário também deve ser notificado, além dos demais responsáveis e observadores da tarefa. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(CreateCommentResponse, *Response, error)`. O identificador, o registro de histórico e a data do comentário publicado na tarefa, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do comentário criado. |
| `HistID` | `StringID` | Identificador do evento de histórico gerado para o comentário. |
| `Date` | `EpochMillis` | Instante de criação do comentário em milissegundos. |
| `Version` | `*CommentVersion` | Metadados de versão do comentário, quando devolvidos pela plataforma. |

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
texto := "Relatório gerado e conferido."
res, _, err := client.Comments.CreateTaskComment(ctx, "86a1b2c3d", clickup.CommentsCreateTaskCommentRequest{
	CommentText: &texto,
	NotifyAll:   true,
}, nil)
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Comments.Delete

Exclui permanentemente um comentário pelo seu identificador. A exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use para remover um comentário publicado por engano ou limpar uma mensagem automática que não deve permanecer no histórico.

**Rota da API:** `DELETE /v2/comment/{comment_id}`

```go
func (s *CommentsService) Delete(ctx context.Context, commentID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário que será apagado. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente do comentário.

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
resp, err := client.Comments.Delete(ctx, "9012009988")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Comments.ListChatViewComments

Lista uma página de comentários publicados em uma visualização de chat, com suporte a filtros de paginação por data e identificador.

**Quando usar:** Use quando quiser consultar apenas as mensagens mais recentes de um chat ou controlar manualmente o avanço entre páginas.

**Rota da API:** `GET /v2/view/{view_id}/comment`

```go
func (s *CommentsService) ListChatViewComments(ctx context.Context, viewID string, opts *CommentsListChatViewCommentsOptions) (CommentsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `viewID` | `string` | Sim | Identificador da visualização de chat a consultar. |
| `opts.Start` | `*int64` | Não | Instante em milissegundos a partir do qual buscar comentários anteriores. |
| `opts.StartID` | `string` | Não | Identificador do comentário usado como ponto de referência para paginar resultados. |

**Retorno:** `(CommentsResponse, *Response, error)`. A lista de comentários da página solicitada, com autor, texto e data de cada mensagem, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Comments` | `[]Comment` | Lista de comentários retornados pela consulta. |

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
res, _, err := client.Comments.ListChatViewComments(ctx, "view_chat_01", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Comments))
```

### Comments.ListListComments

Lista uma página de comentários feitos diretamente em uma lista, permitindo avançar pelo histórico com marcadores de data e identificador.

**Quando usar:** Use para recuperar avisos e registros feitos no nível da lista sem precisar abrir cada tarefa individualmente.

**Rota da API:** `GET /v2/list/{list_id}/comment`

```go
func (s *CommentsService) ListListComments(ctx context.Context, listID string, opts *CommentsListListCommentsOptions) (CommentsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `listID` | `string` | Sim | Identificador da lista cujos comentários serão consultados. |
| `opts.Start` | `*int64` | Não | Instante em milissegundos a partir do qual buscar comentários anteriores. |
| `opts.StartID` | `string` | Não | Identificador do comentário usado como ponto de referência para paginar resultados. |

**Retorno:** `(CommentsResponse, *Response, error)`. A lista de comentários da página solicitada, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Comments` | `[]Comment` | Lista de comentários retornados pela consulta. |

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
res, _, err := client.Comments.ListListComments(ctx, "90120045", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Comments))
```

### Comments.ListReplies

Lista todas as respostas encadeadas vinculadas a um comentário específico.

**Quando usar:** Use quando precisar ler a discussão completa aberta em resposta a um comentário principal.

**Rota da API:** `GET /v2/comment/{comment_id}/reply`

```go
func (s *CommentsService) ListReplies(ctx context.Context, commentID string) (CommentsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário principal cujas respostas serão lidas. |

**Retorno:** `(CommentsResponse, *Response, error)`. A lista de respostas encadeadas do comentário informado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Comments` | `[]Comment` | Lista de comentários retornados pela consulta. |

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
res, _, err := client.Comments.ListReplies(ctx, "9012009988")
if err != nil {
	return err
}
fmt.Println(len(res.Comments))
```

### Comments.ListTaskComments

Lista uma página de comentários registrados em uma tarefa, com suporte a paginação e resolução de identificadores personalizados de tarefa.

**Quando usar:** Use quando quiser buscar os comentários mais recentes de uma tarefa ou controlar manualmente cada página da leitura.

**Rota da API:** `GET /v2/task/{task_id}/comment`

```go
func (s *CommentsService) ListTaskComments(ctx context.Context, taskID string, opts *CommentsListTaskCommentsOptions) (CommentsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa cujos comentários serão listados. |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |
| `opts.Start` | `*int64` | Não | Instante em milissegundos a partir do qual buscar comentários anteriores. |
| `opts.StartID` | `string` | Não | Identificador do comentário usado como ponto de referência para paginar resultados. |

**Retorno:** `(CommentsResponse, *Response, error)`. A lista de comentários da página solicitada da tarefa, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Comments` | `[]Comment` | Lista de comentários retornados pela consulta. |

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
res, _, err := client.Comments.ListTaskComments(ctx, "86a1b2c3d", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Comments))
```

### Comments.Update

Altera o texto, o responsável ou o estado de resolução de um comentário existente.

**Quando usar:** Use para corrigir uma informação publicada, reatribuir um comentário ou marcá-lo como resolvido após a ação ser concluída.

**Rota da API:** `PUT /v2/comment/{comment_id}`

```go
func (s *CommentsService) Update(ctx context.Context, commentID string, req CommentsUpdateRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `commentID` | `string` | Sim | Identificador do comentário que será editado. |
| `req.CommentText` | `string` | Não | Novo texto do comentário. |
| `req.Assignee` | `int64` | Não | Identificador numérico do usuário responsável pelo comentário. |
| `req.GroupAssignee` | `*int64` | Não | Identificador numérico do grupo responsável pelo comentário. |
| `req.Resolved` | `bool` | Não | Define se o comentário está marcado como resolvido. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a atualização do comentário.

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
resp, err := client.Comments.Update(ctx, "9012009988", clickup.CommentsUpdateRequest{
	CommentText: "Pendência verificada e encerrada.",
	Resolved:    true,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

