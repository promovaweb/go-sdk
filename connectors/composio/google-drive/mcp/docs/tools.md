# Ferramentas MCP do Google Drive pelo Composio

Referência completa das ferramentas MCP para buscar arquivos e pastas, inspecionar metadados, permissões, comentários, revisões, documentos, planilhas e executar escritas, compartilhamento e exclusões sob confirmação no Google Drive via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | Ativo por padrão no perfil somente leitura. | Consulta contas do Google Drive cadastradas para o usuário autenticado e informações de cota de armazenamento. |
| `comments` | Não | Sim | Ativo por padrão no perfil somente leitura. | Leitura de comentários de arquivos com conteúdo mascarado e marcado como externo. |
| `drives` | Não | Sim | Ativo por padrão no perfil somente leitura. | Consulta Drives compartilhados acessíveis pela conta conectada. |
| `files` | Não | Sim | Ativo por padrão no perfil somente leitura. | Busca de arquivos e pastas, leitura de metadados e histórico de revisões. |
| `sharing` | Não | Sim | Ativo por padrão no perfil somente leitura. | Inspeção de permissões e compartilhamentos existentes em arquivos e pastas. |
| `workspace` | Não | Sim | Ativo por padrão no perfil somente leitura. | Leitura de documentos Google Docs e planilhas Google Sheets com conteúdo externo protegido. |
| `comments_write` | Não | Não | Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo comments_write (ou `sdkmcp.WithAllGroups()`). | Criação de comentários e respostas sob confirmação humana explícita. |
| `files_write` | Não | Não | Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`). | Criação, atualização de metadados, movimentação e envio/restauração da lixeira sob confirmação humana. |
| `workspace_write` | Não | Não | Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo workspace_write (ou `sdkmcp.WithAllGroups()`). | Gravação de células em planilhas Google Sheets sob confirmação humana completa. |
| `permanent_delete` | Sim | Não | Grupo isolado desligado por padrão. Exige `drivemcp.WithPermanentDelete()`, `sdkmcp.AllowDelete()` (e `sdkmcp.AllowBulkDestructive()` para empty_trash) e `sdkmcp.WithGroups("permanent_delete")`. | Grupo isolado e desligado por padrão (exige WithPermanentDelete()) para exclusão definitiva de arquivos/pastas e esvaziamento da lixeira. |
| `sharing_write` | Sim | Não | Grupo isolado desligado por padrão. Exige `drivemcp.WithSharing()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("sharing_write")`. | Grupo isolado e desligado por padrão (exige WithSharing()) para conceder e revogar permissões, sem transferência de propriedade. |

## Sumário

### `accounts` (perfil padrão)

- [`google_drive_get_about`](#google_drive_get_about): Consulta o usuário autenticado e a cota de armazenamento da conta Google Drive conectada.
- [`google_drive_list_accounts`](#google_drive_list_accounts): Lista as contas do Google Drive cadastradas para o usuário autenticado sem expor chaves ou identificadores internos.

### `comments` (perfil padrão)

- [`google_drive_list_comments`](#google_drive_list_comments): Lista comentários de um arquivo com conteúdo mascarado como Untrusted e paginação fiel.

### `drives` (perfil padrão)

- [`google_drive_get_drive`](#google_drive_get_drive): Consulta os metadados de um Drive compartilhado pelo drive_id, conferindo o ID devolvido.
- [`google_drive_list_shared_drives`](#google_drive_list_shared_drives): Lista os Drives compartilhados acessíveis pela conta conectada com nomes marcados como Untrusted.

### `files` (perfil padrão)

- [`google_drive_find_file`](#google_drive_find_file): Busca arquivos no Google Drive por filtro, pasta ou Drive compartilhado, com nomes mascarados como Untrusted e sinalização fiel de paginação.
- [`google_drive_find_folder`](#google_drive_find_folder): Busca pastas no Google Drive por nome exato, trecho do nome ou pasta pai, com paginação fiel.
- [`google_drive_get_file_metadata`](#google_drive_get_file_metadata): Consulta metadados detalhados de um arquivo ou pasta pelo file_id, conferindo o ID devolvido.
- [`google_drive_list_revisions`](#google_drive_list_revisions): Lista o histórico de revisões de um arquivo com paginação fiel.

### `sharing` (perfil padrão)

- [`google_drive_list_permissions`](#google_drive_list_permissions): Lista permissões e compartilhamentos ativos de um arquivo ou pasta com e-mails mascarados e paginação fiel.

### `workspace` (perfil padrão)

- [`google_drive_get_document`](#google_drive_get_document): Lê título e texto extraído de um Google Docs pelo document_id, conferindo o ID devolvido e mascarando o conteúdo como Untrusted.
- [`google_drive_get_spreadsheet`](#google_drive_get_spreadsheet): Consulta título e abas de uma planilha Google Sheets pelo spreadsheet_id, conferindo o ID devolvido.
- [`google_drive_read_spreadsheet_values`](#google_drive_read_spreadsheet_values): Lê valores de um ou mais intervalos A1 de uma planilha Google Sheets, preservando números grandes exatos e mascarando textos como Untrusted.

### `comments_write`

- [`google_drive_create_comment`](#google_drive_create_comment): Cria um comentário em um arquivo do Google Drive após ler o arquivo e exibir nome e conteúdo completo na prévia.
- [`google_drive_create_reply`](#google_drive_create_reply): Responde a um comentário existente em um arquivo, exibindo nome do arquivo, autor e texto do comentário original na prévia.

### `files_write`

- [`google_drive_create_file_from_text`](#google_drive_create_file_from_text): Cria um novo arquivo a partir de texto puro no Google Drive, mostrando pasta de destino pelo nome e conteúdo completo na prévia.
- [`google_drive_create_folder`](#google_drive_create_folder): Cria uma nova pasta no Google Drive, mostrando a pasta pai pelo nome na prévia de confirmação.
- [`google_drive_move_file`](#google_drive_move_file): Move um arquivo para outra pasta no Google Drive, exibindo nome do arquivo, pasta atual e pasta de destino na prévia.
- [`google_drive_trash_file`](#google_drive_trash_file): Envia um arquivo ou pasta para a lixeira (reversível), exibindo o nome do item e, para pastas, o resumo dos itens filhos afetados.
- [`google_drive_untrash_file`](#google_drive_untrash_file): Restaura um arquivo ou pasta da lixeira do Google Drive após confirmar o item pelo nome.
- [`google_drive_update_file_metadata`](#google_drive_update_file_metadata): Atualiza título e/ou descrição de um arquivo existente, mostrando antes e depois na prévia de confirmação.

### `workspace_write`

- [`google_drive_update_spreadsheet_values`](#google_drive_update_spreadsheet_values): Grava linhas em um intervalo A1 de uma planilha Google Sheets, mostrando título da planilha, intervalo, opção de entrada e todas as linhas na prévia.

### `permanent_delete` (isolado)

- [`google_drive_delete_file_permanently`](#google_drive_delete_file_permanently): Exclui permanentemente um arquivo ou pasta sem passar pela lixeira (grupo isolado permanent_delete), mostrando nome, tamanho e itens filhos afetados na prévia.
- [`google_drive_empty_trash`](#google_drive_empty_trash): Esvazia permanentemente a lixeira do Google Drive ou de um Drive compartilhado (grupo isolado permanent_delete, BulkDestructive), mostrando a contagem de itens na lixeira na prévia.

### `sharing_write` (isolado)

- [`google_drive_create_permission`](#google_drive_create_permission): Concede permissão de acesso em um arquivo ou pasta (grupo isolado sharing_write), exibindo nome do arquivo, destinatário, papel e aviso em destaque quando público.
- [`google_drive_delete_permission`](#google_drive_delete_permission): Revoga uma permissão existente de um arquivo ou pasta (grupo isolado sharing_write), exibindo arquivo, destinatário e papel que serão removidos.

## Ferramentas

### `google_drive_get_about`

Consulta o usuário autenticado e a cota de armazenamento da conta Google Drive conectada.

**Exemplo de pedido:** "mostre o usuário e o espaço disponível no meu Google Drive"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetAbout`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |

