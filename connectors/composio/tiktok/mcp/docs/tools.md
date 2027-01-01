# Ferramentas MCP do TikTok pelo Composio

Referência completa das ferramentas MCP para leitura de perfil, vídeos, status de publicação, colaborações, rascunhos na caixa de entrada e publicação protegida no TikTok via Composio.

## Grupos

| Grupo | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- |
| `default` | Sim | habilitado por padrão | Perfil padrão somente leitura para listar contas, consultar perfil, regras do criador, vídeos públicos, métricas, status de publicação, oEmbed e colaborações. |
| `destructive` | Não | `tiktokmcp.WithDestructive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("destructive")` | Grupo isolado para saída irreversível de colaborações aceitas; não existe operação de exclusão de vídeos no toolkit do TikTok. |
| `publish` | Não | `tiktokmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")` | Grupo isolado para publicação direta de vídeo ou fotos no TikTok com conferência prévia em QueryCreatorInfo, divulgação comercial e aviso de ausência de exclusão via API. |
| `write` | Não | `tiktokmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escritas sob confirmação que não publicam diretamente no perfil: rascunhos na caixa de entrada, cancelamento de download por URL e resposta a convites de colaboração. |

## Sumário

### `default` (perfil padrão)

- [`tiktok_check_collab_eligibility`](#tiktok_check_collab_eligibility): Verifica se a conta TikTok conectada está elegível para participar de colaborações.
- [`tiktok_check_collab_username`](#tiktok_check_collab_username): Verifica se um nome de usuário do TikTok pode receber convite de colaboração.
- [`tiktok_fetch_publish_status`](#tiktok_fetch_publish_status): Consulta uma vez o status atual de um publish_id, separando publicação concluída, rascunho na caixa de entrada, processamento e falha.
- [`tiktok_get_collab_invitation_status`](#tiktok_get_collab_invitation_status): Consulta o status atual de um convite de colaboração pelo item_id exato em string.
- [`tiktok_get_oembed`](#tiktok_get_oembed): Busca metadados públicos oEmbed de uma URL no domínio tiktok.com sem abrir links externos diretamente.
- [`tiktok_get_user_stats`](#tiktok_get_user_stats): Lê resumo e estatísticas da conta TikTok conectada com nome de exibição e bio marcados como Untrusted.
- [`tiktok_list_accounts`](#tiktok_list_accounts): Lista apelidos e rótulos das contas TikTok cadastradas para o usuário autenticado, sem expor credenciais.
- [`tiktok_list_collab_invitations`](#tiktok_list_collab_invitations): Lista convites de colaboração recebidos (limite de 100 itens) com nomes e títulos marcados como Untrusted.
- [`tiktok_list_collab_posts`](#tiktok_list_collab_posts): Lista publicações em colaboração da conta (limite de 100 itens) com nomes e títulos marcados como Untrusted.
- [`tiktok_list_videos`](#tiktok_list_videos): Lista vídeos públicos do criador autenticado (1 a 20 por página); rascunhos e vídeos SELF_ONLY não aparecem nesta consulta.
- [`tiktok_query_creator_info`](#tiktok_query_creator_info): Consulta as regras de publicação da conta: níveis de privacidade permitidos (incluindo restrição a SELF_ONLY), duração máxima e interações.
- [`tiktok_query_videos`](#tiktok_query_videos): Consulta detalhes e métricas de 1 a 20 vídeos pelo identificador numérico exato em string, validando que os IDs retornados correspondem aos pedidos.
- [`tiktok_recent_videos_summary`](#tiktok_recent_videos_summary): Monta um painel paginado dos vídeos públicos recentes com métricas detalhadas em lotes de até 20 IDs.

### `destructive`

- [`tiktok_leave_collaboration`](#tiktok_leave_collaboration): Encerra definitivamente a participação da conta em uma colaboração aceita; o vídeo permanece publicado e a saída não pode ser desfeita.

### `publish`

- [`tiktok_publish_photo`](#tiktok_publish_photo): Publica diretamente um carrossel de 1 a 35 fotos por URL HTTPS (DIRECT_POST) após validar QueryCreatorInfo e obter confirmação humana completa.
- [`tiktok_publish_video`](#tiktok_publish_video): Publica diretamente um vídeo por URL HTTPS após validar QueryCreatorInfo, divulgação comercial e obter confirmação humana completa.

### `write`

- [`tiktok_cancel_url_pull`](#tiktok_cancel_url_pull): Cancela um download assíncrono em andamento de um publish_id após consultar o status atual na prévia.
- [`tiktok_respond_to_collab_invitation`](#tiktok_respond_to_collab_invitation): Aceita ou recusa um convite de colaboração após consultar o status atual e exibir aviso de vínculo público ao aceitar.
- [`tiktok_upload_photo_draft`](#tiktok_upload_photo_draft): Envia de 1 a 35 fotos por URL HTTPS para a caixa de entrada como rascunho (MEDIA_UPLOAD fixo, sem publicar no perfil).
- [`tiktok_upload_video_draft`](#tiktok_upload_video_draft): Envia um vídeo por URL HTTPS para a caixa de entrada como rascunho (publish=false fixo, sem publicar no perfil e sem ler arquivos locais).

## Ferramentas

### `tiktok_check_collab_eligibility`

Verifica se a conta TikTok conectada está elegível para participar de colaborações.

**Exemplo de pedido:** "minha conta do TikTok pode fazer colaborações?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.CheckCollabEligibility`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |

