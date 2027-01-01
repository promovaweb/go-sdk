# Limites e cotas do Google Sheets

Ao integrar com o Google Planilhas pelo Composio, considere os limites da API do Google e do toolkit:

## Cotas de requisições (HTTP 429)

- A Google Sheets API impõe cotas por minuto (por projeto e por usuário) e cotas diárias.
- Ao usar o **aplicativo OAuth gerenciado pela Composio**, a cota do projeto é compartilhada; erros `429` (`RESOURCE_EXHAUSTED` / `Quota Exhausted`) são mais frequentes sob carga alta.
- Para cargas maiores em produção, configure seu próprio aplicativo OAuth no Google Cloud Console para obter cota dedicada (veja [connect-account.md](connect-account.md)).

## Tokens OAuth

- O Google impõe um limite aproximado de **50 refresh tokens ativos** por conta Google e cliente OAuth. Evite recriar conexões OAuth repetidamente para a mesma conta; reutilize o mesmo `connected_account_id`.

## Dimensões de grade e tabelas

- Planilhas recém-criadas começam por padrão com **1.000 linhas e 26 colunas (A–Z)**. Ao atualizar intervalos além da coluna `Z`, expanda a grade com `AppendDimension` ou habilite `AutoExpandSheet` em `UpdateValues`.
- Ferramentas legadas/obsoletas de tabela (`ListTables`) escaneiam apenas as 1.000 linhas iniciais. Prefira `GetValues`, `BatchGet`, `QueryTable` e `UpsertRows`.
- `QueryTable` funciona somente em arquivos nativos do Google Sheets (`application/vnd.google-apps.spreadsheet`), não em arquivos `.xlsx` enviados ao Drive sem conversão.

## Ações destrutivas sem desfazimento via API

As operações abaixo não possuem desfazer via API (embora o histórico de versões do Google Drive possa permitir restauração manual):

- `DeleteSheet` (`GOOGLESHEETS_DELETE_SHEET`)
- `DeleteDimension` (`GOOGLESHEETS_DELETE_DIMENSION`)
- `DeleteChart` (`GOOGLESHEETS_DELETE_CHART`)
- `ClearValues` (`GOOGLESHEETS_CLEAR_VALUES`)
- `BatchClearValues` (`GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR`)
- `BatchClearValuesByDataFilter` (`GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER`)
- Sobrescritas diretas via `UpdateValues` / `UpdateRange`

Nenhuma escrita ou exclusão é repetida automaticamente pelo pacote.
