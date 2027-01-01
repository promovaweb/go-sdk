# Publicação de vídeos, fotos e acompanhamento de status

> **Atenção:** o toolkit do TikTok na Composio **não possui ferramenta para apagar vídeo**. Depois que uma publicação direta conclui no TikTok, a remoção só pode ser feita manualmente no aplicativo ou site do TikTok. Por segurança, os atalhos enviam para **rascunho (caixa de entrada)** por padrão.

## 1. Enviar vídeo por leitura contínua (`UploadVideoStream`)

`UploadVideoStream` envia o arquivo em fluxo para o armazenamento da Composio sem carregar o vídeo inteiro em memória e chama `TIKTOK_UPLOAD_VIDEO` uma única vez (sem repetição automática).

- **Padrão seguro (`Publish: false`):** envia `publish: false` explícito para a caixa de entrada (rascunho). Opções exclusivas de publicação direta (`PrivacyLevel`, `Caption`, toggles e `VideoCoverTimestampMS`) são recusadas antes do envio.
- **Publicação direta (`Publish: true`):** exige `PrivacyLevel` válido, consulta `QueryCreatorInfo` antes de enviar os bytes e recusa qualquer privacidade que a conta não aceite (`ErrPrivacyLevelNotAllowed`).
- `Caption` é enviada intacta (sem `TrimSpace`) e validada até 2.200 unidades UTF-16.

```go
res, err := client.UploadVideoStream(ctx, tiktok.UploadVideoStreamInput{
	FileName: "corte.mp4",
	MIMEType: "video/mp4",
	Body:     file,
})
```

## 2. Publicar ou enviar fotos (`PublishPhotos`)

Aceita de **1 a 35** URLs HTTPS de imagens (JPG, JPEG ou WEBP) hospedadas em um domínio verificado no TikTok, com `CoverIndex` entre `0` e `len(PhotoURLs)-1`.

- **Padrão seguro (`Mode: ""` ou `PhotoModeMediaUpload`):** envia para a caixa de entrada (rascunho) e recusa opções exclusivas de `DIRECT_POST`.
- **Publicação direta (`Mode: PhotoModeDirectPost`):** exige `PrivacyLevel` e consulta `QueryCreatorInfo` antes de chamar `TIKTOK_POST_PHOTO`.
- `Title` (até 90 unidades UTF-16) e `Description` (até 4.000 unidades UTF-16) passam sem `TrimSpace`.

## 3. Acompanhar o resultado (`WaitPublishStatus`)

A publicação no TikTok é assíncrona. Nunca reenvie `UploadVideo`, `PublishVideo` ou `PublishPhoto` para o mesmo `publish_id` enquanto o processamento estiver em andamento. Use `WaitPublishStatus`, que faz backoff exponencial (5s, 10s, 20s) respeitando `Timeout` e `ctx`:

| `State` | Status do TikTok | Erro | Significado |
| --- | --- | --- | --- |
| `ready` | `PUBLISH_COMPLETE` | `nil` | Publicação direta concluída; `PublicPostIDs` traz os IDs decimais quando públicos. |
| `in_inbox` | `SEND_TO_USER_INBOX` | `nil` | O vídeo ou carrossel chegou à **caixa de entrada como rascunho**, não foi publicado ainda. Falta a pessoa abrir o aplicativo do TikTok para revisar e concluir a publicação. |
| `processing` | `PROCESSING_UPLOAD`, `PROCESSING_DOWNLOAD`, `PROCESSING_MODERATION`, `PUBLISH_IN_PROGRESS` | `ErrPublishPending` | O tempo limite, `MaxAttempts` ou o contexto encerrou antes do fim; continue consultando o mesmo `publish_id`. |
| `failed` | `FAILED` | `ErrPublishFailed` | TikTok recusou o envio; veja `FailReason`. |

## 4. Sair de colaboração (`LeaveCollab`)

Sair de uma colaboração é definitivo para aquele convite (o vídeo continua publicado). `LeaveCollab` exige `ConfirmLeave: true`; sem essa confirmação explícita, devolve `ErrConfirmationRequired` antes de chamar a API.