#### Retorno

Objeto JSON com account, user (nome Untrusted e e-mail mascarado) e storage_quota.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `user` | `object` | Nome Untrusted e e-mail mascarado do usuário. |
| `storage_quota` | `object` | Cota e uso de armazenamento em bytes. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | conta conectada não encontrada para o usuário. |
| `permission_denied` | conta conectada inativa ou de outro toolkit. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_list_accounts`

Lista as contas do Google Drive cadastradas para o usuário autenticado sem expor chaves ou identificadores internos.

**Exemplo de pedido:** "quais contas do Google Drive estão configuradas?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Objeto JSON com accounts (lista de alias e label).

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Lista de contas com alias e label. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | identidade não autorizada. |

### `google_drive_list_comments`

Lista comentários de um arquivo com conteúdo mascarado como Untrusted e paginação fiel.

**Exemplo de pedido:** "liste os comentários do arquivo file_1"

- **Grupo:** `comments`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListComments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |
| `include_deleted` | `boolean` | Não | Indica se comentários excluídos devem ser incluídos na listagem. (ex.: `false`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |

#### Retorno

Objeto JSON com account, file_id, items (sempre lista), complete, next_page_token e notices opcionais.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo consultado. |
| `items` | `array` | Comentários mascarados e marcados como Untrusted. |
| `complete` | `boolean` | Indica se a listagem é comprovadamente completa. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ou limit inválido. |
| `not_found` | arquivo não encontrado. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_get_drive`

