# Arquitetura do pacote

O módulo `github.com/promovaweb/go-sdk/connectors/composio/google-docs` expõe o pacote `docs` na raiz e depende exclusivamente de `github.com/promovaweb/go-sdk/connectors/composio`.

## Camadas

1. **Cliente e configuração (`client.go`, `env.go`, `version.go`)**
   - `Client` envolve um `*composio.Client` e fixa `DefaultVersion` (`"20261214_00"`).
   - Seguro para uso concorrente por múltiplas goroutines.
   - `NewClientFromEnv` monta a conexão Composio e lê `COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID`, `COMPOSIO_GOOGLEDOCS_USER_ID` e `COMPOSIO_GOOGLEDOCS_VERSION`.
2. **Ferramentas tipadas (`tools.go`)**
   - Constantes `Slug*`, structs `*Params` com validação de campos obrigatórios antes do envio HTTP e um método por ferramenta para todas as 48 ações do toolkit `GOOGLEDOCS`.
   - Campos opcionais numéricos e booleanos usam ponteiro para diferenciar valor zero de campo omitido.
   - Listas em lotes ou exclusões recusam fatias vazias (`[]`).
3. **Atalhos de alto nível (`helpers.go`)**
   - `CreateFromMarkdown`, `FillTemplate`, `AppendText`, `ReadText` e `ExportPDF`.
   - Leitura tolerante de respostas (`response_data`, `data`, `document`, `file`, `result`) com preservação do JSON bruto em `Raw` e erro explícito quando falta campo essencial.
4. **Classificação de erros (`errors.go`)**
   - Converte falhas da API do Google Docs em `*ProviderError` (`ErrProviderAPI` e `composio.ErrProviderError`), preservando `*composio.ToolExecutionError` em `Unwrap()` e deixando erros da plataforma Composio intactos.
