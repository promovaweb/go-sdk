# Replies (Orkesio SDK para Go)

Criação, listagem, consulta, edição e exclusão de respostas rápidas da caixa de entrada.

### Replies.All

Percorre automaticamente todas as páginas de respostas rápidas cadastradas na caixa de entrada.

**Quando usar:** Use para carregar todas as respostas rápidas da caixa de entrada sem controlar paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /replies até esgotar os cursores.

```go
func (s *RepliesService) All(ctx context.Context, opts ListOptions) iter.Seq2[QuickReply, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `iter.Seq2[QuickReply, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma QuickReply por vez.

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
for rep, err := range client.Replies.All(ctx, orkesio.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(rep.ID, rep.Shortcut)
}
```

### Replies.Create

Cria uma nova resposta rápida na caixa de entrada. Nunca é repetida automaticamente.

**Quando usar:** Use para cadastrar um novo modelo de resposta rápida reutilizável pela equipe.

**Rota da API:** `POST /replies` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *RepliesService) Create(ctx context.Context, params ReplyCreateParams) (QuickReply, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Shortcut` | `string` | Sim | Texto de atalho da nova resposta. |
| `params.OnWhatsApp` | `*bool` | Não | Quando ligado, sincroniza também com o WhatsApp Business. |
| `params.Message.Amount` | `*DecimalAmount` | Não | Valor decimal da cobrança em DecimalAmount (omita para botão simples de copiar chave Pix). |
| `params.Message.Currency` | `string` | Não | Código ISO 4217 da moeda da cobrança (padrão BRL). |
| `params.Message.ReferenceID` | `string` | Não | Identificador de referência do pedido ou fatura. |
| `params.Message.OrderID` | `string` | Não | Identificador da mensagem de pedido recebida no WhatsApp vinculada à cobrança. |
| `params.Message.Title` | `string` | Não | Título exibido no cartão de cobrança. |
| `params.Message.Text` | `string` | Não | Observação ou descrição exibida na cobrança. |
| `params.Message.Footer` | `string` | Não | Texto de rodapé do cartão de cobrança. |
| `params.Message.Boleto` | `string` | Não | Linha digitável do boleto bancário. |
| `params.Message.Link` | `string` | Não | Link de pagamento aprovado pelo WhatsApp. |
| `params.Message.PixKey` | `string` | Não | Chave Pix ou código Pix Copia e Cola. |
| `params.Message.PixKeyType` | `string` | Não | Tipo da chave Pix ("cpf", "cnpj", "phone", "email" ou "evp"). |
| `params.Message.PixMerchantName` | `string` | Não | Nome do recebedor exibido no pagamento Pix. |
| `params.Message.InvoiceURL` | `string` | Não | Endereço público do PDF da fatura ou boleto. |
| `params.Message.InvoiceFilename` | `string` | Não | Nome do arquivo PDF exibido na fatura. |
| `params.Message.Type` | `string` | Sim | Tipo da mensagem ("text", "image", "video", "audio", "voice", "document", "location", "contacts", "poll", "buttons", "list" ou "payment"). |
| `params.Message.Text` | `string` | Não | Texto principal, legenda ou pergunta da enquete. |
| `params.Message.LinkPreview` | `*bool` | Não | Ativa ou desativa prévia automática de links. |
| `params.Message.LinkPreviewTitle` | `string` | Não | Título personalizado da prévia de link. |
| `params.Message.LinkPreviewDescription` | `string` | Não | Descrição personalizada da prévia de link. |
| `params.Message.LinkPreviewImageURL` | `string` | Não | URL da imagem da prévia de link. |
| `params.Message.LinkPreviewLarge` | `*bool` | Não | Solicita cartão grande na prévia de link. |
| `params.Message.URL` | `string` | Não | Endereço público do arquivo de mídia. |
| `params.Message.Base64` | `string` | Não | Mídia codificada em base64. |
| `params.Message.MimeType` | `string` | Não | Tipo MIME da mídia. |
| `params.Message.Filename` | `string` | Não | Nome do arquivo para documentos. |
| `params.Message.Thumbnail` | `string` | Não | Miniatura personalizada em base64. |
| `params.Message.ViewOnce` | `*bool` | Não | Envia imagem, vídeo ou voz como visualização única. |
| `params.Message.HD` | `*bool` | Não | Envia imagem ou vídeo em alta definição. |
| `params.Message.Animated` | `*bool` | Não | Envia vídeo como GIF animado. |
| `params.Message.Latitude` | `*float64` | Não | Coordenada norte-sul em graus decimais do ponto enviado no mapa. |
| `params.Message.Longitude` | `*float64` | Não | Coordenada leste-oeste em graus decimais do ponto enviado no mapa. |
| `params.Message.Name` | `string` | Não | Nome do local. |
| `params.Message.Address` | `string` | Não | Endereço físico do local. |
| `params.Message.Contacts.Name` | `string` | Sim | Nome de exibição do contato. |
| `params.Message.Contacts.Phones.Number` | `string` | Sim | Número de telefone com código do país. |
| `params.Message.Contacts.Phones.WAID` | `string` | Não | Identificador de conta WhatsApp em cartões recebidos. |
| `params.Message.Contacts.Email` | `string` | Não | E-mail opcional do contato. |
| `params.Message.Contacts.Organization` | `string` | Não | Empresa ou organização opcional do contato. |
| `params.Message.Contacts.URL` | `string` | Não | Site opcional do contato. |
| `params.Message.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Message.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Message.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Message.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Message.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Message.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Message.SelectableCount` | `*int` | Não | Limite de opções marcáveis na enquete. |
| `params.Message.Footer` | `string` | Não | Rodapé de mensagens interativas. |
| `params.Message.ButtonText` | `string` | Não | Rótulo do botão em mensagens de lista. |
| `params.Message.Legacy` | `*bool` | Não | Usa formato legado para botões ou listas. |
| `params.Message.Items.Name` | `string` | Não | Nome do item cobrado (usado no tipo payment). |
| `params.Message.Items.Quantity` | `int` | Não | Quantidade inteira maior ou igual a 1 (usado no tipo payment). |
| `params.Message.Items.Type` | `string` | Não | Tipo da mídia do álbum: "image" ou "video" (usado no tipo album). |
| `params.Message.Items.URL` | `string` | Não | URL pública da mídia do álbum. |
| `params.Message.Items.Base64` | `string` | Não | Conteúdo em base64 da mídia do álbum. |
| `params.Message.Items.MimeType` | `string` | Não | Tipo MIME opcional da mídia do álbum. |
| `params.Message.Items.Text` | `string` | Não | Legenda opcional da mídia do álbum. |
| `params.Message.Items.HD` | `*bool` | Não | Quando ligado, envia a imagem do álbum em alta definição. |

**Retorno:** `(QuickReply, *Response, error)`. Devolve a QuickReply criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da resposta rápida. |
| `Shortcut` | `string` | Texto de atalho usado para acionar a resposta. |
| `OnWhatsApp` | `bool` | Indica se está sincronizada com o WhatsApp Business. |
| `Message` | `*ReplyMessage` | Conteúdo da mensagem configurada na resposta rápida. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última alteração. |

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
rep, _, err := client.Replies.Create(ctx, orkesio.ReplyCreateParams{
	Shortcut: "boas-vindas",
	Message:  &orkesio.ReplyMessage{Type: "text", Text: "Olá! Como posso ajudar?"},
})
if err != nil {
	return err
}
fmt.Println(rep.ID)
```

### Replies.Delete

Exclui permanentemente uma resposta rápida da caixa de entrada. Ação irreversível. Nunca é repetida automaticamente.

**Quando usar:** Use para excluir definitivamente uma resposta rápida que não será mais utilizada.

**Rota da API:** `DELETE /replies/{reply_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *RepliesService) Delete(ctx context.Context, replyID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `replyID` | `string` | Sim | Identificador da resposta rápida a excluir. |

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
if _, err := client.Replies.Delete(ctx, "rep_exemplo_001"); err != nil {
	return err
}
```

### Replies.Get

Busca os detalhes e o conteúdo de uma resposta rápida específica pelo identificador.

**Quando usar:** Use para consultar o atalho e o conteúdo completo de uma resposta rápida específica.

**Rota da API:** `GET /replies/{reply_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *RepliesService) Get(ctx context.Context, replyID string) (QuickReply, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `replyID` | `string` | Sim | Identificador da resposta rápida consultada. |

**Retorno:** `(QuickReply, *Response, error)`. Devolve o objeto QuickReply encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da resposta rápida. |
| `Shortcut` | `string` | Texto de atalho usado para acionar a resposta. |
| `OnWhatsApp` | `bool` | Indica se está sincronizada com o WhatsApp Business. |
| `Message` | `*ReplyMessage` | Conteúdo da mensagem configurada na resposta rápida. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última alteração. |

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
rep, _, err := client.Replies.Get(ctx, "rep_exemplo_001")
if err != nil {
	return err
}
fmt.Println(rep.Shortcut)
```

### Replies.List

Lista uma página de respostas rápidas cadastradas na caixa de entrada usando paginação por cursor.

**Quando usar:** Use para listar uma página de respostas rápidas cadastradas na caixa de entrada.

**Rota da API:** `GET /replies` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *RepliesService) List(ctx context.Context, opts ListOptions) (Page[QuickReply], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `(Page[QuickReply], *Response, error)`. Devolve Page[QuickReply] com as respostas da página e o cursor da próxima.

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
page, _, err := client.Replies.List(ctx, orkesio.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Replies.Update

Atualiza o atalho ou o conteúdo de uma resposta rápida existente. Nunca é repetida automaticamente.

**Quando usar:** Use para corrigir o atalho ou o texto de uma resposta rápida existente.

**Rota da API:** `PATCH /replies` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *RepliesService) Update(ctx context.Context, params ReplyUpdateParams) (QuickReply, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.ReplyID` | `string` | Sim | Identificador da resposta rápida a editar. |
| `params.Shortcut` | `*string` | Não | Novo atalho textual. |
| `params.Message.Amount` | `*DecimalAmount` | Não | Valor decimal da cobrança em DecimalAmount (omita para botão simples de copiar chave Pix). |
| `params.Message.Currency` | `string` | Não | Código ISO 4217 da moeda da cobrança (padrão BRL). |
| `params.Message.ReferenceID` | `string` | Não | Identificador de referência do pedido ou fatura. |
| `params.Message.OrderID` | `string` | Não | Identificador da mensagem de pedido recebida no WhatsApp vinculada à cobrança. |
| `params.Message.Title` | `string` | Não | Título exibido no cartão de cobrança. |
| `params.Message.Text` | `string` | Não | Observação ou descrição exibida na cobrança. |
| `params.Message.Footer` | `string` | Não | Texto de rodapé do cartão de cobrança. |
| `params.Message.Boleto` | `string` | Não | Linha digitável do boleto bancário. |
| `params.Message.Link` | `string` | Não | Link de pagamento aprovado pelo WhatsApp. |
| `params.Message.PixKey` | `string` | Não | Chave Pix ou código Pix Copia e Cola. |
| `params.Message.PixKeyType` | `string` | Não | Tipo da chave Pix ("cpf", "cnpj", "phone", "email" ou "evp"). |
| `params.Message.PixMerchantName` | `string` | Não | Nome do recebedor exibido no pagamento Pix. |
| `params.Message.InvoiceURL` | `string` | Não | Endereço público do PDF da fatura ou boleto. |
| `params.Message.InvoiceFilename` | `string` | Não | Nome do arquivo PDF exibido na fatura. |
| `params.Message.Type` | `string` | Sim | Tipo da mensagem ("text", "image", "video", "audio", "voice", "document", "location", "contacts", "poll", "buttons", "list" ou "payment"). |
| `params.Message.Text` | `string` | Não | Texto principal, legenda ou pergunta da enquete. |
| `params.Message.LinkPreview` | `*bool` | Não | Ativa ou desativa prévia automática de links. |
| `params.Message.LinkPreviewTitle` | `string` | Não | Título personalizado da prévia de link. |
| `params.Message.LinkPreviewDescription` | `string` | Não | Descrição personalizada da prévia de link. |
| `params.Message.LinkPreviewImageURL` | `string` | Não | URL da imagem da prévia de link. |
| `params.Message.LinkPreviewLarge` | `*bool` | Não | Solicita cartão grande na prévia de link. |
| `params.Message.URL` | `string` | Não | Endereço público do arquivo de mídia. |
| `params.Message.Base64` | `string` | Não | Mídia codificada em base64. |
| `params.Message.MimeType` | `string` | Não | Tipo MIME da mídia. |
| `params.Message.Filename` | `string` | Não | Nome do arquivo para documentos. |
| `params.Message.Thumbnail` | `string` | Não | Miniatura personalizada em base64. |
| `params.Message.ViewOnce` | `*bool` | Não | Envia imagem, vídeo ou voz como visualização única. |
| `params.Message.HD` | `*bool` | Não | Envia imagem ou vídeo em alta definição. |
| `params.Message.Animated` | `*bool` | Não | Envia vídeo como GIF animado. |
| `params.Message.Latitude` | `*float64` | Não | Coordenada norte-sul em graus decimais do ponto enviado no mapa. |
| `params.Message.Longitude` | `*float64` | Não | Coordenada leste-oeste em graus decimais do ponto enviado no mapa. |
| `params.Message.Name` | `string` | Não | Nome do local. |
| `params.Message.Address` | `string` | Não | Endereço físico do local. |
| `params.Message.Contacts.Name` | `string` | Sim | Nome de exibição do contato. |
| `params.Message.Contacts.Phones.Number` | `string` | Sim | Número de telefone com código do país. |
| `params.Message.Contacts.Phones.WAID` | `string` | Não | Identificador de conta WhatsApp em cartões recebidos. |
| `params.Message.Contacts.Email` | `string` | Não | E-mail opcional do contato. |
| `params.Message.Contacts.Organization` | `string` | Não | Empresa ou organização opcional do contato. |
| `params.Message.Contacts.URL` | `string` | Não | Site opcional do contato. |
| `params.Message.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Message.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Message.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Message.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Message.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Message.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Message.SelectableCount` | `*int` | Não | Limite de opções marcáveis na enquete. |
| `params.Message.Footer` | `string` | Não | Rodapé de mensagens interativas. |
| `params.Message.ButtonText` | `string` | Não | Rótulo do botão em mensagens de lista. |
| `params.Message.Legacy` | `*bool` | Não | Usa formato legado para botões ou listas. |
| `params.Message.Items.Name` | `string` | Não | Nome do item cobrado (usado no tipo payment). |
| `params.Message.Items.Quantity` | `int` | Não | Quantidade inteira maior ou igual a 1 (usado no tipo payment). |
| `params.Message.Items.Type` | `string` | Não | Tipo da mídia do álbum: "image" ou "video" (usado no tipo album). |
| `params.Message.Items.URL` | `string` | Não | URL pública da mídia do álbum. |
| `params.Message.Items.Base64` | `string` | Não | Conteúdo em base64 da mídia do álbum. |
| `params.Message.Items.MimeType` | `string` | Não | Tipo MIME opcional da mídia do álbum. |
| `params.Message.Items.Text` | `string` | Não | Legenda opcional da mídia do álbum. |
| `params.Message.Items.HD` | `*bool` | Não | Quando ligado, envia a imagem do álbum em alta definição. |

**Retorno:** `(QuickReply, *Response, error)`. Devolve a QuickReply atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da resposta rápida. |
| `Shortcut` | `string` | Texto de atalho usado para acionar a resposta. |
| `OnWhatsApp` | `bool` | Indica se está sincronizada com o WhatsApp Business. |
| `Message` | `*ReplyMessage` | Conteúdo da mensagem configurada na resposta rápida. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última alteração. |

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
sc := "saudacao"
rep, _, err := client.Replies.Update(ctx, orkesio.ReplyUpdateParams{
	ReplyID:  "rep_exemplo_001",
	Shortcut: &sc,
})
if err != nil {
	return err
}
fmt.Println(rep.Shortcut)
```

