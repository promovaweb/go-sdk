# Conectar a conta Google Sheets no Composio

O toolkit `googlesheets` usa autenticação **OAuth 2.0** (`OAUTH2` e `S2S_OAUTH2`) e conta com **aplicativo gerenciado pela Composio**.

## Opção 1: aplicativo gerenciado pela Composio

1. No painel da Composio, crie ou selecione um **Auth Config** para o toolkit `googlesheets`.
2. Inicie o fluxo de conexão OAuth para o usuário desejado (pelo painel ou por `base.ConnectedAccounts` no `composio-sdk-go`).
3. Após o usuário autorizar o acesso no Google, copie o `connected_account_id` (`ca_...`) e configure `COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID` ou `sheets.WithConnectedAccountID("ca_...")`.

## Opção 2: aplicativo OAuth próprio no Google Cloud

Recomendado para produção com volume alto, pois oferece cota dedicada no Google Cloud:

1. No Google Cloud Console, ative a **Google Sheets API** (e a **Google Drive API** para buscar, mover ou exportar planilhas).
2. Configure a tela de consentimento OAuth e crie credenciais de cliente OAuth 2.0 (Aplicativo da Web).
3. Cadastre o URI de redirecionamento autorizado da Composio:
   `https://backend.composio.dev/api/v1/auth-apps/add`
4. Informe o **Client ID** e o **Client Secret** no Auth Config do `googlesheets` na Composio.

## Escopos de permissão

| Uso | Escopos |
| --- | --- |
| Padrão da Composio | `https://www.googleapis.com/auth/spreadsheets`, `https://www.googleapis.com/auth/drive` e `userinfo.email` |
| Apenas leitura por ID | `https://www.googleapis.com/auth/spreadsheets.readonly` |
| Edição de planilhas | `https://www.googleapis.com/auth/spreadsheets` |
| Busca, movimentação e exportação via Drive | `https://www.googleapis.com/auth/drive` |

## Gatilhos disponíveis

O toolkit expõe 16 gatilhos do tipo `poll` na Composio (como `GOOGLESHEETS_NEW_ROWS_TRIGGER`, `GOOGLESHEETS_SPREADSHEET_ROW_CHANGED_TRIGGER` e `GOOGLESHEETS_AGGREGATE_METRIC_CHANGED_TRIGGER`), gerenciados pelo serviço `base.Triggers` do `composio-sdk-go`.