#### Retorno

Resultado da verificação de elegibilidade.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `eligible` | `boolean` | Indica se a conta está elegível. |
| `reason` | `object` | Motivo retornado pelo TikTok como Untrusted quando presente. |

### `tiktok_check_collab_username`

Verifica se um nome de usuário do TikTok pode receber convite de colaboração.

**Exemplo de pedido:** "posso convidar @parceiro_criador para uma colaboração no TikTok?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.CheckCollabUsername`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `creator_username` | `string` | Sim | Nome de usuário no TikTok (sem o prefixo @). (ex.: `parceiro_criador`) |

#### Retorno

Resultado da verificação do nome de usuário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `username` | `string` | Nome de usuário consultado sem @. |
| `invitable` | `boolean` | Indica se o usuário pode ser convidado. |
| `reason` | `object` | Motivo retornado pelo TikTok como Untrusted quando presente. |

### `tiktok_fetch_publish_status`

Consulta uma vez o status atual de um publish_id, separando publicação concluída, rascunho na caixa de entrada, processamento e falha.

**Exemplo de pedido:** "qual o status do envio pub_pull_1 no TikTok?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchPublishStatus`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `publish_id` | `string` | Sim | Identificador retornado pelo TikTok ao iniciar um envio ou publicação. (ex.: `pub_pull_1`) |

#### Retorno

Status normalizado do processamento no TikTok.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `publish_id` | `string` | Identificador consultado. |
| `status` | `string` | Status bruto retornado pelo TikTok. |
| `ready` | `boolean` | Verdadeiro quando o status é PUBLISH_COMPLETE. |
| `in_inbox` | `boolean` | Verdadeiro quando o conteúdo foi enviado como rascunho para a caixa de entrada (SEND_TO_USER_INBOX). |
| `failed` | `boolean` | Verdadeiro quando o status é FAILED. |
| `post_ids` | `array` | IDs públicos da publicação quando disponíveis. |

### `tiktok_get_collab_invitation_status`

Consulta o status atual de um convite de colaboração pelo item_id exato em string.

**Exemplo de pedido:** "verifique o status do convite de colaboração 7312345678901234567"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetCollabInvitationStatus`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `item_id` | `string` | Sim | Identificador numérico exato da publicação colaborativa, sempre como string. (ex.: `7312345678901234567`) |

#### Retorno

Estado atual do convite de colaboração.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `item_id` | `string` | Identificador exato do item. |
| `status` | `string` | Status atual do convite. |
| `creator_username` | `object` | Nome do criador como Untrusted quando presente. |

### `tiktok_get_oembed`

Busca metadados públicos oEmbed de uma URL no domínio tiktok.com sem abrir links externos diretamente.

**Exemplo de pedido:** "busque o oEmbed do vídeo https://www.tiktok.com/@creator/video/7312345678901234567"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetOEmbed`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `url` | `string` | Sim | URL pública HTTPS no domínio tiktok.com. (ex.: `https://www.tiktok.com/@creator/video/7312345678901234567`) |

