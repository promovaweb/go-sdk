# Conectar conta do Google Meet no Composio

O pacote `meet` executa todas as operações pelo [Composio](https://composio.dev). Antes de chamar a API, conecte uma conta Google com acesso ao Google Meet.

## Opção 1: aplicativo gerenciado pelo Composio (mais rápido)

O toolkit `GOOGLEMEET` oferece aplicativo OAuth gerenciado pelo Composio (`OAUTH2` e `S2S_OAUTH2`).

1. Acesse o painel da Composio e adicione a integração **Google Meet** (`GOOGLEMEET`).
2. Crie uma Connected Account autorizando a conta Google desejada.
3. Copie o ID da conta conectada (`ca_...`) e configure `COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID` ou passe `meet.WithConnectedAccountID("ca_...")`.

## Opção 2: aplicativo OAuth próprio no Google Cloud

Para cotas dedicadas ou publicação em produção com a sua própria marca:

1. No Google Cloud Console, ative a **Google Meet REST API** (`meet.googleapis.com`).
2. Configure a tela de consentimento OAuth e cadastre a URI de redirecionamento `https://backend.composio.dev/api/v1/auth-apps/add`.
3. Informe o Client ID e o Client Secret no Auth Config da Composio.

> **Atenção:** aplicativos em modo **Testing** no Google Cloud têm autorizações que expiram em cerca de 7 dias. Publique o app para evitar reconexões semanais.

## Escopos (permissões)

- **Padrão do Composio:** `https://www.googleapis.com/auth/meetings.space.created` e `https://www.googleapis.com/auth/meetings.space.settings`.
- **Somente leitura:** `https://www.googleapis.com/auth/meetings.space.readonly`.
- **Download de gravações e Smart Notes:** o Google Meet devolve apenas metadados e IDs/links do Google Drive e do Google Docs; baixar o arquivo MP4 ou ler o texto da nota exige escopos do Google Drive ou Google Docs na conta correspondente.
