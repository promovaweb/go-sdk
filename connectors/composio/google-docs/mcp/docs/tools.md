# Ferramentas MCP do Google Docs pelo Composio

Referência completa das ferramentas MCP para pesquisar, ler, editar e gerenciar documentos no Google Docs via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista as contas Google Docs cadastradas para o usuário autenticado, sem segredos. |
| `documents` | Não | Sim | habilitado por padrão | Busca documentos, lê estrutura, abas, texto simples e índice final com conferência de ID. |
| `drive` | Não | Sim | habilitado por padrão | Consulta metadados e permissões de compartilhamento de documentos no Google Drive. |
| `sheets` | Não | Sim | habilitado por padrão | Lê valores e gráficos de planilhas Google Sheets vinculadas a documentos. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita sob confirmação humana: criar e copiar documentos, acrescentar/inserir/substituir texto e criar abas. |
| `delete` | Sim | Não | `docsmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")` | Grupo isolado para exclusões em documentos (trecho, aba, cabeçalho e rodapé), exibindo o conteúdo e abas filhas que serão perdidos. |
| `overwrite` | Sim | Não | `docsmcp.WithOverwrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("overwrite")` | Grupo isolado para substituir todo o corpo de um documento ou aba com Markdown, mostrando antes e depois completos. |

## Sumário

### `accounts` (perfil padrão)