Consulta os metadados de um Drive compartilhado pelo drive_id, conferindo o ID devolvido.

**Exemplo de pedido:** "consulte os detalhes do Drive compartilhado drv_1"

- **Grupo:** `drives`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDrive`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `drive_id` | `string` | Sim | Identificador do Drive compartilhado (Shared Drive). (ex.: `drv_1`) |

#### Retorno

Objeto JSON com account, drive_id, name (Untrusted), created_time e hidden.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `drive_id` | `string` | Identificador verificado do Drive compartilhado. |
| `name` | `object` | Nome do Drive marcado como Untrusted. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | drive_id ausente ou inválido. |
| `not_found` | Drive compartilhado não encontrado ou ID devolvido divergente. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_list_shared_drives`

Lista os Drives compartilhados acessíveis pela conta conectada com nomes marcados como Untrusted.

**Exemplo de pedido:** "liste os Drives compartilhados da minha conta"

- **Grupo:** `drives`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListSharedDrives`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |
| `q` | `string` | Não | Filtro de busca no formato da API do Google Drive. (ex.: `name contains 'Contrato'`) |

#### Retorno

Objeto JSON com account, items (sempre lista), complete, next_page_token e notices opcionais.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `items` | `array` | Lista de Drives compartilhados (nunca nula). |
| `complete` | `boolean` | Indica se a listagem é comprovadamente completa. |
| `next_page_token` | `string` | Token para buscar a próxima página. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | limit inválido. |
| `permission_denied` | conta conectada inativa ou sem permissão. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_find_file`

Busca arquivos no Google Drive por filtro, pasta ou Drive compartilhado, com nomes mascarados como Untrusted e sinalização fiel de paginação.

**Exemplo de pedido:** "procure arquivos com Contrato no nome no meu Drive"

- **Grupo:** `files`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FindFile`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `drive_id` | `string` | Não | Identificador do Drive compartilhado (Shared Drive). (ex.: `drv_1`) |
| `folder_id` | `string` | Não | Identificador da pasta para restringir a busca aos filhos diretos. (ex.: `folder_1`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50). (ex.: `20`) |
| `order_by` | `string` | Não | Critério de ordenação dos resultados no formato da API do Google Drive. (ex.: `modifiedTime desc`) |
| `page_token` | `string` | Não | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |
| `q` | `string` | Não | Filtro de busca no formato da API do Google Drive. (ex.: `name contains 'Contrato'`) |

#### Retorno

Objeto JSON com account, items (sempre lista), complete, next_page_token e notices opcionais.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `items` | `array` | Lista de arquivos encontrados (nunca nula). |
| `complete` | `boolean` | Indica se a listagem é comprovadamente completa. |
| `next_page_token` | `string` | Token para buscar a próxima página. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | folder_id, drive_id ou limit inválido. |
| `permission_denied` | conta conectada inativa ou sem permissão. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_find_folder`

Busca pastas no Google Drive por nome exato, trecho do nome ou pasta pai, com paginação fiel.

**Exemplo de pedido:** "encontre a pasta Projetos no Google Drive"

- **Grupo:** `files`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FindFolder`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50). (ex.: `20`) |
| `name_contains` | `string` | Não | Trecho que o nome da pasta deve conter. (ex.: `Projetos`) |
| `name_exact` | `string` | Não | Nome exato da pasta procurada. (ex.: `Projetos`) |
| `page_token` | `string` | Não | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |
| `parent_folder_id` | `string` | Não | Identificador da pasta pai onde o item será procurado ou criado. (ex.: `folder_1`) |

#### Retorno

Objeto JSON com account, items (sempre lista), complete, next_page_token e notices opcionais.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `items` | `array` | Lista de pastas encontradas (nunca nula). |
| `complete` | `boolean` | Indica se a listagem é comprovadamente completa. |
| `next_page_token` | `string` | Token para buscar a próxima página. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | parent_folder_id ou limit inválido. |
| `permission_denied` | conta conectada inativa ou sem permissão. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_get_file_metadata`

Consulta metadados detalhados de um arquivo ou pasta pelo file_id, conferindo o ID devolvido.

