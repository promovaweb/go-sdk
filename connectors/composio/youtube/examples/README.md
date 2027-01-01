# Exemplos do YouTube SDK para Go

Cinco exemplos curtos e executáveis sobre o pacote `youtube-composio-sdk-go`. Todos leem `COMPOSIO_API_KEY` (e opcionalmente `COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID`, `COMPOSIO_YOUTUBE_USER_ID` e `COMPOSIO_YOUTUBE_VERSION`) do ambiente.

Exemplos que modificam o canal exigem `COMPOSIO_CONFIRM_WRITE=yes` para evitar alterações acidentais.

| Exemplo | Tipo | Variáveis extras | Como rodar |
| --- | --- | --- | --- |
| [`video-xray`](video-xray/main.go) | Leitura | `YOUTUBE_VIDEO_IDS` (separados por vírgula) | `YOUTUBE_VIDEO_IDS=id1,id2 go run ./examples/video-xray` |
| [`upload-captions`](upload-captions/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes`, `YOUTUBE_VIDEO_ID`, `YOUTUBE_CAPTION_FILE`, `YOUTUBE_CAPTION_LANGUAGE`, `YOUTUBE_CAPTION_NAME` | `COMPOSIO_CONFIRM_WRITE=yes YOUTUBE_VIDEO_ID=id1 YOUTUBE_CAPTION_FILE=legenda.srt go run ./examples/upload-captions` |
| [`moderate-comments`](moderate-comments/main.go) | Leitura / Escrita | `YOUTUBE_VIDEO_ID` (e `COMPOSIO_CONFIRM_WRITE=yes` + `YOUTUBE_REPLY_TEXT` para responder) | `YOUTUBE_VIDEO_ID=id1 go run ./examples/moderate-comments` |
| [`organize-playlist`](organize-playlist/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes`, `YOUTUBE_PLAYLIST_ID`, `YOUTUBE_VIDEO_ID` | `COMPOSIO_CONFIRM_WRITE=yes YOUTUBE_PLAYLIST_ID=pl1 YOUTUBE_VIDEO_ID=id1 go run ./examples/organize-playlist` |
| [`weekly-analytics`](weekly-analytics/main.go) | Leitura | Nenhuma (usa `channel==MINE` nos últimos 7 dias) | `go run ./examples/weekly-analytics` |
