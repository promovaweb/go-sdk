# Ferramentas MCP do Composio

Referência completa das ferramentas MCP para gerenciar contas conectadas, serviços, ferramentas, registros de execução e gatilhos no Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista as contas Composio cadastradas para o usuário autenticado (somente apelido e rótulo, sem chaves de API). |
| `connections` | Não | Sim | leitura habilitada por padrão; escrita com `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("connections")` | Consulta contas conectadas e saúde de reconexão do usuário autenticado, gera links de conexão sob confirmação e renomeia apelidos. |
| `logs` | Não | Sim | habilitado por padrão | Consulta registros de execução de ferramentas com janela de período e limite de itens, redigindo segredos e links de conexão. |
| `toolkits` | Não | Sim | list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")` | Consulta serviços (toolkits), categorias, changelogs, escopos OAuth, cobertura e recomendações de permissões. |
| `tools` | Não | Sim | list_tools e get_tool habilitados por padrão; demais com `sdkmcp.WithGroups("tools")` | Pesquisa ferramentas do catálogo do Composio, inspeciona parâmetros de entrada e lista slugs disponíveis. |
| `triggers` | Não | Sim | list_active_triggers e list_trigger_types habilitados por padrão; demais com `sdkmcp.WithGroups("triggers")` | Lista gatilhos ativos e tipos de gatilho do usuário autenticado, além de criar, atualizar ou pausar gatilhos mediante confirmação. |
| `auth_configs` | Não | Não | `sdkmcp.WithGroups("auth_configs")` | Consulta configurações de autenticação do projeto sem nunca devolver segredos de cliente, credenciais ou dados de proxy. |
| `disconnect` | Sim | Não | `composiomcp.WithDisconnect()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("disconnect")` | Grupo isolado para revogar tokens, excluir contas conectadas e apagar instâncias de gatilho, sempre exibindo serviço e conta na confirmação. |
| `tool_execute` | Sim | Não | `composiomcp.WithAllowedTools("...")` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("tool_execute")` | Grupo isolado para executar ferramentas autorizadas na lista explícita WithAllowedTools, sempre com confirmação exibindo serviço, ferramenta, conta e argumentos. |

## Sumário

### `accounts` (perfil padrão)

- [`composio_list_accounts`](#composio_list_accounts): Lista as contas Composio configuradas para o usuário autenticado neste servidor MCP, exibindo apenas apelido e rótulo.

### `connections` (perfil padrão)

- [`composio_connections_health`](#composio_connections_health): Percorre as contas conectadas do usuário autenticado e separa quais estão ativas, pendentes ou precisando ser reconectadas, indicando complete=true apenas quando todas as páginas foram lidas sem omissões.
- [`composio_get_connected_account`](#composio_get_connected_account): Inspeciona os metadados seguros de uma conta conectada do usuário autenticado (serviço, status, escopos solicitados e datas), sem nunca devolver tokens ou credenciais.
- [`composio_list_connected_accounts`](#composio_list_connected_accounts): Lista as contas conectadas do usuário autenticado, filtráveis por serviço e status, sem devolver tokens ou credenciais.
- [`composio_create_connect_link`](#composio_create_connect_link): Gera um link hospedado no Composio para o usuário autenticado conectar uma nova conta no serviço da configuração informada, sem nunca expor link_token.
- [`composio_update_connected_account`](#composio_update_connected_account): Altera o apelido legível de uma conta conectada do usuário autenticado mediante confirmação humana, sem alterar credenciais.

### `logs` (perfil padrão)

- [`composio_get_execution_log`](#composio_get_execution_log): Inspeciona um registro de execução pelo ID após comprovar a posse do usuário autenticado, redigindo tokens, chaves e links de conexão.
- [`composio_list_execution_logs`](#composio_list_execution_logs): Consulta registros de execução de ferramentas do usuário autenticado dentro de um período limitado (padrão últimos 7 dias em America/Sao_Paulo, máximo 31 dias) e até 50 itens por página.

### `toolkits` (perfil padrão)

- [`composio_get_toolkit`](#composio_get_toolkit): Obtém detalhes de um serviço (toolkit) no Composio, incluindo esquemas de autenticação suportados e links de documentação sem credenciais.
- [`composio_list_toolkits`](#composio_list_toolkits): Lista os serviços (toolkits) disponíveis no Composio com filtro opcional por texto ou categoria.
- [`composio_check_scope_coverage`](#composio_check_scope_coverage): Verifica quais ferramentas de um serviço funcionam integralmente ou com restrições dado um conjunto de escopos OAuth.
- [`composio_get_scope_grant_context`](#composio_get_scope_grant_context): Consulta as dimensões de contexto aceitas por um serviço ao calcular recomendações de escopos OAuth.
- [`composio_get_toolkit_changelog`](#composio_get_toolkit_changelog): Consulta o histórico recente de versões dos serviços (toolkits) no Composio.
- [`composio_list_toolkit_categories`](#composio_list_toolkit_categories): Lista as categorias usadas pelo Composio para agrupar serviços (toolkits).
- [`composio_list_toolkit_scopes`](#composio_list_toolkit_scopes): Lista os escopos OAuth documentados para um serviço (toolkit) no Composio.
- [`composio_list_toolkits_multi`](#composio_list_toolkits_multi): Busca metadados de uma lista específica de serviços (toolkits) em uma única chamada.
- [`composio_recommend_scopes`](#composio_recommend_scopes): Calcula o conjunto mínimo recomendado de escopos OAuth para usar determinadas ferramentas de um serviço.

### `tools` (perfil padrão)

- [`composio_get_tool`](#composio_get_tool): Inspeciona uma ferramenta do Composio pelo slug, mostrando descrição, parâmetros de entrada, escopos exigidos e versões disponíveis.
- [`composio_list_tools`](#composio_list_tools): Pesquisa e lista ferramentas do Composio por serviço, palavra-chave, consulta semântica ou tags.
- [`composio_list_tool_slugs`](#composio_list_tool_slugs): Lista os slugs das ferramentas cadastradas no Composio com filtro opcional por prefixo e limite de itens.

### `triggers` (perfil padrão)

- [`composio_list_active_triggers`](#composio_list_active_triggers): Lista as instâncias de gatilho do usuário autenticado sem expor estado interno nem segredos, descartando itens sem dono verificado.
- [`composio_list_trigger_types`](#composio_list_trigger_types): Lista os tipos de gatilho disponíveis no Composio, filtráveis por serviço.
- [`composio_get_trigger_type`](#composio_get_trigger_type): Consulta o schema de configuração, o formato do payload e as instruções de montagem de um tipo de gatilho no Composio.
- [`composio_list_trigger_type_slugs`](#composio_list_trigger_type_slugs): Lista os slugs dos tipos de gatilho disponíveis no Composio com filtro opcional por prefixo e limite.
- [`composio_update_trigger`](#composio_update_trigger): Ativa ou pausa uma instância de gatilho do usuário autenticado mediante confirmação (e opcionalmente altera egress_url somente quando WithEgressHosts está configurado no servidor).
- [`composio_upsert_trigger`](#composio_upsert_trigger): Cria ou atualiza uma instância de gatilho para uma conta conectada do usuário autenticado mediante confirmação humana.

### `auth_configs`

- [`composio_get_auth_config`](#composio_get_auth_config): Consulta os metadados de uma configuração de autenticação pelo identificador, ocultando integralmente credenciais, segredos compartilhados e configurações de proxy.
- [`composio_list_auth_configs`](#composio_list_auth_configs): Lista as configurações de autenticação cadastradas no projeto Composio sem nunca expor credenciais ou segredos.

### `disconnect` (isolado)

- [`composio_delete_connected_account`](#composio_delete_connected_account): Exclui permanentemente uma conta conectada do usuário autenticado, exibindo serviço, conta e status atual na confirmação.
- [`composio_delete_trigger`](#composio_delete_trigger): Exclui permanentemente uma instância de gatilho do usuário autenticado, mostrando o nome do serviço, do gatilho e da conta conectada na confirmação.
- [`composio_revoke_connected_account`](#composio_revoke_connected_account): Revoga os tokens OAuth e desconecta uma conta conectada do usuário autenticado, mostrando serviço e conta na confirmação.

### `tool_execute` (isolado)

- [`composio_execute_tool`](#composio_execute_tool): Executa uma ferramenta da lista explícita WithAllowedTools sobre uma conta conectada ativa do mesmo serviço pertencente ao usuário autenticado, exigindo confirmação com serviço, ferramenta, conta e argumentos.

## Ferramentas

### `composio_list_accounts`

Lista as contas Composio configuradas para o usuário autenticado neste servidor MCP, exibindo apenas apelido e rótulo.

**Exemplo de pedido:** "quais contas Composio estão configuradas para mim?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de apelidos e rótulos das contas do usuário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Contas disponíveis para uso no parâmetro account. |
| `count` | `integer` | Total de contas configuradas para o usuário. |

### `composio_connections_health`

Percorre as contas conectadas do usuário autenticado e separa quais estão ativas, pendentes ou precisando ser reconectadas, indicando complete=true apenas quando todas as páginas foram lidas sem omissões.

**Exemplo de pedido:** "quais das minhas contas conectadas no Composio expiraram ou precisam ser refeitas?"

- **Grupo:** `connections`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `ConnectedAccounts.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `toolkit_slugs` | `array` | Não | Lista de slugs de serviços (toolkits) para restringir a consulta. (ex.: `["gmail","slack"]`) |

