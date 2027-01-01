# Limites e recursos piloto do YouTube

## Cotas da API

- A YouTube Data API v3 aplica cotas rígidas por projeto Google Cloud (por exemplo, uploads consomem um volume elevado de unidades de cota).
- No aplicativo gerenciado pela Composio, a cota é compartilhada entre usuários. Em produção, configure seu próprio OAuth no Google Cloud.

## Limites operacionais por ação

| Recurso / Ação | Limite documentado | Comportamento no pacote |
| --- | --- | --- |
| `YOUTUBE_BATCH_GET_VIDEO_STATS` (`VideoStats`) | Até 50 vídeos por chamada | `VideoStats` divide automaticamente em lotes de 50 |
| `YOUTUBE_LIST_RATED_VIDEOS` | Até 1.000 vídeos | Paginação via `PageToken` |
| `YOUTUBE_STREAM_LIVE_CHAT_MESSAGES` | Máximo de 1 MiB por chamada | Retorno direto em `ToolResult` |
| `YOUTUBE_UPLOAD_CAPTION_TRACK` (`UploadCaption`) | Até 100 MiB por arquivo | `UploadCaption` recusa arquivos maiores com `ErrCaptionTooLarge` |
| `YOUTUBE_UPDATE_THUMBNAIL` (`SetThumbnail`) | JPG, PNG ou GIF abaixo de 2 MiB; canal verificado | `SetThumbnail` valida URL `https://` |
| `YOUTUBE_CREATE_REPORTING_JOB` | Relatórios bulk prontos em até 24h | Consulta posterior via `ListJobReports` e `DownloadReportingMedia` |

## Recursos piloto (PILOT-ONLY)

As cinco ações de **Posts da Comunidade** são piloto do YouTube e exigem um projeto Google Cloud aprovado:

- `CreatePost` (`YOUTUBE_CREATE_POST`) — publica imediatamente e de forma pública (irreversível, sem agendamento)
- `ListPosts` (`YOUTUBE_LIST_POSTS`)
- `UpdatePost` (`YOUTUBE_UPDATE_POST`)
- `DeletePost` (`YOUTUBE_DELETE_POST`) — exclusão definitiva
- `UploadPostImage` (`YOUTUBE_UPLOAD_POST_IMAGE`)

## Ações irreversíveis e sem repetição automática

Ferramentas que publicam, enviam mensagem, encerram transmissão ou apagam dados (`UploadVideo`, `MultipartUploadVideo`, `CreatePost`, `CreateComment`, `CreateCommentReply`, `CreateLiveChatMessage`, `TransitionLiveBroadcast`, `TransitionLiveChatMessage`, `CreateLiveChatBan`, `CreateAbuseReport`, `ReportVideoAbuse` e todas as ações `Delete*`) nunca são repetidas automaticamente. Em caso de `composio.ErrWriteResponseUnreadable` ou `ErrMissingResultField`, confira o estado real no YouTube antes de reenviar.

## Download de vídeos

A API do YouTube (e o toolkit na Composio) não oferece download de vídeo. Apenas legendas (`LoadCaptions`) e relatórios bulk (`DownloadReportingMedia`) têm download disponível.