- [`gdocs_list_accounts`](#gdocs_list_accounts): Lista as contas Google Docs cadastradas para o usuário autenticado, sem expor chaves ou tokens.

### `documents` (perfil padrão)

- [`gdocs_get_document`](#gdocs_get_document): Lê a estrutura, título, abas, cabeçalhos, rodapés e trechos de um documento Google Docs com conferência de ID.
- [`gdocs_get_end_index`](#gdocs_get_end_index): Retorna o índice final UTF-16 do documento ou aba para inserções seguras.
- [`gdocs_read_text`](#gdocs_read_text): Lê o texto simples completo de um documento Google Docs com mascaramento de segredos e marcação Untrusted.
- [`gdocs_search_documents`](#gdocs_search_documents): Busca documentos do Google Docs no Drive com filtros de data, compartilhamento e paginação.

### `drive` (perfil padrão)

- [`gdocs_get_file_metadata`](#gdocs_get_file_metadata): Consulta metadados do arquivo no Google Drive (nome, donos, compartilhamento e datas) com conferência de ID.
- [`gdocs_list_permissions`](#gdocs_list_permissions): Lista quem tem acesso a um documento no Google Drive (usuários, grupos, domínios ou link público).

### `sheets` (perfil padrão)

- [`gdocs_get_spreadsheet_values`](#gdocs_get_spreadsheet_values): Lê células de uma planilha Google Sheets vinculada em um intervalo A1.
- [`gdocs_list_spreadsheet_charts`](#gdocs_list_spreadsheet_charts): Lista gráficos de uma planilha Google Sheets vinculada.

### `write`

- [`gdocs_append_text`](#gdocs_append_text): Acrescenta texto ao final de um documento Google Docs sob confirmação humana.
- [`gdocs_copy_document`](#gdocs_copy_document): Cria uma cópia de um documento Google Docs existente sob confirmação humana.
- [`gdocs_create_document`](#gdocs_create_document): Cria um novo documento no Google Docs (em branco, texto simples ou Markdown) sob confirmação humana.
- [`gdocs_create_tab`](#gdocs_create_tab): Cria uma nova aba em um documento Google Docs sob confirmação humana.
- [`gdocs_insert_text`](#gdocs_insert_text): Insere texto em um índice UTF-16 específico do documento sob confirmação humana.
- [`gdocs_replace_all_text`](#gdocs_replace_all_text): Substitui todas as ocorrências de um texto no documento sob confirmação humana.

### `delete` (isolado)

- [`gdocs_delete_content_range`](#gdocs_delete_content_range): Apaga um trecho de conteúdo entre start_index e end_index (grupo isolado delete) mostrando o trecho exato na prévia.
- [`gdocs_delete_footer`](#gdocs_delete_footer): Remove um rodapé do documento (grupo isolado delete) mostrando o conteúdo perdido na prévia.
- [`gdocs_delete_header`](#gdocs_delete_header): Remove um cabeçalho do documento (grupo isolado delete) mostrando o conteúdo perdido na prévia.
- [`gdocs_delete_tab`](#gdocs_delete_tab): Apaga permanentemente uma aba e suas abas filhas (grupo isolado delete) mostrando o conteúdo perdido na prévia.

### `overwrite` (isolado)

- [`gdocs_update_document_markdown`](#gdocs_update_document_markdown): Substitui TODO o corpo de um documento ou aba por novo Markdown (grupo isolado overwrite) mostrando antes e depois completos.

## Ferramentas

### `gdocs_list_accounts`

Lista as contas Google Docs cadastradas para o usuário autenticado, sem expor chaves ou tokens.

**Exemplo de pedido:** "quais contas do Google Docs estão configuradas?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de apelidos e rótulos de contas disponíveis.

### `gdocs_get_document`

Lê a estrutura, título, abas, cabeçalhos, rodapés e trechos de um documento Google Docs com conferência de ID.

**Exemplo de pedido:** "leia a estrutura e as abas do documento doc_1"

- **Grupo:** `documents`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDocument`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `include_tabs_content` | `boolean` | Não | Inclui o conteúdo completo de todas as abas do documento quando true. (ex.: `true`) |

#### Retorno

Estrutura sanitizada do documento com textos marcados como Untrusted.

### `gdocs_get_end_index`

Retorna o índice final UTF-16 do documento ou aba para inserções seguras.

**Exemplo de pedido:** "qual é o índice final do documento doc_1?"

- **Grupo:** `documents`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDocumentEndIndex`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `segment_id` | `string` | Não | ID opcional do segmento (cabeçalho, rodapé ou nota) alvo da operação. (ex.: `kix.hdr1`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |

#### Retorno

Índice final verificado do documento ou segmento.

### `gdocs_read_text`

Lê o texto simples completo de um documento Google Docs com mascaramento de segredos e marcação Untrusted.

**Exemplo de pedido:** "leia o texto do documento doc_1"

- **Grupo:** `documents`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDocumentPlaintext`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `include_footers` | `boolean` | Não | Inclui texto dos rodapés na leitura quando true. (ex.: `false`) |
| `include_footnotes` | `boolean` | Não | Inclui notas de rodapé na leitura quando true. (ex.: `false`) |
| `include_headers` | `boolean` | Não | Inclui texto dos cabeçalhos na leitura quando true. (ex.: `false`) |
| `include_tables` | `boolean` | Não | Inclui conteúdo de tabelas na leitura quando true. (ex.: `true`) |
| `include_tabs_content` | `boolean` | Não | Inclui o conteúdo completo de todas as abas do documento quando true. (ex.: `true`) |
| `tab_ids` | `array` | Não | Lista opcional de IDs de abas para restringir a substituição. (ex.: `["t.0"]`) |

#### Retorno

Texto extraído do documento marcado como Untrusted.

### `gdocs_search_documents`

Busca documentos do Google Docs no Drive com filtros de data, compartilhamento e paginação.

**Exemplo de pedido:** "busque documentos com Proposta no título"

- **Grupo:** `documents`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.SearchDocuments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `created_after` | `string` | Não | Filtra documentos criados após a data/hora informada (RFC 3339). (ex.: `2027-01-01T00:00:00Z`) |
| `include_shared_drives` | `boolean` | Não | Inclui drives compartilhados na busca quando true. (ex.: `true`) |
| `include_trashed` | `boolean` | Não | Inclui arquivos na lixeira na busca quando true. (ex.: `false`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página. (ex.: `20`) |
| `modified_after` | `string` | Não | Filtra documentos modificados após a data/hora informada (RFC 3339). (ex.: `2027-01-01T00:00:00Z`) |
| `order_by` | `string` | Não | Ordenação dos resultados da busca no Drive. (ex.: `modifiedTime desc`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_2`) |
| `query` | `string` | Não | Termo de busca pelo nome ou conteúdo do documento. (ex.: `Proposta`) |
| `response_detail` | `string` | Não | Nível de detalhe da resposta do documento. (ex.: `summary`) |
| `shared_with_me` | `boolean` | Não | Filtra apenas documentos compartilhados com o usuário quando true. (ex.: `false`) |
| `starred_only` | `boolean` | Não | Filtra apenas documentos marcados com estrela quando true. (ex.: `false`) |

#### Retorno

Lista paginada de documentos com complete fiel e textos marcados como Untrusted.

### `gdocs_get_file_metadata`

Consulta metadados do arquivo no Google Drive (nome, donos, compartilhamento e datas) com conferência de ID.

**Exemplo de pedido:** "quem são os donos e o documento doc_1 está compartilhado?"

- **Grupo:** `drive`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDriveFileMetadata`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `fields` | `string` | Não | Lista opcional de campos do Drive a solicitar. (ex.: `id,name,owners,shared`) |
| `file_id` | `string` | Sim | ID do arquivo no Google Drive / Google Docs. (ex.: `doc_1`) |
| `include_labels` | `string` | Não | Rótulos do Drive a incluir nos metadados. (ex.: `confidential`) |
| `include_permissions_for_view` | `string` | Não | Visualização adicional de permissões (por exemplo, published). (ex.: `published`) |
| `supports_all_drives` | `boolean` | Não | Habilita suporte a drives compartilhados quando true. (ex.: `true`) |

#### Retorno

Metadados do arquivo no Drive com campos textuais marcados como Untrusted.

### `gdocs_list_permissions`

Lista quem tem acesso a um documento no Google Drive (usuários, grupos, domínios ou link público).

**Exemplo de pedido:** "liste as permissões de acesso do documento doc_1"

- **Grupo:** `drive`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListDrivePermissions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `file_id` | `string` | Sim | ID do arquivo no Google Drive / Google Docs. (ex.: `doc_1`) |
| `include_permissions_for_view` | `string` | Não | Visualização adicional de permissões (por exemplo, published). (ex.: `published`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página. (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_2`) |
| `supports_all_drives` | `boolean` | Não | Habilita suporte a drives compartilhados quando true. (ex.: `true`) |
| `use_domain_admin_access` | `boolean` | Não | Usa acesso administrativo de domínio ao consultar permissões quando true. (ex.: `false`) |

#### Retorno

Lista paginada de permissões com complete fiel e textos marcados como Untrusted.

### `gdocs_get_spreadsheet_values`

Lê células de uma planilha Google Sheets vinculada em um intervalo A1.

**Exemplo de pedido:** "leia o intervalo A1:B2 da planilha sheet_1"

- **Grupo:** `sheets`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetSpreadsheetValues`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `date_time_render_option` | `string` | Não | Formato de datas e horários retornados da planilha (por exemplo, FORMATTED_STRING). (ex.: `FORMATTED_STRING`) |
| `major_dimension` | `string` | Não | Dimensão principal das células retornadas (ROWS ou COLUMNS). (ex.: `ROWS`) |
| `range` | `string` | Sim | Intervalo em notação A1 da planilha vinculada. (ex.: `A1:B2`) |
| `spreadsheet_id` | `string` | Sim | ID da planilha Google Sheets vinculada. (ex.: `sheet_1`) |
| `value_render_option` | `string` | Não | Modo de renderização dos valores da planilha (por exemplo, FORMATTED_VALUE). (ex.: `FORMATTED_VALUE`) |

#### Retorno

Valores sanitizados das células marcados como Untrusted.

### `gdocs_list_spreadsheet_charts`

Lista gráficos de uma planilha Google Sheets vinculada.

**Exemplo de pedido:** "quais gráficos existem na planilha sheet_1?"

- **Grupo:** `sheets`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListSpreadsheetCharts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `spreadsheet_id` | `string` | Sim | ID da planilha Google Sheets vinculada. (ex.: `sheet_1`) |

#### Retorno

Lista de gráficos com títulos marcados como Untrusted.

### `gdocs_append_text`

Acrescenta texto ao final de um documento Google Docs sob confirmação humana.

**Exemplo de pedido:** "acrescente uma conclusão ao final do documento doc_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.GetDocumentEndIndex`, `Client.InsertText`

#### Exemplo de prévia de confirmação

```text
Append text to Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Current end index: 128
Tab: (default)
Segment ID: (default)
WARNING: This document is shared with other people; changes will be visible to collaborators.
--- BEGIN Text to append (1 lines, 21 chars) ---
> Conclusao da reuniao.
--- END Text to append ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `segment_id` | `string` | Não | ID opcional do segmento (cabeçalho, rodapé ou nota) alvo da operação. (ex.: `kix.hdr1`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |
| `text` | `string` | Sim | Texto a inserir, acrescentar ou gravar no documento. (ex.: `Novo parágrafo.`) |

#### Retorno

Confirmação do texto acrescentado com document_id, índice e status.

### `gdocs_copy_document`

Cria uma cópia de um documento Google Docs existente sob confirmação humana.

**Exemplo de pedido:** "copie o documento doc_1 com o título Proposta Final"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CopyDocument`

#### Exemplo de prévia de confirmação

```text
Copy Google Document "doc_1" on account "work" ("Work Docs")
Source title: Project Plan
Owners: "Alice <alice@example.com>"
New title: Copia Q1
Include shared drives: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `include_shared_drives` | `boolean` | Não | Inclui drives compartilhados na busca quando true. (ex.: `true`) |
| `title` | `string` | Não | Título do documento, cópia ou nova aba. (ex.: `Proposta 2027`) |

#### Retorno

ID e metadados da cópia criada no Google Docs.

### `gdocs_create_document`

Cria um novo documento no Google Docs (em branco, texto simples ou Markdown) sob confirmação humana.

**Exemplo de pedido:** "crie um documento chamado Pauta Q1 com uma lista em Markdown"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateDocument`, `Client.CreateDocumentMarkdown`

#### Exemplo de prévia de confirmação

```text
Create Google Document on account "work" ("Work Docs")
Title: Pauta Q1
Format: markdown
--- BEGIN Initial content (3 lines, 24 chars) ---
> # Pauta
> 
> - Revisar metas
--- END Initial content ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `is_markdown` | `boolean` | Não | Quando true, interpreta text como Markdown ao criar o documento. (ex.: `true`) |
| `text` | `string` | Não | Texto a inserir, acrescentar ou gravar no documento. (ex.: `Novo parágrafo.`) |
| `title` | `string` | Sim | Título do documento, cópia ou nova aba. (ex.: `Proposta 2027`) |

#### Retorno

ID, título marcado como Untrusted e status do documento criado.

### `gdocs_create_tab`

Cria uma nova aba em um documento Google Docs sob confirmação humana.

**Exemplo de pedido:** "crie uma aba chamada Anexos no documento doc_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateTab`

#### Exemplo de prévia de confirmação

```text
Create tab in Google Document "doc_1" on account "work" ("Work Docs")
Document title: Project Plan
Owners: "Alice <alice@example.com>"
Existing tabs: "Main Tab", "Nested Appendix"
New tab title: Anexos
Tab index: (end)
WARNING: This document is shared with other people; changes will be visible to collaborators.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `index` | `integer` | Não | Posição inicial opcional (base 0) para a nova aba. (ex.: `1`) |
| `title` | `string` | Sim | Título do documento, cópia ou nova aba. (ex.: `Proposta 2027`) |

#### Retorno

Confirmação da criação da aba com document_id e tab_id.

### `gdocs_insert_text`

Insere texto em um índice UTF-16 específico do documento sob confirmação humana.

**Exemplo de pedido:** "insira o texto Aviso no início do documento doc_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.InsertText`

#### Exemplo de prévia de confirmação

```text
Insert text into Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Target: document body
Insertion index: 1 (current end index: 128)
Tab: (default)
Segment ID: (default)
WARNING: This document is shared with other people; changes will be visible to collaborators.
Insertion point context: (start) [INSERT HERE] "Hello world Token: [REDACTED]"
--- BEGIN Text to insert (1 lines, 15 chars) ---
> Resumo inicial.
--- END Text to insert ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `insertion_index` | `integer` | Sim | Índice UTF-16 (>= 1) onde o texto será inserido. (ex.: `1`) |
| `segment_id` | `string` | Não | ID opcional do segmento (cabeçalho, rodapé ou nota) alvo da operação. (ex.: `kix.hdr1`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |
| `text` | `string` | Sim | Texto a inserir, acrescentar ou gravar no documento. (ex.: `Novo parágrafo.`) |

#### Retorno

Confirmação da inserção com document_id e insertion_index.

### `gdocs_replace_all_text`

Substitui todas as ocorrências de um texto no documento sob confirmação humana.

**Exemplo de pedido:** "substitua antigo por novo no documento doc_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.ReplaceAllText`

#### Exemplo de prévia de confirmação

```text
Replace all text in Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Match case: false | Regex: false | Tabs: (all tabs)
Occurrences to change: 1
WARNING: This document is shared with other people; changes will be visible to collaborators.
--- BEGIN Before (find_text) (1 lines, 5 chars) ---
> Hello
--- END Before (find_text) ---
--- BEGIN After (replace_text) (1 lines, 3 chars) ---
> Olá
--- END After (replace_text) ---
--- BEGIN Match examples (2 lines, 60 chars) ---
> [tab "Main Tab" (t.0) / body] [Hello] world
> Token: [REDAC...
--- END Match examples ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `find_text` | `string` | Sim | Texto ou padrão a procurar no documento. (ex.: `antigo`) |
| `match_case` | `boolean` | Não | Diferencia maiúsculas e minúsculas na busca quando true. (ex.: `false`) |
| `replace_text` | `string` | Sim | Texto substituto para todas as ocorrências encontradas. (ex.: `novo`) |
| `search_by_regex` | `boolean` | Não | Interpreta find_text como expressão regular quando true. (ex.: `false`) |
| `tab_ids` | `array` | Não | Lista opcional de IDs de abas para restringir a substituição. (ex.: `["t.0"]`) |

#### Retorno

Confirmação da substituição com contagem de ocorrências alteradas.

### `gdocs_delete_content_range`

Apaga um trecho de conteúdo entre start_index e end_index (grupo isolado delete) mostrando o trecho exato na prévia.

**Exemplo de pedido:** "apague o trecho do índice 1 ao 5 no documento doc_1"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `docsmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteContentRange`

#### Exemplo de prévia de confirmação

```text
DELETE content range (start_index=1, end_index=5) from Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Target: document body
Tab: (default)
Segment ID: (default)
WARNING: This document is shared with other people; changes will be visible to collaborators.
Context before: (start)
--- BEGIN Text to delete (1 lines, 4 chars) ---
> Hell
--- END Text to delete ---
Context after: "o world Token: [REDACTED]"
Non-text items in range: (none)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `end_index` | `integer` | Sim | Índice final exclusivo (UTF-16) do trecho a excluir. (ex.: `5`) |
| `segment_id` | `string` | Não | ID opcional do segmento (cabeçalho, rodapé ou nota) alvo da operação. (ex.: `kix.hdr1`) |
| `start_index` | `integer` | Sim | Índice inicial inclusivo (UTF-16, >= 1) do trecho a excluir. (ex.: `1`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |

#### Retorno

Confirmação da exclusão do intervalo no documento.

### `gdocs_delete_footer`

Remove um rodapé do documento (grupo isolado delete) mostrando o conteúdo perdido na prévia.

**Exemplo de pedido:** "remova o rodapé kix.ftr1 do documento doc_1"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `docsmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteFooter`

#### Exemplo de prévia de confirmação

```text
DELETE footer "kix.ftr1" from Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Tab: (default)
WARNING: This document is shared with other people; changes will be visible to collaborators.
--- BEGIN Footer content to be deleted (1 lines, 16 chars) ---
> Page Footer Text
--- END Footer content to be deleted ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `footer_id` | `string` | Sim | ID do rodapé a excluir do documento. (ex.: `kix.ftr1`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |

#### Retorno

Confirmação da exclusão do rodapé no documento.

### `gdocs_delete_header`

Remove um cabeçalho do documento (grupo isolado delete) mostrando o conteúdo perdido na prévia.

**Exemplo de pedido:** "remova o cabeçalho kix.hdr1 do documento doc_1"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `docsmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteHeader`

#### Exemplo de prévia de confirmação

```text
DELETE header "kix.hdr1" from Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Tab: (default)
WARNING: This document is shared with other people; changes will be visible to collaborators.
--- BEGIN Header content to be deleted (1 lines, 27 chars) ---
> Company Confidential Header
--- END Header content to be deleted ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `header_id` | `string` | Sim | ID do cabeçalho a excluir do documento. (ex.: `kix.hdr1`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |

#### Retorno

Confirmação da exclusão do cabeçalho no documento.

### `gdocs_delete_tab`

Apaga permanentemente uma aba e suas abas filhas (grupo isolado delete) mostrando o conteúdo perdido na prévia.

**Exemplo de pedido:** "exclua a aba t.0 do documento doc_1"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `docsmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteTab`

#### Exemplo de prévia de confirmação

```text
DELETE tab "t.0" ("Main Tab") from Google Document "doc_1" on account "work" ("Work Docs")
Document title: Project Plan
Owners: "Alice <alice@example.com>"
Child tabs also deleted: "Nested Appendix (t.0.1)"
WARNING: This document is shared with other people; changes will be visible to collaborators.
--- BEGIN Tab content to be deleted (2 lines, 29 chars) ---
> Hello world
> Token: [REDACTED]
--- END Tab content to be deleted ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `tab_id` | `string` | Sim | ID da aba alvo dentro do documento. (ex.: `t.0`) |

#### Retorno

Confirmação da exclusão permanente da aba.

### `gdocs_update_document_markdown`

Substitui TODO o corpo de um documento ou aba por novo Markdown (grupo isolado overwrite) mostrando antes e depois completos.

**Exemplo de pedido:** "substitua todo o conteúdo do documento doc_1 pelo novo Markdown"

- **Grupo:** `overwrite` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `docsmcp.WithOverwrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("overwrite")`
- **Métodos do SDK:** `Client.UpdateDocumentMarkdown`

#### Exemplo de prévia de confirmação

```text
OVERWRITE entire Google Document "doc_1" on account "work" ("Work Docs")
Title: Project Plan
Owners: "Alice <alice@example.com>"
Tab: (default)
WARNING: This document is shared with other people; changes will be visible to collaborators.
Potential losses beyond text: no tables or images detected in body; no custom text/paragraph formatting detected; anchored comments: unknown (not returned by Google Docs documents.get; comments anchored to replaced text may be lost or orphaned)
--- BEGIN Before (2 lines, 29 chars) ---
> Hello world
> Token: [REDACTED]
--- END Before ---
--- BEGIN After (new_markdown_text) (3 lines, 35 chars) ---
> # Documento Atualizado
> 
> Novo corpo.
--- END After (new_markdown_text) ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Docs cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `document_id` | `string` | Sim | ID do documento no Google Docs. (ex.: `doc_1`) |
| `new_markdown_text` | `string` | Sim | Conteúdo completo em Markdown que substituirá todo o corpo do documento ou da aba. (ex.: `# Novo Conteúdo  Texto revisado.`) |
| `tab_id` | `string` | Não | ID da aba alvo dentro do documento. (ex.: `t.0`) |

#### Retorno

Confirmação da sobrescrita integral do documento.

