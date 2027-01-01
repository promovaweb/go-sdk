# Atalhos de alto nível

Além dos 113 métodos tipados de `tools.go`, o pacote `youtube` oferece seis atalhos sem JSON cru para as tarefas mais frequentes. Todos preservam `LogID` e `Raw` (inclusive quando a ferramenta devolve erro) e retornam `ErrUnrecognizedResponse` quando a resposta da API não é reconhecida.

## 1. `UploadVideoStream` — enviar vídeo em leitura contínua

Envia um `io.Reader` diretamente para o armazenamento temporário da Composio (sem carregar o arquivo inteiro em memória) e publica via `YOUTUBE_UPLOAD_VIDEO` (ou `YOUTUBE_MULTIPART_UPLOAD_VIDEO` com `UseMultipart: true`).

- **Privacidade segura por padrão**: se `PrivacyStatus` vier vazio, tanto `YOUTUBE_UPLOAD_VIDEO` quanto `YOUTUBE_MULTIPART_UPLOAD_VIDEO` recebem `"private"` (`PrivacyPrivate`). O campo `PrivacyStatus` do resultado reflete o valor devolvido pela resposta da API, não o do pedido. Valores aceitos na entrada: `"private"`, `"unlisted"` e `"public"`.
- **Conteúdo preservado**: `Title` e `Description` são enviados exatamente como recebidos, sem `TrimSpace`.
- **Sem repetição automática**: se faltar `VideoID` na resposta, o erro avisa que o vídeo pode já existir no YouTube e pede conferência antes de tentar novamente.

## 2. `SetThumbnail` — trocar capa do vídeo

Atualiza a miniatura de um vídeo via `YOUTUBE_UPDATE_THUMBNAIL`. Exige URL `https://` válida (`http://` é aceito apenas em endereços locais de teste) e canal verificado no YouTube.

## 3. `VideoStats` — raio-X de vários vídeos

Consulta visualizações, curtidas, comentários e metadados básicos usando `YOUTUBE_BATCH_GET_VIDEO_STATS`.

- **Divisão automática em lotes de 50 e lista `Missing`**: listas maiores que `MaxVideoStatsBatchSize` (50) são divididas sem perder nenhum ID; IDs repetidos são deduplicados preservando a ordem; vídeos removidos ou privados ausentes na resposta aparecem em `Missing` na ordem pedida.
- **Contadores opcionais (`*int64`)**: `ViewCount`, `LikeCount` e `CommentCount` usam `*int64` para distinguir `0` informado pela API de `nil` (quando o canal oculta curtidas, desativa comentários ou a API omite o campo). Valores em formato inválido retornam erro.
- **Resultado parcial em caso de erro**: se um lote posterior falhar, o método devolve os vídeos já lidos, `LogIDs` e `Raw` junto com o erro.

## 4. `ListComments` — listar comentários paginados

Percorre páginas de `YOUTUBE_LIST_COMMENT_THREADS2` até `MaxPages` (padrão 1) ou `MaxComments`.

- **Corte no meio da página (`Truncated`)**: se `MaxComments` interromper no meio de uma página, `Truncated` sai `true` e `NextPageToken` é limpo para não pular comentários descartados daquela página.
- **Proteção contra loop de paginação**: se o cursor `nextPageToken` se repetir, a função interrompe imediatamente e devolve os comentários já lidos junto com `ErrRepeatedPageToken`.

## 5. `ReplyComment` — responder comentário

Publica resposta em um comentário existente via `YOUTUBE_CREATE_COMMENT_REPLY`. `Text` é enviado exatamente como recebido (sem `TrimSpace`) e a chamada nunca se repete automaticamente.

## 6. `UploadCaption` — enviar legenda

Envia um arquivo de legenda (`.srt`, `.vtt`, etc., até `MaxCaptionBytes` = 100 MiB) em leitura contínua e cria a faixa via `YOUTUBE_UPLOAD_CAPTION_TRACK`. Arquivos acima de 100 MiB retornam `ErrCaptionTooLarge` antes do upload.
