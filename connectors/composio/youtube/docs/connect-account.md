# Conectar conta do YouTube no Composio

O toolkit YouTube usa **OAuth 2.0** e conta com aplicativo gerenciado pela Composio para testes rápidos. Em produção, configure seu próprio aplicativo OAuth no Google Cloud para não dividir cota com outros usuários.

## Opção 1: Aplicativo gerenciado (desenvolvimento)

1. No painel da Composio, adicione o toolkit **YouTube** (`YOUTUBE`).
2. Conecte sua conta Google/YouTube e copie o `Connected Account ID` (`ca_...`).
3. Exporte `COMPOSIO_API_KEY` e `COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID`.

## Opção 2: OAuth próprio (recomendado para produção)

1. No Google Cloud Console, ative a **YouTube Data API v3** (e YouTube Analytics / Reporting API se usar relatórios).
2. Crie credenciais OAuth 2.0 com a URI de redirecionamento:
   `https://backend.composio.dev/api/v1/auth-apps/add`
3. Cadastre o Client ID e o Client Secret no Auth Config da Composio.
4. Publique o consent screen fora do modo **Testing**: em Testing, o Google expira refresh tokens a cada **7 dias**.

## Permissões (escopos)

O Composio usa por padrão os escopos `https://www.googleapis.com/auth/`:

- `youtube.readonly`: suficiente para consultas de leitura simples (canais, vídeos, comentários, estatísticas).
- `youtube`, `youtube.force-ssl`, `youtube.upload`: necessários para upload de vídeo, capa, legendas, playlists, comentários e lives.
- `youtube.channel-memberships.creator`, `youtubepartner`, `youtubepartner-channel-audit`: recursos de membros e parceiros CMS.

As cinco ações de **Posts** (`CreatePost`, `ListPosts`, `UpdatePost`, `DeletePost`, `UploadPostImage`) são **piloto do YouTube (PILOT-ONLY)** e exigem um projeto Google Cloud aprovado no programa piloto.