**Exemplo de pedido:** "mostre os metadados do arquivo file_1"

- **Grupo:** `files`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetFileMetadata`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id, name, description (Untrusted), mime_type, size_bytes, trashed e parents.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | Identificador verificado do arquivo. |
| `name` | `object` | Nome do arquivo marcado como Untrusted. |
| `mime_type` | `string` | Tipo MIME do arquivo. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ausente ou inválido. |
| `not_found` | arquivo não encontrado ou ID devolvido divergente. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_list_revisions`

Lista o histórico de revisões de um arquivo com paginação fiel.

**Exemplo de pedido:** "mostre o histórico de revisões do arquivo file_1"

- **Grupo:** `files`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListRevisions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |

#### Retorno

Objeto JSON com account, file_id, items (sempre lista), complete, next_page_token e notices opcionais.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo consultado. |
| `items` | `array` | Revisões do arquivo. |
| `complete` | `boolean` | Indica se a listagem é comprovadamente completa. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ou limit inválido. |
| `not_found` | arquivo não encontrado. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_list_permissions`

Lista permissões e compartilhamentos ativos de um arquivo ou pasta com e-mails mascarados e paginação fiel.

**Exemplo de pedido:** "quem tem acesso ao arquivo file_1?"

- **Grupo:** `sharing`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListPermissions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |

#### Retorno

Objeto JSON com account, file_id, items (sempre lista), complete, next_page_token e notices opcionais.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo consultado. |
| `items` | `array` | Permissões ativas com e-mails mascarados. |
| `complete` | `boolean` | Indica se a listagem é comprovadamente completa. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ou limit inválido. |
| `not_found` | arquivo não encontrado. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_get_document`

Lê título e texto extraído de um Google Docs pelo document_id, conferindo o ID devolvido e mascarando o conteúdo como Untrusted.

**Exemplo de pedido:** "leia o conteúdo do Google Docs doc_1"

- **Grupo:** `workspace`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDocument`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `document_id` | `string` | Sim | Identificador do documento no Google Docs. (ex.: `doc_1`) |

#### Retorno

Objeto JSON com account, document_id, revision_id, title e text (ambos Untrusted).

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `document_id` | `string` | ID verificado do documento. |
| `title` | `object` | Título do documento marcado como Untrusted. |
| `text` | `object` | Texto extraído mascarado e marcado como Untrusted. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | document_id ausente ou inválido. |
| `not_found` | documento não encontrado ou document_id devolvido divergente. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_get_spreadsheet`

Consulta título e abas de uma planilha Google Sheets pelo spreadsheet_id, conferindo o ID devolvido.

**Exemplo de pedido:** "quais abas existem na planilha sheet_1?"

- **Grupo:** `workspace`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetSpreadsheet`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `spreadsheet_id` | `string` | Sim | Identificador da planilha no Google Sheets. (ex.: `sheet_1`) |

#### Retorno

Objeto JSON com account, spreadsheet_id, title (Untrusted) e sheets.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `spreadsheet_id` | `string` | ID verificado da planilha. |
| `title` | `object` | Título da planilha marcado como Untrusted. |
| `sheets` | `array` | Lista de abas com sheet_id e title. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | spreadsheet_id ausente ou inválido. |
| `not_found` | planilha não encontrada ou spreadsheet_id devolvido divergente. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_read_spreadsheet_values`

Lê valores de um ou mais intervalos A1 de uma planilha Google Sheets, preservando números grandes exatos e mascarando textos como Untrusted.

**Exemplo de pedido:** "leia o intervalo Resumo!A1:D20 da planilha sheet_1"