#### Retorno

Metadados oEmbed com título, autor e HTML marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `url` | `string` | URL consultada. |
| `type` | `string` | Tipo de recurso retornado pelo oEmbed. |
| `provider_name` | `string` | Nome do provedor. |
| `embed_video_id` | `string` | Identificador do vídeo no embed. |

### `tiktok_get_user_stats`

Lê resumo e estatísticas da conta TikTok conectada com nome de exibição e bio marcados como Untrusted.

**Exemplo de pedido:** "mostre as estatísticas da minha conta do TikTok"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetUserStats`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `fields` | `array` | Não | Lista opcional de campos do perfil a consultar. (ex.: `["open_id", "display_name"]`) |

#### Retorno

Resumo do perfil e contadores de engajamento.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `open_id` | `string` | Identificador open_id do perfil. |
| `is_verified` | `boolean` | Indica se o perfil é verificado. |
| `follower_count` | `integer` | Total de seguidores quando informado. |
| `following_count` | `integer` | Total de contas seguidas quando informado. |
| `likes_count` | `integer` | Total de curtidas quando informado. |
| `video_count` | `integer` | Total de vídeos quando informado. |

### `tiktok_list_accounts`

Lista apelidos e rótulos das contas TikTok cadastradas para o usuário autenticado, sem expor credenciais.

**Exemplo de pedido:** "quais contas do TikTok estão configuradas?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas cadastradas para o usuário autenticado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Lista de apelidos e rótulos. |
| `count` | `integer` | Quantidade de contas retornadas. |
| `complete` | `boolean` | Indica que a lista está completa. |

### `tiktok_list_collab_invitations`

Lista convites de colaboração recebidos (limite de 100 itens) com nomes e títulos marcados como Untrusted.

**Exemplo de pedido:** "liste meus convites de colaboração no TikTok"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCollabInvitations`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |

#### Retorno

Lista de convites de colaboração.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `items` | `array` | Lista de convites ([] quando vazia). |
| `count` | `integer` | Quantidade de convites retornados. |
| `complete` | `boolean` | Indica se a listagem está completa. |

### `tiktok_list_collab_posts`

Lista publicações em colaboração da conta (limite de 100 itens) com nomes e títulos marcados como Untrusted.

**Exemplo de pedido:** "liste meus posts em colaboração no TikTok"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCollabPosts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |

#### Retorno

Lista de publicações colaborativas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `items` | `array` | Lista de posts ([] quando vazia). |
| `count` | `integer` | Quantidade de posts retornados. |
| `complete` | `boolean` | Indica se a listagem está completa. |

### `tiktok_list_videos`

Lista vídeos públicos do criador autenticado (1 a 20 por página); rascunhos e vídeos SELF_ONLY não aparecem nesta consulta.

**Exemplo de pedido:** "liste os vídeos públicos mais recentes da minha conta do TikTok"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListVideos`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `cursor` | `integer` | Não | Cursor de paginação retornado pela chamada anterior. (ex.: `1700000000`) |
| `max_count` | `integer` | Não | Quantidade máxima de vídeos por página (1 a 20, padrão 20). (ex.: `20`) |

#### Retorno

Página de vídeos públicos com cursor e sinalização de completude.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `items` | `array` | Vídeos públicos retornados ([] quando vazia). |
| `count` | `integer` | Quantidade de itens nesta página. |
| `cursor` | `integer` | Cursor para a próxima página quando presente. |
| `has_more` | `boolean` | Indica se existem mais páginas no TikTok. |
| `complete` | `boolean` | Verdadeiro somente quando has_more é explicitamente falso. |

### `tiktok_query_creator_info`

Consulta as regras de publicação da conta: níveis de privacidade permitidos (incluindo restrição a SELF_ONLY), duração máxima e interações.

**Exemplo de pedido:** "quais níveis de privacidade minha conta do TikTok aceita?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.QueryCreatorInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |

#### Retorno

Regras atuais de publicação do criador.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `privacy_level_options` | `array` | Lista de níveis de privacidade permitidos. |
| `self_only_restricted` | `boolean` | Verdadeiro quando a conta aceita apenas SELF_ONLY. |
| `max_video_post_duration_s` | `integer` | Duração máxima de vídeo em segundos. |

### `tiktok_query_videos`

Consulta detalhes e métricas de 1 a 20 vídeos pelo identificador numérico exato em string, validando que os IDs retornados correspondem aos pedidos.

**Exemplo de pedido:** "mostre as métricas do vídeo 7312345678901234567"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.QueryVideos`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `video_ids` | `array` | Sim | Lista de 1 a 20 identificadores numéricos exatos de vídeo como string. (ex.: `["7312345678901234567"]`) |

