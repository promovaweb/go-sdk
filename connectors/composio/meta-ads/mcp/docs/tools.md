# Ferramentas do servidor MCP do Meta Ads

Servidor MCP em Go para consultar e operar campanhas do Meta Ads pelo Composio, começando em modo somente leitura, criando campanhas sempre pausadas e isolando qualquer ação que gaste dinheiro (ativação e orçamento em centavos exatos) ou exclua objetos permanentemente.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `default` | Não | Sim | Ligado por padrão. | Perfil padrão somente leitura: contas cadastradas, contas de anúncios, gasto e resultados com moeda e período, campanhas (incluindo paradas ou com erro), conjuntos, anúncios, detalhes de objeto e atividades. |
| `write` | Não | Não | Habilite escrita e o grupo write. | Escritas operacionais sem gasto: criar campanha sempre pausada, pausar objeto e renomear objeto, sempre com confirmação humana. |
| `permanent_delete` | Sim | Não | Grupo isolado: passe WithPermanentDelete() no módulo e habilite explicitamente o grupo permanent_delete com permissão de exclusão. | Grupo isolado para exclusão permanente de campanha, conjunto, anúncio, criativo ou público personalizado. |
| `spend` | Sim | Não | Grupo isolado: passe WithSpend() no módulo e habilite explicitamente o grupo spend com permissão de escrita. | Grupo isolado para ações que gastam dinheiro real: ativar campanha/conjunto/anúncio e alterar orçamento diário, total ou limite de gasto com decimal exato e moeda conferida. |

## Sumário

### `default` (perfil padrão)

