# Ferramentas do servidor MCP do Instagram

Servidor MCP em Go para consultar perfil, posts, métricas e comentários sem resposta no Instagram pelo Composio, com moderação opcional e publicação, resposta pública e exclusão permanente isoladas sob confirmação humana.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `default` | Não | Sim | Ligado por padrão. | Perfil padrão somente leitura: contas cadastradas, perfil e cota de publicação, posts recentes, métricas de post e de conta, comentários (incluindo filtro de comentários sem resposta) e respostas. |
| `write` | Não | Não | Habilite escrita e o grupo write. | Moderação reversível de comentários (ocultar ou reexibir) com confirmação humana. |
| `comment_reply` | Sim | Não | Grupo isolado: passe WithCommentReply() no módulo e habilite explicitamente o grupo comment_reply com permissão de escrita. | Grupo isolado para publicar respostas visíveis a comentários, exibindo perfil, comentário original e texto completo antes da confirmação. |
| `permanent_delete` | Sim | Não | Grupo isolado: passe WithPermanentDelete() no módulo e habilite explicitamente o grupo permanent_delete com permissão de exclusão. | Grupo isolado para exclusão irreversível de comentários. |
| `publish` | Sim | Não | Grupo isolado: passe WithPublish() e WithAllowedMediaHosts(...) no módulo e habilite explicitamente o grupo publish com permissão de escrita. | Grupo isolado para publicar foto, Reel/Story ou carrossel a partir de URLs HTTPS em domínios aprovados pelo operador em WithAllowedMediaHosts. |

## Sumário

### `default` (perfil padrão)