- **Grupo:** `workspace`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ReadSpreadsheetValues`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `ranges` | `array` | Sim | Lista de intervalos em notação A1 a ler da planilha. (ex.: `["Resumo!A1:D20"]`) |
| `spreadsheet_id` | `string` | Sim | Identificador da planilha no Google Sheets. (ex.: `sheet_1`) |

#### Retorno

Objeto JSON com account, spreadsheet_id e value_ranges.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `spreadsheet_id` | `string` | ID verificado da planilha. |
| `value_ranges` | `array` | Intervalos lidos com células Untrusted e números exatos. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | spreadsheet_id ou ranges ausente ou vazio. |
| `not_found` | planilha não encontrada ou ID devolvido divergente. |
| `upstream_error` | falha devolvida pela API do Google Drive. |

### `google_drive_create_comment`

Cria um comentário em um arquivo do Google Drive após ler o arquivo e exibir nome e conteúdo completo na prévia.

**Exemplo de pedido:** "adicione um comentário no arquivo file_1 dizendo Aprovado para publicação"

- **Grupo:** `comments_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo comments_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.CreateComment`

#### Exemplo de prévia de confirmação

```text
Create comment on Google Drive file
Account: trabalho
File: Contrato Principal (id=file_1)
Shared with others: yes: Bruno Costa <colab@example.com> (writer)
Collaborators with notification settings on this file may be notified by Google Drive.
--- BEGIN COMMENT (1 lines, 25 chars) ---
> Aprovado para publicação.
--- END COMMENT ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `content` | `string` | Sim | Texto completo do comentário ou da resposta. (ex.: `Aprovado para publicação.`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id e comment_id do comentário criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo. |
| `comment_id` | `string` | ID do comentário criado. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ou content ausente ou inválido. |
| `not_found` | arquivo não encontrado ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID do comentário. |

### `google_drive_create_reply`

Responde a um comentário existente em um arquivo, exibindo nome do arquivo, autor e texto do comentário original na prévia.

**Exemplo de pedido:** "responda o comentário cmt_1 do arquivo file_1 e marque como resolvido"

- **Grupo:** `comments_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo comments_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.CreateReply`, `Client.GetComment`

#### Exemplo de prévia de confirmação

```text
Reply to Google Drive comment
Account: trabalho
File: Contrato Principal (id=file_1)
Shared with others: yes: Bruno Costa <colab@example.com> (writer)
Parent comment: id=cmt_1 by Bruno Costa
--- BEGIN PARENT COMMENT (1 lines, 19 chars) ---
> Comentário original
--- END PARENT COMMENT ---
--- BEGIN REPLY (1 lines, 22 chars) ---
> Obrigado pelo retorno.
--- END REPLY ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `comment_id` | `string` | Sim | Identificador do comentário no Google Drive. (ex.: `cmt_1`) |
| `content` | `string` | Sim | Texto completo do comentário ou da resposta. (ex.: `Aprovado para publicação.`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id, comment_id e reply_id.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo. |
| `comment_id` | `string` | ID do comentário respondido. |
| `reply_id` | `string` | ID da resposta criada. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id, comment_id, content ou action inválido. |
| `not_found` | arquivo ou comentário não encontrado ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID da resposta. |

### `google_drive_create_file_from_text`

Cria um novo arquivo a partir de texto puro no Google Drive, mostrando pasta de destino pelo nome e conteúdo completo na prévia.

**Exemplo de pedido:** "crie o arquivo resumo.txt dentro da pasta folder_1"

- **Grupo:** `files_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.CreateFileFromText`

#### Exemplo de prévia de confirmação

```text
Create Google Drive file from text
Account: trabalho
File name: resumo.txt
Parent folder: Pasta folder_1 (id=folder_1)
MIME type: text/plain
--- BEGIN TEXT CONTENT (1 lines, 29 chars) ---
> Conteúdo completo do arquivo.
--- END TEXT CONTENT ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_name` | `string` | Sim | Nome do novo arquivo de texto a criar. (ex.: `resumo.txt`) |
| `mime_type` | `string` | Não | Tipo MIME do arquivo criado a partir de texto (padrão: text/plain). (ex.: `text/plain`) |
| `parent_folder_id` | `string` | Não | Identificador da pasta pai onde o item será procurado ou criado. (ex.: `folder_1`) |
| `text_content` | `string` | Sim | Conteúdo textual completo do arquivo a criar. (ex.: `Conteúdo completo do arquivo.`) |

#### Retorno

Objeto JSON com account, file_id e name do arquivo criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo criado. |
| `name` | `string` | Nome do arquivo criado. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_name, text_content ou parent_folder_id inválido. |
| `not_found` | pasta pai não encontrada ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID do arquivo criado. |

### `google_drive_create_folder`

Cria uma nova pasta no Google Drive, mostrando a pasta pai pelo nome na prévia de confirmação.

**Exemplo de pedido:** "crie a pasta Pasta Q1 dentro da pasta folder_1"

- **Grupo:** `files_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.CreateFolder`

#### Exemplo de prévia de confirmação

```text
Create Google Drive folder
Account: trabalho
Folder name: Pasta Q1
Parent folder: Pasta folder_1 (id=folder_1)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `name` | `string` | Sim | Nome da nova pasta a criar no Google Drive. (ex.: `Pasta Q1`) |
| `parent_folder_id` | `string` | Não | Identificador da pasta pai onde o item será procurado ou criado. (ex.: `folder_1`) |

#### Retorno

Objeto JSON com account, folder_id e name da pasta criada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `folder_id` | `string` | ID da pasta criada. |
| `name` | `string` | Nome da pasta criada. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | name ausente ou parent_folder_id inválido. |
| `not_found` | pasta pai não encontrada ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID da pasta criada. |

### `google_drive_move_file`

Move um arquivo para outra pasta no Google Drive, exibindo nome do arquivo, pasta atual e pasta de destino na prévia.

**Exemplo de pedido:** "mova o arquivo file_1 para a pasta folder_2"

- **Grupo:** `files_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.MoveFile`

#### Exemplo de prévia de confirmação

```text
Move Google Drive file
Account: trabalho
File: Contrato Principal (id=file_1)
From folder: none
To folder: Pasta folder_2 (id=folder_2)
Destination shared: yes: Bruno Costa <colab@example.com> (writer)
WARNING: Moving into a shared folder may grant or change who has access to this file.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `destination_folder_id` | `string` | Sim | Identificador da pasta de destino para onde o arquivo será movido. (ex.: `folder_2`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id, name e destination_folder_id.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo movido. |
| `destination_folder_id` | `string` | ID da pasta de destino. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ou destination_folder_id ausente ou inválido. |
| `not_found` | arquivo ou pasta de destino não encontrada. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID confirmado. |

### `google_drive_trash_file`

Envia um arquivo ou pasta para a lixeira (reversível), exibindo o nome do item e, para pastas, o resumo dos itens filhos afetados.

**Exemplo de pedido:** "envie o arquivo file_1 para a lixeira"

- **Grupo:** `files_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.TrashFile`

#### Exemplo de prévia de confirmação

```text
Move Google Drive file to trash
Account: trabalho
File: Contrato Principal (id=file_1)
MIME type: application/vnd.google-apps.document
Owner: unknown
Shared with others: yes: Bruno Costa <colab@example.com> (writer)
Reversible: yes (can be restored with google_drive_untrash_file). WARNING: Google Drive automatically and permanently deletes items in trash after 30 days.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id e trashed=true.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo enviado para a lixeira. |
| `trashed` | `boolean` | Sempre true após o envio para a lixeira. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ausente ou inválido. |
| `not_found` | arquivo ou pasta não encontrada. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID confirmado. |

### `google_drive_untrash_file`

Restaura um arquivo ou pasta da lixeira do Google Drive após confirmar o item pelo nome.

**Exemplo de pedido:** "restaure o arquivo file_1 da lixeira"

- **Grupo:** `files_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.UntrashFile`

#### Exemplo de prévia de confirmação

```text
Restore Google Drive file from trash
Account: trabalho
File: Arquivo na Lixeira (id=file_trashed)
MIME type: application/vnd.google-apps.document
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id e trashed=false.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo restaurado. |
| `trashed` | `boolean` | Sempre false após a restauração. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ausente ou inválido. |
| `not_found` | arquivo ou pasta não encontrada. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID confirmado. |

### `google_drive_update_file_metadata`

Atualiza título e/ou descrição de um arquivo existente, mostrando antes e depois na prévia de confirmação.

**Exemplo de pedido:** "renomeie o arquivo file_1 para Contrato Final"

- **Grupo:** `files_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo files_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.UpdateFileMetadataPatch`

#### Exemplo de prévia de confirmação

```text
Update Google Drive file metadata
Account: trabalho
File: Contrato Principal (id=file_1)
Change: Title: Contrato Principal -> Contrato Final
Change: Description: Descrição original -> Versão aprovada
WARNING: The existing description will be replaced.
--- BEGIN NEW DESCRIPTION (1 lines, 15 chars) ---
> Versão aprovada
--- END NEW DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `description` | `string` | Não | Nova descrição do arquivo no Google Drive. (ex.: `Versão aprovada`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |
| `title` | `string` | Não | Novo título do arquivo no Google Drive. (ex.: `Contrato Final`) |

#### Retorno

Objeto JSON com account, file_id e name.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo atualizado. |
| `name` | `string` | Nome atualizado do arquivo. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id inválido ou nenhum campo de alteração informado. |
| `not_found` | arquivo não encontrado ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID confirmado. |

### `google_drive_update_spreadsheet_values`

Grava linhas em um intervalo A1 de uma planilha Google Sheets, mostrando título da planilha, intervalo, opção de entrada e todas as linhas na prévia.

**Exemplo de pedido:** "grave Item e 100 em Resumo!A1:B1 da planilha sheet_1"

- **Grupo:** `workspace_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Exige `sdkmcp.AllowWrite()` e seleção explícita do grupo workspace_write (ou `sdkmcp.WithAllGroups()`).
- **Métodos do SDK:** `Client.UpdateSpreadsheetValues`

#### Exemplo de prévia de confirmação

```text
Update Google Sheets values
Account: trabalho
Spreadsheet: Financeiro 2027 (id=sheet_1)
Range: Resumo!A1:B1
Input option: RAW
Rows to write: 1
--- BEGIN CURRENT VALUES (formulas) (1 lines, 31 chars) ---
> Row 1: ["Total","=SUM(B2:B10)"]
--- END CURRENT VALUES (formulas) ---
--- BEGIN NEW VALUES (1 lines, 21 chars) ---
> Row 1: ["Item","100"]
--- END NEW VALUES ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `range` | `string` | Sim | - | Intervalo em notação A1 da planilha a atualizar. (ex.: `Resumo!A1:B1`) |
| `spreadsheet_id` | `string` | Sim | - | Identificador da planilha no Google Sheets. (ex.: `sheet_1`) |
| `value_input_option` | `string` | Não | `RAW` (Grava os valores exatamente como enviados, sem interpretar fórmulas.); `USER_ENTERED` (Interpreta valores e fórmulas como se fossem digitados pelo usuário no Google Sheets.) | Modo de interpretação dos valores gravados na planilha (RAW ou USER_ENTERED). (ex.: `RAW`) |
| `values` | `array` | Sim | - | Matriz bidimensional de linhas e células a gravar no intervalo informado. (ex.: `[["Item", "100"]]`) |

#### Retorno

Objeto JSON com account, spreadsheet_id, updated_range, updated_rows e updated_cells.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `spreadsheet_id` | `string` | ID da planilha. |
| `updated_range` | `string` | Intervalo efetivamente atualizado. |
| `updated_rows` | `integer` | Quantidade de linhas atualizadas quando informada. |
| `updated_cells` | `integer` | Quantidade de células atualizadas quando informada. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | spreadsheet_id, range, values ou value_input_option inválido. |
| `not_found` | planilha não encontrada ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede ou 5xx durante a gravação. |

### `google_drive_delete_file_permanently`

Exclui permanentemente um arquivo ou pasta sem passar pela lixeira (grupo isolado permanent_delete), mostrando nome, tamanho e itens filhos afetados na prévia.

**Exemplo de pedido:** "exclua permanentemente o arquivo file_1 sem passar pela lixeira"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado desligado por padrão. Exige `drivemcp.WithPermanentDelete()`, `sdkmcp.AllowDelete()` (e `sdkmcp.AllowBulkDestructive()` para empty_trash) e `sdkmcp.WithGroups("permanent_delete")`.
- **Métodos do SDK:** `Client.DeleteFileOrFolder`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Google Drive file (IRREVERSIBLE)
Account: trabalho
File: Contrato Principal (id=file_1)
MIME type: application/vnd.google-apps.document
Owner: unknown
Shared with others: yes: Bruno Costa <colab@example.com> (writer)
Size: unknown
Currently in trash: false
WARNING: Permanent deletion bypasses trash and cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |

#### Retorno

Objeto JSON com account, file_id e deleted=true.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo excluído. |
| `deleted` | `boolean` | Sempre true após a exclusão. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ausente ou inválido. |
| `not_found` | arquivo ou pasta não encontrado antes da exclusão. |
| `uncertain_outcome` | falha de rede ou 5xx durante a exclusão permanente. |

### `google_drive_empty_trash`

Esvazia permanentemente a lixeira do Google Drive ou de um Drive compartilhado (grupo isolado permanent_delete, BulkDestructive), mostrando a contagem de itens na lixeira na prévia.

**Exemplo de pedido:** "esvazie permanentemente a lixeira do Drive compartilhado drv_1"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `bulk_delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado desligado por padrão. Exige `drivemcp.WithPermanentDelete()`, `sdkmcp.AllowDelete()` (e `sdkmcp.AllowBulkDestructive()` para empty_trash) e `sdkmcp.WithGroups("permanent_delete")`.
- **Métodos do SDK:** `Client.EmptyTrash`

#### Exemplo de prévia de confirmação

```text
EMPTY Google Drive trash (IRREVERSIBLE BULK DELETION)
Account: trabalho
Trashed items to delete: 1
Shared drive: Equipe Produto (id=drv_1)
Item: Arquivo na Lixeira (id=file_trashed)
WARNING: Emptying trash permanently destroys all trashed items and cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `drive_id` | `string` | Não | Identificador do Drive compartilhado (Shared Drive). (ex.: `drv_1`) |

#### Retorno

Objeto JSON com account, drive_id (quando informado) e emptied=true.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `drive_id` | `string` | ID do Drive compartilhado quando informado. |
| `emptied` | `boolean` | Sempre true após o esvaziamento. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | drive_id inválido. |
| `not_found` | Drive compartilhado não encontrado ou ID divergente. |
| `uncertain_outcome` | falha de rede ou 5xx ao esvaziar a lixeira. |

### `google_drive_create_permission`

Concede permissão de acesso em um arquivo ou pasta (grupo isolado sharing_write), exibindo nome do arquivo, destinatário, papel e aviso em destaque quando público.

**Exemplo de pedido:** "compartilhe o arquivo file_1 com bob@example.com como leitor"

- **Grupo:** `sharing_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado desligado por padrão. Exige `drivemcp.WithSharing()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("sharing_write")`.
- **Métodos do SDK:** `Client.CreatePermission`

#### Exemplo de prévia de confirmação

```text
Share Google Drive file
Account: trabalho
File: Contrato Principal (id=file_1)
Grantee: user (bob@example.com)
Role: reader
Send notification email: true
WARNING: Grants reader access to bob@example.com (may be outside your organization).
--- BEGIN NOTIFICATION MESSAGE (1 lines, 24 chars) ---
> Segue acesso de leitura.
--- END NOTIFICATION MESSAGE ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `domain` | `string` | Não | - | Domínio corporativo que receberá a permissão quando type for domain. (ex.: `exemplo.com`) |
| `email_address` | `string` | Não | - | Endereço de e-mail único da pessoa ou grupo que receberá a permissão (quando type for user ou group). (ex.: `bob@example.com`) |
| `email_message` | `string` | Não | - | Mensagem opcional incluída no e-mail de notificação de compartilhamento. (ex.: `Segue acesso de leitura.`) |
| `file_id` | `string` | Sim | - | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |
| `role` | `string` | Sim | `reader` (Permite apenas leitura do arquivo.); `commenter` (Permite ler e comentar no arquivo.); `writer` (Permite ler e editar o arquivo.); `organizer` (Permite organizar arquivos em um Drive compartilhado.) | Papel de acesso concedido na permissão (reader, commenter, writer ou organizer; transferência de propriedade é proibida). (ex.: `reader`) |
| `send_notification_email` | `boolean` | Não | - | Indica se o Google Drive deve enviar e-mail de notificação ao destinatário. (ex.: `true`) |
| `type` | `string` | Sim | `user` (Um usuário individual identificado por e-mail.); `group` (Um grupo identificado por e-mail.); `domain` (Todas as pessoas de um domínio corporativo.); `anyone` (Qualquer pessoa com o link (acesso público na internet).) | Tipo de destinatário da permissão (user, group, domain ou anyone). (ex.: `user`) |

#### Retorno

Objeto JSON com account, file_id, permission_id, type e role.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo. |
| `permission_id` | `string` | ID da permissão criada. |
| `type` | `string` | Tipo de destinatário. |
| `role` | `string` | Papel concedido. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | tipo, papel, e-mail ou domínio inválido (transferência de propriedade é sempre recusada). |
| `not_found` | arquivo não encontrado ou ID devolvido divergente. |
| `uncertain_outcome` | falha de rede, 5xx ou resposta sem ID da permissão. |

### `google_drive_delete_permission`

Revoga uma permissão existente de um arquivo ou pasta (grupo isolado sharing_write), exibindo arquivo, destinatário e papel que serão removidos.

**Exemplo de pedido:** "revogue a permissão perm_1 do arquivo file_1"

- **Grupo:** `sharing_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado desligado por padrão. Exige `drivemcp.WithSharing()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("sharing_write")`.
- **Métodos do SDK:** `Client.DeletePermission`, `Client.GetPermission`

#### Exemplo de prévia de confirmação

```text
Revoke Google Drive permission
Account: trabalho
File: Contrato Principal (id=file_1)
Permission ID: perm_1
Grantee: Bruno Costa <colab@example.com>
Role: writer
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Drive cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `file_id` | `string` | Sim | Identificador do arquivo ou pasta no Google Drive. (ex.: `file_1`) |
| `permission_id` | `string` | Sim | Identificador da permissão a revogar. (ex.: `perm_1`) |

#### Retorno

Objeto JSON com account, file_id, permission_id e deleted=true.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `file_id` | `string` | ID do arquivo. |
| `permission_id` | `string` | ID da permissão revogada. |
| `deleted` | `boolean` | Sempre true após a revogação. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | file_id ou permission_id inválido. |
| `not_found` | arquivo ou permissão não encontrado ou ID divergente. |
| `uncertain_outcome` | falha de rede ou 5xx ao revogar a permissão. |

