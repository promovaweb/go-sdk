# Campaigns (Orkesio SDK para Go)

Criação, agendamento, acompanhamento, pausa, retomada e remoção de campanhas de disparo em massa.

### Campaigns.All

Percorre automaticamente todas as páginas de campanhas que atendem ao filtro informado.

**Quando usar:** Use para percorrer todas as campanhas da caixa de entrada em relatórios ou auditorias sem controlar cursor.

**Rota da API:** Iterador de paginação que chama repetidamente GET /campaigns até esgotar os cursores.

```go
func (s *CampaignsService) All(ctx context.Context, params CampaignListParams) iter.Seq2[Campaign, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Status` | `string` | Não | Filtra campanhas pelo estado atual. |

**Retorno:** `iter.Seq2[Campaign, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Campaign por vez.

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
for camp, err := range client.Campaigns.All(ctx, orkesio.CampaignListParams{ListOptions: orkesio.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(camp.ID, camp.Status)
}
```

### Campaigns.AllMessages

Percorre automaticamente todas as páginas de mensagens pertencentes a uma campanha.

**Quando usar:** Use para exportar todos os envios e resultados de uma campanha sem paginação manual.

**Rota da API:** Iterador de paginação que chama repetidamente GET /campaigns/{campaign_id}/messages até esgotar os cursores.