#### Retorno

Resumo da saúde das contas conectadas do usuário, com listas de contas que exigem reconexão ou conclusão.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `active_count` | `integer` | Quantidade de contas conectadas ativas. |
| `needs_reauth_accounts` | `array` | Contas expiradas, com falha, inativas ou desabilitadas que precisam ser reconectadas. |
| `pending_accounts` | `array` | Contas iniciadas que ainda aguardam conclusão da autorização. |
| `complete` | `boolean` | Verdadeiro somente quando todas as páginas foram lidas e nenhum item sem dono verificado foi descartado. |

### `composio_get_connected_account`

Inspeciona os metadados seguros de uma conta conectada do usuário autenticado (serviço, status, escopos solicitados e datas), sem nunca devolver tokens ou credenciais.

**Exemplo de pedido:** "mostre o estado e os escopos da minha conta conectada ca_alice_gmail"

- **Grupo:** `connections`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `ConnectedAccounts.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `connected_account_id` | `string` | Sim | Identificador (nanoid) da conta conectada pertencente ao usuário autenticado. (ex.: `ca_alice_gmail`) |

#### Retorno

Metadados sem segredos da conta conectada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `id` | `string` | Identificador da conta conectada. |
| `toolkit_slug` | `string` | Serviço conectado. |
| `status` | `string` | Status atual no Composio. |
| `health` | `string` | Classificação operacional (active, pending ou needs_reauth). |

### `composio_list_connected_accounts`

Lista as contas conectadas do usuário autenticado, filtráveis por serviço e status, sem devolver tokens ou credenciais.

**Exemplo de pedido:** "liste minhas contas conectadas no Composio e o estado de cada uma"

- **Grupo:** `connections`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `ConnectedAccounts.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `statuses` | `array` | Não | - | Lista opcional de status para filtrar contas conectadas (ACTIVE, INITIATED, INITIALIZING, INACTIVE, EXPIRED ou FAILED). (ex.: `["ACTIVE","EXPIRED"]`) |
| `toolkit_slugs` | `array` | Não | - | Lista de slugs de serviços (toolkits) para restringir a consulta. (ex.: `["gmail","slack"]`) |

