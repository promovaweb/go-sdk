# Ferramentas MCP do LinkedIn pelo Composio

Referência completa das ferramentas MCP para consulta de perfis, empresas, estatísticas, publicações, reações e ações protegidas por confirmação no LinkedIn via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista as contas LinkedIn cadastradas para o usuário autenticado e consulta o perfil conectado. |
| `analytics` | Não | Sim | habilitado por padrão | Consulta estatísticas agregadas de visualizações de Company Page e engajamento de publicações. |
| `organizations` | Não | Sim | habilitado por padrão | Lista organizações administradas pela conta conectada e consulta o tamanho da rede de seguidores. |
| `people` | Não | Sim | habilitado por padrão | Consulta o perfil de uma pessoa no LinkedIn por identificador ou URN com verificação do URN devolvido. |
| `posts` | Não | Sim | habilitado por padrão | Lê o conteúdo de publicações por URN com verificação de identidade e lista reações com paginação fiel. |
| `permanent_delete` | Sim | Não | `linkedinmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")` | Grupo isolado para exclusão permanente de publicações e comentários, lendo o conteúdo real na API antes de confirmar. |
| `publish` | Sim | Não | `linkedinmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")` | Grupo isolado para publicar posts, artigos/URLs e comentários no LinkedIn com prévia completa, verificação de papel em empresa, menções e aviso de visibilidade pública. |

## Sumário

### `accounts` (perfil padrão)

