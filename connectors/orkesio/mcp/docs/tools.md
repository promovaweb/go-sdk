# Ferramentas do servidor MCP da Orkesio

Servidor MCP em Go para conectar assistentes de IA às suas caixas de entrada da Orkesio no WhatsApp, começando em modo somente leitura e exigindo confirmação explícita com prévia antes de envios e alterações sensíveis.

## Grupos

| Grupo | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- |
| `accounts` | Sim | Ligado no perfil padrão. | Listagem segura dos apelidos de contas WhatsApp disponíveis para o usuário autenticado, sem expor tokens. |
| `chats` | Sim | Leitura ligada no perfil padrão; escrita e extras com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("chats")`. | Consulta, contagem, filtros de espera, edição, resolução, notas, presença e exclusão de conversas. |
| `contacts` | Sim | Listagem ligada no perfil padrão; escrita e exclusão com `sdkmcp.WithGroups("contacts")`. | Busca, salvamento e exclusão de contatos na agenda do WhatsApp. |
| `inbox` | Sim | Status ligado no perfil padrão; demais ações com `sdkmcp.WithGroups("inbox")`. | Consulta de estado da conexão, edição de nome e presença, grupos compartilhados de CRM e desconexão ou reinício da caixa. |
| `labels` | Sim | Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("labels")`. | Listagem, criação, edição, sincronização e exclusão de etiquetas do WhatsApp Business. |
| `messages` | Sim | Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`. | Leitura de mensagens com mídia como referência, envio com confirmação, edição, reações, fixação, recibos e atualização de cobranças. |
| `numbers` | Sim | Ligado no perfil padrão. | Verificação se números de telefone estão registrados no WhatsApp, com limite horário por número verificado. |
| `replies` | Sim | Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("replies")`. | Listagem, consulta, criação, edição e exclusão de respostas rápidas. |
| `account` | Não | `sdkmcp.WithGroups("account")` | Consulta e ajuste de privacidade da conta WhatsApp, dispositivos vinculados, histórico inicial e limites de novas conversas. |
| `blocks` | Não | `sdkmcp.WithGroups("blocks")` | Listagem, bloqueio e desbloqueio de contatos na conta WhatsApp. |
| `business` | Não | `sdkmcp.WithGroups("business")` | Consulta e gestão do perfil WhatsApp Business, categorias, produtos e coleções do catálogo comercial. |
| `calls` | Não | `sdkmcp.WithGroups("calls")` | Listagem de operadores conectados, realização e recusa de chamadas de voz no WhatsApp. |
| `campaigns` | Não | `sdkmcp.WithGroups("campaigns")` | Criação, acompanhamento, pausa, retomada e exclusão de campanhas de disparo em massa. |
| `groups` | Não | `sdkmcp.WithGroups("groups")` | Listagem, criação, edição, convites, participantes, saída e subgrupos de grupos e comunidades. |
| `integrations` | Não | `sdkmcp.WithGroups("integrations")` | Grupo isolado com webhooks da caixa, integração com o Chatwoot e roteamento de proxy. Nunca vem ligado por padrão. |
| `leads` | Não | `sdkmcp.WithGroups("leads")` | Consulta e edição de leads, tags, colunas kanban e campos personalizados do CRM integrado. |
| `newsletters` | Não | `sdkmcp.WithGroups("newsletters")` | Busca, criação, acompanhamento, administração e gestão de publicações em Canais do WhatsApp. |
| `profile` | Não | `sdkmcp.WithGroups("profile")` | Atualização do nome de exibição e recado do perfil WhatsApp da caixa de entrada. |
| `queue` | Não | `sdkmcp.WithGroups("queue")` | Monitoramento da fila de envio, ajuste do intervalo entre mensagens e cancelamento de envios pendentes. |
| `status_posts` | Não | `sdkmcp.WithGroups("status_posts")` | Listagem e publicação de atualizações no Status do WhatsApp. |

## Sumário

### `accounts` (perfil padrão)

