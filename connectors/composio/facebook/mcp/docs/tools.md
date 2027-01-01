# Ferramentas MCP do Facebook pelo Composio

Referência completa das ferramentas MCP para consulta de Páginas do Facebook, publicações, comentários, métricas, Messenger e ações protegidas por confirmação via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista contas Facebook cadastradas para o usuário autenticado e consulta o perfil conectado. |
| `comments` | Não | Sim | habilitado por padrão | Lista comentários públicos de uma publicação ou comentário com marcação Untrusted. |
| `insights` | Não | Sim | habilitado por padrão | Consulta métricas agregadas de desempenho da Página e de publicações individuais. |
| `messenger_read` | Não | Sim | habilitado por padrão | Lista conversas recentes do Messenger da Página e lê mensagens de uma conversa com marcação Untrusted. |
| `pages` | Não | Sim | habilitado por padrão | Lista Páginas do Facebook gerenciadas sem nunca expor Page access tokens e consulta detalhes de uma Página. |
| `posts` | Não | Sim | habilitado por padrão | Lista publicações publicadas e agendadas da Página e lê uma publicação específica conferindo o ID retornado. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita comum sob confirmação: editar publicação, reagendar publicação agendada, comentar e editar comentário com nome da Página, antes/depois e aviso de visibilidade pública. |
| `delete` | Sim | Não | `facebookmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")` | Grupo isolado para exclusão permanente de publicações e comentários da Página, exibindo na prévia o conteúdo e a quantidade de comentários ou respostas que serão perdidos. |
| `messenger` | Sim | Não | `facebookmcp.WithMessenger()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messenger")` | Grupo isolado para enviar mensagens privadas pelo Messenger da Página a pessoas externas, exigindo confirmação com nome da Página, nome do destinatário e texto integral. |
| `publish` | Sim | Não | `facebookmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")` | Grupo isolado para publicar posts de texto/link, posts com foto por URL https:// e posts agendados na Página, com aviso em destaque de visibilidade pública na internet. |

## Sumário

### `accounts` (perfil padrão)

