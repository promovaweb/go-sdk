# Ferramentas MCP do YouTube pelo Composio

Referência completa das ferramentas MCP para leitura de canal, vídeos, playlists, comentários, analytics, legendas e gerenciamento protegido do YouTube via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `default` | Não | Sim | habilitado por padrão | Perfil padrão somente leitura para contas, canais, estatísticas, vídeos, busca, playlists, comentários, analytics e legendas. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escritas sob confirmação para playlists e metadados de vídeo (sem alterar privacidade). |
| `comments` | Sim | Não | `youtubemcp.WithComments()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("comments")` | Grupo isolado para publicar, responder e editar comentários públicos na internet. |
| `delete` | Sim | Não | `youtubemcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")` | Grupo isolado para exclusão permanente de vídeos, playlists, itens de playlist e comentários. |
| `publish` | Sim | Não | `youtubemcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")` | Grupo isolado para alterar visibilidade e publicação de vídeos (public, unlisted, private). |

## Sumário

### `default` (perfil padrão)

- [`youtube_get_channel_statistics`](#youtube_get_channel_statistics): Consulta estatísticas de inscritos, visualizações e vídeos de um canal.
- [`youtube_get_video_details`](#youtube_get_video_details): Busca detalhes, status e métricas de 1 a 50 vídeos por ID exato.
- [`youtube_list_accounts`](#youtube_list_accounts): Lista apelidos e rótulos das contas YouTube cadastradas para o usuário autenticado.
- [`youtube_list_caption_tracks`](#youtube_list_caption_tracks): Lista faixas de legenda disponíveis em um vídeo sem baixar arquivos binários.
- [`youtube_list_channel_videos`](#youtube_list_channel_videos): Lista vídeos de um canal com paginação fiel e títulos marcados como Untrusted.
- [`youtube_list_channels`](#youtube_list_channels): Lista canais do YouTube (próprio, por ID ou por handle) com textos marcados como Untrusted.
- [`youtube_list_comment_replies`](#youtube_list_comment_replies): Lista respostas de um comentário principal com textos marcados como Untrusted.
- [`youtube_list_comments`](#youtube_list_comments): Lista comentários principais de um vídeo ou canal com textos marcados como Untrusted.
- [`youtube_list_playlist_items`](#youtube_list_playlist_items): Lista os vídeos de uma playlist com paginação fiel.
- [`youtube_list_playlists`](#youtube_list_playlists): Lista playlists do canal autenticado ou consulta uma playlist específica por ID.
- [`youtube_query_analytics`](#youtube_query_analytics): Consulta métricas e dimensões do YouTube Analytics para o período informado.
- [`youtube_search`](#youtube_search): Busca vídeos, canais ou playlists no YouTube com textos marcados como Untrusted.

### `write`

- [`youtube_add_video_to_playlist`](#youtube_add_video_to_playlist): Adiciona um vídeo a uma playlist mostrando ambos pelo nome na prévia.
- [`youtube_create_playlist`](#youtube_create_playlist): Cria uma playlist no canal sob confirmação humana com aviso quando pública.
- [`youtube_update_playlist`](#youtube_update_playlist): Atualiza título, descrição ou privacidade de uma playlist preservando campos existentes.
- [`youtube_update_video_metadata`](#youtube_update_video_metadata): Atualiza título, descrição, tags ou categoria de um vídeo do próprio canal sem alterar privacidade, relatando unrequested_changes.

### `comments` (isolado)

- [`youtube_post_comment`](#youtube_post_comment): Publica um comentário principal público em um vídeo no grupo isolado comments.
- [`youtube_reply_comment`](#youtube_reply_comment): Publica uma resposta pública a um comentário existente no grupo isolado comments.
- [`youtube_update_comment`](#youtube_update_comment): Edita um comentário público existente com antes e depois no grupo isolado comments.

### `delete` (isolado)

- [`youtube_delete_comment`](#youtube_delete_comment): Apaga permanentemente um comentário (informando quantas respostas somem) no grupo isolado delete.
- [`youtube_delete_playlist`](#youtube_delete_playlist): Apaga permanentemente uma playlist do próprio canal no grupo isolado delete.
- [`youtube_delete_playlist_item`](#youtube_delete_playlist_item): Remove um item de uma playlist no grupo isolado delete.
- [`youtube_delete_video`](#youtube_delete_video): Apaga permanentemente um vídeo do próprio canal no grupo isolado delete.

### `publish` (isolado)

- [`youtube_set_video_privacy`](#youtube_set_video_privacy): Altera a visibilidade/publicação de um vídeo do próprio canal no grupo isolado publish.

## Ferramentas

### `youtube_get_channel_statistics`

Consulta estatísticas de inscritos, visualizações e vídeos de um canal.

**Exemplo de pedido:** "mostre as estatísticas do meu canal do YouTube"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetChannelStatistics`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `channel_id` | `string` | Não | Identificador do canal no YouTube. (ex.: `UC1234567890123456789012`) |
| `handle` | `string` | Não | Handle do canal no YouTube (com ou sem @). (ex.: `@promovaweb`) |

#### Retorno

Estatísticas do canal.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `channel_id` | `string` | ID do canal. |
| `statistics` | `object` | Contadores do canal. |

### `youtube_get_video_details`

Busca detalhes, status e métricas de 1 a 50 vídeos por ID exato.

**Exemplo de pedido:** "mostre os detalhes e métricas do vídeo vid_001"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetVideoDetailsBatch`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `video_ids` | `array` | Sim | Lista de 1 a 50 identificadores de vídeos no YouTube. (ex.: `["vid_001"]`) |

#### Retorno

Detalhes dos vídeos.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `videos` | `array` | Vídeos encontrados. |
| `missing_ids` | `array` | IDs pedidos não retornados. |

### `youtube_list_accounts`

Lista apelidos e rótulos das contas YouTube cadastradas para o usuário autenticado.

**Exemplo de pedido:** "quais contas do YouTube estão configuradas?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas cadastradas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Apelidos e rótulos. |
| `count` | `integer` | Quantidade de contas. |
| `complete` | `boolean` | Indica lista completa. |

### `youtube_list_caption_tracks`

Lista faixas de legenda disponíveis em um vídeo sem baixar arquivos binários.

**Exemplo de pedido:** "quais legendas existem no vídeo vid_001?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCaptionTracks`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `video_id` | `string` | Sim | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Faixas de legenda.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `tracks` | `array` | Lista de faixas. |

### `youtube_list_channel_videos`

Lista vídeos de um canal com paginação fiel e títulos marcados como Untrusted.

**Exemplo de pedido:** "liste os vídeos do canal UC1234567890123456789012"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListChannelVideos`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `channel_id` | `string` | Não | Identificador do canal no YouTube. (ex.: `UC1234567890123456789012`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |

#### Retorno

Vídeos do canal.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `videos` | `array` | Lista de vídeos. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_list_channels`

Lista canais do YouTube (próprio, por ID ou por handle) com textos marcados como Untrusted.

**Exemplo de pedido:** "liste os canais da minha conta do YouTube"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListChannels`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `channel_id` | `string` | Não | Identificador do canal no YouTube. (ex.: `UC1234567890123456789012`) |
| `handle` | `string` | Não | Handle do canal no YouTube (com ou sem @). (ex.: `@promovaweb`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |

#### Retorno

Canais encontrados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `channels` | `array` | Lista de canais. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_list_comment_replies`

Lista respostas de um comentário principal com textos marcados como Untrusted.

**Exemplo de pedido:** "liste as respostas do comentário comment_001"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCommentReplies`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |
| `parent_id` | `string` | Sim | Identificador do comentário principal (top-level) ao qual responder ou listar respostas. (ex.: `comment_001`) |

#### Retorno

Respostas retornadas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `replies` | `array` | Lista de respostas. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_list_comments`

Lista comentários principais de um vídeo ou canal com textos marcados como Untrusted.

**Exemplo de pedido:** "liste os comentários do vídeo vid_001"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCommentThreads`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `channel_id` | `string` | Não | Identificador do canal no YouTube. (ex.: `UC1234567890123456789012`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `order` | `string` | Não | Ordem de classificação dos resultados. (ex.: `relevance`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |
| `search_terms` | `string` | Não | Filtro opcional por texto dentro dos comentários. (ex.: `dúvida`) |
| `video_id` | `string` | Não | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Comentários retornados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `comments` | `array` | Lista de comentários. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_list_playlist_items`

Lista os vídeos de uma playlist com paginação fiel.

**Exemplo de pedido:** "liste os vídeos da playlist PL_001"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListPlaylistItems`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |
| `playlist_id` | `string` | Sim | Identificador da playlist no YouTube. (ex.: `PL_001`) |

#### Retorno

Itens da playlist.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Vídeos da playlist. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_list_playlists`

Lista playlists do canal autenticado ou consulta uma playlist específica por ID.

**Exemplo de pedido:** "liste as playlists do meu canal do YouTube"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPlaylistsByID`, `Client.ListUserPlaylists`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |
| `playlist_id` | `string` | Não | Identificador da playlist no YouTube. (ex.: `PL_001`) |

#### Retorno

Playlists retornadas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `playlists` | `array` | Lista de playlists. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_query_analytics`

Consulta métricas e dimensões do YouTube Analytics para o período informado.

**Exemplo de pedido:** "consulte as visualizações do canal de 2027-01-01 a 2027-01-10"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.QueryAnalytics`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `dimensions` | `string` | Não | Dimensões separadas por vírgula para agrupar no YouTube Analytics. (ex.: `day`) |
| `end_date` | `string` | Sim | Data final no formato YYYY-MM-DD. (ex.: `2027-01-10`) |
| `filters` | `string` | Não | Expressão de filtro do YouTube Analytics. (ex.: `video==vid_001`) |
| `ids` | `string` | Não | Escopo do canal no YouTube Analytics (padrão channel==MINE). (ex.: `channel==MINE`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `metrics` | `string` | Sim | Métricas separadas por vírgula para consultar no YouTube Analytics. (ex.: `views,estimatedMinutesWatched`) |
| `sort` | `string` | Não | Campo de ordenação do YouTube Analytics. (ex.: `-views`) |
| `start_date` | `string` | Sim | Data inicial no formato YYYY-MM-DD. (ex.: `2027-01-01`) |

#### Retorno

Tabela de métricas do Analytics.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `columns` | `array` | Cabeçalhos das colunas. |
| `rows` | `array` | Linhas de métricas. |

### `youtube_search`

Busca vídeos, canais ou playlists no YouTube com textos marcados como Untrusted.

**Exemplo de pedido:** "busque vídeos sobre golang sdk no YouTube"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.Search`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `channel_id` | `string` | Não | Identificador do canal no YouTube. (ex.: `UC1234567890123456789012`) |
| `limit` | `integer` | Não | Quantidade máxima de itens por página (1 a 50, padrão 20). (ex.: `20`) |
| `order` | `string` | Não | Ordem de classificação dos resultados. (ex.: `relevance`) |
| `page_token` | `string` | Não | Token de paginação retornado na chamada anterior. (ex.: `CDIQAA`) |
| `query` | `string` | Sim | Termo de busca no YouTube. (ex.: `golang sdk`) |
| `type` | `string` | Não | Tipo de recurso na busca do YouTube. (ex.: `video`) |

#### Retorno

Resultados da busca.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Itens retornados. |
| `complete` | `boolean` | Indica se não há próxima página. |

### `youtube_add_video_to_playlist`

Adiciona um vídeo a uma playlist mostrando ambos pelo nome na prévia.

**Exemplo de pedido:** "adicione o vídeo vid_001 na playlist PL_001"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.AddVideoToPlaylist`

#### Exemplo de prévia de confirmação

```text
Add video to playlist on account "canal" ("Canal Principal")
Video: "SDKs em Go na Prática" (vid_001)
Playlist: "Série Go SDK" (PL_001, visibility: public)
WARNING: Target playlist is PUBLIC on the internet.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `playlist_id` | `string` | Sim | Identificador da playlist no YouTube. (ex.: `PL_001`) |
| `position` | `integer` | Não | Posição baseada em zero onde inserir o vídeo na playlist. (ex.: `0`) |
| `video_id` | `string` | Sim | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Item criado na playlist.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `playlist_item_id` | `string` | ID do item criado. |
| `status` | `string` | Estado da operação. |

### `youtube_create_playlist`

Cria uma playlist no canal sob confirmação humana com aviso quando pública.

**Exemplo de pedido:** "crie uma playlist privada chamada Série MCP em Go"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreatePlaylist`

#### Exemplo de prévia de confirmação

```text
Create YouTube playlist on account "canal" ("Canal Principal")
Title: "Série MCP em Go"
Privacy: private
--- BEGIN Description (1 lines, 26 chars) ---
> Aulas sobre servidores MCP
--- END Description ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `description` | `string` | Não | Descrição do vídeo ou da playlist (até 5000 caracteres). (ex.: `Aulas práticas em Go`) |
| `privacy_status` | `string` | Não | Visibilidade da playlist ou do vídeo no YouTube. (ex.: `private`) |
| `title` | `string` | Sim | Título do vídeo (até 100 caracteres) ou da playlist (até 150 caracteres). (ex.: `SDKs em Go na Prática`) |

#### Retorno

Playlist criada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `playlist_id` | `string` | ID da playlist criada. |
| `status` | `string` | Estado da operação. |

### `youtube_update_playlist`

Atualiza título, descrição ou privacidade de uma playlist preservando campos existentes.

**Exemplo de pedido:** "renomeie a playlist PL_001 para Série Go SDK Atualizada"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdatePlaylist`

#### Exemplo de prévia de confirmação

```text
Update YouTube playlist "Série Go SDK" (PL_001) on account "canal" ("Canal Principal")
Title: "Série Go SDK" -> "Série Go SDK Atualizada"
WARNING: This playlist is or will be PUBLIC on the internet.
All other existing playlist fields will be preserved.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `description` | `string` | Não | Descrição do vídeo ou da playlist (até 5000 caracteres). (ex.: `Aulas práticas em Go`) |
| `playlist_id` | `string` | Sim | Identificador da playlist no YouTube. (ex.: `PL_001`) |
| `privacy_status` | `string` | Não | Visibilidade da playlist ou do vídeo no YouTube. (ex.: `private`) |
| `title` | `string` | Não | Título do vídeo (até 100 caracteres) ou da playlist (até 150 caracteres). (ex.: `SDKs em Go na Prática`) |

#### Retorno

Playlist atualizada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `playlist_id` | `string` | ID da playlist. |
| `status` | `string` | Estado da operação. |

### `youtube_update_video_metadata`

Atualiza título, descrição, tags ou categoria de um vídeo do próprio canal sem alterar privacidade, relatando unrequested_changes.

**Exemplo de pedido:** "atualize o título do vídeo vid_001"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdateVideo`

#### Exemplo de prévia de confirmação

```text
Update YouTube video metadata for "SDKs em Go na Prática" (vid_001) on account "canal" ("Canal Principal")
Current visibility (unchanged): public
Title: "SDKs em Go na Prática" -> "SDKs em Go na Prática (Atualizado)"
WARNING: This video is PUBLIC on the internet; metadata changes are immediately visible.
Settings that may be reset or affected by videos.update (current values):
- license: creativeCommon (default if omitted: youtube)
- embeddable: true (default if omitted: false)
- publicStatsViewable: true (default if omitted: false)
- defaultAudioLanguage: pt-BR (default if omitted: en-US)
Note: This tool cannot send license, embeddable, publicStatsViewable, defaultAudioLanguage, or publishAt through the underlying update call. Check these settings in YouTube Studio after confirming.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `category_id` | `string` | Não | Identificador da categoria do vídeo no YouTube. (ex.: `28`) |
| `description` | `string` | Não | Descrição do vídeo ou da playlist (até 5000 caracteres). (ex.: `Aulas práticas em Go`) |
| `tags` | `array` | Não | Lista de tags do vídeo (soma total até 500 caracteres). (ex.: `["golang", "sdk"]`) |
| `title` | `string` | Não | Título do vídeo (até 100 caracteres) ou da playlist (até 150 caracteres). (ex.: `SDKs em Go na Prática`) |
| `video_id` | `string` | Sim | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Resultado da edição e conferência pós-edição.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `video_id` | `string` | ID do vídeo. |
| `unrequested_changes` | `object` | Campos alterados sem pedido detectados na releitura. |

### `youtube_post_comment`

Publica um comentário principal público em um vídeo no grupo isolado comments.

**Exemplo de pedido:** "poste um comentário no vídeo vid_001"

- **Grupo:** `comments` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithComments()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("comments")`
- **Métodos do SDK:** `Client.CreateComment`

#### Exemplo de prévia de confirmação

```text
Post PUBLIC YouTube comment on account "canal" ("Canal Principal")
Video: "SDKs em Go na Prática" (vid_001)
Channel: "Canal Promovaweb"
WARNING: This comment will be posted PUBLICLY on the internet.
--- BEGIN Comment text (1 lines, 21 chars) ---
> Excelente explicação!
--- END Comment text ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `text` | `string` | Sim | Texto do comentário ou resposta (até 10000 caracteres). (ex.: `Excelente aula!`) |
| `video_id` | `string` | Sim | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Comentário publicado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `comment_id` | `string` | ID do comentário criado. |

### `youtube_reply_comment`

Publica uma resposta pública a um comentário existente no grupo isolado comments.

**Exemplo de pedido:** "responda ao comentário comment_001"

- **Grupo:** `comments` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithComments()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("comments")`
- **Métodos do SDK:** `Client.CreateCommentReply`

#### Exemplo de prévia de confirmação

```text
Reply PUBLICLY to YouTube comment comment_001 on account "canal" ("Canal Principal")
Parent author: "Ana Silva"
--- BEGIN Parent comment (1 lines, 15 chars) ---
> Excelente aula!
--- END Parent comment ---
WARNING: This reply will be posted PUBLICLY on the internet.
--- BEGIN Reply text (1 lines, 22 chars) ---
> Obrigado pelo retorno!
--- END Reply text ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `parent_id` | `string` | Sim | Identificador do comentário principal (top-level) ao qual responder ou listar respostas. (ex.: `comment_001`) |
| `text` | `string` | Sim | Texto do comentário ou resposta (até 10000 caracteres). (ex.: `Excelente aula!`) |

#### Retorno

Resposta publicada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `comment_id` | `string` | ID da resposta criada. |

### `youtube_update_comment`

Edita um comentário público existente com antes e depois no grupo isolado comments.

**Exemplo de pedido:** "edite o texto do comentário comment_001"

- **Grupo:** `comments` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithComments()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("comments")`
- **Métodos do SDK:** `Client.UpdateComment`

#### Exemplo de prévia de confirmação

```text
Edit PUBLIC YouTube comment comment_001 on account "canal" ("Canal Principal")
Author: "Ana Silva"
WARNING: Edited comment remains PUBLIC on the internet.
--- BEGIN Before (1 lines, 15 chars) ---
> Excelente aula!
--- END Before ---
--- BEGIN After (1 lines, 26 chars) ---
> Excelente aula atualizada!
--- END After ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `comment_id` | `string` | Sim | Identificador do comentário no YouTube. (ex.: `comment_001`) |
| `text` | `string` | Sim | Texto do comentário ou resposta (até 10000 caracteres). (ex.: `Excelente aula!`) |

#### Retorno

Comentário atualizado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `comment_id` | `string` | ID do comentário. |

### `youtube_delete_comment`

Apaga permanentemente um comentário (informando quantas respostas somem) no grupo isolado delete.

**Exemplo de pedido:** "apague o comentário comment_001"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteComment`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE YouTube comment comment_001 on account "canal" ("Canal Principal")
Author: "Ana Silva"
--- BEGIN Comment text (1 lines, 15 chars) ---
> Excelente aula!
--- END Comment text ---
Replies that will also be permanently deleted: 2
WARNING: This action is irreversible; the comment and any replies cannot be recovered.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `comment_id` | `string` | Sim | Identificador do comentário no YouTube. (ex.: `comment_001`) |

#### Retorno

Confirmação da exclusão do comentário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `comment_id` | `string` | ID do comentário apagado. |
| `deleted` | `boolean` | Confirmação de exclusão. |

### `youtube_delete_playlist`

Apaga permanentemente uma playlist do próprio canal no grupo isolado delete.

**Exemplo de pedido:** "apague a playlist PL_001"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeletePlaylist`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE YouTube playlist on account "canal" ("Canal Principal")
Playlist: "Série Go SDK" (PL_001)
Visibility: public
Playlist entries that will be removed: 5 (underlying videos remain on YouTube)
WARNING: This action is irreversible; the playlist itself cannot be recovered.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `playlist_id` | `string` | Sim | Identificador da playlist no YouTube. (ex.: `PL_001`) |

#### Retorno

Confirmação da exclusão da playlist.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `playlist_id` | `string` | ID da playlist apagada. |
| `deleted` | `boolean` | Confirmação de exclusão. |

### `youtube_delete_playlist_item`

Remove um item de uma playlist no grupo isolado delete.

**Exemplo de pedido:** "remova o item PLI_001 da playlist PL_001"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeletePlaylistItem`

#### Exemplo de prévia de confirmação

```text
Remove item from YouTube playlist on account "canal" ("Canal Principal")
Playlist: "Série Go SDK" (PL_001)
Playlist item: PLI_001 (video vid_001, "SDKs em Go na Prática")
The video itself remains on YouTube; only this playlist entry is removed.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `playlist_id` | `string` | Sim | Identificador da playlist no YouTube. (ex.: `PL_001`) |
| `playlist_item_id` | `string` | Sim | Identificador do item dentro da playlist. (ex.: `PLI_001`) |

#### Retorno

Confirmação da remoção do item.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `playlist_item_id` | `string` | ID do item removido. |
| `deleted` | `boolean` | Confirmação de remoção. |

### `youtube_delete_video`

Apaga permanentemente um vídeo do próprio canal no grupo isolado delete.

**Exemplo de pedido:** "apague permanentemente o vídeo vid_001"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteVideo`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE YouTube video on account "canal" ("Canal Principal")
Video: "SDKs em Go na Prática" (vid_001)
Visibility: public
Views that will be lost: 3200
Comments that will be lost: 15
WARNING: This action is irreversible; the video, its URL, views, and comments cannot be recovered.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `video_id` | `string` | Sim | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Confirmação da exclusão do vídeo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `video_id` | `string` | ID do vídeo apagado. |
| `deleted` | `boolean` | Confirmação de exclusão. |

### `youtube_set_video_privacy`

Altera a visibilidade/publicação de um vídeo do próprio canal no grupo isolado publish.

**Exemplo de pedido:** "mude a privacidade do vídeo vid_001 para unlisted"

- **Grupo:** `publish` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `youtubemcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.UpdateVideo`

#### Exemplo de prévia de confirmação

```text
Change YouTube video visibility on account "canal" ("Canal Principal")
Video: "SDKs em Go na Prática" (vid_001)
Privacy: public -> unlisted
Settings that may be reset or affected by videos.update (current values):
- license: creativeCommon (default if omitted: youtube)
- embeddable: true (default if omitted: false)
- publicStatsViewable: true (default if omitted: false)
- defaultAudioLanguage: pt-BR (default if omitted: en-US)
Note: This tool cannot send license, embeddable, publicStatsViewable, defaultAudioLanguage, or publishAt through the underlying update call. Check these settings in YouTube Studio after confirming.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta YouTube cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `canal`) |
| `privacy_status` | `string` | Sim | Visibilidade da playlist ou do vídeo no YouTube. (ex.: `private`) |
| `video_id` | `string` | Sim | Identificador do vídeo no YouTube. (ex.: `vid_001`) |

#### Retorno

Resultado da mudança de privacidade.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `video_id` | `string` | ID do vídeo. |
| `privacy_status` | `string` | Nova privacidade. |

