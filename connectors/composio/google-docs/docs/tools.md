# Lista de ferramentas do toolkit Google Docs (48 ações)

Referência das 48 ferramentas do toolkit Google Docs na Composio cobertas pelo pacote `docs`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/googledocs>
- **Versão fixada padrão (`DefaultVersion`)**: `20261214_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `CopyDocument` | `GOOGLEDOCS_COPY_DOCUMENT` | Documentos | Escrita, sem retry |
| `CreateAndPopulateTable` | `GOOGLEDOCS_CREATE_AND_POPULATE_TABLE` | Tabelas | Escrita, sem retry |
| `CreateBlankDocument` | `GOOGLEDOCS_CREATE_DOCUMENT2` | Documentos | `Deprecated`, prefira `CreateDocument`; Escrita, sem retry |
| `CreateDocument` | `GOOGLEDOCS_CREATE_DOCUMENT` | Documentos | Escrita, sem retry |
| `CreateDocumentMarkdown` | `GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN` | Markdown | Escrita, sem retry |
| `CreateDriveFile` | `GOOGLEDOCS_CREATE_DRIVE_FILE` | Drive | Escrita, sem retry |
| `CreateFooter` | `GOOGLEDOCS_CREATE_FOOTER` | Cabeçalhos e rodapés | Escrita, sem retry |
| `CreateFootnote` | `GOOGLEDOCS_CREATE_FOOTNOTE` | Cabeçalhos e rodapés | Escrita, sem retry |
| `CreateHeader` | `GOOGLEDOCS_CREATE_HEADER` | Cabeçalhos e rodapés | Escrita, sem retry |
| `CreateNamedRange` | `GOOGLEDOCS_CREATE_NAMED_RANGE` | Conteúdo | Escrita, sem retry |
| `CreateParagraphBullets` | `GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS` | Conteúdo | Escrita, sem retry |
| `CreateTab` | `GOOGLEDOCS_CREATE_TAB` | Abas | Escrita, sem retry |
| `DeleteContentRange` | `GOOGLEDOCS_DELETE_CONTENT_RANGE` | Conteúdo | Exclusão definitiva, sem retry |
| `DeleteFooter` | `GOOGLEDOCS_DELETE_FOOTER` | Cabeçalhos e rodapés | Exclusão definitiva, sem retry |
| `DeleteHeader` | `GOOGLEDOCS_DELETE_HEADER` | Cabeçalhos e rodapés | Exclusão definitiva, sem retry |
| `DeleteNamedRange` | `GOOGLEDOCS_DELETE_NAMED_RANGE` | Conteúdo | Exclusão definitiva, sem retry |
| `DeleteParagraphBullets` | `GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS` | Conteúdo | Escrita, sem retry |
| `DeleteTab` | `GOOGLEDOCS_DELETE_TAB` | Abas | Exclusão definitiva, sem retry |
| `DeleteTableColumn` | `GOOGLEDOCS_DELETE_TABLE_COLUMN` | Tabelas | Exclusão definitiva, sem retry |
| `DeleteTableRow` | `GOOGLEDOCS_DELETE_TABLE_ROW` | Tabelas | Exclusão definitiva, sem retry |
| `ExportDocumentPDF` | `GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF` | Documentos | Leitura |
| `GetDocument` | `GOOGLEDOCS_GET_DOCUMENT_BY_ID` | Documentos | Leitura |
| `GetDocumentEndIndex` | `GOOGLEDOCS_GET_DOCUMENT_END_INDEX` | Documentos | Leitura |
| `GetDocumentPlaintext` | `GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT` | Documentos | Leitura |
| `GetDriveFileMetadata` | `GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA` | Drive | Leitura |
| `GetSpreadsheetValues` | `GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES` | Planilhas | Leitura |
| `InsertImageInTableCell` | `GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL` | Imagens | Escrita, sem retry |
| `InsertInlineImage` | `GOOGLEDOCS_INSERT_INLINE_IMAGE` | Imagens | Escrita, sem retry |
| `InsertPageBreak` | `GOOGLEDOCS_INSERT_PAGE_BREAK` | Conteúdo | Escrita, sem retry |
| `InsertTable` | `GOOGLEDOCS_INSERT_TABLE_ACTION` | Tabelas | Escrita, sem retry |
| `InsertTableColumn` | `GOOGLEDOCS_INSERT_TABLE_COLUMN` | Tabelas | Escrita, sem retry |
| `InsertTableRow` | `GOOGLEDOCS_INSERT_TABLE_ROW` | Tabelas | Escrita, sem retry |
| `InsertText` | `GOOGLEDOCS_INSERT_TEXT_ACTION` | Conteúdo | Escrita, sem retry |
| `InsertTextInTableCell` | `GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL` | Tabelas | Escrita, sem retry |
| `ListDrivePermissions` | `GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS` | Drive | Leitura |
| `ListSpreadsheetCharts` | `GOOGLEDOCS_LIST_SPREADSHEET_CHARTS` | Planilhas | Leitura |
| `ReplaceAllText` | `GOOGLEDOCS_REPLACE_ALL_TEXT` | Conteúdo | Escrita, sem retry |
| `ReplaceImage` | `GOOGLEDOCS_REPLACE_IMAGE` | Imagens | Escrita, sem retry |
| `SearchDocuments` | `GOOGLEDOCS_SEARCH_DOCUMENTS` | Documentos | Leitura |
| `UnmergeTableCells` | `GOOGLEDOCS_UNMERGE_TABLE_CELLS` | Tabelas | Escrita, sem retry |
| `UpdateDocument` | `GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT` | Documentos | Escrita, sem retry |
| `UpdateDocumentBatch` | `GOOGLEDOCS_UPDATE_DOCUMENT_BATCH` | Documentos | `Deprecated`, prefira `UpdateDocument`; Escrita, sem retry |
| `UpdateDocumentMarkdown` | `GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN` | Markdown | **Substitui todo o conteúdo da aba**; escrita, sem retry |
| `UpdateDocumentSectionMarkdown` | `GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN` | Markdown | **Substitui ou altera seção do documento**; escrita, sem retry |
| `UpdateDocumentStyle` | `GOOGLEDOCS_UPDATE_DOCUMENT_STYLE` | Documentos | Escrita, sem retry |
| `UpdateTabProperties` | `GOOGLEDOCS_UPDATE_TAB_PROPERTIES` | Abas | Escrita, sem retry |
| `UpdateTableRowStyle` | `GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE` | Tabelas | Escrita, sem retry |
| `UploadDriveFile` | `GOOGLEDOCS_UPLOAD_DRIVE_FILE` | Drive | Escrita, sem retry |
