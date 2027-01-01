# Ferramentas MCP da Hotmart

Servidor MCP da Hotmart para consultar vendas, comissões, assinaturas, produtos, cupons, links de pagamento, alunos no Hotmart Club e eventos, com escrita e operações financeiras protegidas por confirmação.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | Ligado no perfil padrão. | Consulta as contas Hotmart configuradas para o usuário e o perfil autenticado. |
| `club` | Não | Sim | `sdkmcp.WithGroups("club")` | Consulta módulos, páginas, alunos e progresso aula a aula no Hotmart Club. |
| `coupons` | Não | Sim | `sdkmcp.WithGroups("coupons")` | Lista, cria e exclui cupons de desconto de produtos que não sejam assinatura. |
| `products` | Não | Sim | `sdkmcp.WithGroups("products")` | Lista produtos, ofertas e planos, e altera o bloqueio de emails transacionais de um produto. |
| `sales` | Não | Sim | `sdkmcp.WithGroups("sales")` | Consulta resumo de vendas, histórico, reembolsos, detalhes de transação, participantes, preços e comissões. |
| `subscriptions` | Não | Sim | `sdkmcp.WithGroups("subscriptions")` | Consulta assinaturas, resumos, compras, transações e planos elegíveis, além de alterar vencimento e trocar plano. |
| `payment_links` | Não | Não | `sdkmcp.WithGroups("payment_links")` | Lista e cria links de pagamento, ofertas adicionais e planos recorrentes vinculados a links. |
| `tickets` | Não | Não | `sdkmcp.WithGroups("tickets")` | Consulta informações de eventos presenciais ou online e a lista de participantes com ingressos. |
| `money` | Sim | Não | `hotmartmcp.WithMoney()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("money")` | Grupo isolado para ações que movem dinheiro ou geram cobranças: reembolso, emissão de boleto, negociação de parcelas e reativação de assinaturas com escolha explícita de cobrança. |
| `subscription_cancel` | Sim | Não | `hotmartmcp.WithSubscriptionCancel()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("subscription_cancel")` | Grupo isolado para cancelar assinaturas individualmente ou em lote, informando se o assinante receberá email. |

## Sumário

### `accounts` (perfil padrão)

