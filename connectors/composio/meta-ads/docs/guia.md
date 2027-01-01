# Guia de uso do Meta Ads SDK para Go

Este pacote executa as **311 ferramentas** do toolkit Meta Ads na Composio (versão fixada `20261230_00`) e adiciona **7 atalhos seguros** para as tarefas do dia a dia.

## Atenção: dinheiro real e métodos diretos

Operações de anúncios na Meta envolvem **gasto real de verba**:

- **Atalhos nascem sempre pausados**: `CreatePausedCampaign` força `status: "PAUSED"` na campanha, no conjunto e no anúncio. Nenhum centavo é gasto até você chamar `ActivateObject` com `ConfirmActivation: true`.
- **Métodos diretos podem nascer ativos**: chamar diretamente `CreateCampaign`, `CreateAdSet` ou `CreateAd` passando `Status: "ACTIVE"` (ou omitindo o status quando a conta usar ativo como padrão) pode iniciar veiculação e gasto imediatamente. Prefira `CreatePausedCampaign` sempre que possível.
- **Tentativa única e confirmação de resposta**: todas as ações de escrita, ativação, pausa, ajuste de verba, envio de público e exclusão rodam em tentativa única, sem retry automático, e conferem a confirmação do provedor (`success: true`, `id` ou `num_received`). Resposta com `success: false` retorna `ErrWriteRejected`; resposta sem confirmação retorna `ErrWriteResultUncertain` sem marcar o resultado como aplicado.

## Moedas, tipo `Money` e tabela de unidades