#### Retorno

Detalhes dos vídeos encontrados e lista de IDs ausentes.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `items` | `array` | Vídeos encontrados ([] quando vazia). |
| `count` | `integer` | Quantidade de vídeos retornados. |
| `missing_ids` | `array` | IDs pedidos que não foram retornados. |
| `complete` | `boolean` | Verdadeiro quando todos os IDs pedidos foram retornados. |

### `tiktok_recent_videos_summary`

Monta um painel paginado dos vídeos públicos recentes com métricas detalhadas em lotes de até 20 IDs.

**Exemplo de pedido:** "faça um resumo dos meus vídeos recentes do TikTok com visualizações e curtidas"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.RecentVideosSummary`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `cursor` | `integer` | Não | Cursor de paginação retornado pela chamada anterior. (ex.: `1700000000`) |
| `max_pages` | `integer` | Não | Quantidade máxima de páginas consultadas no resumo (1 a 5, padrão 1). (ex.: `1`) |
| `max_videos` | `integer` | Não | Quantidade máxima de vídeos retornados no resumo (1 a 100, padrão 20). (ex.: `20`) |
| `page_size` | `integer` | Não | Tamanho de cada página consultada no resumo (1 a 20, padrão 20). (ex.: `20`) |

#### Retorno

Resumo paginado de vídeos recentes e métricas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `items` | `array` | Vídeos com métricas ([] quando vazia). |
| `count` | `integer` | Quantidade de vídeos retornados. |
| `missing_ids` | `array` | IDs listados que não retornaram na consulta de detalhes. |
| `pages_fetched` | `integer` | Quantidade de páginas lidas. |
| `complete` | `boolean` | Indica se o resumo alcançou o fim sem truncar. |

### `tiktok_leave_collaboration`

Encerra definitivamente a participação da conta em uma colaboração aceita; o vídeo permanece publicado e a saída não pode ser desfeita.

**Exemplo de pedido:** "sair da colaboração 7312345678901234567 no TikTok"

- **Grupo:** `destructive`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithDestructive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("destructive")`
- **Métodos do SDK:** `Client.LeaveCollab`

#### Exemplo de prévia de confirmação

```text
IRREVERSIBLE: Leave TikTok collaboration 7312345678901234567 with @partner_creator on account Main TikTok Account (main).
Before: status=PENDING -> After: removed from collaboration (cannot be undone; the video itself remains posted).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `item_id` | `string` | Sim | Identificador numérico exato da publicação colaborativa, sempre como string. (ex.: `7312345678901234567`) |

#### Retorno

Confirmação da saída definitiva da colaboração.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `item_id` | `string` | Identificador da publicação colaborativa. |
| `left` | `boolean` | Indica que a saída foi confirmada. |
| `status` | `string` | Estado final (left_collaboration). |

### `tiktok_publish_photo`

Publica diretamente um carrossel de 1 a 35 fotos por URL HTTPS (DIRECT_POST) após validar QueryCreatorInfo e obter confirmação humana completa.

**Exemplo de pedido:** "publique o carrossel de fotos no TikTok com privacidade SELF_ONLY"

- **Grupo:** `publish`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.PublishPhotos`

#### Exemplo de prévia de confirmação