#### Retorno

Contas conectadas verificadas do usuário, contagens por saúde e indicador complete.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Resumo seguro de cada conta conectada. |
| `active_count` | `integer` | Total de contas ativas nesta página. |
| `needs_reauth_count` | `integer` | Total de contas que exigem reconexão nesta página. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página nem itens sem dono verificado. |

### `composio_create_connect_link`

Gera um link hospedado no Composio para o usuário autenticado conectar uma nova conta no serviço da configuração informada, sem nunca expor link_token.

**Exemplo de pedido:** "gere um link para eu conectar meu Gmail usando a configuração ac_gmail"

- **Grupo:** `connections`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** leitura habilitada por padrão; escrita com `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("connections")`
- **Métodos do SDK:** `ConnectedAccounts.Link`

#### Exemplo de prévia de confirmação

```text
Create Composio connect link for account "principal":
- Auth config: ac_gmail ("Gmail OAuth")
- Service (toolkit): "gmail"
- New connection alias: "Gmail Vendas"
- Callback URL: https://app.promovaweb.com/callback
- Recipient: link will be returned only to the requesting user ("local").
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `alias` | `string` | Não | Apelido opcional para identificar a nova conta conectada. (ex.: `Gmail Vendas`) |
| `auth_config_id` | `string` | Sim | Identificador (nanoid) da configuração de autenticação no projeto Composio. (ex.: `ac_gmail`) |
| `callback_url` | `string` | Não | Endereço HTTPS público opcional para redirecionar o usuário após concluir a conexão. (ex.: `https://app.promovaweb.com/callback`) |

#### Retorno

Identificador da conta criada, URL de conexão exclusiva para quem pediu e validade do link.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `connected_account_id` | `string` | Identificador da nova conta conectada. |
| `redirect_url` | `string` | Link de conexão destinado exclusivamente ao solicitante. |
| `expires_at` | `string` | Data e hora de expiração do link. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede, prazo ou HTTP 5xx após o envio; confira em composio_list_connected_accounts antes de gerar outro link. |

### `composio_update_connected_account`

Altera o apelido legível de uma conta conectada do usuário autenticado mediante confirmação humana, sem alterar credenciais.

**Exemplo de pedido:** "renomeie a conta conectada ca_alice_gmail para Gmail Financeiro"

- **Grupo:** `connections`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** leitura habilitada por padrão; escrita com `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("connections")`
- **Métodos do SDK:** `ConnectedAccounts.Update`

#### Exemplo de prévia de confirmação

```text
Update connected account in "principal":
- Connected account ID: ca_alice_gmail
- Service (toolkit): "gmail"
- Current status: "ACTIVE"
- Changes: Alias: Gmail Comercial -> Gmail Financeiro
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `alias` | `string` | Sim | Novo apelido legível para identificar a conta conectada. (ex.: `Gmail Financeiro`) |
| `connected_account_id` | `string` | Sim | Identificador (nanoid) da conta conectada pertencente ao usuário autenticado. (ex.: `ca_alice_gmail`) |

#### Retorno

Confirmação da atualização do apelido.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `connected_account_id` | `string` | Identificador da conta atualizada. |
| `success` | `boolean` | Indica se a alteração foi salva. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após o envio; confira em composio_get_connected_account. |

### `composio_get_execution_log`

Inspeciona um registro de execução pelo ID após comprovar a posse do usuário autenticado, redigindo tokens, chaves e links de conexão.

**Exemplo de pedido:** "abra os detalhes do registro de execução log_1"

- **Grupo:** `logs`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Logs.GetExecution`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `log_id` | `string` | Sim | Identificador do registro devolvido por composio_list_execution_logs. (ex.: `log_1`) |

#### Retorno

Detalhes do registro com dados redigidos e mensagens marcadas como conteúdo não confiável.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `id` | `string` | Identificador do registro. |
| `status` | `string` | Resultado da execução. |
| `data` | `object` | Dados da execução com segredos e URLs sensíveis redigidos. |

### `composio_list_execution_logs`

Consulta registros de execução de ferramentas do usuário autenticado dentro de um período limitado (padrão últimos 7 dias em America/Sao_Paulo, máximo 31 dias) e até 50 itens por página.

**Exemplo de pedido:** "mostre o que foi executado e o que falhou nos últimos 7 dias no Composio"