- [`hotmart_get_profile`](#hotmart_get_profile): Consulta o perfil do usuário autenticado na conta Hotmart selecionada, com nome marcado como conteúdo externo e email mascarado.
- [`hotmart_list_accounts`](#hotmart_list_accounts): Lista os apelidos, descrições e ambientes (sandbox ou production) das contas Hotmart configuradas para o usuário atual, sem expor credenciais.

### `club` (perfil padrão)

- [`hotmart_get_student_progress`](#hotmart_get_student_progress): Consulta o progresso detalhado aula a aula de um aluno específico em um subdomínio do Hotmart Club.
- [`hotmart_list_club_users`](#hotmart_list_club_users): Lista alunos matriculados em um subdomínio do Hotmart Club com email mascarado, total de acessos e percentual concluído.
- [`hotmart_list_club_modules`](#hotmart_list_club_modules): Lista os módulos publicados em um subdomínio do Hotmart Club, com filtro opcional para módulos extras.
- [`hotmart_list_club_pages`](#hotmart_list_club_pages): Lista as páginas e aulas dentro de um módulo do Hotmart Club usando a API v2 (padrão) ou v1.

### `coupons` (perfil padrão)

- [`hotmart_list_coupons`](#hotmart_list_coupons): Lista os cupons de desconto cadastrados para um produto específico, com filtro opcional pelo código do cupom.
- [`hotmart_create_coupon`](#hotmart_create_coupon): Cria um cupom de desconto para um produto que não seja de assinatura, com prévia e confirmação humana.
- [`hotmart_delete_coupon`](#hotmart_delete_coupon): Exclui permanentemente um cupom de desconto pelo coupon_id.

### `products` (perfil padrão)

- [`hotmart_list_products`](#hotmart_list_products): Lista os produtos da conta Hotmart com identificador, ucode, nome, situação, formato e indicação de assinatura.
- [`hotmart_list_product_offers`](#hotmart_list_product_offers): Lista as ofertas configuradas para um produto identificado pelo seu ucode.
- [`hotmart_list_product_plans`](#hotmart_list_product_plans): Lista os planos de assinatura configurados para um produto identificado pelo seu ucode.
- [`hotmart_update_product_email_config`](#hotmart_update_product_email_config): Ativa ou bloqueia o envio automático de emails transacionais da Hotmart para compradores de um produto.

### `sales` (perfil padrão)

- [`hotmart_get_sale_details`](#hotmart_get_sale_details): Reúne os dados completos de uma venda pelo código da transação: status, produto, participantes com documento e contato mascarados, detalhamento de taxas e divisão de comissões.
- [`hotmart_list_commissions`](#hotmart_list_commissions): Lista as comissões de vendas com soma exata da página agrupada por moeda, filtrando por período, produto, transação, papel ou situação.
- [`hotmart_list_sales`](#hotmart_list_sales): Lista o histórico de vendas com filtros por período, produto, situação (como REFUNDED para ver quem pediu reembolso), email do comprador, meio de pagamento ou código da transação.
- [`hotmart_sales_summary`](#hotmart_sales_summary): Soma vendas aprovadas e concluídas em um período no fuso de São Paulo (últimos 30 dias por padrão, completando quando só uma data é informada) e separa reembolsos e chargebacks para não inflar a receita.
- [`hotmart_list_sale_price_details`](#hotmart_list_sale_price_details): Lista o detalhamento de preço base, total cobrado e taxas da Hotmart para vendas filtradas por produto, transação ou período.
- [`hotmart_list_sale_users`](#hotmart_list_sale_users): Lista participantes (compradores, produtores e afiliados) das vendas com email, telefone e CPF/CNPJ mascarados.

### `subscriptions` (perfil padrão)

- [`hotmart_get_subscription_purchases`](#hotmart_get_subscription_purchases): Mostra o histórico completo de ciclos e pagamentos de um assinante pelo subscriber_code.
- [`hotmart_list_subscriptions`](#hotmart_list_subscriptions): Lista assinaturas filtrando por situação (ativas, atrasadas, vencidas ou canceladas), produto, plano, código do assinante, email ou período de adesão.
- [`hotmart_subscription_summary`](#hotmart_subscription_summary): Resume as assinaturas contando totais agrupados por situação (ativas, atrasadas, vencidas e canceladas) em até 10 páginas, com amostra de itens e aviso quando o recorte excede o limite.
- [`hotmart_change_subscription_due_day`](#hotmart_change_subscription_due_day): Altera o dia mensal de vencimento (1 a 31) de uma assinatura existente mediante confirmação humana.
- [`hotmart_list_subscription_transactions`](#hotmart_list_subscription_transactions): Lista as transações de cobrança vinculadas a assinaturas, filtrando por produto, assinante ou situação.
- [`hotmart_list_switch_plans`](#hotmart_list_switch_plans): Lista os planos de destino elegíveis para trocar a assinatura de um assinante em determinado produto.
- [`hotmart_switch_subscription_plan`](#hotmart_switch_subscription_plan): Troca o plano de uma assinatura para outro offer_key elegível mediante confirmação humana.

### `payment_links`

- [`hotmart_create_payment_link`](#hotmart_create_payment_link): Cria um novo link de pagamento avulso com nome, valor, moeda e meios de pagamento aceitos.
- [`hotmart_create_payment_link_offer`](#hotmart_create_payment_link_offer): Adiciona uma nova oferta de pagamento avulso a um link de pagamento existente.
- [`hotmart_create_payment_link_plan`](#hotmart_create_payment_link_plan): Adiciona um plano recorrente a um link de pagamento existente.
- [`hotmart_list_payment_links`](#hotmart_list_payment_links): Lista links de pagamento cadastrados na conta, com filtro opcional por produto ou status.

### `tickets`

- [`hotmart_get_event_info`](#hotmart_get_event_info): Consulta nome, datas em São Paulo, local, lotes e tipos de ingresso de um evento da Hotmart.
- [`hotmart_list_event_participants`](#hotmart_list_event_participants): Lista os participantes de um evento com status do ingresso e emails de participante e comprador mascarados.

### `money` (isolado)

- [`hotmart_generate_billet`](#hotmart_generate_billet): Gera uma nova via de boleto bancário para uma transação, podendo definir nova data de vencimento em São Paulo.
- [`hotmart_negotiate_installments`](#hotmart_negotiate_installments): Gera boleto ou Pix para negociar parcelas atrasadas de uma assinatura, com desconto opcional.
- [`hotmart_reactivate_subscription`](#hotmart_reactivate_subscription): Reativa uma assinatura cancelada ou atrasada exigindo escolha explícita de cobrança imediata (charge).
- [`hotmart_reactivate_subscriptions_batch`](#hotmart_reactivate_subscriptions_batch): Reativa até 20 assinaturas distintas em lote com escolha explícita de cobrança imediata (mostrando o valor individual e total por moeda na prévia quando charge=true).
- [`hotmart_refund_sale`](#hotmart_refund_sale): Solicita o reembolso de uma venda na Hotmart.

### `subscription_cancel` (isolado)

- [`hotmart_cancel_subscription`](#hotmart_cancel_subscription): Cancela uma assinatura individual informando explicitamente na confirmação se o assinante receberá email.
- [`hotmart_cancel_subscriptions_batch`](#hotmart_cancel_subscriptions_batch): Cancela até 20 assinaturas distintas em lote informando nome, plano, status e se cada assinante receberá email na prévia.

## Ferramentas

### `hotmart_get_profile`

Consulta o perfil do usuário autenticado na conta Hotmart selecionada, com nome marcado como conteúdo externo e email mascarado.

**Exemplo de pedido:** "qual conta da Hotmart está autenticada agora?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `User.Me`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |

#### Retorno

Ambiente, apelido da conta e dados básicos do perfil autenticado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `environment` | `string` | Ambiente da conta consultada (sandbox ou production). |
| `profile` | `object` | Identificador, ucode, nome, email mascarado, idioma e fuso horário. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_unauthorized` | Quando as credenciais OAuth ou o token Bearer da conta estiverem inválidos ou expirados. |

### `hotmart_list_accounts`

Lista os apelidos, descrições e ambientes (sandbox ou production) das contas Hotmart configuradas para o usuário atual, sem expor credenciais.

**Exemplo de pedido:** "quais contas da Hotmart estão conectadas aqui?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Objeto com a lista ordenada de contas disponíveis para o usuário autenticado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Contas cadastradas com alias, label e environment. |

### `hotmart_get_student_progress`

Consulta o progresso detalhado aula a aula de um aluno específico em um subdomínio do Hotmart Club.

**Exemplo de pedido:** "quantas aulas o aluno usr_42 já concluiu no Club minhaescola?"

- **Grupo:** `club`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Club.UserLessons`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `subdomain` | `string` | Sim | Subdomínio da área de membros no Hotmart Club (sem https://). (ex.: `minhaescola`) |
| `user_id` | `string` | Sim | Identificador do aluno devolvido por hotmart_list_club_users. (ex.: `usr_42`) |

#### Retorno

Contagem de aulas concluídas sobre o total e lista detalhada por aula.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `completed` | `integer` | Quantidade de aulas marcadas como concluídas. |
| `total` | `integer` | Quantidade total de aulas listadas para o aluno. |
| `items` | `array` | Aulas com módulo, nome, status de conclusão e data em São Paulo. |

### `hotmart_list_club_users`

Lista alunos matriculados em um subdomínio do Hotmart Club com email mascarado, total de acessos e percentual concluído.

**Exemplo de pedido:** "liste os alunos cadastrados no Club minhaescola"

- **Grupo:** `club`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Club.Users`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `email` | `string` | Não | - | Email do aluno para filtrar a busca no Club. (ex.: `aluno@exemplo.com`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `subdomain` | `string` | Sim | - | Subdomínio da área de membros no Hotmart Club (sem https://). (ex.: `minhaescola`) |

#### Retorno

Página de alunos do Club com identificador user_id e progresso geral.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Alunos com user_id, nome, email mascarado e percentual concluído. |

### `hotmart_list_club_modules`

Lista os módulos publicados em um subdomínio do Hotmart Club, com filtro opcional para módulos extras.

**Exemplo de pedido:** "quais módulos existem no Club minhaescola?"

- **Grupo:** `club`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("club")`
- **Métodos do SDK:** `Club.Modules`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `is_extra` | `boolean` | Não | Filtra apenas módulos extras (true) ou apenas módulos principais (false). (ex.: `false`) |
| `subdomain` | `string` | Sim | Subdomínio da área de membros no Hotmart Club (sem https://). (ex.: `minhaescola`) |

#### Retorno

Lista de módulos com identificador, ordem e contagem de páginas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Módulos cadastrados no subdomínio. |

### `hotmart_list_club_pages`

Lista as páginas e aulas dentro de um módulo do Hotmart Club usando a API v2 (padrão) ou v1.

**Exemplo de pedido:** "liste as aulas do módulo mod_1 no Club minhaescola"

- **Grupo:** `club`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("club")`
- **Métodos do SDK:** `Club.Pages`, `Club.PagesV1`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `api_version` | `string` | Não | `v2` (Rota v2 mais recente, com contagem de comentários e mídia); `v1` (Rota legada v1 do Hotmart Club) | `v2` | Versão da rota do Hotmart Club a consultar. (ex.: `v2`) |
| `module_id` | `string` | Sim | - | - | Identificador do módulo obtido em hotmart_list_club_modules. (ex.: `mod_1`) |
| `product_id` | `integer` | Não | mín. `1` | - | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `subdomain` | `string` | Sim | - | - | Subdomínio da área de membros no Hotmart Club (sem https://). (ex.: `minhaescola`) |

#### Retorno

Lista de aulas e páginas do módulo selecionado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Páginas com identificador, nome, tipo e status de publicação. |

### `hotmart_list_coupons`

Lista os cupons de desconto cadastrados para um produto específico, com filtro opcional pelo código do cupom.

**Exemplo de pedido:** "quais cupons existem no produto 123456?"

- **Grupo:** `coupons`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Coupons.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `code` | `string` | Não | - | Código exato do cupom para filtrar a listagem. (ex.: `PROMO20`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Sim | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |

#### Retorno

Lista de cupons com status, taxa de desconto e janela de validade em São Paulo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Cupons encontrados com id, código, desconto e vigência. |

### `hotmart_create_coupon`

Cria um cupom de desconto para um produto que não seja de assinatura, com prévia e confirmação humana.

**Exemplo de pedido:** "crie o cupom PROMO20 com 20% de desconto no produto 123456"

- **Grupo:** `coupons`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("coupons")`
- **Métodos do SDK:** `Coupons.Create`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Create discount coupon
Product: "Curso Go" (id=101, status=ACTIVE)
Code: PROMO20
Discount rate: 0.20
Start date (São Paulo): 2027-01-01
End date (São Paulo): 2027-01-31
Customer email notification: none (no buyer is emailed).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `affiliate` | `string` | Não | - | Identificador opcional do afiliado ao qual o cupom ficará restrito. (ex.: `aff_123`) |
| `code` | `string` | Sim | - | Código textual que o cliente digitará no checkout. (ex.: `PROMO20`) |
| `discount` | `string` | Sim | - | Fração decimal do desconto (por exemplo, 0.20 representa 20%). (ex.: `0.20`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `offer_ids` | `array` | Não | - | Lista opcional de códigos de ofertas onde o cupom será aceito. (ex.: `["of_1"]`) |
| `product_id` | `integer` | Sim | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |

#### Retorno

Dados do cupom recém-criado, com identificador numérico e status ativo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `id` | `integer` | Identificador numérico do cupom criado. |
| `code` | `string` | Código do cupom criado. |

### `hotmart_delete_coupon`

Exclui permanentemente um cupom de desconto pelo coupon_id. Exige permissão delete e confirmação humana.

**Exemplo de pedido:** "exclua o cupom 9988 da Hotmart"

- **Grupo:** `coupons`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("coupons")`
- **Métodos do SDK:** `Coupons.Delete`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Permanently delete coupon
Coupon ID: 90
Customer email notification: none.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `coupon_id` | `integer` | Sim | mín. `1` | Identificador numérico do cupom a excluir. (ex.: `9988`) |

#### Retorno

Confirmação de exclusão do cupom.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `deleted` | `boolean` | Verdadeiro quando a exclusão foi concluída. |

### `hotmart_list_products`

Lista os produtos da conta Hotmart com identificador, ucode, nome, situação, formato e indicação de assinatura.

**Exemplo de pedido:** "quais produtos estão ativos na minha conta Hotmart?"

- **Grupo:** `products`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Products.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `format` | `string` | Não | - | Formato do produto (como ONLINE_COURSE ou EBOOK). (ex.: `ONLINE_COURSE`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `status` | `string` | Não | - | Situação do produto (como ACTIVE, DRAFT ou PAUSED). (ex.: `ACTIVE`) |

#### Retorno

Página de produtos da conta com identificadores para usar nas demais ferramentas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Produtos com id, ucode, nome, status e formato. |

### `hotmart_list_product_offers`

Lista as ofertas configuradas para um produto identificado pelo seu ucode.

**Exemplo de pedido:** "quais ofertas existem no produto prod-ucode-1?"

- **Grupo:** `products`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("products")`
- **Métodos do SDK:** `Products.Offers`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `ucode` | `string` | Sim | - | Código único (ucode) do produto obtido em hotmart_list_products. (ex.: `prod-ucode-1`) |

#### Retorno

Página de ofertas do produto com preço, modo de pagamento e código.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Ofertas do produto. |

### `hotmart_list_product_plans`

Lista os planos de assinatura configurados para um produto identificado pelo seu ucode.

**Exemplo de pedido:** "quais planos recorrentes existem no produto prod-ucode-1?"

- **Grupo:** `products`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("products")`
- **Métodos do SDK:** `Products.Plans`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `ucode` | `string` | Sim | - | Código único (ucode) do produto obtido em hotmart_list_products. (ex.: `prod-ucode-1`) |

#### Retorno

Página de planos recorrentes com periodicidade, período de teste e valor.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Planos configurados para o produto. |

### `hotmart_update_product_email_config`

Ativa ou bloqueia o envio automático de emails transacionais da Hotmart para compradores de um produto.

**Exemplo de pedido:** "bloqueie os emails transacionais do produto 123456"

- **Grupo:** `products`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("products")`
- **Métodos do SDK:** `Products.UpdateConfiguration`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Update product transactional email setting
Product: "Curso Go" (id=101, status=ACTIVE)
Block transactional emails to buyers: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `block_transactional_emails` | `boolean` | Sim | - | Define true para bloquear os emails transacionais da Hotmart ou false para mantê-los ativos. (ex.: `true`) |
| `product_id` | `integer` | Sim | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |

#### Retorno

Confirmação da configuração de email salva para o produto.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `block_transactional_emails` | `boolean` | Estado final do bloqueio de emails transacionais. |

### `hotmart_get_sale_details`

Reúne os dados completos de uma venda pelo código da transação: status, produto, participantes com documento e contato mascarados, detalhamento de taxas e divisão de comissões.

**Exemplo de pedido:** "mostre os detalhes da venda HP1234567890"

- **Grupo:** `sales`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Sales.Commissions`, `Sales.History`, `Sales.PriceDetails`, `Sales.Users`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `transaction` | `string` | Sim | Código da transação de venda na Hotmart. (ex.: `HP1234567890`) |

#### Retorno

Visão consolidada da venda com comprador, participantes mascarados, taxas e comissões.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `transaction` | `string` | Código da transação consultada. |
| `status` | `string` | Situação atual da venda. |
| `participants` | `array` | Participantes da venda com CPF/CNPJ, email e telefone mascarados. |
| `price_details` | `object` | Valor base, total cobrado e taxa da plataforma. |
| `commissions` | `array` | Divisão de comissões por papel e moeda. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `not_found` | Quando nenhuma venda com o código informado for encontrada na conta. |

### `hotmart_list_commissions`

Lista as comissões de vendas com soma exata da página agrupada por moeda, filtrando por período, produto, transação, papel ou situação.

**Exemplo de pedido:** "qual foi minha comissão como produtor nesta semana?"

- **Grupo:** `sales`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Sales.Commissions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `commission_as` | `string` | Não | `PRODUCER` (Produtor principal do produto); `COPRODUCER` (Coprodutor com participação na venda); `AFFILIATE` (Afiliado que indicou a compra) | Papel de comissão na venda. (ex.: `PRODUCER`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |
| `transaction` | `string` | Não | - | Código da transação de venda na Hotmart. (ex.: `HP1234567890`) |
| `transaction_status` | `string` | Não | `APPROVED` (Compra aprovada); `BLOCKED` (Transação bloqueada); `CANCELLED` (Compra cancelada); `CANCELED` (Compra cancelada (grafia alternativa da API)); `CHARGEBACK` (Contestação de pagamento (chargeback)); `COMPLETE` (Compra concluída e prazo de garantia encerrado); `EXPIRED` (Pedido expirado sem pagamento); `NO_FUNDS` (Saldo insuficiente na tentativa de cobrança); `OVERDUE` (Pagamento em atraso); `PARTIALLY_REFUNDED` (Reembolso parcial); `PRE_ORDER` (Pré-venda registrada); `PRINTED_BILLET` (Boleto emitido aguardando pagamento); `PROCESSING_TRANSACTION` (Transação em processamento); `PROTEST` (Disputa ou protesto em aberto); `REFUNDED` (Compra reembolsada); `STARTED` (Checkout iniciado); `UNDER_ANALISYS` (Compra em análise); `WAITING_PAYMENT` (Aguardando confirmação do pagamento) | Situação da transação na Hotmart. (ex.: `APPROVED`) |

#### Retorno

Comissões da página atual, soma exata em page_totals e aviso quando houver mais páginas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Transações e valores de comissão por participante. |
| `page_totals` | `array` | Total exato por moeda apenas dos itens desta página. |
| `complete` | `boolean` | Falso quando ainda existem mais páginas além desta. |

### `hotmart_list_sales`

Lista o histórico de vendas com filtros por período, produto, situação (como REFUNDED para ver quem pediu reembolso), email do comprador, meio de pagamento ou código da transação.

**Exemplo de pedido:** "quem pediu reembolso nos últimos 15 dias?"

- **Grupo:** `sales`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Sales.History`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `buyer_email` | `string` | Não | - | Email do comprador usado como filtro exato na consulta. (ex.: `cliente@exemplo.com`) |
| `commission_as` | `string` | Não | `PRODUCER` (Produtor principal do produto); `COPRODUCER` (Coprodutor com participação na venda); `AFFILIATE` (Afiliado que indicou a compra) | Papel de comissão na venda. (ex.: `PRODUCER`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `payment_type` | `string` | Não | `BILLET` (Boleto bancário); `CREDIT_CARD` (Cartão de crédito); `PIX` (Pagamento instantâneo via Pix); `PAYPAL` (Conta PayPal); `GOOGLE_PAY` (Carteira Google Pay); `APPLE_PAY` (Carteira Apple Pay) | Meio de pagamento utilizado na compra. (ex.: `PIX`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |
| `transaction` | `string` | Não | - | Código da transação de venda na Hotmart. (ex.: `HP1234567890`) |
| `transaction_status` | `string` | Não | `APPROVED` (Compra aprovada); `BLOCKED` (Transação bloqueada); `CANCELLED` (Compra cancelada); `CANCELED` (Compra cancelada (grafia alternativa da API)); `CHARGEBACK` (Contestação de pagamento (chargeback)); `COMPLETE` (Compra concluída e prazo de garantia encerrado); `EXPIRED` (Pedido expirado sem pagamento); `NO_FUNDS` (Saldo insuficiente na tentativa de cobrança); `OVERDUE` (Pagamento em atraso); `PARTIALLY_REFUNDED` (Reembolso parcial); `PRE_ORDER` (Pré-venda registrada); `PRINTED_BILLET` (Boleto emitido aguardando pagamento); `PROCESSING_TRANSACTION` (Transação em processamento); `PROTEST` (Disputa ou protesto em aberto); `REFUNDED` (Compra reembolsada); `STARTED` (Checkout iniciado); `UNDER_ANALISYS` (Compra em análise); `WAITING_PAYMENT` (Aguardando confirmação do pagamento) | Situação da transação na Hotmart. (ex.: `APPROVED`) |

#### Retorno

Página de vendas com nomes marcados como não confiáveis, email mascarado e cursor para a próxima página.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Vendas encontradas com código da transação, status, datas em São Paulo, produto, comprador e valor. |
| `has_more` | `boolean` | Informa se existem mais páginas para continuar a consulta. |
| `next_cursor` | `string` | Token para buscar a próxima página em page_token. |

### `hotmart_sales_summary`

Soma vendas aprovadas e concluídas em um período no fuso de São Paulo (últimos 30 dias por padrão, completando quando só uma data é informada) e separa reembolsos e chargebacks para não inflar a receita.

**Exemplo de pedido:** "quanto eu vendi neste mês na Hotmart?"

- **Grupo:** `sales`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Sales.Summary`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `offer_code` | `string` | Não | - | Código da oferta específica para filtrar o resumo. (ex.: `of_promo2027`) |
| `payment_type` | `string` | Não | `BILLET` (Boleto bancário); `CREDIT_CARD` (Cartão de crédito); `PIX` (Pagamento instantâneo via Pix); `PAYPAL` (Conta PayPal); `GOOGLE_PAY` (Carteira Google Pay); `APPLE_PAY` (Carteira Apple Pay) | Meio de pagamento utilizado na compra. (ex.: `PIX`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |
| `transaction_status` | `string` | Não | `APPROVED` (Compra aprovada); `BLOCKED` (Transação bloqueada); `CANCELLED` (Compra cancelada); `CANCELED` (Compra cancelada (grafia alternativa da API)); `CHARGEBACK` (Contestação de pagamento (chargeback)); `COMPLETE` (Compra concluída e prazo de garantia encerrado); `EXPIRED` (Pedido expirado sem pagamento); `NO_FUNDS` (Saldo insuficiente na tentativa de cobrança); `OVERDUE` (Pagamento em atraso); `PARTIALLY_REFUNDED` (Reembolso parcial); `PRE_ORDER` (Pré-venda registrada); `PRINTED_BILLET` (Boleto emitido aguardando pagamento); `PROCESSING_TRANSACTION` (Transação em processamento); `PROTEST` (Disputa ou protesto em aberto); `REFUNDED` (Compra reembolsada); `STARTED` (Checkout iniciado); `UNDER_ANALISYS` (Compra em análise); `WAITING_PAYMENT` (Aguardando confirmação do pagamento) | Situação da transação na Hotmart. (ex.: `APPROVED`) |

#### Retorno

Totais exatos por moeda sem erro de ponto flutuante, quantidade de vendas e indicador de completude da paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `total_items` | `integer` | Total de vendas contabilizadas nas páginas lidas. |
| `totals` | `array` | Lista com moeda e valor total exato somado. |
| `complete` | `boolean` | Indica se todas as páginas do período foram somadas antes do teto. |

### `hotmart_list_sale_price_details`

Lista o detalhamento de preço base, total cobrado e taxas da Hotmart para vendas filtradas por produto, transação ou período.

**Exemplo de pedido:** "quanto a Hotmart cobrou de taxa na venda HP1234567890?"

- **Grupo:** `sales`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("sales")`
- **Métodos do SDK:** `Sales.PriceDetails`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |
| `transaction` | `string` | Não | - | Código da transação de venda na Hotmart. (ex.: `HP1234567890`) |

#### Retorno

Página de detalhamento financeiro das transações.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Itens com valor base, total, taxa e moeda. |

### `hotmart_list_sale_users`

Lista participantes (compradores, produtores e afiliados) das vendas com email, telefone e CPF/CNPJ mascarados.

**Exemplo de pedido:** "quem participou da venda HP1234567890?"

- **Grupo:** `sales`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("sales")`
- **Métodos do SDK:** `Sales.Users`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `buyer_email` | `string` | Não | - | Email do comprador para filtrar as vendas. (ex.: `cliente@exemplo.com`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |
| `transaction` | `string` | Não | - | Código da transação de venda na Hotmart. (ex.: `HP1234567890`) |

#### Retorno

Página de transações com os participantes mascarados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Transações e lista de participantes com papel e dados mascarados. |

### `hotmart_get_subscription_purchases`

Mostra o histórico completo de ciclos e pagamentos de um assinante pelo subscriber_code.

**Exemplo de pedido:** "quais cobranças o assinante SUB12345 já pagou?"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Subscriptions.Purchases`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `subscriber_code` | `string` | Sim | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Lista cronológica de compras e recorrências vinculadas ao assinante.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Pagamentos recorrentes com transação, ciclo, data de aprovação e valor. |

### `hotmart_list_subscriptions`

Lista assinaturas filtrando por situação (ativas, atrasadas, vencidas ou canceladas), produto, plano, código do assinante, email ou período de adesão.

**Exemplo de pedido:** "quais assinaturas estão atrasadas no meu curso?"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Subscriptions.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `end_date` | `string` | Não | formato `date` | Data final do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-31`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `plan` | `string` | Não | - | Nome exato do plano de assinatura para filtrar. (ex.: `Plano Anual`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `start_date` | `string` | Não | formato `date` | Data inicial do recorte no formato AAAA-MM-DD (fuso America/Sao_Paulo). (ex.: `2027-01-01`) |
| `status` | `string` | Não | `ACTIVE` (Assinatura ativa e em dia); `INACTIVE` (Assinatura inativa); `DELAYED` (Assinatura com cobrança atrasada); `STARTED` (Assinatura iniciada aguardando confirmação); `OVERDUE` (Assinatura vencida em inadimplência); `CANCELLED_BY_CUSTOMER` (Cancelada pelo assinante); `CANCELLED_BY_SELLER` (Cancelada pelo vendedor); `CANCELLED_BY_ADMIN` (Cancelada pela administração da Hotmart); `CANCELED_BY_CUSTOMER` (Cancelada pelo assinante (grafia alternativa da API)); `CANCELED_BY_VENDOR` (Cancelada pelo vendedor (grafia alternativa da API)); `CANCELED_BY_ADMIN` (Cancelada pela administração (grafia alternativa da API)) | Situação da assinatura na Hotmart. (ex.: `DELAYED`) |
| `subscriber_code` | `string` | Não | - | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |
| `subscriber_email` | `string` | Não | - | Email do assinante usado como filtro de busca. (ex.: `assinante@exemplo.com`) |

#### Retorno

Página de assinaturas com dados de plano, próxima cobrança em São Paulo e email mascarado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Assinaturas encontradas com código, status, produto, plano e valor. |
| `has_more` | `boolean` | Indica se há próxima página disponível. |

### `hotmart_subscription_summary`

Resume as assinaturas contando totais agrupados por situação (ativas, atrasadas, vencidas e canceladas) em até 10 páginas, com amostra de itens e aviso quando o recorte excede o limite.

**Exemplo de pedido:** "quantas assinaturas ativas, atrasadas e canceladas tenho no produto 123456?"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Subscriptions.Summary`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `subscriber_code` | `string` | Não | - | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Contagem agrupada por status, total analisado, indicação de complete e amostra de assinaturas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `counts_by_status` | `object` | Mapa com a quantidade de assinaturas em cada situação. |
| `total_subscriptions` | `integer` | Total de assinaturas contabilizadas nas páginas lidas. |
| `complete` | `boolean` | Verdadeiro quando todas as páginas foram contabilizadas. |
| `items` | `array` | Amostra de assinaturas com última recorrência e status. |

### `hotmart_change_subscription_due_day`

Altera o dia mensal de vencimento (1 a 31) de uma assinatura existente mediante confirmação humana.

**Exemplo de pedido:** "mude o dia de vencimento do assinante SUB12345 para o dia 15"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("subscriptions")`
- **Métodos do SDK:** `Subscriptions.ChangeDueDay`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Change subscription due day
Target: subscriber SUB1 ("Maria Silva", plan="Mensal", status=ACTIVE)
New due day: 15
Customer email notification: controlled by Hotmart billing rules.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `due_day` | `integer` | Sim | mín. `1`; máx. `31` | Novo dia do mês para cobrança da assinatura (entre 1 e 31). (ex.: `15`) |
| `subscriber_code` | `string` | Sim | - | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Confirmação do novo dia de vencimento e da próxima data de cobrança.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `due_day` | `integer` | Dia de vencimento gravado. |
| `date_next_charge` | `string` | Próxima data prevista de cobrança em São Paulo. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Quando a rede falhar ou a Hotmart devolver 5xx após o envio; confira com hotmart_list_subscriptions antes de repetir. |

### `hotmart_list_subscription_transactions`

Lista as transações de cobrança vinculadas a assinaturas, filtrando por produto, assinante ou situação.

**Exemplo de pedido:** "liste as cobranças pendentes do assinante SUB12345"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("subscriptions")`
- **Métodos do SDK:** `Subscriptions.Transactions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `subscriber_code` | `string` | Não | - | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |
| `transaction_status` | `string` | Não | `APPROVED` (Compra aprovada); `BLOCKED` (Transação bloqueada); `CANCELLED` (Compra cancelada); `CANCELED` (Compra cancelada (grafia alternativa da API)); `CHARGEBACK` (Contestação de pagamento (chargeback)); `COMPLETE` (Compra concluída e prazo de garantia encerrado); `EXPIRED` (Pedido expirado sem pagamento); `NO_FUNDS` (Saldo insuficiente na tentativa de cobrança); `OVERDUE` (Pagamento em atraso); `PARTIALLY_REFUNDED` (Reembolso parcial); `PRE_ORDER` (Pré-venda registrada); `PRINTED_BILLET` (Boleto emitido aguardando pagamento); `PROCESSING_TRANSACTION` (Transação em processamento); `PROTEST` (Disputa ou protesto em aberto); `REFUNDED` (Compra reembolsada); `STARTED` (Checkout iniciado); `UNDER_ANALISYS` (Compra em análise); `WAITING_PAYMENT` (Aguardando confirmação do pagamento) | Situação da transação na Hotmart. (ex.: `APPROVED`) |

#### Retorno

Página de transações recorrentes de assinaturas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Transações com ciclo de recorrência, status e valor. |

### `hotmart_list_switch_plans`

Lista os planos de destino elegíveis para trocar a assinatura de um assinante em determinado produto.

**Exemplo de pedido:** "para quais planos o assinante SUB12345 pode migrar?"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("subscriptions")`
- **Métodos do SDK:** `Subscriptions.ListSwitchPlans`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `product_id` | `integer` | Sim | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `subscriber_code` | `string` | Sim | - | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Lista de planos elegíveis com offer_key pronta para troca.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `plans` | `array` | Planos disponíveis com nome, offer_key, periodicidade e preço. |

### `hotmart_switch_subscription_plan`

Troca o plano de uma assinatura para outro offer_key elegível mediante confirmação humana.

**Exemplo de pedido:** "troque o assinante SUB12345 para a oferta of_anual"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("subscriptions")`
- **Métodos do SDK:** `Subscriptions.SwitchPlan`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Switch subscription plan
Target: subscriber SUB1 ("Maria Silva", plan="Mensal", status=ACTIVE)
Destination offer_key: of_annual
Customer email notification: Hotmart notifies the subscriber about the plan change.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `offer_key` | `string` | Sim | Chave da oferta de destino obtida em hotmart_list_switch_plans. (ex.: `of_anual`) |
| `subscriber_code` | `string` | Sim | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Novo offer_key e situação atualizada da assinatura.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `offer_key` | `string` | Chave do novo plano aplicado. |
| `status` | `string` | Situação da assinatura após a troca. |

### `hotmart_create_payment_link`

Cria um novo link de pagamento avulso com nome, valor, moeda e meios de pagamento aceitos.

**Exemplo de pedido:** "crie um link de pagamento de R$ 197,00 chamado Mentoria Individual"

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.Create`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Create payment link
Name: "Mentoria VIP"
Price: BRL 197.00
Payment types: PIX
Max installments: 6
Customer email notification: none (only generates a link).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `currency` | `string` | Sim | - | Código ISO da moeda da cobrança (por exemplo, BRL ou USD). (ex.: `BRL`) |
| `description` | `string` | Não | - | Texto descritivo opcional exibido ao comprador. (ex.: `Sessão de 1 hora`) |
| `max_installments` | `integer` | Não | mín. `1`; máx. `12` | Número máximo opcional de parcelas no cartão de crédito. (ex.: `12`) |
| `name` | `string` | Sim | - | Título exibido no checkout do link de pagamento. (ex.: `Mentoria Individual`) |
| `payment_types` | `array` | Não | - | Lista opcional de meios aceitos (CREDIT_CARD, PIX, BILLET). (ex.: `["PIX","CREDIT_CARD"]`) |
| `value` | `string` | Sim | - | Valor monetário decimal positivo com até duas casas decimais. (ex.: `197.00`) |

#### Retorno

Link criado com ucode e endereço público do checkout.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `ucode` | `string` | Identificador único do link criado. |
| `url` | `string` | URL do checkout pronta para compartilhamento. |

### `hotmart_create_payment_link_offer`

Adiciona uma nova oferta de pagamento avulso a um link de pagamento existente.

**Exemplo de pedido:** "adicione uma oferta promocional de R$ 147,00 ao link pl_abc"

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.CreateOffer`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Create additional payment link offer
Payment link UCode: pl_abc
Name: "Oferta Flash"
Price: BRL 147.00
Customer email notification: none.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `currency` | `string` | Sim | Código ISO da moeda da cobrança (por exemplo, BRL ou USD). (ex.: `BRL`) |
| `description` | `string` | Não | Descrição opcional da oferta. (ex.: `Válida até sexta`) |
| `name` | `string` | Sim | Nome da nova oferta. (ex.: `Oferta Relâmpago`) |
| `payment_link_ucode` | `string` | Sim | Código ucode do link de pagamento pai. (ex.: `pl_abc`) |
| `value` | `string` | Sim | Valor monetário decimal positivo com até duas casas decimais. (ex.: `197.00`) |

#### Retorno

Código da oferta criada e endereço do checkout.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `offer_code` | `string` | Código gerado para a oferta. |
| `url` | `string` | Endereço do checkout desta oferta. |

### `hotmart_create_payment_link_plan`

Adiciona um plano recorrente a um link de pagamento existente.

**Exemplo de pedido:** "crie um plano mensal de R$ 99,00 no link pl_abc"

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.CreatePlan`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Create recurring payment link plan
Payment link UCode: pl_abc
Name: "Plano Mensal"
Periodicity: MONTHLY
Price: BRL 99.00
Trial days: 7
Customer email notification: none.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `currency` | `string` | Sim | - | Código ISO da moeda da cobrança (por exemplo, BRL ou USD). (ex.: `BRL`) |
| `name` | `string` | Sim | - | Nome do plano recorrente. (ex.: `Plano Mensal`) |
| `payment_link_ucode` | `string` | Sim | - | Código ucode do link de pagamento pai. (ex.: `pl_abc`) |
| `periodicity` | `string` | Sim | - | Periodicidade de cobrança (como MONTHLY ou YEARLY). (ex.: `MONTHLY`) |
| `trial_period` | `integer` | Não | mín. `0`; máx. `365` | Dias opcionais de período gratuito inicial. (ex.: `7`) |
| `value` | `string` | Sim | - | Valor monetário decimal positivo com até duas casas decimais. (ex.: `197.00`) |

#### Retorno

Código do plano criado, periodicidade e endereço do checkout.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `plan_code` | `string` | Código gerado para o plano. |
| `url` | `string` | Endereço do checkout do plano. |

### `hotmart_list_payment_links`

Lista links de pagamento cadastrados na conta, com filtro opcional por produto ou status.

**Exemplo de pedido:** "quais links de pagamento estão ativos na Hotmart?"

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `product_id` | `integer` | Não | mín. `1` | Identificador numérico do produto na Hotmart. (ex.: `123456`) |
| `status` | `string` | Não | - | Situação do link de pagamento para filtrar. (ex.: `ACTIVE`) |

#### Retorno

Página de links de pagamento com URL sanitizada e preço.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Links de pagamento com ucode, nome, URL e valor. |

### `hotmart_get_event_info`

Consulta nome, datas em São Paulo, local, lotes e tipos de ingresso de um evento da Hotmart.

**Exemplo de pedido:** "mostre os dados e lotes do evento 77001"

- **Grupo:** `tickets`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("tickets")`
- **Métodos do SDK:** `Tickets.EventInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `event_id` | `integer` | Sim | mín. `1` | Identificador numérico do evento na Hotmart. (ex.: `77001`) |

#### Retorno

Metadados completos do evento, lotes e tipos de ingresso.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `name` | `object` | Nome do evento marcado como conteúdo externo. |
| `lots` | `array` | Lotes de ingressos configurados. |

### `hotmart_list_event_participants`

Lista os participantes de um evento com status do ingresso e emails de participante e comprador mascarados.

**Exemplo de pedido:** "liste os participantes confirmados do evento 77001"

- **Grupo:** `tickets`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("tickets")`
- **Métodos do SDK:** `Tickets.Participants`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `event_id` | `integer` | Sim | mín. `1` | Identificador numérico do evento na Hotmart. (ex.: `77001`) |
| `max_results` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | - | Cursor de paginação devolvido em next_cursor na chamada anterior. (ex.: `eyJwYWdlIjoyfQ==`) |
| `ticket_status` | `string` | Não | - | Situação do ingresso para filtrar a listagem. (ex.: `CONFIRMED`) |

#### Retorno

Página de participantes com e-ticket, lote, tipo de ingresso e emails mascarados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Participantes encontrados para o evento. |

### `hotmart_generate_billet`

Gera uma nova via de boleto bancário para uma transação, podendo definir nova data de vencimento em São Paulo. Pertence ao grupo isolado money.

**Exemplo de pedido:** "gere um novo boleto para a venda HP1234567890 vencendo em 2027-02-10"

- **Grupo:** `money` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithMoney()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("money")`
- **Métodos do SDK:** `Sales.GenerateBillet`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Generate bank slip (boleto)
Target: transaction HP_BILLET1 (product="Curso Go", buyer="Maria Silva", amount=BRL 197.00, status=WAITING_PAYMENT)
Due date (São Paulo): 2027-02-10
Customer email notification: Hotmart may notify the buyer with the new billet.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `due_date` | `string` | Não | formato `date` | Nova data opcional de vencimento do boleto no formato AAAA-MM-DD (fuso de São Paulo). (ex.: `2027-02-10`) |
| `transaction` | `string` | Sim | - | Código da transação de venda na Hotmart. (ex.: `HP1234567890`) |

#### Retorno

Endereço do boleto, linha digitável e data de vencimento.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `billet_url` | `string` | URL sanitizada para visualizar o boleto. |
| `billet_barcode` | `string` | Linha digitável para pagamento. |

### `hotmart_negotiate_installments`

Gera boleto ou Pix para negociar parcelas atrasadas de uma assinatura, com desconto opcional. Pertence ao grupo isolado money.

**Exemplo de pedido:** "negocie as parcelas 2 e 3 da assinatura 55001 via Pix"

- **Grupo:** `money` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithMoney()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("money")`
- **Métodos do SDK:** `Negotiate.Generate`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Negotiate overdue subscription installments
Target: subscription #501 / subscriber SUB501 ("Carlos Souza", plan="Mensal", status=DELAYED)
Subscription ID: 501
Recurrencies: [2 3]
Payment type: PIX
Discount type: PERCENTAGE
Discount value: 10.00
Customer email notification: generates a new payment instrument for the subscriber.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `discount_type` | `string` | Não | - | Tipo opcional de desconto na negociação (PERCENTAGE ou FIXED). (ex.: `PERCENTAGE`) |
| `discount_value` | `string` | Não | - | Valor decimal opcional do desconto aplicado. (ex.: `10.00`) |
| `payment_type` | `string` | Sim | `BILLET` (Gera boleto bancário para pagamento); `PIX` (Gera código Pix copia e cola) | Meio de pagamento gerado para quitação das parcelas negociadas. (ex.: `PIX`) |
| `recurrencies` | `array` | Sim | mín. `1` | Lista com os números das recorrências atrasadas que entram na negociação. (ex.: `[2, 3]`) |
| `subscription_id` | `integer` | Sim | mín. `1` | Identificador numérico da assinatura com parcelas em atraso. (ex.: `55001`) |

#### Retorno

Dados da cobrança negociada (boleto ou Pix), valor total e vencimento.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `transaction` | `string` | Código da transação gerada na negociação. |
| `amount` | `string` | Valor total negociado. |

### `hotmart_reactivate_subscription`

Reativa uma assinatura cancelada ou atrasada exigindo escolha explícita de cobrança imediata (charge). Envia email ao assinante; pertence ao grupo isolado money.

**Exemplo de pedido:** "reative a assinatura SUB12345 sem cobrar agora"

- **Grupo:** `money` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithMoney()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("money")`
- **Métodos do SDK:** `Subscriptions.Reactivate`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Reactivate subscription
Target: subscriber SUB_CANCEL1 ("Maria Silva", plan="Mensal", status=CANCELLED_BY_SELLER)
Immediate charge: true
Immediate charge amount: BRL 99.00
Customer email notification: YES, Hotmart emails the subscriber with reactivation details.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `charge` | `boolean` | Sim | Obrigatório: true dispara cobrança imediata ao reativar; false apenas envia o link de reativação sem cobrar na hora. (ex.: `false`) |
| `subscriber_code` | `string` | Sim | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Código do assinante e situação atualizada da assinatura.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `status` | `string` | Situação retornada após a reativação. |

### `hotmart_reactivate_subscriptions_batch`

Reativa até 20 assinaturas distintas em lote com escolha explícita de cobrança imediata (mostrando o valor individual e total por moeda na prévia quando charge=true). Exige bulk_write, grupo isolado money e confirmação humana.

**Exemplo de pedido:** "reative em lote as assinaturas SUB1 e SUB2 sem cobrança imediata"

- **Grupo:** `money` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `bulk_write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithMoney()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("money")`
- **Métodos do SDK:** `Subscriptions.ReactivateBatch`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
BATCH REACTIVATE SUBSCRIPTIONS (2 subscribers)
- subscriber SUB_CANCEL1 ("Maria Silva", plan="Mensal", status=CANCELLED_BY_SELLER) | charge: BRL 99.00
- subscriber SUB_CANCEL2 ("Maria Silva", plan="Mensal", status=CANCELLED_BY_SELLER) | charge: BRL 99.00
Immediate charge: true
Total immediate charge by currency: BRL 198.00
Customer email notification: YES, Hotmart emails each reactivated subscriber.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `charge` | `boolean` | Sim | - | Obrigatório: define se a reativação em lote dispara cobrança imediata. (ex.: `false`) |
| `subscriber_codes` | `array` | Sim | mín. `1`; máx. `20` | Lista com 1 a 20 códigos distintos de assinantes a reativar. (ex.: `["SUB1","SUB2"]`) |

#### Retorno

Resultado separado por assinante entre sucessos e falhas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `success_subscriptions` | `array` | Assinaturas reativadas com sucesso. |
| `fail_subscriptions` | `array` | Assinaturas que falharam com motivo individual. |

### `hotmart_refund_sale`

Solicita o reembolso de uma venda na Hotmart. Devolve dinheiro ao comprador e envia email de confirmação; exige grupo isolado money e confirmação humana.

**Exemplo de pedido:** "reembolse a venda HP1234567890"

- **Grupo:** `money` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithMoney()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("money")`
- **Métodos do SDK:** `Sales.Refund`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
REFUND SALE (money out)
Target: transaction HP100 (product="Curso Go", buyer="Maria Silva", amount=BRL 197.00, status=APPROVED)
Customer email notification: YES, Hotmart will email the buyer about the refund.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `transaction_code` | `string` | Sim | Código da transação a reembolsar. (ex.: `HP1234567890`) |

#### Retorno

Transação e situação atualizada após o pedido de reembolso.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `transaction` | `string` | Código da transação reembolsada. |
| `status` | `string` | Novo status retornado pela Hotmart. |

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `uncertain_outcome` | Em falha de rede, prazo ou 5xx após o envio; confira com hotmart_get_sale_details antes de repetir. |

### `hotmart_cancel_subscription`

Cancela uma assinatura individual informando explicitamente na confirmação se o assinante receberá email. Pertence ao grupo isolado subscription_cancel.

**Exemplo de pedido:** "cancele a assinatura SUB12345 enviando email de confirmação"

- **Grupo:** `subscription_cancel` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithSubscriptionCancel()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("subscription_cancel")`
- **Métodos do SDK:** `Subscriptions.Cancel`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
Cancel subscription
Target: subscriber SUB1 ("Maria Silva", plan="Mensal", status=ACTIVE)
Send cancellation email to subscriber: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `send_mail` | `boolean` | Sim | Define se a Hotmart envia email de cancelamento ao assinante (true ou false). (ex.: `true`) |
| `subscriber_code` | `string` | Sim | Código identificador do assinante na Hotmart. (ex.: `SUB12345`) |

#### Retorno

Código do assinante e situação cancelada retornada pela Hotmart.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `status` | `string` | Situação final da assinatura após o cancelamento. |

### `hotmart_cancel_subscriptions_batch`

Cancela até 20 assinaturas distintas em lote informando nome, plano, status e se cada assinante receberá email na prévia. Exige bulk_write e grupo isolado subscription_cancel.

**Exemplo de pedido:** "cancele em lote as assinaturas SUB1 e SUB2 sem enviar email"

- **Grupo:** `subscription_cancel` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `bulk_write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `hotmartmcp.WithSubscriptionCancel()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("subscription_cancel")`
- **Métodos do SDK:** `Subscriptions.CancelBatch`

#### Exemplo de prévia de confirmação

```text
Environment: sandbox | Account: principal
BATCH CANCEL SUBSCRIPTIONS (2 subscribers)
- subscriber SUB1 ("Maria Silva", plan="Mensal", status=ACTIVE)
- subscriber SUB2 ("Maria Silva", plan="Mensal", status=ACTIVE)
Send cancellation email to subscribers: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Hotmart cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `principal`) |
| `send_mail` | `boolean` | Sim | - | Define se a Hotmart envia email de cancelamento para cada assinante. (ex.: `false`) |
| `subscriber_codes` | `array` | Sim | mín. `1`; máx. `20` | Lista com 1 a 20 códigos distintos de assinantes a cancelar. (ex.: `["SUB1","SUB2"]`) |

#### Retorno

Resultado separado por assinante entre sucessos e falhas.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `success_subscriptions` | `array` | Assinaturas canceladas com sucesso. |
| `fail_subscriptions` | `array` | Assinaturas que não puderam ser canceladas, com o motivo. |

