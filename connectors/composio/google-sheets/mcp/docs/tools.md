# Ferramentas MCP do Google Planilhas pelo Composio

Referência completa das ferramentas MCP para consulta de planilhas, abas, células e escrita protegida no Google Planilhas via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista contas Google Planilhas cadastradas para o usuário autenticado. |
| `spreadsheets` | Não | Sim | habilitado por padrão | Busca planilhas, consulta metadados da planilha e lista nomes de abas. |
| `values` | Não | Sim | habilitado por padrão | Lê intervalos, linhas mapeadas por cabeçalho, buscas de linha e múltiplos intervalos em lote com marcação Untrusted. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita controlada sob confirmação: criar planilhas, adicionar abas, acrescentar linhas e atualizar intervalos com RAW por padrão. |
| `destructive` | Sim | Não | `sheetsmcp.WithDestructive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("destructive")` | Grupo isolado para limpar intervalos, apagar abas inteiras e remover linhas ou colunas sob confirmação humana completa. |

## Sumário

### `accounts` (perfil padrão)

- [`sheets_list_accounts`](#sheets_list_accounts): Lista as contas Google Planilhas cadastradas para o usuário autenticado.

### `spreadsheets` (perfil padrão)

- [`sheets_get_spreadsheet_info`](#sheets_get_spreadsheet_info): Consulta título, URL e lista de abas de uma planilha sem baixar a grade completa de células.
- [`sheets_list_sheets`](#sheets_list_sheets): Lista os nomes das abas de uma planilha pelo ID.
- [`sheets_search_spreadsheets`](#sheets_search_spreadsheets): Busca planilhas acessíveis à conta conectada com suporte a paginação por page_token.

### `values` (perfil padrão)

- [`sheets_lookup_row`](#sheets_lookup_row): Localiza a primeira linha correspondente a um texto de busca em um intervalo.
- [`sheets_read_batch_values`](#sheets_read_batch_values): Lê múltiplos intervalos A1 em lote de uma planilha com máscara de segredos e marcação Untrusted.
- [`sheets_read_rows`](#sheets_read_rows): Lê linhas de um intervalo mapeadas pelos cabeçalhos da primeira linha, preservando precisão numérica e marcando valores como Untrusted.
- [`sheets_read_values`](#sheets_read_values): Lê a matriz de células de um intervalo A1, mascarando segredos, preservando números grandes e sinalizando truncamento em complete.

### `write`

- [`sheets_add_sheet`](#sheets_add_sheet): Adiciona uma nova aba em uma planilha existente após confirmação exibindo o nome da planilha e as abas atuais.
- [`sheets_append_rows`](#sheets_append_rows): Acrescenta linhas ao final de um intervalo após confirmação exibindo a planilha, o intervalo, todas as linhas e value_input_option.
- [`sheets_create_spreadsheet`](#sheets_create_spreadsheet): Cria uma nova planilha (opcionalmente com pasta, cabeçalhos e linhas iniciais) após confirmação completa.
- [`sheets_update_range`](#sheets_update_range): Atualiza os valores de um intervalo específico após confirmação exibindo a planilha, os valores antes e depois e value_input_option.

### `destructive` (isolado)

- [`sheets_clear_values`](#sheets_clear_values): Limpa os valores de um intervalo após confirmação exibindo a planilha pelo nome e os valores atuais que serão apagados.
- [`sheets_delete_dimension`](#sheets_delete_dimension): Remove linhas ou colunas inteiras de uma aba após confirmação exibindo a planilha, a aba pelo nome e os índices removidos.
- [`sheets_delete_sheet`](#sheets_delete_sheet): Apaga permanentemente uma aba inteira de uma planilha após confirmação exibindo a planilha, a aba e amostra dos dados que serão perdidos.

## Ferramentas

### `sheets_list_accounts`

Lista as contas Google Planilhas cadastradas para o usuário autenticado.

**Exemplo de pedido:** "quais contas do Google Planilhas estão configuradas?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas disponíveis para o usuário autenticado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Contas registradas com apelido e rótulo. |

### `sheets_get_spreadsheet_info`

Consulta título, URL e lista de abas de uma planilha sem baixar a grade completa de células.

**Exemplo de pedido:** "mostre as informações e abas da planilha sheet-123"

- **Grupo:** `spreadsheets`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetSpreadsheetInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Metadados da planilha consultada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID verificado da planilha. |
| `title` | `object` | Título da planilha (Untrusted). |
| `sheets` | `array` | Lista de abas com sheet_id e título (nunca nula). |

### `sheets_list_sheets`

Lista os nomes das abas de uma planilha pelo ID.

**Exemplo de pedido:** "liste os nomes das abas da planilha sheet-123"

- **Grupo:** `spreadsheets`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetSheetNames`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `exclude_hidden` | `boolean` | Não | Quando verdadeiro, oculta da listagem as abas marcadas como ocultas na planilha. (ex.: `false`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Nomes das abas da planilha.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `sheets` | `array` | Lista de nomes das abas (Untrusted, nunca nula). |

### `sheets_search_spreadsheets`

Busca planilhas acessíveis à conta conectada com suporte a paginação por page_token.

**Exemplo de pedido:** "procure planilhas relacionadas a vendas"

- **Grupo:** `spreadsheets`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.SearchSpreadsheets`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `include_trashed` | `boolean` | Não | - | Quando verdadeiro, inclui planilhas na Lixeira nos resultados da busca. (ex.: `false`) |
| `limit` | `integer` | Não | - | Quantidade máxima de planilhas retornadas por página. (ex.: `20`) |
| `page_token` | `string` | Não | - | Token de paginação devolvido na página anterior. (ex.: `tok_page_2`) |
| `query` | `string` | Não | - | Termo de busca para localizar planilhas ou linhas. (ex.: `vendas`) |
| `search_type` | `string` | Não | `name` (Busca apenas pelo nome do arquivo da planilha.); `content` (Busca pelo conteúdo das planilhas.) | Escopo opcional da busca no Google Drive. (ex.: `name`) |
| `shared_with_me` | `boolean` | Não | - | Quando verdadeiro, restringe a busca a planilhas compartilhadas com a conta. (ex.: `false`) |

#### Retorno

Página de planilhas encontradas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheets` | `array` | Lista de planilhas encontradas (nunca nula). |
| `complete` | `boolean` | Indica se não há próxima página conhecida. |
| `next_page_token` | `string` | Token para continuar a paginação quando houver mais resultados. |

### `sheets_lookup_row`

Localiza a primeira linha correspondente a um texto de busca em um intervalo.

**Exemplo de pedido:** "procure a linha de Alice no intervalo Vendas!A1:C10 da planilha sheet-123"

- **Grupo:** `values`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.LookupRow`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `case_sensitive` | `boolean` | Não | Quando verdadeiro, diferencia maiúsculas e minúsculas na busca. (ex.: `false`) |
| `query` | `string` | Sim | Termo de busca para localizar planilhas ou linhas. (ex.: `vendas`) |
| `range` | `string` | Não | Intervalo em notação A1 (por exemplo, Vendas!A1:D50). (ex.: `Vendas!A1:D50`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Resultado da busca de linha.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `found` | `boolean` | Indica se alguma linha foi encontrada. |
| `row` | `array` | Valores da linha encontrada marcados como Untrusted. |

### `sheets_read_batch_values`

Lê múltiplos intervalos A1 em lote de uma planilha com máscara de segredos e marcação Untrusted.

**Exemplo de pedido:** "leia os intervalos Vendas!A1:B10 e Resumo!A1:B5 da planilha sheet-123"

- **Grupo:** `values`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.BatchGet`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `ranges` | `array` | Sim | Lista de intervalos em notação A1 para leitura em lote. (ex.: `["Vendas!A1:B10","Resumo!A1:B5"]`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Valores lidos por intervalo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `ranges` | `array` | Lista de intervalos retornados com valores e sinalizador complete. |
| `complete` | `boolean` | Indica se todos os intervalos cabem dentro do limite de linhas. |

### `sheets_read_rows`

Lê linhas de um intervalo mapeadas pelos cabeçalhos da primeira linha, preservando precisão numérica e marcando valores como Untrusted.

**Exemplo de pedido:** "leia as linhas com cabeçalho de Vendas!A1:E50 na planilha sheet-123"

- **Grupo:** `values`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ReadRows`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `range` | `string` | Sim | Intervalo em notação A1 (por exemplo, Vendas!A1:D50). (ex.: `Vendas!A1:D50`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Cabeçalhos e registros mapeados do intervalo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `headers` | `array` | Cabeçalhos lidos da primeira linha (Untrusted). |
| `rows` | `array` | Linhas mapeadas por coluna (Untrusted, nunca nula). |
| `complete` | `boolean` | Indica se todas as linhas do intervalo foram devolvidas. |

### `sheets_read_values`

Lê a matriz de células de um intervalo A1, mascarando segredos, preservando números grandes e sinalizando truncamento em complete.

**Exemplo de pedido:** "leia as células de Vendas!A1:C20 na planilha sheet-123"

- **Grupo:** `values`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetValues`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `end_row` | `integer` | Não | Linha final opcional (base 1) para limitar a leitura. (ex.: `50`) |
| `next_page_token` | `string` | Não | Token de paginação devolvido na leitura anterior para continuar a consulta. (ex.: `tok_page_2`) |
| `range` | `string` | Sim | Intervalo em notação A1 (por exemplo, Vendas!A1:D50). (ex.: `Vendas!A1:D50`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |
| `start_row` | `integer` | Não | Linha inicial opcional (base 1) para limitar a leitura. (ex.: `1`) |

#### Retorno

Matriz de valores lidos do intervalo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `values` | `array` | Matriz de células marcadas como Untrusted. |
| `complete` | `boolean` | Indica se o intervalo inteiro coube no limite de leitura. |

### `sheets_add_sheet`

Adiciona uma nova aba em uma planilha existente após confirmação exibindo o nome da planilha e as abas atuais.

**Exemplo de pedido:** "adicione a aba Fevereiro na planilha sheet-123"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.AddSheet`

#### Exemplo de prévia de confirmação

```text
Add worksheet tab "Fevereiro" to spreadsheet sheet-123 ("Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890") on account principal.
Before tabs: Resumo, Notas
After: adds tab "Fevereiro" (force_unique=false)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `force_unique` | `boolean` | Não | Quando verdadeiro, adiciona sufixo automático se já existir uma aba com o mesmo nome. (ex.: `false`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |
| `title` | `string` | Sim | Título da nova planilha ou da nova aba. (ex.: `Vendas 2027`) |

#### Retorno

Resumo da aba adicionada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `title` | `object` | Título da aba criada (Untrusted). |
| `status` | `string` | Estado final da operação (added). |

### `sheets_append_rows`

Acrescenta linhas ao final de um intervalo após confirmação exibindo a planilha, o intervalo, todas as linhas e value_input_option.

**Exemplo de pedido:** "acrescente uma linha com Maria e 150 em Vendas!A:B na planilha sheet-123"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.AppendRows`

#### Exemplo de prévia de confirmação

```text
Append 1 row(s) to spreadsheet sheet-123 ("Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890"), worksheet "Vendas", range Vendas!A:B on account principal.
Rows to append (full): [["Maria",150]]
Value input option: RAW
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `range` | `string` | Sim | - | Intervalo em notação A1 (por exemplo, Vendas!A1:D50). (ex.: `Vendas!A1:D50`) |
| `rows` | `array` | Sim | - | Matriz de linhas a acrescentar ou gravar (cada linha é uma lista de células). (ex.: `[["Maria",150]]`) |
| `spreadsheet_id` | `string` | Sim | - | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |
| `value_input_option` | `string` | Não | `RAW` (Grava texto e números literalmente sem avaliar fórmulas (padrão seguro).); `USER_ENTERED` (Interpreta datas, números e fórmulas como se fossem digitados no navegador.) | Modo de interpretação dos valores enviados ao Google Planilhas (padrão RAW). (ex.: `RAW`) |

#### Retorno

Resumo das linhas acrescentadas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `updated_range` | `string` | Intervalo atualizado. |
| `updated_rows` | `integer` | Quantidade de linhas atualizadas. |
| `value_input_option` | `string` | Modo de entrada aplicado (RAW ou USER_ENTERED). |

### `sheets_create_spreadsheet`

Cria uma nova planilha (opcionalmente com pasta, cabeçalhos e linhas iniciais) após confirmação completa.

**Exemplo de pedido:** "crie uma planilha chamada Vendas 2027 com cabeçalhos Cliente e Valor"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.Create`

#### Exemplo de prévia de confirmação

```text
Create Google Spreadsheet "Vendas 2027" on account principal.
Folder: (root)
Headers: Cliente, Valor
Initial rows (1, full): [["Maria",150]]
Value input option: RAW
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `folder_id` | `string` | Não | - | Identificador da pasta no Google Drive onde criar a planilha. (ex.: `fld-100`) |
| `folder_name` | `string` | Não | - | Nome da pasta no Google Drive onde criar a planilha (usado quando folder_id não é informado). (ex.: `Financeiro`) |
| `headers` | `array` | Não | - | Lista opcional de cabeçalhos da primeira linha da nova planilha. (ex.: `["Cliente","Valor"]`) |
| `rows` | `array` | Não | - | Matriz de linhas a acrescentar ou gravar (cada linha é uma lista de células). (ex.: `[["Maria",150]]`) |
| `title` | `string` | Sim | - | Título da nova planilha ou da nova aba. (ex.: `Vendas 2027`) |
| `value_input_option` | `string` | Não | `RAW` (Grava texto e números literalmente sem avaliar fórmulas (padrão seguro).); `USER_ENTERED` (Interpreta datas, números e fórmulas como se fossem digitados no navegador.) | Modo de interpretação dos valores enviados ao Google Planilhas (padrão RAW). (ex.: `RAW`) |

#### Retorno

Resumo da planilha criada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da nova planilha. |
| `title` | `object` | Título da planilha criada (Untrusted). |
| `sheet_name` | `object` | Nome da primeira aba criada (Untrusted). |
| `spreadsheet_url` | `string` | URL da planilha criada. |

### `sheets_update_range`

Atualiza os valores de um intervalo específico após confirmação exibindo a planilha, os valores antes e depois e value_input_option.

**Exemplo de pedido:** "atualize Vendas!A2:B2 na planilha sheet-123 com Maria e 200"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdateRange`

#### Exemplo de prévia de confirmação

```text
Update spreadsheet sheet-123 ("Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890"), worksheet "Vendas", range Vendas!A2:B2 on account principal.
Before (3 row(s)): [["id","cliente","nota"],[9007199254740993,"Maria","API_KEY=sk-ant-secretvalue999999999999"],[2,"Joao","postgres://admin:hunter2@db.internal:5432/prod"]]
Formulas in range: none
After (1 row(s), full): [["Maria",200]]
Value input option: RAW
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `range` | `string` | Sim | - | Intervalo em notação A1 (por exemplo, Vendas!A1:D50). (ex.: `Vendas!A1:D50`) |
| `spreadsheet_id` | `string` | Sim | - | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |
| `value_input_option` | `string` | Não | `RAW` (Grava texto e números literalmente sem avaliar fórmulas (padrão seguro).); `USER_ENTERED` (Interpreta datas, números e fórmulas como se fossem digitados no navegador.) | Modo de interpretação dos valores enviados ao Google Planilhas (padrão RAW). (ex.: `RAW`) |
| `values` | `array` | Sim | - | Matriz de valores a gravar no intervalo informado. (ex.: `[["Maria",200]]`) |

#### Retorno

Resumo do intervalo atualizado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `updated_range` | `string` | Intervalo atualizado. |
| `updated_cells` | `integer` | Quantidade de células atualizadas. |
| `value_input_option` | `string` | Modo de entrada aplicado (RAW ou USER_ENTERED). |

### `sheets_clear_values`

Limpa os valores de um intervalo após confirmação exibindo a planilha pelo nome e os valores atuais que serão apagados.

**Exemplo de pedido:** "limpe os valores de Vendas!A2:B2 na planilha sheet-123"

- **Grupo:** `destructive` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sheetsmcp.WithDestructive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("destructive")`
- **Métodos do SDK:** `Client.ClearValues`

#### Exemplo de prévia de confirmação

```text
Clear values in spreadsheet sheet-123 ("Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890"), worksheet "Vendas", range Vendas!A2:B2 on account principal.
Before (3 row(s), full): [["id","cliente","nota"],[9007199254740993,"Maria","API_KEY=sk-ant-secretvalue999999999999"],[2,"Joao","postgres://admin:hunter2@db.internal:5432/prod"]]
Formulas in range: none
After: all values and formulas in Vendas!A2:B2 cleared (empty).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `range` | `string` | Sim | Intervalo em notação A1 (por exemplo, Vendas!A1:D50). (ex.: `Vendas!A1:D50`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Confirmação do intervalo limpo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `cleared_range` | `string` | Intervalo limpo confirmado pelo Google Planilhas. |
| `status` | `string` | Estado final da operação (cleared). |

### `sheets_delete_dimension`

Remove linhas ou colunas inteiras de uma aba após confirmação exibindo a planilha, a aba pelo nome e os índices removidos.

**Exemplo de pedido:** "remova a linha de índice 1 da aba 1 na planilha sheet-123"

- **Grupo:** `destructive` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sheetsmcp.WithDestructive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("destructive")`
- **Métodos do SDK:** `Client.DeleteDimension`

#### Exemplo de prévia de confirmação

```text
Permanently delete 1 ROWS (rows 2..2; 0-based index 1 to 2 exclusive) from worksheet "Notas" (sheet_id=1) in spreadsheet sheet-123 ("Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890") on account principal. This cannot be undone.
Content in 'Notas'!A2:Z2 (3 row(s)): [["id","cliente","nota"],[9007199254740993,"Maria","API_KEY=sk-ant-secretvalue999999999999"],[2,"Joao","postgres://admin:hunter2@db.internal:5432/prod"]]
Formulas in range: none
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `dimension` | `string` | Sim | `ROWS` (Remove linhas inteiras no intervalo informado.); `COLUMNS` (Remove colunas inteiras no intervalo informado.) | Dimensão a remover da aba. (ex.: `ROWS`) |
| `end_index` | `integer` | Sim | - | Índice final exclusivo (base zero) das linhas ou colunas a remover. (ex.: `2`) |
| `sheet_id` | `integer` | Sim | - | Identificador numérico (sheetId) da aba dentro da planilha. (ex.: `1`) |
| `spreadsheet_id` | `string` | Sim | - | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |
| `start_index` | `integer` | Sim | - | Índice inicial inclusivo (base zero) das linhas ou colunas a remover. (ex.: `1`) |

#### Retorno

Confirmação da remoção de linhas ou colunas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `sheet_id` | `integer` | ID numérico da aba. |
| `dimension` | `string` | Dimensão removida (ROWS ou COLUMNS). |
| `status` | `string` | Estado final da operação (deleted). |

### `sheets_delete_sheet`

Apaga permanentemente uma aba inteira de uma planilha após confirmação exibindo a planilha, a aba e amostra dos dados que serão perdidos.

**Exemplo de pedido:** "apague a aba de sheet_id 1 na planilha sheet-123"

- **Grupo:** `destructive` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sheetsmcp.WithDestructive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("destructive")`
- **Métodos do SDK:** `Client.DeleteSheet`

#### Exemplo de prévia de confirmação

```text
Permanently delete worksheet tab "Notas" (sheet_id=1, 100 rows x 26 columns) from spreadsheet sheet-123 ("Orcamento ghp_abcdefghijklmnopqrstuvwxyz1234567890") on account principal. This cannot be undone.
Sample of A1:Z20 only (tab size: 100 rows x 26 columns); additional cells outside A1:Z20 will also be permanently deleted.
Sample data in tab (3 row(s)): [["id","cliente","nota"],[9007199254740993,"Maria","API_KEY=sk-ant-secretvalue999999999999"],[2,"Joao","postgres://admin:hunter2@db.internal:5432/prod"]]
After remaining tabs: Resumo
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Planilhas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `sheet_id` | `integer` | Sim | Identificador numérico (sheetId) da aba dentro da planilha. (ex.: `1`) |
| `spreadsheet_id` | `string` | Sim | Identificador puro da planilha no Google Planilhas. (ex.: `sheet-123`) |

#### Retorno

Confirmação da exclusão da aba.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Planilhas. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `sheet_id` | `integer` | ID numérico da aba apagada. |
| `status` | `string` | Estado final da operação (deleted). |

