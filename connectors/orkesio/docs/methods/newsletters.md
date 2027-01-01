# Newsletters (Orkesio SDK para Go)

Criação, busca, acompanhamento, administração, edição e exclusão de publicações em Canais do WhatsApp.

### Newsletters.AcceptAdmin

Aceita um convite pendente para administrar um Canal do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use quando a caixa de entrada recebeu um convite para administrar um Canal do WhatsApp e deve aceitá-lo.

**Rota da API:** `POST /newsletters/admins/accept` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) AcceptAdmin(ctx context.Context, newsletterID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.AcceptAdmin(ctx, "canal_exemplo_001"); err != nil {
	return err
}
```

### Newsletters.AllPosts

Percorre automaticamente todas as páginas de publicações de um Canal do WhatsApp.

**Quando usar:** Use para ler todas as publicações de um Canal em sequência sem controlar o cursor.

**Rota da API:** Iterador de paginação que chama repetidamente GET /newsletters/{newsletter_id}/messages até esgotar os cursores.

```go
func (s *NewslettersService) AllPosts(ctx context.Context, newsletterID string, opts ListOptions) iter.Seq2[NewsletterPost, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `iter.Seq2[NewsletterPost, error]`. Devolve um iterador Go (iter.Seq2) que entrega um NewsletterPost por vez.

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
for post, err := range client.Newsletters.AllPosts(ctx, "canal_exemplo_001", orkesio.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(post.ID, post.Views)
}
```

### Newsletters.AllSearch

Percorre automaticamente todas as páginas de Canais públicos do WhatsApp encontrados na busca.

**Quando usar:** Use para percorrer todos os resultados de busca de Canais públicos sem paginação manual.

**Rota da API:** Iterador de paginação que chama repetidamente GET /newsletter-directory até esgotar os cursores.

```go
func (s *NewslettersService) AllSearch(ctx context.Context, params NewsletterSearchParams) iter.Seq2[Newsletter, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Termo obrigatório de pesquisa no diretório público. |

**Retorno:** `iter.Seq2[Newsletter, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Newsletter por vez.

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
for ch, err := range client.Newsletters.AllSearch(ctx, orkesio.NewsletterSearchParams{Search: "tecnologia", ListOptions: orkesio.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(ch.ID, ch.Name)
}
```

### Newsletters.Create

Cria um novo Canal do WhatsApp administrado pela caixa de entrada. Nunca é repetida automaticamente.

**Quando usar:** Use para lançar um novo Canal público do WhatsApp gerenciado pela empresa.

**Rota da API:** `POST /newsletters` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Create(ctx context.Context, params NewsletterCreateParams) (Newsletter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Sim | Nome público do novo Canal. |
| `params.Description` | `string` | Não | Descrição opcional do Canal. |
| `params.Picture.URL` | `string` | Não | Endereço público da imagem. |
| `params.Picture.Base64` | `string` | Não | Conteúdo da imagem em base64. |

**Retorno:** `(Newsletter, *Response, error)`. Devolve o objeto Newsletter recém-criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do Canal (por exemplo, 120363198765432109@newsletter). |
| `Name` | `string` | Nome público do Canal. |
| `Description` | `string` | Descrição exibida no perfil do Canal. |
| `PictureURL` | `string` | URL da imagem completa do Canal. |
| `PicturePreviewURL` | `string` | URL da miniatura da imagem do Canal. |
| `SubscriberCount` | `int` | Quantidade de seguidores reportada. |
| `Verified` | `bool` | Indica se o Canal possui selo de verificação do WhatsApp. |
| `InviteCode` | `string` | Chave pública do link de convite do Canal. |
| `ReactionMode` | `string` | Política de reações configurada no Canal. |
| `State` | `string` | Estado atual do ciclo de vida do Canal. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do Canal. |
| `Role` | `string` | Papel da caixa de entrada no Canal ("owner", "admin" ou "subscriber"). |
| `Muted` | `bool` | Indica se as notificações do Canal estão silenciadas. |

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
ch, _, err := client.Newsletters.Create(ctx, orkesio.NewsletterCreateParams{
	Name:        "Novidades da Empresa",
	Description: "Comunicados oficiais e lançamentos.",
})
if err != nil {
	return err
}
fmt.Println(ch.ID)
```

### Newsletters.Delete

Exclui permanentemente um Canal do WhatsApp do qual a caixa de entrada é dona. Ação irreversível: encerra o Canal para todos os seguidores. Nunca é repetida automaticamente.

**Quando usar:** Use quando precisar encerrar e apagar definitivamente um Canal próprio.

**Rota da API:** `DELETE /newsletters/{newsletter_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Delete(ctx context.Context, newsletterID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.Delete(ctx, "canal_exemplo_001"); err != nil {
	return err
}
```

### Newsletters.DeletePost

Exclui permanentemente uma publicação de um Canal do WhatsApp. Ação irreversível para todos os seguidores. Nunca é repetida automaticamente.

**Quando usar:** Use para apagar definitivamente uma publicação de um Canal do WhatsApp.

**Rota da API:** `DELETE /newsletters/{newsletter_id}/messages/{message_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) DeletePost(ctx context.Context, newsletterID, messageID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |
| `messageID` | `string` | Sim | Identificador único da mensagem dentro da caixa de entrada. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.DeletePost(ctx, "canal_exemplo_001", "msg_post_001"); err != nil {
	return err
}
```

### Newsletters.EditPost

Edita o texto ou a legenda de uma publicação existente em um Canal do WhatsApp. Atenção: altera conteúdo visível para todos os seguidores. Nunca é repetida automaticamente.

**Quando usar:** Use para corrigir o texto ou a legenda de uma publicação já feita no Canal.

**Rota da API:** `PATCH /newsletters/messages` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) EditPost(ctx context.Context, params NewsletterEditPostParams) (NewsletterPost, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.NewsletterID` | `string` | Sim | Identificador do Canal. |
| `params.MessageID` | `string` | Sim | Identificador da publicação a editar. |
| `params.Text` | `string` | Não | Novo texto para publicações somente texto. |
| `params.Caption` | `string` | Não | Nova legenda para publicações com mídia. |

**Retorno:** `(NewsletterPost, *Response, error)`. Devolve o NewsletterPost atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da publicação. |
| `ServerID` | `int` | Número sequencial da publicação no servidor do WhatsApp. |
| `SentAt` | `*time.Time` | Data e hora em UTC em que foi publicada. |
| `Views` | `int` | Quantidade de visualizações registradas. |
| `Reactions` | `map[string]int` | Contagem de reações agrupada por emoji. |
| `Message` | `*Message` | Objeto de mensagem subjacente com o conteúdo da publicação. |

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
post, _, err := client.Newsletters.EditPost(ctx, orkesio.NewsletterEditPostParams{
	NewsletterID: "canal_exemplo_001",
	MessageID:    "msg_post_001",
	Text:         "Texto atualizado do comunicado.",
})
if err != nil {
	return err
}
fmt.Println(post.ID)
```

### Newsletters.Follow

Passa a seguir um Canal do WhatsApp com a caixa de entrada atual. Nunca é repetida automaticamente.

**Quando usar:** Use para começar a acompanhar publicações de um Canal do WhatsApp.

**Rota da API:** `POST /newsletters/follow` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Follow(ctx context.Context, newsletterID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.Follow(ctx, "canal_exemplo_001"); err != nil {
	return err
}
```

### Newsletters.Get

Busca os metadados completos de um Canal do WhatsApp pelo identificador.

**Quando usar:** Use para consultar seguidores, papel da conta e metadados de um Canal específico.

**Rota da API:** `GET /newsletters/{newsletter_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Get(ctx context.Context, newsletterID string) (Newsletter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |

**Retorno:** `(Newsletter, *Response, error)`. Devolve o objeto Newsletter com nome, seguidores, verificação e papel da caixa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do Canal (por exemplo, 120363198765432109@newsletter). |
| `Name` | `string` | Nome público do Canal. |
| `Description` | `string` | Descrição exibida no perfil do Canal. |
| `PictureURL` | `string` | URL da imagem completa do Canal. |
| `PicturePreviewURL` | `string` | URL da miniatura da imagem do Canal. |
| `SubscriberCount` | `int` | Quantidade de seguidores reportada. |
| `Verified` | `bool` | Indica se o Canal possui selo de verificação do WhatsApp. |
| `InviteCode` | `string` | Chave pública do link de convite do Canal. |
| `ReactionMode` | `string` | Política de reações configurada no Canal. |
| `State` | `string` | Estado atual do ciclo de vida do Canal. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do Canal. |
| `Role` | `string` | Papel da caixa de entrada no Canal ("owner", "admin" ou "subscriber"). |
| `Muted` | `bool` | Indica se as notificações do Canal estão silenciadas. |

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
ch, _, err := client.Newsletters.Get(ctx, "canal_exemplo_001")
if err != nil {
	return err
}
fmt.Println(ch.Name, ch.SubscriberCount)
```

### Newsletters.GetInvite

Consulta uma prévia de um Canal do WhatsApp a partir da chave de convite pública.

**Quando usar:** Use para pré-visualizar um Canal a partir da chave pública do link de convite.

**Rota da API:** `GET /newsletter-invites/{key}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) GetInvite(ctx context.Context, key string) (Newsletter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `key` | `string` | Sim | Chave pública do link de convite do Canal. |

**Retorno:** `(Newsletter, *Response, error)`. Devolve o objeto Newsletter correspondente ao convite.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do Canal (por exemplo, 120363198765432109@newsletter). |
| `Name` | `string` | Nome público do Canal. |
| `Description` | `string` | Descrição exibida no perfil do Canal. |
| `PictureURL` | `string` | URL da imagem completa do Canal. |
| `PicturePreviewURL` | `string` | URL da miniatura da imagem do Canal. |
| `SubscriberCount` | `int` | Quantidade de seguidores reportada. |
| `Verified` | `bool` | Indica se o Canal possui selo de verificação do WhatsApp. |
| `InviteCode` | `string` | Chave pública do link de convite do Canal. |
| `ReactionMode` | `string` | Política de reações configurada no Canal. |
| `State` | `string` | Estado atual do ciclo de vida do Canal. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do Canal. |
| `Role` | `string` | Papel da caixa de entrada no Canal ("owner", "admin" ou "subscriber"). |
| `Muted` | `bool` | Indica se as notificações do Canal estão silenciadas. |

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
ch, _, err := client.Newsletters.GetInvite(ctx, "ChaveConviteExemplo")
if err != nil {
	return err
}
fmt.Println(ch.Name)
```

### Newsletters.InviteAdmin

Convida outro usuário do WhatsApp para administrar o Canal. Atenção: envia convite ao usuário real. Nunca é repetida automaticamente.

**Quando usar:** Use para convidar outro número da equipe para administrar o Canal.

**Rota da API:** `POST /newsletters/admins` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) InviteAdmin(ctx context.Context, params NewsletterAdminParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.NewsletterID` | `string` | Sim | Identificador do Canal. |
| `params.UserID` | `string` | Sim | Telefone ou JID do usuário convidado. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.InviteAdmin(ctx, orkesio.NewsletterAdminParams{
	NewsletterID: "canal_exemplo_001",
	UserID:       "5511999990001",
}); err != nil {
	return err
}
```

### Newsletters.List

Lista todos os Canais do WhatsApp seguidos ou administrados pela caixa de entrada.

**Quando usar:** Use para listar todos os Canais seguidos ou administrados pela caixa de entrada.

**Rota da API:** `GET /newsletters` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) List(ctx context.Context) ([]Newsletter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Newsletter, *Response, error)`. Devolve a lista de Newsletter e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do Canal (por exemplo, 120363198765432109@newsletter). |
| `Name` | `string` | Nome público do Canal. |
| `Description` | `string` | Descrição exibida no perfil do Canal. |
| `PictureURL` | `string` | URL da imagem completa do Canal. |
| `PicturePreviewURL` | `string` | URL da miniatura da imagem do Canal. |
| `SubscriberCount` | `int` | Quantidade de seguidores reportada. |
| `Verified` | `bool` | Indica se o Canal possui selo de verificação do WhatsApp. |
| `InviteCode` | `string` | Chave pública do link de convite do Canal. |
| `ReactionMode` | `string` | Política de reações configurada no Canal. |
| `State` | `string` | Estado atual do ciclo de vida do Canal. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do Canal. |
| `Role` | `string` | Papel da caixa de entrada no Canal ("owner", "admin" ou "subscriber"). |
| `Muted` | `bool` | Indica se as notificações do Canal estão silenciadas. |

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
list, _, err := client.Newsletters.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(list))
```

### Newsletters.ListPosts

Lista uma página de publicações de um Canal do WhatsApp usando paginação por cursor.

**Quando usar:** Use para consultar uma página de publicações de um Canal com visualizações e reações.

**Rota da API:** `GET /newsletters/{newsletter_id}/messages` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) ListPosts(ctx context.Context, newsletterID string, opts ListOptions) (Page[NewsletterPost], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `(Page[NewsletterPost], *Response, error)`. Devolve Page[NewsletterPost] com as publicações, visualizações e reações.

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
page, _, err := client.Newsletters.ListPosts(ctx, "canal_exemplo_001", orkesio.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Newsletters.MarkPostsViewed

Marca publicações de um Canal do WhatsApp como visualizadas. Nunca é repetida automaticamente.

**Quando usar:** Use para registrar que determinadas publicações de um Canal foram visualizadas.

**Rota da API:** `POST /newsletters/messages/viewed` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) MarkPostsViewed(ctx context.Context, params NewsletterMarkViewedParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.NewsletterID` | `string` | Sim | Identificador do Canal. |
| `params.ServerIDs` | `[]int` | Sim | Lista de números sequenciais das publicações a marcar. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.MarkPostsViewed(ctx, orkesio.NewsletterMarkViewedParams{
	NewsletterID: "canal_exemplo_001",
	ServerIDs:    []int{101, 102},
}); err != nil {
	return err
}
```

### Newsletters.ReactToPost

Adiciona ou remove uma reação com emoji em uma publicação de um Canal do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para adicionar ou remover um emoji de reação em uma publicação de Canal.

**Rota da API:** `POST /newsletters/messages/reactions` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) ReactToPost(ctx context.Context, params NewsletterReactPostParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.NewsletterID` | `string` | Sim | Identificador do Canal. |
| `params.MessageID` | `string` | Sim | Identificador da publicação. |
| `params.Emoji` | `string` | Sim | Emoji da reação ou vazio para remover. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.ReactToPost(ctx, orkesio.NewsletterReactPostParams{
	NewsletterID: "canal_exemplo_001",
	MessageID:    "msg_post_001",
	Emoji:        "❤️",
}); err != nil {
	return err
}
```

### Newsletters.RemoveAdmin

Remove um administrador de um Canal do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para retirar permissões de administração de um usuário no Canal.

**Rota da API:** `DELETE /newsletters/{newsletter_id}/admins/{user_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) RemoveAdmin(ctx context.Context, newsletterID, userID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |
| `userID` | `string` | Sim | Telefone ou JID do administrador a remover. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.RemoveAdmin(ctx, "canal_exemplo_001", "5511999990001"); err != nil {
	return err
}
```

### Newsletters.RevokeAdminInvite

Cancela um convite pendente de administração de um Canal do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para cancelar um convite de administração que ainda não foi aceito.

**Rota da API:** `DELETE /newsletters/{newsletter_id}/admin-invites/{user_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) RevokeAdminInvite(ctx context.Context, newsletterID, userID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |
| `userID` | `string` | Sim | Telefone ou JID do usuário cujo convite será cancelado. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.RevokeAdminInvite(ctx, "canal_exemplo_001", "5511999990001"); err != nil {
	return err
}
```

### Newsletters.Search

Pesquisa Canais públicos no diretório do WhatsApp usando paginação por cursor.

**Quando usar:** Use para pesquisar Canais públicos no diretório do WhatsApp por palavra-chave.

**Rota da API:** `GET /newsletter-directory` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Search(ctx context.Context, params NewsletterSearchParams) (Page[Newsletter], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Search` | `string` | Não | Termo obrigatório de pesquisa no diretório público. |

**Retorno:** `(Page[Newsletter], *Response, error)`. Devolve Page[Newsletter] com os Canais encontrados na página.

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
page, _, err := client.Newsletters.Search(ctx, orkesio.NewsletterSearchParams{Search: "notícias", ListOptions: orkesio.ListOptions{Limit: 10}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Newsletters.SubscribeLiveUpdates

Ativa temporariamente o recebimento de atualizações ao vivo de visualizações e reações de um Canal do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use quando quiser receber eventos em tempo real de visualizações e reações de um Canal.

**Rota da API:** `POST /newsletters/{newsletter_id}/live-updates` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) SubscribeLiveUpdates(ctx context.Context, newsletterID string) (NewsletterLiveUpdates, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |

**Retorno:** `(NewsletterLiveUpdates, *Response, error)`. Devolve NewsletterLiveUpdates indicando por quantos segundos a assinatura permanece ativa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ExpiresIn` | `int` | Tempo de validade da assinatura em segundos. |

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
sub, _, err := client.Newsletters.SubscribeLiveUpdates(ctx, "canal_exemplo_001")
if err != nil {
	return err
}
fmt.Println(sub.ExpiresIn)
```

### Newsletters.TransferOwner

Transfere a propriedade de um Canal do WhatsApp para outro usuário. Atenção: ação sensível que entrega o controle principal do Canal e só pode ser revertida pelo novo dono. Nunca é repetida automaticamente.

**Quando usar:** Use para transferir a titularidade principal de um Canal para outro número.

**Rota da API:** `POST /newsletters/owner` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) TransferOwner(ctx context.Context, params NewsletterTransferOwnerParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.NewsletterID` | `string` | Sim | Identificador do Canal. |
| `params.UserID` | `string` | Sim | Telefone ou JID do novo proprietário. |
| `params.StayAdmin` | `*bool` | Não | Quando ligado, mantém o dono anterior como administrador. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
stay := true
if _, err := client.Newsletters.TransferOwner(ctx, orkesio.NewsletterTransferOwnerParams{
	NewsletterID: "canal_exemplo_001",
	UserID:       "5511999990002",
	StayAdmin:    &stay,
}); err != nil {
	return err
}
```

### Newsletters.Unfollow

Deixa de seguir um Canal do WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para deixar de seguir um Canal do WhatsApp.

**Rota da API:** `DELETE /newsletters/{newsletter_id}/follow` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Unfollow(ctx context.Context, newsletterID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `newsletterID` | `string` | Sim | Identificador do Canal do WhatsApp (por exemplo, 120363198765432109@newsletter). |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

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
if _, err := client.Newsletters.Unfollow(ctx, "canal_exemplo_001"); err != nil {
	return err
}
```

### Newsletters.Update

Atualiza exatamente um atributo de um Canal do WhatsApp por chamada. Se zero ou mais de um campo alterável forem preenchidos, falha localmente com ErrOneChangePerRequest antes de chamar a API. Nunca é repetida automaticamente.

**Quando usar:** Use para alterar exatamente um atributo por vez (nome, descrição, foto, reações ou mudo) de um Canal.

**Rota da API:** `PATCH /newsletters` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *NewslettersService) Update(ctx context.Context, params NewsletterUpdateParams) (Newsletter, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.NewsletterID` | `string` | Sim | Identificador do Canal a alterar. |
| `params.Name` | `*string` | Não | Novo nome público do Canal. |
| `params.Description` | `*string` | Não | Nova descrição do Canal. |
| `params.Picture.URL` | `string` | Não | Endereço público da imagem. |
| `params.Picture.Base64` | `string` | Não | Conteúdo da imagem em base64. |
| `params.ReactionMode` | `*string` | Não | Nova política de reações permitidas. |
| `params.Muted` | `*bool` | Não | Silencia (true) ou reativa (false) as notificações do Canal. |

**Retorno:** `(Newsletter, *Response, error)`. Devolve o objeto Newsletter atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador do Canal (por exemplo, 120363198765432109@newsletter). |
| `Name` | `string` | Nome público do Canal. |
| `Description` | `string` | Descrição exibida no perfil do Canal. |
| `PictureURL` | `string` | URL da imagem completa do Canal. |
| `PicturePreviewURL` | `string` | URL da miniatura da imagem do Canal. |
| `SubscriberCount` | `int` | Quantidade de seguidores reportada. |
| `Verified` | `bool` | Indica se o Canal possui selo de verificação do WhatsApp. |
| `InviteCode` | `string` | Chave pública do link de convite do Canal. |
| `ReactionMode` | `string` | Política de reações configurada no Canal. |
| `State` | `string` | Estado atual do ciclo de vida do Canal. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação do Canal. |
| `Role` | `string` | Papel da caixa de entrada no Canal ("owner", "admin" ou "subscriber"). |
| `Muted` | `bool` | Indica se as notificações do Canal estão silenciadas. |

**Erros para tratar:**

- `ErrOneChangePerRequest`: Zero ou mais de um campo alterável foi preenchido. Envie exatamente uma alteração por chamada.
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
desc := "Comunicados semanais."
ch, _, err := client.Newsletters.Update(ctx, orkesio.NewsletterUpdateParams{
	NewsletterID: "canal_exemplo_001",
	Description:  &desc,
})
if err != nil {
	return err
}
fmt.Println(ch.Description)
```

