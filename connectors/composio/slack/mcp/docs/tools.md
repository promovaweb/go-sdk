# Ferramentas MCP do Slack pelo Composio

Referência completa das ferramentas MCP para ler canais, mensagens não lidas, threads e operar no Slack via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `default` | Não | Sim | habilitado por padrão | Perfil padrão somente leitura: contas, usuário conectado, canais, mensagens não lidas, busca, histórico, threads e usuários. |
| `write` | Não | Não | `slackmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita comum sob confirmação: adicionar/remover reações e editar texto de mensagens. |
| `delete` | Sim | Não | `slackmcp.WithDeleteMessage()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")` | Grupo isolado para exclusão permanente de mensagens sob confirmação com prévia do canal e do conteúdo. |
| `invite` | Sim | Não | `slackmcp.WithInviteUsers()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("invite")` | Grupo isolado para convidar usuários para um canal, resolvendo o nome de cada convidado na prévia. |
| `send` | Sim | Não | `slackmcp.WithSendMessage()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")` | Grupo isolado para enviar mensagens e responder em threads como a pessoa conectada, com aviso de alcance e bloqueio de menções em massa sem opt-in. |

## Sumário

### `default` (perfil padrão)

- [`slack_get_channel_info`](#slack_get_channel_info): Consulta metadados detalhados de um canal do Slack (nome, visibilidade, quantidade de membros, tópico e propósito).
- [`slack_get_conversation_history`](#slack_get_conversation_history): Lê o histórico recente de mensagens de um canal ou conversa direta do Slack.
- [`slack_get_thread_replies`](#slack_get_thread_replies): Lê as respostas de uma thread do Slack a partir do canal e do timestamp da mensagem raiz.
- [`slack_get_unread_from_user`](#slack_get_unread_from_user): Lista mensagens diretas não lidas recebidas de um usuário específico do Slack.
- [`slack_get_unread_messages`](#slack_get_unread_messages): Lista mensagens não lidas aguardando resposta em um canal do Slack.
- [`slack_get_workspace_user`](#slack_get_workspace_user): Retorna a identidade do usuário e do workspace conectados na conta Slack (User Token).
- [`slack_list_accounts`](#slack_list_accounts): Lista os apelidos de contas Slack configuradas para o usuário autenticado, sem expor chaves ou tokens.
- [`slack_list_channels`](#slack_list_channels): Lista canais públicos, privados ou conversas diretas visíveis para o usuário conectado no Slack.
- [`slack_list_users`](#slack_list_users): Lista os usuários do workspace do Slack para resolver nomes e IDs.
- [`slack_search_messages`](#slack_search_messages): Busca mensagens no Slack usando a sintaxe de pesquisa nativa (por exemplo, in:#geral from:@alice).

### `write`

- [`slack_add_reaction`](#slack_add_reaction): Adiciona uma reação de emoji a uma mensagem do Slack sob confirmação humana.
- [`slack_remove_reaction`](#slack_remove_reaction): Remove uma reação de emoji de uma mensagem do Slack sob confirmação humana.
- [`slack_update_message`](#slack_update_message): Edita o texto em Markdown de uma mensagem existente no Slack sob confirmação humana com prévia do texto anterior e do novo.

### `delete` (isolado)

- [`slack_delete_message`](#slack_delete_message): Apaga permanentemente uma mensagem do Slack (ação sem volta), exibindo canal, autor e texto na confirmação.

### `invite` (isolado)

- [`slack_invite_users`](#slack_invite_users): Convida um ou mais usuários para um canal do Slack, mostrando canal, contagem de membros e nomes resolvidos na confirmação.

### `send` (isolado)

- [`slack_reply_thread`](#slack_reply_thread): Responde em uma thread do Slack como a pessoa conectada, com aviso de alcance e bloqueio de menções em massa sem opt-in.
- [`slack_send_message`](#slack_send_message): Envia uma mensagem em Markdown para um canal ou DM do Slack como a pessoa conectada, exigindo confirmação humana com prévia completa.

## Ferramentas

### `slack_get_channel_info`

Consulta metadados detalhados de um canal do Slack (nome, visibilidade, quantidade de membros, tópico e propósito).

**Exemplo de pedido:** "quantas pessoas estão no canal C01GENERAL?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetConversationInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |

#### Retorno

Metadados verificados do canal (id, name, visibility, is_private, is_archived, num_members, topic e purpose).

### `slack_get_conversation_history`

Lê o histórico recente de mensagens de um canal ou conversa direta do Slack.

**Exemplo de pedido:** "mostre as últimas mensagens do canal C01GENERAL"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchConversationHistory`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |
| `latest` | `string` | Não | Timestamp limite final do intervalo de mensagens. (ex.: `1700000900.000000`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `oldest` | `string` | Não | Timestamp inicial do intervalo de mensagens. (ex.: `1700000000.000000`) |

#### Retorno

Lista paginada de mensagens da conversa com campos textuais marcados como Untrusted, has_more, next_cursor e complete.

### `slack_get_thread_replies`

Lê as respostas de uma thread do Slack a partir do canal e do timestamp da mensagem raiz.

**Exemplo de pedido:** "leia as respostas da thread 1700000000.000100 no canal C01GENERAL"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchThreadReplies`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `ts` | `string` | Sim | Timestamp da mensagem no Slack (por exemplo, 1700000000.000100). (ex.: `1700000000.000100`) |

#### Retorno

Lista paginada de respostas da thread com campos textuais marcados como Untrusted, has_more, next_cursor e complete.

### `slack_get_unread_from_user`

Lista mensagens diretas não lidas recebidas de um usuário específico do Slack.

**Exemplo de pedido:** "tenho mensagens diretas não lidas da U01ALICE?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetUnreadMessagesFromUser`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `user_id` | `string` | Sim | ID do usuário no Slack (por exemplo, U0123456789). (ex.: `U01ALICE`) |

#### Retorno

Lista de mensagens diretas não lidas enviadas pelo usuário informado, com has_more, next_cursor e complete.

### `slack_get_unread_messages`

Lista mensagens não lidas aguardando resposta em um canal do Slack.

**Exemplo de pedido:** "quais mensagens não lidas existem no canal C01GENERAL?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListUnreadChannelMessages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |

#### Retorno

Lista de mensagens não lidas do canal informado, com has_more, next_cursor e complete.

### `slack_get_workspace_user`

Retorna a identidade do usuário e do workspace conectados na conta Slack (User Token).

**Exemplo de pedido:** "qual usuário e workspace estão conectados no Slack?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.WhoAmI`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |

#### Retorno

Identidade do usuário e do workspace conectados (user_id, user, team_id, team e url).

### `slack_list_accounts`

Lista os apelidos de contas Slack configuradas para o usuário autenticado, sem expor chaves ou tokens.

**Exemplo de pedido:** "quais contas Slack estão configuradas?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de apelidos e rótulos de contas Slack cadastradas para o usuário autenticado, sem segredos.

### `slack_list_channels`

Lista canais públicos, privados ou conversas diretas visíveis para o usuário conectado no Slack.

**Exemplo de pedido:** "liste os canais ativos do Slack"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListAllChannels`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |
| `exclude_archived` | `boolean` | Não | Quando true, omite canais arquivados da listagem. (ex.: `true`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `types` | `string` | Não | Tipos de conversa separados por vírgula (public_channel, private_channel, mpim, im). (ex.: `public_channel,private_channel`) |

#### Retorno

Lista paginada de canais visíveis com id, name, visibility, is_archived, num_members, next_cursor e complete.

### `slack_list_users`

Lista os usuários do workspace do Slack para resolver nomes e IDs.

**Exemplo de pedido:** "liste os usuários do workspace no Slack"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListAllUsers`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `cursor` | `string` | Não | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_2`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |

#### Retorno

Lista paginada de usuários do workspace com id, name, real_name, display_name, is_bot, deleted, next_cursor e complete.

### `slack_search_messages`

Busca mensagens no Slack usando a sintaxe de pesquisa nativa (por exemplo, in:#geral from:@alice).

**Exemplo de pedido:** "busque mensagens sobre deploy no canal geral"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.SearchMessages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `limit` | `integer` | Não | - | Quantidade máxima de itens retornados por página (1 a 50, padrão 20). (ex.: `20`) |
| `page` | `integer` | Não | - | Número da página (a partir de 1) para paginação de busca. (ex.: `1`) |
| `query` | `string` | Sim | - | Consulta na sintaxe de busca do Slack (por exemplo, in:#geral from:@alice). (ex.: `deploy in:#geral`) |
| `sort` | `string` | Não | `score` (Ordena por relevância.); `timestamp` (Ordena por data e hora da mensagem.) | Critério de ordenação dos resultados da busca. (ex.: `timestamp`) |
| `sort_dir` | `string` | Não | `asc` (Ordem crescente (mais antigo primeiro).); `desc` (Ordem decrescente (mais recente primeiro).) | Direção da ordenação dos resultados da busca. (ex.: `desc`) |

#### Retorno

Resultados paginados da busca de mensagens com total, page, page_count, has_more e complete.

### `slack_add_reaction`

Adiciona uma reação de emoji a uma mensagem do Slack sob confirmação humana.

**Exemplo de pedido:** "adicione a reação thumbsup na mensagem 1700000000.000100 do canal C01GENERAL"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.AddReaction`

#### Exemplo de prévia de confirmação

```text
Add reaction :"thumbsup": on Slack
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
Message timestamp: "1700000000.000100"
Author: "Alice Silva" (U01ALICE)
--- BEGIN Message (1 lines, 41 chars) ---
> Deploy da versao 0.2.0 agendado para 18h.
--- END Message ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `name` | `string` | Sim | Nome do emoji da reação, sem dois-pontos (por exemplo, thumbsup). (ex.: `thumbsup`) |
| `timestamp` | `string` | Sim | Timestamp da mensagem no Slack (por exemplo, 1700000000.000100). (ex.: `1700000000.000100`) |

#### Retorno

Confirmação da adição da reação com account, channel, timestamp, name, added e log_id.

### `slack_remove_reaction`

Remove uma reação de emoji de uma mensagem do Slack sob confirmação humana.

**Exemplo de pedido:** "remova a reação thumbsup da mensagem 1700000000.000100 no canal C01GENERAL"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.RemoveReaction`

#### Exemplo de prévia de confirmação

```text
Remove reaction :"thumbsup": on Slack
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
Message timestamp: "1700000000.000100"
Author: "Alice Silva" (U01ALICE)
--- BEGIN Message (1 lines, 41 chars) ---
> Deploy da versao 0.2.0 agendado para 18h.
--- END Message ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `name` | `string` | Sim | Nome do emoji da reação, sem dois-pontos (por exemplo, thumbsup). (ex.: `thumbsup`) |
| `timestamp` | `string` | Sim | Timestamp da mensagem no Slack (por exemplo, 1700000000.000100). (ex.: `1700000000.000100`) |

#### Retorno

Confirmação da remoção da reação com account, channel, timestamp, name, removed e log_id.

### `slack_update_message`

Edita o texto em Markdown de uma mensagem existente no Slack sob confirmação humana com prévia do texto anterior e do novo.

**Exemplo de pedido:** "edite a mensagem 1700000000.000100 no canal C01GENERAL"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdateMessage`

#### Exemplo de prévia de confirmação

```text
Update Slack message
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
External sharing: internal workspace only (not shared externally)
Message timestamp: "1700000000.000100"
Author: "Alice Silva" (U01ALICE)
Allow broadcast mentions: false
--- BEGIN Current message (1 lines, 41 chars) ---
> Deploy da versao 0.2.0 agendado para 18h.
--- END Current message ---
--- BEGIN Updated message (1 lines, 29 chars) ---
> Deploy concluido com sucesso.
--- END Updated message ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `allow_broadcast_mentions` | `boolean` | Não | Precisa ser true para permitir menções em massa (@channel, @here, @everyone ou menções de grupo). (ex.: `false`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `markdown_text` | `string` | Sim | Novo texto em Markdown para substituir a mensagem existente. (ex.: `Atualização: deploy concluído.`) |
| `thread_ts` | `string` | Não | Timestamp da mensagem raiz da thread. (ex.: `1700000000.000100`) |
| `ts` | `string` | Sim | Timestamp da mensagem no Slack (por exemplo, 1700000000.000100). (ex.: `1700000000.000100`) |

#### Retorno

Confirmação da edição da mensagem com account, channel, ts, updated e log_id.

### `slack_delete_message`

Apaga permanentemente uma mensagem do Slack (ação sem volta), exibindo canal, autor e texto na confirmação.

**Exemplo de pedido:** "apague a mensagem 1700000000.000100 do canal C01GENERAL"

- **Grupo:** `delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithDeleteMessage()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete")`
- **Métodos do SDK:** `Client.DeleteMessage`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE Slack message (cannot be undone)
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
Message timestamp: "1700000000.000100"
Author: "Alice Silva" (U01ALICE)
Thread replies: 1 — WARNING: deleting this parent message leaves its 1 thread replies as an orphaned thread (replies remain visible in the thread, not deleted).
--- BEGIN Message to delete (1 lines, 41 chars) ---
> Deploy da versao 0.2.0 agendado para 18h.
--- END Message to delete ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `thread_ts` | `string` | Não | Timestamp da mensagem raiz da thread. (ex.: `1700000000.000100`) |
| `ts` | `string` | Sim | Timestamp da mensagem no Slack (por exemplo, 1700000000.000100). (ex.: `1700000000.000100`) |

#### Retorno

Confirmação da exclusão permanente da mensagem com account, channel, ts, deleted e log_id.

### `slack_invite_users`

Convida um ou mais usuários para um canal do Slack, mostrando canal, contagem de membros e nomes resolvidos na confirmação.

**Exemplo de pedido:** "convide U01ALICE e U02BOB para o canal C01GENERAL"

- **Grupo:** `invite` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithInviteUsers()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("invite")`
- **Métodos do SDK:** `Client.GetUserInfo`, `Client.InviteUsersToChannel`

#### Exemplo de prévia de confirmação

```text
Invite users to Slack channel
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
External sharing: internal workspace only (not shared externally)
Force partial invite: false
Users to invite (2):
- "Alice Silva" (U01ALICE) [WARNING: already in channel]
- "Bob Costa" (U02BOB)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `force` | `boolean` | Não | Quando true, continua convidando os IDs válidos mesmo que algum ID falhe. (ex.: `false`) |
| `users` | `array` | Sim | Lista de IDs de usuários do Slack a convidar (1 a 30). (ex.: `["U01ALICE", "U02BOB"]`) |

#### Retorno

Confirmação do convite com account, channel, users, invited e log_id.

### `slack_reply_thread`

Responde em uma thread do Slack como a pessoa conectada, com aviso de alcance e bloqueio de menções em massa sem opt-in.

**Exemplo de pedido:** "responda na thread 1700000000.000100 do canal C01GENERAL"

- **Grupo:** `send` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithSendMessage()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")`
- **Métodos do SDK:** `Client.ReplyThread`

#### Exemplo de prévia de confirmação

```text
Reply to Slack thread (as connected user)
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
External sharing: internal workspace only (not shared externally)
Thread parent timestamp: "1700000000.000100"
Broadcast to channel: false
Allow broadcast mentions: false
Unfurl links: default
Unfurl media: default
Parent author: "Alice Silva" (U01ALICE)
Parent message: "Deploy da versao 0.2.0 agendado para 18h."
--- BEGIN Reply (1 lines, 18 chars) ---
> Acompanhando aqui.
--- END Reply ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `allow_broadcast_mentions` | `boolean` | Não | Precisa ser true para permitir menções em massa (@channel, @here, @everyone ou menções de grupo). (ex.: `false`) |
| `broadcast_to_channel` | `boolean` | Não | Quando true, também publica a resposta da thread no canal principal. (ex.: `false`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `markdown` | `string` | Sim | Conteúdo da mensagem em Markdown do Slack. (ex.: `Bom dia! A release 0.2.0 foi publicada.`) |
| `thread_ts` | `string` | Sim | Timestamp da mensagem raiz da thread. (ex.: `1700000000.000100`) |
| `unfurl_links` | `boolean` | Não | Controla a prévia automática de links na mensagem. (ex.: `false`) |
| `unfurl_media` | `boolean` | Não | Controla a prévia automática de mídia na mensagem. (ex.: `false`) |

#### Retorno

Confirmação do envio da resposta na thread com account, channel, ts, thread_ts, sent e log_id.

### `slack_send_message`

Envia uma mensagem em Markdown para um canal ou DM do Slack como a pessoa conectada, exigindo confirmação humana com prévia completa.

**Exemplo de pedido:** "envie uma mensagem no canal C01GENERAL avisando da release"

- **Grupo:** `send` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `slackmcp.WithSendMessage()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")`
- **Métodos do SDK:** `Client.WriteMessage`

#### Exemplo de prévia de confirmação

```text
Send Slack message (as connected user)
Account: "work" ("Work Slack")
Channel: "#geral" (C01GENERAL, public) — visible to 42 members
External sharing: internal workspace only (not shared externally)
Allow broadcast mentions: false
Unfurl links: default
Unfurl media: default
--- BEGIN Message (1 lines, 39 chars) ---
> Bom dia! A release 0.2.0 foi publicada.
--- END Message ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Slack cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `work`) |
| `allow_broadcast_mentions` | `boolean` | Não | Precisa ser true para permitir menções em massa (@channel, @here, @everyone ou menções de grupo). (ex.: `false`) |
| `channel` | `string` | Sim | ID do canal, grupo privado ou conversa direta no Slack (por exemplo, C0123456789). (ex.: `C01GENERAL`) |
| `markdown` | `string` | Sim | Conteúdo da mensagem em Markdown do Slack. (ex.: `Bom dia! A release 0.2.0 foi publicada.`) |
| `unfurl_links` | `boolean` | Não | Controla a prévia automática de links na mensagem. (ex.: `false`) |
| `unfurl_media` | `boolean` | Não | Controla a prévia automática de mídia na mensagem. (ex.: `false`) |

#### Retorno

Confirmação do envio da mensagem com account, channel, ts, sent e log_id.

