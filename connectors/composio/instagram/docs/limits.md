# Limites do Instagram e da Meta

Estes limites são impostos pela **Meta / Instagram Graph API** e aplicam-se a
todas as chamadas executadas pelo Composio.

## Requisitos de conta

- **Somente Business ou Creator**: contas pessoais não são aceitas pela API da Meta.
- **Mídia acessível publicamente**: `image_url`, `video_url` e `cover_url`
  precisam estar em URLs HTTP/HTTPS públicas para que os servidores da Meta
  consigam fazer o download.

## Limites de conteúdo

| Recurso | Limite da plataforma |
| --- | --- |
| Legenda (`caption`) | Até **2.200 caracteres**, máximo de **30 hashtags** e **20 menções** |
| Texto alternativo (`alt_text`) | Até **1.000 caracteres** (somente imagens) |
| Carrossel (`PublishCarousel`) | Entre **2 e 20 itens** (fotos e/ou vídeos) |
| Validade do container (`creation_id`) | Expira em menos de **24 horas** se não for publicado |
| Cota de publicação por janela móvel | Consulte em tempo real com `Client.GetPublishingLimit` |

## Permissões e Meta App Review

- O app OAuth gerenciado da Composio atende testes iniciais e fluxos básicos.
- Recursos como moderação de comentários (`instagram_manage_comments`),
  mensagens diretas (`instagram_manage_messages`) e webhooks da Meta exigem
  **Meta App Review** no seu próprio Meta Developer App configurado como
  **Custom Auth Config** na Composio.

## Slugs antigos (`Deprecated:`)

Algumas ferramentas do toolkit Instagram na Composio foram substituídas por
novos slugs (por exemplo, `INSTAGRAM_CREATE_POST` e
`INSTAGRAM_CREATE_MEDIA_CONTAINER`). O pacote mantém esses métodos com o
comentário `Deprecated:` para compatibilidade; os ajudantes `PublishPhoto`,
`PublishVideo` e `PublishCarousel` utilizam exclusivamente os slugs atuais
(`INSTAGRAM_POST_IG_USER_MEDIA`, `INSTAGRAM_CREATE_CAROUSEL_CONTAINER`,
`INSTAGRAM_GET_POST_STATUS` e `INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH`).