A Meta Marketing API opera orçamentos e lances na **menor unidade da moeda da conta** (`currency_offset`). Consulte a referência oficial em [Meta Marketing API — Currencies](https://developers.facebook.com/docs/marketing-api/currencies):

- **Moedas sem centavos (`offset = 1`)**: `CLP`, `COP`, `CRC`, `HUF`, `IDR`, `ISK`, `JPY`, `KRW`, `PYG`, `TWD` e `VND` (ex.: `NewMoney(2000, "JPY")` representa `JPY 2000`).
- **Moedas com centavos (`offset = 100`)**: `BRL`, `USD`, `EUR`, `GBP`, `MXN` e demais moedas suportadas na tabela oficial (ex.: `NewMoney(5000, "BRL")` representa `BRL 50.00`).
- **Moeda desconhecida é recusada**: `CurrencyOffset` e `NewMoney` retornam `ErrUnknownCurrency` para qualquer código fora da tabela oficial, sem assumir `100`.
- **Limite seguro de precisão (`MaxSafeMoneyUnits = 2^53`)**: como o esquema da Composio trafega campos de orçamento em JSON `number` (`float64`), `NewMoney` e `Validate` recusam valores acima de `9007199254740992` (`2^53`) com `ErrInvalidMoney` para evitar perda de precisão.
- **Conferência de conta e moeda**: antes de criar campanha, ativar, ajustar orçamento ou gerar relatório, o SDK confere o `account_id` real do objeto (recusando divergência com `ErrAccountMismatch` ou ausência com `ErrUnrecognizedResponse`) e valida a moeda contra a conta (`ErrCurrencyMismatch`).

### Tabela de unidades por campo e ação

| Ação Composio | Campo | Unidade enviada pelo SDK | Frase na descrição da Composio | Referência oficial |
| --- | --- | --- | --- | --- |
| `METAADS_CREATE_CAMPAIGN` | `daily_budget`, `lifetime_budget` | Menor unidade da moeda da conta (`offset = 1` ou `100`) | *"Average daily budget in account currency."* / *"Lifetime budget limit in account currency."* | [Campaign](https://developers.facebook.com/docs/marketing-api/reference/ad-campaign-group) · [Currencies](https://developers.facebook.com/docs/marketing-api/currencies) · [Composio](https://docs.composio.dev/toolkits/metaads) |
| `METAADS_UPDATE_CAMPAIGN` | `daily_budget`, `lifetime_budget`, `spend_cap` | Menor unidade da moeda da conta (`offset = 1` ou `100`) | *"Updated spend cap for the campaign in account currency (minimum value $100 USD)."* | [Campaign](https://developers.facebook.com/docs/marketing-api/reference/ad-campaign-group) · [Currencies](https://developers.facebook.com/docs/marketing-api/currencies) |
| `METAADS_CREATE_AD_SET` | `daily_budget`, `lifetime_budget`, `bid_amount` | Menor unidade da moeda da conta (`offset = 1` ou `100`) | *"Bid amount in cents."* / *"Average daily budget for this ad set in account currency."* | [Ad Set](https://developers.facebook.com/docs/marketing-api/reference/ad-campaign) · [Currencies](https://developers.facebook.com/docs/marketing-api/currencies) |
| `METAADS_CREATE_AD` | `bid_amount` | Menor unidade da moeda da conta (`offset = 1` ou `100`) | *"Bid amount in cents (overrides ad set bid)"* | [Ad](https://developers.facebook.com/docs/marketing-api/reference/adgroup) · [Currencies](https://developers.facebook.com/docs/marketing-api/currencies) |
| `METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE` | `budget_value` (`ABSOLUTE`) | Menor unidade da moeda da conta (`offset = 1` ou `100`) | *"Meta's ad-set reference gives the example that 140 could be $140 or 140%."* | [Budget Schedule](https://developers.facebook.com/docs/marketing-api/reference/ad-campaign/budget_schedules/) · [Composio](https://docs.composio.dev/toolkits/metaads) |
| `METAADS_UPDATE_AD_ACCOUNT` *(método direto, fora dos atalhos)* | `spend_cap` | **Denominação padrão** (ex.: `23.50` para USD $23.50; `0` = sem limite) | *"Value specified in standard denomination of the currency, e.g. 23.50 for USD $23.50."* | [Ad Account](https://developers.facebook.com/docs/marketing-api/reference/ad-account) · [Composio](https://docs.composio.dev/toolkits/metaads) |

## Atalhos disponíveis

### 1. `CreatePausedCampaign`
Cria campanha (e opcionalmente conjunto e anúncio) sempre em `PAUSED`, validando todos os `Money` contra a moeda da conta antes da primeira escrita. Se falhar em etapa posterior, devolve os IDs já criados junto com `LogIDs`, `Raws` e o erro.

### 2. `ActivateObject` e `PauseObject`
- `ActivateObject` aceita `ObjectType` (`CAMPAIGN`, `AD_SET` ou `AD`) e confere se o `account_id` do objeto coincide com `AccountID` (quando informado).
- **Campanha (`CAMPAIGN`) e Conjunto (`AD_SET`)**: lê os conjuntos e anúncios filhos (incluindo o orçamento de cada conjunto em contas ABO). Quando a Meta omite uma lista vazia (`adsets` ou `ads`), o SDK confirma por leitura própria (`ListAdSets` / `ListAds`); só recusa com `ErrIncompleteActivationPreview` se não conseguir ler todos ou se a lista vier truncada (`paging.next`).
- **Anúncio sozinho (`AD`)**: lê também o conjunto pai (`ParentAdSet`) e a campanha pai (`ParentCampaign`), informa qual orçamento alimenta o anúncio (`EffectiveBudgetSource`, `EffectiveDailyBudget`, `EffectiveLifetimeBudget`) e só coloca o anúncio em `WillSpendIDs` se **ambos** campanha e conjunto estiverem `ACTIVE` (caso contrário, lista os pais pausados em `PausedChildren`).
- Use `DryRun: true` para ver a prévia sem ativar. Sem `DryRun`, exige `ConfirmActivation: true` (`ErrActivationConfirmationRequired`). Só marca `Activated: true` após `success: true`.
- `PauseObject` altera o objeto para `PAUSED` em tentativa única e confirma `success: true`.

### 3. `AdjustBudget`
Atende **campanha (`CAMPAIGN`)** e **conjunto (`AD_SET`)**:
- Em `CAMPAIGN`: atualiza `DailyBudget`, `LifetimeBudget` ou `SpendCap` via `UpdateCampaign`, ou agenda aumento temporário via `TemporarySchedule` (`CreateAdObjectBudgetSchedule`).
- Em `AD_SET`: o toolkit Meta Ads da Composio expõe apenas aumento temporário de orçamento (`TemporarySchedule` via `CreateAdObjectBudgetSchedule`), com `StartTime` no futuro alinhado a 15 minutos e `EndTime` pelo menos 3 horas depois. Tentar atualização permanente em `AD_SET` retorna `ErrUnsupportedAdSetBudgetUpdate`.
- **Confirmação obrigatória (`ConfirmBudgetChange: true`)**: exigida para qualquer aumento de orçamento/teto, **troca entre orçamento diário e total** ou agendamento temporário (`ErrBudgetChangeConfirmationRequired`).
- **Por que não há remoção de `spend_cap` em campanha**: na [documentação oficial de Campaign](https://developers.facebook.com/docs/marketing-api/reference/ad-campaign-group), `spend_cap: 0` vale apenas para conta de anúncios (`UpdateAdAccount`), enquanto campanhas exigem mínimo equivalente a $100 USD e não aceitam `0`. Como a ação `METAADS_UPDATE_CAMPAIGN` na Composio aceita apenas `number` (e não string vazia nem `spend_cap_action`), o atalho não oferece remoção de `spend_cap` para evitar erro ou comportamento inesperado; remova o limite pelo Gerenciador de Anúncios ou use `UpdateAdAccount` com `spend_cap_action: "delete"` quando o limite for no nível da conta.

### 4. `InsightsReport`
Busca relatório paginado por período (`Since`/`Until` ou `DatePreset`), validando `AccountID` contra o `account_id` do objeto e informando `Currency`, `Timezone` e o modo de atribuição usado:
- **Padrão igual ao Gerenciador de Anúncios**: envia `use_account_attribution_setting: true` (`AttributionSource: "account"`) quando `AttributionWindows` não é informado.
- `Spend` e valores de `Results` (`actions`) são preservados como texto exato, sem passar por `float64`. Métricas ausentes ficam `nil` (nunca `0`).
- Paginação completa por cursor `after` com detecção de cursor repetido (`ErrRepeatedCursor`) e `Truncated` em cortes por `MaxRows`/`MaxPages`.

### 5. `FetchLeads`
Baixa leads paginados de um anúncio ou formulário (`SourceObjectID`). `Lead` e `LeadsResult` ocultam os dados pessoais em `String()`, `GoString()`, `%+v` e `%#v`.

### 6. `CreateCustomerAudience` (LGPD e SHA-256)
> **Aviso legal (LGPD / proteção de dados):** você precisa ter **autorização explícita e base legal válida** dos contatos antes de enviar dados pessoais para públicos personalizados da Meta.

O SDK normaliza e aplica **SHA-256 (UTF-8, hex minúsculo)** localmente antes do envio:
- **E-mail (`NormalizeEmail`)**: remove espaços nas pontas e converte para minúsculas, preservando pontos e `+`.
- **Telefone (`NormalizePhone`)**: exige código do país explícito começando com `+` (ex.: `+55 11 99999-8888` → `5511999998888`). Telefones sem `+` são recusados com `ErrInvalidPhone`, sem adivinhar DDI.
- **Nome e sobrenome (`NormalizeName`)**: segue a normalização oficial UTF-8 da Meta — converte para minúsculas mantendo letras Unicode com acento (`á`, `é`, `ç`, `ñ`), removendo espaços, pontuação, dígitos e símbolos.
- **`ExternalID`**: enviado sem hash, conforme a documentação da Meta.
- Envio em lotes de até **10.000 contatos** com objeto `session` automático quando houver múltiplos lotes e conferência da resposta de cada lote.

### 7. `DeleteObject`
Apaga `CAMPAIGN`, `AD_SET`, `AD`, `AD_CREATIVE` ou `CUSTOM_AUDIENCE` em tentativa única, exigindo `ConfirmDelete: true` (`ErrDeleteConfirmationRequired`) e confirmando `success: true`.

## Segredos e dados sensíveis em respostas cruas

Algumas ferramentas de baixo nível retornam dados sensíveis em `ToolResult.Data`:
- `GetPageAccounts` (`METAADS_GET_PAGE_ACCOUNTS`) pode retornar **Page access tokens**.
- `GetBusinessCreditCards`, `GetBusinessExtendedCredit` e `ListBusinessInvoices` expõem dados financeiros e de faturamento.
- Nunca grave `ToolResult.Data` ou `Raw` em logs públicos.
