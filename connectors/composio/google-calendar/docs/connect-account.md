# Conectar a conta Google Agenda no Composio

O toolkit `GOOGLECALENDAR` na Composio aceita `OAUTH2` e `S2S_OAUTH2`, e possui **aplicativo OAuth gerenciado pela Composio**.

## Opção 1: aplicativo gerenciado pela Composio (mais rápido)

1. Acesse o painel da Composio e abra o toolkit **Google Calendar** (`googlecalendar`).
2. Crie um Auth Config usando o aplicativo gerenciado pela Composio.
3. Conecte a conta Google desejada e anote o `connected_account_id` (`ca_...`).
4. Exporte o ID em `COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID` ou passe em `calendar.WithConnectedAccountID("ca_...")`.

## Opção 2: OAuth próprio no Google Cloud Console

Use esta opção quando precisar da sua própria tela de consentimento ou de escopos personalizados:

1. No Google Cloud Console, ative a **Google Calendar API** (e a **Admin SDK API** se for usar `ListBuildings` ou `ListCalendarResources` em Google Workspace).
2. Crie credenciais OAuth 2.0 (Web application) com o URI de redirecionamento:
   `https://backend.composio.dev/api/v1/auth-apps/add`
3. Cadastre o Client ID e o Client Secret no Auth Config do Google Calendar na Composio.
4. Atenção: enquanto o aplicativo OAuth estiver no modo **Testing** no Google Cloud, os tokens de atualização expiram em cerca de **7 dias**. Publique o aplicativo ou restrinja ao domínio interno do Google Workspace para uso contínuo.

## Escopos recomendados

- **Padrão da Composio (leitura e escrita):**
  - `https://www.googleapis.com/auth/calendar`
  - `https://www.googleapis.com/auth/calendar.events`
- **Somente leitura:**
  - `https://www.googleapis.com/auth/calendar.events.readonly`
- **Salas e prédios do Google Workspace:** exigem permissões de Admin SDK Directory.