- [`instagram_get_account_insights`](#instagram_get_account_insights): Consulta métricas agregadas de desempenho do perfil Business/Creator em um período.
- [`instagram_get_post`](#instagram_get_post): Consulta os detalhes completos de um post, Reel ou carrossel pelo identificador numérico.
- [`instagram_get_post_insights`](#instagram_get_post_insights): Consulta métricas de desempenho (alcance, salvamentos, compartilhamentos, curtidas e comentários) de um post.
- [`instagram_get_profile`](#instagram_get_profile): Retorna resumo do perfil Business/Creator e, opcionalmente, a cota de publicação de 24 horas.
- [`instagram_list_accounts`](#instagram_list_accounts): Lista as contas do Instagram cadastradas para o usuário autenticado (somente apelido e rótulo, sem segredos).
- [`instagram_list_comment_replies`](#instagram_list_comment_replies): Lista as respostas já publicadas em um comentário específico.
- [`instagram_list_comments`](#instagram_list_comments): Lista comentários de um post, com opção de filtrar apenas os que ficaram sem resposta do próprio perfil.
- [`instagram_list_posts`](#instagram_list_posts): Lista posts, Reels e carrosséis recentes do perfil com legenda, data e contadores.

### `write`

- [`instagram_set_comment_hidden`](#instagram_set_comment_hidden): Oculta ou reexibe um comentário em mídia da conta após confirmação humana.

### `comment_reply` (isolado)

- [`instagram_reply_comment`](#instagram_reply_comment): Publica uma resposta visível para todos em um comentário, exibindo perfil, comentário original e texto integral antes da confirmação.

### `permanent_delete` (isolado)

- [`instagram_delete_comment`](#instagram_delete_comment): Exclui permanentemente um comentário do Instagram, sem possibilidade de desfazer.

### `publish` (isolado)

- [`instagram_publish_carousel`](#instagram_publish_carousel): Publica um carrossel público de 2 a 20 slides usando apenas URLs HTTPS de domínios liberados em WithAllowedMediaHosts.
- [`instagram_publish_photo`](#instagram_publish_photo): Publica uma foto pública no feed a partir de URL HTTPS em domínio liberado em WithAllowedMediaHosts.
- [`instagram_publish_video`](#instagram_publish_video): Publica um vídeo público como Reel ou Story a partir de URL HTTPS em domínio liberado.

## Ferramentas

### `instagram_get_account_insights`

Consulta métricas agregadas de desempenho do perfil Business/Creator em um período.

**Exemplo de pedido:** "Ver alcance e engajamento do perfil na última semana."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetUserInsights`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `ig_user_id` | `string` | Não | - | Identificador numérico do perfil Business/Creator no Instagram; resolvido automaticamente quando omitido. (ex.: `178414001`) |
| `metrics` | `string` | Não | - | Lista opcional de métricas separadas por vírgula (padrão reach,accounts_engaged,profile_views). (ex.: `reach,accounts_engaged,profile_views`) |
| `period` | `string` | Não | `day` (Agregação diária.); `week` (Agregação semanal.); `days_28` (Agregação dos últimos 28 dias.); `lifetime` (Agregação acumulada desde o início.) | Período de agregação: day, week, days_28 ou lifetime. (ex.: `week`) |

#### Retorno

Lista de métricas agregadas do perfil no período escolhido.

### `instagram_get_post`

Consulta os detalhes completos de um post, Reel ou carrossel pelo identificador numérico.

**Exemplo de pedido:** "Inspecionar legenda, link permanente e contadores do post 1789001."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMedia`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `media_id` | `string` | Sim | Identificador numérico do post, Reel ou carrossel no Instagram. (ex.: `1789001`) |

#### Retorno

Detalhes do post consultado com legenda e usuário em Untrusted, link permanente e contadores.

### `instagram_get_post_insights`

Consulta métricas de desempenho (alcance, salvamentos, compartilhamentos, curtidas e comentários) de um post.

**Exemplo de pedido:** "Medir alcance e salvamentos do post 1789001."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMediaInsights`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `media_id` | `string` | Sim | Identificador numérico do post, Reel ou carrossel no Instagram. (ex.: `1789001`) |
| `metrics` | `string` | Não | Lista opcional de métricas separadas por vírgula. (ex.: `reach,saved,shares,likes,comments`) |

#### Retorno

Lista de métricas de desempenho retornadas pela API para o post informado.

### `instagram_get_profile`

Retorna resumo do perfil Business/Creator e, opcionalmente, a cota de publicação de 24 horas.

**Exemplo de pedido:** "Consultar nome de usuário, seguidores e limite de publicação restante."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPublishingLimit`, `Client.GetUserInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `ig_user_id` | `string` | Não | Identificador numérico do perfil Business/Creator no Instagram; resolvido automaticamente quando omitido. (ex.: `178414001`) |
| `include_publishing_limit` | `boolean` | Não | Quando verdadeiro, inclui o uso da cota de publicação nas últimas 24 horas. (ex.: `true`) |

#### Retorno

Resumo do perfil (ig_user_id, username, name, biography em Untrusted, contadores) e cota de publicação quando solicitada.

### `instagram_list_accounts`

Lista as contas do Instagram cadastradas para o usuário autenticado (somente apelido e rótulo, sem segredos).

**Exemplo de pedido:** "Descobrir quais apelidos de conta estão disponíveis antes de consultar posts."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de apelidos e rótulos das contas do Instagram cadastradas para o usuário, sem segredos, com count e complete.

### `instagram_list_comment_replies`

Lista as respostas já publicadas em um comentário específico.

**Exemplo de pedido:** "Ler as respostas do comentário 179001."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCommentReplies`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_002`) |
| `comment_id` | `string` | Sim | Identificador numérico do comentário no Instagram. (ex.: `179001`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados nesta página (1 a 50, padrão 20). (ex.: `20`) |

#### Retorno

Lista de respostas do comentário com autor e texto em Untrusted, next_cursor e complete.

### `instagram_list_comments`

Lista comentários de um post, com opção de filtrar apenas os que ficaram sem resposta do próprio perfil.

**Exemplo de pedido:** "Listar comentários ainda sem resposta no post 1789001."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListPostComments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_002`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados nesta página (1 a 50, padrão 20). (ex.: `20`) |
| `media_id` | `string` | Sim | Identificador numérico do post, Reel ou carrossel no Instagram. (ex.: `1789001`) |
| `unanswered_only` | `boolean` | Não | Quando verdadeiro, retorna apenas comentários que ainda não receberam resposta da própria conta. (ex.: `true`) |

#### Retorno

Lista de comentários (ou somente os sem resposta) com autor e texto em Untrusted, reply_count, next_cursor e complete.

### `instagram_list_posts`

Lista posts, Reels e carrosséis recentes do perfil com legenda, data e contadores.

**Exemplo de pedido:** "Listar os 10 posts mais recentes da conta."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListMedia`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `after` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_002`) |
| `ig_user_id` | `string` | Não | Identificador numérico do perfil Business/Creator no Instagram; resolvido automaticamente quando omitido. (ex.: `178414001`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados nesta página (1 a 50, padrão 20). (ex.: `20`) |

#### Retorno

Lista de posts/Reels/carrosséis recentes com legenda em Untrusted, contadores, next_cursor e complete.

### `instagram_set_comment_hidden`

Oculta ou reexibe um comentário em mídia da conta após confirmação humana.

**Exemplo de pedido:** "Ocultar o comentário 179001 mantendo-o reversível."

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Habilite escrita e o grupo write.
- **Métodos do SDK:** `Client.GetComment`, `Client.SetCommentHidden`

#### Exemplo de prévia de confirmação

```text
Hide comment from other users 179001 on "principal" ("Instagram Principal").
Account: "principal" ("Instagram Principal")
Comment ID: 179001
Author: "visitante"
Comment text: "Qual o link do curso?"
Current visibility: visible
New visibility (hide=true): Hide comment from other users
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `comment_id` | `string` | Sim | Identificador numérico do comentário no Instagram. (ex.: `179001`) |
| `hide` | `boolean` | Sim | Verdadeiro para ocultar o comentário; falso para voltar a exibi-lo. (ex.: `true`) |

#### Retorno

Confirmação do novo estado de visibilidade (hidden) do comentário moderado.

### `instagram_reply_comment`

Publica uma resposta visível para todos em um comentário, exibindo perfil, comentário original e texto integral antes da confirmação.

**Exemplo de pedido:** "Responder publicamente ao comentário 179001 após revisar a prévia completa."

- **Grupo:** `comment_reply` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithCommentReply() no módulo e habilite explicitamente o grupo comment_reply com permissão de escrita.
- **Métodos do SDK:** `Client.CreateCommentReply`

#### Exemplo de prévia de confirmação

```text
Reply publicly to comment 179001 as @"promovaweb" (ID 178414001).
WARNING: PUBLIC REPLY: this message will be posted publicly under the comment and visible to external viewers.
Account: "principal" ("Instagram Principal")
Replying profile: @"promovaweb" (ID 178414001)
Visibility: Public comment reply (immediate)
Post: post 1789001 (FEED) ("Guia completo de Go") ["https://www.instagram.com/p/abc/"]
Target comment ID: 179001
Target author: "visitante"
Target comment text: "Qual o link do curso?"
--- BEGIN Reply message (1 lines, 35 chars) ---
> O link está na bio e nos destaques!
--- END Reply message ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `comment_id` | `string` | Sim | Identificador numérico do comentário no Instagram. (ex.: `179001`) |
| `message` | `string` | Sim | Texto da resposta pública (até 2.200 caracteres). (ex.: `O link está na bio e nos destaques!`) |

#### Retorno

Identificador da resposta criada (reply_id) vinculada ao comentário alvo.

### `instagram_delete_comment`

Exclui permanentemente um comentário do Instagram, sem possibilidade de desfazer.

**Exemplo de pedido:** "Excluir permanentemente o comentário 179001 após revisar autor e texto na prévia."

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithPermanentDelete() no módulo e habilite explicitamente o grupo permanent_delete com permissão de exclusão.
- **Métodos do SDK:** `Client.DeleteComment`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete comment 179001 on "principal" ("Instagram Principal").
Account: "principal" ("Instagram Principal")
Post: post 1789001 (FEED) ("Guia completo de Go") ["https://www.instagram.com/p/abc/"]
Comment ID: 179001
Author: "visitante"
Comment text: "Qual o link do curso?"
Replies also deleted: 1 reply will also be permanently deleted
WARNING: Permanent deletion cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `comment_id` | `string` | Sim | Identificador numérico do comentário no Instagram. (ex.: `179001`) |

#### Retorno

Confirmação de exclusão permanente (deleted: true) para o comment_id informado.

### `instagram_publish_carousel`

Publica um carrossel público de 2 a 20 slides usando apenas URLs HTTPS de domínios liberados em WithAllowedMediaHosts.

**Exemplo de pedido:** "Publicar carrossel de 2 slides hospedados em cdn.example.com após revisão humana."

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithPublish() e WithAllowedMediaHosts(...) no módulo e habilite explicitamente o grupo publish com permissão de escrita.
- **Métodos do SDK:** `Client.PublishCarousel`

#### Exemplo de prévia de confirmação

```text
Publish public 2-slide carousel on @"promovaweb" (ID 178414001) ("principal" ("Instagram Principal")).
WARNING: PUBLIC CONTENT: this carousel will be published immediately and visible to everyone on Instagram.
Account: "principal" ("Instagram Principal")
Profile: @"promovaweb" (ID 178414001)
Format: CAROUSEL (2 slides)
Visibility: Public Instagram Feed (immediate)
Slides:
  - Slide 1 (image): "https://cdn.example.com/slide1.jpg" [alt="Passo 1"]
  - Slide 2 (image): "https://cdn.example.com/slide2.jpg" [alt="Passo 2"]
--- BEGIN Caption (1 lines, 29 chars) ---
> Passo a passo em dois slides.
--- END Caption ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `caption` | `string` | Não | Legenda opcional do carrossel (até 2.200 caracteres). (ex.: `Passo a passo em dois slides.`) |
| `ig_user_id` | `string` | Não | Identificador numérico do perfil Business/Creator no Instagram; resolvido automaticamente quando omitido. (ex.: `178414001`) |
| `items` | `array` | Sim | Lista de 2 a 20 slides, cada um com image_url (e alt_text opcional) ou video_url. (ex.: `[{"image_url":"https://cdn.example.com/slide1.jpg"}]`) |

#### Retorno

Identificadores do container do carrossel, quantidade de slides e media_id publicado.

### `instagram_publish_photo`

Publica uma foto pública no feed a partir de URL HTTPS em domínio liberado em WithAllowedMediaHosts.

**Exemplo de pedido:** "Publicar foto hospedada em cdn.example.com com legenda revisada."

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithPublish() e WithAllowedMediaHosts(...) no módulo e habilite explicitamente o grupo publish com permissão de escrita.
- **Métodos do SDK:** `Client.PublishPhoto`

#### Exemplo de prévia de confirmação

```text
Publish public photo on @"promovaweb" (ID 178414001) ("principal" ("Instagram Principal")).
WARNING: PUBLIC CONTENT: this photo will be published immediately and visible to everyone on Instagram.
Account: "principal" ("Instagram Principal")
Profile: @"promovaweb" (ID 178414001)
Format: PHOTO
Visibility: Public Instagram Feed (immediate)
Image URL: "https://cdn.example.com/lancamento.jpg"
Alt text: "Capa do guia prático"
--- BEGIN Caption (1 lines, 34 chars) ---
> Novo guia prático disponível hoje.
--- END Caption ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `alt_text` | `string` | Não | Texto alternativo opcional de acessibilidade (até 1.000 caracteres). (ex.: `Capa do guia prático`) |
| `caption` | `string` | Não | Legenda opcional da publicação (até 2.200 caracteres). (ex.: `Novo guia prático disponível hoje.`) |
| `ig_user_id` | `string` | Não | Identificador numérico do perfil Business/Creator no Instagram; resolvido automaticamente quando omitido. (ex.: `178414001`) |
| `image_url` | `string` | Sim | URL HTTPS da imagem em domínio aprovado pelo operador. (ex.: `https://cdn.example.com/lancamento.jpg`) |

#### Retorno

Identificadores do container e da mídia publicada (container_id e media_id) com status published.

### `instagram_publish_video`

Publica um vídeo público como Reel ou Story a partir de URL HTTPS em domínio liberado.

**Exemplo de pedido:** "Publicar Reel hospedado em cdn.example.com com capa e legenda revisadas."

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithPublish() e WithAllowedMediaHosts(...) no módulo e habilite explicitamente o grupo publish com permissão de escrita.
- **Métodos do SDK:** `Client.PublishVideo`

#### Exemplo de prévia de confirmação

```text
Publish REELS video on @"promovaweb" (ID 178414001) ("principal" ("Instagram Principal")).
WARNING: PUBLIC CONTENT: this video will be published immediately to external Instagram viewers.
Account: "principal" ("Instagram Principal")
Profile: @"promovaweb" (ID 178414001)
Format: REELS
Visibility: Public Instagram Reels (immediate)
Video URL: "https://cdn.example.com/reel.mp4"
Cover URL: "https://cdn.example.com/capa.jpg"
--- BEGIN Caption (1 lines, 22 chars) ---
> Resumo em 60 segundos.
--- END Caption ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Instagram cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `caption` | `string` | Não | - | Legenda opcional do vídeo (até 2.200 caracteres). (ex.: `Resumo em 60 segundos.`) |
| `cover_url` | `string` | Não | - | URL HTTPS opcional da imagem de capa em domínio liberado. (ex.: `https://cdn.example.com/capa.jpg`) |
| `ig_user_id` | `string` | Não | - | Identificador numérico do perfil Business/Creator no Instagram; resolvido automaticamente quando omitido. (ex.: `178414001`) |
| `media_type` | `string` | Não | `REELS` (Publicar como Reel público.); `STORIES` (Publicar como Story temporário de 24 horas.) | Formato do vídeo: REELS (padrão) ou STORIES. (ex.: `REELS`) |
| `video_url` | `string` | Sim | - | URL HTTPS do vídeo em domínio aprovado pelo operador. (ex.: `https://cdn.example.com/reel.mp4`) |

#### Retorno

Identificadores do container, tipo do vídeo e mídia publicada (container_id e media_id) com status published.

