# Publicação, agendamento, comentários e Messenger

Os atalhos de escrita preservam o texto informado exatamente como veio (sem remover espaços nem quebras de linha) e **nunca** fazem retry automático.

## Publicar texto, foto ou várias fotos

`PublishPost` escolhe automaticamente a ferramenta adequada:

- **Texto ou link**: chama `CreatePost` (`FACEBOOK_CREATE_POST`).
- **Uma foto por URL**: chama `CreatePhotoPost` (`FACEBOOK_CREATE_PHOTO_POST`).
- **Várias fotos (carrossel)**: chama `CreateMultiPhotoPost` (`FACEBOOK_CREATE_MULTI_PHOTO_POST`).

```go
res, err := client.PublishPost(ctx, facebook.PublishPostInput{
	PageID:  pageID,
	Message: "Novo guia no ar!",
	Link:    "https://promovaweb.com",
})
```

### Agendamento e reagendamento

Para agendar texto ou foto única, informe `ScheduledAt` em `PublishPostInput`. Para alterar o horário de um post já agendado, use `RescheduleScheduledPost`.

Cada ação aplica exatamente o limite informado na sua descrição oficial na Composio, devolvendo `ErrScheduleOutOfRange` antes da chamada HTTP quando o horário está fora da faixa:

- **`PublishPost` com texto/link (`FACEBOOK_CREATE_POST`)**: exige no mínimo **10 minutos no futuro** (UTC) e envia `published=false`.
- **`PublishPost` com foto única (`FACEBOOK_CREATE_PHOTO_POST`)**: exige apenas **data futura** (UTC) e envia `published=false`.
- **`RescheduleScheduledPost` (`FACEBOOK_RESCHEDULE_POST`)**: exige **entre 10 minutos e 6 meses no futuro** (UTC).

Outras validações antes do envio:

- `ScheduledAt` não pode ser combinado com `Published: true`.
- `CreateMultiPhotoPost` não suporta `Published` nem `ScheduledAt`; informar qualquer um dos dois com `PhotoURLs` retorna erro antes do envio.
- Combinações incompatíveis (`PhotoURL` com `PhotoURLs`, ou `Link` com foto) são recusadas explicitamente.
- `CreatePost` exige `Message` (informar apenas `Link` sem `Message` é recusado).

## Responder comentários

```go
reply, err := client.ReplyComment(ctx, facebook.ReplyCommentInput{
	PageID:   pageID,
	ObjectID: commentOrPostID,
	Message:  "Obrigado pelo retorno!",
})
```

## Enviar mensagem no Messenger

`SendMessenger` envia texto (`SendMessage`) ou mídia (`SendMediaMessage`, com `MediaType` em `image`, `video`, `audio` ou `file`). Mensagens enviadas no Messenger **não podem ser desfeitas**.

```go
msg, err := client.SendMessenger(ctx, facebook.SendMessengerInput{
	PageID:        pageID,
	RecipientID:   psid,
	Text:          "Recebemos sua solicitação.",
	MessagingType: "RESPONSE",
})
```

## Resumo de métricas

`PageMetricsSummary` consulta `GetPageInsights` e, quando `PostIDs` é informado, `GetPostInsights` para cada post. `PageRaw` guarda o JSON da chamada da Página e `PostRaw` guarda o JSON de cada post. Se algum post falhar no meio, o resultado parcial devolve as métricas já lidas (`PageMetrics` e `PostMetrics`), todos os `LogIDs`, os payloads em `PageRaw`/`PostRaw`, `FailedPostID` e um erro encadeado que informa qual post falhou preservando `errors.Is` e `errors.As`:

```go
summary, err := client.PageMetricsSummary(ctx, facebook.PageMetricsSummaryInput{
	PageID:      pageID,
	Metrics:     "page_follows,page_daily_follows_unique",
	Period:      "week",
	PostIDs:     []string{"123_456"},
	PostMetrics: "post_media_view,post_total_media_view_unique",
	PostPeriod:  "lifetime",
})
```
