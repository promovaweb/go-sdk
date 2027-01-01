# Limites e restrições do TikTok

Limites documentados no toolkit `TIKTOK` da Composio (versão `20261228_00`):

- **Sem exclusão de vídeo:** o toolkit não oferece ação para apagar vídeos já publicados.
- **Aplicativos não auditados:** a Content Posting API aceita apenas `SELF_ONLY` para publicação direta até o aplicativo passar pela auditoria do TikTok. Sempre consulte `QueryCreatorInfo` antes de publicar direto (`UploadVideoStream` e `PublishPhotos` fazem isso automaticamente).
- **Carrossel de fotos (`PublishPhoto` / `PublishPhotos`):** de **1 a 35** URLs HTTPS (JPG, JPEG ou WEBP), obrigatoriamente em domínio verificado no TikTok (domínios não verificados retornam `403`). Limite de taxa: 6 requisições por minuto por token de usuário. Título até 90 unidades UTF-16; descrição até 4.000 unidades UTF-16.
- **Vídeos (`UploadVideo` / `PublishVideo`):** legenda até 2.200 unidades UTF-16; `chunk_size_bytes` opcional entre 5.000.000 e 64.000.000 bytes.
- **Consulta de status (`FetchPublishStatus` / `WaitPublishStatus`):** limite de 30 requisições por minuto por token; use backoff exponencial (5s, 10s, 20s).
- **Listagem e consulta de vídeos (`ListVideos`, `QueryVideos`, `RecentVideosSummary`):**
  - `ListVideos` devolve **apenas vídeos públicos** do criador autenticado (rascunhos e `SELF_ONLY` não aparecem), com `max_count` máximo de 20 por página.
  - `QueryVideos` aceita de **1 a 20** IDs por requisição. `RecentVideosSummary` divide listas maiores em lotes de 20 sem perder nenhum ID.
- **Colaborações:** `ListCollabInvitations` e `ListCollabPosts` devolvem até 100 itens sem paginação. `LeaveCollaboration` é irreversível para aquele convite.
- **Portabilidade de dados (`DownloadUserData`):** o arquivo `.zip` baixado pode conter dados pessoais sensíveis da conta; trate o arquivo com controle de acesso adequado.
- **Gatilhos:** o toolkit `TIKTOK` não possui gatilhos (0 triggers).
