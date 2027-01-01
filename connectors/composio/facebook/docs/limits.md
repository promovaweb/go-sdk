# Limites do Facebook

Limites e restrições documentados no toolkit Facebook (`20261228_00`) e na Meta Graph API:

- **Apenas Páginas do Facebook**: perfis pessoais não são suportados.
- **Rate limits**: a página oficial do toolkit na Composio não publica cotas numéricas fixas; trate erros de limite (`Code` 4, 17, 32 ou 613) no `*ProviderError`.
- **Agendamento de posts**: `FACEBOOK_CREATE_POST` exige no mínimo **10 minutos no futuro**; `FACEBOOK_CREATE_PHOTO_POST` exige **data futura**; `FACEBOOK_RESCHEDULE_POST` exige **entre 10 minutos e 6 meses no futuro** (UTC). Com agendamento, `published` é sempre `false`.
- **Tokens de Página nas respostas**: `FACEBOOK_LIST_MANAGED_PAGES`, `FACEBOOK_GET_PAGE_DETAILS` e `FACEBOOK_GET_USER_PAGES` podem incluir `access_token` da Página no JSON bruto (`Raw` / `ToolResult.Data`). Nunca registre esses payloads em logs.
- **Imagens e lotes**:
  - `UploadAlbumPhoto`: imagem não animada abaixo de 10 MB.
  - `UploadPhotosBatch`: até 50 fotos por chamada.
  - URLs CDN retornadas em leituras de fotos/vídeos (`GetPagePhotos`, `GetPageVideos`) expiram com o tempo.
- **Edges legados e descontinuados**:
  - `ListPageTabs`, `ListPageVisitorPosts` e `ListPageLikedPages` são recusados pela Meta na New Page Experience.
  - O Chat Plugin (`GetPageChatPlugin`) foi descontinuado pela Meta.
  - Quatro ações marcadas como `Deprecated` no catálogo possuem substituto documentado em [tools.md](tools.md).
- **Gatilhos (triggers)**: 0 gatilhos nativos na Composio. Use `SubscribePageApp` para inscrever seu app em webhooks diretamente na Meta.
- **Ações de anúncios**: as 16 ações de anúncios embutidas exigem `ads_management` e podem gerar cobrança real quando `status` for `ACTIVE` (o padrão é `PAUSED`). Um pacote dedicado de anúncios cobrirá esse domínio separadamente.
- **Ações irreversíveis ou que afetam pessoas**: exclusões (`DeletePost`, `DeleteComment`, `DeletePageMessageTemplate`, `RemovePageTask`, `RemovePageLocation`), envios no Messenger (`SendMessage`, `SendMediaMessage`), bloqueio de usuários (`BlockPageUsers`) e publicações imediatas nunca são repetidos automaticamente.
