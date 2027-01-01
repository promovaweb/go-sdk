# Ferramentas do servidor MCP do Asaas

Servidor MCP em Go para conectar assistentes de IA à sua conta Asaas, começando em modo somente leitura, exigindo confirmação humana com prévia em alterações e isolando operações de saída de dinheiro no grupo money_out.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | Ligado no perfil padrão. | Lista as contas Asaas cadastradas no servidor MCP (apelido, rótulo e ambiente sandbox ou produção). Vem ligado por padrão. |
| `customers` | Não | Sim | Leitura ligada no perfil padrão; cadastro e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("customers")`. | Consulta, cadastro, alteração, remoção, restauração e regras de notificação de clientes. Leitura vem ligada por padrão; escrita e exclusão exigem permissão e confirmação humana. |
| `finance` | Não | Sim | Leitura ligada no perfil padrão; demais consultas com `sdkmcp.WithGroups("finance")`. | Saldo disponível, extrato financeiro, estatísticas de cobranças, resumo gerencial e consulta de transferências e splits. Leitura vem ligada por padrão. |
| `installments` | Não | Sim | Leitura ligada no perfil padrão; criação e remoção com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("installments")`. | Consulta, criação e remoção de parcelamentos. Estorno de parcelamento fica no grupo isolado money_out. |
| `payments` | Não | Sim | Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`. | Consulta, criação, alteração, remoção, restauração, captura, baixa em dinheiro, simulação, splits e limites de cobranças. Leitura vem ligada por padrão; operações de escrita exigem permissão e confirmação humana. |
| `subscriptions` | Não | Sim | Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`. | Consulta, criação, alteração, remoção e regras de nota fiscal automática de assinaturas recorrentes. Leitura vem ligada por padrão. |
| `account` | Não | Não | `sdkmcp.WithGroups("account")` | Consulta segura de dados comerciais, número de conta, taxas, status e personalização de fatura, sem expor chaves nem walletId. Grupo opcional. |
| `anticipations` | Não | Não | `sdkmcp.WithGroups("anticipations")` | Consulta, simulação, limites e configuração de antecipação de recebíveis. A solicitação real fica no grupo isolado money_out. |
| `bills` | Não | Não | `sdkmcp.WithGroups("bills")` | Consulta e simulação de pagamentos de boletos e contas. O pagamento real fica no grupo isolado money_out. |
| `chargebacks` | Não | Não | `sdkmcp.WithGroups("chargebacks")` | Consulta de contestações de cartão (chargebacks) na conta. Grupo opcional. |
| `checkouts` | Não | Não | `sdkmcp.WithGroups("checkouts")` e `sdkmcp.AllowWrite()` | Criação e cancelamento de sessões de checkout hospedado no Asaas. Grupo opcional. |
| `credit_bureau` | Não | Não | `sdkmcp.WithGroups("credit_bureau")` | Consulta e emissão de relatórios de crédito Serasa (a emissão cobra tarifa na conta). Grupo opcional. |
| `dunnings` | Não | Não | `sdkmcp.WithGroups("dunnings")` | Consulta, simulação, histórico e cancelamento de negativações de cobranças vencidas. Grupo opcional. |
| `fiscal` | Não | Não | `sdkmcp.WithGroups("fiscal")` | Consulta de configurações fiscais da conta, tabelas de serviços municipais, NBS e códigos tributários, além de preferências fiscais. Grupo opcional. |
| `integrations` | Não | Não | `sdkmcp.WithGroups("integrations")` | Consulta, criação, alteração, remoção e destravamento de fila (backoff) de webhooks na conta. Grupo opcional. |
| `invoices` | Não | Não | `sdkmcp.WithGroups("invoices")` | Consulta, agendamento, alteração, emissão na prefeitura e cancelamento de notas fiscais de serviço. Grupo opcional. |
| `mobile_recharges` | Não | Não | `sdkmcp.WithGroups("mobile_recharges")` | Consulta de recargas de celular e valores por operadora. A recarga real fica no grupo isolado money_out. |
| `payment_links` | Não | Não | `sdkmcp.WithGroups("payment_links")` | Consulta, criação, alteração, remoção e restauração de links de pagamento hospedados. Grupo opcional. |
| `pix` | Não | Não | `sdkmcp.WithGroups("pix")` | Chaves Pix, consulta DICT, QR Codes estáticos, extrato Pix, Pix Automático e Pix Recorrente. O pagamento de QR Code fica em money_out. |
| `sandbox` | Não | Não | `sdkmcp.WithGroups("sandbox")` e conta registrada no ambiente sandbox. | Simulações exclusivas do ambiente de testes (Sandbox): confirmar pagamento, forçar vencimento, chargeback e estorno. Recusado em contas de produção. |
| `money_out` | Sim | Não | Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos). | Grupo isolado para todas as operações que movimentam saída de dinheiro (transferências Pix/TED, pagamento de QR Code Pix, boletos, recargas, antecipações e estornos). Nunca vem ligado por padrão: exige WithMoneyOut(), permissão de escrita e confirmação humana em cada chamada. |

## Sumário

### `accounts` (perfil padrão)

