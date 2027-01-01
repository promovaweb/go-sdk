# Exemplos executáveis

Cinco programas curtos em Go para testar o pacote `facebook` contra uma Página do Facebook conectada na Composio.

## Variáveis comuns

Configure antes de rodar qualquer exemplo:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID="ca_..."
export FACEBOOK_PAGE_ID="123456789012345"
```

Exemplos que publicam, comentam, remarcam ou criam Reel exigem confirmação explícita:

```bash
export COMPOSIO_CONFIRM_WRITE=yes
```

## Como rodar

| Exemplo | O que faz | Escrita? | Comando |
| --- | --- | --- | --- |
| `carousel-post` | Publica carrossel de fotos por URL pública | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) | `FACEBOOK_PHOTO_URLS="https://.../1.jpg,https://.../2.jpg" go run ./examples/carousel-post` |
| `scheduled-queue` | Lista posts agendados e opcionalmente remarca um | Opcional (`COMPOSIO_CONFIRM_WRITE=yes`) | `go run ./examples/scheduled-queue` |
| `comment-monitor` | Lê comentários de um post e opcionalmente responde | Opcional (`COMPOSIO_CONFIRM_WRITE=yes`) | `FACEBOOK_POST_ID="123_456" go run ./examples/comment-monitor` |
| `weekly-metrics` | Puxa métricas semanais da Página e dos 5 posts recentes | Não | `go run ./examples/weekly-metrics` |
| `publish-reel` | Envia vídeo hospedado como Reel em rascunho ou agendado | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) | `FACEBOOK_REEL_URL="https://.../reel.mp4" go run ./examples/publish-reel` |