- [`linkedin_get_profile`](#linkedin_get_profile): Consulta o perfil do membro autenticado no LinkedIn pela conta escolhida.
- [`linkedin_list_accounts`](#linkedin_list_accounts): Lista os apelidos e rótulos das contas LinkedIn cadastradas para o usuário autenticado, sem expor credenciais.

### `analytics` (perfil padrão)

- [`linkedin_get_org_page_stats`](#linkedin_get_org_page_stats): Consulta estatísticas de visualizações de uma Company Page no LinkedIn.
- [`linkedin_get_share_stats`](#linkedin_get_share_stats): Consulta estatísticas de engajamento e compartilhamentos de uma organização no LinkedIn.

### `organizations` (perfil padrão)

- [`linkedin_get_company_info`](#linkedin_get_company_info): Lista as organizações do LinkedIn administradas pela conta conectada com papéis, estados e paginação fiel.
- [`linkedin_get_network_size`](#linkedin_get_network_size): Consulta o tamanho da rede de seguidores de primeiro grau de uma organização no LinkedIn.

### `people` (perfil padrão)

- [`linkedin_get_person`](#linkedin_get_person): Consulta o perfil de uma pessoa no LinkedIn pelo identificador ou URN com verificação de URN e conteúdo marcado como Untrusted.

### `posts` (perfil padrão)

- [`linkedin_get_post`](#linkedin_get_post): Lê o conteúdo de uma publicação do LinkedIn pelo URN conferindo o identificador devolvido e marcando textos externos como Untrusted.
- [`linkedin_list_reactions`](#linkedin_list_reactions): Lista as reações de uma publicação, compartilhamento ou comentário no LinkedIn com paginação fiel por offset.

### `permanent_delete` (isolado)

- [`linkedin_delete_comment`](#linkedin_delete_comment): Exclui permanentemente um comentário do LinkedIn somente após ler o texto real do comentário na API e confirmar com a pessoa.
- [`linkedin_delete_post`](#linkedin_delete_post): Exclui permanentemente uma publicação do LinkedIn após ler o conteúdo real na API e exibir na prévia tudo o que será perdido.

### `publish` (isolado)

- [`linkedin_create_article_share`](#linkedin_create_article_share): Compartilha um artigo ou link público https:// no LinkedIn como perfil pessoal ou Company Page, após confirmação com nome do publicador, URL, título, visibilidade, menções e texto integral.
- [`linkedin_create_comment`](#linkedin_create_comment): Publica um comentário em uma publicação existente do LinkedIn após ler o post alvo e confirmar quem comenta, menções e texto integral.
- [`linkedin_create_post`](#linkedin_create_post): Publica um post de texto no LinkedIn em nome de um perfil pessoal ou Company Page após confirmar publicador pelo nome, visibilidade, menções e texto completo.

## Ferramentas

### `linkedin_get_profile`

Consulta o perfil do membro autenticado no LinkedIn pela conta escolhida.

**Exemplo de pedido:** "qual perfil do LinkedIn está conectado na minha conta?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMyInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |

#### Retorno

Dados do perfil autenticado com campos externos marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `hidden_removed` | `integer` | Quantidade de caracteres Unicode invisíveis removidos. |
| `security_warnings` | `array` | Avisos de sanitização gerados durante a leitura. |

### `linkedin_list_accounts`

Lista os apelidos e rótulos das contas LinkedIn cadastradas para o usuário autenticado, sem expor credenciais.

**Exemplo de pedido:** "quais contas do LinkedIn estão configuradas?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas cadastradas para o usuário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `count` | `integer` | Quantidade de contas cadastradas. |
| `items` | `array` | Lista de contas com apelido e rótulo opcional (sempre [] quando vazia). |

### `linkedin_get_org_page_stats`

Consulta estatísticas de visualizações de uma Company Page no LinkedIn.

**Exemplo de pedido:** "mostre as estatísticas da página da organização urn:li:organization:99001"

- **Grupo:** `analytics`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetOrgPageStats`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `organization` | `string` | Sim | URN da organização no LinkedIn (urn:li:organization:...). (ex.: `urn:li:organization:99001`) |
| `time_granularity_type` | `string` | Não | Granularidade temporal opcional das estatísticas (DAY ou MONTH). (ex.: `MONTH`) |
| `time_range_end` | `integer` | Não | Timestamp final inclusivo opcional em milissegundos desde a época Unix. (ex.: `1735689600000`) |
| `time_range_start` | `integer` | Não | Timestamp inicial exclusivo opcional em milissegundos desde a época Unix. (ex.: `1704067200000`) |

#### Retorno

Métricas agregadas de visualizações da página organizacional.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `count` | `integer` | Quantidade de registros de estatísticas devolvidos. |
| `items` | `array` | Lista de métricas da página (sempre [] quando vazia). |
| `organization` | `string` | URN verificado da organização. |

### `linkedin_get_share_stats`

Consulta estatísticas de engajamento e compartilhamentos de uma organização no LinkedIn.

**Exemplo de pedido:** "mostre o engajamento das publicações da organização urn:li:organization:99001"

- **Grupo:** `analytics`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetShareStats`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `organizational_entity` | `string` | Sim | URN da organização para consulta de estatísticas de publicações. (ex.: `urn:li:organization:99001`) |
| `time_intervals` | `string` | Não | Filtro opcional timeIntervals no formato RestLi 2.0. (ex.: `(timeGranularityType:MONTH)`) |

#### Retorno

Métricas agregadas de compartilhamentos e engajamento.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `count` | `integer` | Quantidade de registros de métricas devolvidos. |
| `items` | `array` | Lista de métricas de engajamento (sempre [] quando vazia). |
| `organizational_entity` | `string` | URN verificado da organização. |

### `linkedin_get_company_info`

Lista as organizações do LinkedIn administradas pela conta conectada com papéis, estados e paginação fiel.

**Exemplo de pedido:** "quais páginas de empresa do LinkedIn eu administro?"

- **Grupo:** `organizations`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetCompanyInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `count` | `integer` | Não | Quantidade máxima de itens devolvidos por página (de 1 a 50; padrão 20). (ex.: `20`) |
| `role` | `string` | Não | Filtro opcional de papel administrativo na organização (por exemplo, ADMINISTRATOR ou CONTENT_ADMIN). (ex.: `ADMINISTRATOR`) |
| `start` | `integer` | Não | Deslocamento inicial da paginação por offset (maior ou igual a 0). (ex.: `0`) |
| `state` | `string` | Não | Filtro opcional do estado do papel administrativo (por exemplo, APPROVED). (ex.: `APPROVED`) |

#### Retorno

Organizações administradas e metadados de paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `complete` | `boolean` | Indica se a listagem retornou todos os registros disponíveis. |
| `count` | `integer` | Quantidade de organizações devolvidas nesta página. |
| `hidden_removed` | `integer` | Quantidade de caracteres Unicode invisíveis removidos. |
| `items` | `array` | Lista de organizações administradas (sempre [] quando vazia). |
| `security_warnings` | `array` | Avisos de sanitização gerados durante a leitura. |

### `linkedin_get_network_size`

Consulta o tamanho da rede de seguidores de primeiro grau de uma organização no LinkedIn.

**Exemplo de pedido:** "quantos seguidores a organização 99001 tem no LinkedIn?"

- **Grupo:** `organizations`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetNetworkSize`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `edge_type` | `string` | Não | Tipo opcional de relacionamento de rede na organização (por exemplo, CompanyFollowedByMember). (ex.: `CompanyFollowedByMember`) |
| `organization_id` | `string` | Sim | Identificador numérico ou URN da organização no LinkedIn. (ex.: `99001`) |

#### Retorno

Identificador da organização e contagem de seguidores.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `first_degree_size` | `integer` | Quantidade de seguidores de primeiro grau, quando devolvida pela API. |
| `organization_id` | `string` | Identificador verificado da organização. |

### `linkedin_get_person`

Consulta o perfil de uma pessoa no LinkedIn pelo identificador ou URN com verificação de URN e conteúdo marcado como Untrusted.

**Exemplo de pedido:** "busque o perfil da pessoa abc123 no LinkedIn"

- **Grupo:** `people`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPerson`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `person_id` | `string` | Sim | Identificador ou URN da pessoa no LinkedIn (urn:li:person:...). (ex.: `abc123`) |

#### Retorno

Dados do perfil da pessoa marcada como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `hidden_removed` | `integer` | Quantidade de caracteres Unicode invisíveis removidos. |
| `person_id` | `string` | Identificador ou URN verificado da pessoa. |
| `security_warnings` | `array` | Avisos de sanitização gerados durante a leitura. |

### `linkedin_get_post`

Lê o conteúdo de uma publicação do LinkedIn pelo URN conferindo o identificador devolvido e marcando textos externos como Untrusted.

**Exemplo de pedido:** "leia o conteúdo do post urn:li:ugcPost:555"

- **Grupo:** `posts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPostContent`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `post_id` | `string` | Sim | URN da publicação no LinkedIn (urn:li:ugcPost:... ou urn:li:share:...). (ex.: `urn:li:ugcPost:555`) |

#### Retorno

Metadados e conteúdo sanitizado da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `author` | `string` | URN do autor da publicação. |
| `hidden_removed` | `integer` | Quantidade de caracteres Unicode invisíveis removidos. |
| `post_id` | `string` | URN verificado da publicação. |
| `security_warnings` | `array` | Avisos de sanitização gerados durante a leitura. |

### `linkedin_list_reactions`

Lista as reações de uma publicação, compartilhamento ou comentário no LinkedIn com paginação fiel por offset.

**Exemplo de pedido:** "liste as reações do post urn:li:ugcPost:555"

- **Grupo:** `posts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListReactions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `count` | `integer` | Não | Quantidade máxima de itens devolvidos por página (de 1 a 50; padrão 20). (ex.: `20`) |
| `entity` | `string` | Sim | URN da publicação, compartilhamento ou comentário alvo no LinkedIn. (ex.: `urn:li:ugcPost:555`) |
| `sort` | `string` | Não | Ordenação opcional das reações (RELEVANCE ou CHRONOLOGICAL). (ex.: `CHRONOLOGICAL`) |
| `start` | `integer` | Não | Deslocamento inicial da paginação por offset (maior ou igual a 0). (ex.: `0`) |

#### Retorno

Reações encontradas e estado fiel da paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `complete` | `boolean` | Indica se a listagem retornou todas as reações disponíveis. |
| `count` | `integer` | Quantidade de reações devolvidas nesta página. |
| `entity` | `string` | URN da entidade consultada. |
| `items` | `array` | Lista de reações (sempre [] quando vazia). |

### `linkedin_delete_comment`

Exclui permanentemente um comentário do LinkedIn somente após ler o texto real do comentário na API e confirmar com a pessoa.

**Exemplo de pedido:** "exclua permanentemente o comentário cmt_1 do post urn:li:ugcPost:555"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `linkedinmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.DeleteComment`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE LinkedIn comment "cmt_1" on post "urn:li:ugcPost:555" on account "pessoal" ("LinkedIn Pessoal")
WARNING: Permanent deletion cannot be undone.
Comment author: "Bob Costa"
--- BEGIN COMMENT CONTENT TO BE LOST (1 lines, 30 chars) ---
> Real comment from LinkedIn API
--- END COMMENT CONTENT TO BE LOST ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `actor` | `string` | Não | URN do perfil ou da empresa que executa a ação (urn:li:person:... ou urn:li:organization:...). (ex.: `urn:li:person:abc123`) |
| `comment_id` | `string` | Sim | Identificador do comentário no LinkedIn. (ex.: `cmt_1`) |
| `entity_urn` | `string` | Sim | URN da publicação ou entidade que contém o comentário no LinkedIn. (ex.: `urn:li:ugcPost:555`) |

#### Retorno

Confirmação da exclusão permanente do comentário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `comment_id` | `string` | Identificador do comentário removido. |
| `entity_urn` | `string` | URN da publicação onde o comentário estava. |
| `status` | `string` | Estado da operação (permanently_deleted). |

### `linkedin_delete_post`

Exclui permanentemente uma publicação do LinkedIn após ler o conteúdo real na API e exibir na prévia tudo o que será perdido.

**Exemplo de pedido:** "exclua permanentemente o post urn:li:ugcPost:555"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `linkedinmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.DeletePost`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE LinkedIn post "urn:li:ugcPost:555" on account "pessoal" ("LinkedIn Pessoal")
WARNING: Permanent deletion cannot be undone; the post and its comments/reactions will be lost.
Author: "urn:li:person:abc123"
--- BEGIN POST CONTENT TO BE LOST (1 lines, 24 chars) ---
> Launch update [REDACTED]
--- END POST CONTENT TO BE LOST ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `post_urn` | `string` | Sim | URN da publicação alvo no LinkedIn (urn:li:ugcPost:... ou urn:li:share:...). (ex.: `urn:li:ugcPost:555`) |

#### Retorno

Confirmação da exclusão permanente da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `post_urn` | `string` | URN da publicação removida. |
| `status` | `string` | Estado da operação (permanently_deleted). |

### `linkedin_create_article_share`

Compartilha um artigo ou link público https:// no LinkedIn como perfil pessoal ou Company Page, após confirmação com nome do publicador, URL, título, visibilidade, menções e texto integral.

**Exemplo de pedido:** "compartilhe o artigo https://promovaweb.com/artigo no meu LinkedIn pessoal"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `linkedinmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.CreateArticleShare`

#### Exemplo de prévia de confirmação

```text
PUBLISH LinkedIn article share on account "pessoal" ("LinkedIn Pessoal")
WARNING: This article share will be publicly visible to external people on LinkedIn (visibility: PUBLIC).
Publisher: Member "Alice Silva" ("urn:li:person:abc123")
URL: "https://promovaweb.com/artigo" | Title: "Guia prático de integrações em Go"
Visibility: PUBLIC | Length: 45/3000 characters
--- BEGIN COMMENTARY (1 lines, 45 chars) ---
> Compartilhando nosso guia técnico atualizado.
--- END COMMENTARY ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `author` | `string` | Sim | - | URN do perfil pessoal ou da Company Page publicadora (urn:li:person:... ou urn:li:organization:...). (ex.: `urn:li:organization:99001`) |
| `commentary` | `string` | Sim | - | Texto completo da publicação no LinkedIn (até 3000 caracteres Unicode). (ex.: `Lançamos hoje a nova versão da integração em Go.`) |
| `title` | `string` | Não | - | Título de exibição opcional para o artigo ou link compartilhado. (ex.: `Guia prático de integrações em Go`) |
| `url` | `string` | Sim | - | Endereço público https:// do artigo ou página a compartilhar. (ex.: `https://promovaweb.com/artigo`) |
| `visibility` | `string` | Não | `PUBLIC` (Pública na internet, visível para qualquer pessoa dentro ou fora do LinkedIn.); `CONNECTIONS` (Visível apenas para conexões de primeiro grau do autor.) | Nível de visibilidade da publicação no LinkedIn (PUBLIC ou CONNECTIONS). (ex.: `PUBLIC`) |

#### Retorno

URN do compartilhamento criado e estado da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `author` | `string` | URN do autor publicador. |
| `share_urn` | `string` | URN do compartilhamento criado no LinkedIn. |
| `status` | `string` | Estado da operação (published). |
| `url` | `string` | Endereço público compartilhado. |
| `visibility` | `string` | Visibilidade aplicada à publicação. |

### `linkedin_create_comment`

Publica um comentário em uma publicação existente do LinkedIn após ler o post alvo e confirmar quem comenta, menções e texto integral.

**Exemplo de pedido:** "comente no post urn:li:ugcPost:555 elogiando a observabilidade"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `linkedinmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.CreateComment`

#### Exemplo de prévia de confirmação

```text
PUBLISH LinkedIn comment on post "urn:li:ugcPost:555" on account "pessoal" ("LinkedIn Pessoal")
WARNING: This comment will be publicly visible to external people on LinkedIn.
Commenter: Member "Alice Silva" ("urn:li:person:abc123")
Length: 38/1250 characters
--- BEGIN TARGET POST (1 lines, 24 chars) ---
> Launch update [REDACTED]
--- END TARGET POST ---
--- BEGIN COMMENT TEXT (1 lines, 38 chars) ---
> Excelente ponto sobre observabilidade!
--- END COMMENT TEXT ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `actor` | `string` | Sim | URN do perfil ou da empresa que executa a ação (urn:li:person:... ou urn:li:organization:...). (ex.: `urn:li:person:abc123`) |
| `message` | `string` | Sim | Texto completo do comentário (até 1250 caracteres Unicode). (ex.: `Excelente ponto sobre observabilidade!`) |
| `parent_comment` | `string` | Não | URN opcional do comentário pai ao responder a um comentário existente. (ex.: `urn:li:comment:444`) |
| `post_urn` | `string` | Sim | URN da publicação alvo no LinkedIn (urn:li:ugcPost:... ou urn:li:share:...). (ex.: `urn:li:ugcPost:555`) |

#### Retorno

Identificador do comentário criado e estado da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `actor` | `string` | URN de quem comentou. |
| `comment_id` | `string` | Identificador do comentário criado. |
| `post_urn` | `string` | URN da publicação comentada. |
| `status` | `string` | Estado da operação (published). |

### `linkedin_create_post`

Publica um post de texto no LinkedIn em nome de um perfil pessoal ou Company Page após confirmar publicador pelo nome, visibilidade, menções e texto completo.

**Exemplo de pedido:** "publique um post na página da empresa urn:li:organization:99001 anunciando a nova versão"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `linkedinmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.CreatePost`

#### Exemplo de prévia de confirmação

```text
PUBLISH LinkedIn post on account "pessoal" ("LinkedIn Pessoal")
WARNING: This post will be publicly visible to external people on LinkedIn (visibility: PUBLIC).
Publisher: Organization "Acme Tech" ("urn:li:organization:99001", role=ADMINISTRATOR)
Visibility: PUBLIC | Length: 86/3000 characters
WARNING: Commentary contains unescaped LinkedIn little text reserved characters (@ [ ] ( )). LinkedIn may treat them as formatting; the text will be sent as written.
Mentions (will be notified): "Bob Costa" ("urn:li:person:bob99")
--- BEGIN POST TEXT (1 lines, 86 chars) ---
> Lançamos hoje a nova versão da integração em Go com @[Bob Costa](urn:li:person:bob99).
--- END POST TEXT ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta LinkedIn cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `author` | `string` | Sim | - | URN do perfil pessoal ou da Company Page publicadora (urn:li:person:... ou urn:li:organization:...). (ex.: `urn:li:organization:99001`) |
| `commentary` | `string` | Sim | - | Texto completo da publicação no LinkedIn (até 3000 caracteres Unicode). (ex.: `Lançamos hoje a nova versão da integração em Go.`) |
| `visibility` | `string` | Não | `PUBLIC` (Pública na internet, visível para qualquer pessoa dentro ou fora do LinkedIn.); `CONNECTIONS` (Visível apenas para conexões de primeiro grau do autor.); `LOGGED_IN` (Visível para qualquer pessoa conectada no LinkedIn.) | Nível de visibilidade da publicação no LinkedIn (PUBLIC, CONNECTIONS ou LOGGED_IN). (ex.: `PUBLIC`) |

#### Retorno

URN da publicação criada e estado da operação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta LinkedIn. |
| `author` | `string` | URN do autor publicador. |
| `post_urn` | `string` | URN da publicação criada no LinkedIn. |
| `status` | `string` | Estado da operação (published). |
| `visibility` | `string` | Visibilidade aplicada à publicação. |