- [`facebook_get_current_user`](#facebook_get_current_user): Consulta o perfil básico do usuário Facebook conectado na conta cadastrada.
- [`facebook_list_accounts`](#facebook_list_accounts): Lista os apelidos e rótulos das contas Facebook cadastradas para o usuário autenticado, sem expor chaves ou identificadores internos.

### `comments` (perfil padrão)

- [`facebook_list_comments`](#facebook_list_comments): Lista comentários públicos de uma publicação ou de um comentário pai.

### `insights` (perfil padrão)

- [`facebook_get_page_insights`](#facebook_get_page_insights): Consulta métricas agregadas de desempenho de uma Página do Facebook.
- [`facebook_get_post_insights`](#facebook_get_post_insights): Consulta métricas agregadas de desempenho de uma publicação específica.

### `messenger_read` (perfil padrão)

- [`facebook_get_conversation_messages`](#facebook_get_conversation_messages): Lê as mensagens de uma conversa específica do Messenger da Página, conferindo o conversation_id quando retornado e mascarando tokens.
- [`facebook_list_conversations`](#facebook_list_conversations): Lista conversas recentes do Messenger de uma Página do Facebook.

### `pages` (perfil padrão)

- [`facebook_get_page_details`](#facebook_get_page_details): Lê os detalhes de uma Página do Facebook específica conferindo que o ID retornado corresponde ao page_id solicitado e sem expor Page access tokens.
- [`facebook_list_pages`](#facebook_list_pages): Lista Páginas do Facebook gerenciadas pela conta conectada sem nunca expor Page access tokens.

### `posts` (perfil padrão)

- [`facebook_get_post`](#facebook_get_post): Lê uma publicação específica do Facebook conferindo que o ID devolvido corresponde ao post_id solicitado.
- [`facebook_list_page_posts`](#facebook_list_page_posts): Lista publicações recentes de uma Página do Facebook com textos marcados como Untrusted e paginação fiel.
- [`facebook_list_scheduled_posts`](#facebook_list_scheduled_posts): Lista publicações agendadas de uma Página do Facebook.

### `write`

- [`facebook_create_comment`](#facebook_create_comment): Publica um comentário público em uma publicação ou responde a um comentário existente após confirmação com o nome da Página e o texto completo.
- [`facebook_reschedule_post`](#facebook_reschedule_post): Reagenda uma publicação agendada da Página para um novo horário dentro da janela aceita pela Meta (10 minutos a 6 meses), exibindo horário anterior e novo na prévia.
- [`facebook_update_comment`](#facebook_update_comment): Edita o texto ou a visibilidade de um comentário existente na Página, exibindo autor, texto anterior e novo texto na prévia.
- [`facebook_update_post`](#facebook_update_post): Edita o texto de uma publicação existente na Página após confirmação humana exibindo o nome da Página, o texto anterior, o novo texto e o aviso de visibilidade pública.

### `delete` (isolado)

- [`facebook_delete_comment`](#facebook_delete_comment): Apaga permanentemente um comentário da Página e todas as suas respostas após confirmação mostrando o autor e o conteúdo que serão perdidos.
- [`facebook_delete_post`](#facebook_delete_post): Apaga permanentemente uma publicação da Página e todos os seus comentários e reações após confirmação mostrando o conteúdo que será perdido.

### `messenger` (isolado)

- [`facebook_send_message`](#facebook_send_message): Envia uma mensagem privada pelo Messenger da Página para uma pessoa externa após confirmação mostrando nome da Página, nome do destinatário, aviso de contato externo e texto integral.

### `publish` (isolado)

- [`facebook_publish_photo_post`](#facebook_publish_photo_post): Publica imediatamente um post público com foto a partir de uma URL https:// em uma Página do Facebook após confirmação explícita.
- [`facebook_publish_post`](#facebook_publish_post): Publica imediatamente um post público de texto (e link https:// opcional) em uma Página do Facebook após confirmação explícita com nome da Página, corpo integral e aviso de visibilidade pública.
- [`facebook_publish_scheduled_post`](#facebook_publish_scheduled_post): Agenda uma publicação pública em uma Página do Facebook para um horário futuro dentro da janela aceita pela Meta (10 minutos a 6 meses).

## Ferramentas

### `facebook_get_current_user`

Consulta o perfil básico do usuário Facebook conectado na conta cadastrada.

**Exemplo de pedido:** "quem está conectado na minha conta do Facebook?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetCurrentUser`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |

#### Retorno

Dados básicos do usuário conectado com campos externos marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `user_id` | `string` | ID do usuário retornado pelo Facebook. |
| `name` | `object` | Nome do usuário marcado como Untrusted. |
| `email` | `object` | E-mail do usuário marcado como Untrusted, quando retornado. |

### `facebook_list_accounts`

Lista os apelidos e rótulos das contas Facebook cadastradas para o usuário autenticado, sem expor chaves ou identificadores internos.

**Exemplo de pedido:** "quais contas do Facebook estão conectadas para mim?"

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
| `accounts` | `array` | Contas registradas para o usuário. |
| `count` | `integer` | Quantidade de contas disponíveis. |

### `facebook_list_comments`

Lista comentários públicos de uma publicação ou de um comentário pai.

**Exemplo de pedido:** "liste os comentários do post 12345_1"

- **Grupo:** `comments`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetComments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cursor_page_2`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `filter` | `string` | Não | Filtro opcional de comentários (por exemplo, stream ou toplevel). (ex.: `toplevel`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página. (ex.: `20`) |
| `object_id` | `string` | Sim | Identificador da publicação ou do comentário pai no Facebook. (ex.: `12345_1`) |
| `order` | `string` | Não | Ordenação opcional dos comentários (por exemplo, chronological ou reverse_chronological). (ex.: `reverse_chronological`) |
| `page_id` | `string` | Não | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Lista paginada de comentários marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `object_id` | `string` | ID do post ou comentário pai consultado. |
| `comments` | `array` | Comentários encontrados. |
| `complete` | `boolean` | Indica se todos os comentários foram devolvidos. |

### `facebook_get_page_insights`

Consulta métricas agregadas de desempenho de uma Página do Facebook.

**Exemplo de pedido:** "mostre as métricas recentes da Página 12345"

- **Grupo:** `insights`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPageInsights`, `Client.PageMetricsSummary`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `metrics` | `string` | Não | Lista de métricas da Graph API separadas por vírgula. (ex.: `page_impressions,page_engaged_users`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `period` | `string` | Não | Período de agregação das métricas (por exemplo, day, week, days_28 ou lifetime). (ex.: `day`) |
| `since` | `string` | Não | Data ou timestamp inicial do filtro de período. (ex.: `2027-01-01`) |
| `until` | `string` | Não | Data ou timestamp final do filtro de período. (ex.: `2027-01-31`) |

#### Retorno

Séries de métricas da Página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `page_id` | `string` | ID da Página. |
| `metrics` | `array` | Métricas devolvidas pelo Facebook. |

### `facebook_get_post_insights`

Consulta métricas agregadas de desempenho de uma publicação específica.

**Exemplo de pedido:** "mostre as métricas do post 12345_1"

- **Grupo:** `insights`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPostInsights`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `metrics` | `string` | Não | Lista de métricas da Graph API separadas por vírgula. (ex.: `page_impressions,page_engaged_users`) |
| `page_id` | `string` | Não | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `period` | `string` | Não | Período de agregação das métricas (por exemplo, day, week, days_28 ou lifetime). (ex.: `day`) |
| `post_id` | `string` | Sim | Identificador da publicação na Página do Facebook. (ex.: `12345_1`) |

#### Retorno

Séries de métricas da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID da publicação. |
| `metrics` | `array` | Métricas devolvidas pelo Facebook. |

### `facebook_get_conversation_messages`

Lê as mensagens de uma conversa específica do Messenger da Página, conferindo o conversation_id quando retornado e mascarando tokens.

**Exemplo de pedido:** "leia as mensagens da conversa t_9001 na Página 12345"

- **Grupo:** `messenger_read`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetConversationMessages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cursor_page_2`) |
| `conversation_id` | `string` | Sim | Identificador da conversa do Messenger na Página. (ex.: `t_9001`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página. (ex.: `20`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Mensagens da conversa marcadas como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `conversation_id` | `string` | ID da conversa. |
| `messages` | `array` | Mensagens da conversa. |
| `complete` | `boolean` | Indica se todas as mensagens foram retornadas. |

### `facebook_list_conversations`

Lista conversas recentes do Messenger de uma Página do Facebook.

**Exemplo de pedido:** "liste as conversas recentes do Messenger da Página 12345"

- **Grupo:** `messenger_read`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPageConversations`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cursor_page_2`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página. (ex.: `20`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Conversas do Messenger com participantes e trechos marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `page_id` | `string` | ID da Página. |
| `conversations` | `array` | Lista de conversas. |
| `complete` | `boolean` | Indica se todos os resultados foram retornados. |

### `facebook_get_page_details`

Lê os detalhes de uma Página do Facebook específica conferindo que o ID retornado corresponde ao page_id solicitado e sem expor Page access tokens.

**Exemplo de pedido:** "mostre os detalhes da Página 12345"

- **Grupo:** `pages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPageDetails`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Metadados públicos da Página marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `page_id` | `string` | ID verificado da Página. |
| `name` | `object` | Nome da Página marcado como Untrusted. |
| `category` | `object` | Categoria da Página marcada como Untrusted. |

### `facebook_list_pages`

Lista Páginas do Facebook gerenciadas pela conta conectada sem nunca expor Page access tokens.

**Exemplo de pedido:** "liste as Páginas do Facebook que eu gerencio"

- **Grupo:** `pages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListManagedPages`, `Client.ListPages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cursor_page_2`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página. (ex.: `20`) |

#### Retorno

Lista paginada de Páginas gerenciadas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `pages` | `array` | Páginas retornadas nesta chamada. |
| `complete` | `boolean` | Indica se a listagem contém todos os resultados conhecidos. |
| `next_cursor` | `string` | Cursor para a próxima página, quando houver. |

### `facebook_get_post`

Lê uma publicação específica do Facebook conferindo que o ID devolvido corresponde ao post_id solicitado.

**Exemplo de pedido:** "leia a publicação 12345_1"

- **Grupo:** `posts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPost`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `page_id` | `string` | Não | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `post_id` | `string` | Sim | Identificador da publicação na Página do Facebook. (ex.: `12345_1`) |

#### Retorno

Conteúdo e metadados da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID verificado da publicação. |
| `message` | `object` | Texto da publicação marcado como Untrusted. |

### `facebook_list_page_posts`

Lista publicações recentes de uma Página do Facebook com textos marcados como Untrusted e paginação fiel.

**Exemplo de pedido:** "liste os últimos posts da Página 12345"

- **Grupo:** `posts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPagePosts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página. (ex.: `20`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `since` | `string` | Não | Data ou timestamp inicial do filtro de período. (ex.: `2027-01-01`) |
| `until` | `string` | Não | Data ou timestamp final do filtro de período. (ex.: `2027-01-31`) |

#### Retorno

Publicações da Página com sinalização de completude.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `page_id` | `string` | ID da Página consultada. |
| `posts` | `array` | Lista de publicações (vazia como [] quando não há itens). |
| `complete` | `boolean` | Indica se todos os itens foram retornados. |

### `facebook_list_scheduled_posts`

Lista publicações agendadas de uma Página do Facebook.

**Exemplo de pedido:** "quais posts estão agendados na Página 12345?"

- **Grupo:** `posts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetScheduledPosts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula. (ex.: `id,name,category`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página. (ex.: `20`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Fila de publicações agendadas da Página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `page_id` | `string` | ID da Página. |
| `posts` | `array` | Lista de publicações agendadas. |
| `complete` | `boolean` | Indica se a listagem está completa. |

### `facebook_create_comment`

Publica um comentário público em uma publicação ou responde a um comentário existente após confirmação com o nome da Página e o texto completo.

**Exemplo de pedido:** "comente no post 12345_1 pela Página 12345"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateComment`, `Client.ReplyComment`

#### Exemplo de prévia de confirmação

```text
Post public comment on post "12345_1" as Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
Target author: "Acme Page"
WARNING: This comment will be publicly visible on the internet.
--- BEGIN Target content (1 lines, 20 chars) ---
> Post body [REDACTED]
--- END Target content ---
--- BEGIN Comment text (1 lines, 25 chars) ---
> Obrigado pelo comentário!
--- END Comment text ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `message` | `string` | Sim | Texto completo da publicação ou do comentário. (ex.: `Novidade publicada hoje na nossa Página.`) |
| `object_id` | `string` | Sim | Identificador da publicação ou do comentário pai no Facebook. (ex.: `12345_1`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Identificador do comentário criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `comment_id` | `string` | ID do comentário criado. |
| `status` | `string` | Estado final da operação (created). |

### `facebook_reschedule_post`

Reagenda uma publicação agendada da Página para um novo horário dentro da janela aceita pela Meta (10 minutos a 6 meses), exibindo horário anterior e novo na prévia.

**Exemplo de pedido:** "reagende o post 12345_sched_1 da Página 12345 para 2027-01-10T18:00:00Z"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.ReschedulePost`, `Client.RescheduleScheduledPost`

#### Exemplo de prévia de confirmação

```text
Reschedule Facebook post "12345_sched_1" on Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
WARNING: This post will be publicly visible on the internet when published.
Before scheduled time: 2027-01-15T08:00:00Z (Fri, UTC)
After scheduled time: 2027-01-10T18:00:00Z (Sun, UTC) (unix=1799604000)
--- BEGIN Post content (1 lines, 20 chars) ---
> Post body [REDACTED]
--- END Post content ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `post_id` | `string` | Sim | Identificador da publicação na Página do Facebook. (ex.: `12345_1`) |
| `scheduled_publish_time` | `string` | Sim | Horário futuro de publicação em RFC3339 UTC ou segundos Unix, dentro da janela da Meta (10 minutos a 6 meses). (ex.: `2027-01-10T18:00:00Z`) |

#### Retorno

Confirmação do reagendamento.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID da publicação reagendada. |
| `scheduled_publish_time` | `string` | Novo horário UTC de publicação em RFC3339. |
| `status` | `string` | Estado final da operação (rescheduled). |

### `facebook_update_comment`

Edita o texto ou a visibilidade de um comentário existente na Página, exibindo autor, texto anterior e novo texto na prévia.

**Exemplo de pedido:** "edite o comentário c_1 na Página 12345"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.GetComment`, `Client.UpdateComment`

#### Exemplo de prévia de confirmação

```text
Update Facebook comment "c_page_1" on Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
Author: "Acme Page"
Hidden: false -> false
Visibility: publicly visible on the internet.
--- BEGIN Before (1 lines, 21 chars) ---
> Original comment text
--- END Before ---
--- BEGIN After (1 lines, 20 chars) ---
> Comentário revisado.
--- END After ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `comment_id` | `string` | Sim | Identificador do comentário no Facebook. (ex.: `c_1`) |
| `is_hidden` | `boolean` | Não | Quando informado, oculta (true) ou exibe novamente (false) o comentário na Página. (ex.: `false`) |
| `message` | `string` | Não | Texto completo da publicação ou do comentário. (ex.: `Novidade publicada hoje na nossa Página.`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Confirmação da edição do comentário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `comment_id` | `string` | ID do comentário editado. |
| `status` | `string` | Estado final da operação (updated). |

### `facebook_update_post`

Edita o texto de uma publicação existente na Página após confirmação humana exibindo o nome da Página, o texto anterior, o novo texto e o aviso de visibilidade pública.

**Exemplo de pedido:** "edite o post 12345_1 da Página 12345 com o novo texto"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdatePost`

#### Exemplo de prévia de confirmação

```text
Update Facebook post "12345_1" on Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
Visibility: published (WARNING: publicly visible on the internet).
--- BEGIN Before (1 lines, 20 chars) ---
> Post body [REDACTED]
--- END Before ---
--- BEGIN After (1 lines, 31 chars) ---
> Texto atualizado da publicação.
--- END After ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `message` | `string` | Sim | Texto completo da publicação ou do comentário. (ex.: `Novidade publicada hoje na nossa Página.`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `post_id` | `string` | Sim | Identificador da publicação na Página do Facebook. (ex.: `12345_1`) |

#### Retorno

Confirmação da edição da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `page_id` | `string` | ID da Página. |
| `post_id` | `string` | ID da publicação editada. |
| `status` | `string` | Estado final da operação (updated). |

### `facebook_delete_comment`

Apaga permanentemente um comentário da Página e todas as suas respostas após confirmação mostrando o autor e o conteúdo que serão perdidos.

**Exemplo de pedido:** "apague definitivamente o comentário c_1 na Página 12345"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `facebookmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteComment`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE comment "c_1" from Facebook Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
Author: "Bob Reader"
WARNING: This comment was written by another user ("Bob Reader"), not by Page "Acme Page".
WARNING: 3 reply/replies to this comment will also be permanently deleted. This action cannot be undone.
--- BEGIN Comment content to be lost (1 lines, 21 chars) ---
> Original comment text
--- END Comment content to be lost ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `comment_id` | `string` | Sim | Identificador do comentário no Facebook. (ex.: `c_1`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Confirmação da exclusão permanente do comentário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `comment_id` | `string` | ID do comentário excluído. |
| `status` | `string` | Estado final da operação (permanently_deleted). |

### `facebook_delete_post`

Apaga permanentemente uma publicação da Página e todos os seus comentários e reações após confirmação mostrando o conteúdo que será perdido.

**Exemplo de pedido:** "apague definitivamente o post 12345_1 da Página 12345"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `facebookmcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeletePost`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE post "12345_1" from Facebook Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
Author: "Acme Page"
WARNING: 7 comment(s) and all reactions on this post will also be permanently deleted. This action cannot be undone.
--- BEGIN Post content to be lost (1 lines, 20 chars) ---
> Post body [REDACTED]
--- END Post content to be lost ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `post_id` | `string` | Sim | Identificador da publicação na Página do Facebook. (ex.: `12345_1`) |

#### Retorno

Confirmação da exclusão permanente da publicação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID da publicação excluída. |
| `status` | `string` | Estado final da operação (permanently_deleted). |

### `facebook_send_message`

Envia uma mensagem privada pelo Messenger da Página para uma pessoa externa após confirmação mostrando nome da Página, nome do destinatário, aviso de contato externo e texto integral.

**Exemplo de pedido:** "envie uma mensagem no Messenger da Página 12345 para Carol"

- **Grupo:** `messenger` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `facebookmcp.WithMessenger()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messenger")`
- **Métodos do SDK:** `Client.SendMessage`, `Client.SendMessenger`

#### Exemplo de prévia de confirmação

```text
SEND private Messenger message from Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
WARNING: This sends a direct message to an external person.
Recipient: "Carol Customer" ("u_77")
Messaging type: RESPONSE | Tag: (none)
24-hour window: Meta only allows standard Messenger messages within 24 hours of the recipient's last interaction with the Page.
--- BEGIN Message (1 lines, 41 chars) ---
> Olá Carol, seu atendimento foi concluído.
--- END Message ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `message_text` | `string` | Sim | Texto completo da mensagem privada a enviar pelo Messenger. (ex.: `Olá Carol, seu atendimento foi concluído.`) |
| `messaging_type` | `string` | Não | Tipo de envio do Messenger aceito pela Meta (RESPONSE, UPDATE ou MESSAGE_TAG). (ex.: `RESPONSE`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `recipient_id` | `string` | Sim | PSID numérico do destinatário no Messenger da Página. (ex.: `u_77`) |
| `tag` | `string` | Não | Tag oficial da Meta para envios fora da janela de 24 horas (obrigatória quando messaging_type é MESSAGE_TAG). (ex.: `POST_PURCHASE_UPDATE`) |

#### Retorno

Identificador da mensagem enviada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `recipient_id` | `string` | ID do destinatário (PSID). |
| `message_id` | `string` | ID da mensagem retornado pelo Messenger. |
| `status` | `string` | Estado final da operação (sent). |

### `facebook_publish_photo_post`

Publica imediatamente um post público com foto a partir de uma URL https:// em uma Página do Facebook após confirmação explícita.

**Exemplo de pedido:** "publique uma foto na Página 12345 usando a URL da imagem"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `facebookmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.CreatePhotoPost`

#### Exemplo de prévia de confirmação

```text
PUBLISH photo post on Facebook Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
WARNING: This photo post will be PUBLICLY visible on the internet immediately.
Image URL: "https://cdn.example.com/banner.jpg"
--- BEGIN Caption (1 lines, 29 chars) ---
> Foto da equipe no lançamento.
--- END Caption ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `caption` | `string` | Não | Legenda opcional para acompanhar a foto publicada na Página. (ex.: `Foto da equipe no lançamento.`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `url` | `string` | Sim | URL pública https:// da imagem para publicação de foto na Página. (ex.: `https://cdn.example.com/banner.jpg`) |

#### Retorno

Identificador da publicação com foto.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID da publicação criada. |
| `status` | `string` | Estado final da operação (published). |

### `facebook_publish_post`

Publica imediatamente um post público de texto (e link https:// opcional) em uma Página do Facebook após confirmação explícita com nome da Página, corpo integral e aviso de visibilidade pública.

**Exemplo de pedido:** "publique um post de lançamento na Página 12345"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `facebookmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.CreatePost`, `Client.PublishPost`

#### Exemplo de prévia de confirmação

```text
PUBLISH post on Facebook Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
WARNING: This post will be PUBLICLY visible on the internet immediately.
Link: "https://promovaweb.com/lancamento"
--- BEGIN Post body (1 lines, 40 chars) ---
> Novidade publicada hoje na nossa Página.
--- END Post body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `link` | `string` | Não | Link público https:// opcional para anexar à publicação. (ex.: `https://promovaweb.com/lancamento`) |
| `message` | `string` | Sim | Texto completo da publicação ou do comentário. (ex.: `Novidade publicada hoje na nossa Página.`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |

#### Retorno

Identificador da publicação criada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID da publicação criada. |
| `status` | `string` | Estado final da operação (published). |

### `facebook_publish_scheduled_post`

Agenda uma publicação pública em uma Página do Facebook para um horário futuro dentro da janela aceita pela Meta (10 minutos a 6 meses).

**Exemplo de pedido:** "agende um post na Página 12345 para 2027-01-10T18:00:00Z"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `facebookmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.PublishScheduledPost`

#### Exemplo de prévia de confirmação

```text
SCHEDULE post on Facebook Page "Acme Page" ("12345") on account "pagina" ("Pagina Principal")
WARNING: This post will be PUBLICLY visible on the internet at 2027-01-10T18:00:00Z (Sun, UTC) (unix=1799604000).
Link: "https://promovaweb.com/evento"
--- BEGIN Post body (1 lines, 28 chars) ---
> Lembrete agendado do evento.
--- END Post body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Facebook cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pagina`) |
| `link` | `string` | Não | Link público https:// opcional para anexar à publicação. (ex.: `https://promovaweb.com/lancamento`) |
| `message` | `string` | Sim | Texto completo da publicação ou do comentário. (ex.: `Novidade publicada hoje na nossa Página.`) |
| `page_id` | `string` | Sim | Identificador numérico da Página do Facebook gerenciada. (ex.: `12345`) |
| `scheduled_publish_time` | `string` | Sim | Horário futuro de publicação em RFC3339 UTC ou segundos Unix, dentro da janela da Meta (10 minutos a 6 meses). (ex.: `2027-01-10T18:00:00Z`) |

#### Retorno

Identificador e horário da publicação agendada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Facebook. |
| `post_id` | `string` | ID da publicação agendada. |
| `scheduled_publish_time` | `string` | Horário UTC agendado em RFC3339. |
| `status` | `string` | Estado final da operação (scheduled). |