```go
func (s *CampaignsService) AllMessages(ctx context.Context, campaignID string, params CampaignMessagesParams) iter.Seq2[Message, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `string` | Sim | Identificador da campanha consultada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Status` | `string` | Não | Filtra mensagens da campanha pelo estado de entrega. |
| `params.To` | `string` | Não | Filtra mensagens enviadas para um destinatário específico. |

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
for msg, err := range client.Campaigns.AllMessages(ctx, "cmp_exemplo_001", orkesio.CampaignMessagesParams{ListOptions: orkesio.ListOptions{Limit: 50}}) {
	if err != nil {
		return err
	}
	fmt.Println(msg.ID, msg.Status)
}
```

### Campaigns.Create

Cria e agenda uma campanha de disparo em massa no WhatsApp. Atenção: agenda o envio de mensagens para pessoas reais e não pode ser desfeita depois que o disparo começar. Nunca é repetida automaticamente.

**Quando usar:** Use para agendar um comunicado ou disparo em lote para múltiplos contatos com controle de intervalo.

**Rota da API:** `POST /campaigns` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) Create(ctx context.Context, params CampaignCreateParams) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Não | Nome de exibição da campanha. |
| `params.ScheduledAt` | `*time.Time` | Não | Data e hora em UTC para iniciar o envio. |
| `params.DelayMinSeconds` | `*int` | Não | Intervalo mínimo em segundos entre envios. |
| `params.DelayMaxSeconds` | `*int` | Não | Intervalo máximo em segundos entre envios. |
| `params.Recipients` | `[]string` | Não | Lista de destinatários para campanhas com uma única mensagem compartilhada. |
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
| `params.Message.Type` | `string` | Sim | Tipo de conteúdo da mensagem (por exemplo, text, image, buttons ou payment). |
| `params.Message.Mentions` | `[]string` | Não | Telefones ou JIDs mencionados em grupos. |
| `params.Message.MentionAll` | `*bool` | Não | Quando ligado, menciona todos os participantes do grupo. |
| `params.Message.Forwarded` | `*bool` | Não | Quando ligado, marca a mensagem como encaminhada. |
| `params.Message.Text` | `string` | Não | Texto principal, legenda, pergunta de enquete ou nome do evento. |
| `params.Message.BackgroundColor` | `*int` | Não | Cor de fundo em inteiro ARGB para Status de texto. |
| `params.Message.Font` | `*int` | Não | Índice numérico da fonte para Status de texto. |
| `params.Message.LinkPreview` | `*bool` | Não | Ativa ou desativa a prévia automática de links. |
| `params.Message.LinkPreviewTitle` | `string` | Não | Título personalizado da prévia de link. |
| `params.Message.LinkPreviewDescription` | `string` | Não | Descrição personalizada da prévia de link. |
| `params.Message.LinkPreviewImageURL` | `string` | Não | URL pública da imagem da prévia de link. |
| `params.Message.LinkPreviewLarge` | `*bool` | Não | Quando ligado, solicita cartão grande na prévia de link. |
| `params.Message.URL` | `string` | Não | Endereço público do arquivo de mídia. |
| `params.Message.Base64` | `string` | Não | Conteúdo de mídia codificado em base64. |
| `params.Message.MimeType` | `string` | Não | Tipo MIME do arquivo de mídia. |
| `params.Message.Filename` | `string` | Não | Nome do arquivo exibido em documentos. |
| `params.Message.Thumbnail` | `string` | Não | Miniatura personalizada em base64. |
| `params.Message.ViewOnce` | `*bool` | Não | Envia imagem, vídeo ou voz como visualização única. |
| `params.Message.HD` | `*bool` | Não | Envia imagem ou vídeo em alta definição. |
| `params.Message.Animated` | `*bool` | Não | Envia vídeo como GIF animado. |
| `params.Message.AudioURL` | `string` | Não | URL do áudio para figurinhas com som. |
| `params.Message.Latitude` | `*float64` | Não | Coordenada norte-sul em graus decimais do ponto enviado no mapa na campanha. |
| `params.Message.Longitude` | `*float64` | Não | Coordenada leste-oeste em graus decimais do ponto enviado no mapa na campanha. |
| `params.Message.Name` | `string` | Não | Nome do local exibido na localização. |
| `params.Message.Address` | `string` | Não | Endereço físico exibido na localização. |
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
| `params.Message.Footer` | `string` | Não | Texto de rodapé de mensagens interativas. |
| `params.Message.ButtonText` | `string` | Não | Rótulo do botão que abre mensagens de lista. |
| `params.Message.Legacy` | `*bool` | Não | Usa o formato legado para botões ou listas. |
| `params.Message.Cards.Type` | `string` | Não | Tipo de mídia do cabeçalho ("image", "video" ou "document"). |
| `params.Message.Cards.URL` | `string` | Não | Endereço público da mídia do cabeçalho. |
| `params.Message.Cards.Base64` | `string` | Não | Mídia do cabeçalho em base64. |
| `params.Message.Cards.MimeType` | `string` | Não | Tipo MIME da mídia do cabeçalho. |
| `params.Message.Cards.Filename` | `string` | Não | Nome do arquivo quando o cabeçalho é documento. |
| `params.Message.Cards.Thumbnail` | `string` | Não | Miniatura em base64 do cabeçalho. |
| `params.Message.Cards.ViewOnce` | `*bool` | Não | Envia a mídia do cartão como visualização única. |
| `params.Message.Cards.Text` | `string` | Não | Texto principal do cartão. |
| `params.Message.Cards.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Message.Cards.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Message.Cards.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Message.Cards.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Message.Cards.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Message.Cards.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Message.Description` | `string` | Não | Descrição detalhada de um evento. |
| `params.Message.StartAt` | `string` | Não | Início do evento em UTC (RFC 3339). |
| `params.Message.EndAt` | `string` | Não | Término do evento em UTC (RFC 3339). |
| `params.Message.JoinLink` | `string` | Não | Link da reunião do evento. |
| `params.Message.ExtraGuestsAllowed` | `*bool` | Não | Permite que convidados chamem outras pessoas ao evento. |
| `params.Message.ReminderMinutes` | `*int` | Não | Antecedência em minutos para lembrete do evento. |
| `params.Message.Canceled` | `*bool` | Não | Marca o evento como cancelado. |
| `params.Message.LocationName` | `string` | Não | Nome do local do evento. |
| `params.Message.LocationAddress` | `string` | Não | Endereço do local do evento. |
| `params.Message.Items.Name` | `string` | Não | Nome do item cobrado (usado no tipo payment). |
| `params.Message.Items.Quantity` | `int` | Não | Quantidade inteira maior ou igual a 1 (usado no tipo payment). |
| `params.Message.Items.Type` | `string` | Não | Tipo da mídia do álbum: "image" ou "video" (usado no tipo album). |
| `params.Message.Items.URL` | `string` | Não | URL pública da mídia do álbum. |
| `params.Message.Items.Base64` | `string` | Não | Conteúdo em base64 da mídia do álbum. |
| `params.Message.Items.MimeType` | `string` | Não | Tipo MIME opcional da mídia do álbum. |
| `params.Message.Items.Text` | `string` | Não | Legenda opcional da mídia do álbum. |
| `params.Message.Items.HD` | `*bool` | Não | Quando ligado, envia a imagem do álbum em alta definição. |
| `params.StatusPost` | `*bool` | Não | Quando ligado, publica a mensagem compartilhada no Status do WhatsApp. |
| `params.Messages.To` | `string` | Sim | Telefone ou identificador de conversa do destinatário. |
| `params.Messages.Message.Amount` | `*DecimalAmount` | Não | Valor decimal da cobrança em DecimalAmount (omita para botão simples de copiar chave Pix). |
| `params.Messages.Message.Currency` | `string` | Não | Código ISO 4217 da moeda da cobrança (padrão BRL). |
| `params.Messages.Message.ReferenceID` | `string` | Não | Identificador de referência do pedido ou fatura. |
| `params.Messages.Message.OrderID` | `string` | Não | Identificador da mensagem de pedido recebida no WhatsApp vinculada à cobrança. |
| `params.Messages.Message.Title` | `string` | Não | Título exibido no cartão de cobrança. |
| `params.Messages.Message.Text` | `string` | Não | Observação ou descrição exibida na cobrança. |
| `params.Messages.Message.Footer` | `string` | Não | Texto de rodapé do cartão de cobrança. |
| `params.Messages.Message.Boleto` | `string` | Não | Linha digitável do boleto bancário. |
| `params.Messages.Message.Link` | `string` | Não | Link de pagamento aprovado pelo WhatsApp. |
| `params.Messages.Message.PixKey` | `string` | Não | Chave Pix ou código Pix Copia e Cola. |
| `params.Messages.Message.PixKeyType` | `string` | Não | Tipo da chave Pix ("cpf", "cnpj", "phone", "email" ou "evp"). |
| `params.Messages.Message.PixMerchantName` | `string` | Não | Nome do recebedor exibido no pagamento Pix. |
| `params.Messages.Message.InvoiceURL` | `string` | Não | Endereço público do PDF da fatura ou boleto. |
| `params.Messages.Message.InvoiceFilename` | `string` | Não | Nome do arquivo PDF exibido na fatura. |
| `params.Messages.Message.Type` | `string` | Sim | Tipo de conteúdo da mensagem (por exemplo, text, image, buttons ou payment). |
| `params.Messages.Message.Mentions` | `[]string` | Não | Telefones ou JIDs mencionados em grupos. |
| `params.Messages.Message.MentionAll` | `*bool` | Não | Quando ligado, menciona todos os participantes do grupo. |
| `params.Messages.Message.Forwarded` | `*bool` | Não | Quando ligado, marca a mensagem como encaminhada. |
| `params.Messages.Message.Text` | `string` | Não | Texto principal, legenda, pergunta de enquete ou nome do evento. |
| `params.Messages.Message.BackgroundColor` | `*int` | Não | Cor de fundo em inteiro ARGB para Status de texto. |
| `params.Messages.Message.Font` | `*int` | Não | Índice numérico da fonte para Status de texto. |
| `params.Messages.Message.LinkPreview` | `*bool` | Não | Ativa ou desativa a prévia automática de links. |
| `params.Messages.Message.LinkPreviewTitle` | `string` | Não | Título personalizado da prévia de link. |
| `params.Messages.Message.LinkPreviewDescription` | `string` | Não | Descrição personalizada da prévia de link. |
| `params.Messages.Message.LinkPreviewImageURL` | `string` | Não | URL pública da imagem da prévia de link. |
| `params.Messages.Message.LinkPreviewLarge` | `*bool` | Não | Quando ligado, solicita cartão grande na prévia de link. |
| `params.Messages.Message.URL` | `string` | Não | Endereço público do arquivo de mídia. |
| `params.Messages.Message.Base64` | `string` | Não | Conteúdo de mídia codificado em base64. |
| `params.Messages.Message.MimeType` | `string` | Não | Tipo MIME do arquivo de mídia. |
| `params.Messages.Message.Filename` | `string` | Não | Nome do arquivo exibido em documentos. |
| `params.Messages.Message.Thumbnail` | `string` | Não | Miniatura personalizada em base64. |
| `params.Messages.Message.ViewOnce` | `*bool` | Não | Envia imagem, vídeo ou voz como visualização única. |
| `params.Messages.Message.HD` | `*bool` | Não | Envia imagem ou vídeo em alta definição. |
| `params.Messages.Message.Animated` | `*bool` | Não | Envia vídeo como GIF animado. |
| `params.Messages.Message.AudioURL` | `string` | Não | URL do áudio para figurinhas com som. |
| `params.Messages.Message.Latitude` | `*float64` | Não | Coordenada norte-sul em graus decimais do ponto enviado no mapa na campanha. |
| `params.Messages.Message.Longitude` | `*float64` | Não | Coordenada leste-oeste em graus decimais do ponto enviado no mapa na campanha. |
| `params.Messages.Message.Name` | `string` | Não | Nome do local exibido na localização. |
| `params.Messages.Message.Address` | `string` | Não | Endereço físico exibido na localização. |
| `params.Messages.Message.Contacts.Name` | `string` | Sim | Nome de exibição do contato. |
| `params.Messages.Message.Contacts.Phones.Number` | `string` | Sim | Número de telefone com código do país. |
| `params.Messages.Message.Contacts.Phones.WAID` | `string` | Não | Identificador de conta WhatsApp em cartões recebidos. |
| `params.Messages.Message.Contacts.Email` | `string` | Não | E-mail opcional do contato. |
| `params.Messages.Message.Contacts.Organization` | `string` | Não | Empresa ou organização opcional do contato. |
| `params.Messages.Message.Contacts.URL` | `string` | Não | Site opcional do contato. |
| `params.Messages.Message.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Messages.Message.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Messages.Message.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Messages.Message.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Messages.Message.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Messages.Message.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Messages.Message.SelectableCount` | `*int` | Não | Limite de opções marcáveis na enquete. |
| `params.Messages.Message.Footer` | `string` | Não | Texto de rodapé de mensagens interativas. |
| `params.Messages.Message.ButtonText` | `string` | Não | Rótulo do botão que abre mensagens de lista. |
| `params.Messages.Message.Legacy` | `*bool` | Não | Usa o formato legado para botões ou listas. |
| `params.Messages.Message.Cards.Type` | `string` | Não | Tipo de mídia do cabeçalho ("image", "video" ou "document"). |
| `params.Messages.Message.Cards.URL` | `string` | Não | Endereço público da mídia do cabeçalho. |
| `params.Messages.Message.Cards.Base64` | `string` | Não | Mídia do cabeçalho em base64. |
| `params.Messages.Message.Cards.MimeType` | `string` | Não | Tipo MIME da mídia do cabeçalho. |
| `params.Messages.Message.Cards.Filename` | `string` | Não | Nome do arquivo quando o cabeçalho é documento. |
| `params.Messages.Message.Cards.Thumbnail` | `string` | Não | Miniatura em base64 do cabeçalho. |
| `params.Messages.Message.Cards.ViewOnce` | `*bool` | Não | Envia a mídia do cartão como visualização única. |
| `params.Messages.Message.Cards.Text` | `string` | Não | Texto principal do cartão. |
| `params.Messages.Message.Cards.Choices.ID` | `string` | Não | Identificador interno da opção. |
| `params.Messages.Message.Cards.Choices.Title` | `string` | Não | Texto visível da opção ou alternativa de enquete. |
| `params.Messages.Message.Cards.Choices.Description` | `string` | Não | Linha secundária opcional em itens de lista. |
| `params.Messages.Message.Cards.Choices.Action` | `string` | Não | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `params.Messages.Message.Cards.Choices.Value` | `string` | Não | URL, número de telefone ou texto copiável acionado pelo botão. |
| `params.Messages.Message.Cards.Choices.Section` | `string` | Não | Título da seção usado para agrupar opções em listas. |
| `params.Messages.Message.Description` | `string` | Não | Descrição detalhada de um evento. |
| `params.Messages.Message.StartAt` | `string` | Não | Início do evento em UTC (RFC 3339). |
| `params.Messages.Message.EndAt` | `string` | Não | Término do evento em UTC (RFC 3339). |
| `params.Messages.Message.JoinLink` | `string` | Não | Link da reunião do evento. |
| `params.Messages.Message.ExtraGuestsAllowed` | `*bool` | Não | Permite que convidados chamem outras pessoas ao evento. |
| `params.Messages.Message.ReminderMinutes` | `*int` | Não | Antecedência em minutos para lembrete do evento. |
| `params.Messages.Message.Canceled` | `*bool` | Não | Marca o evento como cancelado. |
| `params.Messages.Message.LocationName` | `string` | Não | Nome do local do evento. |
| `params.Messages.Message.LocationAddress` | `string` | Não | Endereço do local do evento. |
| `params.Messages.Message.Items.Name` | `string` | Não | Nome do item cobrado (usado no tipo payment). |
| `params.Messages.Message.Items.Quantity` | `int` | Não | Quantidade inteira maior ou igual a 1 (usado no tipo payment). |
| `params.Messages.Message.Items.Type` | `string` | Não | Tipo da mídia do álbum: "image" ou "video" (usado no tipo album). |
| `params.Messages.Message.Items.URL` | `string` | Não | URL pública da mídia do álbum. |
| `params.Messages.Message.Items.Base64` | `string` | Não | Conteúdo em base64 da mídia do álbum. |
| `params.Messages.Message.Items.MimeType` | `string` | Não | Tipo MIME opcional da mídia do álbum. |
| `params.Messages.Message.Items.Text` | `string` | Não | Legenda opcional da mídia do álbum. |
| `params.Messages.Message.Items.HD` | `*bool` | Não | Quando ligado, envia a imagem do álbum em alta definição. |
| `params.Messages.StatusPost` | `*bool` | Não | Quando ligado, publica esta entrada no Status do WhatsApp. |

**Retorno:** `(Campaign, *Response, error)`. Devolve a Campaign criada com total de mensagens e estado inicial.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da campanha. |
| `Name` | `string` | Nome de exibição da campanha. |
| `Status` | `string` | Estado atual da campanha ("scheduled", "running", "paused", "completed", entre outros). |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC agendadas para início. |
| `DelayMinSeconds` | `int` | Espera mínima em segundos entre mensagens da campanha. |
| `DelayMaxSeconds` | `int` | Espera máxima em segundos entre mensagens da campanha. |
| `Total` | `int` | Quantidade total de mensagens previstas na campanha. |
| `Sent` | `int` | Quantidade de mensagens enviadas. |
| `Delivered` | `int` | Quantidade de mensagens entregues aos aparelhos. |
| `Read` | `int` | Quantidade de mensagens lidas pelos destinatários. |
| `Played` | `int` | Quantidade de áudios reproduzidos pelos destinatários. |
| `Failed` | `int` | Quantidade de mensagens que falharam no envio. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação da campanha. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última atualização da campanha. |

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
camp, _, err := client.Campaigns.Create(ctx, orkesio.CampaignCreateParams{
	Name:       "Aviso de Manutenção",
	Recipients: []string{"5511999990001", "5511999990002"},
	Message: &orkesio.CampaignMessage{
		Type: "text",
		Text: "Manutenção programada hoje às 22h.",
	},
})
if err != nil {
	return err
}
fmt.Println(camp.ID, camp.Total)
```