```text
Directly publish photo carousel (1 image(s)) to TikTok for account Main TikTok Account (main) (@creator_main).
Before: photo post not created -> After: DIRECT_POST submitted (PUBLIC_TO_EVERYONE).
Cover index: 0
Photo 1 URL: https://cdn.example.com/foto1.jpg
--- BEGIN Title (1 lines, 15 chars) ---
> Galeria oficial
--- END Title ---
--- BEGIN Description (1 lines, 19 chars) ---
> Fotos do lançamento
--- END Description ---
Privacy level: PUBLIC_TO_EVERYONE (allowed: PUBLIC_TO_EVERYONE, FOLLOWER_OF_CREATOR, SELF_ONLY)
Options: auto_add_music=OFF, disable_comment=OFF
Commercial disclosure: paid_partnership(brand_content_toggle)=OFF, own_brand(brand_organic_toggle)=OFF
PUBLIC VISIBILITY WARNING: Content will be visible to third parties under privacy_level=PUBLIC_TO_EVERYONE.
WARNING: The TikTok toolkit has no API tool to delete posts; removal must be done manually in the TikTok app or website.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `auto_add_music` | `boolean` | Não | - | Quando verdadeiro, adiciona música recomendada automaticamente em publicação direta de fotos. (ex.: `true`) |
| `brand_content_toggle` | `boolean` | Não | - | Quando verdadeiro, marca o post como parceria comercial paga de terceiros. (ex.: `false`) |
| `brand_organic_toggle` | `boolean` | Não | - | Quando verdadeiro, marca o post como promoção do próprio negócio do criador. (ex.: `false`) |
| `cover_index` | `integer` | Não | - | Índice baseado em zero na lista photo_urls usado como capa do carrossel (padrão 0). (ex.: `0`) |
| `description` | `string` | Não | - | Descrição do carrossel de fotos (limite de 4000 unidades UTF-16). (ex.: `Resumo em imagens do evento`) |
| `disable_comment` | `boolean` | Não | - | Quando verdadeiro, desativa comentários na publicação. (ex.: `false`) |
| `photo_urls` | `array` | Sim | - | Lista de 1 a 35 URLs HTTPS de imagens (JPG, JPEG ou WEBP) em domínio verificado no TikTok. (ex.: `["https://cdn.example.com/foto1.jpg"]`) |
| `privacy_level` | `string` | Sim | `PUBLIC_TO_EVERYONE` (Visível publicamente para qualquer pessoa no TikTok.); `MUTUAL_FOLLOW_FRIENDS` (Visível apenas para amigos mútuos.); `FOLLOWER_OF_CREATOR` (Visível apenas para seguidores do criador.); `SELF_ONLY` (Visível apenas para o próprio criador (obrigatório em apps não auditados).) | Nível de privacidade aceito pela conta conforme tiktok_query_creator_info. (ex.: `SELF_ONLY`) |
| `title` | `string` | Não | - | Título do carrossel de fotos (limite de 90 unidades UTF-16). (ex.: `Novidades da semana`) |

#### Retorno

Identificador da publicação direta enviada ao TikTok.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `publish_id` | `string` | Identificador para acompanhar com tiktok_fetch_publish_status. |
| `mode` | `string` | Modo de envio (DIRECT_POST). |
| `privacy_level` | `string` | Nível de privacidade aplicado. |
| `status` | `string` | Estado do envio (submitted_for_direct_publish). |

### `tiktok_publish_video`

Publica diretamente um vídeo por URL HTTPS após validar QueryCreatorInfo, divulgação comercial e obter confirmação humana completa.

**Exemplo de pedido:** "publique este vídeo no TikTok como SELF_ONLY"

- **Grupo:** `publish`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithPublish()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("publish")`
- **Métodos do SDK:** `Client.PublishVideo`

#### Exemplo de prévia de confirmação

