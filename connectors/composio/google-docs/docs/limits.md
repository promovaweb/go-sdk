# Limites do Google Docs

Resumo operacional baseado na documentação do toolkit `GOOGLEDOCS` (versão `20261214_00`).

## Cotas e aplicativo gerenciado

- O Google impõe cotas por minuto e diárias (`Quota Exhausted` / `rate limit exhausted`).
- No aplicativo OAuth gerenciado pelo Composio, a cota é compartilhada entre usuários; para produção com volume previsível, configure OAuth próprio no Google Cloud Console.
- Contas Google possuem limite aproximado de **50 refresh tokens** ativos por combinação usuário/app.

## Envio e exportação de arquivos

- `UploadDriveFile` (`GOOGLEDOCS_UPLOAD_DRIVE_FILE`) aceita arquivos de até **5 MiB**.
- `ExportDocumentPDF` (`GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF`) depende do escopo da Google Drive API e respeita o limite de **10 MiB** do Google Drive (`MaxPDFExportBytes` em `ExportPDFTo`).
- `InsertInlineImage`, `InsertImageInTableCell` e `ReplaceImage` recebem imagens por URI pública acessível pelo Google.

## Substituição de conteúdo em Markdown

- **`UpdateDocumentMarkdown`** (`GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN`): **substitui todo o conteúdo do corpo da aba** alvo (ou da primeira aba quando `tab_id` é omitido) pelo Markdown renderizado.
- **`UpdateDocumentSectionMarkdown`** (`GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN`): substitui ou insere Markdown na seção definida por `start_index` e `end_index`, podendo sobrescrever ou manter conteúdo adjacente.

## Ações irreversíveis e sem retry

Nenhuma ação de escrita ou exclusão é repetida automaticamente pelo pacote. As ações abaixo removem conteúdo ou estrutura sem desfazer direto pela API:

- `DeleteTab` (`GOOGLEDOCS_DELETE_TAB`) — remoção definitiva da aba (não pode ser recuperada).
- `DeleteContentRange` (`GOOGLEDOCS_DELETE_CONTENT_RANGE`)
- `DeleteHeader` (`GOOGLEDOCS_DELETE_HEADER`)
- `DeleteFooter` (`GOOGLEDOCS_DELETE_FOOTER`)
- `DeleteNamedRange` (`GOOGLEDOCS_DELETE_NAMED_RANGE`)
- `DeleteTableRow` (`GOOGLEDOCS_DELETE_TABLE_ROW`)
- `DeleteTableColumn` (`GOOGLEDOCS_DELETE_TABLE_COLUMN`)

## Privacidade e dados sensíveis

Respostas de leitura podem conter contratos, propostas, notas internas, metadados do Drive e e-mails em permissões de compartilhamento. O pacote evita incluir conteúdo de documentos, valores de substituição, e-mails e tokens nas mensagens de erro.