- **Grupo:** `logs`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Logs.QueryExecutions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `end_date` | `string` | Não | - | Data final no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-15`) |
| `limit` | `integer` | Não | mín. `1`; máx. `50` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `start_date` | `string` | Não | - | Data inicial no formato AAAA-MM-DD (fuso America/Sao_Paulo; janela máxima de 31 dias). (ex.: `2027-01-09`) |
| `status` | `string` | Não | `success` (Execuções concluídas com sucesso); `error` (Execuções encerradas com erro); `failed` (Execuções marcadas como falha) | Filtro opcional pelo resultado da execução. (ex.: `failed`) |
| `tool_slug` | `string` | Não | - | Slug da ferramenta no Composio (por exemplo, GMAIL_FETCH_EMAILS). (ex.: `GMAIL_FETCH_EMAILS`) |
| `toolkit_slug` | `string` | Não | - | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |

#### Retorno

Registros de execução do período com contagens de sucesso e falha e indicador complete.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `period` | `object` | Datas efetivas e fuso horário usados na consulta. |
| `items` | `array` | Registros de execução com mensagens marcadas como não confiáveis. |
| `succeeded_count` | `integer` | Quantidade de execuções bem-sucedidas na página. |
| `failed_count` | `integer` | Quantidade de falhas na página. |
| `complete` | `boolean` | Verdadeiro somente quando todos os registros do período couberam na resposta. |
| `owner_verified` | `boolean` | Verdadeiro quando todos os itens retornados trouxeram dono explícito correspondente ao usuário; falso quando algum item veio sem dono e dependeu apenas do filtro enviado à API. |

### `composio_get_toolkit`

Obtém detalhes de um serviço (toolkit) no Composio, incluindo esquemas de autenticação suportados e links de documentação sem credenciais.

**Exemplo de pedido:** "mostre os detalhes do serviço gmail no Composio"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Toolkits.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `slug` | `string` | Sim | Identificador único (slug) do serviço ou tipo de gatilho no Composio. (ex.: `gmail`) |
| `version` | `string` | Não | Versão específica do serviço ou ferramenta a consultar ou fixar na chamada. (ex.: `20261216_01`) |

#### Retorno

Metadados do serviço com nome e descrição marcados como conteúdo não confiável.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `slug` | `string` | Slug do serviço. |
| `enabled` | `boolean` | Indica se o serviço está habilitado. |
| `composio_managed_auth_schemes` | `array` | Esquemas de autenticação gerenciados pelo Composio. |

### `composio_list_toolkits`

Lista os serviços (toolkits) disponíveis no Composio com filtro opcional por texto ou categoria.

**Exemplo de pedido:** "quais serviços de e-mail existem no Composio?"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Toolkits.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `category` | `string` | Não | - | Slug opcional de categoria para filtrar serviços. (ex.: `email`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `search` | `string` | Não | - | Texto de busca livre para filtrar itens pelo nome ou identificador. (ex.: `gmail`) |

#### Retorno

Serviços encontrados com descrições marcadas como não confiáveis.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Lista de serviços com slug, esquemas de autenticação e tipo. |
| `complete` | `boolean` | Verdadeiro quando não há próxima página. |

### `composio_check_scope_coverage`

Verifica quais ferramentas de um serviço funcionam integralmente ou com restrições dado um conjunto de escopos OAuth.

**Exemplo de pedido:** "quais ferramentas do Gmail funcionam apenas com o escopo gmail.readonly?"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.ScopeCoverage`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `auth_scheme` | `string` | Não | Esquema de autenticação do serviço (por exemplo, OAUTH2 ou API_KEY). (ex.: `OAUTH2`) |
| `scopes` | `array` | Sim | Lista de nomes exatos de escopos OAuth a avaliar. (ex.: `["gmail.readonly"]`) |
| `toolkit_slug` | `string` | Sim | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |
| `toolkit_version` | `string` | Não | Versão específica do serviço (toolkit) a consultar. (ex.: `20261216_01`) |

#### Retorno

Listas de ferramentas totalmente cobertas e parcialmente cobertas pelos escopos informados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `covered_tools` | `array` | Slugs das ferramentas que funcionam para todas as entradas com os escopos informados. |
| `partially_covered_tools` | `array` | Ferramentas cobertas apenas para parte das entradas, com suas limitações. |

### `composio_get_scope_grant_context`

Consulta as dimensões de contexto aceitas por um serviço ao calcular recomendações de escopos OAuth.

**Exemplo de pedido:** "quais opções de contexto de escopo o toolkit gmail aceita?"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.ScopeGrantContext`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `auth_scheme` | `string` | Não | Esquema de autenticação do serviço (por exemplo, OAUTH2 ou API_KEY). (ex.: `OAUTH2`) |
| `toolkit_slug` | `string` | Sim | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |
| `toolkit_version` | `string` | Não | Versão específica do serviço (toolkit) a consultar. (ex.: `20261216_01`) |

#### Retorno

Contexto padrão e dimensões aceitas pelo serviço.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `default_grant_context` | `object` | Contexto padrão aplicado quando nenhuma opção é sobrescrita. |
| `grant_context_dimensions` | `array` | Dimensões configuráveis para refinar a recomendação de escopos. |

### `composio_get_toolkit_changelog`

Consulta o histórico recente de versões dos serviços (toolkits) no Composio.

**Exemplo de pedido:** "mostre as atualizações recentes dos serviços no Composio"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.Changelog`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |

#### Retorno

Lista de serviços com a quantidade de versões no changelog.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Serviços com histórico de versões. |

### `composio_list_toolkit_categories`

Lista as categorias usadas pelo Composio para agrupar serviços (toolkits).

