# Ferramentas MCP do Gmail pelo Composio

Referência completa das ferramentas MCP para triagem, leitura, rascunhos, organização e envio protegido de e-mails no Gmail via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista contas Gmail cadastradas para o usuário autenticado e consulta o resumo da caixa de entrada. |
| `drafts` | Não | Sim | habilitado por padrão | Lista rascunhos pendentes e lê o conteúdo completo de um rascunho com marcação Untrusted. |
| `inbox` | Não | Sim | habilitado por padrão | Consulta mensagens não lidas de hoje, busca por pessoa/assunto/período e lê mensagens e conversas inteiras com proteção contra HTML escondido. |
| `labels` | Não | Sim | habilitado por padrão | Lista marcadores de sistema e do usuário com totais de mensagens e não lidas. |
| `attachments` | Não | Não | `sdkmcp.WithGroups("attachments")` | Baixa anexos em memória com limite rígido de 2 MiB, sem gravar em disco nem abrir URLs remotas. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita comum sob confirmação: criar e atualizar rascunhos, gerenciar marcadores, mover para a Lixeira, restaurar e arquivar ou enviar para a Lixeira em lote (máximo 20). |
| `permanent_delete` | Sim | Não | `gmailmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")` | Grupo isolado para exclusão permanente de mensagens, conversas, lotes (até 20), rascunhos e marcadores, sem passar pela Lixeira. |
| `send` | Sim | Não | `gmailmcp.WithSendEmail()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")` | Grupo isolado para enviar e-mails, responder (incluindo responder a todos), encaminhar e enviar rascunhos, com confirmação completa e destaque para destinatários fora da conversa. |

## Sumário

### `accounts` (perfil padrão)

