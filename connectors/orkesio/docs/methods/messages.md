# Messages (Orkesio SDK para Go)

Envio de mensagens de todos os tipos suportados, listagem, edição, exclusão, reações, fixação, recibos, leitura, download de mídia e atualização de status de cobrança.

### Messages.Activity

Consulta o resumo de volume de mensagens enviadas e recebidas nas últimas 24 horas, além de inventário da caixa e falhas recentes de webhook.

**Quando usar:** Use para consultar o volume das últimas 24 horas e identificar erros recentes de webhook na caixa.

**Rota da API:** `GET /messages/activity` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Activity(ctx context.Context) (MessageActivity, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(MessageActivity, *Response, error)`. Devolve MessageActivity com contadores diretos, de grupos, faixas horárias e contatos alcançados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GeneratedAt` | `string` | Data e hora em UTC em que o resumo foi gerado. |
| `Coverage` | `string` | Abrangência dos dados usados no cálculo (por exemplo, available_local_records). |
| `SentAPI` | `int64` | Mensagens diretas enviadas via API na janela. |
| `SentOther` | `int64` | Mensagens diretas enviadas pelo celular ou WhatsApp Web na janela. |
| `Received` | `int64` | Mensagens diretas recebidas na janela. |
| `GroupSentAPI` | `int64` | Mensagens em grupo enviadas via API na janela. |
| `GroupSentOther` | `int64` | Mensagens em grupo enviadas pelo celular ou WhatsApp Web na janela. |
| `GroupReceived` | `int64` | Mensagens em grupo recebidas na janela. |
| `Buckets` | `[]MessageActivityBucket` | Contadores quebrados por faixa horária. |
| `Contacts` | `*MessageActivityContacts` | Resumo de contatos abordados e retornos obtidos, quando disponível. |
| `ContactsUnavailable` | `string` | Motivo quando as métricas de contatos não estão disponíveis. |
| `Inventory` | `*MessageActivityInventory` | Totais atuais de conversas, contatos da agenda e grupos. |
| `SessionReady` | `bool` | Indica se a sessão WhatsApp estava pronta no momento da coleta. |
| `WebhookCaptureStartedAt` | `string` | Data e hora em UTC de início da captura de erros de webhook. |
| `WebhookErrors` | `[]MessageActivityWebhookError` | Lista de falhas recentes na entrega de webhooks. |
| `WindowStartAt` | `string` | Início em UTC da janela de 24 horas analisada. |
| `WindowEndAt` | `string` | Fim em UTC da janela de 24 horas analisada. |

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
act, _, err := client.Messages.Activity(ctx)
if err != nil {
	return err
}
fmt.Println(act.SentAPI, act.Received)
```

### Messages.All

Percorre automaticamente todas as páginas de mensagens que atendem aos filtros informados.

**Quando usar:** Use para percorrer todo o histórico filtrado de mensagens sem controlar o cursor manualmente.

**Rota da API:** Iterador de paginação que chama repetidamente GET /messages até esgotar os cursores.

```go
func (s *MessagesService) All(ctx context.Context, params MessageListParams) iter.Seq2[Message, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.ChatID` | `string` | Não | Filtra mensagens de uma conversa específica. |
| `params.Search` | `string` | Não | Busca textual no conteúdo das mensagens. |
| `params.MessageID` | `string` | Não | Filtra por um identificador exato de mensagem. |
| `params.Category` | `string` | Não | Filtra por categoria ("conversation", "unsent" ou "event"). |
| `params.Type` | `string` | Não | Filtra pelo tipo de conteúdo da mensagem. |
| `params.Direction` | `string` | Não | Filtra pela direção ("in" ou "out"). |
| `params.Referral` | `string` | Não | Filtra mensagens com origem de anúncio ou referência. |
| `params.ReferralSourceID` | `string` | Não | Filtra pelo ID do anúncio ou publicação de origem. |
| `params.Starred` | `*bool` | Não | Filtra mensagens favoritadas (true) ou não favoritadas (false). |
| `params.TrackSource` | `string` | Não | Filtra pelo rótulo de origem informado no envio. |
| `params.TrackID` | `string` | Não | Filtra pelo identificador de rastreamento informado no envio. |
| `params.Status` | `string` | Não | Filtra pelo estado de entrega da saída. |
| `params.After` | `string` | Não | Retorna mensagens enviadas após esta data e hora em UTC (RFC 3339). |
| `params.Before` | `string` | Não | Retorna mensagens enviadas antes desta data e hora em UTC (RFC 3339). |

**Retorno:** `iter.Seq2[Message, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Message por vez.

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
for msg, err := range client.Messages.All(ctx, orkesio.MessageListParams{ChatID: "chat_exemplo_001", ListOptions: orkesio.ListOptions{Limit: 50}}) {
	if err != nil {
		return err
	}
	fmt.Println(msg.ID, msg.Text)
}
```

### Messages.Delete

Apaga uma mensagem para todos os participantes da conversa. Atenção: ação irreversível e visível para pessoas reais no WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use quando precisar apagar para todos uma mensagem enviada por engano.

**Rota da API:** `DELETE /messages/{message_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Delete(ctx context.Context, messageID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `messageID` | `string` | Sim | Identificador da mensagem a apagar para todos. |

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
if _, err := client.Messages.Delete(ctx, "msg_exemplo_001"); err != nil {
	return err
}
```

### Messages.DownloadMedia

Gera uma URL pública temporária (válida por 48 horas, que abre sem token) para baixar a mídia de uma mensagem, com opção de base64 ou transcrição de áudio. Para baixar o arquivo com segurança em Go, use Client.DownloadMediaTo ou Client.DownloadMediaURL. Nunca é repetida automaticamente.

**Quando usar:** Use para obter o link temporário (48h) de uma imagem, documento ou áudio recebido, ou pedir a transcrição de um áudio.

**Rota da API:** `POST /messages/media` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) DownloadMedia(ctx context.Context, params DownloadMediaParams) (MediaDownload, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageID` | `string` | Sim | Identificador da mensagem que contém a mídia. |
| `params.Item` | `string` | Não | Seleciona mídia secundária ("header", "cards.0" ou "audio"). |
| `params.Base64` | `*bool` | Não | Quando ligado, inclui o arquivo em base64 na resposta. |
| `params.AudioFormat` | `string` | Não | Formato de conversão de áudio quando suportado. |
| `params.Transcribe` | `*bool` | Não | Quando ligado, solicita a transcrição do áudio em texto. |
| `params.Quoted` | `*bool` | Não | Quando ligado, baixa a mídia da mensagem citada. |

**Retorno:** `(MediaDownload, *Response, error)`. Devolve MediaDownload com URL temporária, tipo MIME, base64 opcional e transcrição opcional.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `URL` | `string` | URL pública temporária válida por 48 horas para baixar o arquivo sem enviar credenciais. |
| `MimeType` | `string` | Tipo MIME detectado da mídia. |
| `Base64` | `string` | Conteúdo em base64 quando solicitado. |
| `Transcription` | `string` | Texto transcrito do áudio quando solicitado. |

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
transcribe := true
media, _, err := client.Messages.DownloadMedia(ctx, orkesio.DownloadMediaParams{
	MessageID:  "msg_exemplo_001",
	Transcribe: &transcribe,
})
if err != nil {
	return err
}
fmt.Println(media.URL, media.Transcription)
```

### Messages.Edit

Edita o texto de uma mensagem já enviada ou reagenda uma mensagem programada. Atenção: altera conteúdo visível para pessoas reais no WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para corrigir o texto de uma mensagem já enviada ou alterar o horário de uma mensagem agendada.

**Rota da API:** `PATCH /messages` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Edit(ctx context.Context, params MessageEditParams) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageID` | `string` | Sim | Identificador da mensagem a alterar. |
| `params.Text` | `string` | Não | Novo texto da mensagem. |
| `params.ScheduledAt` | `*time.Time` | Não | Nova data e hora em UTC para mensagens agendadas. |

**Retorno:** `(Message, *Response, error)`. Devolve o objeto Message atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da mensagem dentro da caixa de entrada. |
| `ChatID` | `string` | Identificador da conversa à qual a mensagem pertence. |
| `Author` | `*Author` | Remetente da mensagem. |
| `Direction` | `string` | Sentido da mensagem ("in" recebida do contato ou "out" enviada pela caixa). |
| `SentBy` | `string` | Origem do envio ("api", "automation", "campaign", "phone" ou "web"). |
| `User` | `*MessageUser` | Acesso com escopo responsável pelo envio, quando aplicável. |
| `SentAt` | `*time.Time` | Data e hora em UTC do envio da mensagem. |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC programadas para mensagens agendadas. |
| `Category` | `string` | Categoria da mensagem ("conversation", "unsent" ou "event"). |
| `Type` | `string` | Tipo de conteúdo ("text", "image", "video", "payment", entre outros). |
| `Text` | `string` | Texto principal ou legenda da mídia. |
| `DisplayText` | `string` | Resumo textual único pronto para exibição em listas. |
| `Status` | `string` | Estado de entrega da saída ("queued", "pending", "delivered", "read", "played", "failed" ou "scheduled"). O estado "queued" significa enfileirada, ainda não entregue. |
| `Error` | `*MessageError` | Detalhes da falha quando Status é "failed". |
| `ReplyTo` | `string` | Identificador da mensagem respondida, quando houver. |
| `Quoted` | `*QuotedMessage` | Resumo da mensagem citada, quando houver. |
| `CampaignID` | `string` | Identificador da campanha que originou a mensagem, quando aplicável. |
| `TrackSource` | `string` | Rótulo de origem informado no envio e ecoado de volta. |
| `TrackID` | `string` | Identificador de rastreamento informado no envio (não é chave de idempotência). |
| `URL` | `string` | Endereço da mídia quando presente. |
| `MimeType` | `string` | Tipo MIME da mídia quando presente. |
| `Filename` | `string` | Nome do arquivo em documentos. |
| `Size` | `int64` | Tamanho da mídia em bytes. |
| `Width` | `int` | Largura da imagem ou vídeo em pixels. |
| `Height` | `int` | Altura da imagem ou vídeo em pixels. |
| `Edited` | `string` | Identificador da mensagem original quando foi editada. |
| `Deleted` | `bool` | Indica se a mensagem foi apagada para todos. |
| `Pinned` | `bool` | Indica se a mensagem está fixada na conversa. |
| `PinnedUntil` | `*time.Time` | Data e hora em UTC de expiração da fixação. |
| `Device` | `string` | Plataforma do aparelho que enviou a mensagem. |
| `Forwarded` | `bool` | Indica se a mensagem foi encaminhada. |
| `ForwardedFrom` | `*MessageForwardedFrom` | Origem do Canal quando encaminhada de uma newsletter. |
| `AlbumID` | `string` | Identificador que agrupa mídias de um mesmo álbum. |
| `Reactions` | `[]MessageReactionSummary` | Resumo das reações com emoji aplicadas à mensagem. |
| `Mentions` | `[]string` | Lista de JIDs mencionados no texto. |
| `Referral` | `*MessageReferral` | Metadados de anúncio Click-to-WhatsApp associado. |
| `SendRequest` | `json.RawMessage` | JSON bruto da requisição original de envio, quando disponível. |
| `Warning` | `*MessageWarning` | Aviso não fatal registrado durante a entrega. |
| `Starred` | `bool` | Indica se a mensagem está favoritada. |
| `Footer` | `string` | Texto de rodapé de mensagens interativas. |
| `LinkPreview` | `bool` | Indica se foi gerada prévia de link. |
| `BackgroundARGB` | `string` | Cor de fundo em formato ARGB para Status de texto. |
| `TextARGB` | `string` | Cor do texto em formato ARGB para Status de texto. |
| `Font` | `int` | Índice numérico da fonte usada. |
| `LinkPreviewURL` | `string` | Endereço exibido na prévia de link. |
| `LinkPreviewTitle` | `string` | Título exibido na prévia de link. |
| `LinkPreviewDescription` | `string` | Descrição exibida na prévia de link. |
| `LinkPreviewThumbnail` | `string` | Miniatura em base64 da prévia de link. |
| `SHA256` | `string` | Hash SHA-256 do arquivo de mídia. |
| `DurationSeconds` | `int` | Duração em segundos de áudio, vídeo ou chamada. |
| `ViewOnce` | `bool` | Indica se a mídia é de visualização única. |
| `Animated` | `bool` | Indica se vídeo ou figurinha é animado. |
| `Thumbnail` | `string` | Miniatura da mídia em base64. |
| `Transcription` | `string` | Transcrição em texto de mensagem de áudio, quando disponível. |
| `AudioURL` | `string` | URL do áudio de figurinhas com som. |
| `AudioMimeType` | `string` | Tipo MIME do áudio da figurinha. |
| `AudioSize` | `int64` | Tamanho em bytes do áudio da figurinha. |
| `AudioDurationSeconds` | `int` | Duração em segundos do áudio da figurinha. |
| `Latitude` | `*float64` | Latitude da localização enviada. |
| `Longitude` | `*float64` | Longitude da localização enviada. |
| `Name` | `string` | Nome do local, contato ou pacote de figurinhas. |
| `Address` | `string` | Endereço físico da localização. |
| `Contacts` | `[]ContactCard` | Lista de cartões de contato recebidos. |
| `Choices` | `[]MessageChoice` | Opções de enquete, botões ou lista. |
| `SelectableCount` | `int` | Limite de opções marcáveis na enquete. |
| `Results` | `*PollResults` | Contagem ao vivo de votos da enquete. |
| `Poll` | `*MessageRef` | Referência à enquete alvo em mensagens de voto. |
| `ButtonText` | `string` | Rótulo do botão de mensagens de lista. |
| `Cards` | `[]CarouselCard` | Cartões de uma mensagem de carrossel. |
| `FlowID` | `string` | Identificador do WhatsApp Flow. |
| `FlowName` | `string` | Nome do WhatsApp Flow. |
| `FlowToken` | `Secret` | Token secreto associado ao WhatsApp Flow. |
| `FlowAction` | `string` | Ação configurada no WhatsApp Flow. |
| `FlowActionPayload` | `*FlowActionPayload` | Tela e parâmetros iniciais do WhatsApp Flow. |
| `Mode` | `string` | Modo da mensagem interativa ou Flow. |
| `Kind` | `string` | Tipo de resposta interativa recebida. |
| `OptionID` | `string` | Identificador da opção escolhida em resposta interativa. |
| `Description` | `string` | Descrição do evento, pedido ou produto. |
| `Response` | `string` | Resposta de confirmação de evento (RSVP) ou seleção interativa. |
| `ItemCount` | `int` | Quantidade de itens em uma mensagem de pedido. |
| `Total` | `*DecimalAmount` | Valor total exato do pedido em DecimalAmount. |
| `Currency` | `string` | Código ISO 4217 da moeda. |
| `ProductID` | `string` | Identificador do produto do catálogo em mensagens de produto. |
| `Price` | `*DecimalAmount` | Preço do produto em DecimalAmount. |
| `SalePrice` | `*DecimalAmount` | Preço promocional do produto em DecimalAmount. |
| `ImageURL` | `string` | URL da imagem de capa em mensagens de pedido ou produto. |
| `ImageMimeType` | `string` | Tipo MIME da imagem de capa. |
| `ImageSize` | `int64` | Tamanho em bytes da imagem de capa. |
| `ImageSHA256` | `string` | Hash SHA-256 da imagem de capa. |
| `ImageWidth` | `int` | Largura em pixels da imagem de capa. |
| `ImageHeight` | `int` | Altura em pixels da imagem de capa. |
| `ImageThumbnail` | `string` | Miniatura em base64 da imagem de capa. |
| `ReferenceID` | `string` | Identificador de referência da cobrança. |
| `Amount` | `*DecimalAmount` | Valor exato da cobrança em DecimalAmount. |
| `Items` | `json.RawMessage` | JSON bruto dos itens de cobrança ou das mídias de um álbum. |
| `Boleto` | `string` | Linha digitável do boleto em mensagens de cobrança. |
| `Link` | `string` | Link externo de pagamento. |
| `Card` | `bool` | Indica se o pagamento com cartão está habilitado na cobrança. |
| `PaymentStatus` | `string` | Estado atual da cobrança. |
| `PixKey` | `string` | Chave Pix ou código Pix Copia e Cola da cobrança. |
| `PixKeyType` | `string` | Tipo da chave Pix informada. |
| `PixMerchantName` | `string` | Nome do recebedor exibido no Pix. |
| `GroupID` | `string` | Identificador do grupo em convites de grupo. |
| `Code` | `string` | Código do convite de grupo. |
| `ExpiresAt` | `string` | Data e hora em UTC de expiração do convite. |
| `NewsletterID` | `string` | Identificador do Canal em convites de Canal. |
| `Role` | `string` | Papel oferecido em convites de administração de Canal. |
| `Event` | `*MessageRef` | Referência ao evento original em respostas de evento. |
| `Publisher` | `string` | Autor do pacote de figurinhas. |
| `Count` | `int` | Quantidade de figurinhas no pacote. |
| `Accuracy` | `int` | Precisão em metros da localização ao vivo. |
| `Sequence` | `int` | Número sequencial da atualização de localização ao vivo. |
| `StartAt` | `string` | Data e hora em UTC de início do evento. |
| `EndAt` | `string` | Data e hora em UTC de término do evento. |
| `Video` | `bool` | Indica se o registro de chamada na conversa foi de vídeo. |
| `Images` | `int` | Quantidade de imagens no álbum. |
| `Videos` | `int` | Quantidade de vídeos no álbum. |
| `Title` | `string` | Título da cobrança ou do evento. |
| `JoinLink` | `string` | Link da reunião do evento. |
| `Canceled` | `bool` | Indica se o evento foi cancelado. |
| `LocationName` | `string` | Nome do local do evento. |
| `LocationAddress` | `string` | Endereço físico do local do evento. |
| `Action` | `string` | Ação ocorrida em mensagens de evento do sistema ou grupo. |
| `Emoji` | `string` | Emoji aplicado em mensagens de reação. |
| `Target` | `*MessageRef` | Referência à mensagem alvo de reação, fixação ou evento. |
| `Result` | `string` | Resultado da chamada ou evento registrado. |
| `Participants` | `[]Participant` | Participantes afetados por um evento de grupo. |
| `By` | `*Participant` | Participante que disparou o evento de sistema ou grupo. |
| `Reason` | `string` | Motivo registrado para o evento de sistema ou grupo. |
| `MediaType` | `string` | Tipo de mídia em eventos relacionados a arquivos. |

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
msg, _, err := client.Messages.Edit(ctx, orkesio.MessageEditParams{
	MessageID: "msg_exemplo_001",
	Text:      "Texto corrigido do pedido.",
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Text)
```

### Messages.List

Lista uma página de mensagens da caixa de entrada com filtros por conversa, texto, tipo, direção e período.

**Quando usar:** Use para carregar uma página de mensagens recentes de uma conversa ou buscar mensagens por texto e período.

**Rota da API:** `GET /messages` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) List(ctx context.Context, params MessageListParams) (Page[Message], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.ChatID` | `string` | Não | Filtra mensagens de uma conversa específica. |
| `params.Search` | `string` | Não | Busca textual no conteúdo das mensagens. |
| `params.MessageID` | `string` | Não | Filtra por um identificador exato de mensagem. |
| `params.Category` | `string` | Não | Filtra por categoria ("conversation", "unsent" ou "event"). |
| `params.Type` | `string` | Não | Filtra pelo tipo de conteúdo da mensagem. |
| `params.Direction` | `string` | Não | Filtra pela direção ("in" ou "out"). |
| `params.Referral` | `string` | Não | Filtra mensagens com origem de anúncio ou referência. |
| `params.ReferralSourceID` | `string` | Não | Filtra pelo ID do anúncio ou publicação de origem. |
| `params.Starred` | `*bool` | Não | Filtra mensagens favoritadas (true) ou não favoritadas (false). |
| `params.TrackSource` | `string` | Não | Filtra pelo rótulo de origem informado no envio. |
| `params.TrackID` | `string` | Não | Filtra pelo identificador de rastreamento informado no envio. |
| `params.Status` | `string` | Não | Filtra pelo estado de entrega da saída. |
| `params.After` | `string` | Não | Retorna mensagens enviadas após esta data e hora em UTC (RFC 3339). |
| `params.Before` | `string` | Não | Retorna mensagens enviadas antes desta data e hora em UTC (RFC 3339). |

**Retorno:** `(Page[Message], *Response, error)`. Devolve Page[Message] com as mensagens da página e o cursor da próxima.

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
page, _, err := client.Messages.List(ctx, orkesio.MessageListParams{
	ChatID:      "chat_exemplo_001",
	ListOptions: orkesio.ListOptions{Limit: 20},
})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Messages.MarkRead

Marca uma ou mais mensagens recebidas como lidas ou reproduzidas. Atenção: pode exibir confirmação de leitura ao cliente final conforme a privacidade da conta. Nunca é repetida automaticamente.

**Quando usar:** Use ao abrir uma conversa no seu painel para marcar mensagens recebidas como lidas ou áudios como ouvidos.

**Rota da API:** `POST /messages/read` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) MarkRead(ctx context.Context, params MessageReadParams) (MessageReadResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageIDs` | `[]string` | Sim | Lista de identificadores das mensagens a marcar. |
| `params.Played` | `*bool` | Não | Quando ligado, marca áudios e mensagens de voz como reproduzidos. |

**Retorno:** `(MessageReadResult, *Response, error)`. Devolve MessageReadResult com o resultado individual de cada mensagem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]MessageReadItemResult` | Lista de resultados de cada mensagem informada. |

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
res, _, err := client.Messages.MarkRead(ctx, orkesio.MessageReadParams{
	MessageIDs: []string{"msg_exemplo_001"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Results))
```

### Messages.Pin

Fixa ou desafixa uma mensagem no topo de uma conversa. Atenção: a alteração aparece para todos os participantes da conversa. Nunca é repetida automaticamente.

**Quando usar:** Use para destacar uma informação importante no topo de uma conversa ou grupo.

**Rota da API:** `POST /messages/pin` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Pin(ctx context.Context, params MessagePinParams) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageID` | `string` | Sim | Identificador da mensagem alvo. |
| `params.Pin` | `bool` | Sim | Fixa quando true ou desafixa quando false. |
| `params.DurationDays` | `*int` | Não | Quantidade de dias que a mensagem permanece fixada. |

**Retorno:** `(Message, *Response, error)`. Devolve o objeto Message atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da mensagem dentro da caixa de entrada. |
| `ChatID` | `string` | Identificador da conversa à qual a mensagem pertence. |
| `Author` | `*Author` | Remetente da mensagem. |
| `Direction` | `string` | Sentido da mensagem ("in" recebida do contato ou "out" enviada pela caixa). |
| `SentBy` | `string` | Origem do envio ("api", "automation", "campaign", "phone" ou "web"). |
| `User` | `*MessageUser` | Acesso com escopo responsável pelo envio, quando aplicável. |
| `SentAt` | `*time.Time` | Data e hora em UTC do envio da mensagem. |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC programadas para mensagens agendadas. |
| `Category` | `string` | Categoria da mensagem ("conversation", "unsent" ou "event"). |
| `Type` | `string` | Tipo de conteúdo ("text", "image", "video", "payment", entre outros). |
| `Text` | `string` | Texto principal ou legenda da mídia. |
| `DisplayText` | `string` | Resumo textual único pronto para exibição em listas. |
| `Status` | `string` | Estado de entrega da saída ("queued", "pending", "delivered", "read", "played", "failed" ou "scheduled"). O estado "queued" significa enfileirada, ainda não entregue. |
| `Error` | `*MessageError` | Detalhes da falha quando Status é "failed". |
| `ReplyTo` | `string` | Identificador da mensagem respondida, quando houver. |
| `Quoted` | `*QuotedMessage` | Resumo da mensagem citada, quando houver. |
| `CampaignID` | `string` | Identificador da campanha que originou a mensagem, quando aplicável. |
| `TrackSource` | `string` | Rótulo de origem informado no envio e ecoado de volta. |
| `TrackID` | `string` | Identificador de rastreamento informado no envio (não é chave de idempotência). |
| `URL` | `string` | Endereço da mídia quando presente. |
| `MimeType` | `string` | Tipo MIME da mídia quando presente. |
| `Filename` | `string` | Nome do arquivo em documentos. |
| `Size` | `int64` | Tamanho da mídia em bytes. |
| `Width` | `int` | Largura da imagem ou vídeo em pixels. |
| `Height` | `int` | Altura da imagem ou vídeo em pixels. |
| `Edited` | `string` | Identificador da mensagem original quando foi editada. |
| `Deleted` | `bool` | Indica se a mensagem foi apagada para todos. |
| `Pinned` | `bool` | Indica se a mensagem está fixada na conversa. |
| `PinnedUntil` | `*time.Time` | Data e hora em UTC de expiração da fixação. |
| `Device` | `string` | Plataforma do aparelho que enviou a mensagem. |
| `Forwarded` | `bool` | Indica se a mensagem foi encaminhada. |
| `ForwardedFrom` | `*MessageForwardedFrom` | Origem do Canal quando encaminhada de uma newsletter. |
| `AlbumID` | `string` | Identificador que agrupa mídias de um mesmo álbum. |
| `Reactions` | `[]MessageReactionSummary` | Resumo das reações com emoji aplicadas à mensagem. |
| `Mentions` | `[]string` | Lista de JIDs mencionados no texto. |
| `Referral` | `*MessageReferral` | Metadados de anúncio Click-to-WhatsApp associado. |
| `SendRequest` | `json.RawMessage` | JSON bruto da requisição original de envio, quando disponível. |
| `Warning` | `*MessageWarning` | Aviso não fatal registrado durante a entrega. |
| `Starred` | `bool` | Indica se a mensagem está favoritada. |
| `Footer` | `string` | Texto de rodapé de mensagens interativas. |
| `LinkPreview` | `bool` | Indica se foi gerada prévia de link. |
| `BackgroundARGB` | `string` | Cor de fundo em formato ARGB para Status de texto. |
| `TextARGB` | `string` | Cor do texto em formato ARGB para Status de texto. |
| `Font` | `int` | Índice numérico da fonte usada. |
| `LinkPreviewURL` | `string` | Endereço exibido na prévia de link. |
| `LinkPreviewTitle` | `string` | Título exibido na prévia de link. |
| `LinkPreviewDescription` | `string` | Descrição exibida na prévia de link. |
| `LinkPreviewThumbnail` | `string` | Miniatura em base64 da prévia de link. |
| `SHA256` | `string` | Hash SHA-256 do arquivo de mídia. |
| `DurationSeconds` | `int` | Duração em segundos de áudio, vídeo ou chamada. |
| `ViewOnce` | `bool` | Indica se a mídia é de visualização única. |
| `Animated` | `bool` | Indica se vídeo ou figurinha é animado. |
| `Thumbnail` | `string` | Miniatura da mídia em base64. |
| `Transcription` | `string` | Transcrição em texto de mensagem de áudio, quando disponível. |
| `AudioURL` | `string` | URL do áudio de figurinhas com som. |
| `AudioMimeType` | `string` | Tipo MIME do áudio da figurinha. |
| `AudioSize` | `int64` | Tamanho em bytes do áudio da figurinha. |
| `AudioDurationSeconds` | `int` | Duração em segundos do áudio da figurinha. |
| `Latitude` | `*float64` | Latitude da localização enviada. |
| `Longitude` | `*float64` | Longitude da localização enviada. |
| `Name` | `string` | Nome do local, contato ou pacote de figurinhas. |
| `Address` | `string` | Endereço físico da localização. |
| `Contacts` | `[]ContactCard` | Lista de cartões de contato recebidos. |
| `Choices` | `[]MessageChoice` | Opções de enquete, botões ou lista. |
| `SelectableCount` | `int` | Limite de opções marcáveis na enquete. |
| `Results` | `*PollResults` | Contagem ao vivo de votos da enquete. |
| `Poll` | `*MessageRef` | Referência à enquete alvo em mensagens de voto. |
| `ButtonText` | `string` | Rótulo do botão de mensagens de lista. |
| `Cards` | `[]CarouselCard` | Cartões de uma mensagem de carrossel. |
| `FlowID` | `string` | Identificador do WhatsApp Flow. |
| `FlowName` | `string` | Nome do WhatsApp Flow. |
| `FlowToken` | `Secret` | Token secreto associado ao WhatsApp Flow. |
| `FlowAction` | `string` | Ação configurada no WhatsApp Flow. |
| `FlowActionPayload` | `*FlowActionPayload` | Tela e parâmetros iniciais do WhatsApp Flow. |
| `Mode` | `string` | Modo da mensagem interativa ou Flow. |
| `Kind` | `string` | Tipo de resposta interativa recebida. |
| `OptionID` | `string` | Identificador da opção escolhida em resposta interativa. |
| `Description` | `string` | Descrição do evento, pedido ou produto. |
| `Response` | `string` | Resposta de confirmação de evento (RSVP) ou seleção interativa. |
| `ItemCount` | `int` | Quantidade de itens em uma mensagem de pedido. |
| `Total` | `*DecimalAmount` | Valor total exato do pedido em DecimalAmount. |
| `Currency` | `string` | Código ISO 4217 da moeda. |
| `ProductID` | `string` | Identificador do produto do catálogo em mensagens de produto. |
| `Price` | `*DecimalAmount` | Preço do produto em DecimalAmount. |
| `SalePrice` | `*DecimalAmount` | Preço promocional do produto em DecimalAmount. |
| `ImageURL` | `string` | URL da imagem de capa em mensagens de pedido ou produto. |
| `ImageMimeType` | `string` | Tipo MIME da imagem de capa. |
| `ImageSize` | `int64` | Tamanho em bytes da imagem de capa. |
| `ImageSHA256` | `string` | Hash SHA-256 da imagem de capa. |
| `ImageWidth` | `int` | Largura em pixels da imagem de capa. |
| `ImageHeight` | `int` | Altura em pixels da imagem de capa. |
| `ImageThumbnail` | `string` | Miniatura em base64 da imagem de capa. |
| `ReferenceID` | `string` | Identificador de referência da cobrança. |
| `Amount` | `*DecimalAmount` | Valor exato da cobrança em DecimalAmount. |
| `Items` | `json.RawMessage` | JSON bruto dos itens de cobrança ou das mídias de um álbum. |
| `Boleto` | `string` | Linha digitável do boleto em mensagens de cobrança. |
| `Link` | `string` | Link externo de pagamento. |
| `Card` | `bool` | Indica se o pagamento com cartão está habilitado na cobrança. |
| `PaymentStatus` | `string` | Estado atual da cobrança. |
| `PixKey` | `string` | Chave Pix ou código Pix Copia e Cola da cobrança. |
| `PixKeyType` | `string` | Tipo da chave Pix informada. |
| `PixMerchantName` | `string` | Nome do recebedor exibido no Pix. |
| `GroupID` | `string` | Identificador do grupo em convites de grupo. |
| `Code` | `string` | Código do convite de grupo. |
| `ExpiresAt` | `string` | Data e hora em UTC de expiração do convite. |
| `NewsletterID` | `string` | Identificador do Canal em convites de Canal. |
| `Role` | `string` | Papel oferecido em convites de administração de Canal. |
| `Event` | `*MessageRef` | Referência ao evento original em respostas de evento. |
| `Publisher` | `string` | Autor do pacote de figurinhas. |
| `Count` | `int` | Quantidade de figurinhas no pacote. |
| `Accuracy` | `int` | Precisão em metros da localização ao vivo. |
| `Sequence` | `int` | Número sequencial da atualização de localização ao vivo. |
| `StartAt` | `string` | Data e hora em UTC de início do evento. |
| `EndAt` | `string` | Data e hora em UTC de término do evento. |
| `Video` | `bool` | Indica se o registro de chamada na conversa foi de vídeo. |
| `Images` | `int` | Quantidade de imagens no álbum. |
| `Videos` | `int` | Quantidade de vídeos no álbum. |
| `Title` | `string` | Título da cobrança ou do evento. |
| `JoinLink` | `string` | Link da reunião do evento. |
| `Canceled` | `bool` | Indica se o evento foi cancelado. |
| `LocationName` | `string` | Nome do local do evento. |
| `LocationAddress` | `string` | Endereço físico do local do evento. |
| `Action` | `string` | Ação ocorrida em mensagens de evento do sistema ou grupo. |
| `Emoji` | `string` | Emoji aplicado em mensagens de reação. |
| `Target` | `*MessageRef` | Referência à mensagem alvo de reação, fixação ou evento. |
| `Result` | `string` | Resultado da chamada ou evento registrado. |
| `Participants` | `[]Participant` | Participantes afetados por um evento de grupo. |
| `By` | `*Participant` | Participante que disparou o evento de sistema ou grupo. |
| `Reason` | `string` | Motivo registrado para o evento de sistema ou grupo. |
| `MediaType` | `string` | Tipo de mídia em eventos relacionados a arquivos. |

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
days := 7
msg, _, err := client.Messages.Pin(ctx, orkesio.MessagePinParams{
	MessageID:    "msg_exemplo_001",
	Pin:          true,
	DurationDays: &days,
})
if err != nil {
	return err
}
fmt.Println(msg.Pinned)
```

### Messages.React

Adiciona ou remove uma reação com emoji em uma mensagem. Atenção: envia a reação para pessoas reais na conversa. Nunca é repetida automaticamente.

**Quando usar:** Use para confirmar o recebimento de uma mensagem com um emoji ou remover uma reação anterior.

**Rota da API:** `POST /messages/reactions` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) React(ctx context.Context, params MessageReactParams) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageID` | `string` | Sim | Identificador da mensagem alvo. |
| `params.Emoji` | `string` | Sim | Emoji da reação ou vazio para remover. |

**Retorno:** `(Message, *Response, error)`. Devolve o objeto Message atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da mensagem dentro da caixa de entrada. |
| `ChatID` | `string` | Identificador da conversa à qual a mensagem pertence. |
| `Author` | `*Author` | Remetente da mensagem. |
| `Direction` | `string` | Sentido da mensagem ("in" recebida do contato ou "out" enviada pela caixa). |
| `SentBy` | `string` | Origem do envio ("api", "automation", "campaign", "phone" ou "web"). |
| `User` | `*MessageUser` | Acesso com escopo responsável pelo envio, quando aplicável. |
| `SentAt` | `*time.Time` | Data e hora em UTC do envio da mensagem. |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC programadas para mensagens agendadas. |
| `Category` | `string` | Categoria da mensagem ("conversation", "unsent" ou "event"). |
| `Type` | `string` | Tipo de conteúdo ("text", "image", "video", "payment", entre outros). |
| `Text` | `string` | Texto principal ou legenda da mídia. |
| `DisplayText` | `string` | Resumo textual único pronto para exibição em listas. |
| `Status` | `string` | Estado de entrega da saída ("queued", "pending", "delivered", "read", "played", "failed" ou "scheduled"). O estado "queued" significa enfileirada, ainda não entregue. |
| `Error` | `*MessageError` | Detalhes da falha quando Status é "failed". |
| `ReplyTo` | `string` | Identificador da mensagem respondida, quando houver. |
| `Quoted` | `*QuotedMessage` | Resumo da mensagem citada, quando houver. |
| `CampaignID` | `string` | Identificador da campanha que originou a mensagem, quando aplicável. |
| `TrackSource` | `string` | Rótulo de origem informado no envio e ecoado de volta. |
| `TrackID` | `string` | Identificador de rastreamento informado no envio (não é chave de idempotência). |
| `URL` | `string` | Endereço da mídia quando presente. |
| `MimeType` | `string` | Tipo MIME da mídia quando presente. |
| `Filename` | `string` | Nome do arquivo em documentos. |
| `Size` | `int64` | Tamanho da mídia em bytes. |
| `Width` | `int` | Largura da imagem ou vídeo em pixels. |
| `Height` | `int` | Altura da imagem ou vídeo em pixels. |
| `Edited` | `string` | Identificador da mensagem original quando foi editada. |
| `Deleted` | `bool` | Indica se a mensagem foi apagada para todos. |
| `Pinned` | `bool` | Indica se a mensagem está fixada na conversa. |
| `PinnedUntil` | `*time.Time` | Data e hora em UTC de expiração da fixação. |
| `Device` | `string` | Plataforma do aparelho que enviou a mensagem. |
| `Forwarded` | `bool` | Indica se a mensagem foi encaminhada. |
| `ForwardedFrom` | `*MessageForwardedFrom` | Origem do Canal quando encaminhada de uma newsletter. |
| `AlbumID` | `string` | Identificador que agrupa mídias de um mesmo álbum. |
| `Reactions` | `[]MessageReactionSummary` | Resumo das reações com emoji aplicadas à mensagem. |
| `Mentions` | `[]string` | Lista de JIDs mencionados no texto. |
| `Referral` | `*MessageReferral` | Metadados de anúncio Click-to-WhatsApp associado. |
| `SendRequest` | `json.RawMessage` | JSON bruto da requisição original de envio, quando disponível. |
| `Warning` | `*MessageWarning` | Aviso não fatal registrado durante a entrega. |
| `Starred` | `bool` | Indica se a mensagem está favoritada. |
| `Footer` | `string` | Texto de rodapé de mensagens interativas. |
| `LinkPreview` | `bool` | Indica se foi gerada prévia de link. |
| `BackgroundARGB` | `string` | Cor de fundo em formato ARGB para Status de texto. |
| `TextARGB` | `string` | Cor do texto em formato ARGB para Status de texto. |
| `Font` | `int` | Índice numérico da fonte usada. |
| `LinkPreviewURL` | `string` | Endereço exibido na prévia de link. |
| `LinkPreviewTitle` | `string` | Título exibido na prévia de link. |
| `LinkPreviewDescription` | `string` | Descrição exibida na prévia de link. |
| `LinkPreviewThumbnail` | `string` | Miniatura em base64 da prévia de link. |
| `SHA256` | `string` | Hash SHA-256 do arquivo de mídia. |
| `DurationSeconds` | `int` | Duração em segundos de áudio, vídeo ou chamada. |
| `ViewOnce` | `bool` | Indica se a mídia é de visualização única. |
| `Animated` | `bool` | Indica se vídeo ou figurinha é animado. |
| `Thumbnail` | `string` | Miniatura da mídia em base64. |
| `Transcription` | `string` | Transcrição em texto de mensagem de áudio, quando disponível. |
| `AudioURL` | `string` | URL do áudio de figurinhas com som. |
| `AudioMimeType` | `string` | Tipo MIME do áudio da figurinha. |
| `AudioSize` | `int64` | Tamanho em bytes do áudio da figurinha. |
| `AudioDurationSeconds` | `int` | Duração em segundos do áudio da figurinha. |
| `Latitude` | `*float64` | Latitude da localização enviada. |
| `Longitude` | `*float64` | Longitude da localização enviada. |
| `Name` | `string` | Nome do local, contato ou pacote de figurinhas. |
| `Address` | `string` | Endereço físico da localização. |
| `Contacts` | `[]ContactCard` | Lista de cartões de contato recebidos. |
| `Choices` | `[]MessageChoice` | Opções de enquete, botões ou lista. |
| `SelectableCount` | `int` | Limite de opções marcáveis na enquete. |
| `Results` | `*PollResults` | Contagem ao vivo de votos da enquete. |
| `Poll` | `*MessageRef` | Referência à enquete alvo em mensagens de voto. |
| `ButtonText` | `string` | Rótulo do botão de mensagens de lista. |
| `Cards` | `[]CarouselCard` | Cartões de uma mensagem de carrossel. |
| `FlowID` | `string` | Identificador do WhatsApp Flow. |
| `FlowName` | `string` | Nome do WhatsApp Flow. |
| `FlowToken` | `Secret` | Token secreto associado ao WhatsApp Flow. |
| `FlowAction` | `string` | Ação configurada no WhatsApp Flow. |
| `FlowActionPayload` | `*FlowActionPayload` | Tela e parâmetros iniciais do WhatsApp Flow. |
| `Mode` | `string` | Modo da mensagem interativa ou Flow. |
| `Kind` | `string` | Tipo de resposta interativa recebida. |
| `OptionID` | `string` | Identificador da opção escolhida em resposta interativa. |
| `Description` | `string` | Descrição do evento, pedido ou produto. |
| `Response` | `string` | Resposta de confirmação de evento (RSVP) ou seleção interativa. |
| `ItemCount` | `int` | Quantidade de itens em uma mensagem de pedido. |
| `Total` | `*DecimalAmount` | Valor total exato do pedido em DecimalAmount. |
| `Currency` | `string` | Código ISO 4217 da moeda. |
| `ProductID` | `string` | Identificador do produto do catálogo em mensagens de produto. |
| `Price` | `*DecimalAmount` | Preço do produto em DecimalAmount. |
| `SalePrice` | `*DecimalAmount` | Preço promocional do produto em DecimalAmount. |
| `ImageURL` | `string` | URL da imagem de capa em mensagens de pedido ou produto. |
| `ImageMimeType` | `string` | Tipo MIME da imagem de capa. |
| `ImageSize` | `int64` | Tamanho em bytes da imagem de capa. |
| `ImageSHA256` | `string` | Hash SHA-256 da imagem de capa. |
| `ImageWidth` | `int` | Largura em pixels da imagem de capa. |
| `ImageHeight` | `int` | Altura em pixels da imagem de capa. |
| `ImageThumbnail` | `string` | Miniatura em base64 da imagem de capa. |
| `ReferenceID` | `string` | Identificador de referência da cobrança. |
| `Amount` | `*DecimalAmount` | Valor exato da cobrança em DecimalAmount. |
| `Items` | `json.RawMessage` | JSON bruto dos itens de cobrança ou das mídias de um álbum. |
| `Boleto` | `string` | Linha digitável do boleto em mensagens de cobrança. |
| `Link` | `string` | Link externo de pagamento. |
| `Card` | `bool` | Indica se o pagamento com cartão está habilitado na cobrança. |
| `PaymentStatus` | `string` | Estado atual da cobrança. |
| `PixKey` | `string` | Chave Pix ou código Pix Copia e Cola da cobrança. |
| `PixKeyType` | `string` | Tipo da chave Pix informada. |
| `PixMerchantName` | `string` | Nome do recebedor exibido no Pix. |
| `GroupID` | `string` | Identificador do grupo em convites de grupo. |
| `Code` | `string` | Código do convite de grupo. |
| `ExpiresAt` | `string` | Data e hora em UTC de expiração do convite. |
| `NewsletterID` | `string` | Identificador do Canal em convites de Canal. |
| `Role` | `string` | Papel oferecido em convites de administração de Canal. |
| `Event` | `*MessageRef` | Referência ao evento original em respostas de evento. |
| `Publisher` | `string` | Autor do pacote de figurinhas. |
| `Count` | `int` | Quantidade de figurinhas no pacote. |
| `Accuracy` | `int` | Precisão em metros da localização ao vivo. |
| `Sequence` | `int` | Número sequencial da atualização de localização ao vivo. |
| `StartAt` | `string` | Data e hora em UTC de início do evento. |
| `EndAt` | `string` | Data e hora em UTC de término do evento. |
| `Video` | `bool` | Indica se o registro de chamada na conversa foi de vídeo. |
| `Images` | `int` | Quantidade de imagens no álbum. |
| `Videos` | `int` | Quantidade de vídeos no álbum. |
| `Title` | `string` | Título da cobrança ou do evento. |
| `JoinLink` | `string` | Link da reunião do evento. |
| `Canceled` | `bool` | Indica se o evento foi cancelado. |
| `LocationName` | `string` | Nome do local do evento. |
| `LocationAddress` | `string` | Endereço físico do local do evento. |
| `Action` | `string` | Ação ocorrida em mensagens de evento do sistema ou grupo. |
| `Emoji` | `string` | Emoji aplicado em mensagens de reação. |
| `Target` | `*MessageRef` | Referência à mensagem alvo de reação, fixação ou evento. |
| `Result` | `string` | Resultado da chamada ou evento registrado. |
| `Participants` | `[]Participant` | Participantes afetados por um evento de grupo. |
| `By` | `*Participant` | Participante que disparou o evento de sistema ou grupo. |
| `Reason` | `string` | Motivo registrado para o evento de sistema ou grupo. |
| `MediaType` | `string` | Tipo de mídia em eventos relacionados a arquivos. |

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
msg, _, err := client.Messages.React(ctx, orkesio.MessageReactParams{
	MessageID: "msg_exemplo_001",
	Emoji:     "👍",
})
if err != nil {
	return err
}
fmt.Println(msg.ID)
```

### Messages.Receipts

Consulta os recibos individuais de entrega, leitura e reprodução de uma mensagem por participante.

**Quando usar:** Use para verificar quem já recebeu, leu ou ouviu uma mensagem específica, principalmente em grupos.

**Rota da API:** `GET /messages/{message_id}/receipts` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Receipts(ctx context.Context, messageID string, params MessageReceiptsParams) (MessageReceipts, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `messageID` | `string` | Sim | Identificador da mensagem consultada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Status` | `string` | Não | Filtra recibos por estado ("delivered", "read" ou "played"). |

**Retorno:** `(MessageReceipts, *Response, error)`. Devolve MessageReceipts com resumo de contagens e recibos individuais.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Summary` | `*MessageReceiptSummary` | Resumo com totais de entrega e leitura. |
| `Receipts` | `[]GroupReceipt` | Lista de recibos individuais por participante. |
| `Source` | `string` | Origem dos dados de recibo ("memory" ou "phone"). |
| `NextCursor` | `string` | Marcador para consultar a próxima página de recibos, quando houver. |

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
rec, _, err := client.Messages.Receipts(ctx, "msg_exemplo_001", orkesio.MessageReceiptsParams{ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(rec.Receipts))
```

### Messages.Reload

Solicita novamente uma mensagem específica ao aparelho vinculado quando ela chegou incompleta ou precisa ser reprocessada. Nunca é repetida automaticamente.

**Quando usar:** Use quando uma mensagem chegou sem mídia ou sem conteúdo completo e precisa ser pedida de novo ao aparelho.

**Rota da API:** `POST /messages/reload` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Reload(ctx context.Context, params MessageReloadParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageID` | `string` | Sim | Identificador da mensagem a recarregar. |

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
if _, err := client.Messages.Reload(ctx, orkesio.MessageReloadParams{
	MessageID: "msg_exemplo_001",
}); err != nil {
	return err
}
```

### Messages.Send

Envia uma mensagem de qualquer tipo suportado (texto, imagem, vídeo, áudio, documento, localização, contatos, enquete, botões, lista, carrossel, cobrança, evento, álbum, figurinhas ou resposta interativa). Atenção: entrega conteúdo a pessoas reais no WhatsApp (e pode enviar cobranças no tipo payment) e nunca é repetida automaticamente. O status "queued" significa que entrou na fila, não que já foi entregue.

**Quando usar:** Use para enviar qualquer mensagem pelo WhatsApp, desde texto simples até mídia, enquetes, botões e cobranças.

**Rota da API:** `POST /messages` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) Send(ctx context.Context, params SendMessageParams) (Message, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Amount` | `*DecimalAmount` | Não | Valor decimal da cobrança em DecimalAmount (omita para botão simples de copiar chave Pix). |
| `params.Currency` | `string` | Não | Código ISO 4217 da moeda da cobrança (padrão BRL). |
| `params.ReferenceID` | `string` | Não | Identificador de referência do pedido ou fatura. |
| `params.OrderID` | `string` | Não | Identificador da mensagem de pedido recebida no WhatsApp vinculada à cobrança. |
| `params.Title` | `string` | Não | Título exibido no cartão de cobrança. |
| `params.Text` | `string` | Não | Observação ou descrição exibida na cobrança. |
| `params.Footer` | `string` | Não | Texto de rodapé do cartão de cobrança. |
| `params.Boleto` | `string` | Não | Linha digitável do boleto bancário. |
| `params.Link` | `string` | Não | Link de pagamento aprovado pelo WhatsApp. |
| `params.PixKey` | `string` | Não | Chave Pix ou código Pix Copia e Cola. |
| `params.PixKeyType` | `string` | Não | Tipo da chave Pix ("cpf", "cnpj", "phone", "email" ou "evp"). |
| `params.PixMerchantName` | `string` | Não | Nome do recebedor exibido no pagamento Pix. |
| `params.InvoiceURL` | `string` | Não | Endereço público do PDF da fatura ou boleto. |
| `params.InvoiceFilename` | `string` | Não | Nome do arquivo PDF exibido na fatura. |
| `params.To` | `string` | Sim | Telefone com código do país ou chat_id do destinatário. |
| `params.Type` | `string` | Sim | Tipo de conteúdo da mensagem (text, image, video, document, audio, voice, sticker, video_note, location, contacts, poll, buttons, list, carousel, location_request, payment, event, album, sticker_pack, poll_vote ou interactive_reply). |
| `params.Text` | `string` | Não | Texto principal, legenda, pergunta da enquete ou nome do evento. |
| `params.LinkPreview` | `*bool` | Não | Ativa ou desativa a prévia automática de links. |
| `params.LinkPreviewTitle` | `string` | Não | Título personalizado da prévia de link. |
| `params.LinkPreviewDescription` | `string` | Não | Descrição personalizada da prévia de link. |
| `params.LinkPreviewImageURL` | `string` | Não | URL da imagem da prévia de link. |
| `params.LinkPreviewLarge` | `*bool` | Não | Solicita cartão grande na prévia de link. |
| `params.URL` | `string` | Não | Endereço público de mídia (até 500 MB). |
| `params.Base64` | `string` | Não | Mídia em base64 (corpo total até 32 MB). |
| `params.MimeType` | `string` | Não | Tipo MIME opcional da mídia. |
| `params.Filename` | `string` | Não | Nome do arquivo para documentos. |
| `params.Thumbnail` | `string` | Não | Miniatura personalizada em base64. |
| `params.ViewOnce` | `*bool` | Não | Envia imagem, vídeo ou voz como visualização única. |
| `params.HD` | `*bool` | Não | Envia imagem ou vídeo em alta definição. |
| `params.Animated` | `*bool` | Não | Envia vídeo como GIF animado. |
| `params.AudioURL` | `string` | Não | URL do áudio para figurinhas com som. |
| `params.Name` | `string` | Não | Nome do local ou do pacote de figurinhas. |
| `params.Publisher` | `string` | Não | Autor do pacote de figurinhas. |
| `params.IconURL` | `string` | Não | URL do ícone de capa do pacote de figurinhas. |
| `params.IconBase64` | `string` | Não | Ícone de capa do pacote de figurinhas em base64. |
| `params.Stickers.URL` | `string` | Não | Endereço público da imagem da figurinha. |
| `params.Stickers.Base64` | `string` | Não | Imagem da figurinha em base64. |
| `params.Stickers.Emojis` | `[]string` | Não | Até 3 emojis associados à figurinha. |
| `params.Footer` | `string` | Não | Rodapé de mensagens interativas. |
| `params.ButtonText` | `string` | Não | Rótulo do botão que abre mensagens de lista. |
| `params.Legacy` | `*bool` | Não | Usa formato legado para botões ou listas. |
| `params.ReplyTo` | `string` | Não | Identificador da mensagem citada na resposta. |
| `params.Mentions` | `[]string` | Não | Telefones ou JIDs mencionados em grupos. |
| `params.MentionAll` | `*bool` | Não | Menciona todos os participantes do grupo. |
| `params.Forwarded` | `*bool` | Não | Marca a mensagem como encaminhada. |
| `params.TrackSource` | `string` | Não | Rótulo de origem ecoado nos eventos. |
| `params.TrackID` | `string` | Não | Identificador de rastreamento ecoado (não é chave de idempotência). |
| `params.ScheduledAt` | `*time.Time` | Não | Data e hora em UTC (RFC 3339) para envio futuro. |
| `params.Latitude` | `*float64` | Não | Coordenada norte-sul em graus decimais do ponto enviado no mapa. |
| `params.Longitude` | `*float64` | Não | Coordenada leste-oeste em graus decimais do ponto enviado no mapa. |
| `params.Address` | `string` | Não | Endereço físico da localização. |
| `params.SelectableCount` | `*int` | Não | Limite de opções marcáveis na enquete. |
| `params.Poll.ID` | `string` | Sim | Identificador da mensagem da enquete em que se está votando. |
| `params.OptionID` | `string` | Não | Identificador da opção em interactive_reply. |
| `params.Description` | `string` | Não | Descrição detalhada do evento. |
| `params.StartAt` | `string` | Não | Início do evento em UTC (RFC 3339). |
| `params.EndAt` | `string` | Não | Término do evento em UTC (RFC 3339). |
| `params.JoinLink` | `string` | Não | Link da reunião do evento. |
| `params.ExtraGuestsAllowed` | `*bool` | Não | Permite que convidados convidem terceiros. |
| `params.ReminderMinutes` | `*int` | Não | Antecedência em minutos do lembrete do evento. |
| `params.Canceled` | `*bool` | Não | Marca o evento como cancelado. |
| `params.LocationName` | `string` | Não | Nome do local do evento. |
| `params.LocationAddress` | `string` | Não | Endereço do local do evento. |
| `params.Items.Name` | `string` | Não | Nome do item cobrado (usado no tipo payment). |
| `params.Items.Quantity` | `int` | Não | Quantidade inteira maior ou igual a 1 (usado no tipo payment). |
| `params.Items.Type` | `string` | Não | Tipo da mídia do álbum: "image" ou "video" (usado no tipo album). |
| `params.Items.URL` | `string` | Não | URL pública da mídia do álbum. |
| `params.Items.Base64` | `string` | Não | Conteúdo em base64 da mídia do álbum. |
| `params.Items.MimeType` | `string` | Não | Tipo MIME opcional da mídia do álbum. |
| `params.Items.Text` | `string` | Não | Legenda opcional da mídia do álbum. |
| `params.Items.HD` | `*bool` | Não | Quando ligado, envia a imagem do álbum em alta definição. |
| `params.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Cards.Type` | `string` | Não | Tipo de mídia do cabeçalho ("image", "video" ou "document"). |
| `params.Cards.URL` | `string` | Não | Endereço público da mídia do cabeçalho. |
| `params.Cards.Base64` | `string` | Não | Mídia do cabeçalho em base64. |
| `params.Cards.MimeType` | `string` | Não | Tipo MIME da mídia do cabeçalho. |
| `params.Cards.Filename` | `string` | Não | Nome do arquivo quando o cabeçalho é documento. |
| `params.Cards.Thumbnail` | `string` | Não | Miniatura em base64 do cabeçalho. |
| `params.Cards.ViewOnce` | `*bool` | Não | Envia a mídia do cartão como visualização única. |
| `params.Cards.Text` | `string` | Não | Texto principal do cartão. |
| `params.Cards.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Cards.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Cards.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Cards.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Cards.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Cards.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Contacts.Name` | `string` | Sim | Nome de exibição do contato. |
| `params.Contacts.Phones.Number` | `string` | Sim | Número de telefone com código do país. |
| `params.Contacts.Phones.WAID` | `string` | Não | Identificador de conta WhatsApp em cartões recebidos. |
| `params.Contacts.Email` | `string` | Não | E-mail opcional do contato. |
| `params.Contacts.Organization` | `string` | Não | Empresa ou organização opcional do contato. |
| `params.Contacts.URL` | `string` | Não | Site opcional do contato. |
| `params.Options.DelayMS` | `*int` | Não | Tempo em milissegundos exibindo digitando ou gravando antes de enviar. |
| `params.Options.Async` | `*bool` | Não | Quando ligado (padrão), responde logo com "queued"; quando desligado, espera o envio na sessão (ainda retorna "queued" se a caixa estiver temporariamente desconectada). |
| `params.Options.ReadChat` | `*bool` | Não | Quando ligado, marca a conversa como lida após enviar. |
| `params.Options.ReadMessages` | `*bool` | Não | Quando ligado, marca mensagens recebidas da conversa como lidas após enviar. |

**Retorno:** `(Message, *Response, error)`. Devolve o objeto Message criado com ID e status inicial (geralmente "queued").

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da mensagem dentro da caixa de entrada. |
| `ChatID` | `string` | Identificador da conversa à qual a mensagem pertence. |
| `Author` | `*Author` | Remetente da mensagem. |
| `Direction` | `string` | Sentido da mensagem ("in" recebida do contato ou "out" enviada pela caixa). |
| `SentBy` | `string` | Origem do envio ("api", "automation", "campaign", "phone" ou "web"). |
| `User` | `*MessageUser` | Acesso com escopo responsável pelo envio, quando aplicável. |
| `SentAt` | `*time.Time` | Data e hora em UTC do envio da mensagem. |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC programadas para mensagens agendadas. |
| `Category` | `string` | Categoria da mensagem ("conversation", "unsent" ou "event"). |
| `Type` | `string` | Tipo de conteúdo ("text", "image", "video", "payment", entre outros). |
| `Text` | `string` | Texto principal ou legenda da mídia. |
| `DisplayText` | `string` | Resumo textual único pronto para exibição em listas. |
| `Status` | `string` | Estado de entrega da saída ("queued", "pending", "delivered", "read", "played", "failed" ou "scheduled"). O estado "queued" significa enfileirada, ainda não entregue. |
| `Error` | `*MessageError` | Detalhes da falha quando Status é "failed". |
| `ReplyTo` | `string` | Identificador da mensagem respondida, quando houver. |
| `Quoted` | `*QuotedMessage` | Resumo da mensagem citada, quando houver. |
| `CampaignID` | `string` | Identificador da campanha que originou a mensagem, quando aplicável. |
| `TrackSource` | `string` | Rótulo de origem informado no envio e ecoado de volta. |
| `TrackID` | `string` | Identificador de rastreamento informado no envio (não é chave de idempotência). |
| `URL` | `string` | Endereço da mídia quando presente. |
| `MimeType` | `string` | Tipo MIME da mídia quando presente. |
| `Filename` | `string` | Nome do arquivo em documentos. |
| `Size` | `int64` | Tamanho da mídia em bytes. |
| `Width` | `int` | Largura da imagem ou vídeo em pixels. |
| `Height` | `int` | Altura da imagem ou vídeo em pixels. |
| `Edited` | `string` | Identificador da mensagem original quando foi editada. |
| `Deleted` | `bool` | Indica se a mensagem foi apagada para todos. |
| `Pinned` | `bool` | Indica se a mensagem está fixada na conversa. |
| `PinnedUntil` | `*time.Time` | Data e hora em UTC de expiração da fixação. |
| `Device` | `string` | Plataforma do aparelho que enviou a mensagem. |
| `Forwarded` | `bool` | Indica se a mensagem foi encaminhada. |
| `ForwardedFrom` | `*MessageForwardedFrom` | Origem do Canal quando encaminhada de uma newsletter. |
| `AlbumID` | `string` | Identificador que agrupa mídias de um mesmo álbum. |
| `Reactions` | `[]MessageReactionSummary` | Resumo das reações com emoji aplicadas à mensagem. |
| `Mentions` | `[]string` | Lista de JIDs mencionados no texto. |
| `Referral` | `*MessageReferral` | Metadados de anúncio Click-to-WhatsApp associado. |
| `SendRequest` | `json.RawMessage` | JSON bruto da requisição original de envio, quando disponível. |
| `Warning` | `*MessageWarning` | Aviso não fatal registrado durante a entrega. |
| `Starred` | `bool` | Indica se a mensagem está favoritada. |
| `Footer` | `string` | Texto de rodapé de mensagens interativas. |
| `LinkPreview` | `bool` | Indica se foi gerada prévia de link. |
| `BackgroundARGB` | `string` | Cor de fundo em formato ARGB para Status de texto. |
| `TextARGB` | `string` | Cor do texto em formato ARGB para Status de texto. |
| `Font` | `int` | Índice numérico da fonte usada. |
| `LinkPreviewURL` | `string` | Endereço exibido na prévia de link. |
| `LinkPreviewTitle` | `string` | Título exibido na prévia de link. |
| `LinkPreviewDescription` | `string` | Descrição exibida na prévia de link. |
| `LinkPreviewThumbnail` | `string` | Miniatura em base64 da prévia de link. |
| `SHA256` | `string` | Hash SHA-256 do arquivo de mídia. |
| `DurationSeconds` | `int` | Duração em segundos de áudio, vídeo ou chamada. |
| `ViewOnce` | `bool` | Indica se a mídia é de visualização única. |
| `Animated` | `bool` | Indica se vídeo ou figurinha é animado. |
| `Thumbnail` | `string` | Miniatura da mídia em base64. |
| `Transcription` | `string` | Transcrição em texto de mensagem de áudio, quando disponível. |
| `AudioURL` | `string` | URL do áudio de figurinhas com som. |
| `AudioMimeType` | `string` | Tipo MIME do áudio da figurinha. |
| `AudioSize` | `int64` | Tamanho em bytes do áudio da figurinha. |
| `AudioDurationSeconds` | `int` | Duração em segundos do áudio da figurinha. |
| `Latitude` | `*float64` | Latitude da localização enviada. |
| `Longitude` | `*float64` | Longitude da localização enviada. |
| `Name` | `string` | Nome do local, contato ou pacote de figurinhas. |
| `Address` | `string` | Endereço físico da localização. |
| `Contacts` | `[]ContactCard` | Lista de cartões de contato recebidos. |
| `Choices` | `[]MessageChoice` | Opções de enquete, botões ou lista. |
| `SelectableCount` | `int` | Limite de opções marcáveis na enquete. |
| `Results` | `*PollResults` | Contagem ao vivo de votos da enquete. |
| `Poll` | `*MessageRef` | Referência à enquete alvo em mensagens de voto. |
| `ButtonText` | `string` | Rótulo do botão de mensagens de lista. |
| `Cards` | `[]CarouselCard` | Cartões de uma mensagem de carrossel. |
| `FlowID` | `string` | Identificador do WhatsApp Flow. |
| `FlowName` | `string` | Nome do WhatsApp Flow. |
| `FlowToken` | `Secret` | Token secreto associado ao WhatsApp Flow. |
| `FlowAction` | `string` | Ação configurada no WhatsApp Flow. |
| `FlowActionPayload` | `*FlowActionPayload` | Tela e parâmetros iniciais do WhatsApp Flow. |
| `Mode` | `string` | Modo da mensagem interativa ou Flow. |
| `Kind` | `string` | Tipo de resposta interativa recebida. |
| `OptionID` | `string` | Identificador da opção escolhida em resposta interativa. |
| `Description` | `string` | Descrição do evento, pedido ou produto. |
| `Response` | `string` | Resposta de confirmação de evento (RSVP) ou seleção interativa. |
| `ItemCount` | `int` | Quantidade de itens em uma mensagem de pedido. |
| `Total` | `*DecimalAmount` | Valor total exato do pedido em DecimalAmount. |
| `Currency` | `string` | Código ISO 4217 da moeda. |
| `ProductID` | `string` | Identificador do produto do catálogo em mensagens de produto. |
| `Price` | `*DecimalAmount` | Preço do produto em DecimalAmount. |
| `SalePrice` | `*DecimalAmount` | Preço promocional do produto em DecimalAmount. |
| `ImageURL` | `string` | URL da imagem de capa em mensagens de pedido ou produto. |
| `ImageMimeType` | `string` | Tipo MIME da imagem de capa. |
| `ImageSize` | `int64` | Tamanho em bytes da imagem de capa. |
| `ImageSHA256` | `string` | Hash SHA-256 da imagem de capa. |
| `ImageWidth` | `int` | Largura em pixels da imagem de capa. |
| `ImageHeight` | `int` | Altura em pixels da imagem de capa. |
| `ImageThumbnail` | `string` | Miniatura em base64 da imagem de capa. |
| `ReferenceID` | `string` | Identificador de referência da cobrança. |
| `Amount` | `*DecimalAmount` | Valor exato da cobrança em DecimalAmount. |
| `Items` | `json.RawMessage` | JSON bruto dos itens de cobrança ou das mídias de um álbum. |
| `Boleto` | `string` | Linha digitável do boleto em mensagens de cobrança. |
| `Link` | `string` | Link externo de pagamento. |
| `Card` | `bool` | Indica se o pagamento com cartão está habilitado na cobrança. |
| `PaymentStatus` | `string` | Estado atual da cobrança. |
| `PixKey` | `string` | Chave Pix ou código Pix Copia e Cola da cobrança. |
| `PixKeyType` | `string` | Tipo da chave Pix informada. |
| `PixMerchantName` | `string` | Nome do recebedor exibido no Pix. |
| `GroupID` | `string` | Identificador do grupo em convites de grupo. |
| `Code` | `string` | Código do convite de grupo. |
| `ExpiresAt` | `string` | Data e hora em UTC de expiração do convite. |
| `NewsletterID` | `string` | Identificador do Canal em convites de Canal. |
| `Role` | `string` | Papel oferecido em convites de administração de Canal. |
| `Event` | `*MessageRef` | Referência ao evento original em respostas de evento. |
| `Publisher` | `string` | Autor do pacote de figurinhas. |
| `Count` | `int` | Quantidade de figurinhas no pacote. |
| `Accuracy` | `int` | Precisão em metros da localização ao vivo. |
| `Sequence` | `int` | Número sequencial da atualização de localização ao vivo. |
| `StartAt` | `string` | Data e hora em UTC de início do evento. |
| `EndAt` | `string` | Data e hora em UTC de término do evento. |
| `Video` | `bool` | Indica se o registro de chamada na conversa foi de vídeo. |
| `Images` | `int` | Quantidade de imagens no álbum. |
| `Videos` | `int` | Quantidade de vídeos no álbum. |
| `Title` | `string` | Título da cobrança ou do evento. |
| `JoinLink` | `string` | Link da reunião do evento. |
| `Canceled` | `bool` | Indica se o evento foi cancelado. |
| `LocationName` | `string` | Nome do local do evento. |
| `LocationAddress` | `string` | Endereço físico do local do evento. |
| `Action` | `string` | Ação ocorrida em mensagens de evento do sistema ou grupo. |
| `Emoji` | `string` | Emoji aplicado em mensagens de reação. |
| `Target` | `*MessageRef` | Referência à mensagem alvo de reação, fixação ou evento. |
| `Result` | `string` | Resultado da chamada ou evento registrado. |
| `Participants` | `[]Participant` | Participantes afetados por um evento de grupo. |
| `By` | `*Participant` | Participante que disparou o evento de sistema ou grupo. |
| `Reason` | `string` | Motivo registrado para o evento de sistema ou grupo. |
| `MediaType` | `string` | Tipo de mídia em eventos relacionados a arquivos. |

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
msg, _, err := client.Messages.Send(ctx, orkesio.SendMessageParams{
	To:   "5511999990001",
	Type: "text",
	Text: "Olá! Seu pedido foi confirmado.",
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.Status)
```

### Messages.UpdatePaymentStatus

Atualiza o status de uma mensagem de cobrança enviada anteriormente no WhatsApp. Atenção: envia uma atualização de pagamento visível para o cliente final na conversa e nunca é repetida automaticamente.

**Quando usar:** Use para informar na conversa que uma cobrança enviada pelo WhatsApp foi paga, cancelada ou atualizada.

**Rota da API:** `PATCH /messages/payment` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *MessagesService) UpdatePaymentStatus(ctx context.Context, params PaymentStatusUpdateParams) (PaymentStatusUpdate, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.MessageID` | `string` | Sim | Identificador da mensagem de cobrança original. |
| `params.Status` | `string` | Não | Novo status exibido para a cobrança. |
| `params.Paid` | `*bool` | Não | Marca como paga (true) ou não paga (false). |
| `params.Note` | `string` | Não | Observação opcional enviada junto com a atualização. |

**Retorno:** `(PaymentStatusUpdate, *Response, error)`. Devolve PaymentStatusUpdate com o novo status e o ID da mensagem de atualização enviada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador da mensagem de cobrança original. |
| `Status` | `string` | Novo status atribuído à cobrança. |
| `Paid` | `bool` | Indica se a cobrança foi marcada como paga. |
| `ReferenceID` | `string` | Identificador de referência da cobrança. |
| `UpdateMessageID` | `string` | Identificador da mensagem de atualização enviada na conversa. |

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
paid := true
upd, _, err := client.Messages.UpdatePaymentStatus(ctx, orkesio.PaymentStatusUpdateParams{
	MessageID: "msg_cobranca_001",
	Status:    "completed",
	Paid:      &paid,
	Note:      "Pagamento confirmado.",
})
if err != nil {
	return err
}
fmt.Println(upd.Status, upd.Paid)
```

