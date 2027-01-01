# Conectar conta Google Docs no Composio

Fonte oficial do toolkit: <https://docs.composio.dev/toolkits/googledocs> (versão `20261214_00`).

## Métodos de autenticação

O toolkit `GOOGLEDOCS` aceita `OAUTH2` e `S2S_OAUTH2` e conta com **aplicativo gerenciado pelo Composio**.

- **Aplicativo gerenciado (mais rápido para começar):** conecte sua conta Google diretamente no painel da Composio e copie o `connected_account_id` (`ca_...`) para `COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID`.
- **OAuth próprio (recomendado em produção):**
  1. Ative a **Google Docs API** e a **Google Drive API** (necessária para buscar, copiar e exportar documentos) no Google Cloud Console.
  2. Configure a URL de redirecionamento `https://backend.composio.dev/api/v1/auth-apps/add`.
  3. Cadastre o Client ID e o Client Secret no Auth Config da Composio.

## Permissões (escopos)

- **Padrão do Composio:** `https://www.googleapis.com/auth/documents`, `https://www.googleapis.com/auth/drive` e `userinfo.email`.
- **Leitura por ID apenas:** `https://www.googleapis.com/auth/documents.readonly`.
- **Edição e exportação:** edição exige `documents`; busca, cópia e exportação em PDF utilizam escopo de Drive.

## Gatilhos disponíveis no toolkit

O toolkit oferece 10 gatilhos do tipo `poll` na Composio (configurados via painel ou `composio-sdk-go`):

- **Ciclo de vida:** `GOOGLEDOCS_DOCUMENT_CREATED_TRIGGER`, `GOOGLEDOCS_PAGE_ADDED_TRIGGER`, `GOOGLEDOCS_DOCUMENT_UPDATED_TRIGGER`, `GOOGLEDOCS_DOCUMENT_DELETED_TRIGGER`, `GOOGLEDOCS_FOLDER_CREATED_TRIGGER`.
- **Conteúdo e estrutura:** `GOOGLEDOCS_DOCUMENT_SEARCH_UPDATE_TRIGGER`, `GOOGLEDOCS_KEYWORD_DETECTED_TRIGGER`, `GOOGLEDOCS_DOCUMENT_PLACEHOLDER_FILLED_TRIGGER`, `GOOGLEDOCS_DOCUMENT_STRUCTURE_CHANGED_TRIGGER`, `GOOGLEDOCS_DOCUMENT_WORD_COUNT_THRESHOLD_TRIGGER`.
