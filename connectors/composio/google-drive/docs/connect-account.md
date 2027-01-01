# Conectar conta do Google Drive no Composio

O toolkit `GOOGLEDRIVE` na Composio aceita autenticação `OAUTH2` e `S2S_OAUTH2`, com aplicativo OAuth gerenciado pela própria Composio.

## Aplicativo gerenciado pelo Composio (mais rápido)

1. Acesse o painel da [Composio](https://app.composio.dev) e abra o toolkit **Google Drive**.
2. Crie um Auth Config usando o aplicativo gerenciado pela Composio.
3. Conecte a conta Google desejada e anote o `connected_account_id` (`ca_...`).
4. Defina `COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID` ou passe `drive.WithConnectedAccountID("ca_...")`.

## Aplicativo OAuth próprio (Google Cloud Console)

1. Ative a **Google Drive API** no projeto do Google Cloud Console.
2. Crie credenciais OAuth 2.0 com a URL de redirecionamento:
   `https://backend.composio.dev/api/v1/auth-apps/add`
3. Cadastre o Client ID e o Client Secret no Auth Config da Composio.

> **Atenção:** aplicativos Google em modo **Testing** têm tokens de atualização que expiram em cerca de 7 dias. Para produção, publique o aplicativo na tela de consentimento OAuth.

## Escopos de permissão

- **Padrão do Composio:** `https://www.googleapis.com/auth/drive` (acesso completo ao Drive) e `userinfo.email`.
- **Escopos reduzidos** (quando você quer limitar o acesso):
  - `drive.metadata.readonly` — somente leitura de metadados, sem download de conteúdo.
  - `drive.file` — acesso apenas aos arquivos criados pelo aplicativo ou abertos pelo usuário com ele.