```text
Directly publish video to TikTok for account Main TikTok Account (main) (@creator_main).
Before: video not posted -> After: direct publish submitted (PUBLIC_TO_EVERYONE).
Video URL: https://cdn.example.com/video.mp4
--- BEGIN Caption (1 lines, 18 chars) ---
> Lançamento oficial
--- END Caption ---
Privacy level: PUBLIC_TO_EVERYONE (allowed: PUBLIC_TO_EVERYONE, FOLLOWER_OF_CREATOR, SELF_ONLY)
Interactions: disable_comment=OFF, disable_duet=OFF, disable_stitch=OFF, is_aigc=OFF
Commercial disclosure: paid_partnership(brand_content_toggle)=OFF, own_brand(brand_organic_toggle)=ON
PUBLIC VISIBILITY WARNING: Content will be visible to third parties under privacy_level=PUBLIC_TO_EVERYONE.
WARNING: The TikTok toolkit has no API tool to delete posts; removal must be done manually in the TikTok app or website.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `brand_content_toggle` | `boolean` | Não | - | Quando verdadeiro, marca o post como parceria comercial paga de terceiros. (ex.: `false`) |
| `brand_organic_toggle` | `boolean` | Não | - | Quando verdadeiro, marca o post como promoção do próprio negócio do criador. (ex.: `false`) |
| `caption` | `string` | Não | - | Legenda do vídeo (limite de 2200 unidades UTF-16). (ex.: `Bastidores do lançamento`) |
| `disable_comment` | `boolean` | Não | - | Quando verdadeiro, desativa comentários na publicação. (ex.: `false`) |
| `disable_duet` | `boolean` | Não | - | Quando verdadeiro, desativa duetos no vídeo publicado. (ex.: `false`) |
| `disable_stitch` | `boolean` | Não | - | Quando verdadeiro, desativa costura (stitch) no vídeo publicado. (ex.: `false`) |
| `is_aigc` | `boolean` | Não | - | Quando verdadeiro, rotula o vídeo como conteúdo gerado por inteligência artificial. (ex.: `false`) |
| `privacy_level` | `string` | Sim | `PUBLIC_TO_EVERYONE` (Visível publicamente para qualquer pessoa no TikTok.); `MUTUAL_FOLLOW_FRIENDS` (Visível apenas para amigos mútuos.); `FOLLOWER_OF_CREATOR` (Visível apenas para seguidores do criador.); `SELF_ONLY` (Visível apenas para o próprio criador (obrigatório em apps não auditados).) | Nível de privacidade aceito pela conta conforme tiktok_query_creator_info. (ex.: `SELF_ONLY`) |
| `video_cover_timestamp_ms` | `integer` | Não | - | Instante em milissegundos usado como capa do vídeo. (ex.: `1500`) |
| `video_url` | `string` | Sim | - | URL pública HTTPS do vídeo em domínio verificado no TikTok (nunca caminho local). (ex.: `https://cdn.example.com/video.mp4`) |

#### Retorno

Identificador da publicação direta enviada ao TikTok.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `publish_id` | `string` | Identificador para acompanhar com tiktok_fetch_publish_status. |
| `privacy_level` | `string` | Nível de privacidade aplicado. |
| `status` | `string` | Estado do envio (submitted_for_direct_publish). |

### `tiktok_cancel_url_pull`

Cancela um download assíncrono em andamento de um publish_id após consultar o status atual na prévia.

**Exemplo de pedido:** "cancele o download da publicação pub_pull_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CancelURLPull`

#### Exemplo de prévia de confirmação

```text
Cancel active URL pull for publish_id pub_pull_1 on account Main TikTok Account (main).
Before: status=PROCESSING_DOWNLOAD -> After: URL pull canceled.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `publish_id` | `string` | Sim | Identificador retornado pelo TikTok ao iniciar um envio ou publicação. (ex.: `pub_pull_1`) |

#### Retorno

Confirmação do cancelamento do download por URL.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `publish_id` | `string` | Identificador da publicação cancelada. |
| `canceled` | `boolean` | Indica que o cancelamento foi confirmado. |
| `status` | `string` | Estado final (canceled). |

### `tiktok_respond_to_collab_invitation`

Aceita ou recusa um convite de colaboração após consultar o status atual e exibir aviso de vínculo público ao aceitar.

**Exemplo de pedido:** "aceite o convite de colaboração 7312345678901234567"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.RespondToCollabInvitation`

#### Exemplo de prévia de confirmação

