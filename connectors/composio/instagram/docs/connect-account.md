# Conectar a conta no Composio

O pacote `instagram` executa as ferramentas do Instagram através da Composio.
Antes de publicar ou consultar métricas, você precisa conectar uma conta
Instagram na sua organização Composio e obter o `connected_account_id` (`ca_...`).

## Pré-requisitos da conta Instagram

- A conta precisa ser **Instagram Business** ou **Instagram Creator**. Contas
  pessoais são recusadas pela Meta Graph API.
- Para fluxos de publicação e insights, a conta precisa estar vinculada a uma
  Página do Facebook (quando exigido pelo fluxo OAuth escolhido na Meta).

## Passo a passo no painel da Composio

1. Crie uma conta em [composio.dev](https://composio.dev) e gere uma
   **API Key** de projeto (`COMPOSIO_API_KEY`).
2. Em **Auth Configs**, adicione o toolkit **Instagram**.
3. Conecte sua conta Instagram Business ou Creator e copie o identificador da
   conta conectada (`ca_...`).
4. Defina `COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID="ca_..."` no ambiente ou passe
   `instagram.WithConnectedAccountID("ca_...")` ao criar o cliente.

## App gerenciado vs. Custom Auth Config (Meta App Review)

- **App gerenciado da Composio**: suficiente para começar rápido em testes e
  operações básicas habilitadas pela Composio.
- **Custom Auth Config (seu próprio Meta Developer App)**: obrigatório para
  produção com permissões avançadas como gerenciamento de comentários
  (`instagram_manage_comments`), mensagens diretas (`instagram_manage_messages`)
  e webhooks da Meta.
  - Crie seu app em [developers.facebook.com](https://developers.facebook.com).
  - Configure a URL de callback da Composio no OAuth do app:
    `https://backend.composio.dev/api/v3/toolkits/auth/callback`.
  - Solicite o **App Review** da Meta para os escopos necessários.
  - Cadastre o Client ID e o Client Secret do seu Meta App como **Custom Auth Config** na Composio.

## Conectar contas programaticamente

Quando a sua aplicação conecta contas de terceiros em escala, use o pacote base
`github.com/promovaweb/go-sdk/connectors/composio` (`client.ConnectedAccounts.Create`
ou `client.ConnectedAccounts.CreateLink`) para gerar o link de conexão OAuth e
depois passe o `connected_account_id` resultante para `instagram.NewClient`.