### Campaigns.Delete

Exclui permanentemente uma campanha e seu registro. Ação irreversível. Nunca é repetida automaticamente.

**Quando usar:** Use para remover uma campanha cancelada ou concluída que não precisa mais ficar registrada.

**Rota da API:** `DELETE /campaigns/{campaign_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) Delete(ctx context.Context, campaignID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `string` | Sim | Identificador da campanha a excluir. |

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
if _, err := client.Campaigns.Delete(ctx, "cmp_exemplo_001"); err != nil {
	return err
}
```

### Campaigns.DeleteMany

Exclui permanentemente várias campanhas de uma vez conforme os filtros informados. Ação irreversível em massa. Nunca é repetida automaticamente.

**Quando usar:** Use para limpar em lote campanhas antigas ou em um status específico.

**Rota da API:** `DELETE /campaigns` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) DeleteMany(ctx context.Context, params CampaignDeleteManyParams) (CampaignDeleteManyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Status` | `string` | Não | Remove campanhas que estejam neste estado. |
| `params.OlderThanHours` | `*int` | Não | Remove campanhas mais antigas que esta quantidade de horas. |
| `params.All` | `*bool` | Não | Quando ligado, remove todas as campanhas compatíveis. |

**Retorno:** `(CampaignDeleteManyResult, *Response, error)`. Devolve CampaignDeleteManyResult com as quantidades de campanhas e mensagens removidas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DeletedMessages` | `int` | Quantidade total de mensagens de campanha removidas. |
| `DeletedCampaigns` | `int` | Quantidade total de campanhas removidas. |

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
hours := 168
res, _, err := client.Campaigns.DeleteMany(ctx, orkesio.CampaignDeleteManyParams{
	Status:         "completed",
	OlderThanHours: &hours,
})
if err != nil {
	return err
}
fmt.Println(res.DeletedCampaigns, res.DeletedMessages)
```

### Campaigns.Get

Busca os detalhes completos e contadores de progresso de uma campanha específica.

**Quando usar:** Use para acompanhar o andamento e os contadores de entrega de uma campanha específica.

**Rota da API:** `GET /campaigns/{campaign_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) Get(ctx context.Context, campaignID string) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `string` | Sim | Identificador da campanha consultada. |

**Retorno:** `(Campaign, *Response, error)`. Devolve o objeto Campaign com contadores de envio, entrega, leitura e falhas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da campanha. |
| `Name` | `string` | Nome de exibição da campanha. |
| `Status` | `string` | Estado atual da campanha ("scheduled", "running", "paused", "completed", entre outros). |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC agendadas para início. |
| `DelayMinSeconds` | `int` | Espera mínima em segundos entre mensagens da campanha. |
| `DelayMaxSeconds` | `int` | Espera máxima em segundos entre mensagens da campanha. |
| `Total` | `int` | Quantidade total de mensagens previstas na campanha. |
| `Sent` | `int` | Quantidade de mensagens enviadas. |
| `Delivered` | `int` | Quantidade de mensagens entregues aos aparelhos. |
| `Read` | `int` | Quantidade de mensagens lidas pelos destinatários. |
| `Played` | `int` | Quantidade de áudios reproduzidos pelos destinatários. |
| `Failed` | `int` | Quantidade de mensagens que falharam no envio. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação da campanha. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última atualização da campanha. |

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
camp, _, err := client.Campaigns.Get(ctx, "cmp_exemplo_001")
if err != nil {
	return err
}
fmt.Println(camp.Status, camp.Sent, camp.Failed)
```

### Campaigns.List

Lista uma página de campanhas da caixa de entrada usando paginação por cursor.

**Quando usar:** Use para exibir uma página de campanhas no painel com filtro por estado.

**Rota da API:** `GET /campaigns` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) List(ctx context.Context, params CampaignListParams) (Page[Campaign], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Status` | `string` | Não | Filtra campanhas pelo estado atual. |

**Retorno:** `(Page[Campaign], *Response, error)`. Devolve Page[Campaign] com as campanhas da página e o cursor da próxima.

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
page, _, err := client.Campaigns.List(ctx, orkesio.CampaignListParams{Status: "running", ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Campaigns.ListMessages

Lista uma página de mensagens geradas por uma campanha específica.

**Quando usar:** Use para inspecionar página por página quais destinatários de uma campanha receberam ou falharam.

**Rota da API:** `GET /campaigns/{campaign_id}/messages` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) ListMessages(ctx context.Context, campaignID string, params CampaignMessagesParams) (Page[Message], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `string` | Sim | Identificador da campanha consultada. |
| `params.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `params.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |
| `params.Status` | `string` | Não | Filtra mensagens da campanha pelo estado de entrega. |
| `params.To` | `string` | Não | Filtra mensagens enviadas para um destinatário específico. |

**Retorno:** `(Page[Message], *Response, error)`. Devolve Page[Message] com as mensagens da campanha na página atual.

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
page, _, err := client.Campaigns.ListMessages(ctx, "cmp_exemplo_001", orkesio.CampaignMessagesParams{Status: "failed", ListOptions: orkesio.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Campaigns.Stats

Consulta o estado atual e a taxa de processamento do motor de campanhas da caixa de entrada.

**Quando usar:** Use para monitorar a vazão atual e o horário do próximo envio no motor de campanhas.

**Rota da API:** `GET /campaigns/stats` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) Stats(ctx context.Context) (CampaignStats, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(CampaignStats, *Response, error)`. Devolve CampaignStats com estado do processador, velocidade e horário do próximo envio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Estado atual do processador de campanhas. |
| `CurrentCampaignID` | `string` | Identificador da campanha em execução no momento, se houver. |
| `DelayMinSeconds` | `int` | Espera mínima atual entre disparos em segundos. |
| `DelayMaxSeconds` | `int` | Espera máxima atual entre disparos em segundos. |
| `MessagesProcessed` | `int` | Quantidade acumulada de mensagens processadas. |
| `AvgProcessingMS` | `int` | Tempo médio de processamento por mensagem em milissegundos. |
| `MessagesPerMinute` | `float64` | Taxa atual de envio em mensagens por minuto. |
| `NextSendAt` | `*time.Time` | Data e hora em UTC previstas para o próximo disparo. |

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
stats, _, err := client.Campaigns.Stats(ctx)
if err != nil {
	return err
}
fmt.Println(stats.Status, stats.MessagesPerMinute)
```

### Campaigns.Update

Pausa, retoma ou reagenda uma campanha existente. Nunca é repetida automaticamente.

**Quando usar:** Use para pausar uma campanha em andamento, retomá-la ou mudar a data de início agendada.

**Rota da API:** `PATCH /campaigns` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *CampaignsService) Update(ctx context.Context, params CampaignUpdateParams) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.CampaignID` | `string` | Sim | Identificador da campanha a atualizar. |
| `params.Status` | `*string` | Não | Novo estado desejado para pausar ou retomar. |
| `params.ScheduledAt` | `*time.Time` | Não | Nova data e hora em UTC para reagendamento. |

**Retorno:** `(Campaign, *Response, error)`. Devolve a Campaign atualizada e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da campanha. |
| `Name` | `string` | Nome de exibição da campanha. |
| `Status` | `string` | Estado atual da campanha ("scheduled", "running", "paused", "completed", entre outros). |
| `ScheduledAt` | `*time.Time` | Data e hora em UTC agendadas para início. |
| `DelayMinSeconds` | `int` | Espera mínima em segundos entre mensagens da campanha. |
| `DelayMaxSeconds` | `int` | Espera máxima em segundos entre mensagens da campanha. |
| `Total` | `int` | Quantidade total de mensagens previstas na campanha. |
| `Sent` | `int` | Quantidade de mensagens enviadas. |
| `Delivered` | `int` | Quantidade de mensagens entregues aos aparelhos. |
| `Read` | `int` | Quantidade de mensagens lidas pelos destinatários. |
| `Played` | `int` | Quantidade de áudios reproduzidos pelos destinatários. |
| `Failed` | `int` | Quantidade de mensagens que falharam no envio. |
| `CreatedAt` | `*time.Time` | Data e hora em UTC de criação da campanha. |
| `UpdatedAt` | `*time.Time` | Data e hora em UTC da última atualização da campanha. |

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
status := "paused"
camp, _, err := client.Campaigns.Update(ctx, orkesio.CampaignUpdateParams{
	CampaignID: "cmp_exemplo_001",
	Status:     &status,
})
if err != nil {
	return err
}
fmt.Println(camp.Status)
```