```text
Respond to TikTok collaboration invitation 7312345678901234567 from @partner_creator on account Main TikTok Account (main).
Decision: accept (Before: PENDING -> After: ACCEPTED).
WARNING: Accepting links this TikTok profile publicly to the collaborative post.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `decision` | `string` | Sim | `accept` (Aceita o convite e vincula o perfil publicamente à publicação colaborativa.); `decline` (Recusa o convite sem vincular o perfil.) | Escolha explícita para responder ao convite de colaboração. (ex.: `accept`) |
| `item_id` | `string` | Sim | - | Identificador numérico exato da publicação colaborativa, sempre como string. (ex.: `7312345678901234567`) |

#### Retorno

Resultado da resposta ao convite.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `item_id` | `string` | Identificador da publicação colaborativa. |
| `decision` | `string` | Escolha aplicada (accept ou decline). |
| `status` | `string` | Estado final (accepted ou declined). |

### `tiktok_upload_photo_draft`

Envia de 1 a 35 fotos por URL HTTPS para a caixa de entrada como rascunho (MEDIA_UPLOAD fixo, sem publicar no perfil).

**Exemplo de pedido:** "envie estas duas fotos como rascunho para a minha caixa de entrada do TikTok"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.PublishPhotos`

#### Exemplo de prévia de confirmação

```text
Upload photo draft (2 image(s)) to TikTok inbox (NOT live on profile) for account Main TikTok Account (main).
Destination: creator inbox draft (MEDIA_UPLOAD).
Cover index: 0
Photo 1 URL: https://cdn.example.com/foto1.jpg
Photo 2 URL: https://cdn.example.com/foto2.webp
--- BEGIN Title (1 lines, 19 chars) ---
> Novidades da semana
--- END Title ---
--- BEGIN Description (1 lines, 27 chars) ---
> Resumo em imagens do evento
--- END Description ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `cover_index` | `integer` | Não | Índice baseado em zero na lista photo_urls usado como capa do carrossel (padrão 0). (ex.: `0`) |
| `description` | `string` | Não | Descrição do carrossel de fotos (limite de 4000 unidades UTF-16). (ex.: `Resumo em imagens do evento`) |
| `photo_urls` | `array` | Sim | Lista de 1 a 35 URLs HTTPS de imagens (JPG, JPEG ou WEBP) em domínio verificado no TikTok. (ex.: `["https://cdn.example.com/foto1.jpg"]`) |
| `title` | `string` | Não | Título do carrossel de fotos (limite de 90 unidades UTF-16). (ex.: `Novidades da semana`) |

#### Retorno

Identificador do envio para a caixa de entrada como rascunho.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `publish_id` | `string` | Identificador para acompanhar com tiktok_fetch_publish_status. |
| `mode` | `string` | Modo de envio (MEDIA_UPLOAD). |
| `destination` | `string` | Destino do envio (user_inbox). |
| `status` | `string` | Estado do envio (sent_to_inbox_draft). |
| `is_draft` | `boolean` | Sempre verdadeiro para rascunhos na caixa de entrada. |

### `tiktok_upload_video_draft`

Envia um vídeo por URL HTTPS para a caixa de entrada como rascunho (publish=false fixo, sem publicar no perfil e sem ler arquivos locais).

**Exemplo de pedido:** "envie este vídeo como rascunho para a caixa de entrada do TikTok"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `tiktokmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UploadVideo`

#### Exemplo de prévia de confirmação

```text
Upload video draft to TikTok inbox (NOT live on profile) for account Main TikTok Account (main).
Destination: creator inbox draft (SEND_TO_USER_INBOX, publish=false).
Video URL: https://cdn.example.com/video.mp4
--- BEGIN Caption (1 lines, 24 chars) ---
> Bastidores do lançamento
--- END Caption ---
Cover timestamp (ms): 1500
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta TikTok cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `main`) |
| `caption` | `string` | Não | Legenda do vídeo (limite de 2200 unidades UTF-16). (ex.: `Bastidores do lançamento`) |
| `video_cover_timestamp_ms` | `integer` | Não | Instante em milissegundos usado como capa do vídeo. (ex.: `1500`) |
| `video_url` | `string` | Sim | URL pública HTTPS do vídeo em domínio verificado no TikTok (nunca caminho local). (ex.: `https://cdn.example.com/video.mp4`) |

#### Retorno

Identificador do envio para a caixa de entrada como rascunho.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta TikTok. |
| `publish_id` | `string` | Identificador para acompanhar com tiktok_fetch_publish_status. |
| `destination` | `string` | Destino do envio (user_inbox). |
| `status` | `string` | Estado do envio (sent_to_inbox_draft). |
| `is_draft` | `boolean` | Sempre verdadeiro para rascunhos na caixa de entrada. |

