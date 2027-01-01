# Ferramentas MCP do Notion pelo Composio

Referência completa das ferramentas MCP para pesquisar, ler páginas, consultar bases e editar conteúdo no Notion via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista contas Notion cadastradas, identidade da integração conectada e usuários do workspace. |
| `comments` | Não | Sim | habilitado por padrão | Consulta comentários de páginas e blocos com marcação Untrusted. |
| `databases` | Não | Sim | habilitado por padrão | Lê o esquema de bases de dados e consulta linhas com filtro, ordenação e paginação. |
| `pages` | Não | Sim | habilitado por padrão | Lê metadados de páginas, conteúdo completo em Markdown e blocos filhos com verificação de ID. |
| `search` | Não | Sim | habilitado por padrão | Pesquisa páginas e bases de dados do workspace pelo título. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita comum sob confirmação: criar página, anexar texto, substituir Markdown, criar item em base, comentar, duplicar e mover página (sem arquivar nem publicar na web). |
| `archive` | Sim | Não | `notionmcp.WithArchive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("archive")` | Grupo isolado para arquivar ou restaurar páginas e apagar blocos, sempre conferindo ID e título na confirmação. |

## Sumário

### `accounts` (perfil padrão)

- [`notion_get_workspace_user`](#notion_get_workspace_user): Obtém a identidade da integração ou usuário conectado no Notion.
- [`notion_list_accounts`](#notion_list_accounts): Lista os apelidos e rótulos das contas Notion cadastradas para o usuário autenticado.
- [`notion_list_users`](#notion_list_users): Lista os usuários do workspace Notion conectado (IDs, tipos e nomes marcados como Untrusted).

### `comments` (perfil padrão)

- [`notion_list_comments`](#notion_list_comments): Lista os comentários de uma página ou bloco do Notion com texto marcado como Untrusted.

### `databases` (perfil padrão)

- [`notion_get_database`](#notion_get_database): Lê título, descrição e esquema de propriedades de uma base de dados do Notion com verificação de ID.
- [`notion_query_database`](#notion_query_database): Consulta linhas de uma base de dados do Notion com filtro opcional, ordenação e paginação.

### `pages` (perfil padrão)

- [`notion_get_page`](#notion_get_page): Lê metadados e título (Untrusted) de uma página do Notion conferindo o ID devolvido.
- [`notion_get_page_markdown`](#notion_get_page_markdown): Lê o conteúdo completo de uma página do Notion em Markdown (Untrusted) após verificar o ID.
- [`notion_list_block_children`](#notion_list_block_children): Lista os blocos filhos de uma página ou bloco do Notion com paginação e texto marcado como Untrusted.

### `search` (perfil padrão)

- [`notion_search`](#notion_search): Pesquisa páginas e bases de dados do Notion pelo título com paginação.

### `write`

- [`notion_append_content`](#notion_append_content): Adiciona parágrafos de texto ao final de uma página verificada do Notion sob confirmação.
- [`notion_create_comment`](#notion_create_comment): Adiciona um comentário em uma página verificada ou discussão existente do Notion sob confirmação.
- [`notion_create_database_item`](#notion_create_database_item): Cria uma nova linha (item) em uma base de dados verificada do Notion sob confirmação.
- [`notion_create_page`](#notion_create_page): Cria uma nova página no Notion com conteúdo opcional em Markdown sob confirmação.
- [`notion_duplicate_page`](#notion_duplicate_page): Duplica uma página verificada do Notion dentro de outro pai sob confirmação.
- [`notion_move_page`](#notion_move_page): Move uma página verificada do Notion para outro pai sob confirmação.
- [`notion_update_page_markdown`](#notion_update_page_markdown): Substitui o conteúdo Markdown de uma página verificada do Notion sob confirmação.

### `archive` (isolado)

- [`notion_archive_page`](#notion_archive_page): Arquiva (move para a lixeira) uma página verificada do Notion (grupo isolado archive).
- [`notion_delete_block`](#notion_delete_block): Apaga (arquiva) um bloco verificado do Notion (grupo isolado archive).
- [`notion_restore_page`](#notion_restore_page): Restaura uma página arquivada do Notion (grupo isolado archive).

## Ferramentas

### `notion_get_workspace_user`

Obtém a identidade da integração ou usuário conectado no Notion.

**Exemplo de pedido:** "qual integração do Notion está conectada nesta conta?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.WhoAmI`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |

#### Retorno

Identificador, tipo e nome (Untrusted) do usuário conectado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `user_id` | `string` | ID do usuário ou bot. |
| `type` | `string` | Tipo (person ou bot). |
| `name` | `object` | Nome marcado como Untrusted. |

### `notion_list_accounts`

Lista os apelidos e rótulos das contas Notion cadastradas para o usuário autenticado.

**Exemplo de pedido:** "quais workspaces do Notion estão cadastrados?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas disponíveis.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Contas cadastradas (alias e label). |
| `count` | `integer` | Total de contas. |
| `complete` | `boolean` | Sempre true. |

### `notion_list_users`

Lista os usuários do workspace Notion conectado (IDs, tipos e nomes marcados como Untrusted).

**Exemplo de pedido:** "quem faz parte do meu workspace do Notion?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListUsers`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `start_cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |

#### Retorno

Lista paginada de usuários do workspace.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `users` | `array` | Usuários retornados. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `notion_list_comments`

Lista os comentários de uma página ou bloco do Notion com texto marcado como Untrusted.

**Exemplo de pedido:** "quais comentários existem na página pg_1?"

- **Grupo:** `comments`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchComments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `block_id` | `string` | Não | UUID do bloco ou página no Notion. (ex.: `blk_1`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `page_id` | `string` | Não | UUID da página no Notion. (ex.: `pg_1`) |
| `start_cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |

#### Retorno

Lista paginada de comentários.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `comments` | `array` | Comentários encontrados. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `notion_get_database`

Lê título, descrição e esquema de propriedades de uma base de dados do Notion com verificação de ID.

**Exemplo de pedido:** "quais colunas existem na base db_1?"

- **Grupo:** `databases`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchDatabase`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `database_id` | `string` | Sim | UUID da base de dados (database) no Notion. (ex.: `db_1`) |

#### Retorno

Metadados e propriedades da base de dados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `database_id` | `string` | UUID verificado da base. |
| `title` | `object` | Título marcado como Untrusted. |
| `properties` | `object` | Mapa de propriedades (nome -> tipo). |

### `notion_query_database`

Consulta linhas de uma base de dados do Notion com filtro opcional, ordenação e paginação.

**Exemplo de pedido:** "liste os projetos com Status igual a Ativo na base db_1"

- **Grupo:** `databases`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.QueryDatabase`, `Client.QueryDatabaseSimple`, `Client.QueryDatabaseWithFilter`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `database_id` | `string` | Sim | - | UUID da base de dados (database) no Notion. (ex.: `db_1`) |
| `filter_operator` | `string` | Não | - | Operador de filtro (ex.: equals, contains, is_not_empty). (ex.: `equals`) |
| `filter_property` | `string` | Não | - | Nome exato da propriedade filtrada. (ex.: `Status`) |
| `filter_property_type` | `string` | Não | - | Tipo da propriedade filtrada (ex.: select, status, rich_text, checkbox). (ex.: `select`) |
| `filter_value` | `string` | Não | - | Valor de comparação do filtro. (ex.: `Ativo`) |
| `limit` | `integer` | Não | - | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `sort_direction` | `string` | Não | `ascending` (Ordem crescente (mais antigo ou A-Z primeiro).); `descending` (Ordem decrescente (mais recente ou Z-A primeiro).) | Direção da ordenação. (ex.: `descending`) |
| `sort_property` | `string` | Não | - | Propriedade ou timestamp (created_time/last_edited_time) para ordenação. (ex.: `last_edited_time`) |
| `start_cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |

#### Retorno

Linhas retornadas pela consulta.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `database_id` | `string` | UUID da base consultada. |
| `rows` | `array` | Linhas encontradas (títulos como Untrusted). |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `notion_get_page`

Lê metadados e título (Untrusted) de uma página do Notion conferindo o ID devolvido.

**Exemplo de pedido:** "mostre os dados da página pg_1"

- **Grupo:** `pages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.RetrievePage`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |

#### Retorno

Metadados da página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID verificado da página. |
| `title` | `object` | Título marcado como Untrusted. |
| `archived` | `boolean` | Indica se a página está arquivada. |

### `notion_get_page_markdown`

Lê o conteúdo completo de uma página do Notion em Markdown (Untrusted) após verificar o ID.

**Exemplo de pedido:** "leia o conteúdo completo da página pg_1"

- **Grupo:** `pages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPageMarkdown`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `include_transcript` | `boolean` | Não | Quando verdadeiro, inclui transcrições de reuniões quando disponíveis. (ex.: `false`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |

#### Retorno

Título e corpo Markdown da página marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID verificado da página. |
| `title` | `object` | Título marcado como Untrusted. |
| `markdown` | `object` | Conteúdo Markdown marcado como Untrusted. |

### `notion_list_block_children`

Lista os blocos filhos de uma página ou bloco do Notion com paginação e texto marcado como Untrusted.

**Exemplo de pedido:** "liste os blocos filhos da página pg_1"

- **Grupo:** `pages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchBlockContents`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `block_id` | `string` | Sim | UUID do bloco ou página no Notion. (ex.: `blk_1`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `start_cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |

#### Retorno

Lista paginada de blocos filhos.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `block_id` | `string` | UUID do bloco mãe. |
| `blocks` | `array` | Blocos retornados. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `notion_search`

Pesquisa páginas e bases de dados do Notion pelo título com paginação.

**Exemplo de pedido:** "encontre páginas sobre Roadmap no meu Notion"

- **Grupo:** `search`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.Search`, `Client.SearchPages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `limit` | `integer` | Não | - | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `object_type` | `string` | Não | `page` (Retorna apenas páginas.); `database` (Retorna apenas bases de dados.) | Restringe a busca a páginas ou bases de dados. (ex.: `page`) |
| `query` | `string` | Não | - | Texto opcional para buscar no título. (ex.: `Roadmap`) |
| `sort_direction` | `string` | Não | `ascending` (Ordem crescente (mais antigo ou A-Z primeiro).); `descending` (Ordem decrescente (mais recente ou Z-A primeiro).) | Direção da ordenação. (ex.: `descending`) |
| `start_cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |

#### Retorno

Resultados encontrados com títulos marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `items` | `array` | Itens encontrados. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `notion_append_content`

Adiciona parágrafos de texto ao final de uma página verificada do Notion sob confirmação.

**Exemplo de pedido:** "adicione uma nota ao final da página pg_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.AppendContent`, `Client.AppendTextBlocks`

#### Exemplo de prévia de confirmação

```text
Append content to Notion page "pg_1" ("Roadmap Q1") on account "workspace" ("Notion Equipe")
--- BEGIN Content to append (1 lines, 21 chars) ---
> Nova nota adicionada.
--- END Content to append ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `parent_id` | `string` | Sim | UUID da página ou base de dados mãe no Notion. (ex.: `pg_root`) |
| `text` | `string` | Sim | Texto livre a gravar ou comentar. (ex.: `Texto da atualização.`) |

#### Retorno

Resumo dos blocos gravados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `parent_id` | `string` | UUID da página destino. |
| `chunks` | `integer` | Quantidade de blocos criados. |
| `last_block_id` | `string` | ID do último bloco inserido. |
| `status` | `string` | Estado final (appended). |

### `notion_create_comment`

Adiciona um comentário em uma página verificada ou discussão existente do Notion sob confirmação.

**Exemplo de pedido:** "comente 'Aprovado!' na página pg_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateComment`

#### Exemplo de prévia de confirmação

```text
Create Notion comment on account "workspace" ("Notion Equipe")
Page: "pg_1" ("Roadmap Q1")
--- BEGIN Comment (1 lines, 9 chars) ---
> Aprovado!
--- END Comment ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `discussion_id` | `string` | Não | UUID da discussão existente (informe parent_page_id ou discussion_id). (ex.: `disc_1`) |
| `parent_page_id` | `string` | Não | UUID da página onde o comentário será criado (informe parent_page_id ou discussion_id). (ex.: `pg_1`) |
| `text` | `string` | Sim | Texto livre a gravar ou comentar. (ex.: `Texto da atualização.`) |

#### Retorno

Identificador do comentário criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `comment_id` | `string` | ID do comentário criado. |
| `status` | `string` | Estado final (created). |

### `notion_create_database_item`

Cria uma nova linha (item) em uma base de dados verificada do Notion sob confirmação.

**Exemplo de pedido:** "adicione o projeto 'Entrega X' na base db_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateDatabaseItem`, `Client.InsertRow`

#### Exemplo de prévia de confirmação

```text
Create item in Notion database "db_1" ("Projetos 2027") on account "workspace" ("Notion Equipe")
Property "Nome" (title): "Entrega X"
--- BEGIN Content (1 lines, 5 chars) ---
> Notas
--- END Content ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `content` | `string` | Não | Texto opcional para o corpo da linha criada. (ex.: `Detalhes da entrega`) |
| `database_id` | `string` | Sim | UUID da base de dados (database) no Notion. (ex.: `db_1`) |
| `title_name` | `string` | Sim | Nome exato da propriedade de título na base. (ex.: `Nome`) |
| `title_value` | `string` | Sim | Título da nova linha. (ex.: `Entrega X`) |

#### Retorno

Identificador e URL da linha criada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `database_id` | `string` | UUID da base de dados. |
| `item_id` | `string` | UUID do item criado. |
| `url` | `string` | URL da linha no Notion. |
| `status` | `string` | Estado final (created). |

### `notion_create_page`

Cria uma nova página no Notion com conteúdo opcional em Markdown sob confirmação.

**Exemplo de pedido:** "crie a página 'Guia Novo' dentro de pg_root"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateMarkdownPage`, `Client.CreatePage`

#### Exemplo de prévia de confirmação

```text
Create Notion page on account "workspace" ("Notion Equipe")
Parent (page): "pg_root" ("Hub Principal")
Title: "Guia Novo"
Icon: "📘"
--- BEGIN Markdown (1 lines, 9 chars) ---
> # Seção 1
--- END Markdown ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `icon` | `string` | Não | Emoji opcional para o ícone da página. (ex.: `📘`) |
| `markdown` | `string` | Não | Conteúdo em Markdown no formato do Notion. (ex.: `# Seção 1  Conteúdo atualizado.`) |
| `parent_id` | `string` | Sim | UUID da página ou base de dados mãe no Notion. (ex.: `pg_root`) |
| `title` | `string` | Sim | Título da página no Notion. (ex.: `Roadmap Q1`) |

#### Retorno

Identificador e URL da página criada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID da página criada. |
| `url` | `string` | URL da página no Notion. |
| `status` | `string` | Estado final (created). |

### `notion_duplicate_page`

Duplica uma página verificada do Notion dentro de outro pai sob confirmação.

**Exemplo de pedido:** "duplique a página pg_1 para pg_root com título 'Copia Q1'"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.DuplicatePage`

#### Exemplo de prévia de confirmação

```text
Duplicate Notion page "pg_1" ("Roadmap Q1") on account "workspace" ("Notion Equipe")
Destination (page): "pg_root" ("Hub Principal")
New title: "Copia Q1"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |
| `parent_id` | `string` | Sim | UUID da página ou base de dados mãe no Notion. (ex.: `pg_root`) |
| `title` | `string` | Não | Título da página no Notion. (ex.: `Roadmap Q1`) |

#### Retorno

Identificador da página duplicada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `new_page_id` | `string` | UUID da nova página. |
| `status` | `string` | Estado final (duplicated). |

### `notion_move_page`

Move uma página verificada do Notion para outro pai sob confirmação.

**Exemplo de pedido:** "mova a página pg_1 para dentro de pg_dest"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.MovePage`

#### Exemplo de prévia de confirmação

```text
Move Notion page "pg_1" ("Roadmap Q1") on account "workspace" ("Notion Equipe")
Last edited: "2027-01-01T12:00:00Z"
Current parent (page): "pg_root" ("Hub Principal")
New parent (page): "pg_dest" ("Arquivo 2027")
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |
| `parent` | `string` | Sim | UUID da página ou base de dados de destino. (ex.: `pg_dest`) |

#### Retorno

Confirmação da movimentação da página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID da página movida. |
| `parent` | `string` | Novo pai. |
| `status` | `string` | Estado final (moved). |

### `notion_update_page_markdown`

Substitui o conteúdo Markdown de uma página verificada do Notion sob confirmação.

**Exemplo de pedido:** "atualize o Markdown da página pg_1 com o novo texto"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdatePageMarkdown`

#### Exemplo de prévia de confirmação

```text
Replace Markdown of Notion page "pg_1" ("Roadmap Q1") on account "workspace" ("Notion Equipe") - existing page body will be overwritten
Last edited: "2027-01-01T12:00:00Z"
Nested subpages/databases that would be erased: none
--- BEGIN Current Markdown (will be replaced) (3 lines, 35 chars) ---
> # Roadmap Q1
> 
> - Entregar piloto MCP
--- END Current Markdown (will be replaced) ---
--- BEGIN Replacement Markdown (1 lines, 20 chars) ---
> # Roadmap Atualizado
--- END Replacement Markdown ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `markdown` | `string` | Sim | Conteúdo em Markdown no formato do Notion. (ex.: `# Seção 1  Conteúdo atualizado.`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |

#### Retorno

Confirmação da atualização do Markdown.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID da página atualizada. |
| `status` | `string` | Estado final (updated). |

### `notion_archive_page`

Arquiva (move para a lixeira) uma página verificada do Notion (grupo isolado archive).

**Exemplo de pedido:** "arquive a página pg_1 do meu Notion"

- **Grupo:** `archive` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `notionmcp.WithArchive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("archive")`
- **Métodos do SDK:** `Client.ArchivePage`

#### Exemplo de prévia de confirmação

```text
ARCHIVE (move to trash) Notion page "pg_1" on account "workspace" ("Notion Equipe")
Title: "Roadmap Q1"
Last edited: "2027-01-01T12:00:00Z"
Subpages/databases archived together: none
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |

#### Retorno

Confirmação do arquivamento da página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID da página arquivada. |
| `status` | `string` | Estado final (archived). |

### `notion_delete_block`

Apaga (arquiva) um bloco verificado do Notion (grupo isolado archive).

**Exemplo de pedido:** "remova o bloco blk_1 da página"

- **Grupo:** `archive` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `notionmcp.WithArchive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("archive")`
- **Métodos do SDK:** `Client.DeleteBlock`, `Client.FetchBlockMetadata`

#### Exemplo de prévia de confirmação

```text
DELETE (archive) Notion block "blk_1" on account "workspace" ("Notion Equipe")
Type: "paragraph"
Text: "Paragrafo original"
Child blocks deleted together (1): "Primeiro bloco" ("paragraph", "blk_child_1")
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `block_id` | `string` | Sim | UUID do bloco ou página no Notion. (ex.: `blk_1`) |

#### Retorno

Confirmação da exclusão do bloco.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `block_id` | `string` | UUID do bloco apagado. |
| `status` | `string` | Estado final (deleted). |

### `notion_restore_page`

Restaura uma página arquivada do Notion (grupo isolado archive).

**Exemplo de pedido:** "restaure a página arquivada pg_1"

- **Grupo:** `archive` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `notionmcp.WithArchive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("archive")`
- **Métodos do SDK:** `Client.ArchivePage`

#### Exemplo de prévia de confirmação

```text
Restore Notion page "pg_archived" from archive on account "workspace" ("Notion Equipe")
Title: "Roadmap Q1"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Notion cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `workspace`) |
| `page_id` | `string` | Sim | UUID da página no Notion. (ex.: `pg_1`) |

#### Retorno

Confirmação da restauração da página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Notion. |
| `page_id` | `string` | UUID da página restaurada. |
| `status` | `string` | Estado final (restored). |