- [`gmail_get_profile`](#gmail_get_profile): Obtém o endereço de e-mail da caixa conectada e os totais de mensagens e conversas.
- [`gmail_list_accounts`](#gmail_list_accounts): Lista os apelidos e rótulos das contas Gmail cadastradas para o usuário autenticado, sem expor chaves.

### `drafts` (perfil padrão)

- [`gmail_get_draft`](#gmail_get_draft): Lê um rascunho pendente por completo, marcando assunto, destinatários, corpo e nomes de anexos como Untrusted.
- [`gmail_list_drafts`](#gmail_list_drafts): Lista os rascunhos pendentes na caixa de entrada com assunto, destinatário e trecho marcados como Untrusted.

### `inbox` (perfil padrão)

- [`gmail_get_message`](#gmail_get_message): Lê uma mensagem específica removendo texto escondido em HTML, marcando assunto, corpo, remetente e nomes de anexo como Untrusted e sem abrir links ou imagens.
- [`gmail_get_thread`](#gmail_get_thread): Lê uma conversa inteira do Gmail em ordem cronológica, higienizando HTML escondido e listando todos os participantes.
- [`gmail_get_today_unread`](#gmail_get_today_unread): Lista as mensagens não lidas que chegaram hoje no fuso America/Sao_Paulo, com assunto, remetente e resumo marcados como Untrusted.
- [`gmail_list_threads`](#gmail_list_threads): Lista conversas (threads) do Gmail com filtro opcional na sintaxe de busca.
- [`gmail_search_messages`](#gmail_search_messages): Busca mensagens por remetente, destinatário, assunto, período (YYYY-MM-DD em America/Sao_Paulo), marcadores ou consulta Gmail.

### `labels` (perfil padrão)

- [`gmail_list_labels`](#gmail_list_labels): Lista todos os marcadores de sistema e do usuário no Gmail com totais de mensagens e não lidas.

### `attachments`

- [`gmail_download_attachment`](#gmail_download_attachment): Baixa um anexo em memória com limite máximo de 2 MiB, sem gravar em disco e sem abrir URLs remotas.

### `write`

- [`gmail_archive_messages`](#gmail_archive_messages): Arquiva de 1 a 20 mensagens removendo o marcador INBOX; a confirmação exibe remetente e assunto de cada mensagem.
- [`gmail_batch_trash_messages`](#gmail_batch_trash_messages): Move de 1 a 20 mensagens para a Lixeira em lote; a confirmação exibe remetente e assunto de cada mensagem.
- [`gmail_create_draft`](#gmail_create_draft): Cria um novo rascunho no Gmail mediante confirmação humana, sem enviar o e-mail.
- [`gmail_create_label`](#gmail_create_label): Cria um novo marcador de usuário no Gmail sob confirmação.
- [`gmail_modify_message_labels`](#gmail_modify_message_labels): Adiciona ou remove marcadores de uma mensagem (por exemplo, marcar como lida ou aplicar etiqueta).
- [`gmail_modify_thread_labels`](#gmail_modify_thread_labels): Adiciona ou remove marcadores de uma conversa inteira.
- [`gmail_trash_message`](#gmail_trash_message): Move uma mensagem para a Lixeira do Gmail (reversível dentro do prazo de retenção), com confirmação exibindo remetente e assunto.
- [`gmail_trash_thread`](#gmail_trash_thread): Move uma conversa inteira para a Lixeira do Gmail, listando as mensagens na confirmação.
- [`gmail_untrash_message`](#gmail_untrash_message): Restaura uma mensagem da Lixeira do Gmail mediante confirmação.
- [`gmail_untrash_thread`](#gmail_untrash_thread): Restaura uma conversa inteira da Lixeira do Gmail mediante confirmação.
- [`gmail_update_draft`](#gmail_update_draft): Substitui o conteúdo de um rascunho existente mostrando os dados atuais e o texto novo completo na confirmação.
- [`gmail_update_label`](#gmail_update_label): Atualiza o nome ou a visibilidade de um marcador existente do usuário sob confirmação.

### `permanent_delete` (isolado)

- [`gmail_batch_delete_messages`](#gmail_batch_delete_messages): Apaga permanentemente de 1 a 20 mensagens sem passar pela Lixeira; a confirmação exibe remetente e assunto de cada mensagem.
- [`gmail_delete_draft`](#gmail_delete_draft): Apaga permanentemente um rascunho do Gmail (grupo isolado permanent_delete).
- [`gmail_delete_label`](#gmail_delete_label): Apaga permanentemente um marcador criado pelo usuário sem apagar as mensagens marcadas (grupo isolado permanent_delete).
- [`gmail_delete_message`](#gmail_delete_message): Apaga permanentemente uma mensagem do Gmail sem passar pela Lixeira (grupo isolado permanent_delete).
- [`gmail_delete_thread`](#gmail_delete_thread): Apaga permanentemente uma conversa inteira do Gmail sem passar pela Lixeira (grupo isolado permanent_delete).

### `send` (isolado)

- [`gmail_forward_message`](#gmail_forward_message): Encaminha uma mensagem existente (grupo isolado send), listando todos os destinatários sem corte, destacando destinatários fora da conversa original e exibindo anexos e corpo inteiro.
- [`gmail_reply_to_thread`](#gmail_reply_to_thread): Responde a uma conversa existente (grupo isolado send), suportando responder a todos listando cada pessoa e destacando destinatários fora da conversa.
- [`gmail_send_draft`](#gmail_send_draft): Envia um rascunho existente (grupo isolado send) após carregar e exibir todos os destinatários sem corte, assunto, corpo inteiro e anexos.
- [`gmail_send_email`](#gmail_send_email): Envia um novo e-mail (grupo isolado send), exibindo na confirmação conta, todos os destinatários (Para, CC, CCO sem corte), assunto, corpo inteiro e anexos.

## Ferramentas

### `gmail_get_profile`

Obtém o endereço de e-mail da caixa conectada e os totais de mensagens e conversas.

**Exemplo de pedido:** "qual é o endereço e o total de mensagens da minha caixa do Gmail?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetProfile`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |

#### Retorno

Resumo da caixa de entrada autenticada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `email_address` | `string` | Endereço de e-mail autenticado. |
| `messages_total` | `integer` | Total de mensagens na caixa. |
| `threads_total` | `integer` | Total de conversas na caixa. |
| `history_id` | `string` | Identificador atual do histórico da caixa. |

### `gmail_list_accounts`

Lista os apelidos e rótulos das contas Gmail cadastradas para o usuário autenticado, sem expor chaves.

**Exemplo de pedido:** "quais contas do Gmail estão disponíveis neste servidor?"

- **Grupo:** `accounts`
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
| `accounts` | `array` | Contas cadastradas com alias e label. |
| `count` | `integer` | Total de contas retornadas. |
| `complete` | `boolean` | Sempre true. |

### `gmail_get_draft`

Lê um rascunho pendente por completo, marcando assunto, destinatários, corpo e nomes de anexos como Untrusted.

**Exemplo de pedido:** "mostre o conteúdo completo do rascunho dr_1"

- **Grupo:** `drafts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetDraft`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `draft_id` | `string` | Sim | Identificador do rascunho no Gmail. (ex.: `dr_1`) |

#### Retorno

Detalhes do rascunho com campos externos marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `draft_id` | `string` | ID do rascunho. |
| `subject` | `object` | Assunto marcado como Untrusted. |
| `body` | `object` | Corpo higienizado e marcado como Untrusted. |
| `attachments` | `array` | Metadados dos anexos. |

### `gmail_list_drafts`

Lista os rascunhos pendentes na caixa de entrada com assunto, destinatário e trecho marcados como Untrusted.

**Exemplo de pedido:** "quais rascunhos estão pendentes no meu Gmail?"

- **Grupo:** `drafts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListDrafts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 50; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Lista paginada de rascunhos pendentes.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `drafts` | `array` | Rascunhos encontrados. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se todas as páginas foram lidas. |

### `gmail_get_message`

Lê uma mensagem específica removendo texto escondido em HTML, marcando assunto, corpo, remetente e nomes de anexo como Untrusted e sem abrir links ou imagens.

**Exemplo de pedido:** "leia a mensagem msg_1 por completo"

- **Grupo:** `inbox`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMessage`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |

#### Retorno

Conteúdo higienizado da mensagem e metadados dos anexos.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem. |
| `thread_id` | `string` | ID da conversa. |
| `subject` | `object` | Assunto marcado como Untrusted. |
| `sender` | `object` | Remetente marcado como Untrusted. |
| `body` | `object` | Corpo limpo marcado como Untrusted. |
| `hidden_removed` | `integer` | Quantidade de trechos escondidos ou caracteres invisíveis removidos. |
| `security_warnings` | `array` | Avisos de segurança sobre conteúdo escondido ou imagens omitidas. |
| `attachments` | `array` | Lista de anexos com nome (Untrusted), tipo MIME e tamanho. |

### `gmail_get_thread`

Lê uma conversa inteira do Gmail em ordem cronológica, higienizando HTML escondido e listando todos os participantes.

**Exemplo de pedido:** "leia a conversa inteira thr_1"

- **Grupo:** `inbox`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetThread`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `thread_id` | `string` | Sim | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |

#### Retorno

Mensagens da conversa, lista de participantes e indicador de completude.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `thread_id` | `string` | ID da conversa. |
| `messages` | `array` | Lista de mensagens higienizadas da conversa. |
| `count` | `integer` | Quantidade de mensagens retornadas. |
| `participants` | `array` | Endereços participantes da conversa. |
| `complete` | `boolean` | Indica se todas as páginas da conversa foram lidas. |

### `gmail_get_today_unread`

Lista as mensagens não lidas que chegaram hoje no fuso America/Sao_Paulo, com assunto, remetente e resumo marcados como Untrusted.

**Exemplo de pedido:** "o que chegou hoje no meu Gmail e ainda não foi lido?"

- **Grupo:** `inbox`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchEmails`, `Client.SearchMessages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 50; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Mensagens não lidas recebidas hoje e controle de paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `date` | `string` | Data consultada no formato YYYY-MM-DD. |
| `timezone` | `string` | Fuso horário utilizado (America/Sao_Paulo). |
| `messages` | `array` | Mensagens encontradas. |
| `count` | `integer` | Quantidade retornada nesta página. |
| `complete` | `boolean` | Indica se todas as mensagens foram retornadas. |

### `gmail_list_threads`

Lista conversas (threads) do Gmail com filtro opcional na sintaxe de busca.

**Exemplo de pedido:** "liste minhas conversas não lidas no Gmail"

- **Grupo:** `inbox`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListThreads`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 50; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |
| `query` | `string` | Não | Termos de busca na sintaxe do Gmail (por exemplo, is:unread). (ex.: `is:unread`) |

#### Retorno

Lista paginada de conversas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `threads` | `array` | Conversas retornadas. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `gmail_search_messages`

Busca mensagens por remetente, destinatário, assunto, período (YYYY-MM-DD em America/Sao_Paulo), marcadores ou consulta Gmail.

**Exemplo de pedido:** "encontre e-mails de bob@example.com sobre Proposta nesta semana"

- **Grupo:** `inbox`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FetchEmails`, `Client.SearchMessages`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `end_date` | `string` | Não | Data final inclusiva no formato YYYY-MM-DD (America/Sao_Paulo). (ex.: `2027-01-31`) |
| `from` | `string` | Não | Filtra por nome ou e-mail do remetente. (ex.: `bob@example.com`) |
| `has_attachment` | `boolean` | Não | Quando verdadeiro, restringe a mensagens com anexos. (ex.: `true`) |
| `include_spam_trash` | `boolean` | Não | Quando verdadeiro, inclui SPAM e Lixeira na busca. (ex.: `false`) |
| `label_ids` | `array` | Não | Lista de IDs de marcadores obrigatórios (lógica E). (ex.: `["INBOX"]`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 50; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |
| `query` | `string` | Não | Termos de busca na sintaxe do Gmail (por exemplo, is:unread). (ex.: `is:unread`) |
| `start_date` | `string` | Não | Data inicial inclusiva no formato YYYY-MM-DD (America/Sao_Paulo). (ex.: `2027-01-01`) |
| `subject` | `string` | Não | Assunto do e-mail ou rascunho (linha única). (ex.: `Fechamento Q1`) |
| `to` | `string` | Não | Filtra por nome ou e-mail do destinatário. (ex.: `alice@example.com`) |
| `unread_only` | `boolean` | Não | Quando verdadeiro, retorna apenas mensagens não lidas. (ex.: `true`) |

#### Retorno

Mensagens encontradas com campos de conteúdo marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `query` | `string` | Consulta Gmail efetivamente executada. |
| `messages` | `array` | Lista de mensagens encontradas. |
| `count` | `integer` | Quantidade retornada. |
| `complete` | `boolean` | Indica se não há mais páginas. |

### `gmail_list_labels`

Lista todos os marcadores de sistema e do usuário no Gmail com totais de mensagens e não lidas.

**Exemplo de pedido:** "quais marcadores existem no meu Gmail?"

- **Grupo:** `labels`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListLabels`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |

#### Retorno

Lista de marcadores com contagens.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `labels` | `array` | Marcadores da caixa. |
| `count` | `integer` | Total de marcadores. |
| `complete` | `boolean` | Sempre true. |

### `gmail_download_attachment`

Baixa um anexo em memória com limite máximo de 2 MiB, sem gravar em disco e sem abrir URLs remotas.

**Exemplo de pedido:** "baixe o anexo notas.txt da mensagem msg_1"

- **Grupo:** `attachments`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("attachments")`
- **Métodos do SDK:** `Client.DownloadAttachment`, `Client.GetAttachment`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `attachment_id` | `string` | Sim | ID interno do anexo obtido via gmail_get_message ou gmail_get_thread. (ex.: `att_small`) |
| `file_name` | `string` | Sim | Nome simples do arquivo do anexo (sem separadores de diretório). (ex.: `notas.txt`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |

#### Retorno

Conteúdo do anexo em memória em base64 e texto higienizado (Untrusted) quando aplicável.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem. |
| `attachment_id` | `string` | ID do anexo. |
| `filename` | `object` | Nome do arquivo marcado como Untrusted. |
| `mime_type` | `string` | Tipo MIME do anexo. |
| `size_bytes` | `integer` | Tamanho em bytes. |
| `content_base64` | `string` | Conteúdo codificado em base64 padrão. |
| `written_disk` | `boolean` | Sempre false: confirma que nada foi gravado em disco. |

### `gmail_archive_messages`

Arquiva de 1 a 20 mensagens removendo o marcador INBOX; a confirmação exibe remetente e assunto de cada mensagem.

**Exemplo de pedido:** "arquive as mensagens msg_1 e msg_2 da minha caixa de entrada"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.BatchModifyMessages`

#### Exemplo de prévia de confirmação

```text
Archive 2 Gmail message(s) (remove INBOX) on account "trabalho" ("Gmail Trabalho")
1. ["msg_1"] From: "bob@example.com" | Subject: "Assunto msg_1"
2. ["msg_2"] From: "bob@example.com" | Subject: "Assunto msg_2"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_ids` | `array` | Sim | Lista de 1 a 20 IDs únicos de mensagens do Gmail. (ex.: `["msg_1","msg_2"]`) |

#### Retorno

Resumo da operação de arquivamento em lote.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_ids` | `array` | IDs das mensagens arquivadas. |
| `count` | `integer` | Quantidade de mensagens arquivadas. |
| `status` | `string` | Estado final da operação (archived). |

### `gmail_batch_trash_messages`

Move de 1 a 20 mensagens para a Lixeira em lote; a confirmação exibe remetente e assunto de cada mensagem.

**Exemplo de pedido:** "mova as mensagens msg_1 e msg_2 para a lixeira"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.BatchModifyMessages`

#### Exemplo de prévia de confirmação

```text
Move 2 Gmail message(s) to Trash on account "trabalho" ("Gmail Trabalho")
1. ["msg_1"] From: "bob@example.com" | Subject: "Assunto msg_1"
2. ["msg_2"] From: "bob@example.com" | Subject: "Assunto msg_2"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_ids` | `array` | Sim | Lista de 1 a 20 IDs únicos de mensagens do Gmail. (ex.: `["msg_1","msg_2"]`) |

#### Retorno

Resumo da movimentação em lote para a Lixeira.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_ids` | `array` | IDs das mensagens movidas para a Lixeira. |
| `count` | `integer` | Quantidade de mensagens movidas. |
| `status` | `string` | Estado final (trashed). |

### `gmail_create_draft`

Cria um novo rascunho no Gmail mediante confirmação humana, sem enviar o e-mail.

**Exemplo de pedido:** "crie um rascunho para bob@example.com com assunto Proposta e o texto combinado"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.ComposeDraft`, `Client.CreateDraft`

#### Exemplo de prévia de confirmação

```text
Create Gmail draft (not sent) on account "trabalho" ("Gmail Trabalho")
To: bob@example.com
CC: (none)
BCC: (none)
Subject: "Proposta"
Format HTML: false
Include signature: false
--- BEGIN Body (1 lines, 26 chars) ---
> Olá Bob, segue a proposta.
--- END Body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `bcc` | `array` | Não | Lista de endereços de e-mail em cópia oculta (CCO). (ex.: `["auditoria@example.com"]`) |
| `body` | `string` | Não | Corpo completo da mensagem ou do rascunho. (ex.: `Olá, segue a atualização combinada.`) |
| `cc` | `array` | Não | Lista de endereços de e-mail em cópia (CC). (ex.: `["carol@example.com"]`) |
| `include_signature` | `boolean` | Não | Quando verdadeiro, anexa a assinatura configurada no Gmail. (ex.: `true`) |
| `is_html` | `boolean` | Não | Quando verdadeiro, indica que o corpo está em formato HTML. (ex.: `false`) |
| `subject` | `string` | Não | Assunto do e-mail ou rascunho (linha única). (ex.: `Fechamento Q1`) |
| `thread_id` | `string` | Não | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |
| `to` | `array` | Não | Lista de endereços de e-mail dos destinatários principais (Para). (ex.: `["bob@example.com"]`) |

#### Retorno

Identificadores do rascunho criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `draft_id` | `string` | ID do rascunho criado. |
| `message_id` | `string` | ID da mensagem associada ao rascunho. |
| `thread_id` | `string` | ID da conversa quando vinculado a uma thread. |
| `status` | `string` | Estado final (draft_created). |

### `gmail_create_label`

Cria um novo marcador de usuário no Gmail sob confirmação.

**Exemplo de pedido:** "crie um marcador chamado VIP visível na barra lateral"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.CreateLabel`

#### Exemplo de prévia de confirmação

```text
Create Gmail label "VIP" on account "trabalho" ("Gmail Trabalho")
Label list visibility: labelShow
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `background_color` | `string` | Não | - | Cor de fundo hexadecimal da paleta do Gmail. (ex.: `#16a766`) |
| `label_list_visibility` | `string` | Não | `labelShow` (Exibe o marcador sempre na lista lateral.); `labelShowIfUnread` (Exibe o marcador apenas quando houver mensagens não lidas.); `labelHide` (Oculta o marcador na lista lateral.) | Visibilidade do marcador na barra lateral do Gmail. (ex.: `labelShow`) |
| `message_list_visibility` | `string` | Não | `show` (Exibe as mensagens com este marcador na lista principal.); `hide` (Oculta as mensagens com este marcador na lista principal.) | Visibilidade do marcador na lista de mensagens. (ex.: `show`) |
| `name` | `string` | Sim | - | Nome do novo marcador. (ex.: `VIP`) |
| `text_color` | `string` | Não | - | Cor do texto hexadecimal da paleta do Gmail. (ex.: `#ffffff`) |

#### Retorno

Dados do marcador criado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `label_id` | `string` | ID do marcador criado. |
| `name` | `string` | Nome do marcador. |
| `status` | `string` | Estado final (label_created). |

### `gmail_modify_message_labels`

Adiciona ou remove marcadores de uma mensagem (por exemplo, marcar como lida ou aplicar etiqueta).

**Exemplo de pedido:** "marque a mensagem msg_1 como lida removendo UNREAD"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.ModifyMessageLabels`

#### Exemplo de prévia de confirmação

```text
Modify labels on Gmail message "msg_1" on account "trabalho" ("Gmail Trabalho")
From: "bob@example.com"
Subject: "Assunto msg_1"
Add labels: (none)
Remove labels: UNREAD
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `add_label_ids` | `array` | Não | Lista de IDs de marcadores a adicionar. (ex.: `["Label_1"]`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |
| `remove_label_ids` | `array` | Não | Lista de IDs de marcadores a remover. (ex.: `["UNREAD"]`) |

#### Retorno

Resumo dos marcadores alterados na mensagem.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem. |
| `added_label_ids` | `array` | Marcadores adicionados. |
| `removed_label_ids` | `array` | Marcadores removidos. |
| `status` | `string` | Estado final (labels_updated). |

### `gmail_modify_thread_labels`

Adiciona ou remove marcadores de uma conversa inteira.

**Exemplo de pedido:** "aplique o marcador Label_1 na conversa thr_1"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.ModifyThreadLabels`

#### Exemplo de prévia de confirmação

```text
Modify labels on Gmail thread "thr_1" (2 message(s)) on account "trabalho" ("Gmail Trabalho")
Subject: "Projeto X"
Add labels: Label_1
Remove labels: (none)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `add_label_ids` | `array` | Não | Lista de IDs de marcadores a adicionar. (ex.: `["Label_1"]`) |
| `remove_label_ids` | `array` | Não | Lista de IDs de marcadores a remover. (ex.: `["UNREAD"]`) |
| `thread_id` | `string` | Sim | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |

#### Retorno

Resumo dos marcadores alterados na conversa.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `thread_id` | `string` | ID da conversa. |
| `added_label_ids` | `array` | Marcadores adicionados. |
| `removed_label_ids` | `array` | Marcadores removidos. |
| `status` | `string` | Estado final (labels_updated). |

### `gmail_trash_message`

Move uma mensagem para a Lixeira do Gmail (reversível dentro do prazo de retenção), com confirmação exibindo remetente e assunto.

**Exemplo de pedido:** "mova a mensagem msg_1 para a lixeira"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.MoveToTrash`

#### Exemplo de prévia de confirmação

```text
Move Gmail message "msg_1" to Trash on account "trabalho" ("Gmail Trabalho")
From: "bob@example.com"
Subject: "Assunto msg_1"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |

#### Retorno

Confirmação da movimentação para a Lixeira.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem. |
| `status` | `string` | Estado final (trashed). |

### `gmail_trash_thread`

Move uma conversa inteira para a Lixeira do Gmail, listando as mensagens na confirmação.

**Exemplo de pedido:** "mova a conversa thr_1 para a lixeira"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.MoveThreadToTrash`

#### Exemplo de prévia de confirmação

```text
Move Gmail thread "thr_1" (2 message(s)) to Trash on account "trabalho" ("Gmail Trabalho")
1. ["msg_1"] From: "Bob <bob@example.com>" | Subject: "Projeto X"
2. ["msg_2"] From: "Carol <carol@example.com>" | Subject: "Projeto X"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `thread_id` | `string` | Sim | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |

#### Retorno

Confirmação da movimentação da conversa para a Lixeira.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `thread_id` | `string` | ID da conversa. |
| `status` | `string` | Estado final (trashed). |

### `gmail_untrash_message`

Restaura uma mensagem da Lixeira do Gmail mediante confirmação.

**Exemplo de pedido:** "restaure a mensagem msg_1 da lixeira"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UntrashMessage`

#### Exemplo de prévia de confirmação

```text
Restore Gmail message "msg_1" from Trash on account "trabalho" ("Gmail Trabalho")
From: "bob@example.com"
Subject: "Assunto msg_1"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |

#### Retorno

Confirmação da restauração da mensagem.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem. |
| `status` | `string` | Estado final (restored). |

### `gmail_untrash_thread`

Restaura uma conversa inteira da Lixeira do Gmail mediante confirmação.

**Exemplo de pedido:** "restaure a conversa thr_1 da lixeira"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UntrashThread`

#### Exemplo de prévia de confirmação

```text
Restore Gmail thread "thr_1" (2 message(s)) from Trash on account "trabalho" ("Gmail Trabalho")
1. ["msg_1"] From: "Bob <bob@example.com>" | Subject: "Projeto X"
2. ["msg_2"] From: "Carol <carol@example.com>" | Subject: "Projeto X"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `thread_id` | `string` | Sim | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |

#### Retorno

Confirmação da restauração da conversa.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `thread_id` | `string` | ID da conversa. |
| `status` | `string` | Estado final (restored). |

### `gmail_update_draft`

Substitui o conteúdo de um rascunho existente mostrando os dados atuais e o texto novo completo na confirmação.

**Exemplo de pedido:** "atualize o rascunho dr_1 com o novo assunto e corpo"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdateDraft`

#### Exemplo de prévia de confirmação

```text
Replace Gmail draft "dr_1" on account "trabalho" ("Gmail Trabalho") - existing draft content will be overwritten
Current subject: "Rascunho 1" | New subject: "Proposta revisada"
Current To: "bob@example.com, outsider@external.org" | New To: bob@example.com
CC: (none)
BCC: (none)
Format HTML: false
Include signature: false
Current body length: 27 chars
--- BEGIN New body (1 lines, 33 chars) ---
> Olá Bob, segue a versão revisada.
--- END New body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `bcc` | `array` | Não | Lista de endereços de e-mail em cópia oculta (CCO). (ex.: `["auditoria@example.com"]`) |
| `body` | `string` | Não | Corpo completo da mensagem ou do rascunho. (ex.: `Olá, segue a atualização combinada.`) |
| `cc` | `array` | Não | Lista de endereços de e-mail em cópia (CC). (ex.: `["carol@example.com"]`) |
| `draft_id` | `string` | Sim | Identificador do rascunho no Gmail. (ex.: `dr_1`) |
| `include_signature` | `boolean` | Não | Quando verdadeiro, anexa a assinatura configurada no Gmail. (ex.: `true`) |
| `is_html` | `boolean` | Não | Quando verdadeiro, indica que o corpo está em formato HTML. (ex.: `false`) |
| `subject` | `string` | Não | Assunto do e-mail ou rascunho (linha única). (ex.: `Fechamento Q1`) |
| `thread_id` | `string` | Não | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |
| `to` | `array` | Não | Lista de endereços de e-mail dos destinatários principais (Para). (ex.: `["bob@example.com"]`) |

#### Retorno

Confirmação da atualização do rascunho.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `draft_id` | `string` | ID do rascunho atualizado. |
| `status` | `string` | Estado final (draft_updated). |

### `gmail_update_label`

Atualiza o nome ou a visibilidade de um marcador existente do usuário sob confirmação.

**Exemplo de pedido:** "renomeie o marcador Label_1 para Clientes VIP"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.GetLabel`, `Client.UpdateLabel`

#### Exemplo de prévia de confirmação

```text
Update Gmail label "Label_1" (current name: "Projetos") on account "trabalho" ("Gmail Trabalho")
New name: "Projetos VIP"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `label_id` | `string` | Sim | - | Identificador do marcador no Gmail. (ex.: `Label_1`) |
| `label_list_visibility` | `string` | Não | `labelShow` (Exibe o marcador sempre na lista lateral.); `labelShowIfUnread` (Exibe o marcador apenas quando houver mensagens não lidas.); `labelHide` (Oculta o marcador na lista lateral.) | Visibilidade do marcador na barra lateral do Gmail. (ex.: `labelShow`) |
| `message_list_visibility` | `string` | Não | `show` (Exibe as mensagens com este marcador na lista principal.); `hide` (Oculta as mensagens com este marcador na lista principal.) | Visibilidade do marcador na lista de mensagens. (ex.: `show`) |
| `name` | `string` | Não | - | Novo nome de exibição do marcador. (ex.: `Clientes VIP`) |

#### Retorno

Confirmação da atualização do marcador.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `label_id` | `string` | ID do marcador atualizado. |
| `status` | `string` | Estado final (label_updated). |

### `gmail_batch_delete_messages`

Apaga permanentemente de 1 a 20 mensagens sem passar pela Lixeira; a confirmação exibe remetente e assunto de cada mensagem.

**Exemplo de pedido:** "apague definitivamente as mensagens msg_1 e msg_2"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.BatchDeleteMessages`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete 2 Gmail message(s) on account "trabalho" ("Gmail Trabalho") - irreversible, bypasses Trash
1. ["msg_1"] From: "bob@example.com" | Subject: "Assunto msg_1"
2. ["msg_2"] From: "bob@example.com" | Subject: "Assunto msg_2"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_ids` | `array` | Sim | Lista de 1 a 20 IDs únicos de mensagens do Gmail. (ex.: `["msg_1","msg_2"]`) |

#### Retorno

Resumo da exclusão permanente em lote.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_ids` | `array` | IDs das mensagens apagadas. |
| `count` | `integer` | Quantidade de mensagens apagadas. |
| `status` | `string` | Estado final (permanently_deleted). |

### `gmail_delete_draft`

Apaga permanentemente um rascunho do Gmail (grupo isolado permanent_delete).

**Exemplo de pedido:** "apague definitivamente o rascunho dr_1"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.DeleteDraft`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Gmail draft "dr_1" on account "trabalho" ("Gmail Trabalho") - irreversible
To: "bob@example.com, outsider@external.org"
Subject: "Rascunho 1"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `draft_id` | `string` | Sim | Identificador do rascunho no Gmail. (ex.: `dr_1`) |

#### Retorno

Confirmação da exclusão permanente do rascunho.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `draft_id` | `string` | ID do rascunho apagado. |
| `status` | `string` | Estado final (permanently_deleted). |

### `gmail_delete_label`

Apaga permanentemente um marcador criado pelo usuário sem apagar as mensagens marcadas (grupo isolado permanent_delete).

**Exemplo de pedido:** "exclua definitivamente o marcador Label_1"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.DeleteLabel`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Gmail label "Projetos" ("Label_1") on account "trabalho" ("Gmail Trabalho") - irreversible
Messages carrying label: 5 (messages are not deleted)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `label_id` | `string` | Sim | Identificador do marcador no Gmail. (ex.: `Label_1`) |

#### Retorno

Confirmação da exclusão permanente do marcador.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `label_id` | `string` | ID do marcador apagado. |
| `status` | `string` | Estado final (permanently_deleted). |

### `gmail_delete_message`

Apaga permanentemente uma mensagem do Gmail sem passar pela Lixeira (grupo isolado permanent_delete).

**Exemplo de pedido:** "apague definitivamente a mensagem msg_1"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.DeleteMessage`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Gmail message "msg_1" on account "trabalho" ("Gmail Trabalho") - irreversible, bypasses Trash
From: "bob@example.com"
Subject: "Assunto msg_1"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |

#### Retorno

Confirmação da exclusão permanente da mensagem.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem apagada. |
| `status` | `string` | Estado final (permanently_deleted). |

### `gmail_delete_thread`

Apaga permanentemente uma conversa inteira do Gmail sem passar pela Lixeira (grupo isolado permanent_delete).

**Exemplo de pedido:** "apague definitivamente a conversa thr_1"

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithPermanentDelete()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("permanent_delete")`
- **Métodos do SDK:** `Client.DeleteThread`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Gmail thread "thr_1" (2 message(s)) on account "trabalho" ("Gmail Trabalho") - irreversible, bypasses Trash
1. ["msg_1"] From: "Bob <bob@example.com>" | Subject: "Projeto X"
2. ["msg_2"] From: "Carol <carol@example.com>" | Subject: "Projeto X"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `thread_id` | `string` | Sim | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |

#### Retorno

Confirmação da exclusão permanente da conversa.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `thread_id` | `string` | ID da conversa apagada. |
| `status` | `string` | Estado final (permanently_deleted). |

### `gmail_forward_message`

Encaminha uma mensagem existente (grupo isolado send), listando todos os destinatários sem corte, destacando destinatários fora da conversa original e exibindo anexos e corpo inteiro.

**Exemplo de pedido:** "encaminhe a mensagem msg_1 para partner@external.org com uma nota inicial"

- **Grupo:** `send` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithSendEmail()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")`
- **Métodos do SDK:** `Client.ForwardMessage`

#### Exemplo de prévia de confirmação

```text
Forward Gmail message "msg_1" from account "trabalho" ("Gmail Trabalho") - cannot be undone
Original sender: "bob@example.com"
Subject: "Fwd: Assunto msg_1"
To (1): partner@external.org
CC (0): (none)
BCC (0): (none)
Attachments (1): "notas.txt" ("text/plain", 12 bytes)
Include signature: false
WARNING: recipients outside original conversation: partner@external.org
--- BEGIN Additional text (1 lines, 23 chars) ---
> Segue para sua análise.
--- END Additional text ---
--- BEGIN Forwarded body (1 lines, 23 chars) ---
> Corpo da mensagem msg_1
--- END Forwarded body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `additional_text` | `string` | Não | Texto adicional inserido antes da mensagem encaminhada. (ex.: `Segue para sua análise.`) |
| `bcc` | `array` | Não | Lista de endereços de e-mail em cópia oculta (CCO). (ex.: `["auditoria@example.com"]`) |
| `cc` | `array` | Não | Lista de endereços de e-mail em cópia (CC). (ex.: `["carol@example.com"]`) |
| `include_signature` | `boolean` | Não | Quando verdadeiro, anexa a assinatura configurada no Gmail. (ex.: `true`) |
| `message_id` | `string` | Sim | Identificador da mensagem no Gmail. (ex.: `msg_1`) |
| `recipients` | `array` | Sim | Lista de endereços de e-mail que receberão o encaminhamento. (ex.: `["partner@external.org"]`) |

#### Retorno

Identificadores da mensagem encaminhada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem encaminhada. |
| `thread_id` | `string` | ID da conversa. |
| `status` | `string` | Estado final (forwarded). |

### `gmail_reply_to_thread`

Responde a uma conversa existente (grupo isolado send), suportando responder a todos listando cada pessoa e destacando destinatários fora da conversa.

**Exemplo de pedido:** "responda a todos na conversa thr_1 confirmando a reunião"

- **Grupo:** `send` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithSendEmail()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")`
- **Métodos do SDK:** `Client.ReplyThread`, `Client.ReplyToThread`

#### Exemplo de prévia de confirmação

```text
Reply to Gmail thread "thr_1" from account "trabalho" ("Gmail Trabalho") - cannot be undone
Subject: "Re: Projeto X"
Reply all: true
To (2): bob@example.com, carol@example.com
CC (2): eve@example.com, outsider@external.org
BCC (0): (none)
Attachments: (none)
Format HTML: false
Include signature: false
WARNING: recipients outside this conversation: outsider@external.org
--- BEGIN Body (1 lines, 21 chars) ---
> Concordo com o plano.
--- END Body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `bcc` | `array` | Não | Lista de endereços de e-mail em cópia oculta (CCO). (ex.: `["auditoria@example.com"]`) |
| `body` | `string` | Sim | Corpo completo da mensagem ou do rascunho. (ex.: `Olá, segue a atualização combinada.`) |
| `cc` | `array` | Não | Lista de endereços de e-mail em cópia (CC). (ex.: `["carol@example.com"]`) |
| `include_signature` | `boolean` | Não | Quando verdadeiro, anexa a assinatura configurada no Gmail. (ex.: `true`) |
| `is_html` | `boolean` | Não | Quando verdadeiro, indica que o corpo está em formato HTML. (ex.: `false`) |
| `reply_all` | `boolean` | Não | Quando verdadeiro, inclui todos os participantes da conversa listando cada endereço na prévia. (ex.: `true`) |
| `thread_id` | `string` | Sim | Identificador da conversa (thread) no Gmail. (ex.: `thr_1`) |
| `to` | `array` | Não | Lista de endereços de e-mail dos destinatários principais (Para). (ex.: `["bob@example.com"]`) |

#### Retorno

Identificadores da resposta enviada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem enviada. |
| `thread_id` | `string` | ID da conversa. |
| `status` | `string` | Estado final (replied). |

### `gmail_send_draft`

Envia um rascunho existente (grupo isolado send) após carregar e exibir todos os destinatários sem corte, assunto, corpo inteiro e anexos.

**Exemplo de pedido:** "envie o rascunho dr_1 depois de me mostrar todos os destinatários"

- **Grupo:** `send` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithSendEmail()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")`
- **Métodos do SDK:** `Client.SendDraft`

#### Exemplo de prévia de confirmação

```text
Send Gmail draft "dr_1" from account "trabalho" ("Gmail Trabalho") - cannot be undone
To (2): bob@example.com, outsider@external.org
CC (1): carol@example.com
BCC (1): audit@example.com
Subject: "Rascunho 1"
Attachments (1): "contrato.pdf" ("application/pdf", 1024 bytes)
WARNING: recipients outside this conversation: audit@example.com, outsider@external.org
--- BEGIN Body (1 lines, 27 chars) ---
> Texto completo do rascunho.
--- END Body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `draft_id` | `string` | Sim | Identificador do rascunho no Gmail. (ex.: `dr_1`) |

#### Retorno

Identificadores da mensagem enviada a partir do rascunho.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `draft_id` | `string` | ID do rascunho enviado. |
| `message_id` | `string` | ID da mensagem enviada. |
| `thread_id` | `string` | ID da conversa. |
| `status` | `string` | Estado final (sent). |

### `gmail_send_email`

Envia um novo e-mail (grupo isolado send), exibindo na confirmação conta, todos os destinatários (Para, CC, CCO sem corte), assunto, corpo inteiro e anexos.

**Exemplo de pedido:** "envie um e-mail para bob@example.com com assunto Fechamento Q1"

- **Grupo:** `send` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `gmailmcp.WithSendEmail()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("send")`
- **Métodos do SDK:** `Client.SendEmail`, `Client.SendMessage`

#### Exemplo de prévia de confirmação

```text
Send email from account "trabalho" ("Gmail Trabalho") - cannot be undone
To (1): bob@example.com
CC (1): carol@example.com
BCC (0): (none)
Subject: "Fechamento Q1"
Attachments: (none)
Format HTML: false
Include signature: false
--- BEGIN Body (1 lines, 34 chars) ---
> Olá, segue o resumo do fechamento.
--- END Body ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Gmail cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `bcc` | `array` | Não | Lista de endereços de e-mail em cópia oculta (CCO). (ex.: `["auditoria@example.com"]`) |
| `body` | `string` | Não | Corpo completo da mensagem ou do rascunho. (ex.: `Olá, segue a atualização combinada.`) |
| `cc` | `array` | Não | Lista de endereços de e-mail em cópia (CC). (ex.: `["carol@example.com"]`) |
| `from` | `string` | Não | Alias verificado de envio (send-as) opcional. (ex.: `alias@example.com`) |
| `include_signature` | `boolean` | Não | Quando verdadeiro, anexa a assinatura configurada no Gmail. (ex.: `true`) |
| `is_html` | `boolean` | Não | Quando verdadeiro, indica que o corpo está em formato HTML. (ex.: `false`) |
| `subject` | `string` | Não | Assunto do e-mail ou rascunho (linha única). (ex.: `Fechamento Q1`) |
| `to` | `array` | Não | Lista de endereços de e-mail dos destinatários principais (Para). (ex.: `["bob@example.com"]`) |

#### Retorno

Identificadores da mensagem enviada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Gmail. |
| `message_id` | `string` | ID da mensagem enviada. |
| `thread_id` | `string` | ID da conversa. |
| `status` | `string` | Estado final (sent). |