- [`orkesio_list_accounts`](#orkesio_list_accounts): Lista os apelidos das contas WhatsApp cadastradas para o usuário autenticado, sem nunca expor tokens nem segredos.

### `chats` (perfil padrão)

- [`orkesio_count_chats`](#orkesio_count_chats): Conta rapidamente conversas da conta WhatsApp com filtros opcionais de não lidas ou aguardando resposta.
- [`orkesio_get_chat`](#orkesio_get_chat): Busca os detalhes resumidos de uma única conversa pelo chat_id, embrulhando textos externos em untrusted_content contra prompt injection.
- [`orkesio_list_chats`](#orkesio_list_chats): Lista conversas da conta WhatsApp com indicadores de espera (last_message_from_me e waiting_since) e filtros para saber quem aguarda resposta há mais tempo.
- [`orkesio_resolve_chat`](#orkesio_resolve_chat): Marca uma ou mais conversas que estavam aguardando resposta como resolvidas.
- [`orkesio_chat_action`](#orkesio_chat_action): Executa ações auxiliares em uma conversa: recarregar notas do WhatsApp Business, solicitar histórico antigo ao celular ou enviar indicador de digitando/gravando (visível ao cliente).
- [`orkesio_delete_chat`](#orkesio_delete_chat): Exclui permanentemente uma conversa e seu histórico na Orkesio, no WhatsApp ou em ambos.
- [`orkesio_get_chat_picture`](#orkesio_get_chat_picture): Obtém a URL de referência da foto de perfil de uma conversa ou grupo, sem nunca devolver base64 bruto.
- [`orkesio_update_chat`](#orkesio_update_chat): Atualiza parcialmente atributos de uma conversa (responsável, chamado, arquivar, fixar, não lida, notas e etiquetas) preservando campos omitidos.

### `contacts` (perfil padrão)

- [`orkesio_list_contacts`](#orkesio_list_contacts): Lista ou filtra contatos da agenda na página atual (com search_scope: "page" e aviso quando há next_cursor).
- [`orkesio_delete_contact`](#orkesio_delete_contact): Exclui permanentemente um contato salvo na agenda do WhatsApp.
- [`orkesio_save_contact`](#orkesio_save_contact): Salva ou atualiza o nome de um contato na agenda do WhatsApp.

### `inbox` (perfil padrão)

- [`orkesio_inbox_status`](#orkesio_inbox_status): Verifica se a caixa de entrada WhatsApp está conectada, sem nunca devolver tokens, inbox IDs nem QR Code.
- [`orkesio_disconnect_inbox`](#orkesio_disconnect_inbox): Desconecta (padrão), reinicia ou exclui permanentemente a sessão da caixa de entrada.
- [`orkesio_get_inbox_group`](#orkesio_get_inbox_group): Consulta os membros do grupo compartilhado de caixas de entrada associado à conta.
- [`orkesio_manage_inbox_group`](#orkesio_manage_inbox_group): Sai do grupo compartilhado de caixas de entrada ou remove outra conta membro dele.
- [`orkesio_update_inbox`](#orkesio_update_inbox): Atualiza parcialmente o nome de exibição ou a presença padrão da caixa de entrada.

### `labels` (perfil padrão)

- [`orkesio_list_labels`](#orkesio_list_labels): Lista todas as etiquetas do WhatsApp Business configuradas na conta, com nomes embrulhados em untrusted_content.
- [`orkesio_create_label`](#orkesio_create_label): Cria uma nova etiqueta do WhatsApp Business na conta.
- [`orkesio_delete_label`](#orkesio_delete_label): Exclui permanentemente uma etiqueta do WhatsApp Business.
- [`orkesio_sync_labels`](#orkesio_sync_labels): Sincroniza as etiquetas da caixa de entrada com o WhatsApp Business.
- [`orkesio_update_label`](#orkesio_update_label): Atualiza o nome ou a cor de uma etiqueta preservando automaticamente os campos omitidos por leitura prévia.

### `messages` (perfil padrão)

- [`orkesio_list_messages`](#orkesio_list_messages): Lista mensagens recentes de uma conversa, devolvendo mídias apenas como referências (nunca base64) e embrulhando textos, nomes, legendas e nomes de arquivo em untrusted_content.
- [`orkesio_reply_chat`](#orkesio_reply_chat): Responde em texto puro dentro de uma conversa já existente sem pedir confirmação.
- [`orkesio_send_message`](#orkesio_send_message): Envia mensagem de texto ou mídia HTTPS pública para uma pessoa real no WhatsApp.
- [`orkesio_delete_message`](#orkesio_delete_message): Apaga uma mensagem para todos os participantes no WhatsApp.
- [`orkesio_edit_message`](#orkesio_edit_message): Edita o texto de uma mensagem já enviada no WhatsApp (visível para pessoas reais).
- [`orkesio_get_message_receipts`](#orkesio_get_message_receipts): Lista os recibos individuais de entrega, leitura e reprodução de uma mensagem por participante.
- [`orkesio_message_action`](#orkesio_message_action): Executa ações auxiliares em mensagens: marcar como lidas ou solicitar recarregamento ao aparelho vinculado.
- [`orkesio_message_activity`](#orkesio_message_activity): Consulta o resumo de volume de mensagens nas últimas 24 horas e eventuais erros recentes de webhook na conta.
- [`orkesio_pin_message`](#orkesio_pin_message): Fixa ou desafixa uma mensagem de forma visível na conversa do WhatsApp.
- [`orkesio_react_message`](#orkesio_react_message): Envia ou remove uma reação com emoji visível aos participantes de uma mensagem no WhatsApp.
- [`orkesio_update_payment_status`](#orkesio_update_payment_status): Atualiza o status visível de uma mensagem de cobrança enviada anteriormente no WhatsApp, notificando o cliente final na conversa.

### `numbers` (perfil padrão)

- [`orkesio_check_numbers`](#orkesio_check_numbers): Verifica se até 25 números de telefone por chamada possuem conta ativa no WhatsApp.

### `replies` (perfil padrão)

- [`orkesio_list_replies`](#orkesio_list_replies): Lista respostas rápidas cadastradas na conta em formato paginado.
- [`orkesio_delete_reply`](#orkesio_delete_reply): Exclui permanentemente uma resposta rápida da conta.
- [`orkesio_get_reply`](#orkesio_get_reply): Consulta o atalho e o conteúdo completo de uma resposta rápida específica.
- [`orkesio_save_reply`](#orkesio_save_reply): Cria uma nova resposta rápida ou atualiza o atalho e o texto de uma resposta existente.

### `account`

- [`orkesio_get_account_info`](#orkesio_get_account_info): Consulta configurações e diagnósticos da conta WhatsApp: privacidade, dispositivos vinculados, sincronização inicial de histórico ou limites de novas conversas.
- [`orkesio_update_account_privacy`](#orkesio_update_account_privacy): Atualiza parcialmente a privacidade da conta WhatsApp preservando os campos omitidos.

### `blocks`

- [`orkesio_list_blocks`](#orkesio_list_blocks): Lista os identificadores de contatos atualmente bloqueados na conta WhatsApp.
- [`orkesio_manage_block`](#orkesio_manage_block): Bloqueia ou desbloqueia um contato na conta WhatsApp.

### `business`

- [`orkesio_create_catalog_product`](#orkesio_create_catalog_product): Cria um novo produto no catálogo público do WhatsApp Business.
- [`orkesio_delete_catalog_item`](#orkesio_delete_catalog_item): Exclui permanentemente um produto ou uma coleção do catálogo WhatsApp Business.
- [`orkesio_get_business_info`](#orkesio_get_business_info): Consulta informações do WhatsApp Business: perfil comercial, categorias disponíveis, lista de produtos, produto específico ou coleções.
- [`orkesio_manage_catalog_collection`](#orkesio_manage_catalog_collection): Cria ou atualiza uma coleção de produtos no catálogo WhatsApp Business.
- [`orkesio_update_business_profile`](#orkesio_update_business_profile): Atualiza descrição, e-mail ou endereço no perfil público do WhatsApp Business (envia alterações parciais preservando campos omitidos).
- [`orkesio_update_catalog_product`](#orkesio_update_catalog_product): Atualiza parcialmente nome, descrição, moeda ou visibilidade de um produto no catálogo WhatsApp Business.

### `calls`

- [`orkesio_list_call_agents`](#orkesio_list_call_agents): Lista os operadores conectados ao motor de chamadas de voz da conta.
- [`orkesio_make_call`](#orkesio_make_call): Inicia uma chamada de voz no WhatsApp para um contato real.
- [`orkesio_reject_call`](#orkesio_reject_call): Recusa uma chamada de voz recebida no WhatsApp.

### `campaigns`

- [`orkesio_create_campaign`](#orkesio_create_campaign): Cria uma campanha de disparo em massa no WhatsApp para múltiplos destinatários reais.
- [`orkesio_delete_campaign`](#orkesio_delete_campaign): Exclui permanentemente uma única campanha.
- [`orkesio_delete_many_campaigns`](#orkesio_delete_many_campaigns): Exclui permanentemente várias campanhas de uma vez conforme filtro de status ou idade.
- [`orkesio_get_campaign_info`](#orkesio_get_campaign_info): Consulta detalhes de uma campanha, lista suas mensagens ou retorna as estatísticas do processador de campanhas.
- [`orkesio_list_campaigns`](#orkesio_list_campaigns): Lista campanhas de disparo em massa da conta com filtro opcional por estado.
- [`orkesio_update_campaign`](#orkesio_update_campaign): Altera o estado de uma campanha (por exemplo, pausar ou retomar).

### `groups`

- [`orkesio_accept_group_invite`](#orkesio_accept_group_invite): Aceita um código de convite e coloca a caixa de entrada dentro do grupo WhatsApp.
- [`orkesio_create_group`](#orkesio_create_group): Cria um novo grupo ou comunidade no WhatsApp e adiciona os participantes iniciais (notifica pessoas reais).
- [`orkesio_get_group_info`](#orkesio_get_group_info): Consulta detalhes completos de um grupo existente ou pré-visualiza um grupo a partir do código de convite.
- [`orkesio_leave_group`](#orkesio_leave_group): Faz a caixa de entrada sair de um grupo do WhatsApp.
- [`orkesio_list_groups`](#orkesio_list_groups): Lista grupos do WhatsApp da conta com filtro opcional por nome.
- [`orkesio_update_group`](#orkesio_update_group): Atualiza configurações de um grupo, redefine o link de convite (invalidando o anterior) ou vincula/desvincula subgrupos de uma Comunidade.
- [`orkesio_update_group_participants`](#orkesio_update_group_participants): Adiciona, remove, promove a administrador ou rebaixa participantes em um grupo do WhatsApp (afeta pessoas reais).

### `integrations`

- [`orkesio_create_webhook`](#orkesio_create_webhook): Cria um webhook na caixa de entrada dentro do grupo isolado integrations.
- [`orkesio_delete_webhook`](#orkesio_delete_webhook): Exclui permanentemente um webhook da caixa de entrada.
- [`orkesio_get_chatwoot`](#orkesio_get_chatwoot): Consulta a configuração e o diagnóstico de saúde da integração com o Chatwoot, sem nunca expor o token de acesso.
- [`orkesio_get_proxy_info`](#orkesio_get_proxy_info): Consulta a configuração atual de proxy da conta (sem credenciais), os países disponíveis ou as cidades disponíveis para proxy residencial.
- [`orkesio_get_webhook_info`](#orkesio_get_webhook_info): Consulta os detalhes de saúde de um webhook ou lista entregas que falharam, sempre com URLs sanitizadas.
- [`orkesio_list_webhooks`](#orkesio_list_webhooks): Lista os webhooks cadastrados na conta com URLs sanitizadas (sem tokens na query nem segredos).
- [`orkesio_resend_webhook_failures`](#orkesio_resend_webhook_failures): Coloca novamente na fila as entregas que falharam em um webhook da caixa.
- [`orkesio_update_chatwoot`](#orkesio_update_chatwoot): Atualiza a integração com o Chatwoot lendo antes a configuração atual para preservar campos omitidos, recusando gravação se o token vier mascarado ou ausente, validando URL HTTPS pública e mostrando antes e depois sem token na confirmação.
- [`orkesio_update_proxy`](#orkesio_update_proxy): Atualiza o roteamento de proxy residencial ou o modo de proxy da conta (pode causar breve reconexão).
- [`orkesio_update_webhook`](#orkesio_update_webhook): Atualiza parcialmente nome, URL HTTPS pública ou ativação de um webhook da caixa.

### `leads`

- [`orkesio_delete_lead_tag`](#orkesio_delete_lead_tag): Exclui permanentemente uma tag do CRM de leads.
- [`orkesio_get_lead_info`](#orkesio_get_lead_info): Consulta um lead específico, as definições de campos personalizados (field01 a field20) ou a lista de tags do CRM.
- [`orkesio_list_leads`](#orkesio_list_leads): Lista leads do CRM da conta em formato paginado, com nomes, e-mails e campos livres embrulhados em untrusted_content.
- [`orkesio_save_lead_tag`](#orkesio_save_lead_tag): Cria ou atualiza uma tag ou coluna kanban no CRM de leads.
- [`orkesio_update_lead`](#orkesio_update_lead): Atualiza parcialmente nome, e-mail, estágio ou notas de um lead no CRM preservando os demais campos.
- [`orkesio_update_lead_fields`](#orkesio_update_lead_fields): Atualiza os nomes de exibição dos campos personalizados do CRM (slots field01 a field20).

### `newsletters`

- [`orkesio_create_newsletter`](#orkesio_create_newsletter): Cria um novo Canal público do WhatsApp gerenciado pela conta.
- [`orkesio_delete_newsletter_item`](#orkesio_delete_newsletter_item): Exclui permanentemente um Canal próprio ou uma publicação de Canal para todos os seguidores.
- [`orkesio_get_newsletter_info`](#orkesio_get_newsletter_info): Consulta detalhes de um Canal do WhatsApp, informações de um convite público ou a lista paginada de publicações.
- [`orkesio_list_newsletters`](#orkesio_list_newsletters): Lista Canais seguidos ou administrados pela conta ou pesquisa Canais públicos no diretório do WhatsApp.
- [`orkesio_newsletter_membership`](#orkesio_newsletter_membership): Gerencia inscrição ou administração de um Canal do WhatsApp (seguir, deixar de seguir, convidar, aceitar, remover admin, cancelar convite ou transferir propriedade).
- [`orkesio_newsletter_post_action`](#orkesio_newsletter_post_action): Edita uma publicação do Canal (visível a todos os seguidores), reage com emoji, marca como vista ou assina atualizações ao vivo.
- [`orkesio_update_newsletter`](#orkesio_update_newsletter): Atualiza parcialmente nome, descrição, política de reações ou silenciamento de um Canal do WhatsApp.

### `profile`

- [`orkesio_update_profile`](#orkesio_update_profile): Atualiza o nome público de exibição ou o texto de recado do perfil WhatsApp da conta.

### `queue`

- [`orkesio_clear_queue`](#orkesio_clear_queue): Cancela todas as mensagens pendentes que ainda aguardam na fila de envio da conta.
- [`orkesio_get_queue_info`](#orkesio_get_queue_info): Consulta o estado atual da fila de envio (pendentes, em processamento e prontidão) ou os intervalos configurados entre envios.
- [`orkesio_update_queue_settings`](#orkesio_update_queue_settings): Atualiza o intervalo mínimo e máximo em segundos entre envios consecutivos na fila.

### `status_posts`

- [`orkesio_list_status_posts`](#orkesio_list_status_posts): Lista publicações recentes do Status do WhatsApp da conta em formato paginado.
- [`orkesio_post_status`](#orkesio_post_status): Publica um novo Status no WhatsApp visível para contatos reais.

## Ferramentas

### `orkesio_list_accounts`

Lista os apelidos das contas WhatsApp cadastradas para o usuário autenticado, sem nunca expor tokens nem segredos.

**Exemplo de pedido:** "Quais contas de WhatsApp estão disponíveis para eu consultar?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista com os apelidos de contas acessíveis pelo usuário autenticado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Apelidos das contas WhatsApp cadastradas no servidor MCP. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `unauthorized` | Verifique a autenticação do usuário no servidor MCP antes de tentar novamente. |

### `orkesio_count_chats`

Conta rapidamente conversas da conta WhatsApp com filtros opcionais de não lidas ou aguardando resposta.

**Exemplo de pedido:** "Quantas conversas não lidas temos hoje na conta comercial?"

- **Grupo:** `chats`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Chats.Count`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `unread` | `boolean` | Não | Quando ligado, considera apenas conversas com mensagens não lidas. |
| `waiting_only` | `boolean` | Não | Quando ligado, considera apenas conversas em que o cliente aguarda resposta. |

#### Retorno

Totais consolidados de conversas da conta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confirme se a conta está conectada em orkesio_inbox_status. |

### `orkesio_get_chat`

Busca os detalhes resumidos de uma única conversa pelo chat_id, embrulhando textos externos em untrusted_content contra prompt injection.

**Exemplo de pedido:** "Mostre os detalhes da conversa 5511999990001@s.whatsapp.net na conta comercial."

- **Grupo:** `chats`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Chats.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Sim | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |

#### Retorno

Resumo da conversa com estado de atendimento, etiquetas, última mensagem e dados externos marcados como não confiáveis.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o chat_id usando orkesio_list_chats. |

### `orkesio_list_chats`

Lista conversas da conta WhatsApp com indicadores de espera (last_message_from_me e waiting_since) e filtros para saber quem aguarda resposta há mais tempo. Aplica filtros na página atual e avisa quando há mais páginas em next_cursor.

**Exemplo de pedido:** "Quem está esperando resposta há mais de 60 minutos na conta comercial?"

- **Grupo:** `chats`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Chats.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `label_id` | `string` | Não | - | Filtra conversas marcadas com esta etiqueta do WhatsApp Business. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `search` | `string` | Não | - | Texto livre usado para filtrar resultados. (ex.: `Maria`) |
| `unread` | `boolean` | Não | - | Quando ligado, retorna apenas conversas com mensagens não lidas. |
| `waiting_longer_than_minutes` | `integer` | Não | mín. `1` | Filtra conversas aguardando resposta há pelo menos esta quantidade de minutos. (ex.: `60`) |
| `waiting_only` | `boolean` | Não | - | Quando ligado, devolve apenas conversas cuja última mensagem foi enviada pelo cliente. |

#### Retorno

Página de conversas com waiting_scope, last_message_from_me, waiting_since e next_cursor quando houver mais páginas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira a conexão da conta em orkesio_inbox_status e tente novamente. |

### `orkesio_resolve_chat`

Marca uma ou mais conversas que estavam aguardando resposta como resolvidas. Fica fora de tools/list enquanto a escrita estiver desligada.

**Exemplo de pedido:** "Marque a conversa 5511999990001@s.whatsapp.net como resolvida na conta comercial."

- **Grupo:** `chats`
- **Ligada por padrão:** Sim
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.AllowWrite()`
- **Métodos do SDK:** `Chats.Resolve`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chats` | `array` | Sim | mín. `1`; máx. `25` | Lista de conversas (chat_id e opcionalmente last_message_at) a marcar como resolvidas. |

#### Retorno

Quantidade de conversas marcadas como resolvidas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Envie ao menos um item válido em chats com chat_id preenchido. |
| `permission_denied` | Habilite escrita no servidor com sdkmcp.AllowWrite(). |

### `orkesio_chat_action`

Executa ações auxiliares em uma conversa: recarregar notas do WhatsApp Business, solicitar histórico antigo ao celular ou enviar indicador de digitando/gravando (visível ao cliente).

**Exemplo de pedido:** "Recarregue as notas do WhatsApp Business da conversa 5511999990001@s.whatsapp.net."

- **Grupo:** `chats`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; escrita e extras com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("chats")`.
- **Métodos do SDK:** `Chats.RefreshNotes`, `Chats.RequestHistory`, `Chats.SendPresence`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `refresh_notes` (Busca novamente as anotações do WhatsApp Business para esta conversa.); `request_history` (Solicita mensagens mais antigas da conversa ao aparelho vinculado.); `send_presence` (Exibe digitando, gravando ou pausado em tempo real para o contato.) | Ação auxiliar executada na conversa. |
| `chat_id` | `string` | Sim | - | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `count` | `integer` | Não | - | Quantidade de mensagens antigas solicitadas quando action é request_history. (ex.: `20`) |
| `state` | `string` | Não | - | Estado de presença quando action é send_presence ("composing", "recording" ou "paused"). |

#### Retorno

Resultado da ação executada (notas recarregadas, status da sincronização ou confirmação de presença).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe action válido e os parâmetros correspondentes (state para send_presence). |

### `orkesio_delete_chat`

Exclui permanentemente uma conversa e seu histórico na Orkesio, no WhatsApp ou em ambos. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Apague apenas localmente a conversa de teste 5511999990001@s.whatsapp.net."

- **Grupo:** `chats`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e extras com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("chats")`.
- **Métodos do SDK:** `Chats.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 conversation
Account: comercial
Chat ID: 5511999990001@s.whatsapp.net
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Sim | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `local` | `boolean` | Não | Quando ligado, apaga a conversa do armazenamento local da Orkesio. |
| `whatsapp` | `boolean` | Não | Quando ligado, apaga a conversa também no WhatsApp vinculado. |

#### Retorno

Confirmação de exclusão da conversa.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo chats. |
| `not_found` | Verifique o chat_id com orkesio_list_chats. |

### `orkesio_get_chat_picture`

Obtém a URL de referência da foto de perfil de uma conversa ou grupo, sem nunca devolver base64 bruto.

**Exemplo de pedido:** "Pegue a URL da foto de perfil da conversa 5511999990001@s.whatsapp.net."

- **Grupo:** `chats`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; escrita e extras com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("chats")`.
- **Métodos do SDK:** `Chats.Picture`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Sim | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `size` | `string` | Não | Tamanho da imagem solicitada ("preview" para miniatura ou "full" para resolução completa). |

#### Retorno

Objeto contendo a URL da foto de perfil.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | O contato pode não ter foto visível ou o chat_id não existe. |

### `orkesio_update_chat`

Atualiza parcialmente atributos de uma conversa (responsável, chamado, arquivar, fixar, não lida, notas e etiquetas) preservando campos omitidos. Exige confirmação.

**Exemplo de pedido:** "Arquive a conversa 5511999990001@s.whatsapp.net e adicione a etiqueta lbl_exemplo_001."

- **Grupo:** `chats`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e extras com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("chats")`.
- **Métodos do SDK:** `Chats.Update`

#### Exemplo de prévia de confirmação

```text
Update WhatsApp chat
Account: comercial
Chat ID: 5511999990001@s.whatsapp.net
Archived: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `add_labels` | `array` | Não | Lista de IDs de etiquetas a adicionar sem remover as atuais. |
| `archived` | `boolean` | Não | Arquiva (true) ou desarquiva (false) a conversa. |
| `assigned_to` | `string` | Não | Identificador do atendente responsável pela conversa. |
| `chat_id` | `string` | Sim | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `notes` | `string` | Não | Texto das anotações do WhatsApp Business na conversa. |
| `pinned` | `boolean` | Não | Fixa (true) ou desfixa (false) a conversa no topo. |
| `remove_labels` | `array` | Não | Lista de IDs de etiquetas a remover da conversa. |
| `ticket_open` | `boolean` | Não | Abre (true) ou fecha (false) o chamado de atendimento. |
| `unread` | `boolean` | Não | Marca a conversa como não lida (true) ou lida (false). |

#### Retorno

Conversa atualizada com os novos metadados.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o chat_id em orkesio_list_chats antes de atualizar. |

### `orkesio_list_contacts`

Lista ou filtra contatos da agenda na página atual (com search_scope: "page" e aviso quando há next_cursor). Os nomes vêm embrulhados em untrusted_content.

**Exemplo de pedido:** "Procure nos contatos da conta comercial quem tem Silva no nome."

- **Grupo:** `contacts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Contacts.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `query` | `string` | Não | - | Termo de filtro aplicado aos contatos da página atual. (ex.: `Silva`) |

#### Retorno

Lista paginada de contatos com search_scope e next_cursor quando houver mais páginas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira o estado da conta em orkesio_inbox_status. |

### `orkesio_delete_contact`

Exclui permanentemente um contato salvo na agenda do WhatsApp. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Remova o contato 5511999990001 da agenda da conta comercial."

- **Grupo:** `contacts`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Listagem ligada no perfil padrão; escrita e exclusão com `sdkmcp.WithGroups("contacts")`.
- **Métodos do SDK:** `Contacts.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 contact
Account: comercial
Contact ID: 5511999990001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `contact_id` | `string` | Sim | Número de telefone com código do país ou JID do contato. (ex.: `5511999990001`) |

#### Retorno

Confirmação de remoção do contato.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo contacts. |

### `orkesio_save_contact`

Salva ou atualiza o nome de um contato na agenda do WhatsApp. Exige confirmação.

**Exemplo de pedido:** "Salve o número 5511999990001 como Maria Silva na conta comercial."

- **Grupo:** `contacts`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Listagem ligada no perfil padrão; escrita e exclusão com `sdkmcp.WithGroups("contacts")`.
- **Métodos do SDK:** `Contacts.Save`

#### Exemplo de prévia de confirmação

```text
Save WhatsApp contact
Account: comercial
Contact ID: 5511999990001
Name: Maria Silva
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `contact_id` | `string` | Sim | Número de telefone com código do país ou JID do contato. (ex.: `5511999990001`) |
| `name` | `string` | Sim | Nome completo ou comercial a gravar na agenda. (ex.: `Maria Silva`) |

#### Retorno

Confirmação de salvamento do contato.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe contact_id e name preenchidos. |

### `orkesio_inbox_status`

Verifica se a caixa de entrada WhatsApp está conectada, sem nunca devolver tokens, inbox IDs nem QR Code.

**Exemplo de pedido:** "A conta comercial está conectada no WhatsApp agora?"

- **Grupo:** `inbox`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Inbox.Status`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Estado de conexão, telefone conectado, nome do perfil e motivo de última desconexão.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Verifique se o servidor Orkesio está acessível e se as credenciais da conta são válidas. |

### `orkesio_disconnect_inbox`

Desconecta (padrão), reinicia ou exclui permanentemente a sessão da caixa de entrada. Exige permissão de exclusão e confirmação; a ação delete não pode ser desfeita.

**Exemplo de pedido:** "Reinicie a conexão da caixa de entrada comercial."

- **Grupo:** `inbox`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Status ligado no perfil padrão; demais ações com `sdkmcp.WithGroups("inbox")`.
- **Métodos do SDK:** `Inbox.Delete`, `Inbox.Disconnect`, `Inbox.Reset`

#### Exemplo de prévia de confirmação

```text
DISCONNECT 1 inbox
Account: comercial
Action: disconnect
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Não | `disconnect` (Desconecta a sessão do WhatsApp Web mantendo o cadastro da caixa.); `reset` (Reinicia a conexão da caixa sem apagar a configuração.); `delete` (Exclui permanentemente a caixa de entrada e seus dados (irreversível).) | Operação aplicada à sessão da caixa de entrada. |

#### Retorno

Estado resultante da operação na caixa de entrada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo inbox. |

### `orkesio_get_inbox_group`

Consulta os membros do grupo compartilhado de caixas de entrada associado à conta.

**Exemplo de pedido:** "Quais caixas de entrada compartilham CRM com a conta comercial?"

- **Grupo:** `inbox`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Status ligado no perfil padrão; demais ações com `sdkmcp.WithGroups("inbox")`.
- **Métodos do SDK:** `Inbox.Group`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Identificador do grupo e lista de contas/caixas vinculadas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Verifique se o recurso está disponível na versão atual do servidor Orkesio. |

### `orkesio_manage_inbox_group`

Sai do grupo compartilhado de caixas de entrada ou remove outra conta membro dele. Exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Remova a conta 5511999990002 do grupo compartilhado da conta comercial."

- **Grupo:** `inbox`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Status ligado no perfil padrão; demais ações com `sdkmcp.WithGroups("inbox")`.
- **Métodos do SDK:** `Inbox.LeaveGroup`, `Inbox.RemoveGroupMember`

#### Exemplo de prévia de confirmação

```text
Modify inbox group membership
Account: comercial
Action: leave
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `leave` (Remove a caixa atual do grupo compartilhado.); `remove_member` (Remove outro membro específico do grupo (exige member_inbox_id).) | Ação de saída ou remoção no grupo de caixas. |
| `member_inbox_id` | `string` | Não | - | Identificador da conta membro a remover quando action é remove_member. (ex.: `5511999990002`) |

#### Retorno

Composição atualizada do grupo de caixas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe member_inbox_id quando action for remove_member. |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo inbox. |

### `orkesio_update_inbox`

Atualiza parcialmente o nome de exibição ou a presença padrão da caixa de entrada. Exige confirmação.

**Exemplo de pedido:** "Altere o nome da caixa de entrada comercial para Atendimento SP."

- **Grupo:** `inbox`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Status ligado no perfil padrão; demais ações com `sdkmcp.WithGroups("inbox")`.
- **Métodos do SDK:** `Inbox.Update`

#### Exemplo de prévia de confirmação

```text
Update inbox configuration
Account: comercial
Name: Comercial Principal
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `name` | `string` | Não | Novo nome de exibição da caixa de entrada. (ex.: `Atendimento SP`) |
| `presence` | `string` | Não | Nova presença padrão ("available" ou "unavailable"). |

#### Retorno

Caixa de entrada atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe name ou presence válido ("available" ou "unavailable"). |

### `orkesio_list_labels`

Lista todas as etiquetas do WhatsApp Business configuradas na conta, com nomes embrulhados em untrusted_content.

**Exemplo de pedido:** "Quais etiquetas existem na conta comercial?"

- **Grupo:** `labels`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Labels.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Lista de etiquetas com ID, nome e cor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confirme se a conta está conectada em orkesio_inbox_status. |

### `orkesio_create_label`

Cria uma nova etiqueta do WhatsApp Business na conta.

**Exemplo de pedido:** "Crie a etiqueta VIP na conta comercial."

- **Grupo:** `labels`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("labels")`.
- **Métodos do SDK:** `Labels.Create`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `color` | `integer` | Não | Índice numérico da cor no WhatsApp Business. (ex.: `3`) |
| `name` | `string` | Sim | Nome de exibição da nova etiqueta. (ex.: `VIP`) |

#### Retorno

Etiqueta criada com identificador e cor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe name preenchido e um índice de cor válido. |

### `orkesio_delete_label`

Exclui permanentemente uma etiqueta do WhatsApp Business. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Exclua a etiqueta lbl_exemplo_001 da conta comercial."

- **Grupo:** `labels`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("labels")`.
- **Métodos do SDK:** `Labels.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 label
Account: comercial
Label ID: lbl_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `label_id` | `string` | Sim | Identificador da etiqueta a excluir. (ex.: `lbl_exemplo_001`) |

#### Retorno

Confirmação de exclusão da etiqueta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o label_id em orkesio_list_labels. |

### `orkesio_sync_labels`

Sincroniza as etiquetas da caixa de entrada com o WhatsApp Business.

**Exemplo de pedido:** "Sincronize as etiquetas da conta comercial com o WhatsApp."

- **Grupo:** `labels`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("labels")`.
- **Métodos do SDK:** `Labels.Sync`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `full` | `boolean` | Não | Quando ligado, solicita ressincronização completa em vez de incremental. |

#### Retorno

Status confirmando o disparo da sincronização.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira se a conta está conectada em orkesio_inbox_status. |

### `orkesio_update_label`

Atualiza o nome ou a cor de uma etiqueta preservando automaticamente os campos omitidos por leitura prévia.

**Exemplo de pedido:** "Renomeie a etiqueta lbl_exemplo_001 para Prioridade Alta."

- **Grupo:** `labels`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("labels")`.
- **Métodos do SDK:** `Labels.Update`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `color` | `integer` | Não | Novo índice numérico de cor. |
| `label_id` | `string` | Sim | Identificador da etiqueta a editar. (ex.: `lbl_exemplo_001`) |
| `name` | `string` | Não | Novo nome da etiqueta. |

#### Retorno

Etiqueta atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o label_id em orkesio_list_labels. |

### `orkesio_list_messages`

Lista mensagens recentes de uma conversa, devolvendo mídias apenas como referências (nunca base64) e embrulhando textos, nomes, legendas e nomes de arquivo em untrusted_content.

**Exemplo de pedido:** "Mostre as últimas 15 mensagens da conversa 5511999990001@s.whatsapp.net na conta comercial."

- **Grupo:** `messages`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Messages.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Sim | - | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |

#### Retorno

Página de mensagens ordenadas com metadados de mídia e next_cursor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o chat_id usando orkesio_list_chats. |

### `orkesio_reply_chat`

Responde em texto puro dentro de uma conversa já existente sem pedir confirmação. Só fica disponível quando o dono do servidor ativa explicitamente WithSkipConfirmForExistingChatReplies() junto com AllowWrite(); valida o chat_id na API e recusa números novos, mídia e encaminhamento.

**Exemplo de pedido:** "Responda na conversa 5511999990001@s.whatsapp.net que o orçamento foi aprovado."

- **Grupo:** `messages`
- **Ligada por padrão:** Sim
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.AllowWrite()` + `orkesiomcp.WithSkipConfirmForExistingChatReplies()`
- **Métodos do SDK:** `Chats.Get`, `Messages.Send`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Sim | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `reply_to` | `string` | Não | Identificador opcional da mensagem anterior citada na resposta. |
| `text` | `string` | Sim | Texto puro enviado na resposta para a conversa existente. |

#### Retorno

Mensagem enfileirada com ID e status inicial ("queued").

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | A conversa não existe; para enviar a um número novo use orkesio_send_message com confirmação. |
| `uncertain_outcome` | Falha de rede ou 5xx após enviar. Confira orkesio_list_messages antes de reenviar. |

### `orkesio_send_message`

Envia mensagem de texto ou mídia HTTPS pública para uma pessoa real no WhatsApp. Sempre exige confirmação exibindo conta, destinatário consultado pela API e texto completo; aceita chat_id ou phone (nunca ambos). Em erro de rede ou 5xx devolve uncertain_outcome sem repetir sozinha.

**Exemplo de pedido:** "Envie para 5511999990001 na conta comercial: Olá! Seu orçamento foi aprovado."

- **Grupo:** `messages`
- **Ligada por padrão:** Sim
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()`
- **Métodos do SDK:** `Messages.Send`

#### Exemplo de prévia de confirmação

```text
Send WhatsApp message
Account: comercial
Target: 5511999990001
Recipient: unknown contact
Type: text
--- BEGIN MESSAGE (1 lines, 58 chars) ---
> Olá Maria, confirmamos seu atendimento para amanhã às 10h.
--- END MESSAGE ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `caption` | `string` | Não | - | Legenda exibida junto com imagem, vídeo ou documento. |
| `chat_id` | `string` | Não | - | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `file_name` | `string` | Não | - | Nome do arquivo exibido ao destinatário para documentos. |
| `forwarded` | `boolean` | Não | - | Quando ligado, marca a mensagem como encaminhada. |
| `media_type` | `string` | Não | `image` (Envia o arquivo como imagem.); `video` (Envia o arquivo como vídeo.); `audio` (Envia o arquivo como áudio.); `document` (Envia o arquivo como documento anexado.); `sticker` (Envia o arquivo como figurinha.) | Tipo da mídia enviada quando media_url é informado. |
| `media_url` | `string` | Não | - | URL HTTPS pública do arquivo de mídia (sem endereços locais/privados). |
| `phone` | `string` | Não | - | Telefone com código do país (use chat_id ou phone, nunca os dois juntos). (ex.: `5511999990001`) |
| `reply_to` | `string` | Não | - | Identificador opcional da mensagem citada. |
| `text` | `string` | Não | - | Texto da mensagem quando não envia mídia. |

#### Retorno

Mensagem aceita pela fila da caixa com ID e status (geralmente "queued", ainda não entregue).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou 5xx após disparar. Consulte orkesio_list_messages antes de enviar novamente para evitar duplicidade. |
| `invalid_argument` | Informe chat_id OU phone (nunca ambos), forneça texto ou media_url HTTPS público e valide media_type. |

### `orkesio_delete_message`

Apaga uma mensagem para todos os participantes no WhatsApp. Ação irreversível e visível aos destinatários. Exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Apague para todos a mensagem msg_exemplo_001 na conta comercial."

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 message
Account: comercial
Message ID: msg_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `message_id` | `string` | Sim | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |

#### Retorno

Confirmação de exclusão da mensagem.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo messages. |
| `not_found` | Confira o message_id em orkesio_list_messages. |

### `orkesio_edit_message`

Edita o texto de uma mensagem já enviada no WhatsApp (visível para pessoas reais). Sempre exige confirmação mostrando o novo texto completo.

**Exemplo de pedido:** "Edite a mensagem msg_exemplo_001 para dizer: Orçamento atualizado para R$ 150,00."

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.Edit`

#### Exemplo de prévia de confirmação

```text
Edit WhatsApp message
Account: comercial
Message ID: msg_exemplo_001
--- BEGIN MESSAGE (1 lines, 26 chars) ---
> Horário ajustado para 11h.
--- END MESSAGE ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `message_id` | `string` | Sim | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `text` | `string` | Sim | Novo texto completo que substituirá o conteúdo atual. |

#### Retorno

Mensagem atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe message_id e o novo text não vazio. |

### `orkesio_get_message_receipts`

Lista os recibos individuais de entrega, leitura e reprodução de uma mensagem por participante.

**Exemplo de pedido:** "Quem já leu a mensagem msg_exemplo_001 na conta comercial?"

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.Receipts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `message_id` | `string` | Sim | - | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `status` | `string` | Não | - | Filtra recibos por estado ("delivered", "read" ou "played"). |

#### Retorno

Resumo de contagens e recibos individuais com next_cursor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o message_id em orkesio_list_messages. |

### `orkesio_message_action`

Executa ações auxiliares em mensagens: marcar como lidas ou solicitar recarregamento ao aparelho vinculado.

**Exemplo de pedido:** "Marque as mensagens msg_exemplo_001 e msg_exemplo_002 como lidas na conta comercial."

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.MarkRead`, `Messages.Reload`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `mark_read` (Marca uma ou mais mensagens recebidas como lidas (exige message_ids).); `reload` (Solicita novamente a mensagem ao celular vinculado (exige message_id).) | Ação executada sobre a mensagem. |
| `message_id` | `string` | Não | - | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `message_ids` | `array` | Não | - | Lista de IDs de mensagens quando action é mark_read. |

#### Retorno

Resultado individual da marcação de leitura ou confirmação de recarregamento.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Envie message_ids para mark_read ou message_id para reload. |

### `orkesio_message_activity`

Consulta o resumo de volume de mensagens nas últimas 24 horas e eventuais erros recentes de webhook na conta.

**Exemplo de pedido:** "Qual foi o volume de mensagens enviadas e recebidas nas últimas 24 horas na conta comercial?"

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.Activity`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Resumo de mensagens diretas, grupos, faixas horárias e falhas de webhook.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira se a conta está conectada em orkesio_inbox_status. |

### `orkesio_pin_message`

Fixa ou desafixa uma mensagem de forma visível na conversa do WhatsApp. Exige confirmação.

**Exemplo de pedido:** "Fixe a mensagem msg_exemplo_001 por 7 dias na conta comercial."

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.Pin`

#### Exemplo de prévia de confirmação

```text
Pin or unpin WhatsApp message
Account: comercial
Message ID: msg_exemplo_001
Pin: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `duration_days` | `integer` | Não | mín. `1` | Quantidade de dias em que a mensagem permanecerá fixada. (ex.: `7`) |
| `message_id` | `string` | Sim | - | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `pin` | `boolean` | Não | - | Quando ligado, fixa a mensagem; quando desligado, desafixa. |

#### Retorno

Mensagem atualizada com estado de fixação.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o message_id em orkesio_list_messages. |

### `orkesio_react_message`

Envia ou remove uma reação com emoji visível aos participantes de uma mensagem no WhatsApp. Exige confirmação.

**Exemplo de pedido:** "Reaja com 👍 na mensagem msg_exemplo_001 na conta comercial."

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.React`

#### Exemplo de prévia de confirmação

```text
React to WhatsApp message
Account: comercial
Message ID: msg_exemplo_001
Emoji: 👍
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `emoji` | `string` | Sim | Emoji da reação (por exemplo, "👍"), ou vazio para remover. (ex.: `👍`) |
| `message_id` | `string` | Sim | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |

#### Retorno

Mensagem atualizada com a reação aplicada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o message_id em orkesio_list_messages. |

### `orkesio_update_payment_status`

Atualiza o status visível de uma mensagem de cobrança enviada anteriormente no WhatsApp, notificando o cliente final na conversa. Exige confirmação.

**Exemplo de pedido:** "Marque a cobrança msg_cobranca_001 como paga na conta comercial."

- **Grupo:** `messages`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; envio com `sdkmcp.AllowWrite()` e extras com `sdkmcp.WithGroups("messages")`.
- **Métodos do SDK:** `Messages.UpdatePaymentStatus`

#### Exemplo de prévia de confirmação

```text
Update visible payment status
Account: comercial
Message ID: msg_exemplo_001
Status: paid
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `message_id` | `string` | Sim | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `note` | `string` | Não | Observação opcional enviada junto com a atualização. |
| `paid` | `boolean` | Não | Marca a cobrança como paga (true) ou não paga (false). |
| `status` | `string` | Não | Novo status exibido na conversa para a cobrança. |

#### Retorno

Status atualizado e identificador da mensagem de confirmação enviada na conversa.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o message_id da cobrança original em orkesio_list_messages. |

### `orkesio_check_numbers`

Verifica se até 25 números de telefone por chamada possuem conta ativa no WhatsApp. Aplica cota horária por usuário e conta (padrão de 60 números por hora) para impedir varredura em massa.

**Exemplo de pedido:** "Verifique se o número 5511999990001 tem WhatsApp usando a conta comercial."

- **Grupo:** `numbers`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Numbers.Check`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `phones` | `array` | Sim | mín. `1`; máx. `25` | Lista de 1 a 25 telefones com código do país (por exemplo, ["5511999990001"]). |

#### Retorno

Resultado por número indicando se está no WhatsApp, o JID resolvido e a cota restante.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `rate_limited` | A cota horária de números verificados foi atingida; aguarde a janela móvel de 1 hora. |
| `invalid_argument` | Envie entre 1 e 25 números válidos em phones. |

### `orkesio_list_replies`

Lista respostas rápidas cadastradas na conta em formato paginado.

**Exemplo de pedido:** "Quais respostas rápidas existem na conta comercial?"

- **Grupo:** `replies`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Replies.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |

#### Retorno

Página de respostas rápidas com atalhos e next_cursor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira se a conta está conectada em orkesio_inbox_status. |

### `orkesio_delete_reply`

Exclui permanentemente uma resposta rápida da conta. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Exclua a resposta rápida rep_exemplo_001 da conta comercial."

- **Grupo:** `replies`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("replies")`.
- **Métodos do SDK:** `Replies.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 quick reply
Account: comercial
Reply ID: rep_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `reply_id` | `string` | Sim | Identificador da resposta rápida a excluir. (ex.: `rep_exemplo_001`) |

#### Retorno

Confirmação de exclusão da resposta rápida.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o reply_id em orkesio_list_replies. |

### `orkesio_get_reply`

Consulta o atalho e o conteúdo completo de uma resposta rápida específica.

**Exemplo de pedido:** "Mostre o conteúdo da resposta rápida rep_exemplo_001 na conta comercial."

- **Grupo:** `replies`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("replies")`.
- **Métodos do SDK:** `Replies.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `reply_id` | `string` | Sim | Identificador da resposta rápida consultada. (ex.: `rep_exemplo_001`) |

#### Retorno

Detalhes da resposta rápida com atalho e mensagem.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o reply_id em orkesio_list_replies. |

### `orkesio_save_reply`

Cria uma nova resposta rápida ou atualiza o atalho e o texto de uma resposta existente.

**Exemplo de pedido:** "Crie a resposta rápida boas-vindas com o texto: Olá! Como posso ajudar?"

- **Grupo:** `replies`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** Listagem ligada no perfil padrão; alterações com `sdkmcp.WithGroups("replies")`.
- **Métodos do SDK:** `Replies.Create`, `Replies.Update`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `create` (Cadastra uma nova resposta rápida com atalho e texto.); `update` (Atualiza atalho ou texto de uma resposta existente (exige reply_id).) | Define se cria uma nova resposta rápida ou atualiza uma existente. |
| `reply_id` | `string` | Não | - | Identificador da resposta rápida quando action é update. (ex.: `rep_exemplo_001`) |
| `shortcut` | `string` | Não | - | Texto de atalho usado pela equipe. (ex.: `boas-vindas`) |
| `text` | `string` | Não | - | Texto completo da resposta rápida. |

#### Retorno

Resposta rápida criada ou atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe reply_id ao atualizar e shortcut com text ao criar. |

### `orkesio_get_account_info`

Consulta configurações e diagnósticos da conta WhatsApp: privacidade, dispositivos vinculados, sincronização inicial de histórico ou limites de novas conversas.

**Exemplo de pedido:** "Verifique os limites de novas conversas e os dispositivos vinculados na conta comercial."

- **Grupo:** `account`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("account")`
- **Métodos do SDK:** `Account.GetPrivacy`, `Account.HistorySyncStatus`, `Account.ListDevices`, `Account.MessageLimits`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `kind` | `string` | Sim | `privacy` (Regras atuais de privacidade da conta (visto por último, foto, grupos e leitura).); `devices` (Lista de aparelhos e sessões vinculados à conta WhatsApp.); `history_sync` (Progresso e diagnóstico da sincronização inicial de histórico.); `message_limits` (Cota e eventuais restrições ativas para iniciar novas conversas.) | Qual informação da conta consultar. |

#### Retorno

Objeto com as informações da conta correspondentes ao kind escolhido.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe kind como privacy, devices, history_sync ou message_limits e confira o nome da conta. |
| `upstream_error` | Confira se a conta está conectada com orkesio_inbox_status antes de consultar novamente. |

### `orkesio_update_account_privacy`

Atualiza parcialmente a privacidade da conta WhatsApp preservando os campos omitidos. Exige confirmação antes de aplicar.

**Exemplo de pedido:** "Desative a confirmação de leitura na conta comercial."

- **Grupo:** `account`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("account")`
- **Métodos do SDK:** `Account.UpdatePrivacy`

#### Exemplo de prévia de confirmação

```text
Update WhatsApp account privacy
Account: comercial
Last seen: contacts
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `call_add` | `string` | Não | Quem pode iniciar chamadas para esta conta. |
| `default_ephemeral_seconds` | `integer` | Não | Tempo padrão em segundos para mensagens temporárias em novas conversas. |
| `group_add` | `string` | Não | Quem pode adicionar esta conta a grupos no WhatsApp. |
| `last_seen` | `string` | Não | Quem pode ver o horário de visto por último. |
| `link_previews` | `string` | Não | Controla se a conta gera prévias automáticas de links. |
| `messages` | `string` | Não | Define quem pode enviar mensagens para a conta. |
| `online` | `string` | Não | Controla visibilidade online ("all" ou "match_last_seen"). |
| `profile_picture` | `string` | Não | Quem pode ver a foto de perfil da conta. |
| `read_receipts` | `string` | Não | Controla confirmações de leitura ("all" ou "none"). |
| `status` | `string` | Não | Quem pode ver as atualizações de Status. |

#### Retorno

Configuração de privacidade atualizada da conta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Envie ao menos um campo de privacidade com valor aceito pelo WhatsApp. |
| `permission_denied` | Habilite escrita com sdkmcp.AllowWrite() e inclua o grupo account. |

### `orkesio_list_blocks`

Lista os identificadores de contatos atualmente bloqueados na conta WhatsApp.

**Exemplo de pedido:** "Quais contatos estão bloqueados na conta comercial?"

- **Grupo:** `blocks`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("blocks")`
- **Métodos do SDK:** `Blocks.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Lista de telefones ou JIDs bloqueados na conta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confirme se a caixa está conectada em orkesio_inbox_status e tente novamente. |

### `orkesio_manage_block`

Bloqueia ou desbloqueia um contato na conta WhatsApp. Exige confirmação humana antes de alterar o bloqueio.

**Exemplo de pedido:** "Bloqueie o número 5511999990001 na conta comercial."

- **Grupo:** `blocks`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("blocks")`
- **Métodos do SDK:** `Blocks.Block`, `Blocks.Unblock`

#### Exemplo de prévia de confirmação

```text
Manage WhatsApp contact block
Account: comercial
Action: block
Contact ID: 5511999990001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `block` (Bloqueia o contato impedindo novas mensagens e ligações.); `unblock` (Remove o bloqueio e volta a aceitar mensagens e ligações do contato.) | Define se o contato será bloqueado ou desbloqueado. |
| `contact_id` | `string` | Sim | - | Número de telefone com código do país ou JID do contato. (ex.: `5511999990001`) |

#### Retorno

Lista atualizada de contatos bloqueados após a operação.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe action como block ou unblock e forneça um contact_id válido. |
| `permission_denied` | Habilite escrita com sdkmcp.AllowWrite() e o grupo blocks. |

### `orkesio_create_catalog_product`

Cria um novo produto no catálogo público do WhatsApp Business. Visível aos clientes após aprovação. Exige confirmação.

**Exemplo de pedido:** "Cadastre o produto Camiseta Exemplo no catálogo da conta comercial."

- **Grupo:** `business`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("business")`
- **Métodos do SDK:** `Business.CreateProduct`

#### Exemplo de prévia de confirmação

```text
Create WhatsApp Business catalog product
Account: comercial
Name: Plano Mensal de Suporte
URL: https://example.com/produtos/plano-mensal
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `currency` | `string` | Não | Código ISO 4217 da moeda (por exemplo, BRL). (ex.: `BRL`) |
| `description` | `string` | Não | Descrição comercial do produto. |
| `name` | `string` | Sim | Nome do produto exibido no catálogo. (ex.: `Camiseta Exemplo`) |
| `retailer_id` | `string` | Não | Código interno (SKU) do produto no seu estoque. (ex.: `SKU-001`) |
| `url` | `string` | Não | Endereço HTTPS da página do produto na sua loja. (ex.: `https://loja.example.com/camiseta`) |

#### Retorno

Produto recém-cadastrado com identificador e status de revisão.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe name obrigatório e confira o formato de currency e url. |
| `permission_denied` | Habilite escrita com sdkmcp.AllowWrite() e o grupo business. |

### `orkesio_delete_catalog_item`

Exclui permanentemente um produto ou uma coleção do catálogo WhatsApp Business. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Exclua o produto prod_exemplo_001 do catálogo da conta comercial."

- **Grupo:** `business`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("business")`
- **Métodos do SDK:** `Business.DeleteCollection`, `Business.DeleteProduct`

#### Exemplo de prévia de confirmação

```text
Delete 1 catalog product
Account: comercial
Kind: product
Item ID: prod_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `item_id` | `string` | Sim | - | Identificador do produto ou da coleção a excluir. (ex.: `prod_exemplo_001`) |
| `kind` | `string` | Sim | `product` (Remove um produto específico do catálogo.); `collection` (Remove uma coleção de produtos do catálogo.) | Tipo de item do catálogo a remover. |

#### Retorno

Confirmação da exclusão do item no catálogo.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o item_id com orkesio_get_business_info antes de tentar remover. |
| `permission_denied` | Ative exclusão com sdkmcp.AllowDelete() e o grupo business. |

### `orkesio_get_business_info`

Consulta informações do WhatsApp Business: perfil comercial, categorias disponíveis, lista de produtos, produto específico ou coleções.

**Exemplo de pedido:** "Liste os produtos cadastrados no catálogo da conta comercial."

- **Grupo:** `business`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("business")`
- **Métodos do SDK:** `Business.GetProduct`, `Business.GetProfile`, `Business.ListCategories`, `Business.ListCollections`, `Business.ListProducts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Não | - | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `kind` | `string` | Sim | `profile` (Dados do perfil WhatsApp Business da conta ou de chat_id.); `categories` (Lista oficial de categorias do WhatsApp Business.); `products` (Lista paginada de produtos do catálogo.); `product` (Detalhes completos de um único produto (exige product_id).); `collections` (Lista paginada de coleções do catálogo.) | Tipo de dado comercial a consultar. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `product_id` | `string` | Não | - | Identificador do produto quando kind é product. (ex.: `prod_exemplo_001`) |

#### Retorno

Perfil, categorias, produtos ou coleções conforme o kind solicitado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe product_id quando kind for product e confira o valor de kind. |

### `orkesio_manage_catalog_collection`

Cria ou atualiza uma coleção de produtos no catálogo WhatsApp Business. Exige confirmação antes de gravar.

**Exemplo de pedido:** "Crie a coleção Ofertas da Semana com o produto prod_exemplo_001 na conta comercial."

- **Grupo:** `business`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("business")`
- **Métodos do SDK:** `Business.CreateCollection`, `Business.UpdateCollection`

#### Exemplo de prévia de confirmação

```text
Manage catalog collection
Account: comercial
Action: create
Name: Destaques do Mês
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `create` (Cria uma nova coleção com nome e lista inicial de produtos.); `update` (Renomeia uma coleção existente ou adiciona e remove produtos.) | Operação desejada na coleção. |
| `add_product_ids` | `array` | Não | - | IDs de produtos a adicionar ao atualizar a coleção. |
| `collection_id` | `string` | Não | - | Identificador da coleção (obrigatório quando action é update). (ex.: `col_exemplo_001`) |
| `name` | `string` | Não | - | Nome exibido da coleção. (ex.: `Ofertas da Semana`) |
| `product_ids` | `array` | Não | - | Lista de IDs de produtos ao criar a coleção. |
| `remove_product_ids` | `array` | Não | - | IDs de produtos a retirar ao atualizar a coleção. |

#### Retorno

Coleção criada ou atualizada com status de revisão.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe collection_id ao atualizar e name com product_ids ao criar. |

### `orkesio_update_business_profile`

Atualiza descrição, e-mail ou endereço no perfil público do WhatsApp Business (envia alterações parciais preservando campos omitidos). Exige confirmação.

**Exemplo de pedido:** "Atualize o e-mail comercial da conta para contato@example.com."

- **Grupo:** `business`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("business")`
- **Métodos do SDK:** `Business.UpdateProfile`

#### Exemplo de prévia de confirmação

```text
Update public WhatsApp Business profile
Account: comercial
Email: contato@example.com
Address: Av. Paulista, 1000, São Paulo - SP
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `address` | `string` | Não | Novo endereço físico exibido no perfil. |
| `description` | `string` | Não | Nova descrição comercial exibida no perfil. |
| `email` | `string` | Não | Novo e-mail de contato comercial. (ex.: `contato@example.com`) |

#### Retorno

Perfil WhatsApp Business atualizado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe pelo menos um campo (description, email ou address) para atualizar. |

### `orkesio_update_catalog_product`

Atualiza parcialmente nome, descrição, moeda ou visibilidade de um produto no catálogo WhatsApp Business. Exige confirmação.

**Exemplo de pedido:** "Oculte o produto prod_exemplo_001 do catálogo da conta comercial."

- **Grupo:** `business`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("business")`
- **Métodos do SDK:** `Business.UpdateProduct`

#### Exemplo de prévia de confirmação

```text
Update catalog product
Account: comercial
Product ID: prod_exemplo_001
Name: Plano Mensal Atualizado
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `currency` | `string` | Não | Novo código ISO 4217 da moeda. |
| `description` | `string` | Não | Nova descrição do produto. |
| `is_hidden` | `boolean` | Não | Quando ligado, oculta o produto para clientes; quando desligado, volta a exibir. |
| `name` | `string` | Não | Novo nome de exibição do produto. |
| `product_id` | `string` | Sim | Identificador do produto a atualizar. (ex.: `prod_exemplo_001`) |

#### Retorno

Produto atualizado no catálogo.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o product_id com orkesio_get_business_info antes de editar. |

### `orkesio_list_call_agents`

Lista os operadores conectados ao motor de chamadas de voz da conta.

**Exemplo de pedido:** "Quais operadores de voz estão conectados agora na conta comercial?"

- **Grupo:** `calls`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("calls")`
- **Métodos do SDK:** `Calls.ListAgents`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Lista de operadores ativos com contagem de conexões.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confirme se a caixa está ativa em orkesio_inbox_status e tente novamente. |

### `orkesio_make_call`

Inicia uma chamada de voz no WhatsApp para um contato real. Exige confirmação e nunca repete sozinha; em erro de rede ou 5xx devolve uncertain_outcome para você conferir antes de ligar novamente.

**Exemplo de pedido:** "Ligue pelo WhatsApp para o número 5511999990001 pela conta comercial."

- **Grupo:** `calls`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("calls")`
- **Métodos do SDK:** `Calls.Make`

#### Exemplo de prévia de confirmação

```text
Place outgoing WhatsApp voice call
Account: comercial
To: 5511999990001
Audio URL: https://example.com/audio/aviso.ogg
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `audio_url` | `string` | Não | - | Endereço HTTPS público de um áudio opcional para reproduzir na ligação. |
| `max_seconds` | `integer` | Não | mín. `1` | Tempo máximo em segundos de toque ou duração da chamada. (ex.: `30`) |
| `to` | `string` | Sim | - | Telefone com código do país ou JID do destinatário. (ex.: `5511999990001`) |

#### Retorno

Registro da chamada iniciada e status do áudio opcional.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após disparar. Confira se a chamada tocou no WhatsApp antes de tentar de novo. |
| `invalid_argument` | Confira o telefone em to e valide que audio_url usa HTTPS público. |

### `orkesio_reject_call`

Recusa uma chamada de voz recebida no WhatsApp. Exige confirmação antes de rejeitar.

**Exemplo de pedido:** "Recuse a chamada recebida call_exemplo_001 na conta comercial."

- **Grupo:** `calls`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("calls")`
- **Métodos do SDK:** `Calls.Reject`

#### Exemplo de prévia de confirmação

```text
Reject incoming WhatsApp call
Account: comercial
Call ID: call_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `call_id` | `string` | Sim | Identificador da chamada recebida a recusar. (ex.: `call_exemplo_001`) |
| `chat_id` | `string` | Não | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |

#### Retorno

Confirmação de que a chamada foi recusada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | A chamada pode já ter sido encerrada ou atendida; verifique o estado atual. |

### `orkesio_create_campaign`

Cria uma campanha de disparo em massa no WhatsApp para múltiplos destinatários reais. Exige permissão bulk_delete (AllowBulkDestructive) e confirmação mostrando o total de destinatários. Em erro de rede ou 5xx devolve uncertain_outcome sem repetir sozinha.

**Exemplo de pedido:** "Crie uma campanha chamada Aviso Manutencao enviando o texto de aviso para 5511999990001 e 5511999990002."

- **Grupo:** `campaigns`
- **Ligada por padrão:** Não
- **Permissão:** `bulk_delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("campaigns")`
- **Métodos do SDK:** `Campaigns.Create`

#### Exemplo de prévia de confirmação

```text
Create bulk campaign
Account: comercial
Name: "Lembrete de Renovação"
Recipients: 0 recipient(s):
--- BEGIN MESSAGE (1 lines, 36 chars) ---
> Olá, sua assinatura vence em 3 dias.
--- END MESSAGE ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `name` | `string` | Sim | - | Nome legível da campanha. (ex.: `Aviso Manutencao`) |
| `recipients` | `array` | Sim | mín. `1` | Lista de telefones ou identificadores de conversa que receberão a mensagem. |
| `text` | `string` | Sim | - | Texto enviado para todos os destinatários da campanha. |

#### Retorno

Campanha criada com identificador, estado e total de mensagens.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha após o envio do pedido. Liste as campanhas com orkesio_list_campaigns antes de criar outra para evitar disparo duplo. |
| `bulk_destructive_disabled` | Habilite disparo em massa com sdkmcp.AllowBulkDestructive() e o grupo campaigns. |

### `orkesio_delete_campaign`

Exclui permanentemente uma única campanha. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Exclua a campanha cmp_exemplo_001 da conta comercial."

- **Grupo:** `campaigns`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("campaigns")`
- **Métodos do SDK:** `Campaigns.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 campaign
Account: comercial
Campaign ID: camp_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `campaign_id` | `string` | Sim | Identificador da campanha a excluir. (ex.: `cmp_exemplo_001`) |

#### Retorno

Confirmação de exclusão da campanha.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o campaign_id em orkesio_list_campaigns antes de tentar excluir. |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo campaigns. |

### `orkesio_delete_many_campaigns`

Exclui permanentemente várias campanhas de uma vez conforme filtro de status ou idade. Exige pelo menos um filtro, permissão bulk_delete e confirmação mostrando quantas campanhas serão afetadas.

**Exemplo de pedido:** "Remova todas as campanhas concluídas com mais de 168 horas na conta comercial."

- **Grupo:** `campaigns`
- **Ligada por padrão:** Não
- **Permissão:** `bulk_delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("campaigns")`
- **Métodos do SDK:** `Campaigns.DeleteMany`

#### Exemplo de prévia de confirmação

```text
Bulk delete campaigns
Account: comercial
Estimated campaigns matching filter: 0
Status filter: paused
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `all` | `boolean` | Não | - | Quando ligado, confirma a exclusão de todas as campanhas compatíveis com os filtros. |
| `older_than_hours` | `integer` | Não | mín. `1` | Remove apenas campanhas criadas há mais horas que este valor. (ex.: `168`) |
| `status` | `string` | Não | - | Remove apenas campanhas neste estado (por exemplo, completed ou paused). |

#### Retorno

Quantidade de campanhas e mensagens removidas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe pelo menos um filtro (status, older_than_hours ou all: true) para evitar exclusão acidental. |
| `bulk_destructive_disabled` | Habilite ações em massa com sdkmcp.AllowBulkDestructive() e o grupo campaigns. |

### `orkesio_get_campaign_info`

Consulta detalhes de uma campanha, lista suas mensagens ou retorna as estatísticas do processador de campanhas.

**Exemplo de pedido:** "Mostre os detalhes e contadores de entrega da campanha cmp_exemplo_001."

- **Grupo:** `campaigns`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("campaigns")`
- **Métodos do SDK:** `Campaigns.Get`, `Campaigns.ListMessages`, `Campaigns.Stats`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `campaign_id` | `string` | Sim | - | Identificador da campanha consultada. (ex.: `cmp_exemplo_001`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `kind` | `string` | Sim | `details` (Dados completos e contadores de envio, entrega e falhas da campanha.); `messages` (Lista paginada das mensagens individuais geradas pela campanha.); `stats` (Métricas atuais de vazão e próximo disparo do motor de campanhas.) | Tipo de consulta sobre a campanha. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |

#### Retorno

Detalhes da campanha, página de mensagens ou estatísticas conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o campaign_id com orkesio_list_campaigns. |

### `orkesio_list_campaigns`

Lista campanhas de disparo em massa da conta com filtro opcional por estado.

**Exemplo de pedido:** "Quais campanhas estão rodando agora na conta comercial?"

- **Grupo:** `campaigns`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("campaigns")`
- **Métodos do SDK:** `Campaigns.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `status` | `string` | Não | - | Filtra campanhas pelo estado (por exemplo, scheduled, running, paused ou completed). |

#### Retorno

Página de campanhas com contadores e marcador next_cursor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Verifique a conexão da conta em orkesio_inbox_status e tente novamente. |

### `orkesio_update_campaign`

Altera o estado de uma campanha (por exemplo, pausar ou retomar). Exige confirmação.

**Exemplo de pedido:** "Pause a campanha cmp_exemplo_001 na conta comercial."

- **Grupo:** `campaigns`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("campaigns")`
- **Métodos do SDK:** `Campaigns.Update`

#### Exemplo de prévia de confirmação

```text
Update campaign
Account: comercial
Campaign ID: camp_exemplo_001
Status: paused
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `campaign_id` | `string` | Sim | Identificador da campanha a alterar. (ex.: `cmp_exemplo_001`) |
| `status` | `string` | Não | Novo estado desejado para a campanha (por exemplo, paused ou running). |

#### Retorno

Campanha atualizada com o novo estado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o campaign_id em orkesio_list_campaigns antes de atualizar. |

### `orkesio_accept_group_invite`

Aceita um código de convite e coloca a caixa de entrada dentro do grupo WhatsApp. Exige confirmação.

**Exemplo de pedido:** "Entre no grupo usando o código de convite CodigoConviteExemplo na conta comercial."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.AcceptInvite`

#### Exemplo de prévia de confirmação

```text
Join WhatsApp group via invite
Account: comercial
Invite code: INVITEEXEMPLO123
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `invite_code` | `string` | Sim | Código alfanumérico extraído do link de convite do grupo. (ex.: `CodigoConviteExemplo`) |

#### Retorno

Metadados do grupo em que a conta entrou.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | O código de convite pode estar expirado ou redefinido; consulte-o primeiro com orkesio_get_group_info. |

### `orkesio_create_group`

Cria um novo grupo ou comunidade no WhatsApp e adiciona os participantes iniciais (notifica pessoas reais). Exige confirmação.

**Exemplo de pedido:** "Crie o grupo Suporte Projeto com o participante 5511999990001 na conta comercial."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.Create`

#### Exemplo de prévia de confirmação

```text
Create WhatsApp group
Account: comercial
Name: Equipe Comercial
Participants: 0 ()
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `community` | `boolean` | Não | Quando ligado, cria uma Comunidade em vez de grupo comum. |
| `name` | `string` | Sim | Assunto do novo grupo ou comunidade. (ex.: `Suporte Projeto`) |
| `participants` | `array` | Não | Lista de telefones ou JIDs dos participantes iniciais. |

#### Retorno

Grupo criado e lista de participantes que não puderam ser adicionados, se houver.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe o nome do grupo e telefones válidos nos participantes. |

### `orkesio_get_group_info`

Consulta detalhes completos de um grupo existente ou pré-visualiza um grupo a partir do código de convite.

**Exemplo de pedido:** "Mostre os detalhes e participantes do grupo 120363028782550019@g.us."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.Get`, `Groups.GetInvite`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `group_id` | `string` | Não | - | Identificador do grupo ou comunidade no WhatsApp. (ex.: `120363028782550019@g.us`) |
| `invite_code` | `string` | Não | - | Código de convite do grupo quando kind é invite. (ex.: `CodigoConviteExemplo`) |
| `kind` | `string` | Sim | `details` (Busca metadados completos de um grupo existente usando group_id.); `invite` (Pré-visualiza dados de um grupo usando invite_code sem entrar nele.) | Define se a consulta é por ID de grupo ou por código de convite. |

#### Retorno

Metadados do grupo com nome, descrição e participantes.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe group_id para kind=details ou invite_code para kind=invite. |

### `orkesio_leave_group`

Faz a caixa de entrada sair de um grupo do WhatsApp. Para retornar será necessário novo convite. Exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Saia do grupo 120363028782550019@g.us na conta comercial."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.Leave`

#### Exemplo de prévia de confirmação

```text
Leave 1 group
Account: comercial
Group ID: 120363028782550019@g.us
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `group_id` | `string` | Sim | Identificador do grupo ou comunidade no WhatsApp. (ex.: `120363028782550019@g.us`) |

#### Retorno

Confirmação de saída do grupo.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo groups. |

### `orkesio_list_groups`

Lista grupos do WhatsApp da conta com filtro opcional por nome. Nomes e descrições vêm embrulhados em untrusted_content.

**Exemplo de pedido:** "Liste os grupos da conta comercial que tenham Suporte no nome."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `search` | `string` | Não | - | Texto livre usado para filtrar resultados. (ex.: `Maria`) |

#### Retorno

Página de grupos com contagem de participantes e marcador next_cursor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira a conexão da conta em orkesio_inbox_status. |

### `orkesio_update_group`

Atualiza configurações de um grupo, redefine o link de convite (invalidando o anterior) ou vincula/desvincula subgrupos de uma Comunidade. Exige confirmação.

**Exemplo de pedido:** "Redefina o link de convite do grupo 120363028782550019@g.us."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.ResetInviteLink`, `Groups.Update`, `Groups.UpdateSubgroups`

#### Exemplo de prévia de confirmação

```text
Update WhatsApp group
Account: comercial
Action: update
Group ID: 120363028782550019@g.us
Name: Equipe Comercial 2027
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `update` (Altera nome, descrição ou regras de moderação do grupo.); `reset_invite` (Revoga o link de convite atual e gera um novo.); `subgroups` (Vincula ou desvincula subgrupos em uma Comunidade.) | Tipo de alteração aplicada ao grupo. |
| `announce` | `boolean` | Não | - | Quando ligado, restringe envio de mensagens apenas a administradores. |
| `description` | `string` | Não | - | Nova descrição do grupo quando action é update. |
| `group_id` | `string` | Sim | - | Identificador do grupo ou comunidade no WhatsApp. (ex.: `120363028782550019@g.us`) |
| `locked` | `boolean` | Não | - | Quando ligado, restringe edição das informações do grupo apenas a administradores. |
| `name` | `string` | Não | - | Novo assunto do grupo quando action é update. |
| `subgroup_action` | `string` | Não | - | Operação de subgrupos ("add" ou "remove") quando action é subgroups. |
| `subgroup_ids` | `array` | Não | - | Lista de IDs de subgrupos quando action é subgroups. |

#### Retorno

Grupo atualizado, novo link de convite ou resultado por subgrupo.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Para action=update envie exatamente uma alteração por chamada ou confira os parâmetros de subgroups. |

### `orkesio_update_group_participants`

Adiciona, remove, promove a administrador ou rebaixa participantes em um grupo do WhatsApp (afeta pessoas reais). Exige confirmação.

**Exemplo de pedido:** "Adicione 5511999990001 ao grupo 120363028782550019@g.us na conta comercial."

- **Grupo:** `groups`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("groups")`
- **Métodos do SDK:** `Groups.UpdateParticipants`

#### Exemplo de prévia de confirmação

```text
ADD 0 participant(s) in group
Account: comercial
Action: add
Group ID: 120363028782550019@g.us
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `add` (Adiciona os participantes ao grupo.); `remove` (Remove os participantes do grupo.); `promote` (Promove os participantes a administradores do grupo.); `demote` (Remove o papel de administrador dos participantes.) | Operação executada sobre os participantes informados. |
| `group_id` | `string` | Sim | - | Identificador do grupo ou comunidade no WhatsApp. (ex.: `120363028782550019@g.us`) |
| `participants` | `array` | Sim | mín. `1` | Lista de telefones ou JIDs dos participantes afetados. |

#### Retorno

Resultado individual para cada participante processado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_forbidden` | Confirme se a caixa de entrada é administradora do grupo em orkesio_get_group_info. |

### `orkesio_create_webhook`

Cria um webhook na caixa de entrada dentro do grupo isolado integrations. Valida URL HTTPS pública e exige confirmação exibindo o domínio de destino.

**Exemplo de pedido:** "Crie um webhook na conta comercial enviando message.received para https://api.example.com/webhooks/orkesio."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Create`

#### Exemplo de prévia de confirmação

```text
Create webhook
Account: comercial
Destination domain: https://example.com
Destination URL: https://example.com/webhooks/orkesio
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `events` | `array` | Não | Lista de tipos de evento assinados (por exemplo, ["message.received"]). |
| `name` | `string` | Não | Rótulo legível para identificar o webhook. (ex.: `Backend Pedidos`) |
| `url` | `string` | Sim | Endereço HTTPS público que receberá os eventos. (ex.: `https://api.example.com/webhooks/orkesio`) |

#### Retorno

Webhook criado com URL sanitizada (sem expor segredos de assinatura).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Use uma URL HTTPS pública sem endereços locais/privados nem credenciais na URL. |
| `permission_denied` | Ative explicitamente sdkmcp.WithGroups("integrations") e sdkmcp.AllowWrite(). |

### `orkesio_delete_webhook`

Exclui permanentemente um webhook da caixa de entrada. Ação irreversível que interrompe imediatamente as entregas para aquele destino. Exige exclusão e confirmação.

**Exemplo de pedido:** "Exclua o webhook wh_exemplo_001 da conta comercial."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Delete`

#### Exemplo de prévia de confirmação

```text
Delete 1 webhook
Account: comercial
Webhook ID: whk_exemplo_001
Current state: name="CRM Principal" url=https://example.com/... enabled=true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `webhook_id` | `string` | Sim | Identificador do webhook a excluir. (ex.: `wh_exemplo_001`) |

#### Retorno

Confirmação de exclusão do webhook.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o webhook_id em orkesio_list_webhooks. |
| `permission_denied` | Habilite sdkmcp.AllowDelete() e o grupo isolado integrations. |

### `orkesio_get_chatwoot`

Consulta a configuração e o diagnóstico de saúde da integração com o Chatwoot, sem nunca expor o token de acesso.

**Exemplo de pedido:** "A integração com o Chatwoot está funcionando na conta comercial?"

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Chatwoot.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Configuração sanitizada do Chatwoot e estado de conectividade.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira se a conta está ativa e tente novamente. |

### `orkesio_get_proxy_info`

Consulta a configuração atual de proxy da conta (sem credenciais), os países disponíveis ou as cidades disponíveis para proxy residencial.

**Exemplo de pedido:** "Qual região de proxy está ativa agora na conta comercial?"

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Proxy.Get`, `Proxy.ListCities`, `Proxy.ListCountries`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `country` | `string` | Não | - | Código ISO alpha-2 em minúsculas ao listar cidades (por exemplo, br). (ex.: `br`) |
| `kind` | `string` | Não | `config` (Configuração atual de proxy da caixa (sem senha ou credenciais).); `countries` (Lista de países disponíveis para proxy residencial.); `cities` (Lista de cidades disponíveis para o país/estado informado.) | Informação de proxy consultada. |
| `state` | `string` | Não | - | Código opcional do estado ao listar cidades. (ex.: `sp`) |

#### Retorno

Configuração de proxy sanitizada ou catálogo de países/cidades.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe country ao consultar kind=cities. |

### `orkesio_get_webhook_info`

Consulta os detalhes de saúde de um webhook ou lista entregas que falharam, sempre com URLs sanitizadas.

**Exemplo de pedido:** "Mostre as falhas recentes do webhook wh_exemplo_001 na conta comercial."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Get`, `Webhooks.ListFailures`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `kind` | `string` | Sim | `details` (Configuração e métricas de latência e falhas do webhook.); `failures` (Lista paginada das entregas que falharam.) | Tipo de consulta sobre o webhook. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `webhook_id` | `string` | Sim | - | Identificador do webhook consultado. (ex.: `wh_exemplo_001`) |

#### Retorno

Detalhes do webhook ou página de falhas de entrega.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o webhook_id usando orkesio_list_webhooks. |

### `orkesio_list_webhooks`

Lista os webhooks cadastrados na conta com URLs sanitizadas (sem tokens na query nem segredos).

**Exemplo de pedido:** "Liste os webhooks configurados na conta comercial."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Lista de webhooks da caixa com status, eventos e saúde.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira o estado da conta em orkesio_inbox_status. |

### `orkesio_resend_webhook_failures`

Coloca novamente na fila as entregas que falharam em um webhook da caixa. Exige confirmação.

**Exemplo de pedido:** "Reenvie as entregas com falha do webhook wh_exemplo_001 na conta comercial."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.ResendFailures`

#### Exemplo de prévia de confirmação

```text
Resend failed webhook deliveries
Account: comercial
Webhook ID: whk_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `webhook_id` | `string` | Sim | Identificador do webhook cujas falhas serão reenviadas. (ex.: `wh_exemplo_001`) |

#### Retorno

Quantidade de entregas recolocadas na fila.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o webhook_id em orkesio_list_webhooks. |

### `orkesio_update_chatwoot`

Atualiza a integração com o Chatwoot lendo antes a configuração atual para preservar campos omitidos, recusando gravação se o token vier mascarado ou ausente, validando URL HTTPS pública e mostrando antes e depois sem token na confirmação.

**Exemplo de pedido:** "Ative ignore_groups na integração do Chatwoot da conta comercial."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Chatwoot.Update`

#### Exemplo de prévia de confirmação

```text
Update Chatwoot integration (token omitted)
Account: comercial
Before: enabled=true url=https://chatwoot.example.com account_id=1 inbox_id=2 ignore_groups=false sign_messages=false create_new_conversation=false
After: enabled=true url=https://chatwoot.example.com account_id=1 inbox_id=2 ignore_groups=false sign_messages=false create_new_conversation=false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `account_id` | `integer` | Não | Identificador numérico da conta no Chatwoot. (ex.: `1`) |
| `chatwoot_inbox_id` | `integer` | Não | Identificador numérico da caixa no Chatwoot. (ex.: `2`) |
| `create_new_conversation` | `boolean` | Não | Quando ligado, abre nova conversa no Chatwoot quando a anterior estiver resolvida. |
| `enabled` | `boolean` | Não | Liga (true) ou desliga (false) a integração. |
| `ignore_groups` | `boolean` | Não | Quando ligado, deixa de sincronizar grupos com o Chatwoot. |
| `sign_messages` | `boolean` | Não | Quando ligado, inclui o nome do atendente antes das mensagens. |
| `url` | `string` | Não | URL HTTPS pública da instância do Chatwoot. (ex.: `https://chatwoot.example.com`) |

#### Retorno

Configuração atualizada do Chatwoot sem expor o token.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `chatwoot_token_masked` | O token veio mascarado porque a conta não usa token owner; altere no painel da Orkesio ou use o token principal. |
| `chatwoot_token_missing` | Falta o token do Chatwoot numa integração já existente; configure-o diretamente na Orkesio. |

### `orkesio_update_proxy`

Atualiza o roteamento de proxy residencial ou o modo de proxy da conta (pode causar breve reconexão). Exige confirmação.

**Exemplo de pedido:** "Mude a cidade do proxy residencial da conta comercial para São Paulo."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Proxy.Update`

#### Exemplo de prévia de confirmação

```text
Update proxy routing
Account: comercial
Mode: none
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `city` | `string` | Não | Código da cidade retornado por orkesio_get_proxy_info. (ex.: `sao_paulo`) |
| `country` | `string` | Não | Código ISO alpha-2 do país residencial (por exemplo, br). (ex.: `br`) |
| `mode` | `string` | Não | Modo de proxy desejado. |
| `state` | `string` | Não | Código do estado residencial. (ex.: `sp`) |

#### Retorno

Configuração de proxy atualizada sem credenciais.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Consulte os códigos válidos de país e cidade com orkesio_get_proxy_info antes de atualizar. |

### `orkesio_update_webhook`

Atualiza parcialmente nome, URL HTTPS pública ou ativação de um webhook da caixa. Exige confirmação exibindo o domínio de destino.

**Exemplo de pedido:** "Pause o webhook wh_exemplo_001 na conta comercial."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Update`

#### Exemplo de prévia de confirmação

```text
Update webhook
Account: comercial
Webhook ID: whk_exemplo_001
Current state: name="CRM Principal" url=https://example.com/... enabled=true
Destination domain: https://example.com
Destination URL: https://example.com/webhooks/orkesio-v2
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `enabled` | `boolean` | Não | Ativa (true) ou pausa (false) as entregas do webhook. |
| `name` | `string` | Não | Novo rótulo de exibição do webhook. |
| `url` | `string` | Não | Nova URL HTTPS pública de destino. |
| `webhook_id` | `string` | Sim | Identificador do webhook a atualizar. (ex.: `wh_exemplo_001`) |

#### Retorno

Webhook atualizado com URL sanitizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Garanta que url usa HTTPS público sem endereços internos. |

### `orkesio_delete_lead_tag`

Exclui permanentemente uma tag do CRM de leads. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Exclua a tag de CRM tag_exemplo_001 na conta comercial."

- **Grupo:** `leads`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("leads")`
- **Métodos do SDK:** `Leads.DeleteTag`

#### Exemplo de prévia de confirmação

```text
Delete 1 lead tag
Account: comercial
Tag ID: tag_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `tag_id` | `string` | Sim | Identificador da tag do CRM a remover. (ex.: `tag_exemplo_001`) |

#### Retorno

Confirmação de exclusão da tag.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o tag_id usando orkesio_get_lead_info com kind=tags. |

### `orkesio_get_lead_info`

Consulta um lead específico, as definições de campos personalizados (field01 a field20) ou a lista de tags do CRM.

**Exemplo de pedido:** "Mostre as tags e os campos personalizados do CRM na conta comercial."

- **Grupo:** `leads`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("leads")`
- **Métodos do SDK:** `Leads.Get`, `Leads.GetFields`, `Leads.ListTags`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Não | - | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `kind` | `string` | Sim | `lead` (Dados completos de um lead específico (exige chat_id).); `fields` (Nomes amigáveis atribuídos aos slots field01 a field20.); `tags` (Lista de tags e colunas kanban cadastradas no CRM.) | Informação do CRM consultada. |

#### Retorno

Lead, definições de campos ou lista de tags conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe chat_id quando kind for lead. |

### `orkesio_list_leads`

Lista leads do CRM da conta em formato paginado, com nomes, e-mails e campos livres embrulhados em untrusted_content.

**Exemplo de pedido:** "Liste os últimos 20 leads do CRM na conta comercial."

- **Grupo:** `leads`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("leads")`
- **Métodos do SDK:** `Leads.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |

#### Retorno

Página de leads com next_cursor quando houver mais páginas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira se a conta está acessível e tente novamente. |

### `orkesio_save_lead_tag`

Cria ou atualiza uma tag ou coluna kanban no CRM de leads.

**Exemplo de pedido:** "Crie a tag Proposta Enviada no quadro Comercial da conta comercial."

- **Grupo:** `leads`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("leads")`
- **Métodos do SDK:** `Leads.CreateTag`, `Leads.UpdateTag`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `create` (Cria uma nova tag no CRM.); `update` (Atualiza nome ou quadro de uma tag existente (exige tag_id).) | Define se cria uma nova tag ou atualiza uma existente. |
| `board` | `string` | Não | - | Nome do quadro kanban associado. (ex.: `Comercial`) |
| `name` | `string` | Não | - | Nome de exibição da tag. (ex.: `Proposta Enviada`) |
| `tag_id` | `string` | Não | - | Identificador da tag quando action é update. (ex.: `tag_exemplo_001`) |

#### Retorno

Tag criada ou atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe tag_id ao atualizar e name ao criar. |

### `orkesio_update_lead`

Atualiza parcialmente nome, e-mail, estágio ou notas de um lead no CRM preservando os demais campos.

**Exemplo de pedido:** "Atualize o e-mail do lead 5511999990001@s.whatsapp.net para maria@example.com."

- **Grupo:** `leads`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("leads")`
- **Métodos do SDK:** `Leads.Update`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `chat_id` | `string` | Sim | Identificador da conversa no WhatsApp (por exemplo, 5511999990001@s.whatsapp.net ou 120363028782550019@g.us). (ex.: `5511999990001@s.whatsapp.net`) |
| `email` | `string` | Não | Novo e-mail do lead. (ex.: `maria@example.com`) |
| `name` | `string` | Não | Novo nome curto do lead. |
| `notes` | `string` | Não | Anotações internas do CRM sobre o lead. |
| `status` | `string` | Não | Novo estágio do lead no funil do CRM. |

#### Retorno

Lead atualizado no CRM.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Confira o chat_id do lead em orkesio_list_leads. |

### `orkesio_update_lead_fields`

Atualiza os nomes de exibição dos campos personalizados do CRM (slots field01 a field20). Exige confirmação.

**Exemplo de pedido:** "Defina o campo personalizado field01 como Segmento na conta comercial."

- **Grupo:** `leads`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("leads")`
- **Métodos do SDK:** `Leads.UpdateFields`

#### Exemplo de prévia de confirmação

```text
Update inbox custom lead field definitions
Account: comercial
Fields: origem="site"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `fields` | `object` | Sim | Objeto JSON mapeando slots (field01 a field20) para seus rótulos de exibição. |

#### Retorno

Lista atualizada de definições de campos personalizados.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Envie um objeto fields com chaves válidas de field01 até field20. |

### `orkesio_create_newsletter`

Cria um novo Canal público do WhatsApp gerenciado pela conta. Exige confirmação.

**Exemplo de pedido:** "Crie o Canal Novidades da Empresa na conta comercial."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.Create`

#### Exemplo de prévia de confirmação

```text
Create public WhatsApp Channel
Account: comercial
Name: Novidades da Empresa
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `description` | `string` | Não | Descrição opcional exibida no perfil do Canal. |
| `name` | `string` | Sim | Nome público do novo Canal. (ex.: `Novidades da Empresa`) |

#### Retorno

Canal recém-criado com identificador e link de convite.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe o nome público do Canal. |

### `orkesio_delete_newsletter_item`

Exclui permanentemente um Canal próprio ou uma publicação de Canal para todos os seguidores. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Exclua a publicação msg_post_001 do Canal 120363198765432109@newsletter."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.Delete`, `Newsletters.DeletePost`

#### Exemplo de prévia de confirmação

```text
Delete 1 post
Account: comercial
Kind: post
Newsletter ID: 120363198765432109@newsletter
Message ID: post_exemplo_001
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `kind` | `string` | Sim | `newsletter` (Exclui permanentemente o Canal inteiro.); `post` (Exclui permanentemente uma publicação específica (exige message_id).) | Define se exclui o Canal inteiro ou apenas uma publicação. |
| `message_id` | `string` | Não | - | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `newsletter_id` | `string` | Sim | - | Identificador do Canal do WhatsApp. (ex.: `120363198765432109@newsletter`) |

#### Retorno

Confirmação de exclusão do Canal ou da publicação.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe message_id quando kind for post. |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo newsletters. |

### `orkesio_get_newsletter_info`

Consulta detalhes de um Canal do WhatsApp, informações de um convite público ou a lista paginada de publicações.

**Exemplo de pedido:** "Liste as últimas publicações do Canal 120363198765432109@newsletter."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.Get`, `Newsletters.GetInvite`, `Newsletters.ListPosts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `invite_code` | `string` | Não | - | Chave pública do link de convite quando kind é invite. (ex.: `ChaveConviteExemplo`) |
| `kind` | `string` | Sim | `details` (Metadados e contagem de seguidores do Canal (exige newsletter_id).); `invite` (Prévia de um Canal a partir do link de convite (exige invite_code).); `posts` (Página de publicações com visualizações e reações (exige newsletter_id).) | Tipo de consulta sobre o Canal. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `newsletter_id` | `string` | Não | - | Identificador do Canal do WhatsApp. (ex.: `120363198765432109@newsletter`) |

#### Retorno

Detalhes do Canal ou página de publicações conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe newsletter_id para details/posts ou invite_code para invite. |

### `orkesio_list_newsletters`

Lista Canais seguidos ou administrados pela conta ou pesquisa Canais públicos no diretório do WhatsApp.

**Exemplo de pedido:** "Liste todos os Canais do WhatsApp seguidos pela conta comercial."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.List`, `Newsletters.Search`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |
| `mode` | `string` | Não | `list` (Lista Canais seguidos ou administrados pela caixa de entrada.); `search` (Pesquisa Canais públicos por palavra-chave (exige search).) | Define se lista os Canais da conta ou busca no diretório público. |
| `search` | `string` | Não | - | Texto livre usado para filtrar resultados. (ex.: `Maria`) |

#### Retorno

Lista ou página de Canais encontrados.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe o termo search quando mode for search. |

### `orkesio_newsletter_membership`

Gerencia inscrição ou administração de um Canal do WhatsApp (seguir, deixar de seguir, convidar, aceitar, remover admin, cancelar convite ou transferir propriedade). Transferir propriedade entrega o controle principal a outro usuário. Exige confirmação.

**Exemplo de pedido:** "Convide 5511999990001 para administrar o Canal 120363198765432109@newsletter."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.AcceptAdmin`, `Newsletters.Follow`, `Newsletters.InviteAdmin`, `Newsletters.RemoveAdmin`, `Newsletters.RevokeAdminInvite`, `Newsletters.TransferOwner`, `Newsletters.Unfollow`

#### Exemplo de prévia de confirmação

```text
Modify WhatsApp Channel membership/roles
Account: comercial
Action: follow
Newsletter ID: 120363198765432109@newsletter
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `follow` (Passa a seguir o Canal.); `unfollow` (Deixa de seguir o Canal.); `invite_admin` (Convida user_id para administrar o Canal.); `accept_admin` (Aceita um convite pendente de administração.); `remove_admin` (Remove user_id da lista de administradores.); `revoke_admin_invite` (Cancela um convite de administração pendente para user_id.); `transfer_owner` (Transfere a propriedade principal do Canal para user_id.) | Ação de participação ou administração no Canal. |
| `newsletter_id` | `string` | Sim | - | Identificador do Canal do WhatsApp. (ex.: `120363198765432109@newsletter`) |
| `stay_admin` | `boolean` | Não | - | Quando ligado em transfer_owner, mantém a conta atual como administradora. |
| `user_id` | `string` | Não | - | Telefone ou JID do usuário alvo nas ações de administração. (ex.: `5511999990001`) |

#### Retorno

Confirmação da ação de participação ou administração.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe user_id para invite_admin, remove_admin, revoke_admin_invite e transfer_owner. |

### `orkesio_newsletter_post_action`

Edita uma publicação do Canal (visível a todos os seguidores), reage com emoji, marca como vista ou assina atualizações ao vivo. Exige confirmação.

**Exemplo de pedido:** "Edite o texto da publicação msg_post_001 no Canal 120363198765432109@newsletter."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.EditPost`, `Newsletters.MarkPostsViewed`, `Newsletters.ReactToPost`, `Newsletters.SubscribeLiveUpdates`

#### Exemplo de prévia de confirmação

```text
WhatsApp Channel post action
Account: comercial
Action: edit_post
Newsletter ID: 120363198765432109@newsletter
Message ID: post_exemplo_001
--- BEGIN MESSAGE (1 lines, 31 chars) ---
> Texto atualizado do comunicado.
--- END MESSAGE ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `action` | `string` | Sim | `edit_post` (Altera texto ou legenda de uma publicação existente.); `react_post` (Adiciona ou remove reação com emoji em uma publicação.); `mark_viewed` (Marca publicações como visualizadas por server_ids.); `subscribe_live` (Assina atualizações ao vivo de visualizações e reações do Canal.) | Operação executada sobre publicações do Canal. |
| `caption` | `string` | Não | - | Nova legenda de mídia quando action é edit_post. |
| `emoji` | `string` | Não | - | Emoji da reação quando action é react_post (vazio remove). |
| `message_id` | `string` | Não | - | Identificador único da mensagem dentro da caixa de entrada. (ex.: `msg_exemplo_001`) |
| `newsletter_id` | `string` | Sim | - | Identificador do Canal do WhatsApp. (ex.: `120363198765432109@newsletter`) |
| `server_ids` | `array` | Não | - | Lista de server_ids numéricos quando action é mark_viewed. |
| `text` | `string` | Não | - | Novo texto da publicação quando action é edit_post. |

#### Retorno

Publicação atualizada, tempo de assinatura ao vivo ou confirmação.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe os parâmetros exigidos pela ação escolhida (message_id, server_ids ou emoji). |

### `orkesio_update_newsletter`

Atualiza parcialmente nome, descrição, política de reações ou silenciamento de um Canal do WhatsApp. Exige confirmação.

**Exemplo de pedido:** "Atualize a descrição do Canal 120363198765432109@newsletter."

- **Grupo:** `newsletters`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("newsletters")`
- **Métodos do SDK:** `Newsletters.Update`

#### Exemplo de prévia de confirmação

```text
Update WhatsApp Channel
Account: comercial
Newsletter ID: 120363198765432109@newsletter
Name: Novidades 2027
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `description` | `string` | Não | Nova descrição do Canal. |
| `muted` | `boolean` | Não | Silencia (true) ou reativa (false) notificações do Canal. |
| `name` | `string` | Não | Novo nome público do Canal. |
| `newsletter_id` | `string` | Sim | Identificador do Canal do WhatsApp. (ex.: `120363198765432109@newsletter`) |
| `reaction_mode` | `string` | Não | Política de emojis aceitos nas reações do Canal. |

#### Retorno

Metadados atualizados do Canal.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Envie exatamente um campo alterável por chamada. |

### `orkesio_update_profile`

Atualiza o nome público de exibição ou o texto de recado do perfil WhatsApp da conta. Fica visível para os contatos. Exige confirmação.

**Exemplo de pedido:** "Mude o recado do perfil da conta comercial para Atendimento de segunda a sexta."

- **Grupo:** `profile`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("profile")`
- **Métodos do SDK:** `Profile.Update`

#### Exemplo de prévia de confirmação

```text
Update public WhatsApp profile
Account: comercial
Name: Atendimento Exemplo
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `about` | `string` | Não | Novo texto de recado exibido no perfil. |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `name` | `string` | Não | Novo nome público do perfil WhatsApp. |

#### Retorno

Resumo atualizado do perfil da caixa de entrada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe name ou about preenchido para atualizar. |

### `orkesio_clear_queue`

Cancela todas as mensagens pendentes que ainda aguardam na fila de envio da conta. Ação irreversível que exige permissão de exclusão e confirmação.

**Exemplo de pedido:** "Limpe todas as mensagens pendentes na fila de envio da conta comercial."

- **Grupo:** `queue`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("queue")`
- **Métodos do SDK:** `Queue.Clear`

#### Exemplo de prévia de confirmação

```text
Clear outgoing send queue
Account: comercial
Pending messages: 0
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |

#### Retorno

Quantidade de mensagens pendentes que foram canceladas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `permission_denied` | Habilite exclusão com sdkmcp.AllowDelete() e o grupo queue. |

### `orkesio_get_queue_info`

Consulta o estado atual da fila de envio (pendentes, em processamento e prontidão) ou os intervalos configurados entre envios.

**Exemplo de pedido:** "Quantas mensagens estão paradas na fila da conta comercial?"

- **Grupo:** `queue`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("queue")`
- **Métodos do SDK:** `Queue.Get`, `Queue.Settings`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `kind` | `string` | Sim | `queue` (Estado atual da fila com contagem de pendentes e aquecimento da sessão.); `settings` (Intervalo mínimo e máximo de espera entre mensagens consecutivas.) | Informação da fila consultada. |

#### Retorno

Estado da fila ou configurações de intervalo conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Informe kind como queue ou settings. |

### `orkesio_update_queue_settings`

Atualiza o intervalo mínimo e máximo em segundos entre envios consecutivos na fila. Exige confirmação.

**Exemplo de pedido:** "Configure a fila da conta comercial para aguardar entre 2 e 5 segundos por mensagem."

- **Grupo:** `queue`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("queue")`
- **Métodos do SDK:** `Queue.UpdateSettings`

#### Exemplo de prévia de confirmação

```text
Update send queue delay settings
Account: comercial
Delay min seconds: 2
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `delay_max_seconds` | `integer` | Não | mín. `0` | Espera máxima em segundos entre mensagens consecutivas. (ex.: `5`) |
| `delay_min_seconds` | `integer` | Não | mín. `0` | Espera mínima em segundos entre mensagens consecutivas. (ex.: `2`) |

#### Retorno

Configuração de intervalos atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_argument` | Garanta que delay_min_seconds não seja maior que delay_max_seconds. |

### `orkesio_list_status_posts`

Lista publicações recentes do Status do WhatsApp da conta em formato paginado.

**Exemplo de pedido:** "Liste os últimos Status publicados na conta comercial."

- **Grupo:** `status_posts`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("status_posts")`
- **Métodos do SDK:** `StatusPosts.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `cursor` | `string` | Não | - | Marcador de paginação devolvido em next_cursor na chamada anterior para buscar a próxima página. (ex.: `cur_exemplo_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página. (ex.: `20`) |

#### Retorno

Página de publicações de Status com next_cursor.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_error` | Confira a conexão da conta em orkesio_inbox_status. |

### `orkesio_post_status`

Publica um novo Status no WhatsApp visível para contatos reais. Exige confirmação e nunca repete sozinha; em erro de rede ou 5xx devolve uncertain_outcome para você conferir antes de publicar novamente.

**Exemplo de pedido:** "Publique no Status da conta comercial o texto: Novidades no catálogo de hoje!"

- **Grupo:** `status_posts`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("status_posts")`
- **Métodos do SDK:** `StatusPosts.Post`

#### Exemplo de prévia de confirmação

```text
Publish WhatsApp Status
Account: comercial
Type: text
--- BEGIN MESSAGE (1 lines, 37 chars) ---
> Atendimento especial hoje até as 18h.
--- END MESSAGE ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome (apelido) dado à conta WhatsApp cadastrada no servidor MCP. Opcional quando o usuário autenticado tem apenas uma conta; obrigatório quando há mais de uma. (ex.: `comercial`) |
| `media_url` | `string` | Não | - | URL HTTPS pública da mídia quando type é image, video ou audio. |
| `text` | `string` | Não | - | Texto do Status ou legenda da mídia. |
| `type` | `string` | Sim | `text` (Publica um Status somente texto.); `image` (Publica uma imagem no Status (exige media_url).); `video` (Publica um vídeo no Status (exige media_url).); `audio` (Publica um áudio no Status (exige media_url).) | Tipo de conteúdo da publicação no Status. |

#### Retorno

Publicação de Status criada e resumo da audiência.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou 5xx após enviar. Confira orkesio_list_status_posts antes de publicar de novo. |
| `invalid_argument` | Informe text para type=text ou media_url HTTPS público para mídia. |

