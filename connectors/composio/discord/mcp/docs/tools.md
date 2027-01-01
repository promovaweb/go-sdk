# Ferramentas MCP do Discord Bot pelo Composio

Referência completa das ferramentas MCP para consulta de servidores, canais, mensagens, membros e escrita protegida no Discord Bot via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista contas Discord Bot cadastradas para o usuário autenticado. |
| `channels` | Não | Sim | habilitado por padrão | Lista canais, consulta detalhes de um canal e lista tópicos ativos do servidor. |
| `guilds` | Não | Sim | habilitado por padrão | Consulta o servidor conectado ao bot, detalhes do servidor e cargos cadastrados. |
| `members` | Não | Sim | habilitado por padrão | Lista membros de um servidor com paginação por cursor. |
| `messages` | Não | Sim | habilitado por padrão | Lista mensagens de um canal com paginação por cursor e consulta uma mensagem específica com marcação Untrusted. |
| `messages_write` | Sim | Não | `discordmcp.WithMessagesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messages_write")` | Grupo isolado para enviar mensagens, editar mensagens existentes, abrir tópicos públicos e adicionar reações sob confirmação humana. |
| `permanent_delete` | Sim | Não | `discordmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")` | Grupo isolado para exclusão permanente de uma mensagem no Discord sob confirmação humana. |

## Sumário

### `accounts` (perfil padrão)

