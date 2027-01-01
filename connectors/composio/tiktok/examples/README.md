# Exemplos do TikTok SDK para Go, pelo Composio

Cinco exemplos curtos e executáveis. Os exemplos que escrevem ou publicam exigem `COMPOSIO_CONFIRM_WRITE=yes`.

| Exemplo | O que faz | Escrita? |
| --- | --- | --- |
| [upload-draft](upload-draft/main.go) | Envia um vídeo local para o rascunho (caixa de entrada) e acompanha o status até `in_inbox` | Sim |
| [post-photos](post-photos/main.go) | Envia um carrossel de 1 a 35 fotos HTTPS (padrão rascunho `MEDIA_UPLOAD`) e acompanha o status | Sim |
| [upload-batch](upload-batch/main.go) | Envia vários cortes em paralelo para o rascunho via `UploadVideos` | Sim |
| [recent-videos](recent-videos/main.go) | Lista vídeos públicos recentes e consulta visualizações e curtidas em lotes de até 20 IDs | Não |
| [oembed](oembed/main.go) | Puxa HTML de embed público de um vídeo ou perfil via `GetOEmbed` | Não |

## Como rodar

Defina as variáveis da Composio:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

### Exemplos de leitura

```bash
go run ./examples/recent-videos
TIKTOK_VIDEO_URL="https://www.tiktok.com/@scout2015/video/6718335390845095173" go run ./examples/oembed
```

### Exemplos de escrita

```bash
COMPOSIO_CONFIRM_WRITE=yes TIKTOK_VIDEO_FILE="./corte.mp4" go run ./examples/upload-draft
COMPOSIO_CONFIRM_WRITE=yes TIKTOK_PHOTO_URLS="https://seu-dominio-verificado.com/slide1.jpg,https://seu-dominio-verificado.com/slide2.jpg" go run ./examples/post-photos
COMPOSIO_CONFIRM_WRITE=yes TIKTOK_BATCH_S3_KEYS="s3/corte1.mp4,s3/corte2.mp4,s3/corte3.mp4" go run ./examples/upload-batch
```
