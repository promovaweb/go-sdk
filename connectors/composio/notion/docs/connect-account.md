# Conectar conta no Composio

O pacote executa todas as 62 ferramentas do Notion através da plataforma Composio. Antes de chamar qualquer método em produção, conecte uma conta Notion na sua conta Composio.

## Métodos de autenticação suportados

O toolkit `NOTION` na Composio suporta dois modos:

1. **OAuth 2.0 (recomendado)** — possui aplicativo gerenciado pela própria Composio (`Yes`). Basta criar a conexão no painel da Composio, autorizar o workspace do Notion e selecionar quais páginas e bases de dados serão compartilhadas.
2. **OAuth próprio** — crie uma integração **Public** em `notion.so/profile/integrations`, configure a URL de redirecionamento exata `https://backend.composio.dev/api/v1/auth-apps/add`, habilite as Capabilities necessárias e informe `Client ID` e `Client Secret` no Auth Config da Composio.
3. **API Key (integração interna)** — crie uma integração **Internal** no Notion, copie o token secreto (`ntn_` ou `secret_`), conecte na Composio via tipo `API Key` e compartilhe manualmente cada página ou base de dados com a integração no menu **Connections** do Notion.

## Permissões (Capabilities)

O Notion não usa escopos OAuth tradicionais; o acesso é controlado por **Capabilities** configuradas na integração:

- `Read content`: leitura de páginas, blocos e bases de dados.
- `Update content`: edição de blocos, páginas e linhas.
- `Insert content`: criação de páginas, blocos, linhas e comentários.
- `Read user information`: consulta de usuários (`ListUsers`, `GetAboutUser`).

O acesso é restrito **exclusivamente** às páginas e bases de dados compartilhadas com a integração durante o OAuth ou em **Settings & Members → Connections**.

## Gatilhos (Webhooks)

O toolkit `NOTION` expõe 8 gatilhos de webhook na Composio:

- `NOTION_PAGE_CREATED`, `NOTION_PAGE_CONTENT_UPDATED`, `NOTION_PAGE_PROPERTIES_UPDATED`
- `NOTION_DATABASE_CREATED`, `NOTION_DATASOURCE_CREATED`, `NOTION_DATASOURCE_SCHEMA_UPDATED`
- `NOTION_COMMENT_CREATED`, `NOTION_VIEW_CREATED`

No aplicativo gerenciado pela Composio, o endpoint de ingresso já vem provisionado. Em OAuth próprio, o Notion envia um token de verificação ao endpoint que precisa ser colado de volta no painel da integração.
