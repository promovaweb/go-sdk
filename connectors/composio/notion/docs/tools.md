# Lista de ferramentas do toolkit Notion (62 ações)

Referência das 62 ferramentas do toolkit Notion na Composio cobertas pelo pacote `notion`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/notion>
- **Versão fixada padrão (`DefaultVersion`)**: `20261211_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `AddMultiplePageContent` | `NOTION_ADD_MULTIPLE_PAGE_CONTENT` | Conteúdo | Escrita, sem retry |
| `AddPageContent` | `NOTION_ADD_PAGE_CONTENT` | Conteúdo | `Deprecated`, prefira `AddMultiplePageContent`; Escrita, sem retry |
| `AppendBlockChildren` | `NOTION_APPEND_BLOCK_CHILDREN` | Blocos | Escrita, sem retry |
| `AppendCodeBlocks` | `NOTION_APPEND_CODE_BLOCKS` | Blocos | Escrita, sem retry |
| `AppendLayoutBlocks` | `NOTION_APPEND_LAYOUT_BLOCKS` | Blocos | Escrita, sem retry |
| `AppendMediaBlocks` | `NOTION_APPEND_MEDIA_BLOCKS` | Blocos | Escrita, sem retry |
| `AppendTableBlocks` | `NOTION_APPEND_TABLE_BLOCKS` | Blocos | Escrita, sem retry |
| `AppendTaskBlocks` | `NOTION_APPEND_TASK_BLOCKS` | Blocos | Escrita, sem retry |
| `AppendTextBlocks` | `NOTION_APPEND_TEXT_BLOCKS` | Blocos | Escrita, sem retry |
| `ArchivePage` | `NOTION_ARCHIVE_NOTION_PAGE` | Páginas | Escrita, sem retry |
| `CompleteFileUpload` | `NOTION_COMPLETE_FILE_UPLOAD` | Arquivos | Escrita, sem retry |
| `CreateComment` | `NOTION_CREATE_COMMENT` | Comentários | Escrita, sem retry |
| `CreateDatabase` | `NOTION_CREATE_DATABASE` | Bases de dados | Escrita, sem retry |
| `CreateFileUpload` | `NOTION_CREATE_FILE_UPLOAD` | Arquivos | Escrita, sem retry |
| `CreatePage` | `NOTION_CREATE_NOTION_PAGE` | Páginas | Escrita, sem retry |
| `CreateView` | `NOTION_CREATE_VIEW` | Visualizações | Escrita, sem retry |
| `CreateViewQuery` | `NOTION_CREATE_VIEW_QUERY` | Visualizações | Escrita, sem retry |
| `DeleteBlock` | `NOTION_DELETE_BLOCK` | Blocos | Exclusão, sem retry |
| `DeleteView` | `NOTION_DELETE_VIEW` | Visualizações | Exclusão definitiva, sem retry |
| `DeleteViewQuery` | `NOTION_DELETE_VIEW_QUERY` | Visualizações | Exclusão definitiva, sem retry |
| `DuplicatePage` | `NOTION_DUPLICATE_PAGE` | Páginas | Escrita, sem retry |
| `FetchAllBlockContents` | `NOTION_FETCH_ALL_BLOCK_CONTENTS` | Blocos | Leitura |
| `FetchBlockContents` | `NOTION_FETCH_BLOCK_CONTENTS` | Blocos | Leitura |
| `FetchBlockMetadata` | `NOTION_FETCH_BLOCK_METADATA` | Blocos | Leitura |
| `FetchComments` | `NOTION_FETCH_COMMENTS` | Comentários | Leitura |
| `FetchData` | `NOTION_FETCH_DATA` | Busca | Leitura |
| `FetchDatabase` | `NOTION_FETCH_DATABASE` | Bases de dados | Leitura |
| `FetchRow` | `NOTION_FETCH_ROW` | Bases de dados | Leitura |
| `GetAboutMe` | `NOTION_GET_ABOUT_ME` | Usuários | `Deprecated`, prefira `GetAboutUser`; Leitura |
| `GetAboutUser` | `NOTION_GET_ABOUT_USER` | Usuários | Leitura |
| `GetPageMarkdown` | `NOTION_GET_PAGE_MARKDOWN` | Páginas | Leitura |
| `GetPageProperty` | `NOTION_GET_PAGE_PROPERTY_ACTION` | Páginas | Leitura |
| `GetPlugin` | `NOTION_GET_PLUGIN` | Plugins | Leitura |
| `GetViewQueryResults` | `NOTION_GET_VIEW_QUERY_RESULTS` | Visualizações | Leitura |
| `InsertRow` | `NOTION_INSERT_ROW_DATABASE` | Bases de dados | Escrita, sem retry |
| `InsertRowFromNL` | `NOTION_INSERT_ROW_FROM_NL` | Bases de dados | Escrita, sem retry |
| `ListDataSourceTemplates` | `NOTION_LIST_DATA_SOURCE_TEMPLATES` | Fontes de dados | Leitura |
| `ListFileUploads` | `NOTION_LIST_FILE_UPLOADS` | Arquivos | Leitura |
| `ListPlugins` | `NOTION_LIST_PLUGINS` | Plugins | Leitura |
| `ListUsers` | `NOTION_LIST_USERS` | Usuários | Leitura |
| `ListViews` | `NOTION_LIST_VIEWS` | Visualizações | Leitura |
| `MovePage` | `NOTION_MOVE_PAGE` | Páginas | Escrita, sem retry |
| `QueryDataSource` | `NOTION_QUERY_DATA_SOURCE` | Fontes de dados | Leitura |
| `QueryDatabase` | `NOTION_QUERY_DATABASE` | Bases de dados | Leitura |
| `QueryDatabaseWithFilter` | `NOTION_QUERY_DATABASE_WITH_FILTER` | Bases de dados | Leitura |
| `ReplacePageContent` | `NOTION_REPLACE_PAGE_CONTENT` | Conteúdo | Escrita, sem retry |
| `RetrieveComment` | `NOTION_RETRIEVE_COMMENT` | Comentários | Leitura |
| `RetrieveDatabaseProperty` | `NOTION_RETRIEVE_DATABASE_PROPERTY` | Bases de dados | Leitura |
| `RetrieveFileUpload` | `NOTION_RETRIEVE_FILE_UPLOAD` | Arquivos | Leitura |
| `RetrievePage` | `NOTION_RETRIEVE_PAGE` | Páginas | Leitura |
| `RetrieveView` | `NOTION_RETRIEVE_VIEW` | Visualizações | Leitura |
| `SearchPages` | `NOTION_SEARCH_NOTION_PAGE` | Busca | Leitura |
| `SendFileUpload` | `NOTION_SEND_FILE_UPLOAD` | Arquivos | Escrita, sem retry |
| `UpdateBlock` | `NOTION_UPDATE_BLOCK` | Blocos | Escrita, sem retry |
| `UpdateComment` | `NOTION_UPDATE_COMMENT` | Comentários | Escrita, sem retry |
| `UpdateDatabaseSchema` | `NOTION_UPDATE_SCHEMA_DATABASE` | Bases de dados | Escrita, sem retry |
| `UpdatePage` | `NOTION_UPDATE_PAGE` | Páginas | Escrita, sem retry |
| `UpdatePageMarkdown` | `NOTION_UPDATE_PAGE_MARKDOWN` | Páginas | Escrita, sem retry |
| `UpdateRow` | `NOTION_UPDATE_ROW_DATABASE` | Bases de dados | Escrita, sem retry |
| `UpdateView` | `NOTION_UPDATE_VIEW` | Visualizações | Escrita, sem retry |
| `UpsertRows` | `NOTION_UPSERT_ROW_DATABASE` | Bases de dados | Escrita, sem retry |
| `WhoAmI` | `NOTION_WHO_AM_I` | Usuários | Leitura |
