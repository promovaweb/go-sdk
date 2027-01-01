# Conectar conta no Composio

O pacote `facebook` autentica via OAuth2 na Composio e opera **exclusivamente sobre Páginas do Facebook** (perfis pessoais não são suportados pela API de Páginas da Meta).

## Aplicativo gerenciado pelo Composio

A Composio disponibiliza um aplicativo gerenciado (`OAUTH2`) para iniciar rapidamente. No painel da Composio:

1. Crie ou abra o Auth Config do toolkit **Facebook**.
2. Conecte uma conta Meta que administre ao menos uma Página do Facebook.
3. Copie o `connected_account_id` (`ca_...`) e configure em `COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID` ou `WithConnectedAccountID`.

## Aplicativo próprio no Meta for Developers

Para produção com marca própria ou controle de revisão:

1. Crie um app no Meta for Developers vinculado a um **Business Portfolio**.
2. Configure o URI de redirecionamento OAuth:
   `https://backend.composio.dev/api/v1/auth-apps/add`
3. Publique o aplicativo e informe o **App ID** e o **App Secret** no Auth Config da Composio.

## Permissões e App Review

Permissões padrão usadas pelo toolkit:

- `public_profile`, `email`, `business_management`
- `pages_show_list`, `pages_read_engagement`, `pages_manage_posts`, `pages_manage_engagement`, `pages_read_user_content`, `pages_manage_metadata`
- `pages_messaging` (atendimento no Messenger da Página)
- `read_insights` (métricas da Página e dos posts)
- `ads_management` (necessária apenas para as ações de anúncios listadas em [tools.md](tools.md))

A Meta exige **App Review** antes que pessoas sem papel cadastrado no app possam conceder a maior parte dessas permissões.