- [`discord_list_accounts`](#discord_list_accounts): Lista as contas Discord Bot cadastradas para o usuário autenticado.

### `channels` (perfil padrão)

- [`discord_get_channel`](#discord_get_channel): Consulta os detalhes de um canal do Discord pelo seu ID snowflake.
- [`discord_list_active_threads`](#discord_list_active_threads): Lista os tópicos ativos em um servidor (guild) do Discord.
- [`discord_list_channels`](#discord_list_channels): Lista os canais de um servidor (guild) do Discord.

### `guilds` (perfil padrão)

- [`discord_get_connected_guild`](#discord_get_connected_guild): Consulta o servidor (guild) conectado à conta do Discord Bot.
- [`discord_get_guild`](#discord_get_guild): Consulta os detalhes de um servidor (guild) pelo seu ID snowflake, opcionalmente com contagens aproximadas.
- [`discord_list_roles`](#discord_list_roles): Lista os cargos (roles) configurados em um servidor (guild) do Discord.

### `members` (perfil padrão)

- [`discord_list_members`](#discord_list_members): Lista membros de um servidor (guild) com paginação por cursor (after).

### `messages` (perfil padrão)

- [`discord_get_message`](#discord_get_message): Consulta uma mensagem específica de um canal pelo ID do canal e pelo ID da mensagem.
- [`discord_list_messages`](#discord_list_messages): Lista mensagens recentes de um canal com paginação opcional por before, after ou around.

### `messages_write` (isolado)

- [`discord_add_reaction`](#discord_add_reaction): Adiciona uma reação de emoji a uma mensagem específica após confirmação exibindo o canal e a mensagem de destino.
- [`discord_create_thread`](#discord_create_thread): Cria um tópico público em um canal após confirmação exibindo o canal pelo nome, o nome do tópico e o tempo de autoarquivamento.
- [`discord_edit_message`](#discord_edit_message): Edita o texto de uma mensagem existente após confirmação exibindo canal, autor, texto atual e novo texto.
- [`discord_send_message`](#discord_send_message): Envia uma mensagem de texto para um canal (com resposta opcional) após confirmação exibindo o canal pelo nome, o texto completo e aviso de visibilidade no canal.

### `permanent_delete` (isolado)

- [`discord_delete_message`](#discord_delete_message): Apaga permanentemente uma mensagem de um canal após confirmação exibindo canal, autor, texto e anexos que serão perdidos.

## Ferramentas

### `discord_list_accounts`

Lista as contas Discord Bot cadastradas para o usuário autenticado.

**Exemplo de pedido:** "quais contas do Discord estão configuradas?"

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

### `discord_get_channel`

Consulta os detalhes de um canal do Discord pelo seu ID snowflake.

**Exemplo de pedido:** "mostre os detalhes do canal 2001"

- **Grupo:** `channels`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.GetChannel`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |

#### Retorno

Detalhes do canal consultado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel` | `object` | Resumo do canal com nome e tópico marcados como Untrusted. |

### `discord_list_active_threads`

Lista os tópicos ativos em um servidor (guild) do Discord.

**Exemplo de pedido:** "liste os tópicos ativos do servidor 1001"

- **Grupo:** `channels`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.GetActiveGuildThreads`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `guild_id` | `string` | Sim | Identificador snowflake do servidor (guild) no Discord. (ex.: `1001`) |

#### Retorno

Lista de tópicos ativos do servidor.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `guild_id` | `string` | ID snowflake do servidor. |
| `items` | `array` | Lista de tópicos ativos (nunca nula). |
| `complete` | `boolean` | Indica se a listagem retornou todos os itens disponíveis. |

### `discord_list_channels`

Lista os canais de um servidor (guild) do Discord.

**Exemplo de pedido:** "liste os canais do servidor 1001"

- **Grupo:** `channels`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.ListGuildChannels`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `guild_id` | `string` | Sim | Identificador snowflake do servidor (guild) no Discord. (ex.: `1001`) |

#### Retorno

Lista de canais do servidor.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `guild_id` | `string` | ID snowflake do servidor. |
| `items` | `array` | Lista de canais (nunca nula). |
| `complete` | `boolean` | Indica se a listagem retornou todos os itens disponíveis. |

### `discord_get_connected_guild`

Consulta o servidor (guild) conectado à conta do Discord Bot.

**Exemplo de pedido:** "qual servidor do Discord está conectado nessa conta?"

- **Grupo:** `guilds`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.GetConnectedGuild`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |

#### Retorno

Identificador e nome do servidor conectado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `guild_id` | `string` | ID snowflake do servidor conectado. |
| `name` | `object` | Nome do servidor conectado (Untrusted). |

### `discord_get_guild`

Consulta os detalhes de um servidor (guild) pelo seu ID snowflake, opcionalmente com contagens aproximadas.

**Exemplo de pedido:** "mostre os detalhes do servidor 1001 com contagens de membros"

- **Grupo:** `guilds`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.GetGuild`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `guild_id` | `string` | Sim | Identificador snowflake do servidor (guild) no Discord. (ex.: `1001`) |
| `with_counts` | `boolean` | Não | Quando verdadeiro, inclui estimativas aproximadas de membros totais e online. (ex.: `true`) |

#### Retorno

Detalhes do servidor consultado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `guild` | `object` | Resumo do servidor com nome e descrição marcados como Untrusted. |

### `discord_list_roles`

Lista os cargos (roles) configurados em um servidor (guild) do Discord.

**Exemplo de pedido:** "liste os cargos do servidor 1001"

- **Grupo:** `guilds`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.ListGuildRoles`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `guild_id` | `string` | Sim | Identificador snowflake do servidor (guild) no Discord. (ex.: `1001`) |

#### Retorno

Lista de cargos do servidor.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `guild_id` | `string` | ID snowflake do servidor. |
| `items` | `array` | Lista de cargos (nunca nula). |
| `complete` | `boolean` | Indica se a listagem retornou todos os itens disponíveis. |

### `discord_list_members`

Lista membros de um servidor (guild) com paginação por cursor (after).

**Exemplo de pedido:** "liste os membros do servidor 1001"

- **Grupo:** `members`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.ListGuildMembers`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `after` | `string` | Não | ID snowflake para paginar registros posteriores a este identificador. (ex.: `3001`) |
| `guild_id` | `string` | Sim | Identificador snowflake do servidor (guild) no Discord. (ex.: `1001`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |

#### Retorno

Página de membros do servidor.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `guild_id` | `string` | ID snowflake do servidor. |
| `items` | `array` | Lista de membros retornados (nunca nula). |
| `complete` | `boolean` | Indica se não há mais páginas conhecidas. |
| `next_after` | `string` | Cursor snowflake para a próxima página quando houver mais registros. |

### `discord_get_message`

Consulta uma mensagem específica de um canal pelo ID do canal e pelo ID da mensagem.

**Exemplo de pedido:** "leia a mensagem 3001 do canal 2001"

- **Grupo:** `messages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.GetMessage`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `message_id` | `string` | Sim | Identificador snowflake da mensagem no Discord. (ex.: `3001`) |

#### Retorno

Detalhes da mensagem consultada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `message` | `object` | Resumo da mensagem com autor, conteúdo e anexos marcados como Untrusted. |

### `discord_list_messages`

Lista mensagens recentes de um canal com paginação opcional por before, after ou around.

**Exemplo de pedido:** "mostre as últimas mensagens do canal 2001"

- **Grupo:** `messages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `BotClient.ListMessages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `after` | `string` | Não | ID snowflake para paginar registros posteriores a este identificador. (ex.: `3001`) |
| `around` | `string` | Não | ID snowflake para buscar mensagens ao redor deste identificador. (ex.: `3001`) |
| `before` | `string` | Não | ID snowflake para paginar mensagens anteriores a este identificador. (ex.: `3001`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |

#### Retorno

Página de mensagens do canal.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel_id` | `string` | ID snowflake do canal. |
| `items` | `array` | Lista de mensagens (nunca nula) com texto e autor marcados como Untrusted. |
| `complete` | `boolean` | Indica se a página retornada esgotou o limite solicitado. |
| `next_before` | `string` | Cursor snowflake da mensagem mais antiga para continuar paginando com before. |

### `discord_add_reaction`

Adiciona uma reação de emoji a uma mensagem específica após confirmação exibindo o canal e a mensagem de destino.

**Exemplo de pedido:** "adicione a reação ✅ na mensagem 3001 do canal 2001"

- **Grupo:** `messages_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `discordmcp.WithMessagesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messages_write")`
- **Métodos do SDK:** `BotClient.AddMyMessageReaction`

#### Exemplo de prévia de confirmação

```text
Add Discord reaction on account comunidade ("Servidor Comunidade")
Server: "Comunidade Promovaweb" (id=1001)
Channel: #"geral" (id=2001) | Message ID: 3001
Author: "Promovaweb Bot" (@promovaweb_bot, id=9001)
Emoji: "✅"
--- BEGIN Target message (1 lines, 50 chars) ---
> Conteúdo da mensagem com segredo Bearer [REDACTED]
--- END Target message ---
Effect: Adds this emoji reaction from the bot to the message.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `emoji` | `string` | Sim | Emoji Unicode ou identificador de emoji personalizado do servidor. (ex.: `✅`) |
| `message_id` | `string` | Sim | Identificador snowflake da mensagem no Discord. (ex.: `3001`) |

#### Retorno

Confirmação da reação adicionada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel_id` | `string` | ID snowflake do canal. |
| `message_id` | `string` | ID snowflake da mensagem. |
| `emoji` | `string` | Emoji adicionado. |
| `status` | `string` | Estado final da operação (reacted). |

### `discord_create_thread`

Cria um tópico público em um canal após confirmação exibindo o canal pelo nome, o nome do tópico e o tempo de autoarquivamento.

**Exemplo de pedido:** "crie um tópico chamado Suporte Go SDK no canal 2001"

- **Grupo:** `messages_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `discordmcp.WithMessagesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messages_write")`
- **Métodos do SDK:** `BotClient.CreateThread`

#### Exemplo de prévia de confirmação

```text
Create Discord thread on account comunidade ("Servidor Comunidade")
Server: "Comunidade Promovaweb" (id=1001)
Parent channel: #"geral" (id=2001)
Thread name: "Suporte Go SDK"
Auto-archive duration: 1440 minutes
WARNING: Visible to all members with access to #"geral" (including external server members).
Effect: Creates a new thread visible to channel members.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `auto_archive_duration` | `integer` | Não | `60` (Arquiva automaticamente após uma hora sem atividade.); `1440` (Arquiva automaticamente após vinte e quatro horas sem atividade.); `4320` (Arquiva automaticamente após três dias sem atividade.); `10080` (Arquiva automaticamente após sete dias sem atividade.) | Tempo em minutos até arquivar o tópico automaticamente por inatividade. (ex.: `1440`) |
| `channel_id` | `string` | Sim | - | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `name` | `string` | Sim | - | Nome do novo tópico público a ser criado no canal (até 100 caracteres Unicode). (ex.: `Suporte Go SDK`) |

#### Retorno

Resumo do tópico criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel_id` | `string` | ID snowflake do canal pai. |
| `thread_id` | `string` | ID snowflake do tópico criado. |
| `name` | `object` | Nome do tópico criado (Untrusted). |
| `status` | `string` | Estado final da operação (created). |

### `discord_edit_message`

Edita o texto de uma mensagem existente após confirmação exibindo canal, autor, texto atual e novo texto.

**Exemplo de pedido:** "edite a mensagem 3001 no canal 2001 para Texto corrigido da mensagem."

- **Grupo:** `messages_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `discordmcp.WithMessagesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messages_write")`
- **Métodos do SDK:** `BotClient.UpdateMessage`

#### Exemplo de prévia de confirmação

```text
Edit Discord message 3001 on account comunidade ("Servidor Comunidade")
Server: "Comunidade Promovaweb" (id=1001)
Channel: #"geral" (id=2001)
Author: "Promovaweb Bot" (@promovaweb_bot, id=9001)
--- BEGIN Before (1 lines, 50 chars) ---
> Conteúdo da mensagem com segredo Bearer [REDACTED]
--- END Before ---
--- BEGIN After (1 lines, 28 chars) ---
> Texto corrigido da mensagem.
--- END After ---
WARNING: Updated message remains visible to all members with access to #"geral".
Effect: Replaces the existing message content in Discord.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `content` | `string` | Sim | Texto completo da mensagem (até 2000 caracteres Unicode). (ex.: `Aviso importante para o canal geral.`) |
| `message_id` | `string` | Sim | Identificador snowflake da mensagem no Discord. (ex.: `3001`) |

#### Retorno

Resumo da mensagem atualizada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel_id` | `string` | ID snowflake do canal. |
| `message_id` | `string` | ID snowflake da mensagem editada. |
| `status` | `string` | Estado final da operação (edited). |

### `discord_send_message`

Envia uma mensagem de texto para um canal (com resposta opcional) após confirmação exibindo o canal pelo nome, o texto completo e aviso de visibilidade no canal.

**Exemplo de pedido:** "envie uma mensagem no canal 2001 avisando sobre a manutenção"

- **Grupo:** `messages_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `discordmcp.WithMessagesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("messages_write")`
- **Métodos do SDK:** `BotClient.CreateMessage`

#### Exemplo de prévia de confirmação

```text
Send Discord message on account comunidade ("Servidor Comunidade")
Server: "Comunidade Promovaweb" (id=1001)
Channel: #"geral" (id=2001)
Reply to: message 3001 by "Promovaweb Bot" (@promovaweb_bot, id=9001)
Replied user notification: off (replied_user=false; the replied author will NOT be pinged)
--- BEGIN Replied message (1 lines, 50 chars) ---
> Conteúdo da mensagem com segredo Bearer [REDACTED]
--- END Replied message ---
--- BEGIN Message content (1 lines, 36 chars) ---
> Aviso importante para o canal geral.
--- END Message content ---
WARNING: Visible to all members with access to #"geral" (including external server members).
Effect: Publishes this message immediately in the Discord channel.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `content` | `string` | Sim | Texto completo da mensagem (até 2000 caracteres Unicode). (ex.: `Aviso importante para o canal geral.`) |
| `reply_to_message_id` | `string` | Não | Identificador snowflake opcional da mensagem à qual responder. (ex.: `3001`) |

#### Retorno

Resumo da mensagem enviada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel_id` | `string` | ID snowflake do canal. |
| `message_id` | `string` | ID snowflake da mensagem criada. |
| `status` | `string` | Estado final da operação (sent). |

### `discord_delete_message`

Apaga permanentemente uma mensagem de um canal após confirmação exibindo canal, autor, texto e anexos que serão perdidos.

**Exemplo de pedido:** "apague a mensagem 3001 do canal 2001"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `discordmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `BotClient.DeleteMessage`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Discord message 3001 on account comunidade ("Servidor Comunidade") (irreversible)
Server: "Comunidade Promovaweb" (id=1001)
Channel: #"geral" (id=2001)
Author: "Promovaweb Bot" (@promovaweb_bot, id=9001)
--- BEGIN Message content (1 lines, 50 chars) ---
> Conteúdo da mensagem com segredo Bearer [REDACTED]
--- END Message content ---
Effect: Permanently removes this message and its attachments from Discord. This action cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Discord Bot cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `comunidade`) |
| `channel_id` | `string` | Sim | Identificador snowflake do canal no Discord. (ex.: `2001`) |
| `message_id` | `string` | Sim | Identificador snowflake da mensagem no Discord. (ex.: `3001`) |

#### Retorno

Confirmação da exclusão permanente.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Discord Bot. |
| `channel_id` | `string` | ID snowflake do canal. |
| `message_id` | `string` | ID snowflake da mensagem removida. |
| `status` | `string` | Estado final da operação (deleted). |

