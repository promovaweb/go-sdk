# Guia do Servidor MCP do Asaas

O módulo `github.com/promovaweb/go-sdk/connectors/asaas/mcp` (`package asaasmcp`) expõe a
API v3 do Asaas como ferramentas MCP (`asaas_*`) com permissões em duas camadas,
confirmação humana em ações que alteram dados ou movimentam dinheiro e isolamento
de contas por usuário.

## Perfil padrão (13 ferramentas, somente leitura)

Todas as ferramentas do perfil padrão usam `PermissionRead`, retornam
`environment` (`sandbox` ou `production`), usam o fuso `America/Sao_Paulo` para
datas e somam valores com `asaas.Money` (nunca `float64`):

| Ferramenta | Uso principal |
| --- | --- |
| `asaas_list_accounts` | Lista contas configuradas para o usuário autenticado (apelido, rótulo e ambiente) |
| `asaas_get_balance` | Consulta saldo atual em reais e por extenso |
| `asaas_payment_statistics` | Totais recebidos, pendentes ou vencidos por período ou filtro |
| `asaas_financial_summary` | Resumo financeiro do período (`today`, `this_week`, `this_month`, `last_month` ou datas) |
| `asaas_list_payments` | Lista cobranças com presets (`overdue`, `due_today`, `due_this_week`, `received_this_month`) e soma da página |
| `asaas_get_payment` | Detalhes de uma cobrança, status ao vivo, Pix copia e cola e linha digitável |
| `asaas_list_customers` | Busca clientes com CPF/CNPJ mascarado |
| `asaas_get_customer` | Consulta um cliente específico com CPF/CNPJ completo, cobranças e notificações |
| `asaas_list_subscriptions` | Lista assinaturas com soma da página |
| `asaas_get_subscription` | Detalhes de uma assinatura, cobranças e notas fiscais vinculadas |
| `asaas_list_transactions` | Extrato financeiro do período com créditos, débitos e saldo líquido da página |
| `asaas_list_installments` | Lista parcelamentos ou inspeciona um parcelamento e suas parcelas |
| `asaas_list_transfers` | Lista ou inspeciona transferências (sem expor `walletId`) |

## Grupos opcionais

Para liberar grupos extras, combine `sdkmcp.WithGroups(...)` com
`sdkmcp.AllowWrite()` ou `sdkmcp.AllowDelete()`:

- `customers`: criar, atualizar, apagar, restaurar clientes e ajustar notificações
- `payments`: criar, atualizar, apagar, restaurar, capturar, confirmar/desfazer recebimento em dinheiro, simular taxas, splits (sem `walletId`) e pré-autorização
- `installments`: criar e apagar parcelamentos
- `subscriptions`: criar, atualizar, apagar assinaturas e configurar NF automática
- `payment_links`: listar, criar, atualizar, apagar e restaurar links de pagamento
- `checkouts`: criar (URLs HTTPS públicas validadas) e cancelar sessões de checkout
- `pix`: chaves Pix, QR Code estático, decodificação, Pix Automático e Pix Recorrente
- `bills`: listar, inspecionar e simular boletos
- `anticipations`: listar, inspecionar, simular, limites e configuração de antecipação
- `mobile_recharges`: listar, inspecionar e consultar operadoras
- `invoices`: listar, agendar, atualizar, autorizar e cancelar notas fiscais
- `fiscal`: consultar informações fiscais, tabelas tributárias e preferências
- `integrations`: listar (com caminho de URL mascarado), criar, atualizar, remover backoff e apagar webhooks
- `account`: leitura segura de metadados da própria conta (`commercialInfo`, taxas, número da conta, status)
- `dunnings`: consultar, simular e cancelar negativações
- `credit_bureau`: listar e solicitar consultas Serasa
- `chargebacks`: listar e consultar chargebacks
- `sandbox`: simulações exclusivas de ambiente sandbox (recusadas em produção)
- `money_out` **(isolado)**: exige `asaasmcp.WithMoneyOut()` + `sdkmcp.AllowWrite()` + confirmação humana com valor por extenso em reais, destino completo e saldo atual. Cobre transferências (`asaas_create_transfer`, `asaas_cancel_transfer`), pagamento de Pix QR Code (`asaas_pay_pix_qr_code`), pagamento de contas (`asaas_pay_bill`, `asaas_cancel_bill`), recarga de celular (`asaas_create_mobile_recharge`, `asaas_cancel_mobile_recharge`), antecipações (`asaas_create_anticipation`, `asaas_cancel_anticipation`) e estornos (`asaas_refund_payment`, `asaas_refund_installment`).

## Cobertura das 224 operações do SDK

`OperationCatalog()` mapeia todas as **224 operações** exportadas dos 26 serviços
do `asaas.Client`:

- **175 operações** implementadas em ferramentas MCP reais, verificadas por teste de reflexão e roteamento HTTP (`TestCatalogCoversAllClientOperationsAndRoutes`).
- **49 operações** excluídas com motivo explícito:
  - 15 operações de subcontas, chaves de API e escrow (`Accounts.*`)
  - 10 operações de encerramento/edição de conta, `walletId` e documentos (`MyAccount.*`)
  - 8 operações com número de cartão/CVV ou upload/download de arquivos em `Payments.*` e `Payments.Lean.*`
  - 1 operação de tokenização de cartão (`CreditCards.Tokenize`)
  - 3 operações em `Installments.*` (cartão, PDF de carnê, splits com `walletId`)
  - 3 operações em `Subscriptions.*` (cartão e PDF de carnê)
  - 1 operação em `FiscalInfo.Save` (senhas fiscais e certificado digital em arquivo)
  - 1 operação em `PaymentLinks.UploadImage` (upload de imagem)
  - 2 operações em `Dunnings.*` (upload de documentos)
  - 1 operação em `Chargebacks.CreateDispute` (upload de documentos)
  - 1 operação em `Transfers.CreateInternal` (exige `walletId` interno)
  - 2 operações em `Sandbox.*` (aprovação e permissão de abertura de conta)
  - Total: 49 operações excluídas.

## Produção e Sandbox

Sem `asaasmcp.WithProduction()`, tanto `NewAccountRegistry()` quanto `NewServer()`
recusam contas marcadas com `asaas.Production`.

```go
reg := asaasmcp.NewAccountRegistry(asaasmcp.WithProduction())
_ = reg.Register("local", asaasmcp.Account{
    Alias:       "empresa",
    Label:       "Empresa",
    Environment: asaas.Production,
    Client:      prodClient,
})
srv, err := asaasmcp.NewServer(reg, nil, asaasmcp.WithProduction())
```