- [`asaas_list_accounts`](#asaas_list_accounts): Lista as contas Asaas configuradas para o usuário atual no servidor MCP, mostrando nome (apelido), rótulo e se é sandbox ou produção.

### `customers` (perfil padrão)

- [`asaas_get_customer`](#asaas_get_customer): Consulta os dados completos de um único cliente (incluindo CPF/CNPJ sem máscara) e, se solicitado, traz também as cobranças recentes e as regras de notificação dele.
- [`asaas_list_customers`](#asaas_list_customers): Busca e lista clientes cadastrados no Asaas.
- [`asaas_create_customer`](#asaas_create_customer): Cadastra um novo cliente no Asaas.
- [`asaas_delete_customer`](#asaas_delete_customer): Marca um cliente como removido na conta (exclusão lógica).
- [`asaas_restore_customer`](#asaas_restore_customer): Restaura um cliente que havia sido removido anteriormente.
- [`asaas_update_customer`](#asaas_update_customer): Altera dados de um cliente já existente.
- [`asaas_update_notifications`](#asaas_update_notifications): Altera uma regra específica de notificação (por notification_id) ou atualiza em lote as regras de um cliente.

### `finance` (perfil padrão)

- [`asaas_financial_summary`](#asaas_financial_summary): Monta um resumo financeiro completo para gestão no fuso de São Paulo: saldo atual, recebimentos do período separados entre liquidados no Asaas (RECEIVED), baixados em dinheiro fora do Asaas (RECEIVED_IN_CASH) e confirmados aguardando crédito (CONFIRMED), mais pendentes e vencidas no período e o total geral vencido.
- [`asaas_get_balance`](#asaas_get_balance): Consulta o saldo atual disponível em reais na conta Asaas.
- [`asaas_list_transactions`](#asaas_list_transactions): Lista os lançamentos do extrato financeiro da conta no período escolhido (padrão: mês atual no fuso de São Paulo), somando entradas, saídas e saldo líquido com precisão exata.
- [`asaas_list_transfers`](#asaas_list_transfers): Lista transferências da conta ou consulta uma transferência específica por transfer_id, somando os valores com precisão exata e ocultando walletId.
- [`asaas_payment_statistics`](#asaas_payment_statistics): Consulta quantidade, valor bruto e valor líquido consolidados das cobranças.
- [`asaas_get_split_statistics`](#asaas_get_split_statistics): Consulta os valores totais consolidados de repasses (splits) pendentes a receber e a pagar na conta.

### `installments` (perfil padrão)

- [`asaas_list_installments`](#asaas_list_installments): Lista parcelamentos da conta ou consulta os detalhes de um parcelamento específico por installment_id, podendo incluir todas as parcelas dele.
- [`asaas_create_installment`](#asaas_create_installment): Cria um novo parcelamento para um cliente.
- [`asaas_delete_installment`](#asaas_delete_installment): Remove um parcelamento inteiro (payments_only: false) ou cancela apenas as parcelas ainda não pagas dele (payments_only: true).

### `payments` (perfil padrão)

- [`asaas_get_payment`](#asaas_get_payment): Consulta os detalhes completos de uma cobrança pelo código dela, podendo incluir status ao vivo, dados de cobrança, visualizações, código Pix Copia e Cola ou linha digitável do boleto.
- [`asaas_list_payments`](#asaas_list_payments): Lista cobranças com filtros ou atalhos práticos de negócio (vencidas, vencendo hoje, vencendo esta semana ou recebidas este mês, calculados no fuso de São Paulo).
- [`asaas_capture_payment`](#asaas_capture_payment): Captura uma cobrança de cartão previamente pré-autorizada.
- [`asaas_create_payment`](#asaas_create_payment): Cria uma nova cobrança (Pix, boleto, cartão via link hospedado ou escolha do cliente).
- [`asaas_delete_payment`](#asaas_delete_payment): Remove uma cobrança (exclusão lógica).
- [`asaas_get_payment_config`](#asaas_get_payment_config): Consulta limites diários de criação de cobranças ou a configuração de pré-autorização de cartão de crédito da conta.
- [`asaas_get_payment_details`](#asaas_get_payment_details): Consulta detalhes complementares de uma cobrança: histórico de estornos ou restrições.
- [`asaas_list_splits`](#asaas_list_splits): Lista ou consulta detalhes de repasses (splits) pagos ou recebidos pela conta.
- [`asaas_receive_payment_in_cash`](#asaas_receive_payment_in_cash): Marca uma cobrança como paga em dinheiro (recebida fora do Asaas).
- [`asaas_restore_payment`](#asaas_restore_payment): Restaura uma cobrança que havia sido removida anteriormente.
- [`asaas_simulate_payment`](#asaas_simulate_payment): Simula as taxas do Asaas e o valor líquido para uma venda sem criar nenhuma cobrança real.
- [`asaas_undo_receive_in_cash`](#asaas_undo_receive_in_cash): Desfaz a confirmação de recebimento em dinheiro de uma cobrança, devolvendo-a ao estado em aberto.
- [`asaas_update_card_pre_auth`](#asaas_update_card_pre_auth): Altera a quantidade de dias até a expiração de pré-autorizações de cartão de crédito na conta.
- [`asaas_update_payment`](#asaas_update_payment): Altera valor, vencimento, forma de pagamento, descrição ou referência de uma cobrança existente.

### `subscriptions` (perfil padrão)

- [`asaas_get_subscription`](#asaas_get_subscription): Consulta os detalhes completos de uma assinatura específica, podendo incluir as cobranças já geradas ou as notas fiscais vinculadas.
- [`asaas_list_subscriptions`](#asaas_list_subscriptions): Lista assinaturas recorrentes com filtros opcionais por status, cliente ou meio de pagamento, somando os valores recorrentes com precisão exata e avisando quando existem mais páginas.
- [`asaas_create_subscription`](#asaas_create_subscription): Cria uma assinatura recorrente para um cliente.
- [`asaas_delete_subscription`](#asaas_delete_subscription): Remove definitivamente uma assinatura recorrente, parando de gerar novas cobranças futuras.
- [`asaas_delete_subscription_invoice_settings`](#asaas_delete_subscription_invoice_settings): Remove a emissão automática de notas fiscais de uma assinatura.
- [`asaas_get_subscription_invoice_settings`](#asaas_get_subscription_invoice_settings): Consulta a regra de emissão automática de nota fiscal configurada em uma assinatura.
- [`asaas_save_subscription_invoice_settings`](#asaas_save_subscription_invoice_settings): Cria (mode=create) ou atualiza (mode=update) a emissão automática de notas fiscais em uma assinatura.
- [`asaas_update_subscription`](#asaas_update_subscription): Altera status, valor, ciclo, vencimento, meio de pagamento ou descrição de uma assinatura existente, preservando campos omitidos.

### `account`

- [`asaas_get_account_info`](#asaas_get_account_info): Consulta informações seguras da conta autenticada (dados comerciais, personalização de fatura, agência e conta, tabela de taxas, status cadastral ou BC Protege+).

### `anticipations`

- [`asaas_anticipations_info`](#asaas_anticipations_info): Consulta antecipações de recebíveis: listagem, detalhe, simulação de taxas, limites disponíveis ou configuração de antecipação automática.
- [`asaas_update_anticipation_config`](#asaas_update_anticipation_config): Liga ou desliga a antecipação automática de cobranças no cartão de crédito.

### `bills`

- [`asaas_bills_info`](#asaas_bills_info): Lista pagamentos de boletos e contas, consulta um pagamento específico por bill_id ou simula a linha digitável de um boleto antes de pagar.

### `chargebacks`

- [`asaas_list_chargebacks`](#asaas_list_chargebacks): Lista contestações de cartão (chargebacks) da conta ou consulta a contestação de uma cobrança específica por payment_id.

### `checkouts`

- [`asaas_cancel_checkout`](#asaas_cancel_checkout): Cancela uma sessão de checkout ativa para impedir novos pagamentos por ela.
- [`asaas_create_checkout`](#asaas_create_checkout): Cria uma sessão de checkout hospedado no Asaas.

### `credit_bureau`

- [`asaas_create_credit_bureau_report`](#asaas_create_credit_bureau_report): Solicita uma nova consulta de crédito no Serasa para um cliente ou CPF/CNPJ.
- [`asaas_list_credit_bureau_reports`](#asaas_list_credit_bureau_reports): Lista relatórios de consulta de crédito Serasa já emitidos na conta ou consulta um relatório específico por report_id.

### `dunnings`

- [`asaas_cancel_dunning`](#asaas_cancel_dunning): Cancela uma negativação ativa pelo código dela.
- [`asaas_dunnings_info`](#asaas_dunnings_info): Consulta negativações de cobranças vencidas: listagem, detalhe, simulação de taxas, cobranças elegíveis, histórico ou pagamentos parciais.

### `fiscal`

- [`asaas_fiscal_info`](#asaas_fiscal_info): Consulta a configuração fiscal da conta e as tabelas oficiais de serviços municipais, NBS e códigos tributários.
- [`asaas_update_fiscal_preferences`](#asaas_update_fiscal_preferences): Liga ou desliga o Portal Nacional de NFSe (kind=national_portal) ou altera as observações padrão das notas fiscais (kind=preferences).

### `integrations`

- [`asaas_create_webhook`](#asaas_create_webhook): Cria um novo webhook na conta para enviar eventos HTTP ao seu servidor.
- [`asaas_delete_webhook`](#asaas_delete_webhook): Remove definitivamente uma configuração de webhook da conta.
- [`asaas_list_webhooks`](#asaas_list_webhooks): Lista os webhooks cadastrados na conta ou consulta um webhook específico.
- [`asaas_remove_webhook_backoff`](#asaas_remove_webhook_backoff): Remove a penalidade de atraso (backoff) de um webhook para retomar entregas normais após corrigir falhas no servidor destino.
- [`asaas_update_webhook`](#asaas_update_webhook): Altera nome, URL, status ativo, fila pausada ou eventos de um webhook existente, preservando campos omitidos.

### `invoices`

- [`asaas_authorize_invoice`](#asaas_authorize_invoice): Emite imediatamente na prefeitura uma nota fiscal que estava agendada.
- [`asaas_cancel_invoice`](#asaas_cancel_invoice): Cancela uma nota fiscal na prefeitura (ou apenas no Asaas quando cancel_only_on_asaas for true).
- [`asaas_create_invoice`](#asaas_create_invoice): Agenda uma nota fiscal de serviço (NFSe) para uma cobrança, parcelamento ou cliente.
- [`asaas_list_invoices`](#asaas_list_invoices): Lista notas fiscais de serviço da conta ou consulta uma nota específica por invoice_id.
- [`asaas_update_invoice`](#asaas_update_invoice): Altera descrição, observações, valor ou data de emissão de uma nota fiscal ainda agendada.

### `mobile_recharges`

- [`asaas_mobile_recharges_info`](#asaas_mobile_recharges_info): Lista recargas de celular feitas na conta, consulta uma recarga por recharge_id ou descobre a operadora e valores disponíveis para um número de celular.

### `payment_links`

- [`asaas_create_payment_link`](#asaas_create_payment_link): Cria um novo link de pagamento público hospedado no Asaas para compartilhar com clientes.
- [`asaas_delete_payment_link`](#asaas_delete_payment_link): Remove um link de pagamento (exclusão lógica, recuperável com asaas_restore_payment_link) ou remove permanentemente uma imagem dele quando image_id é informado.
- [`asaas_list_payment_links`](#asaas_list_payment_links): Lista links de pagamento da conta, consulta um link específico por payment_link_id ou lista as imagens dele.
- [`asaas_restore_payment_link`](#asaas_restore_payment_link): Restaura um link de pagamento removido anteriormente.
- [`asaas_update_payment_link`](#asaas_update_payment_link): Altera nome, descrição, valor ou status ativo de um link de pagamento (preservando campos omitidos), ou define qual imagem é a principal.

### `pix`

- [`asaas_cancel_pix_recurring`](#asaas_cancel_pix_recurring): Cancela toda a recorrência de um Pix Recorrente (recurring_id) ou apenas uma parcela agendada (item_id).
- [`asaas_create_pix_key`](#asaas_create_pix_key): Cria uma nova chave Pix na conta Asaas (normalmente chave aleatória EVP).
- [`asaas_create_pix_qr_code`](#asaas_create_pix_qr_code): Cria um QR Code Pix estático para receber pagamentos vinculados a uma chave Pix da conta.
- [`asaas_delete_pix_resource`](#asaas_delete_pix_resource): Remove uma chave Pix (kind=key), remove um QR Code estático (kind=static_qr) ou cancela uma transação Pix agendada (kind=transaction).
- [`asaas_list_pix_transactions`](#asaas_list_pix_transactions): Lista transações Pix da conta (entradas, saídas e devoluções) ou consulta uma transação específica por transaction_id.
- [`asaas_manage_pix_automatic`](#asaas_manage_pix_automatic): Cria ou cancela uma autorização de Pix Automático, ou agenda nova tentativa para uma instrução de pagamento recusada.
- [`asaas_pix_automatic_info`](#asaas_pix_automatic_info): Consulta autorizações e instruções de pagamento do Pix Automático.
- [`asaas_pix_info`](#asaas_pix_info): Consulta informações de Pix: chaves da conta, detalhe de uma chave, consulta de chave externa no DICT, cota de consultas (token bucket) ou decodificação de código Pix Copia e Cola.
- [`asaas_pix_recurring_info`](#asaas_pix_recurring_info): Lista agendamentos de Pix Recorrente, consulta um agendamento por recurring_id ou lista suas parcelas agendadas.

### `sandbox`

- [`asaas_sandbox_simulate`](#asaas_sandbox_simulate): Executa uma simulação de teste sobre uma cobrança exclusivamente no ambiente Sandbox (confirmar pagamento, forçar vencimento, simular chargeback/disputa ou confirmar/falhar estorno).

### `money_out` (isolado)

- [`asaas_cancel_anticipation`](#asaas_cancel_anticipation): Cancela uma antecipação de recebíveis ainda pendente ou agendada.
- [`asaas_cancel_bill`](#asaas_cancel_bill): Cancela um pagamento de boleto ainda pendente ou agendado.
- [`asaas_cancel_mobile_recharge`](#asaas_cancel_mobile_recharge): Cancela uma recarga de celular ainda pendente.
- [`asaas_cancel_transfer`](#asaas_cancel_transfer): Cancela uma transferência pendente ou agendada antes de ser enviada ao banco.
- [`asaas_create_anticipation`](#asaas_create_anticipation): Solicita a antecipação de recebíveis de uma cobrança ou parcelamento.
- [`asaas_create_mobile_recharge`](#asaas_create_mobile_recharge): Faz uma recarga de celular usando o saldo da conta Asaas.
- [`asaas_create_transfer`](#asaas_create_transfer): Envia uma transferência Pix ou TED saindo do saldo da conta Asaas.
- [`asaas_pay_bill`](#asaas_pay_bill): Paga ou agenda um boleto bancário ou conta de consumo pela linha digitável usando o saldo da conta.
- [`asaas_pay_pix_qr_code`](#asaas_pay_pix_qr_code): Paga um código Pix Copia e Cola usando o saldo da conta.
- [`asaas_refund_installment`](#asaas_refund_installment): Estorna total ou parcialmente um parcelamento já pago.
- [`asaas_refund_payment`](#asaas_refund_payment): Estorna uma cobrança paga (estorno total, parcial ou via link de devolução de boleto).

## Ferramentas

### `asaas_list_accounts`

Lista as contas Asaas configuradas para o usuário atual no servidor MCP, mostrando nome (apelido), rótulo e se é sandbox ou produção. Nunca expõe chaves de API nem walletId.

**Exemplo de pedido:** "Quais contas do Asaas estão conectadas aqui?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas disponíveis com apelido, nome amigável e ambiente.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_customer`

Consulta os dados completos de um único cliente (incluindo CPF/CNPJ sem máscara) e, se solicitado, traz também as cobranças recentes e as regras de notificação dele.

**Exemplo de pedido:** "Mostre os dados completos e as últimas cobranças do cliente cus_000005401844."

- **Grupo:** `customers`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Customers.Get`, `Customers.ListNotifications`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `customer_id` | `string` | Sim | - | Código do cliente no Asaas (por exemplo, cus_000005401844). (ex.: `cus_000005401844`) |
| `include_notifications` | `boolean` | Não | - | Quando true, inclui as regras de notificação configuradas para o cliente. |
| `include_payments` | `boolean` | Não | - | Quando true, busca também as cobranças recentes deste cliente. |
| `payments_limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de cobranças recentes retornadas quando include_payments for true. (ex.: `5`) |

#### Retorno

Cadastro completo do cliente e, quando pedidos, resumo das cobranças recentes e regras de notificação.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_customers`

Busca e lista clientes cadastrados no Asaas. Por segurança, o CPF e o CNPJ aparecem mascarados na listagem; use asaas_get_customer para ver o documento completo de um cliente específico.

**Exemplo de pedido:** "Liste os clientes cadastrados com o e-mail maria@example.com."

- **Grupo:** `customers`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Customers.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `cpf_cnpj` | `string` | Não | - | Filtra clientes pelo CPF ou CNPJ, só com números. (ex.: `12345678909`) |
| `email` | `string` | Não | - | Filtra clientes pelo e-mail exato. (ex.: `maria@example.com`) |
| `external_reference` | `string` | Não | - | Filtra clientes pelo código de referência do seu sistema. (ex.: `PED-2027-001`) |
| `group_name` | `string` | Não | - | Filtra clientes pelo nome do grupo. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `name` | `string` | Não | - | Filtra clientes pelo nome (busca parcial). (ex.: `Maria Silva`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |

#### Retorno

Lista paginada de clientes com nome, código, e-mail, documento mascarado e indicador se há mais páginas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_customer`

Cadastra um novo cliente no Asaas. Por segurança, as notificações automáticas começam desligadas por padrão; só envia avisos ao cliente final se notify_customer for marcado como true explicitamente.

**Exemplo de pedido:** "Cadastre a cliente Maria Silva, CPF 12345678909, e-mail maria@example.com, sem avisos automáticos."

- **Grupo:** `customers`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; cadastro e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("customers")`.
- **Métodos do SDK:** `Customers.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas customer
Environment: sandbox
Account: sandbox
Name: "Maria Silva"
CPF/CNPJ: 12345678909
Notify customer: false
Email: "maria@example.com"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Padrão | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `cpf_cnpj` | `string` | Sim | - | CPF ou CNPJ do cliente, só com números (obrigatório). (ex.: `12345678909`) |
| `email` | `string` | Não | - | E-mail principal do cliente. (ex.: `maria@example.com`) |
| `external_reference` | `string` | Não | - | Código do cliente no seu sistema interno. (ex.: `PED-2027-001`) |
| `mobile_phone` | `string` | Não | - | Celular com DDD, só com números. (ex.: `11999990000`) |
| `name` | `string` | Sim | - | Nome completo da pessoa física ou razão social da empresa (obrigatório). (ex.: `Maria Silva`) |
| `notify_customer` | `boolean` | Não | `false` | Liga os avisos automáticos do Asaas para o cliente final quando true. O padrão é false para evitar mensagens indesejadas. |
| `observations` | `string` | Não | - | Anotações livres sobre o cliente. (ex.: `Cliente preferencial`) |
| `phone` | `string` | Não | - | Telefone fixo com DDD, só com números. (ex.: `1130000000`) |

#### Retorno

Dados do cliente recém-criado, incluindo o código gerado pelo Asaas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_customer`

Marca um cliente como removido na conta (exclusão lógica). Você pode reativar o cadastro depois usando asaas_restore_customer.

**Exemplo de pedido:** "Remova o cliente de teste cus_000005401844."

- **Grupo:** `customers`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; cadastro e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("customers")`.
- **Métodos do SDK:** `Customers.Delete`

#### Exemplo de prévia de confirmação

```text
Delete Asaas customer
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `customer_id` | `string` | Sim | Código do cliente a remover (obrigatório). (ex.: `cus_000005401844`) |

#### Retorno

Confirmação de que o cliente foi removido.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_restore_customer`

Restaura um cliente que havia sido removido anteriormente.

**Exemplo de pedido:** "Restaure o cliente cus_000005401844 que foi excluído."

- **Grupo:** `customers`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; cadastro e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("customers")`.
- **Métodos do SDK:** `Customers.Restore`

#### Exemplo de prévia de confirmação

```text
Restore Asaas customer
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `customer_id` | `string` | Sim | Código do cliente a restaurar (obrigatório). (ex.: `cus_000005401844`) |

#### Retorno

Dados do cliente restaurado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_customer`

Altera dados de um cliente já existente. Campos não informados permanecem exatamente como estão no Asaas.

**Exemplo de pedido:** "Atualize o celular do cliente cus_000005401844 para 11988887777."

- **Grupo:** `customers`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; cadastro e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("customers")`.
- **Métodos do SDK:** `Customers.Update`

#### Exemplo de prévia de confirmação

```text
Update Asaas customer
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Mobile phone: "" -> "11988887777"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `cpf_cnpj` | `string` | Não | Novo CPF ou CNPJ, só com números. (ex.: `12345678909`) |
| `customer_id` | `string` | Sim | Código do cliente que será alterado (obrigatório). (ex.: `cus_000005401844`) |
| `email` | `string` | Não | Novo e-mail principal. (ex.: `maria@example.com`) |
| `external_reference` | `string` | Não | Nova referência externa do cliente. (ex.: `PED-2027-001`) |
| `mobile_phone` | `string` | Não | Novo celular com DDD. (ex.: `11999990000`) |
| `name` | `string` | Não | Novo nome completo ou razão social. (ex.: `Maria Silva`) |
| `notify_customer` | `boolean` | Não | Liga (true) ou desliga (false) os avisos automáticos do Asaas ao cliente final. |
| `observations` | `string` | Não | Novas anotações internas sobre o cliente. (ex.: `Cliente preferencial`) |
| `phone` | `string` | Não | Novo telefone fixo com DDD. (ex.: `1130000000`) |

#### Retorno

Cadastro atualizado do cliente.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_notifications`

Altera uma regra específica de notificação (por notification_id) ou atualiza em lote as regras de um cliente. Atenção: ligar canais pode fazer o Asaas enviar e-mails, SMS ou WhatsApp ao cliente final.

**Exemplo de pedido:** "Desligue o envio de SMS e WhatsApp na notificação not_0000123456 do cliente cus_000005401844."

- **Grupo:** `customers`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; cadastro e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("customers")`.
- **Métodos do SDK:** `Notifications.Update`, `Notifications.UpdateBatch`

#### Exemplo de prévia de confirmação

```text
Update Asaas customer notifications
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Notification ID: not_000001234567
Batch: false
SMS to customer: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Padrão | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `batch` | `boolean` | Não | `false` | Quando true, aplica a atualização em lote nas regras do cliente informado. |
| `customer_id` | `string` | Sim | - | Código do cliente quando a atualização for em lote. (ex.: `cus_000005401844`) |
| `email_enabled_for_customer` | `boolean` | Não | - | Liga ou desliga o envio de e-mail para o cliente final. |
| `enabled` | `boolean` | Não | - | Liga (true) ou desliga (false) a regra de notificação. |
| `notification_id` | `string` | Sim | - | Código da regra de notificação específica a alterar. (ex.: `not_000001234567`) |
| `sms_enabled_for_customer` | `boolean` | Não | - | Liga ou desliga o envio de SMS para o cliente final. |
| `whatsapp_enabled_for_customer` | `boolean` | Não | - | Liga ou desliga o envio de WhatsApp para o cliente final. |

#### Retorno

Regra de notificação atualizada (ou lista de regras atualizadas em lote).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_financial_summary`

Monta um resumo financeiro completo para gestão no fuso de São Paulo: saldo atual, recebimentos do período separados entre liquidados no Asaas (RECEIVED), baixados em dinheiro fora do Asaas (RECEIVED_IN_CASH) e confirmados aguardando crédito (CONFIRMED), mais pendentes e vencidas no período e o total geral vencido. Soma até 10 páginas por status e avisa com complete=false se houver mais registros.

**Exemplo de pedido:** "Me dê um resumo financeiro deste mês com saldo, recebidos e inadimplência."

- **Grupo:** `finance`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `end_date` | `string` | Não | - | - | Data final personalizada no formato AAAA-MM-DD. (ex.: `2027-02-28`) |
| `period` | `string` | Não | `today` (Movimento de hoje.); `this_week` (Movimento desta semana.); `this_month` (Movimento do mês atual.); `last_month` (Movimento do mês passado.) | `this_month` | Período pronto no fuso de São Paulo (padrão this_month). |
| `start_date` | `string` | Não | - | - | Data inicial personalizada no formato AAAA-MM-DD. (ex.: `2027-02-01`) |

#### Retorno

Resumo financeiro consolidado em reais exatos, separado por status, com indicador complete.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_balance`

Consulta o saldo atual disponível em reais na conta Asaas.

**Exemplo de pedido:** "Qual é o saldo disponível na minha conta Asaas agora?"

- **Grupo:** `finance`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Finance.Balance`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |

#### Retorno

Saldo disponível atual em reais (Money exato).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_transactions`

Lista os lançamentos do extrato financeiro da conta no período escolhido (padrão: mês atual no fuso de São Paulo), somando entradas, saídas e saldo líquido com precisão exata.

**Exemplo de pedido:** "Mostre o extrato financeiro desta semana."

- **Grupo:** `finance`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Finance.ListTransactions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `finish_date` | `string` | Não | - | Data final do extrato no formato AAAA-MM-DD. (ex.: `2027-02-28`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `order` | `string` | Não | `asc` (Do lançamento mais antigo para o mais recente.); `desc` (Do lançamento mais recente para o mais antigo.) | Ordem cronológica dos lançamentos. |
| `period` | `string` | Não | `today` (Lançamentos de hoje.); `this_week` (Lançamentos desta semana.); `this_month` (Lançamentos do mês atual.); `last_month` (Lançamentos do mês passado.) | Atalho de período no fuso de São Paulo. |
| `start_date` | `string` | Não | - | Data inicial do extrato no formato AAAA-MM-DD. (ex.: `2027-02-01`) |

#### Retorno

Lista paginada de lançamentos com totais de créditos, débitos e saldo líquido da página.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_transfers`

Lista transferências da conta ou consulta uma transferência específica por transfer_id, somando os valores com precisão exata e ocultando walletId.

**Exemplo de pedido:** "Liste as transferências Pix feitas neste mês."

- **Grupo:** `finance`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Transfers.Get`, `Transfers.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `date_created_from` | `string` | Não | - | Data inicial de criação no formato AAAA-MM-DD. (ex.: `2027-02-01`) |
| `date_created_to` | `string` | Não | - | Data final de criação no formato AAAA-MM-DD. (ex.: `2027-02-28`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `transfer_id` | `string` | Não | - | Código de uma transferência específica para consultar apenas ela. (ex.: `trf_000001234567`) |
| `type` | `string` | Não | - | Filtra pelo tipo de transferência (PIX, TED ou INTERNAL). |

#### Retorno

Lista paginada de transferências (ou detalhe de uma transferência) com soma dos valores.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_payment_statistics`

Consulta quantidade, valor bruto e valor líquido consolidados das cobranças. Atenção: os filtros de data (period, due_date_from e due_date_to) filtram pela data de vencimento, não pela data de pagamento.

**Exemplo de pedido:** "Quanto tenho a receber de cobranças que vencem este mês?"

- **Grupo:** `finance`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Finance.PaymentStatistics`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Não | - | Filtra pelo meio de pagamento (PIX, BOLETO, CREDIT_CARD ou UNDEFINED). |
| `customer` | `string` | Não | - | Filtra as estatísticas para um cliente específico pelo código dele. (ex.: `cus_000005401844`) |
| `due_date_from` | `string` | Não | - | Data inicial de vencimento no formato AAAA-MM-DD. (ex.: `2027-02-01`) |
| `due_date_to` | `string` | Não | - | Data final de vencimento no formato AAAA-MM-DD. (ex.: `2027-02-28`) |
| `external_reference` | `string` | Não | - | Filtra pela referência externa do seu sistema. (ex.: `PED-2027-001`) |
| `period` | `string` | Não | `today` (Cobranças com vencimento hoje.); `this_week` (Cobranças com vencimento nesta semana.); `this_month` (Cobranças com vencimento no mês atual.); `last_month` (Cobranças com vencimento no mês passado.) | Janela pronta de vencimento calculada no fuso de São Paulo. Omita para incluir todos os vencimentos. |
| `status` | `string` | Não | - | Filtra pelo status das cobranças (como RECEIVED, PENDING, OVERDUE ou CONFIRMED). |

#### Retorno

Quantidade de cobranças, valor bruto total e valor líquido total em reais.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_split_statistics`

Consulta os valores totais consolidados de repasses (splits) pendentes a receber e a pagar na conta.

**Exemplo de pedido:** "Quanto tenho de splits pendentes a receber e a pagar?"

- **Grupo:** `finance`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; demais consultas com `sdkmcp.WithGroups("finance")`.
- **Métodos do SDK:** `Finance.SplitStatistics`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |

#### Retorno

Totais em reais de splits de entrada (a receber) e saída (a pagar).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_installments`

Lista parcelamentos da conta ou consulta os detalhes de um parcelamento específico por installment_id, podendo incluir todas as parcelas dele.

**Exemplo de pedido:** "Mostre os detalhes e as parcelas do parcelamento inst_000001234567."

- **Grupo:** `installments`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Installments.Get`, `Installments.List`, `Installments.ListPayments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `include_payments` | `boolean` | Não | - | Quando true (junto com installment_id), inclui as cobranças individuais das parcelas. |
| `installment_id` | `string` | Não | - | Código de um parcelamento específico para inspecionar apenas ele. (ex.: `inst_000001234567`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |

#### Retorno

Lista paginada de parcelamentos (ou detalhes de um parcelamento e suas parcelas) com totais em reais.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_installment`

Cria um novo parcelamento para um cliente. Atenção: pode avisar o cliente final se as notificações dele estiverem ligadas.

**Exemplo de pedido:** "Crie um parcelamento de 6x de R$ 100,00 no boleto para o cliente cus_000005401844 começando em 2027-02-10."

- **Grupo:** `installments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e remoção com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("installments")`.
- **Métodos do SDK:** `Installments.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas installment plan
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Parcels: 6 x R$ 100.00 (cem reais)
First due date: 2027-02-10
Billing type: BOLETO
--- BEGIN DESCRIPTION (1 lines, 15 chars) ---
> Curso parcelado
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Sim | `PIX` (Parcelas pagas via Pix.); `BOLETO` (Parcelas pagas via boleto bancário.); `CREDIT_CARD` (Parcelas pagas via fatura hospedada de cartão.); `UNDEFINED` (Cliente escolhe a forma de pagamento na fatura.) | Meio de pagamento das parcelas (obrigatório). |
| `customer_id` | `string` | Sim | - | Código do cliente no Asaas (obrigatório). (ex.: `cus_000005401844`) |
| `description` | `string` | Não | - | Descrição exibida nas faturas das parcelas. (ex.: `Consultoria mensal`) |
| `due_date` | `string` | Sim | - | Data de vencimento da primeira parcela no formato AAAA-MM-DD (obrigatório). (ex.: `2027-02-10`) |
| `installment_count` | `integer` | Sim | mín. `2` | Número total de parcelas (obrigatório). (ex.: `6`) |
| `value` | `string` | Sim | - | Valor de cada parcela em reais (por exemplo, "100.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Parcelamento criado com código e dados das parcelas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_installment`

Remove um parcelamento inteiro (payments_only: false) ou cancela apenas as parcelas ainda não pagas dele (payments_only: true).

**Exemplo de pedido:** "Cancele apenas as parcelas em aberto do parcelamento inst_000001234567."

- **Grupo:** `installments`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e remoção com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("installments")`.
- **Métodos do SDK:** `Installments.Delete`, `Installments.DeletePayments`

#### Exemplo de prévia de confirmação

```text
Delete Asaas installment inst_000001234567
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 600.00 (seiscentos reais)
Payments only: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Padrão | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `installment_id` | `string` | Sim | - | Código do parcelamento (obrigatório). (ex.: `inst_000001234567`) |
| `payments_only` | `boolean` | Não | `false` | Quando true, cancela apenas parcelas pendentes/vencidas preservando as já pagas (padrão false). |

#### Retorno

Confirmação da remoção do parcelamento ou lista das parcelas canceladas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_payment`

Consulta os detalhes completos de uma cobrança pelo código dela, podendo incluir status ao vivo, dados de cobrança, visualizações, código Pix Copia e Cola ou linha digitável do boleto.

**Exemplo de pedido:** "Mostre os detalhes e o código Pix Copia e Cola da cobrança pay_080225913252."

- **Grupo:** `payments`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `LeanPayments.Get`, `Payments.BillingInfo`, `Payments.Get`, `Payments.IdentificationField`, `Payments.PixQRCode`, `Payments.Status`, `Payments.ViewingInfo`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `include_billing_info` | `boolean` | Não | Quando true, inclui o bloco consolidado de Pix, boleto e cartão. |
| `include_boleto_line` | `boolean` | Não | Quando true, inclui a linha digitável e o código de barras do boleto. |
| `include_pix_qr` | `boolean` | Não | Quando true, inclui o código Pix Copia e Cola e a validade do QR Code. |
| `include_status` | `boolean` | Não | Quando true, consulta o status atualizado da cobrança. |
| `include_viewing_info` | `boolean` | Não | Quando true, mostra se e quando o cliente visualizou a fatura ou o boleto. |
| `lean` | `boolean` | Não | Quando ligado (true), devolve apenas os campos principais da cobrança (sem links de fatura, splits nem chargeback), diminuindo o tamanho da resposta. |
| `payment_id` | `string` | Sim | Código único da cobrança no Asaas (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Dados da cobrança e os complementos solicitados (status, Pix, linha digitável, visualizações).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_payments`

Lista cobranças com filtros ou atalhos práticos de negócio (vencidas, vencendo hoje, vencendo esta semana ou recebidas este mês, calculados no fuso de São Paulo). Soma os valores com precisão exata em reais e avisa quando existem mais páginas.

**Exemplo de pedido:** "Quem está com cobrança vencida este mês?"

- **Grupo:** `payments`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `LeanPayments.List`, `Payments.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Não | - | Filtra pelo meio de pagamento (PIX, BOLETO, CREDIT_CARD ou UNDEFINED). |
| `customer` | `string` | Não | - | Filtra pelo código do cliente no Asaas. (ex.: `cus_000005401844`) |
| `due_date_from` | `string` | Não | - | Data inicial de vencimento no formato AAAA-MM-DD. (ex.: `2027-02-01`) |
| `due_date_to` | `string` | Não | - | Data final de vencimento no formato AAAA-MM-DD. (ex.: `2027-02-28`) |
| `external_reference` | `string` | Não | - | Filtra pelo código do pedido no seu sistema. (ex.: `PED-2027-001`) |
| `installment` | `string` | Não | - | Filtra parcelas de um parcelamento específico. (ex.: `inst_000001234567`) |
| `lean` | `boolean` | Não | - | Quando ligado (true), devolve apenas os campos principais da cobrança (sem links de fatura, splits nem chargeback), diminuindo o tamanho da resposta. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment_date_from` | `string` | Não | - | Data inicial de pagamento no formato AAAA-MM-DD. (ex.: `2027-02-01`) |
| `payment_date_to` | `string` | Não | - | Data final de pagamento no formato AAAA-MM-DD. (ex.: `2027-02-28`) |
| `preset` | `string` | Não | `overdue` (Cobranças vencidas e ainda não pagas.); `due_today` (Cobranças que vencem hoje.); `due_this_week` (Cobranças com vencimento nesta semana.); `received_this_month` (Cobranças recebidas no mês atual.) | Atalho de filtro por período no horário de Brasília (America/Sao_Paulo). |
| `status` | `string` | Não | - | Filtra pelo status da cobrança (por exemplo, PENDING, OVERDUE ou RECEIVED). |
| `subscription` | `string` | Não | - | Filtra cobranças geradas por uma assinatura específica. (ex.: `sub_000001234567`) |

#### Retorno

Lista paginada de cobranças com cliente, valor, vencimento, status, soma total da página e aviso se há mais páginas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_capture_payment`

Captura uma cobrança de cartão previamente pré-autorizada. Atenção: efetiva a cobrança no cartão do cliente (movimenta dinheiro) e não pode ser desfeita sem estorno. Em erro de rede ou 5xx, devolve uncertain_outcome sem repetir automaticamente.

**Exemplo de pedido:** "Capture a cobrança pré-autorizada pay_080225913252."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.CaptureAuthorized`, `Payments.CaptureAuthorized`

#### Exemplo de prévia de confirmação

```text
Capture pre-authorized Asaas payment pay_080225913252
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Current status: PENDING
Lean: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `lean` | `boolean` | Não | Quando ligado (true), devolve apenas os campos principais da cobrança capturada, diminuindo o tamanho da resposta. |
| `payment_id` | `string` | Sim | Código da cobrança pré-autorizada (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Cobrança atualizada após a captura.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_payment`

Cria uma nova cobrança (Pix, boleto, cartão via link hospedado ou escolha do cliente). Atenção: nunca coleta número de cartão. Por padrão exige notify_customer explícito se o cliente tiver avisos ativos no Asaas, para evitar enviar faturas sem querer ao cliente final.

**Exemplo de pedido:** "Crie uma cobrança Pix de R$ 150,00 para o cliente cus_000005401844 vencendo em 2027-02-10."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.Create`, `Payments.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas payment
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Billing type: PIX
Notify customer: no (customer notifications disabled)
--- BEGIN DESCRIPTION (1 lines, 18 chars) ---
> Consultoria mensal
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Sim | `PIX` (Pagamento via Pix.); `BOLETO` (Pagamento via boleto bancário.); `CREDIT_CARD` (Pagamento com cartão na fatura hospedada do Asaas (sem coletar dados de cartão no chat).); `UNDEFINED` (Permite ao cliente escolher a forma de pagamento na fatura.) | - | Forma de pagamento da cobrança (obrigatório). |
| `customer_id` | `string` | Sim | - | - | Código do cliente que será cobrado (obrigatório). (ex.: `cus_000005401844`) |
| `description` | `string` | Não | - | - | Descrição do serviço ou produto exibida na fatura. (ex.: `Consultoria mensal`) |
| `due_date` | `string` | Sim | - | - | Data de vencimento no formato AAAA-MM-DD (obrigatório). (ex.: `2027-02-10`) |
| `external_reference` | `string` | Não | - | - | Código do pedido no seu sistema. (ex.: `PED-2027-001`) |
| `lean` | `boolean` | Não | - | - | Quando ligado (true), devolve apenas os campos principais da cobrança criada (sem links de fatura, splits nem chargeback), diminuindo o tamanho da resposta. |
| `notify_customer` | `boolean` | Não | - | `false` | Deve ser true explicitamente para confirmar o envio quando o cliente está com avisos do Asaas ligados (padrão false). |
| `value` | `string` | Sim | - | - | Valor positivo em reais no formato texto com ponto decimal (por exemplo, "150.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Dados da cobrança criada, incluindo código, status e link da fatura.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_payment`

Remove uma cobrança (exclusão lógica). Pode ser restaurada depois com asaas_restore_payment.

**Exemplo de pedido:** "Cancele e remova a cobrança duplicada pay_080225913252."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.Delete`, `Payments.Delete`

#### Exemplo de prévia de confirmação

```text
Delete Asaas payment pay_080225913252
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Current status: PENDING
Lean: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `lean` | `boolean` | Não | Quando ligado (true), executa a remoção pela rota enxuta de cobranças. |
| `payment_id` | `string` | Sim | Código da cobrança a remover (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Confirmação da remoção da cobrança.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_payment_config`

Consulta limites diários de criação de cobranças ou a configuração de pré-autorização de cartão de crédito da conta.

**Exemplo de pedido:** "Qual é o meu limite diário de criação de cobranças hoje?"

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `CreditCards.GetPreAuthorizationConfig`, `Payments.Limits`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar configurações operacionais sensíveis da conta.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `kind` | `string` | Sim | `limits` (Limites diários de criação de cobranças.); `card_pre_auth` (Configuração de prazo de pré-autorização de cartão de crédito.) | Tipo de configuração a consultar (obrigatório). |

#### Retorno

Limites diários de emissão ou prazo de expiração da pré-autorização no cartão.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_payment_details`

Consulta detalhes complementares de uma cobrança: histórico de estornos ou restrições.

**Exemplo de pedido:** "Mostre os estornos já registrados na cobrança pay_080225913252."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `Payments.ListContractualEffectRestrictions`, `Payments.ListRefunds`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `kind` | `string` | Sim | `refunds` (Lista os estornos feitos na cobrança.); `restrictions` (Consulta restrições aplicáveis à cobrança.) | Tipo de detalhe adicional a consultar (obrigatório). |
| `payment_id` | `string` | Sim | - | Código da cobrança no Asaas (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Lista de estornos ou detalhes complementares solicitados.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_splits`

Lista ou consulta detalhes de repasses (splits) pagos ou recebidos pela conta. Por segurança, nunca expõe o walletId de terceiros.

**Exemplo de pedido:** "Liste os splits recebidos pela minha conta neste mês."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `Payments.GetPaidSplit`, `Payments.GetReceivedSplit`, `Payments.ListPaidSplits`, `Payments.ListReceivedSplits`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `direction` | `string` | Sim | `paid` (Splits pagos pela sua conta para parceiros.); `received` (Splits recebidos pela sua conta.) | Define se busca splits pagos pela conta ou recebidos por ela (obrigatório). |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment_id` | `string` | Não | - | Filtra splits ligados a uma cobrança específica. (ex.: `pay_080225913252`) |
| `split_id` | `string` | Não | - | Código de um split específico para consultar apenas ele. (ex.: `spl_000001234567`) |

#### Retorno

Lista paginada (ou item único quando split_id é informado) de splits sem expor walletId.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_receive_payment_in_cash`

Marca uma cobrança como paga em dinheiro (recebida fora do Asaas). Por segurança, o aviso ao cliente final começa desligado (false) e só envia se notify_customer for true.

**Exemplo de pedido:** "Marque a cobrança pay_080225913252 como recebida em dinheiro hoje no valor de R$ 150,00, sem avisar o cliente."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.ReceiveInCash`, `Payments.ReceiveInCash`

#### Exemplo de prévia de confirmação

```text
Mark Asaas payment pay_080225913252 as received in cash
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Current status: PENDING
Notify customer: false
Lean: false
Received amount override: R$ 150.00 (cento e cinquenta reais)
Payment date: 2027-02-10
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Padrão | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `lean` | `boolean` | Não | - | Quando ligado (true), devolve apenas os campos principais da cobrança baixada, diminuindo o tamanho da resposta. |
| `notify_customer` | `boolean` | Não | `false` | Quando true, avisa o cliente final que o pagamento foi confirmado (padrão false). |
| `payment_date` | `string` | Não | - | Data em que o cliente pagou, no formato AAAA-MM-DD. (ex.: `2027-02-10`) |
| `payment_id` | `string` | Sim | - | Código da cobrança a baixar (obrigatório). (ex.: `pay_080225913252`) |
| `value` | `string` | Não | - | Valor efetivamente recebido em reais (por exemplo, "150.00"). (ex.: `150.00`) |

#### Retorno

Cobrança atualizada com status de recebida em dinheiro.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_restore_payment`

Restaura uma cobrança que havia sido removida anteriormente.

**Exemplo de pedido:** "Restaure a cobrança pay_080225913252."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.Restore`, `Payments.Restore`

#### Exemplo de prévia de confirmação

```text
Restore Asaas payment pay_080225913252
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Current status: PENDING
Lean: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `lean` | `boolean` | Não | Quando ligado (true), devolve apenas os campos principais da cobrança restaurada, diminuindo o tamanho da resposta. |
| `payment_id` | `string` | Sim | Código da cobrança a restaurar (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Dados da cobrança restaurada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_simulate_payment`

Simula as taxas do Asaas e o valor líquido para uma venda sem criar nenhuma cobrança real.

**Exemplo de pedido:** "Quanto eu recebo líquido se cobrar R$ 1.000,00 em 3x no cartão ou à vista no Pix?"

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `Payments.Simulate`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_types` | `array` | Sim | - | Lista de meios de pagamento a simular (por exemplo, ["PIX", "BOLETO", "CREDIT_CARD"]). |
| `installment_count` | `integer` | Não | mín. `1` | Número de parcelas para simular, quando parcelado. (ex.: `6`) |
| `value` | `string` | Sim | - | Valor bruto da venda em reais (por exemplo, "1000.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Taxas e valores líquidos estimados para cada meio de pagamento pedido.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_undo_receive_in_cash`

Desfaz a confirmação de recebimento em dinheiro de uma cobrança, devolvendo-a ao estado em aberto.

**Exemplo de pedido:** "Desfaça a baixa em dinheiro da cobrança pay_080225913252."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.UndoReceivedInCash`, `Payments.UndoReceivedInCash`

#### Exemplo de prévia de confirmação

```text
Undo receive-in-cash on payment pay_080225913252
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Current status: PENDING
Lean: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `lean` | `boolean` | Não | Quando ligado (true), devolve apenas os campos principais da cobrança reaberta, diminuindo o tamanho da resposta. |
| `payment_id` | `string` | Sim | Código da cobrança cuja baixa será desfeita (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Cobrança reaberta.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_card_pre_auth`

Altera a quantidade de dias até a expiração de pré-autorizações de cartão de crédito na conta.

**Exemplo de pedido:** "Altere o prazo de expiração da pré-autorização de cartão para 5 dias."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `CreditCards.UpdatePreAuthorizationConfig`

#### Exemplo de prévia de confirmação

```text
Update credit card pre-authorization config
Environment: sandbox
Account: sandbox
Days to expire: 5
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `days_to_expire` | `integer` | Sim | mín. `1` | Número de dias até a pré-autorização expirar automaticamente (obrigatório). (ex.: `5`) |

#### Retorno

Nova configuração de pré-autorização salva.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_payment`

Altera valor, vencimento, forma de pagamento, descrição ou referência de uma cobrança existente. Campos omitidos mantêm o valor atual no Asaas. Atenção: pode avisar o cliente final se as notificações dele estiverem ligadas.

**Exemplo de pedido:** "Adie o vencimento da cobrança pay_080225913252 para 2027-02-20."

- **Grupo:** `payments`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; escrita e alterações com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("payments")`.
- **Métodos do SDK:** `LeanPayments.Update`, `Payments.Update`

#### Exemplo de prévia de confirmação

```text
Update Asaas payment pay_080225913252
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Current status: PENDING
Notify customer: no (customer notifications disabled)
Value: R$ 150.00 -> R$ 180.00 (cento e oitenta reais)
Due date: 2027-02-10 -> 2027-02-20
Unchanged: billing_type (PIX)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Não | `PIX` (Alterar para Pix.); `BOLETO` (Alterar para boleto bancário.); `CREDIT_CARD` (Alterar para cartão de crédito na fatura hospedada.); `UNDEFINED` (Deixar o cliente escolher a forma de pagamento.) | - | Nova forma de pagamento. |
| `description` | `string` | Não | - | - | Nova descrição da cobrança. (ex.: `Consultoria mensal`) |
| `due_date` | `string` | Não | - | - | Nova data de vencimento no formato AAAA-MM-DD. (ex.: `2027-02-10`) |
| `external_reference` | `string` | Não | - | - | Nova referência externa. (ex.: `PED-2027-001`) |
| `lean` | `boolean` | Não | - | - | Quando ligado (true), devolve apenas os campos principais da cobrança atualizada, diminuindo o tamanho da resposta. |
| `notify_customer` | `boolean` | Não | - | `false` | Confirma ciência de notificação quando o cliente tem avisos ativos (padrão false). |
| `payment_id` | `string` | Sim | - | - | Código da cobrança a alterar (obrigatório). (ex.: `pay_080225913252`) |
| `value` | `string` | Não | - | - | Novo valor em reais (por exemplo, "200.00"). (ex.: `150.00`) |

#### Retorno

Cobrança atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_subscription`

Consulta os detalhes completos de uma assinatura específica, podendo incluir as cobranças já geradas ou as notas fiscais vinculadas.

**Exemplo de pedido:** "Mostre os detalhes e as cobranças geradas da assinatura sub_000001234567."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Subscriptions.Get`, `Subscriptions.ListInvoices`, `Subscriptions.ListPayments`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `include_invoices` | `boolean` | Não | Quando true, inclui também as notas fiscais vinculadas a esta assinatura. |
| `include_payments` | `boolean` | Não | Quando true, inclui também as cobranças geradas por esta assinatura. |
| `subscription_id` | `string` | Sim | Código único da assinatura no Asaas (obrigatório). (ex.: `sub_000001234567`) |

#### Retorno

Dados da assinatura e, quando solicitados, lista de cobranças e notas fiscais.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_subscriptions`

Lista assinaturas recorrentes com filtros opcionais por status, cliente ou meio de pagamento, somando os valores recorrentes com precisão exata e avisando quando existem mais páginas.

**Exemplo de pedido:** "Liste todas as assinaturas ativas da minha conta."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Subscriptions.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Não | - | Filtra pelo meio de pagamento (PIX, BOLETO, CREDIT_CARD ou UNDEFINED). |
| `customer` | `string` | Não | - | Filtra assinaturas de um cliente específico. (ex.: `cus_000005401844`) |
| `external_reference` | `string` | Não | - | Filtra pelo código de referência do seu sistema. (ex.: `PED-2027-001`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `status` | `string` | Não | - | Filtra pelo status da assinatura (ACTIVE, INACTIVE ou EXPIRED). |

#### Retorno

Lista paginada de assinaturas com soma total da página e indicador de mais páginas.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_subscription`

Cria uma assinatura recorrente para um cliente. Atenção: passa a gerar cobranças periódicas e pode avisar o cliente final se as notificações dele estiverem ligadas.

**Exemplo de pedido:** "Crie uma assinatura mensal de R$ 199,00 via Pix para o cliente cus_000005401844 com primeiro vencimento em 2027-02-05."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`.
- **Métodos do SDK:** `Subscriptions.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas subscription
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 199.00 (cento e noventa e nove reais)
Cycle: MONTHLY
Next due date: 2027-02-05
Billing type: PIX
--- BEGIN DESCRIPTION (1 lines, 12 chars) ---
> Plano Mensal
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Sim | `PIX` (Cobranças recorrentes via Pix.); `BOLETO` (Cobranças recorrentes via boleto.); `CREDIT_CARD` (Cobranças recorrentes via fatura de cartão.); `UNDEFINED` (Cliente escolhe como pagar cada fatura.) | Meio de pagamento das faturas recorrentes (obrigatório). |
| `customer_id` | `string` | Sim | - | Código do cliente assinante (obrigatório). (ex.: `cus_000005401844`) |
| `cycle` | `string` | Sim | `WEEKLY` (Cobrança semanal.); `BIWEEKLY` (Cobrança quinzenal.); `MONTHLY` (Cobrança mensal.); `BIMONTHLY` (Cobrança bimestral.); `QUARTERLY` (Cobrança trimestral.); `SEMIANNUALLY` (Cobrança semestral.); `YEARLY` (Cobrança anual.) | Frequência de cobrança da assinatura (obrigatório). |
| `description` | `string` | Não | - | Descrição do plano exibida nas faturas. (ex.: `Consultoria mensal`) |
| `external_reference` | `string` | Não | - | Código da assinatura no seu sistema. (ex.: `PED-2027-001`) |
| `next_due_date` | `string` | Sim | - | Data do primeiro vencimento no formato AAAA-MM-DD (obrigatório). (ex.: `2027-02-10`) |
| `value` | `string` | Sim | - | Valor recorrente em reais (por exemplo, "199.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Assinatura criada com código e próxima data de vencimento.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_subscription`

Remove definitivamente uma assinatura recorrente, parando de gerar novas cobranças futuras. Não pode ser desfeito.

**Exemplo de pedido:** "Exclua a assinatura cancelada sub_000001234567."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`.
- **Métodos do SDK:** `Subscriptions.Delete`

#### Exemplo de prévia de confirmação

```text
Delete Asaas subscription sub_000001234567
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 199.00 (cento e noventa e nove reais)
Status: ACTIVE
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `subscription_id` | `string` | Sim | Código da assinatura a remover (obrigatório). (ex.: `sub_000001234567`) |

#### Retorno

Confirmação da remoção da assinatura.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_subscription_invoice_settings`

Remove a emissão automática de notas fiscais de uma assinatura. Não pode ser desfeito (exige recriar depois).

**Exemplo de pedido:** "Remova a emissão automática de nota fiscal da assinatura sub_000001234567."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`.
- **Métodos do SDK:** `Subscriptions.DeleteInvoiceSettings`

#### Exemplo de prévia de confirmação

```text
Delete invoice settings for subscription sub_000001234567
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `subscription_id` | `string` | Sim | Código da assinatura (obrigatório). (ex.: `sub_000001234567`) |

#### Retorno

Confirmação da remoção da regra fiscal.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_subscription_invoice_settings`

Consulta a regra de emissão automática de nota fiscal configurada em uma assinatura.

**Exemplo de pedido:** "A assinatura sub_000001234567 já está emitindo nota fiscal automática?"

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`.
- **Métodos do SDK:** `Subscriptions.GetInvoiceSettings`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de ler configurações fiscais da assinatura.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `subscription_id` | `string` | Sim | Código da assinatura (obrigatório). (ex.: `sub_000001234567`) |

#### Retorno

Configuração fiscal da assinatura (serviço municipal, impostos e momento de emissão).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_save_subscription_invoice_settings`

Cria (mode=create) ou atualiza (mode=update) a emissão automática de notas fiscais em uma assinatura.

**Exemplo de pedido:** "Ative emissão automática de nota fiscal somente após pagamento recebido na assinatura sub_000001234567."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`.
- **Métodos do SDK:** `Subscriptions.CreateInvoiceSettings`, `Subscriptions.UpdateInvoiceSettings`

#### Exemplo de prévia de confirmação

```text
Save subscription invoice settings (create) for sub_000001234567
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Effective date period: ON_PAYMENT_CONFIRMATION
Municipal service name: "Analise de sistemas"
Received only: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `effective_date_period` | `string` | Sim | - | Momento de emissão da nota (por exemplo, ON_PAYMENT_CONFIRMATION). |
| `mode` | `string` | Sim | `create` (Cria a configuração de nota fiscal automática.); `update` (Atualiza a configuração já existente.) | Define se cria uma configuração nova ou altera a existente (obrigatório). |
| `municipal_service_code` | `string` | Não | - | Código do serviço municipal na prefeitura. |
| `municipal_service_id` | `string` | Não | - | Identificador interno do serviço municipal no Asaas. |
| `municipal_service_name` | `string` | Não | - | Nome do serviço municipal. |
| `observations` | `string` | Não | - | Observações impressas nas notas geradas. (ex.: `Cliente preferencial`) |
| `received_only` | `boolean` | Não | - | Quando true, só emite a nota depois que a cobrança for paga. |
| `subscription_id` | `string` | Sim | - | Código da assinatura (obrigatório). (ex.: `sub_000001234567`) |

#### Retorno

Configuração de nota fiscal automática salva.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_subscription`

Altera status, valor, ciclo, vencimento, meio de pagamento ou descrição de uma assinatura existente, preservando campos omitidos.

**Exemplo de pedido:** "Pause (inative) a assinatura sub_000001234567."

- **Grupo:** `subscriptions`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Leitura ligada no perfil padrão; criação e edição com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("subscriptions")`.
- **Métodos do SDK:** `Subscriptions.Update`

#### Exemplo de prévia de confirmação

```text
Update Asaas subscription sub_000001234567
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Current value: R$ 199.00 (cento e noventa e nove reais)
Status: ACTIVE -> INACTIVE
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Não | - | Novo meio de pagamento (PIX, BOLETO, CREDIT_CARD ou UNDEFINED). |
| `cycle` | `string` | Não | - | Nova periodicidade (WEEKLY, MONTHLY, YEARLY, etc.). |
| `description` | `string` | Não | - | Nova descrição da assinatura. (ex.: `Consultoria mensal`) |
| `external_reference` | `string` | Não | - | Nova referência externa. (ex.: `PED-2027-001`) |
| `next_due_date` | `string` | Não | - | Nova data do próximo vencimento (AAAA-MM-DD). (ex.: `2027-02-10`) |
| `status` | `string` | Não | `ACTIVE` (Mantém ou reativa a assinatura.); `INACTIVE` (Pausa a geração de novas cobranças.) | Novo status da assinatura. |
| `subscription_id` | `string` | Sim | - | Código da assinatura a alterar (obrigatório). (ex.: `sub_000001234567`) |
| `update_pending_payments` | `boolean` | Não | - | Quando true, aplica as mudanças também nas cobranças que já estão em aberto. |

#### Retorno

Assinatura atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_get_account_info`

Consulta informações seguras da conta autenticada (dados comerciais, personalização de fatura, agência e conta, tabela de taxas, status cadastral ou BC Protege+). Nunca expõe chaves de API nem walletId.

**Exemplo de pedido:** "Quais são as taxas atuais de Pix e boleto na minha conta Asaas?"

- **Grupo:** `account`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("account")`
- **Métodos do SDK:** `MyAccount.GetAccountNumber`, `MyAccount.GetAccountOpeningPermission`, `MyAccount.GetCommercialInfo`, `MyAccount.GetFees`, `MyAccount.GetPaymentCheckoutConfig`, `MyAccount.GetStatus`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `kind` | `string` | Sim | `commercial_info` (Dados comerciais, CNPJ/CPF, endereço e validade do cadastro.); `checkout_config` (Cores, logotipo e textos da fatura.); `account_number` (Número da agência, conta e dígito Asaas.); `fees` (Tabela completa de taxas e tarifas vigentes da conta.); `status` (Status de aprovação de cada etapa cadastral.); `opening_permission` (Status da proteção BC Protege+.) | Tipo de informação da conta a consultar (obrigatório). |

#### Retorno

Bloco de informações da conta conforme o tipo escolhido em kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_anticipations_info`

Consulta antecipações de recebíveis: listagem, detalhe, simulação de taxas, limites disponíveis ou configuração de antecipação automática.

**Exemplo de pedido:** "Qual é o meu limite disponível para antecipação de cartão e boleto?"

- **Grupo:** `anticipations`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("anticipations")`
- **Métodos do SDK:** `Anticipations.Get`, `Anticipations.GetConfiguration`, `Anticipations.Limits`, `Anticipations.List`, `Anticipations.Simulate`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `anticipation_id` | `string` | Não | - | Código da antecipação (para kind=get). (ex.: `ant_000001234567`) |
| `installment_id` | `string` | Não | - | Código do parcelamento (para kind=simulate). (ex.: `inst_000001234567`) |
| `kind` | `string` | Sim | `list` (Lista antecipações da conta.); `get` (Consulta detalhes de uma antecipação por anticipation_id.); `simulate` (Simula taxas e valor líquido para payment_id ou installment_id.); `limits` (Consulta limites totais e disponíveis de antecipação.); `configuration` (Consulta se a antecipação automática está ligada.) | Tipo de consulta de antecipação (obrigatório). |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment_id` | `string` | Não | - | Código da cobrança (para kind=simulate). (ex.: `pay_080225913252`) |

#### Retorno

Dados de antecipações, simulação, limites ou configuração conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_anticipation_config`

Liga ou desliga a antecipação automática de cobranças no cartão de crédito. Atenção: quando ligada, futuras vendas no cartão passam a ser antecipadas automaticamente com taxa.

**Exemplo de pedido:** "Desligue a antecipação automática de cartão de crédito na minha conta."

- **Grupo:** `anticipations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("anticipations")`
- **Métodos do SDK:** `Anticipations.UpdateConfiguration`

#### Exemplo de prévia de confirmação

```text
Update automatic anticipation config
Environment: sandbox
Account: sandbox
Credit card automatic enabled: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `credit_card_automatic_enabled` | `boolean` | Sim | true para ligar e false para desligar a antecipação automática de cartão (obrigatório). |

#### Retorno

Nova configuração de antecipação automática salva.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_bills_info`

Lista pagamentos de boletos e contas, consulta um pagamento específico por bill_id ou simula a linha digitável de um boleto antes de pagar.

**Exemplo de pedido:** "Simule o boleto com linha digitável 23793381286000000000300000000400184340000015000 para ver valor e vencimento."

- **Grupo:** `bills`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("bills")`
- **Métodos do SDK:** `Bills.Get`, `Bills.List`, `Bills.Simulate`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `bill_id` | `string` | Não | - | Código de um pagamento de conta específico para consultar apenas ele. (ex.: `bill_000001234567`) |
| `identification_field` | `string` | Não | - | Linha digitável do boleto para simular valor, beneficiário e tarifa. (ex.: `23793381286000000000300000000400184340000015000`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |

#### Retorno

Lista paginada de boletos pagos, detalhe de um pagamento ou dados decodificados da simulação.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_chargebacks`

Lista contestações de cartão (chargebacks) da conta ou consulta a contestação de uma cobrança específica por payment_id.

**Exemplo de pedido:** "Existe algum chargeback aberto na minha conta?"

- **Grupo:** `chargebacks`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("chargebacks")`
- **Métodos do SDK:** `Chargebacks.GetByPayment`, `Chargebacks.List`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar dados de contestações de cartão.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment_id` | `string` | Não | - | Código de uma cobrança específica para consultar o chargeback dela. (ex.: `pay_080225913252`) |

#### Retorno

Lista paginada de contestações (ou detalhe do chargeback da cobrança) com prazo de defesa.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_checkout`

Cancela uma sessão de checkout ativa para impedir novos pagamentos por ela.

**Exemplo de pedido:** "Cancele a sessão de checkout chk_000001234567."

- **Grupo:** `checkouts`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("checkouts")` e `sdkmcp.AllowWrite()`
- **Métodos do SDK:** `Checkouts.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel Asaas checkout session chk_000001234567
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `checkout_id` | `string` | Sim | Código da sessão de checkout a cancelar (obrigatório). (ex.: `chk_000001234567`) |

#### Retorno

Sessão de checkout atualizada com status cancelado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_checkout`

Cria uma sessão de checkout hospedado no Asaas. As URLs de retorno (success_url, cancel_url e expired_url) precisam ser endereços HTTPS públicos.

**Exemplo de pedido:** "Crie um checkout Pix de R$ 299,00 para "Curso de Go" voltando para https://minhaempresa.com.br/obrigado."

- **Grupo:** `checkouts`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("checkouts")` e `sdkmcp.AllowWrite()`
- **Métodos do SDK:** `Checkouts.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas checkout session
Environment: sandbox
Account: sandbox
Item: "Curso de Go" (qty 1)
Value: R$ 299.00 (duzentos e noventa e nove reais)
Billing type: PIX
Charge type: DETACHED
Success URL: https://example.com/obrigado
Cancel URL: https://example.com/cancelado
Expired URL: https://example.com/expirado
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Não | - | `PIX` | Meio de pagamento aceito no checkout (padrão PIX). |
| `cancel_url` | `string` | Sim | - | - | URL HTTPS pública para redirecionar se o comprador cancelar (obrigatório). (ex.: `https://example.com/cancelado`) |
| `charge_type` | `string` | Não | - | `DETACHED` | Tipo de cobrança gerado (padrão DETACHED). |
| `expired_url` | `string` | Sim | - | - | URL HTTPS pública opcional para redirecionar se o checkout expirar. (ex.: `https://example.com/expirado`) |
| `item_name` | `string` | Sim | - | - | Nome do produto ou serviço no checkout (obrigatório). |
| `quantity` | `integer` | Não | mín. `1` | `1` | Quantidade de unidades do item (padrão 1). (ex.: `1`) |
| `success_url` | `string` | Sim | - | - | URL HTTPS pública para redirecionar após pagamento aprovado (obrigatório). (ex.: `https://example.com/obrigado`) |
| `value` | `string` | Sim | - | - | Valor unitário em reais (por exemplo, "299.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Sessão de checkout criada com o link público para enviar ao comprador.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `invalid_url` | A URL informada não usa HTTPS público ou aponta para endereço interno/privado. Informe uma URL HTTPS pública válida. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_credit_bureau_report`

Solicita uma nova consulta de crédito no Serasa para um cliente ou CPF/CNPJ. Atenção: cobra tarifa no saldo da conta e não pode ser desfeita.

**Exemplo de pedido:** "Faça uma consulta Serasa para o CNPJ 11222333000181."

- **Grupo:** `credit_bureau`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("credit_bureau")`
- **Métodos do SDK:** `CreditBureau.Create`

#### Exemplo de prévia de confirmação

```text
Request Serasa credit bureau report (personal credit data query — may incur Asaas fee)
Environment: sandbox
Account: sandbox
CPF/CNPJ: 11222333000181
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `cpf_cnpj` | `string` | Não | CPF ou CNPJ para consultar diretamente, só com números (informe este ou customer_id). (ex.: `12345678909`) |
| `customer_id` | `string` | Não | Código de um cliente já cadastrado no Asaas (informe este ou cpf_cnpj). (ex.: `cus_000005401844`) |

#### Retorno

Relatório de crédito gerado com link para download do PDF.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_credit_bureau_reports`

Lista relatórios de consulta de crédito Serasa já emitidos na conta ou consulta um relatório específico por report_id.

**Exemplo de pedido:** "Liste as consultas Serasa que já fizemos este mês."

- **Grupo:** `credit_bureau`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("credit_bureau")`
- **Métodos do SDK:** `CreditBureau.Get`, `CreditBureau.List`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar relatórios de crédito.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `report_id` | `string` | Não | - | Código de um relatório específico para consultar apenas ele. (ex.: `cbr_000001234567`) |

#### Retorno

Lista paginada de relatórios (ou detalhes de um relatório com link do PDF).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_dunning`

Cancela uma negativação ativa pelo código dela.

**Exemplo de pedido:** "Cancele a negativação dun_000001234567 porque o cliente já quitou."

- **Grupo:** `dunnings`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("dunnings")`
- **Métodos do SDK:** `Dunnings.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel payment dunning dun_000001234567
Environment: sandbox
Account: sandbox
Payment: 
Status:
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `dunning_id` | `string` | Sim | Código da negativação a cancelar (obrigatório). (ex.: `dun_000001234567`) |

#### Retorno

Negativação atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_dunnings_info`

Consulta negativações de cobranças vencidas: listagem, detalhe, simulação de taxas, cobranças elegíveis, histórico ou pagamentos parciais.

**Exemplo de pedido:** "Quais cobranças vencidas estão elegíveis para negativação?"

- **Grupo:** `dunnings`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("dunnings")`
- **Métodos do SDK:** `Dunnings.Get`, `Dunnings.List`, `Dunnings.ListAvailablePayments`, `Dunnings.ListHistory`, `Dunnings.ListPartialPayments`, `Dunnings.Simulate`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `dunning_id` | `string` | Não | - | Código da negativação (para kind=get, history ou partial_payments). (ex.: `dun_000001234567`) |
| `kind` | `string` | Sim | `list` (Lista negativações da conta.); `get` (Consulta detalhes de uma negativação por dunning_id.); `simulate` (Simula taxas de negativação para payment_id.); `available_payments` (Lista cobranças vencidas elegíveis para negativação.); `history` (Lista o histórico de eventos de dunning_id.); `partial_payments` (Lista pagamentos parciais recebidos em dunning_id.) | Tipo de consulta de negativação (obrigatório). |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment_id` | `string` | Não | - | Código da cobrança vencida (para kind=simulate). (ex.: `pay_080225913252`) |

#### Retorno

Resultado da consulta de negativação conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_fiscal_info`

Consulta a configuração fiscal da conta e as tabelas oficiais de serviços municipais, NBS e códigos tributários.

**Exemplo de pedido:** "Liste os códigos de serviço municipal para consultoria de software na minha prefeitura."

- **Grupo:** `fiscal`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("fiscal")`
- **Métodos do SDK:** `FiscalInfo.Get`, `FiscalInfo.GetMunicipalOptions`, `FiscalInfo.GetPreferences`, `FiscalInfo.ListFederalServiceCodes`, `FiscalInfo.ListNBSCodes`, `FiscalInfo.ListOperationIndicatorCodes`, `FiscalInfo.ListServices`, `FiscalInfo.ListTaxClassificationCodes`, `FiscalInfo.ListTaxSituationCodes`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `description` | `string` | Não | - | Texto de busca para filtrar serviços ou códigos. (ex.: `Consultoria mensal`) |
| `kind` | `string` | Sim | `info` (Configuração fiscal geral da conta.); `municipal_options` (Requisitos e regimes aceitos pela prefeitura do município.); `preferences` (Preferências padrão de tributos e observações.); `services` (Lista de serviços municipais da prefeitura.); `federal_service_codes` (Tabela de códigos federais de serviço (LC 116).); `nbs_codes` (Tabela de códigos NBS.); `operation_indicator_codes` (Tabela de indicadores de operação fiscal.); `tax_classification_codes` (Tabela de classificações tributárias (IBS/CBS).); `tax_situation_codes` (Tabela de situações tributárias.) | Qual informação ou tabela fiscal consultar (obrigatório). |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |

#### Retorno

Configuração fiscal ou página da tabela tributária escolhida em kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_fiscal_preferences`

Liga ou desliga o Portal Nacional de NFSe (kind=national_portal) ou altera as observações padrão das notas fiscais (kind=preferences).

**Exemplo de pedido:** "Ative o Portal Nacional de NFSe na minha conta."

- **Grupo:** `fiscal`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("fiscal")`
- **Métodos do SDK:** `FiscalInfo.UpdateNationalPortal`, `FiscalInfo.UpdatePreferences`

#### Exemplo de prévia de confirmação

```text
Update fiscal national_portal
Environment: sandbox
Account: sandbox
Enabled: true
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `default_extra_observations` | `string` | Não | - | Texto padrão adicionado às observações das notas quando kind=preferences. |
| `enabled` | `boolean` | Não | - | Liga (true) ou desliga (false) o Portal Nacional quando kind=national_portal. |
| `kind` | `string` | Sim | `national_portal` (Habilita ou desabilita o Portal Nacional de NFSe.); `preferences` (Atualiza textos e preferências padrão de emissão.) | Tipo de preferência fiscal a alterar (obrigatório). |

#### Retorno

Configuração fiscal atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_webhook`

Cria um novo webhook na conta para enviar eventos HTTP ao seu servidor. A URL de destino precisa ser HTTPS pública (endereços internos, localhost e redes privadas são recusados).

**Exemplo de pedido:** "Crie um webhook chamado ERP para https://api.minhaempresa.com.br/asaas recebendo PAYMENT_RECEIVED e PAYMENT_OVERDUE."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas webhook
Environment: sandbox
Account: sandbox
Name: "ERP Principal"
URL: https://example.com/webhooks/asaas
Email: "alertas@example.com"
Enabled: true
Send type: SEQUENTIALLY
Events (1): PAYMENT_RECEIVED
WARNING: Webhook will be created WITHOUT an authentication token. Configure the auth token in the Asaas dashboard or via code; never send tokens in chat.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `email` | `string` | Sim | - | - | E-mail que recebe avisos caso o webhook falhe repetidamente. (ex.: `maria@example.com`) |
| `enabled` | `boolean` | Não | - | `true` | Inicia o webhook ativo (true, padrão) ou desativado (false). |
| `events` | `array` | Sim | - | - | Lista de nomes de eventos do Asaas a assinar (por exemplo, ["PAYMENT_RECEIVED"]). |
| `name` | `string` | Sim | - | - | Nome identificador do webhook (obrigatório). (ex.: `Maria Silva`) |
| `send_type` | `string` | Não | `SEQUENTIALLY` (Entrega um evento por vez na ordem.); `NON_SEQUENTIALLY` (Entrega vários eventos em paralelo.) | `SEQUENTIALLY` | Modo de entrega dos eventos (padrão SEQUENTIALLY). |
| `url` | `string` | Sim | - | - | URL HTTPS pública que receberá os eventos (obrigatório). (ex.: `https://example.com/webhooks/asaas`) |

#### Retorno

Configuração do webhook criado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `invalid_url` | A URL informada não usa HTTPS público ou aponta para endereço interno/privado. Informe uma URL HTTPS pública válida. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_webhook`

Remove definitivamente uma configuração de webhook da conta. Não pode ser desfeito.

**Exemplo de pedido:** "Remova o webhook antigo whk_000001234567."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Delete`

#### Exemplo de prévia de confirmação

```text
Delete Asaas webhook whk_000001234567 ("ERP Principal")
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `webhook_id` | `string` | Sim | Código do webhook a remover (obrigatório). (ex.: `whk_000001234567`) |

#### Retorno

Confirmação da remoção do webhook.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_webhooks`

Lista os webhooks cadastrados na conta ou consulta um webhook específico. Por segurança, caminhos e parâmetros de query das URLs são mascarados para proteger tokens embutidos.

**Exemplo de pedido:** "Quais webhooks estão configurados na minha conta e algum deles está pausado?"

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Get`, `Webhooks.List`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de listar configurações de integração da conta.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `webhook_id` | `string` | Não | - | Código de um webhook específico para consultar apenas ele. (ex.: `whk_000001234567`) |

#### Retorno

Lista paginada de webhooks (ou detalhes de um webhook) com URL sanitizada, eventos e estado da fila.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_remove_webhook_backoff`

Remove a penalidade de atraso (backoff) de um webhook para retomar entregas normais após corrigir falhas no servidor destino.

**Exemplo de pedido:** "Destrave a fila com backoff do webhook whk_000001234567."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.RemoveBackoff`

#### Exemplo de prévia de confirmação

```text
Remove backoff penalty on webhook whk_000001234567 ("ERP Principal")
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `webhook_id` | `string` | Sim | Código do webhook a destravar (obrigatório). (ex.: `whk_000001234567`) |

#### Retorno

Confirmação de que o backoff foi removido.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_webhook`

Altera nome, URL, status ativo, fila pausada ou eventos de um webhook existente, preservando campos omitidos. Qualquer nova URL precisa ser HTTPS pública.

**Exemplo de pedido:** "Adicione o evento PAYMENT_REFUNDED no webhook whk_000001234567."

- **Grupo:** `integrations`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("integrations")`
- **Métodos do SDK:** `Webhooks.Update`

#### Exemplo de prévia de confirmação

```text
Update Asaas webhook whk_000001234567 ("ERP Principal")
Environment: sandbox
Account: sandbox
Enabled: true -> true
WARNING: This webhook has NO authentication token configured. Set it in the Asaas dashboard or in code; never send tokens in chat.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `enabled` | `boolean` | Não | Liga (true) ou desliga (false) o webhook. |
| `events` | `array` | Não | Nova lista completa de eventos assinados. |
| `interrupted` | `boolean` | Não | Retoma (false) ou pausa (true) a fila de entrega. |
| `name` | `string` | Não | Novo nome do webhook. (ex.: `Maria Silva`) |
| `url` | `string` | Não | Nova URL HTTPS pública de destino. (ex.: `https://example.com/webhooks/asaas`) |
| `webhook_id` | `string` | Sim | Código do webhook a alterar (obrigatório). (ex.: `whk_000001234567`) |

#### Retorno

Configuração do webhook atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `invalid_url` | A URL informada não usa HTTPS público ou aponta para endereço interno/privado. Informe uma URL HTTPS pública válida. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_authorize_invoice`

Emite imediatamente na prefeitura uma nota fiscal que estava agendada. Atenção: envia o documento fiscal oficial à prefeitura, pode notificar o cliente final e não pode ser desfeito sem cancelamento oficial. Em falha de rede retorna uncertain_outcome sem repetir sozinho.

**Exemplo de pedido:** "Emita agora na prefeitura a nota fiscal agendada inv_000001234567."

- **Grupo:** `invoices`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("invoices")`
- **Métodos do SDK:** `Invoices.Authorize`

#### Exemplo de prévia de confirmação

```text
Authorize (issue) Asaas fiscal invoice inv_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 500.00 (quinhentos reais)
Status: SCHEDULED
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `invoice_id` | `string` | Sim | Código da nota fiscal agendada a autorizar (obrigatório). (ex.: `inv_000001234567`) |

#### Retorno

Nota fiscal atualizada após envio à prefeitura.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_invoice`

Cancela uma nota fiscal na prefeitura (ou apenas no Asaas quando cancel_only_on_asaas for true). Atenção: o cancelamento na prefeitura não pode ser desfeito.

**Exemplo de pedido:** "Cancele a nota fiscal inv_000001234567 na prefeitura."

- **Grupo:** `invoices`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("invoices")`
- **Métodos do SDK:** `Invoices.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel Asaas fiscal invoice inv_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 500.00 (quinhentos reais)
Status: SCHEDULED
Cancel only on Asaas: false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `cancel_only_on_asaas` | `boolean` | Não | Quando true, cancela apenas no registro do Asaas sem enviar pedido à prefeitura. |
| `invoice_id` | `string` | Sim | Código da nota fiscal a cancelar (obrigatório). (ex.: `inv_000001234567`) |

#### Retorno

Nota fiscal atualizada com status de cancelamento.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_invoice`

Agenda uma nota fiscal de serviço (NFSe) para uma cobrança, parcelamento ou cliente. Atenção: na data programada será enviada à prefeitura e pode ser enviada ao cliente final.

**Exemplo de pedido:** "Agende uma nota fiscal de R$ 500,00 para a cobrança pay_080225913252 com emissão em 2027-02-15."

- **Grupo:** `invoices`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("invoices")`
- **Métodos do SDK:** `Invoices.Create`

#### Exemplo de prévia de confirmação

```text
Schedule Asaas fiscal invoice
Environment: sandbox
Account: sandbox
Value: R$ 500.00 (quinhentos reais)
Effective date: 2027-02-15
Service: "Analise de sistemas"
Payment: pay_080225913252
--- BEGIN DESCRIPTION (1 lines, 23 chars) ---
> Consultoria de software
--- END DESCRIPTION ---
--- BEGIN OBSERVATIONS (1 lines, 19 chars) ---
> Referente a 02/2027
--- END OBSERVATIONS ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `customer` | `string` | Não | Código do cliente tomador da nota (usado quando emitida avulsa). (ex.: `cus_000005401844`) |
| `effective_date` | `string` | Sim | Data prevista de emissão no formato AAAA-MM-DD. (ex.: `2027-02-15`) |
| `installment` | `string` | Não | Código do parcelamento vinculado à nota fiscal. (ex.: `inst_000001234567`) |
| `municipal_service_code` | `string` | Não | Código do serviço municipal conforme tabela da prefeitura. |
| `municipal_service_name` | `string` | Sim | Nome do serviço municipal conforme cadastro da prefeitura. |
| `observations` | `string` | Sim | Observações adicionais impressas na nota. (ex.: `Cliente preferencial`) |
| `payment` | `string` | Não | Código da cobrança vinculada à nota fiscal. (ex.: `pay_080225913252`) |
| `service_description` | `string` | Sim | Descrição detalhada do serviço prestado (obrigatório). (ex.: `Consultoria de software`) |
| `value` | `string` | Sim | Valor da nota fiscal em reais (por exemplo, "500.00"). (ex.: `150.00`) |

#### Retorno

Nota fiscal agendada com código e status SCHEDULED.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_invoices`

Lista notas fiscais de serviço da conta ou consulta uma nota específica por invoice_id.

**Exemplo de pedido:** "Liste as notas fiscais autorizadas deste mês."

- **Grupo:** `invoices`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("invoices")`
- **Métodos do SDK:** `Invoices.Get`, `Invoices.List`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de acessar documentos fiscais da conta.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `customer` | `string` | Não | - | Filtra notas fiscais de um cliente específico. (ex.: `cus_000005401844`) |
| `invoice_id` | `string` | Não | - | Código de uma nota fiscal específica para consultar apenas ela. (ex.: `inv_000001234567`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment` | `string` | Não | - | Filtra notas fiscais vinculadas a uma cobrança específica. (ex.: `pay_080225913252`) |
| `status` | `string` | Não | - | Filtra pela situação da nota (SCHEDULED, AUTHORIZED, CANCELED, ERROR, etc.). |

#### Retorno

Lista paginada de notas fiscais (ou detalhes de uma nota com links de PDF e XML).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_invoice`

Altera descrição, observações, valor ou data de emissão de uma nota fiscal ainda agendada. Campos omitidos mantêm o valor atual.

**Exemplo de pedido:** "Altere a data de emissão da nota agendada inv_000001234567 para 2027-02-20."

- **Grupo:** `invoices`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("invoices")`
- **Métodos do SDK:** `Invoices.Update`

#### Exemplo de prévia de confirmação

```text
Update Asaas fiscal invoice inv_000001234567
Environment: sandbox
Account: sandbox
Effective date: 2027-02-20
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `effective_date` | `string` | Não | Nova data prevista de emissão no formato AAAA-MM-DD. (ex.: `2027-02-15`) |
| `invoice_id` | `string` | Sim | Código da nota fiscal agendada a alterar (obrigatório). (ex.: `inv_000001234567`) |
| `observations` | `string` | Não | Novas observações da nota. (ex.: `Cliente preferencial`) |
| `service_description` | `string` | Não | Nova descrição do serviço. (ex.: `Consultoria de software`) |
| `value` | `string` | Não | Novo valor em reais. (ex.: `150.00`) |

#### Retorno

Nota fiscal atualizada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_mobile_recharges_info`

Lista recargas de celular feitas na conta, consulta uma recarga por recharge_id ou descobre a operadora e valores disponíveis para um número de celular.

**Exemplo de pedido:** "Quais valores de recarga estão disponíveis para o número 11999990000?"

- **Grupo:** `mobile_recharges`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("mobile_recharges")`
- **Métodos do SDK:** `MobileRecharges.FindProvider`, `MobileRecharges.Get`, `MobileRecharges.List`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `phone_number` | `string` | Não | - | Número de celular com DDD para descobrir operadora e valores disponíveis. (ex.: `11999990000`) |
| `recharge_id` | `string` | Não | - | Código de uma recarga específica para consultar. (ex.: `rec_000001234567`) |

#### Retorno

Lista de recargas, detalhe de uma recarga ou operadora e planos disponíveis.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_payment_link`

Cria um novo link de pagamento público hospedado no Asaas para compartilhar com clientes.

**Exemplo de pedido:** "Crie um link de pagamento Pix avulso chamado "Consultoria 1h" no valor de R$ 350,00."

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.Create`

#### Exemplo de prévia de confirmação

```text
Create Asaas payment link
Environment: sandbox
Account: sandbox
Name: "Consultoria 1h"
Billing type: PIX
Charge type: DETACHED
Notification enabled: false
Value: R$ 350.00 (trezentos e cinquenta reais)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Padrão | Descrição |
| --- | --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `billing_type` | `string` | Sim | `PIX` (Aceita Pix.); `BOLETO` (Aceita boleto bancário.); `CREDIT_CARD` (Aceita cartão de crédito na página do Asaas.); `UNDEFINED` (Cliente escolhe a forma de pagamento.) | - | Meio de pagamento aceito no link (obrigatório). |
| `charge_type` | `string` | Sim | `DETACHED` (Cobrança avulsa de valor único.); `RECURRENT` (Assinatura recorrente.); `INSTALLMENT` (Pagamento parcelado.) | - | Tipo de cobrança gerado pelo link (obrigatório). |
| `description` | `string` | Não | - | - | Descrição detalhada exibida na página do link. (ex.: `Consultoria mensal`) |
| `name` | `string` | Sim | - | - | Nome do produto ou serviço exibido no link (obrigatório). (ex.: `Maria Silva`) |
| `notification_enabled` | `boolean` | Não | - | `false` | Liga (true) ou desliga (false, padrão) avisos automáticos do Asaas para quem pagar pelo link. |
| `value` | `string` | Não | - | - | Valor em reais (por exemplo, "350.00"). (ex.: `150.00`) |

#### Retorno

Link de pagamento criado com a URL pública pronta para envio.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_payment_link`

Remove um link de pagamento (exclusão lógica, recuperável com asaas_restore_payment_link) ou remove permanentemente uma imagem dele quando image_id é informado.

**Exemplo de pedido:** "Remova o link de pagamento promocional lnk_000001234567."

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.Delete`, `PaymentLinks.DeleteImage`

#### Exemplo de prévia de confirmação

```text
Delete Asaas payment link lnk_000001234567 ("Consultoria 1h")
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `image_id` | `string` | Não | Código de uma imagem específica para remover apenas a imagem. (ex.: `img_000001234567`) |
| `payment_link_id` | `string` | Sim | Código do link de pagamento (obrigatório). (ex.: `lnk_000001234567`) |

#### Retorno

Confirmação da remoção do link ou da imagem.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_payment_links`

Lista links de pagamento da conta, consulta um link específico por payment_link_id ou lista as imagens dele.

**Exemplo de pedido:** "Liste todos os links de pagamento ativos da minha conta."

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.Get`, `PaymentLinks.GetImage`, `PaymentLinks.List`, `PaymentLinks.ListImages`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar os links de pagamento.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `active` | `boolean` | Não | - | Quando informado, filtra links ativos (true) ou inativos (false). |
| `image_id` | `string` | Não | - | Código de uma imagem específica do link. (ex.: `img_000001234567`) |
| `include_images` | `boolean` | Não | - | Quando true, inclui a lista de imagens cadastradas no link. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `name` | `string` | Não | - | Filtra links pelo nome. (ex.: `Maria Silva`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payment_link_id` | `string` | Não | - | Código de um link específico para consultar apenas ele. (ex.: `lnk_000001234567`) |

#### Retorno

Lista paginada de links de pagamento (ou detalhes e imagens de um link).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_restore_payment_link`

Restaura um link de pagamento removido anteriormente.

**Exemplo de pedido:** "Restaure o link de pagamento lnk_000001234567."

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.Restore`

#### Exemplo de prévia de confirmação

```text
Restore Asaas payment link lnk_000001234567 ("Consultoria 1h")
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `payment_link_id` | `string` | Sim | Código do link a restaurar (obrigatório). (ex.: `lnk_000001234567`) |

#### Retorno

Link de pagamento restaurado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_update_payment_link`

Altera nome, descrição, valor ou status ativo de um link de pagamento (preservando campos omitidos), ou define qual imagem é a principal.

**Exemplo de pedido:** "Desative o link de pagamento lnk_000001234567."

- **Grupo:** `payment_links`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("payment_links")`
- **Métodos do SDK:** `PaymentLinks.SetMainImage`, `PaymentLinks.Update`

#### Exemplo de prévia de confirmação

```text
Update Asaas payment link lnk_000001234567 ("Consultoria 1h")
Environment: sandbox
Account: sandbox
Active: true -> false
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `active` | `boolean` | Não | Ativa (true) ou desativa (false) o link. |
| `description` | `string` | Não | Nova descrição do link. (ex.: `Consultoria mensal`) |
| `main_image_id` | `string` | Não | Código da imagem já anexada a definir como capa principal. (ex.: `img_000001234567`) |
| `name` | `string` | Não | Novo nome do link. (ex.: `Maria Silva`) |
| `payment_link_id` | `string` | Sim | Código do link de pagamento (obrigatório). (ex.: `lnk_000001234567`) |
| `value` | `string` | Não | Novo valor em reais. (ex.: `150.00`) |

#### Retorno

Link de pagamento atualizado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_pix_recurring`

Cancela toda a recorrência de um Pix Recorrente (recurring_id) ou apenas uma parcela agendada (item_id). Não pode ser desfeito.

**Exemplo de pedido:** "Cancele o agendamento recorrente recpix_000001234567."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `PixRecurring.Cancel`, `PixRecurring.CancelItem`

#### Exemplo de prévia de confirmação

```text
Cancel recurring Pix recpix_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 0.00 (zero reais)
Status:
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `item_id` | `string` | Não | Código de uma única parcela agendada a cancelar. (ex.: `item_000001234567`) |
| `recurring_id` | `string` | Não | Código do Pix Recorrente inteiro a cancelar. (ex.: `recpix_000001234567`) |

#### Retorno

Recorrência ou parcela atualizada como cancelada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_pix_key`

Cria uma nova chave Pix na conta Asaas (normalmente chave aleatória EVP).

**Exemplo de pedido:** "Crie uma nova chave Pix aleatória na minha conta."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `Pix.CreateKey`

#### Exemplo de prévia de confirmação

```text
Create Pix key (EVP)
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Padrão | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `type` | `string` | Não | `EVP` | Tipo da chave Pix a criar (padrão EVP, chave aleatória). |

#### Retorno

Chave Pix criada com código, texto da chave e QR Code.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_pix_qr_code`

Cria um QR Code Pix estático para receber pagamentos vinculados a uma chave Pix da conta.

**Exemplo de pedido:** "Gere um QR Code Pix estático de R$ 80,00 para a chave pix@example.com."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `Pix.CreateStaticQRCode`

#### Exemplo de prévia de confirmação

```text
Create static Pix QR code
Environment: sandbox
Account: sandbox
Address key: "pix@example.com"
Value: R$ 80.00 (oitenta reais)
--- BEGIN DESCRIPTION (1 lines, 12 chars) ---
> Venda balcao
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `address_key` | `string` | Não | Chave Pix da conta que receberá os pagamentos. (ex.: `pix@example.com`) |
| `description` | `string` | Não | Descrição exibida ao pagador no banco. (ex.: `Consultoria mensal`) |
| `external_reference` | `string` | Não | Referência interna no seu sistema. (ex.: `PED-2027-001`) |
| `value` | `string` | Não | Valor fixo em reais (opcional; omita para deixar o pagador digitar). (ex.: `150.00`) |

#### Retorno

QR Code estático com código, imagem em base64 e texto Copia e Cola.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_delete_pix_resource`

Remove uma chave Pix (kind=key), remove um QR Code estático (kind=static_qr) ou cancela uma transação Pix agendada (kind=transaction). Atenção: excluir chave Pix ou QR Code estático não pode ser desfeito.

**Exemplo de pedido:** "Remova o QR Code Pix estático qr_000001234567."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `Pix.CancelTransaction`, `Pix.DeleteKey`, `Pix.DeleteStaticQRCode`

#### Exemplo de prévia de confirmação

```text
Delete static Pix QR code qr_000001234567
Environment: sandbox
Account: sandbox
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `id` | `string` | Sim | - | Código único da chave, QR Code ou transação agendada (obrigatório). (ex.: `id_000001234567`) |
| `kind` | `string` | Sim | `key` (Exclui uma chave Pix da conta.); `static_qr` (Exclui um QR Code Pix estático.); `transaction` (Cancela uma transação Pix agendada.) | Tipo de recurso Pix a remover ou cancelar (obrigatório). |

#### Retorno

Confirmação da remoção ou cancelamento.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_list_pix_transactions`

Lista transações Pix da conta (entradas, saídas e devoluções) ou consulta uma transação específica por transaction_id.

**Exemplo de pedido:** "Liste as últimas transações Pix concluídas na minha conta."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `Pix.GetTransaction`, `Pix.ListTransactions`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar o extrato detalhado de transações Pix.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `status` | `string` | Não | - | Filtra pelo status da transação (DONE, SCHEDULED, REFUSED, etc.). |
| `transaction_id` | `string` | Não | - | Código de uma transação Pix específica para consultar apenas ela. (ex.: `pix_000001234567`) |
| `type` | `string` | Não | - | Filtra pelo tipo (CREDIT, DEBIT, CREDIT_REFUND, DEBIT_REFUND). |

#### Retorno

Lista paginada de transações Pix (ou detalhes de uma transação com E2E e comprovante).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_manage_pix_automatic`

Cria ou cancela uma autorização de Pix Automático, ou agenda nova tentativa para uma instrução de pagamento recusada. Atenção: cancelar uma autorização não pode ser desfeito.

**Exemplo de pedido:** "Crie uma autorização mensal de Pix Automático de R$ 99,90 para o cliente cus_000005401844."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `PixAutomatic.CancelAuthorization`, `PixAutomatic.CreateAuthorization`, `PixAutomatic.RetryPaymentInstruction`

#### Exemplo de prévia de confirmação

```text
Pix Automático: create_authorization
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Contract ID: "CTR-2027-001"
Frequency: MONTHLY
Start date: 2027-02-01
Value: R$ 99.90 (noventa e nove reais e noventa centavos)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `action` | `string` | Sim | `create_authorization` (Cria nova autorização de Pix Automático.); `cancel_authorization` (Cancela uma autorização existente por id.); `retry_instruction` (Agenda nova tentativa para uma instrução por id.) | Operação de Pix Automático a executar (obrigatório). |
| `contract_id` | `string` | Não | - | Código do contrato no seu sistema (para create_authorization). (ex.: `CTR-2027-001`) |
| `customer_id` | `string` | Não | - | Código do cliente (para create_authorization). (ex.: `cus_000005401844`) |
| `due_date` | `string` | Não | - | Nova data agendada para retentativa no formato AAAA-MM-DD (para retry_instruction). (ex.: `2027-02-10`) |
| `frequency` | `string` | Não | - | Frequência do débito automático (por exemplo, MONTHLY). |
| `id` | `string` | Não | - | Código da autorização ou instrução (para cancel_authorization e retry_instruction). (ex.: `id_000001234567`) |
| `start_date` | `string` | Não | - | Data inicial da autorização no formato AAAA-MM-DD. (ex.: `2027-02-01`) |
| `value` | `string` | Não | - | Valor em reais da autorização. (ex.: `150.00`) |

#### Retorno

Autorização criada/cancelada ou confirmação do reagendamento da instrução.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_pix_automatic_info`

Consulta autorizações e instruções de pagamento do Pix Automático.

**Exemplo de pedido:** "Liste as autorizações ativas de Pix Automático."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `PixAutomatic.GetAuthorization`, `PixAutomatic.GetPaymentInstruction`, `PixAutomatic.ListAuthorizations`, `PixAutomatic.ListPaymentInstructions`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar dados de Pix Automático.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `id` | `string` | Não | - | Código da autorização ou instrução (para kind=get_authorization ou get_instruction). (ex.: `id_000001234567`) |
| `kind` | `string` | Sim | `list_authorizations` (Lista autorizações de Pix Automático.); `get_authorization` (Consulta uma autorização específica por id.); `list_instructions` (Lista instruções de cobrança do Pix Automático.); `get_instruction` (Consulta uma instrução específica por id.) | Tipo de consulta de Pix Automático (obrigatório). |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |

#### Retorno

Lista paginada ou detalhes da autorização/instrução conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_pix_info`

Consulta informações de Pix: chaves da conta, detalhe de uma chave, consulta de chave externa no DICT, cota de consultas (token bucket) ou decodificação de código Pix Copia e Cola.

**Exemplo de pedido:** "Decodifique este código Pix Copia e Cola para me mostrar quem vai receber e qual é o valor."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `Pix.DecodeQRCode`, `Pix.GetKey`, `Pix.ListKeys`, `Pix.LookupExternalKey`, `Pix.TokenBucket`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `key` | `string` | Não | - | Valor da chave Pix externa a consultar no DICT. (ex.: `pix@example.com`) |
| `key_id` | `string` | Não | - | Código da chave Pix da conta (para kind=get_key). (ex.: `key_000001234567`) |
| `key_type` | `string` | Não | - | Tipo da chave externa: CPF, CNPJ, EMAIL, PHONE ou EVP (para kind=lookup_external_key). |
| `kind` | `string` | Sim | `list_keys` (Lista as chaves Pix cadastradas na conta.); `get_key` (Consulta detalhes de uma chave Pix por key_id.); `lookup_external_key` (Consulta titular e banco de uma chave Pix externa no DICT.); `token_bucket` (Mostra a cota restante de consultas ao DICT.); `decode_qr_code` (Decodifica um código Pix Copia e Cola antes de pagar.) | Tipo de consulta Pix (obrigatório). |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `payload` | `string` | Não | - | Código Pix Copia e Cola para decodificar (para kind=decode_qr_code). (ex.: `00020101021226830014br.gov.bcb.pix...`) |

#### Retorno

Dados de chaves Pix, titular no DICT, cota restante ou QR Code decodificado conforme kind.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_pix_recurring_info`

Lista agendamentos de Pix Recorrente, consulta um agendamento por recurring_id ou lista suas parcelas agendadas.

**Exemplo de pedido:** "Mostre as parcelas agendadas do Pix Recorrente recpix_000001234567."

- **Grupo:** `pix`
- **Ligada por padrão:** Não
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** `sdkmcp.WithGroups("pix")`
- **Métodos do SDK:** `PixRecurring.Get`, `PixRecurring.List`, `PixRecurring.ListItems`

#### Exemplo de prévia de confirmação

```text
Exige confirmação humana antes de consultar agendamentos recorrentes de Pix.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `include_items` | `boolean` | Não | - | Quando true (junto com recurring_id), lista todas as parcelas individuais. |
| `limit` | `integer` | Não | mín. `1`; máx. `100` | Quantidade máxima de registros devolvidos nesta página (1 a 100, padrão 20). (ex.: `20`) |
| `offset` | `integer` | Não | mín. `0` | Posição inicial da página para continuar uma listagem (começa em 0). (ex.: `0`) |
| `recurring_id` | `string` | Não | - | Código de um Pix Recorrente específico. (ex.: `recpix_000001234567`) |

#### Retorno

Lista paginada de Pix Recorrente ou detalhes e itens de um agendamento.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_sandbox_simulate`

Executa uma simulação de teste sobre uma cobrança exclusivamente no ambiente Sandbox (confirmar pagamento, forçar vencimento, simular chargeback/disputa ou confirmar/falhar estorno). Sempre recusada em contas de produção.

**Exemplo de pedido:** "No sandbox, simule o pagamento da cobrança pay_080225913252."

- **Grupo:** `sandbox`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.WithGroups("sandbox")` e conta registrada no ambiente sandbox.
- **Métodos do SDK:** `Sandbox.ConfirmPayment`, `Sandbox.ConfirmRefund`, `Sandbox.FailRefund`, `Sandbox.ForceOverdue`, `Sandbox.SimulateChargeback`, `Sandbox.SimulateChargebackDispute`, `Sandbox.SimulateChargebackDisputeLose`, `Sandbox.SimulateChargebackDisputeWin`

#### Exemplo de prévia de confirmação

```text
Sandbox simulation: confirm_payment on payment pay_080225913252
Environment: sandbox
Account: sandbox
Customer: cus_000005401844 ("Maria Silva")
Value: R$ 150.00 (cento e cinquenta reais)
Due date: 2027-02-10
Current status: PENDING
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `action` | `string` | Sim | `confirm_payment` (Marca a cobrança como paga/confirmada.); `force_overdue` (Força a cobrança a ficar vencida (OVERDUE).); `simulate_chargeback` (Abre um chargeback simulado na cobrança.); `simulate_chargeback_dispute` (Avança o chargeback simulado para disputa.); `simulate_chargeback_dispute_win` (Encerra a disputa simulada como ganha.); `simulate_chargeback_dispute_lose` (Encerra a disputa simulada como perdida.); `confirm_refund` (Confirma um estorno pendente.); `fail_refund` (Simula falha em um estorno pendente.) | Ação de simulação a executar no Sandbox (obrigatório). |
| `payment_id` | `string` | Sim | - | Código da cobrança no Sandbox (obrigatório). (ex.: `pay_080225913252`) |

#### Retorno

Cobrança ou chargeback atualizado após a simulação no Sandbox.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `sandbox_only` | A conta selecionada é de produção. Escolha uma conta sandbox em asaas_list_accounts para rodar simulações. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_anticipation`

Cancela uma antecipação de recebíveis ainda pendente ou agendada. Pertence ao grupo isolado money_out.

**Exemplo de pedido:** "Cancele a antecipação pendente ant_000001234567."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Anticipations.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel Asaas anticipation ant_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 0.00 (zero reais)
Current status:
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `anticipation_id` | `string` | Sim | Código da antecipação a cancelar (obrigatório). (ex.: `ant_000001234567`) |

#### Retorno

Antecipação atualizada como cancelada.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_bill`

Cancela um pagamento de boleto ainda pendente ou agendado. Pertence ao grupo isolado money_out.

**Exemplo de pedido:** "Cancele o pagamento de boleto agendado bill_000001234567."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Bills.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel Asaas bill payment bill_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 0.00 (zero reais)
Current status:
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `bill_id` | `string` | Sim | Código do pagamento de boleto a cancelar (obrigatório). (ex.: `bill_000001234567`) |

#### Retorno

Registro do boleto atualizado como cancelado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_mobile_recharge`

Cancela uma recarga de celular ainda pendente. Pertence ao grupo isolado money_out.

**Exemplo de pedido:** "Cancele a recarga pendente rec_000001234567."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `MobileRecharges.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel Asaas mobile recharge rec_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 0.00 (zero reais)
Current status:
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `recharge_id` | `string` | Sim | Código da recarga a cancelar (obrigatório). (ex.: `rec_000001234567`) |

#### Retorno

Registro da recarga atualizado como cancelado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_cancel_transfer`

Cancela uma transferência pendente ou agendada antes de ser enviada ao banco. Pertence ao grupo isolado money_out.

**Exemplo de pedido:** "Cancele a transferência agendada trf_000001234567."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Transfers.Cancel`

#### Exemplo de prévia de confirmação

```text
Cancel Asaas transfer trf_000001234567
Environment: sandbox
Account: sandbox
Value: R$ 0.00 (zero reais)
Current status:
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `transfer_id` | `string` | Sim | Código da transferência a cancelar (obrigatório). (ex.: `trf_000001234567`) |

#### Retorno

Transferência atualizada com status cancelado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_anticipation`

Solicita a antecipação de recebíveis de uma cobrança ou parcelamento. Atenção: pertence ao grupo isolado money_out, movimenta dinheiro e cobra taxa de antecipação do Asaas.

**Exemplo de pedido:** "Solicite a antecipação da cobrança pay_080225913252."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Anticipations.Create`

#### Exemplo de prévia de confirmação

```text
MONEY OUT / FEE: Request anticipation
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Destination (target): payment pay_080225913252
Anticipated net value: R$ 142.50 (cento e quarenta e dois reais e cinquenta centavos) (fee: R$ 7.50 (sete reais e cinquenta centavos))
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `installment_id` | `string` | Não | Código do parcelamento a antecipar (informe este ou payment_id). (ex.: `inst_000001234567`) |
| `payment_id` | `string` | Não | Código da cobrança avulsa a antecipar (informe este ou installment_id). (ex.: `pay_080225913252`) |

#### Retorno

Antecipação criada com valor bruto, taxa, valor líquido e status.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_mobile_recharge`

Faz uma recarga de celular usando o saldo da conta Asaas. Atenção: pertence ao grupo isolado money_out, movimenta dinheiro e, após confirmada na operadora, não pode ser desfeita.

**Exemplo de pedido:** "Faça uma recarga de R$ 20,00 para o celular 11999990000."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `MobileRecharges.Create`

#### Exemplo de prévia de confirmação

```text
MONEY OUT: Mobile phone recharge
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Amount: R$ 20.00 (vinte reais)
Destination phone: "11999990000"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `phone_number` | `string` | Sim | Número do celular com DDD, só com números (obrigatório). (ex.: `11999990000`) |
| `value` | `string` | Sim | Valor da recarga em reais (por exemplo, "20.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Registro da recarga solicitada com operadora e status.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_create_transfer`

Envia uma transferência Pix ou TED saindo do saldo da conta Asaas. Atenção: pertence ao grupo isolado money_out, movimenta dinheiro real e, depois de concluída, não pode ser desfeita. Nunca é repetida automaticamente; falha de rede devolve uncertain_outcome.

**Exemplo de pedido:** "Transfira R$ 250,00 via Pix para a chave fornecedor@example.com."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Transfers.Create`

#### Exemplo de prévia de confirmação

```text
MONEY OUT: Create Asaas transfer
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Amount: R$ 250.00 (duzentos e cinquenta reais)
Destination: Pix (EMAIL): "fornecedor@example.com"
Rail: PIX
--- BEGIN DESCRIPTION (1 lines, 20 chars) ---
> Pagamento fornecedor
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `agency` | `string` | Não | - | Número da agência destino (para TED). (ex.: `1234`) |
| `bank_account` | `string` | Não | - | Número da conta destino sem dígito (para TED). (ex.: `56789`) |
| `bank_account_digit` | `string` | Não | - | Dígito verificador da conta destino (para TED). (ex.: `0`) |
| `bank_account_type` | `string` | Não | `CONTA_CORRENTE` (Conta corrente bancária para movimentação diária.); `CONTA_POUPANCA` (Conta poupança bancária de rendimento.) | Tipo da conta bancária destino (para TED). |
| `bank_code` | `string` | Não | - | Código de compensação do banco destino (para TED, por exemplo, "341"). (ex.: `341`) |
| `description` | `string` | Não | - | Descrição ou motivo da transferência. (ex.: `Consultoria mensal`) |
| `external_reference` | `string` | Não | - | Código da despesa ou lançamento no seu sistema interno. (ex.: `PED-2027-001`) |
| `operation_type` | `string` | Não | `PIX` (Transferência instantânea via chave Pix.); `TED` (Transferência bancária TED para agência e conta.) | Meio de envio da transferência (obrigatório). |
| `owner_cpf_cnpj` | `string` | Não | - | CPF ou CNPJ do titular da conta destino, só com números (para TED). (ex.: `11222333000181`) |
| `owner_name` | `string` | Não | - | Nome completo ou razão social do titular da conta destino (para TED). (ex.: `Fornecedor Exemplo Ltda`) |
| `pix_address_key` | `string` | Não | - | Chave Pix do destinatário (quando operation_type for PIX). (ex.: `fornecedor@example.com`) |
| `pix_address_key_type` | `string` | Não | `CPF` (Chave Pix do tipo CPF.); `CNPJ` (Chave Pix do tipo CNPJ.); `EMAIL` (Chave Pix do tipo e-mail.); `PHONE` (Chave Pix do tipo telefone celular.); `EVP` (Chave Pix aleatória (UUID).) | Tipo da chave Pix do destinatário. |
| `schedule_date` | `string` | Não | - | Data futura de agendamento no formato AAAA-MM-DD (omita para enviar agora). (ex.: `2027-02-15`) |
| `value` | `string` | Sim | - | Valor positivo em reais no formato texto (por exemplo, "250.00", obrigatório). (ex.: `150.00`) |

#### Retorno

Transferência criada com status, identificador E2E (quando Pix) e taxa.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_pay_bill`

Paga ou agenda um boleto bancário ou conta de consumo pela linha digitável usando o saldo da conta. Atenção: pertence ao grupo isolado money_out, movimenta dinheiro saindo da conta e, após liquidado, não pode ser desfeito.

**Exemplo de pedido:** "Pague o boleto com a linha digitável 23793381286000000000300000000400184340000015000."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Bills.Create`

#### Exemplo de prévia de confirmação

```text
MONEY OUT: Pay bill
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Amount: R$ 150.00 (cento e cinquenta reais)
Destination (digitable line): "23793381286000000000300000000400184340000015000"
--- BEGIN DESCRIPTION (1 lines, 16 chars) ---
> Energia eletrica
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `description` | `string` | Não | Descrição da conta paga para seu controle. (ex.: `Consultoria mensal`) |
| `external_reference` | `string` | Não | Código interno da despesa no seu sistema. (ex.: `PED-2027-001`) |
| `identification_field` | `string` | Sim | Linha digitável do boleto ou conta, só com números (obrigatório). (ex.: `23793381286000000000300000000400184340000015000`) |
| `schedule_date` | `string` | Não | Data futura para agendar o pagamento no formato AAAA-MM-DD. (ex.: `2027-02-15`) |
| `value` | `string` | Sim | Valor a pagar em reais quando o boleto permite ajuste. (ex.: `150.00`) |

#### Retorno

Registro do pagamento de boleto criado ou agendado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_pay_pix_qr_code`

Paga um código Pix Copia e Cola usando o saldo da conta. Atenção: pertence ao grupo isolado money_out, movimenta dinheiro instantaneamente e não pode ser desfeito. Nunca é repetida automaticamente.

**Exemplo de pedido:** "Pague este código Pix Copia e Cola usando o saldo da conta principal."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Pix.PayQRCode`

#### Exemplo de prévia de confirmação

```text
MONEY OUT: Pay Pix QR code
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Amount: R$ 80.00 (oitenta reais)
Destination: Pix receiver "Fornecedor Exemplo Ltda" (**.222.333/****-**) · key ""
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `description` | `string` | Não | Descrição para identificação no extrato. (ex.: `Consultoria mensal`) |
| `payload` | `string` | Sim | Código Pix Copia e Cola completo (obrigatório). (ex.: `00020101021226830014br.gov.bcb.pix...`) |
| `schedule_date` | `string` | Não | Data futura para agendar o pagamento no formato AAAA-MM-DD. (ex.: `2027-02-15`) |
| `value` | `string` | Sim | Valor em reais quando o QR Code permite informar ou alterar o valor. (ex.: `150.00`) |

#### Retorno

Transação Pix criada com status, identificador E2E e comprovante.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_refund_installment`

Estorna total ou parcialmente um parcelamento já pago. Atenção: pertence ao grupo isolado money_out, movimenta dinheiro devolvendo o valor ao cliente final e não pode ser desfeito após concluído.

**Exemplo de pedido:** "Estorne totalmente o parcelamento inst_000001234567."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `Installments.Refund`

#### Exemplo de prévia de confirmação

```text
MONEY OUT: Refund Asaas installment inst_000001234567
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Refund amount: R$ 100.00 (cem reais)
Destination (customer): cus_000005401844 ("Maria Silva")
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `installment_id` | `string` | Sim | Código do parcelamento a estornar (obrigatório). (ex.: `inst_000001234567`) |
| `value` | `string` | Não | Valor parcial a estornar em reais. Omita para estornar o valor total. (ex.: `150.00`) |

#### Retorno

Parcelamento atualizado com o estorno registrado.

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

### `asaas_refund_payment`

Estorna uma cobrança paga (estorno total, parcial ou via link de devolução de boleto). Atenção: pertence ao grupo isolado money_out, movimenta dinheiro devolvendo o valor ao cliente final e não pode ser desfeito após concluído. Nunca é repetida automaticamente em erro de rede.

**Exemplo de pedido:** "Estorne R$ 50,00 da cobrança pay_080225913252 com o motivo "desconto acordado com o cliente"."

- **Grupo:** `money_out` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Grupo isolado: exige `asaasmcp.WithMoneyOut()`, `sdkmcp.WithGroups("money_out")` e `sdkmcp.AllowWrite()` (ou AllowDelete() para cancelamentos).
- **Métodos do SDK:** `LeanPayments.Refund`, `Payments.Refund`, `Payments.RefundBankSlip`

#### Exemplo de prévia de confirmação

```text
MONEY OUT: Refund Asaas payment pay_080225913252
Environment: sandbox
Account: sandbox
Current balance: R$ 5000.00 (cinco mil reais)
Refund amount: R$ 50.00 (cinquenta reais)
Destination (customer): cus_000005401844 ("Maria Silva")
Bank slip: false
Lean: false
--- BEGIN DESCRIPTION (1 lines, 17 chars) ---
> Desconto acordado
--- END DESCRIPTION ---
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Nome dado à conta Asaas ao cadastrá-la no servidor MCP. Opcional quando há apenas uma conta; obrigatório quando há mais de uma. (ex.: `principal`) |
| `bank_slip` | `boolean` | Não | Quando true, inicia o fluxo de estorno de boleto bancário gerando o link para o cliente informar a conta. |
| `description` | `string` | Não | Motivo do estorno registrado no histórico. (ex.: `Consultoria mensal`) |
| `lean` | `boolean` | Não | Quando ligado (true), devolve apenas os campos principais da cobrança estornada, diminuindo o tamanho da resposta. |
| `payment_id` | `string` | Sim | Código da cobrança paga que será estornada (obrigatório). (ex.: `pay_080225913252`) |
| `value` | `string` | Não | Valor parcial a estornar em reais (por exemplo, "50.00"). Omita para estorno total. (ex.: `150.00`) |

#### Retorno

Cobrança atualizada com o estorno registrado ou link para o cliente informar dados bancários (no caso de boleto).

#### Erros comuns

| Código | Quando acontece |
| --- | --- |
| `account_not_found` | O nome de conta informado em account não está registrado para este usuário. Chame asaas_list_accounts para ver as contas disponíveis. |
| `invalid_arguments` | Algum parâmetro obrigatório está ausente ou fora do formato esperado (por exemplo, data fora de AAAA-MM-DD ou valor não positivo). Corrija conforme a mensagem. |
| `uncertain_outcome` | Houve falha de rede, timeout ou erro 5xx do Asaas após o envio. Não repita automaticamente; consulte a listagem ou o extrato no Asaas antes de agir. |
| `upstream_rejected` | O Asaas recusou a operação por regra de negócio (HTTP 4xx). Leia o detalhe retornado para ajustar os dados antes de tentar novamente. |