**Exemplo de pedido:** "quais categorias de serviços existem no Composio?"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.Categories`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |

#### Retorno

Categorias disponíveis no catálogo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Identificadores e nomes das categorias. |

### `composio_list_toolkit_scopes`

Lista os escopos OAuth documentados para um serviço (toolkit) no Composio.

**Exemplo de pedido:** "quais escopos OAuth o serviço gmail oferece no Composio?"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.ListScopes`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `auth_scheme` | `string` | Não | Esquema de autenticação do serviço (por exemplo, OAUTH2 ou API_KEY). (ex.: `OAUTH2`) |
| `toolkit_slug` | `string` | Sim | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |
| `toolkit_version` | `string` | Não | Versão específica do serviço (toolkit) a consultar. (ex.: `20261216_01`) |

#### Retorno

Lista de escopos disponíveis para o serviço e versão consultada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `scopes` | `array` | Escopos documentados no catálogo do serviço. |
| `toolkit_version` | `string` | Versão concreta do serviço consultada. |

### `composio_list_toolkits_multi`

Busca metadados de uma lista específica de serviços (toolkits) em uma única chamada.

**Exemplo de pedido:** "busque os detalhes dos toolkits gmail e slack de uma vez"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.ListMulti`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `toolkits` | `array` | Sim | - | Lista de slugs de serviços a consultar. (ex.: `["gmail","slack"]`) |

#### Retorno

Metadados dos serviços solicitados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Serviços devolvidos pela API. |

### `composio_recommend_scopes`

Calcula o conjunto mínimo recomendado de escopos OAuth para usar determinadas ferramentas de um serviço.

**Exemplo de pedido:** "quais escopos mínimos preciso pedir para usar GMAIL_FETCH_EMAILS?"

- **Grupo:** `toolkits`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_toolkits e get_toolkit habilitados por padrão; demais com `sdkmcp.WithGroups("toolkits")`
- **Métodos do SDK:** `Toolkits.RecommendScopes`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `auth_scheme` | `string` | Não | Esquema de autenticação do serviço (por exemplo, OAUTH2 ou API_KEY). (ex.: `OAUTH2`) |
| `toolkit_slug` | `string` | Sim | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |
| `toolkit_version` | `string` | Não | Versão específica do serviço (toolkit) a consultar. (ex.: `20261216_01`) |
| `tools` | `array` | Não | Lista opcional de slugs de ferramentas; vazia calcula para todas as ferramentas do serviço. (ex.: `["GMAIL_FETCH_EMAILS"]`) |

#### Retorno

Escopos OAuth recomendados para as ferramentas escolhidas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `scopes` | `object` | Conjunto recomendado de escopos retornado pelo Composio. |

### `composio_get_tool`

Inspeciona uma ferramenta do Composio pelo slug, mostrando descrição, parâmetros de entrada, escopos exigidos e versões disponíveis.

**Exemplo de pedido:** "quais parâmetros a ferramenta GMAIL_FETCH_EMAILS exige?"

- **Grupo:** `tools`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Tools.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `tool_slug` | `string` | Sim | Slug da ferramenta no Composio (por exemplo, GMAIL_FETCH_EMAILS). (ex.: `GMAIL_FETCH_EMAILS`) |
| `version` | `string` | Não | Versão específica do serviço ou ferramenta a consultar ou fixar na chamada. (ex.: `20261216_01`) |

#### Retorno

Definição completa da ferramenta com textos externos marcados como não confiáveis.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `slug` | `string` | Identificador único da ferramenta. |
| `input_parameters` | `object` | Schema JSON dos parâmetros aceitos pela ferramenta. |
| `scopes` | `array` | Escopos OAuth necessários para executar a ferramenta. |

### `composio_list_tools`

Pesquisa e lista ferramentas do Composio por serviço, palavra-chave, consulta semântica ou tags.

**Exemplo de pedido:** "quais ferramentas existem para ler e-mails no Gmail?"

- **Grupo:** `tools`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Tools.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `query` | `string` | Não | - | Consulta semântica opcional descrevendo a tarefa desejada. (ex.: `fetch unread emails`) |
| `search` | `string` | Não | - | Texto de busca livre para filtrar itens pelo nome ou identificador. (ex.: `gmail`) |
| `tags` | `array` | Não | - | Lista opcional de tags para filtrar ferramentas. (ex.: `["read"]`) |
| `toolkit_slug` | `string` | Não | - | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |

#### Retorno

Ferramentas encontradas com nomes e descrições marcados como não confiáveis.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Ferramentas com slug, serviço, escopos e versão. |
| `complete` | `boolean` | Verdadeiro quando não há próxima página. |

### `composio_list_tool_slugs`

Lista os slugs das ferramentas cadastradas no Composio com filtro opcional por prefixo e limite de itens.

**Exemplo de pedido:** "liste os slugs das ferramentas do Gmail disponíveis"

- **Grupo:** `tools`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_tools e get_tool habilitados por padrão; demais com `sdkmcp.WithGroups("tools")`
- **Métodos do SDK:** `Tools.Enum`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `prefix` | `string` | Não | - | Prefixo opcional (sem diferenciar maiúsculas de minúsculas) para filtrar slugs. (ex.: `GMAIL_`) |

#### Retorno

Slugs filtrados e indicador complete.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `slugs` | `array` | Lista de slugs que atendem ao prefixo. |
| `total_matched` | `integer` | Total de slugs encontrados antes do corte por limite. |
| `complete` | `boolean` | Verdadeiro somente quando todos os slugs encontrados foram retornados. |

### `composio_list_active_triggers`

Lista as instâncias de gatilho do usuário autenticado sem expor estado interno nem segredos, descartando itens sem dono verificado.

**Exemplo de pedido:** "quais gatilhos estão ativos nas minhas contas conectadas?"

- **Grupo:** `triggers`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Triggers.ListActive`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `connected_account_ids` | `array` | Não | - | Lista opcional de IDs de contas conectadas para filtrar os gatilhos. (ex.: `["ca_alice_gmail"]`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `show_disabled` | `boolean` | Não | - | Quando verdadeiro, inclui também gatilhos desabilitados. (ex.: `false`) |
| `trigger_names` | `array` | Não | - | Lista opcional de slugs de gatilhos para filtrar o resultado. (ex.: `["GMAIL_NEW_GMAIL_MESSAGE"]`) |

#### Retorno

Instâncias de gatilho do usuário e indicador de leitura completa.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Gatilhos ativos ou pausados pertencentes ao usuário. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página nem itens omitidos. |

### `composio_list_trigger_types`

Lista os tipos de gatilho disponíveis no Composio, filtráveis por serviço.

**Exemplo de pedido:** "quais tipos de gatilho o Gmail oferece no Composio?"

- **Grupo:** `triggers`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Triggers.ListTypes`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `toolkit_slugs` | `array` | Não | - | Lista de slugs de serviços (toolkits) para restringir a consulta. (ex.: `["gmail","slack"]`) |

#### Retorno

Tipos de gatilho com descrições marcadas como não confiáveis.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Tipos de gatilho disponíveis. |
| `complete` | `boolean` | Verdadeiro quando não há próxima página. |

### `composio_get_trigger_type`

Consulta o schema de configuração, o formato do payload e as instruções de montagem de um tipo de gatilho no Composio.

**Exemplo de pedido:** "como configurar o gatilho GMAIL_NEW_GMAIL_MESSAGE?"

- **Grupo:** `triggers`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_active_triggers e list_trigger_types habilitados por padrão; demais com `sdkmcp.WithGroups("triggers")`
- **Métodos do SDK:** `Triggers.GetType`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `slug` | `string` | Sim | Identificador único (slug) do serviço ou tipo de gatilho no Composio. (ex.: `gmail`) |
| `toolkit_versions` | `string` | Não | Especificação opcional de versão do serviço. (ex.: `20261216_01`) |

#### Retorno

Detalhes do tipo de gatilho com descrições e instruções marcadas como não confiáveis.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `slug` | `string` | Slug do tipo de gatilho. |
| `types` | `array` | Mecanismos suportados (webhook ou poll). |
| `config_schema` | `object` | Schema JSON da configuração do gatilho. |

### `composio_list_trigger_type_slugs`

Lista os slugs dos tipos de gatilho disponíveis no Composio com filtro opcional por prefixo e limite.

**Exemplo de pedido:** "liste os slugs de gatilhos do Gmail"

- **Grupo:** `triggers`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** list_active_triggers e list_trigger_types habilitados por padrão; demais com `sdkmcp.WithGroups("triggers")`
- **Métodos do SDK:** `Triggers.EnumTypes`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `prefix` | `string` | Não | - | Prefixo opcional (sem diferenciar maiúsculas de minúsculas) para filtrar slugs. (ex.: `GMAIL_`) |

#### Retorno

Slugs de tipos de gatilho encontrados e indicador complete.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `slugs` | `array` | Slugs retornados dentro do limite. |
| `complete` | `boolean` | Verdadeiro somente quando todos os slugs encontrados couberam na página. |

### `composio_update_trigger`

Ativa ou pausa uma instância de gatilho do usuário autenticado mediante confirmação (e opcionalmente altera egress_url somente quando WithEgressHosts está configurado no servidor).

**Exemplo de pedido:** "pause o gatilho trig_alice_1"

- **Grupo:** `triggers`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** list_active_triggers e list_trigger_types habilitados por padrão; demais com `sdkmcp.WithGroups("triggers")`
- **Métodos do SDK:** `Triggers.UpdateInstance`

#### Exemplo de prévia de confirmação

```text
Update trigger in "principal":
- Trigger ID: trig_alice_1
- Trigger name: "GMAIL_NEW_GMAIL_MESSAGE"
- Connected account: ca_alice_gmail
- Current status: enabled
- New status: disable
- New egress URL: https://hooks.example.com/updated
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `egress_url` | `string` | Não | - | Endereço HTTPS de entrega restrito aos hosts liberados por WithEgressHosts (disponível somente quando configurado no servidor). (ex.: `https://hooks.example.com/updated`) |
| `status` | `string` | Não | `enable` (Reativa o recebimento de eventos do gatilho); `disable` (Pausa o recebimento de eventos do gatilho) | Estado desejado para a instância de gatilho. (ex.: `disable`) |
| `trigger_id` | `string` | Sim | - | Identificador (nanoid) da instância de gatilho pertencente ao usuário autenticado. (ex.: `trig_alice_1`) |

#### Retorno

Identificador do gatilho e status devolvido pela API.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `trigger_id` | `string` | Identificador do gatilho atualizado. |
| `status` | `string` | Confirmação do estado pela API. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `egress_not_allowed` | egress_url só é aceito quando o servidor configura WithEgressHosts. |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após o envio; confira em composio_list_active_triggers. |

### `composio_upsert_trigger`

Cria ou atualiza uma instância de gatilho para uma conta conectada do usuário autenticado mediante confirmação humana.

**Exemplo de pedido:** "crie um gatilho GMAIL_NEW_GMAIL_MESSAGE por polling a cada 10 minutos na conta ca_alice_gmail"

- **Grupo:** `triggers`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** list_active_triggers e list_trigger_types habilitados por padrão; demais com `sdkmcp.WithGroups("triggers")`
- **Métodos do SDK:** `Triggers.UpsertInstance`

#### Exemplo de prévia de confirmação

```text
Create or update trigger in "principal":
- Trigger: GMAIL_NEW_GMAIL_MESSAGE ("New Gmail Message")
- Service (toolkit): "gmail"
- Connected account: ca_alice_gmail (alias="Gmail Comercial", status="ACTIVE")
- Delivery type: poll
- Polling interval: 10 min
- Egress URL: https://hooks.example.com/gmail
- Trigger config:
{
  "labelIds": "INBOX"
}
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `connected_account_id` | `string` | Sim | - | Identificador (nanoid) da conta conectada pertencente ao usuário autenticado. (ex.: `ca_alice_gmail`) |
| `egress_url` | `string` | Não | - | Endereço HTTPS de entrega restrito aos hosts liberados por WithEgressHosts (disponível somente quando configurado no servidor). (ex.: `https://hooks.example.com/gmail`) |
| `polling_interval` | `integer` | Não | mín. `1` | Intervalo opcional em minutos entre consultas para gatilhos do tipo poll. (ex.: `10`) |
| `trigger_config` | `object` | Não | - | Objeto JSON opcional com a configuração específica do tipo de gatilho. (ex.: `{"labelIds":"INBOX"}`) |
| `trigger_slug` | `string` | Sim | - | Slug do tipo de gatilho a criar ou atualizar. (ex.: `GMAIL_NEW_GMAIL_MESSAGE`) |
| `type` | `string` | Não | `webhook` (Notificação em tempo real enviada pelo provedor); `poll` (Verificação periódica agendada pelo Composio) | Mecanismo de entrega dos eventos do gatilho. (ex.: `poll`) |

#### Retorno

Identificador do gatilho criado ou atualizado e mecanismo efetivo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `trigger_id` | `string` | Identificador da instância de gatilho. |
| `type` | `string` | Mecanismo efetivo de entrega (webhook ou poll). |
| `polling_interval` | `integer` | Intervalo em minutos quando em modo poll. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `egress_not_allowed` | egress_url só é aceito quando o servidor configura WithEgressHosts. |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após o envio; confira em composio_list_active_triggers. |

### `composio_get_auth_config`

Consulta os metadados de uma configuração de autenticação pelo identificador, ocultando integralmente credenciais, segredos compartilhados e configurações de proxy.

**Exemplo de pedido:** "mostre os detalhes seguros da configuração de autenticação ac_gmail"

- **Grupo:** `auth_configs`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("auth_configs")`
- **Métodos do SDK:** `AuthConfigs.Get`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `auth_config_id` | `string` | Sim | Identificador (nanoid) da configuração de autenticação no projeto Composio. (ex.: `ac_gmail`) |

#### Retorno

Metadados seguros da configuração de autenticação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `id` | `string` | Identificador da configuração. |
| `toolkit_slug` | `string` | Serviço associado à configuração. |
| `auth_scheme` | `string` | Esquema de autenticação utilizado. |
| `status` | `string` | Estado atual da configuração. |

### `composio_list_auth_configs`

Lista as configurações de autenticação cadastradas no projeto Composio sem nunca expor credenciais ou segredos.

**Exemplo de pedido:** "liste as configurações de autenticação disponíveis para o Gmail"

- **Grupo:** `auth_configs`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("auth_configs")`
- **Métodos do SDK:** `AuthConfigs.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `cursor` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_page_2`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página. (ex.: `25`) |
| `search` | `string` | Não | - | Texto de busca livre para filtrar itens pelo nome ou identificador. (ex.: `gmail`) |
| `show_disabled` | `boolean` | Não | - | Quando verdadeiro, inclui configurações desabilitadas. (ex.: `false`) |
| `toolkit_slug` | `string` | Não | - | Slug do serviço (toolkit) no Composio (por exemplo, gmail ou slack). (ex.: `gmail`) |

#### Retorno

Lista sem segredos das configurações de autenticação do projeto.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Configurações de autenticação encontradas. |
| `complete` | `boolean` | Verdadeiro quando não há próxima página. |

### `composio_delete_connected_account`

Exclui permanentemente uma conta conectada do usuário autenticado, exibindo serviço, conta e status atual na confirmação. Pertence ao grupo isolado disconnect.

**Exemplo de pedido:** "remova definitivamente a minha conta conectada ca_alice_gmail revogando os tokens"

- **Grupo:** `disconnect` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `composiomcp.WithDisconnect()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("disconnect")`
- **Métodos do SDK:** `ConnectedAccounts.Delete`

#### Exemplo de prévia de confirmação

```text
Permanently delete connected account in "principal":
- Service (toolkit): "gmail"
- Connected account ID: ca_alice_gmail
- Account alias: "Gmail Comercial"
- Current status: "ACTIVE"
- Revoke tokens on delete: true
- Effect: permanently deletes this connected account; this action cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `connected_account_id` | `string` | Sim | Identificador (nanoid) da conta conectada pertencente ao usuário autenticado. (ex.: `ca_alice_gmail`) |
| `revoke_on_delete` | `boolean` | Não | Quando verdadeiro, solicita também a revogação dos tokens no provedor ao excluir. (ex.: `true`) |

#### Retorno

Confirmação da exclusão e eventual identificador do job de revogação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `success` | `boolean` | Indica se a conta conectada foi removida. |
| `revoke_job_id` | `string` | Identificador do processo de revogação em segundo plano, quando iniciado. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após o envio; verifique em composio_list_connected_accounts antes de repetir. |

### `composio_delete_trigger`

Exclui permanentemente uma instância de gatilho do usuário autenticado, mostrando o nome do serviço, do gatilho e da conta conectada na confirmação. Pertence ao grupo isolado disconnect.

**Exemplo de pedido:** "apague definitivamente o gatilho trig_alice_1"

- **Grupo:** `disconnect` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `composiomcp.WithDisconnect()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("disconnect")`
- **Métodos do SDK:** `Triggers.DeleteInstance`

#### Exemplo de prévia de confirmação

```text
Permanently delete trigger in "principal":
- Trigger ID: trig_alice_1
- Current state: active
- Trigger name: "GMAIL_NEW_GMAIL_MESSAGE"
- Service (toolkit): "gmail"
- Connected account: ca_alice_gmail ("Gmail Comercial")
- Effect: permanently deletes this trigger instance and stops future events.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `trigger_id` | `string` | Sim | Identificador (nanoid) da instância de gatilho pertencente ao usuário autenticado. (ex.: `trig_alice_1`) |

#### Retorno

Confirmação de exclusão da instância de gatilho.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `trigger_id` | `string` | Identificador do gatilho excluído. |
| `deleted` | `boolean` | Verdadeiro quando a exclusão foi aceita pelo Composio. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após o envio; confira em composio_list_active_triggers antes de repetir. |

### `composio_revoke_connected_account`

Revoga os tokens OAuth e desconecta uma conta conectada do usuário autenticado, mostrando serviço e conta na confirmação. Pertence ao grupo isolado disconnect.

**Exemplo de pedido:** "desconecte e revogue os tokens da minha conta ca_alice_gmail"

- **Grupo:** `disconnect` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `composiomcp.WithDisconnect()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("disconnect")`
- **Métodos do SDK:** `ConnectedAccounts.Revoke`

#### Exemplo de prévia de confirmação

```text
Revoke connected account in "principal":
- Service (toolkit): "gmail"
- Connected account ID: ca_alice_gmail
- Account alias: "Gmail Comercial"
- Current status: "ACTIVE"
- Effect: revokes provider OAuth tokens; the account will require reconnection.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `connected_account_id` | `string` | Sim | Identificador (nanoid) da conta conectada pertencente ao usuário autenticado. (ex.: `ca_alice_gmail`) |

#### Retorno

Novo status da conta conectada e quantidade de tokens revogados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `status` | `string` | Status atualizado da conta conectada. |
| `revoked_token_count` | `integer` | Quantidade de tokens revogados no provedor. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após o envio; confira o estado em composio_get_connected_account. |

### `composio_execute_tool`

Executa uma ferramenta da lista explícita WithAllowedTools sobre uma conta conectada ativa do mesmo serviço pertencente ao usuário autenticado, exigindo confirmação com serviço, ferramenta, conta e argumentos. Pertence ao grupo isolado tool_execute.

**Exemplo de pedido:** "execute a ferramenta GMAIL_FETCH_EMAILS na conta ca_alice_gmail buscando 5 mensagens"

- **Grupo:** `tool_execute` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `composiomcp.WithAllowedTools("...")` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("tool_execute")`
- **Métodos do SDK:** `Tools.Execute`

#### Exemplo de prévia de confirmação

```text
Execute Composio tool in "principal":
- Service (toolkit): "gmail"
- Tool: GMAIL_FETCH_EMAILS ("Fetch Emails")
- Connected account: ca_alice_gmail (alias="Gmail Comercial") [status="ACTIVE"]
- Version: 20261216_01
- Arguments:
{
  "max_results": 5
}
- Effect: runs the external tool against the connected service account.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Composio cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `arguments` | `object` | Não | Objeto JSON com os argumentos de entrada da ferramenta (números inteiros grandes são preservados sem conversão para float64). (ex.: `{"max_results":5}`) |
| `connected_account_id` | `string` | Sim | Identificador (nanoid) da conta conectada pertencente ao usuário autenticado. (ex.: `ca_alice_gmail`) |
| `tool_slug` | `string` | Sim | Slug da ferramenta no Composio (por exemplo, GMAIL_FETCH_EMAILS). (ex.: `GMAIL_FETCH_EMAILS`) |
| `version` | `string` | Não | Versão específica do serviço ou ferramenta a consultar ou fixar na chamada. (ex.: `20261216_01`) |

#### Retorno

Resultado da execução com segredos redigidos e saída marcada como conteúdo não confiável; em falha, sinaliza claramente status failed e aviso de efeito parcial.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `log_id` | `string` | Identificador do registro de execução no Composio. |
| `successful` | `boolean` | Indica se a ferramenta concluiu com sucesso. |
| `status` | `string` | Estado final da execução (succeeded ou failed). |
| `result` | `object` | Saída da ferramenta com segredos redigidos e envolvida em UntrustedText. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `tool_not_allowed` | A ferramenta não está na lista WithAllowedTools ou a lista está vazia. |
| `service_mismatch` | A conta conectada pertence a um serviço diferente do serviço da ferramenta. |
| `account_not_active` | A conta conectada não está ativa ou está desabilitada. |
| `uncertain_outcome` | Falha de rede ou HTTP 5xx após disparar a ferramenta; confira em composio_list_execution_logs antes de tentar novamente. |

