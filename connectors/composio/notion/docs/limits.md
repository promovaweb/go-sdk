# Limites do Notion

Limites documentados no toolkit `NOTION` da Composio (versão `20261211_00`):

## Limites de conteúdo e blocos

- **Texto por bloco (UTF-16)**: limite rígido de **2.000 caracteres** por campo `text.content`, contado em unidades UTF-16 (emojis e caracteres fora do plano BMP podem contar como 2 unidades). O atalho `AppendContent` e o campo `Content` de `CreateDatabaseItem` dividem textos maiores automaticamente em blocos de até `MaxBlockTextUnits` (`2000`) unidades UTF-16 sem perder nem cortar nenhum caractere. **Atenção:** um parágrafo longo vira mais de um bloco no Notion.
- **Propriedades `title` e `rich_text`**: limite de 2.000 unidades UTF-16 em `NOTION_INSERT_ROW_DATABASE`; `CreateDatabaseItem` recusa valores acima desse limite antes do envio com `ErrTextTooLong`.
- **Blocos por chamada**: máximo de **100 blocos** por requisição de inserção/anexo. O atalho `AppendContent` envia automaticamente em lotes de até 100 blocos e encadeia `After` pelo último bloco criado.
- **Truncamento em ferramentas diretas**: `AddMultiplePageContent` (`NOTION_ADD_MULTIPLE_PAGE_CONTENT`) e `InsertRow` (`NOTION_INSERT_ROW_DATABASE`) podem truncar segmentos de texto longos; prefira os atalhos `AppendContent` e `CreateDatabaseItem`. Em `GetPageMarkdown` (`NOTION_GET_PAGE_MARKDOWN`), páginas muito grandes podem vir truncadas na resposta.
- **Markdown em `CreateMarkdownPage`**: a documentação da Composio para `NOTION_CREATE_NOTION_PAGE` não informa um limite numérico de tamanho para o campo `markdown`.

## Ações destrutivas, sobrescrita e exclusão definitiva

- **Sobrescrita não atômica (`ReplacePageContent`)**: **ATENÇÃO** — `NOTION_REPLACE_PAGE_CONTENT` arquiva o conteúdo atual e grava novos blocos em etapas; o fluxo **não é atômico** e uma falha no meio pode deixar a página alterada pela metade. Use `CreateBackup` ou `DryRun` em páginas importantes.
- **Substituição completa (`UpdatePageMarkdown`)**: **ATENÇÃO** — com `Type: "replace_content"`, `NOTION_UPDATE_PAGE_MARKDOWN` substitui todo o conteúdo da página. Confira o `PageID` antes de chamar.
- **Lixeira (reversível)**: `ArchivePage` (`NOTION_ARCHIVE_NOTION_PAGE`) e `DeleteBlock` (`NOTION_DELETE_BLOCK`) movem páginas ou blocos para a lixeira. Páginas de nível raiz do workspace não podem ser arquivadas por `ArchivePage`.
- **Exclusão definitiva (irreversível)**: `DeleteView` (`NOTION_DELETE_VIEW`) e `DeleteViewQuery` (`NOTION_DELETE_VIEW_QUERY`) removem visualizações e consultas em cache sem desfazer.
- **Alterações estruturais**: `UpdateDatabaseSchema` (`NOTION_UPDATE_SCHEMA_DATABASE`) altera colunas e tipos da base de dados e nunca faz retry automático.

## Busca, paginação e rate limits

- **Indexação de busca**: `SearchPages` (`NOTION_SEARCH_NOTION_PAGE`) pode apresentar atraso na indexação de páginas e bases recém-criadas.
- **Paginação**: `page_size` aceita de `1` a `100` itens por página.
- **Rate limits**: a página do toolkit na Composio não especifica números fixos de rate limit da API do Notion; em respostas HTTP `429`, o cliente retorna `*ProviderError` com `Status: 429`.

## Arquivos e dados pessoais

- **Envio de arquivos**: fluxo em três etapas (`CreateFileUpload` → `SendFileUpload` → `CompleteFileUpload`) e incorporação com `AppendMediaBlocks`.
- **Download**: não há ferramenta dedicada para baixar anexos arbitrários (apenas `GetPlugin` gera URL temporária de plugin; páginas podem ser lidas em Markdown com `GetPageMarkdown`).
- **Dados sensíveis**: respostas de usuários e comentários podem conter nomes, avatares e e-mails; o SDK nunca inclui conteúdo de páginas, propriedades, nomes, e-mails ou tokens nas mensagens de erro.
