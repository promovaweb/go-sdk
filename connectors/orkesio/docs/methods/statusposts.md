# StatusPosts (Orkesio SDK para Go)

Listagem e publicação de atualizações no Status do WhatsApp.

### StatusPosts.All

Percorre automaticamente todas as páginas de publicações do Status do WhatsApp.

**Quando usar:** Use para percorrer todas as publicações de Status da caixa sem gerenciar cursor manualmente.

**Rota da API:** Iterador de paginação que chama repetidamente GET /status-posts até esgotar os cursores.

```go
func (s *StatusPostsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Message, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `iter.Seq2[Message, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Message de Status por vez.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
for st, err := range client.StatusPosts.All(ctx, orkesio.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(st.ID, st.Text)
}
```

### StatusPosts.List

Lista uma página de publicações do Status do WhatsApp usando paginação por cursor.

**Quando usar:** Use para listar uma página das publicações recentes de Status do WhatsApp.

**Rota da API:** `GET /status-posts` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *StatusPostsService) List(ctx context.Context, opts ListOptions) (Page[Message], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `(Page[Message], *Response, error)`. Devolve Page[Message] com as publicações de Status da página e o cursor da próxima.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `NextCursor` | `string` | Marcador para solicitar a próxima página, ou vazio quando acabou. |
| `Total` | `*int` | Total estimado de registros quando solicitado ou suportado pelo endpoint. |
| `TotalCapped` | `bool` | Indica se o valor de Total atingiu o teto de contagem do servidor. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.StatusPosts.List(ctx, orkesio.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### StatusPosts.Post

Publica um novo Status no WhatsApp (texto, imagem, vídeo ou áudio). Atenção: o conteúdo fica imediatamente visível para contatos reais no WhatsApp e nunca é repetida automaticamente.

**Quando usar:** Use para publicar novidades em texto, foto, vídeo ou áudio no Status do WhatsApp.

**Rota da API:** `POST /status-posts` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *StatusPostsService) Post(ctx context.Context, params StatusPostCreateParams) (StatusPostResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Type` | `string` | Sim | Tipo do Status ("text", "image", "video" ou "audio"). |
| `params.Text` | `string` | Não | Texto do Status ou legenda da mídia. |
| `params.URL` | `string` | Não | Endereço público da mídia do Status. |
| `params.Base64` | `string` | Não | Conteúdo de mídia em base64. |
| `params.MimeType` | `string` | Não | Tipo MIME opcional da mídia. |
| `params.BackgroundColor` | `*int` | Não | Cor de fundo em inteiro ARGB para Status de texto. |
| `params.Font` | `*int` | Não | Índice numérico da fonte para Status de texto. |
| `params.Recipients` | `[]string` | Não | Lista opcional de contatos autorizados a ver este Status. |
| `params.MaxRecipients` | `*int` | Não | Teto opcional de contatos na audiência. |
| `params.GroupID` | `string` | Não | Identificador opcional de grupo para restringir a audiência. |

**Retorno:** `(StatusPostResult, *Response, error)`. Devolve StatusPostResult com a mensagem publicada e o resumo da audiência.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `Message` | Objeto Message da publicação no Status. |
| `Audience` | `*StatusPostAudience` | Resumo da audiência que recebeu o Status. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.StatusPosts.Post(ctx, orkesio.StatusPostCreateParams{
	Type: "text",
	Text: "Novidades no catálogo de hoje!",
})
if err != nil {
	return err
}
fmt.Println(res.Message.ID)
```