- [`metaads_get_insights`](#metaads_get_insights): Consulta gasto e resultados por conta, campanha, conjunto ou anúncio, sempre com moeda, fuso horário, atribuição e período explícitos.
- [`metaads_get_object`](#metaads_get_object): Consulta detalhes de uma campanha, conjunto ou anúncio pelo ID numérico, conferindo o ID retornado e formatando orçamentos na moeda da conta.
- [`metaads_list_accounts`](#metaads_list_accounts): Lista as conexões Meta Ads cadastradas no Composio para o usuário autenticado, sem segredos.
- [`metaads_list_activities`](#metaads_list_activities): Lista o histórico recente de alterações (orçamento, status, edições) de uma conta de anúncios ou campanha.
- [`metaads_list_ad_accounts`](#metaads_list_ad_accounts): Lista as contas de anúncios do Meta Ads acessíveis pela conexão, com moeda, fuso horário, status e limite de gasto formatado.
- [`metaads_list_ad_sets`](#metaads_list_ad_sets): Lista conjuntos de anúncios de uma conta com status efetivo e orçamentos formatados na moeda da conta.
- [`metaads_list_ads`](#metaads_list_ads): Lista anúncios de uma conta com status efetivo, campanha e conjunto associados.
- [`metaads_list_campaigns`](#metaads_list_campaigns): Lista campanhas de uma conta de anúncios, permitindo filtrar campanhas ativas, pausadas ou com erro/reprovação, com orçamentos formatados na moeda da conta.

### `write`

- [`metaads_create_paused_campaign`](#metaads_create_paused_campaign): Cria uma nova campanha no Meta Ads estritamente em status PAUSED (sem gastar dinheiro até ativação explícita no grupo isolado spend).
- [`metaads_pause_object`](#metaads_pause_object): Pausa uma campanha, conjunto de anúncios ou anúncio (define status como PAUSED para interromper o gasto), mediante confirmação.
- [`metaads_rename_object`](#metaads_rename_object): Renomeia uma campanha, conjunto ou anúncio sem alterar status nem orçamento, mediante confirmação.

### `permanent_delete` (isolado)

- [`metaads_delete_object`](#metaads_delete_object): Exclui permanentemente uma campanha, conjunto, anúncio, criativo ou público personalizado (grupo isolado permanent_delete).

### `spend` (isolado)

- [`metaads_activate_object`](#metaads_activate_object): Ativa uma campanha, conjunto ou anúncio (define status como ACTIVE e inicia gasto real).
- [`metaads_adjust_budget`](#metaads_adjust_budget): Altera o orçamento diário, orçamento total ou limite de gasto de uma campanha (GASTA DINHEIRO REAL).

## Ferramentas

### `metaads_get_insights`

Consulta gasto e resultados por conta, campanha, conjunto ou anúncio, sempre com moeda, fuso horário, atribuição e período explícitos.

**Exemplo de pedido:** "Mostre o gasto e os resultados por campanha da conta act_12345 nos últimos 7 dias."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetInsights`, `Client.InsightsReport`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `date_preset` | `string` | Não | `today` (Hoje.); `yesterday` (Ontem.); `last_7d` (Últimos 7 dias.); `last_14d` (Últimos 14 dias.); `last_30d` (Últimos 30 dias.); `this_month` (Mês atual.); `last_month` (Mês anterior.); `maximum` (Período completo disponível.) | Período predefinido da Meta (padrão last_7d quando since/until não são informados). (ex.: `last_7d`) |
| `level` | `string` | Não | `account` (Totais consolidados na conta de anúncios.); `campaign` (Totais agrupados por campanha (padrão).); `adset` (Totais agrupados por conjunto de anúncios.); `ad` (Totais agrupados por anúncio.) | Nível de agregação do relatório. (ex.: `campaign`) |
| `max_rows` | `integer` | Não | mín. `1`; máx. `200` | Limite máximo de linhas coletadas (1 a 200, padrão 50). (ex.: `50`) |
| `object_id` | `string` | Sim | - | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |
| `since` | `string` | Não | - | Data inicial AAAA-MM-DD (exige until; mutuamente exclusiva com date_preset). (ex.: `2027-01-01`) |
| `time_increment` | `string` | Não | - | Quebra temporal opcional (1 para diário, monthly ou all_days). (ex.: `1`) |
| `until` | `string` | Não | - | Data final AAAA-MM-DD (exige since; mutuamente exclusiva com date_preset). (ex.: `2027-01-07`) |

#### Retorno

Linhas de desempenho com gasto decimal exato, moeda, impressões, cliques, alcance, resultados e indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | Identificador ou intervalo de datas inválido. |
| `upstream_error` | O Meta Ads rejeitou a consulta de métricas. |

### `metaads_get_object`

Consulta detalhes de uma campanha, conjunto ou anúncio pelo ID numérico, conferindo o ID retornado e formatando orçamentos na moeda da conta.

**Exemplo de pedido:** "Mostre os detalhes e o orçamento atual da campanha 1001."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetObject`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `object_id` | `string` | Sim | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |

#### Retorno

Metadados completos do objeto com orçamentos formatados na moeda da conta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Objeto não encontrado ou ID devolvido divergente. |
| `upstream_error` | Falha ao consultar objeto no Meta Ads. |

### `metaads_list_accounts`

Lista as conexões Meta Ads cadastradas no Composio para o usuário autenticado, sem segredos.

**Exemplo de pedido:** "Liste minhas conexões do Meta Ads cadastradas."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista ordenada de conexões com apelido e rótulo.

### `metaads_list_activities`

Lista o histórico recente de alterações (orçamento, status, edições) de uma conta de anúncios ou campanha.

**Exemplo de pedido:** "Liste as últimas atividades de auditoria da conta act_12345."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListActivities`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `after` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados nesta página (1 a 100, padrão 25). (ex.: `25`) |
| `object_id` | `string` | Sim | - | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |

#### Retorno

Lista de eventos de atividade com descrições em untrusted_content e indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | Identificador inválido. |
| `upstream_error` | Falha ao consultar atividades no Meta Ads. |

### `metaads_list_ad_accounts`

Lista as contas de anúncios do Meta Ads acessíveis pela conexão, com moeda, fuso horário, status e limite de gasto formatado.

**Exemplo de pedido:** "Liste minhas contas de anúncios no Meta Ads com moeda e limite de gasto."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetAdAccounts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados nesta página (1 a 100, padrão 25). (ex.: `25`) |

#### Retorno

Lista de contas de anúncios com moeda, fuso, status e indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | A conexão Composio não foi encontrada ou não pertence ao usuário. |
| `upstream_error` | O Meta Ads rejeitou a requisição ou retornou resposta inválida. |

### `metaads_list_ad_sets`

Lista conjuntos de anúncios de uma conta com status efetivo e orçamentos formatados na moeda da conta.

**Exemplo de pedido:** "Liste os conjuntos de anúncios da conta act_12345."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListAdSets`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `ad_account_id` | `string` | Sim | - | Identificador da conta de anúncios Meta Ads (com ou sem prefixo act_, por exemplo act_12345). (ex.: `act_12345`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados nesta página (1 a 100, padrão 25). (ex.: `25`) |
| `status_filter` | `string` | Não | `all` (Todos os conjuntos (padrão).); `active` (Somente conjuntos ativos.); `paused` (Somente conjuntos pausados.); `issues` (Conjuntos com erro, reprovados ou em revisão.); `paused_or_issues` (Conjuntos pausados ou com erro.) | Filtro por status efetivo do conjunto. (ex.: `all`) |

#### Retorno

Lista de conjuntos com status, orçamentos formatados e indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | Conta de anúncios ou filtro inválido. |
| `upstream_error` | Falha ao listar conjuntos no Meta Ads. |

### `metaads_list_ads`

Lista anúncios de uma conta com status efetivo, campanha e conjunto associados.

**Exemplo de pedido:** "Liste os anúncios da conta act_12345."

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListAds`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `ad_account_id` | `string` | Sim | - | Identificador da conta de anúncios Meta Ads (com ou sem prefixo act_, por exemplo act_12345). (ex.: `act_12345`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados nesta página (1 a 100, padrão 25). (ex.: `25`) |

#### Retorno

Lista de anúncios com nomes em untrusted_content, status efetivo e indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | Conta de anúncios inválida. |
| `upstream_error` | Falha ao listar anúncios no Meta Ads. |

### `metaads_list_campaigns`

Lista campanhas de uma conta de anúncios, permitindo filtrar campanhas ativas, pausadas ou com erro/reprovação, com orçamentos formatados na moeda da conta.

**Exemplo de pedido:** "Quais campanhas da conta act_12345 estão paradas ou com erro?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCampaigns`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `ad_account_id` | `string` | Sim | - | Identificador da conta de anúncios Meta Ads (com ou sem prefixo act_, por exemplo act_12345). (ex.: `act_12345`) |
| `after` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `cur_002`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados nesta página (1 a 100, padrão 25). (ex.: `25`) |
| `status_filter` | `string` | Não | `all` (Todas as campanhas (padrão).); `active` (Somente campanhas ativas.); `paused` (Somente campanhas pausadas.); `issues` (Campanhas com erro, reprovadas ou em revisão.); `paused_or_issues` (Campanhas pausadas ou com erro/reprovação.) | Filtro por status efetivo da campanha. (ex.: `paused_or_issues`) |

#### Retorno

Lista de campanhas com nomes em untrusted_content, status efetivo, orçamentos formatados na moeda da conta e indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `invalid_arguments` | Conta de anúncios ou filtro inválido. |
| `upstream_error` | Falha ao listar campanhas no Meta Ads. |

### `metaads_create_paused_campaign`

Cria uma nova campanha no Meta Ads estritamente em status PAUSED (sem gastar dinheiro até ativação explícita no grupo isolado spend).

**Exemplo de pedido:** "Crie a campanha pausada Lancamento Q2 de vendas na conta act_12345 com orçamento diário de BRL 50.00."

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Habilite escrita e o grupo write.
- **Métodos do SDK:** `Client.CreateCampaign`, `Client.CreatePausedCampaign`

#### Exemplo de prévia de confirmação

```text
Create PAUSED campaign on Meta Ads account "principal" ("Meta Ads Principal") (ad_account=act_12345, currency=BRL): name="Lancamento Q2", objective=OUTCOME_SALES, budget=daily BRL 50.00 (5000 minor units). Status is strictly PAUSED (zero spend until explicitly activated via the isolated spend group).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `ad_account_id` | `string` | Sim | - | Identificador da conta de anúncios Meta Ads (com ou sem prefixo act_, por exemplo act_12345). (ex.: `act_12345`) |
| `currency` | `string` | Não | - | Código ISO-4217 de 3 letras da moeda da conta de anúncios (por exemplo BRL, USD ou JPY). (ex.: `BRL`) |
| `daily_budget` | `string` | Não | - | Orçamento diário opcional em texto decimal exato (ex.: 50.00 para BRL/USD ou 2000 para JPY). (ex.: `50.00`) |
| `lifetime_budget` | `string` | Não | - | Orçamento total opcional em texto decimal exato (mutuamente exclusivo com daily_budget). (ex.: `500.00`) |
| `name` | `string` | Sim | - | Nome da nova campanha. (ex.: `Lancamento Q2`) |
| `objective` | `string` | Sim | `OUTCOME_AWARENESS` (Reconhecimento.); `OUTCOME_ENGAGEMENT` (Engajamento.); `OUTCOME_LEADS` (Cadastros (leads).); `OUTCOME_SALES` (Vendas.); `OUTCOME_TRAFFIC` (Tráfego.); `OUTCOME_APP_PROMOTION` (Promoção de aplicativo.) | Objetivo ODAX da campanha. (ex.: `OUTCOME_SALES`) |

#### Retorno

ID da campanha criada, moeda, fuso e status PAUSED.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `currency_mismatch` | A moeda informada diverge da moeda da conta de anúncios. |
| `uncertain_outcome` | Falha de rede/5xx ou resposta sem ID após criação; consulte metaads_list_campaigns antes de tentar de novo. |

### `metaads_pause_object`

Pausa uma campanha, conjunto de anúncios ou anúncio (define status como PAUSED para interromper o gasto), mediante confirmação.

**Exemplo de pedido:** "Pause a campanha 1001."

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Habilite escrita e o grupo write.
- **Métodos do SDK:** `Client.PauseObject`, `Client.SetAdObjectStatus`

#### Exemplo de prévia de confirmação

```text
Pause Meta Ads object #1002 ("Campanha Ativa Q1") on account "principal" ("Meta Ads Principal"): status ACTIVE -> PAUSED.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `object_id` | `string` | Sim | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |

#### Retorno

Confirmação do objeto pausado com status PAUSED.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Objeto não encontrado ou ID divergente. |
| `uncertain_outcome` | Falha de rede/5xx; consulte metaads_get_object antes de tentar de novo. |

### `metaads_rename_object`

Renomeia uma campanha, conjunto ou anúncio sem alterar status nem orçamento, mediante confirmação.

**Exemplo de pedido:** "Renomeie a campanha 1001 para Campanha Vendas Q2."

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Habilite escrita e o grupo write.
- **Métodos do SDK:** `Client.RenameAdObject`

#### Exemplo de prévia de confirmação

```text
Rename Meta Ads CAMPAIGN #1001 on account "principal" ("Meta Ads Principal"): "Campanha Vendas Q1" -> "Campanha Vendas Q2".
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `new_name` | `string` | Sim | - | Novo nome de exibição do objeto. (ex.: `Campanha Vendas Q2`) |
| `object_id` | `string` | Sim | - | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |
| `object_type` | `string` | Sim | `CAMPAIGN` (Campanha.); `AD_SET` (Conjunto de anúncios.); `AD` (Anúncio.) | Tipo do objeto a renomear. (ex.: `CAMPAIGN`) |

#### Retorno

Confirmação da alteração de nome.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Objeto não encontrado ou ID divergente. |
| `uncertain_outcome` | Falha de rede/5xx; consulte metaads_get_object antes de tentar de novo. |

### `metaads_delete_object`

Exclui permanentemente uma campanha, conjunto, anúncio, criativo ou público personalizado (grupo isolado permanent_delete).

**Exemplo de pedido:** "Exclua permanentemente a campanha 1001."

- **Grupo:** `permanent_delete` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithPermanentDelete() no módulo e habilite explicitamente o grupo permanent_delete com permissão de exclusão.
- **Métodos do SDK:** `Client.DeleteAdObject`, `Client.DeleteCampaign`, `Client.DeleteCustomAudience`, `Client.DeleteObject`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY DELETE Meta Ads CAMPAIGN #1001 ("Campanha Vendas Q1", status="PAUSED") on account "principal" ("Meta Ads Principal"); children_deleted=[ad_set "Conjunto Lookalike" (#2001, status=ACTIVE) [ads: "Anuncio Video 1" (#3001, status=ACTIVE)]]. This action cannot be undone and is never retried automatically.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `object_id` | `string` | Sim | - | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |
| `object_type` | `string` | Sim | `CAMPAIGN` (Campanha.); `AD_SET` (Conjunto de anúncios.); `AD` (Anúncio.); `AD_CREATIVE` (Criativo.); `CUSTOM_AUDIENCE` (Público personalizado.) | Tipo do objeto a excluir permanentemente. (ex.: `CAMPAIGN`) |

#### Retorno

Confirmação da exclusão permanente.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Objeto não encontrado ou ID divergente. |
| `uncertain_outcome` | Falha de rede/5xx; consulte metaads_get_object antes de repetir. |

### `metaads_activate_object`

Ativa uma campanha, conjunto ou anúncio (define status como ACTIVE e inicia gasto real). Grupo isolado spend.

**Exemplo de pedido:** "Ative a campanha 1001 depois de revisar orçamento e conjuntos."

- **Grupo:** `spend` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithSpend() no módulo e habilite explicitamente o grupo spend com permissão de escrita.
- **Métodos do SDK:** `Client.ActivateObject`

#### Exemplo de prévia de confirmação

```text
ACTIVATE Meta Ads CAMPAIGN #1001 ("Campanha Vendas Q1") on account "principal" ("Meta Ads Principal") (currency=BRL, timezone=America/Sao_Paulo): status PAUSED -> ACTIVE; budget=daily=BRL 50.00 (5000 minor units), spend_cap=BRL 500.00 (50000 minor units); will_spend=[ad_set "Conjunto Lookalike" (#2001, daily=BRL 50.00 (5000 minor units)) [ads: "Anuncio Video 1" (#3001)]]; estimated_daily_total=BRL 50.00 (5000 minor units) (campaign daily budget); paused_children=[]. REAL MONEY WARNING: activating this object starts live ad spend immediately and is never retried automatically.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `object_id` | `string` | Sim | - | Identificador numérico da campanha, conjunto de anúncios ou anúncio (ou act_... quando aceito). (ex.: `1001`) |
| `object_type` | `string` | Sim | `CAMPAIGN` (Campanha.); `AD_SET` (Conjunto de anúncios.); `AD` (Anúncio.) | Tipo do objeto a ativar. (ex.: `CAMPAIGN`) |

#### Retorno

Estado final ACTIVE, moeda e IDs que passarão a gastar.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `preview_changed` | Orçamento, status ou filhos mudaram entre prévia e confirmação; revise a nova prévia. |
| `uncertain_outcome` | Falha de rede/5xx; consulte metaads_get_object antes de repetir. |

### `metaads_adjust_budget`

Altera o orçamento diário, orçamento total ou limite de gasto de uma campanha (GASTA DINHEIRO REAL). Grupo isolado spend. Exige moeda explícita e valores decimais exatos.

**Exemplo de pedido:** "Ajuste o orçamento diário da campanha 1001 para BRL 80.00."

- **Grupo:** `spend` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: passe WithSpend() no módulo e habilite explicitamente o grupo spend com permissão de escrita.
- **Métodos do SDK:** `Client.AdjustBudget`, `Client.UpdateCampaign`

#### Exemplo de prévia de confirmação

```text
ADJUST BUDGET on Meta Ads campaign #1001 ("Campanha Vendas Q1", status="PAUSED") in account "principal" ("Meta Ads Principal") (currency=BRL): daily_budget: BRL 50.00 (5000 minor units) -> BRL 80.00 (8000 minor units). REAL MONEY WARNING: changes live campaign spend limits and is never retried automatically.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conexão Meta Ads cadastrada no Composio para o usuário autenticado. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `campaign_id` | `string` | Sim | ID numérico da campanha. (ex.: `1001`) |
| `currency` | `string` | Sim | Código ISO-4217 de 3 letras da moeda da conta de anúncios (por exemplo BRL, USD ou JPY). (ex.: `BRL`) |
| `daily_budget` | `string` | Não | Novo orçamento diário em texto decimal exato (ex.: 80.00 para BRL/USD ou 2000 para JPY). (ex.: `80.00`) |
| `lifetime_budget` | `string` | Não | Novo orçamento total em texto decimal exato (mutuamente exclusivo com daily_budget). (ex.: `1200.00`) |
| `spend_cap` | `string` | Não | Novo limite máximo de gasto da campanha em texto decimal exato. (ex.: `900.00`) |

#### Retorno

Resumo antes e depois dos orçamentos na moeda da conta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `currency_mismatch` | A moeda informada não confere com a moeda da conta de anúncios. |
| `preview_changed` | O orçamento atual mudou entre prévia e confirmação; revise a nova prévia. |
| `uncertain_outcome` | Falha de rede/5xx; consulte metaads_get_object antes de repetir. |

