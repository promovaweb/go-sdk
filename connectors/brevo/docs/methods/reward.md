# Reward (Brevo SDK para Go)

Gerencia recompensas, vales, resgates e atribuições de benefícios em programas de fidelidade.

### Reward.CompleteRedeemTransaction

Conclui uma solicitação de resgate de voucher que ainda estava pendente em um programa de fidelidade. Esta operação efetiva o uso da recompensa do cliente e altera o saldo ou o estado do voucher.

**Quando usar:** Em fluxos de resgate em duas etapas, após confirmar o pagamento do pedido e precisar finalizar o consumo do voucher reservado.

**Rota da API:** `POST /loyalty/offer/programs/{pid}/rewards/redeem/{tid}/complete`

```go
func (s *RewardService) CompleteRedeemTransaction(ctx context.Context, programID string, transactionID string) (Redeem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde o voucher foi emitido. |
| `transactionID` | `string` | Sim | Identificador da transação de resgate que será finalizada. |

**Retorno:** `(Redeem, *Response, error)`. Devolve os dados atualizados do resgate concluído (Redeem), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CancelledAt` | `string` | Data e hora em que o resgate foi cancelado, se aplicável. |
| `CompletedAt` | `string` | Data e hora em que o resgate foi concluído com sucesso. |
| `ContactID` | `int64` | Identificador numérico único do contato que solicitou o resgate. |
| `CreatedAt` | `string` | Data e hora em que a solicitação de resgate foi criada. |
| `DebitTransactionID` | `string` | Identificador único da transação de débito associada ao resgate. |
| `ExpiresAt` | `string` | Data e hora em que a solicitação de resgate expira se não for concluída. |
| `ID` | `string` | Identificador único da solicitação de resgate. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `Meta` | `map[string]any` | Metadados adicionais associados ao resgate. |
| `RejectReason` | `string` | Motivo informado caso o resgate tenha sido rejeitado. |
| `RejectedAt` | `string` | Data e hora em que o resgate foi rejeitado, se aplicável. |
| `RewardAttributionID` | `string` | Identificador único da atribuição de recompensa que está sendo resgatada. |
| `Status` | `string` | Situação atual da solicitação de resgate. |
| `UpdatedAt` | `string` | Data e hora da última atualização da solicitação de resgate. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
redeem, _, err := client.Reward.CompleteRedeemTransaction(ctx, "prog-exemplo-01", "txn-exemplo-01")
if err != nil {
	return err
}
fmt.Println(redeem)
```

### Reward.CreateOffer

Cria uma nova oferta de recompensa dentro de um programa de fidelidade, definindo como ela aparece internamente e para os clientes.

**Quando usar:** Para cadastrar um novo benefício no catálogo de fidelidade, definindo título interno, descrição visível e imagem para o cliente.

**Rota da API:** `POST /loyalty/offer/programs/{pid}/offers`

```go
func (s *RewardService) CreateOffer(ctx context.Context, programID string, req RewardCreateOfferParams) (RewardCreateOfferResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a nova oferta vai pertencer. |
| `req.Name` | `string` | Sim | Nome interno usado pela sua equipe para identificar a recompensa no painel. |
| `req.PublicDescription` | `string` | Não | Texto explicativo exibido ao cliente final sobre o que a recompensa oferece. |
| `req.PublicImage` | `string` | Não | Endereço (URL) da imagem pública que ilustra a recompensa para o cliente. |
| `req.PublicName` | `string` | Não | Nome visível ao cliente final na vitrine ou área de fidelidade. |

**Retorno:** `(RewardCreateOfferResult, *Response, error)`. Devolve os dados da oferta de recompensa criada (RewardCreateOfferResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da recompensa criada. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade ao qual a recompensa pertence. |
| `Name` | `string` | Nome interno da recompensa. |
| `PublicDescription` | `string` | Descrição pública exibida aos clientes. |
| `PublicImage` | `string` | Endereço da imagem pública da recompensa. |
| `PublicName` | `string` | Nome público exibido aos clientes. |
| `CreatedAt` | `string` | Data e hora em que a oferta de recompensa foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização da recompensa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
offer, _, err := client.Reward.CreateOffer(ctx, "prog-exemplo-01", brevo.RewardCreateOfferParams{
	Name:              "desconto-10-pct",
	PublicName:        "10% de desconto",
	PublicDescription: "Válido na próxima compra acima de 100 reais.",
	PublicImage:       "https://app.example.com/imagens/cupom-10.png",
})
if err != nil {
	return err
}
fmt.Println(offer)
```

### Reward.CreateVoucher

Emite e atribui um voucher de recompensa a um contato ou assinatura de fidelidade. Esta operação movimenta benefícios de fidelidade da conta e entrega um voucher utilizável ao cliente.

**Quando usar:** Ao premiar um cliente que atingiu uma meta, fez aniversário ou concluiu uma campanha, emitindo um voucher pronto para uso.

**Rota da API:** `POST /loyalty/offer/programs/{pid}/rewards/attribute`

```go
func (s *RewardService) CreateVoucher(ctx context.Context, programID string, req RewardCreateVoucherParams) (RewardCreateVoucherResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde o voucher será criado. |
| `req.Code` | `string` | Não | Código personalizado gerado para o cliente usar ou identificar o voucher. |
| `req.ContactID` | `*int64` | Não | Identificador numérico do contato que vai receber o voucher (exige informar este campo ou a assinatura de fidelidade). |
| `req.ExpirationDate` | `string` | Não | Data limite a partir da qual o voucher deixa de ter validade. |
| `req.LoyaltySubscriptionID` | `string` | Sim | Identificador da assinatura de fidelidade que vai receber o voucher (alternativa ao identificador do contato). |
| `req.Meta` | `map[string]any` | Não | Mapa de dados extras em chave e valor associados ao voucher para controle interno. |
| `req.RewardID` | `string` | Sim | Identificador da recompensa configurada no programa que origina este voucher. |
| `req.Value` | `Decimal` | Não | Valor atribuído ao voucher conforme a configuração da recompensa escolhida. |
| `req.ValidFrom` | `string` | Não | Data a partir da qual o cliente passa a poder usar o voucher. |

**Retorno:** `(RewardCreateVoucherResult, *Response, error)`. Devolve os dados do voucher atribuído (RewardCreateVoucherResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `string` | Código gerado para o voucher atribuído. |
| `ConsumedAt` | `string` | Data e hora em que o voucher foi utilizado pelo cliente, quando já consumido. |
| `ContactID` | `int64` | Identificador numérico do contato que recebeu o voucher. |
| `CreatedAt` | `string` | Data e hora em que o voucher foi criado. |
| `ExpirationDate` | `string` | Data de expiração do voucher. |
| `ID` | `string` | Identificador único do voucher atribuído. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade ao qual o voucher pertence. |
| `Meta` | `map[string]any` | Dados extras associados à definição do voucher. |
| `RewardID` | `string` | Identificador único da definição de recompensa vinculada. |
| `UpdatedAt` | `string` | Data e hora da última atualização do voucher. |
| `Value` | `Decimal` | Valor atribuído ao voucher conforme a configuração da recompensa. |
| `ValidFrom` | `string` | Data a partir da qual o voucher se torna válido. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
contactID := int64(42)
voucher, _, err := client.Reward.CreateVoucher(ctx, "prog-exemplo-01", brevo.RewardCreateVoucherParams{
	RewardID:       "rew-exemplo-01",
	ContactID:      &contactID,
	Code:           "EXEMPLO10",
	Value:          brevo.Decimal("10.00"),
	ExpirationDate: "2026-12-31T23:59:59Z",
})
if err != nil {
	return err
}
fmt.Println(voucher)
```

### Reward.Get

Consulta os detalhes de uma recompensa específica de um programa de fidelidade.

**Quando usar:** Para consultar as regras, os textos e os parâmetros de uma recompensa específica antes de exibi-la no checkout ou no aplicativo.

**Rota da API:** `GET /loyalty/offer/programs/{pid}/rewards/{rid}`

```go
func (s *RewardService) Get(ctx context.Context, programID string, rewardID string, opts *RewardGetOptions) (RewardGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a recompensa pertence. |
| `rewardID` | `string` | Sim | Identificador único da recompensa que será consultada. |
| `opts.Version` | `string` | Não | Versão da configuração da recompensa que você deseja consultar (por exemplo, rascunho ou ativa). |

**Retorno:** `(RewardGetResult, *Response, error)`. Devolve as informações completas da recompensa (RewardGetResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AttributionPerConsumer` | `int64` | Número máximo de vezes que um mesmo consumidor pode receber esta recompensa. |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo vinculada à recompensa. |
| `Code` | `string` | Código único configurado para a recompensa. |
| `CodeCount` | `int64` | Quantidade total de códigos gerados para a recompensa. |
| `CodeGeneratorID` | `string` | Identificador único do gerador de códigos da recompensa. |
| `CodePoolID` | `string` | Identificador único do conjunto (pool) de códigos da recompensa. |
| `Config` | `string` | Configurações específicas aplicadas à recompensa. |
| `CreatedAt` | `string` | Data e hora em que a recompensa foi criada. |
| `DisabledAt` | `string` | Data em que a recompensa foi desativada, se aplicável. |
| `EndDate` | `string` | Data final de validade para atribuição da recompensa. |
| `ExpirationDate` | `string` | Data fixa de expiração da recompensa. |
| `ExpirationModifier` | `string` | Modificador de expiração, como startOfPeriod, para ajustar o vencimento ao início do dia, semana, mês ou ano. |
| `ExpirationUnit` | `string` | Unidade de tempo usada na validade da recompensa (como dia, semana, mês ou ano). |
| `ExpirationValue` | `int64` | Quantidade de dias, semanas, meses ou anos até a recompensa expirar. |
| `Generator` | `*RewardGetResultGenerator` | Detalhes do gerador de códigos associado à recompensa. |
| `ID` | `string` | Identificador único da recompensa. |
| `Limits` | `[]RewardGetResultLimitItem` | Regras de limite de atribuição e resgate configuradas para a recompensa. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade ao qual a recompensa pertence. |
| `Meta` | `map[string]any` | Metadados adicionais vinculados à definição da recompensa. |
| `Name` | `string` | Nome interno da recompensa. |
| `Products` | `[]RewardGetResultProductItem` | Lista de produtos elegíveis selecionados na definição da recompensa. |
| `PublicDescription` | `string` | Descrição pública da recompensa exibida ao cliente. |
| `PublicImage` | `string` | Endereço da imagem pública da recompensa. |
| `PublicName` | `string` | Nome público da recompensa exibido ao cliente. |
| `RedeemPerConsumer` | `int64` | Limite máximo de resgates permitidos por consumidor. |
| `RedeemRules` | `[]string` | Lista de regras configuradas para permitir o resgate da recompensa. |
| `RewardConfigs` | `*RewardGetResultRewardConfigs` | Configurações de atribuição, código e valor da recompensa. |
| `Rule` | `*RewardGetResultRule` | Regra de automação que define quando e como a recompensa é concedida. |
| `StartDate` | `string` | Data de início a partir da qual a recompensa pode ser atribuída. |
| `SubtractBalanceDefinitionID` | `string` | Identificador do saldo selecionado para sofrer débito ao resgatar ou atribuir a recompensa. |
| `SubtractBalanceStrategy` | `string` | Estratégia usada para descontar o saldo no resgate ou atribuição da recompensa. |
| `SubtractBalanceValue` | `int64` | Quantidade de saldo a descontar no resgate ou atribuição da recompensa. |
| `SubtractTotalBalance` | `bool` | Indica se todo o saldo disponível deve ser descontado na operação. |
| `TotalAttribution` | `int64` | Limite total de atribuições permitidas para esta recompensa. |
| `TotalRedeem` | `int64` | Limite total de resgates permitidos para esta recompensa. |
| `TriggerID` | `string` | Identificador da regra de gatilho associada à recompensa. |
| `Unit` | `string` | Unidade do saldo selecionada para a recompensa. |
| `UpdatedAt` | `string` | Data e hora da última atualização da recompensa. |
| `Value` | `Decimal` | Valor da métrica configurada na definição da recompensa. |
| `ValueType` | `string` | Tipo de configuração de valor selecionado para a recompensa. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
reward, _, err := client.Reward.Get(ctx, "prog-exemplo-01", "rew-exemplo-01", &brevo.RewardGetOptions{
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(reward)
```

### Reward.GetCodeCount

Consulta a quantidade de códigos disponíveis ou cadastrados em um lote (pool) de códigos de um programa de fidelidade.

**Quando usar:** Para monitorar o estoque de códigos promocionais em um lote e avisar a operação antes que os cupons acabem.

**Rota da API:** `GET /loyalty/offer/programs/{pid}/code-pools/{cpid}/codes-count`

```go
func (s *RewardService) GetCodeCount(ctx context.Context, programID string, codePoolID string) (RewardGetCodeCountResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade dono do lote de códigos. |
| `codePoolID` | `string` | Sim | Identificador do lote de códigos que você deseja verificar. |

**Retorno:** `(RewardGetCodeCountResult, *Response, error)`. Devolve a contagem de códigos do lote consultado (RewardGetCodeCountResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de códigos registrados. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
count, _, err := client.Reward.GetCodeCount(ctx, "prog-exemplo-01", "pool-exemplo-01")
if err != nil {
	return err
}
fmt.Println(count)
```

### Reward.ListOffers

Lista as ofertas de recompensa cadastradas em um programa de fidelidade, com possibilidade de filtrar por estado e versão.

**Quando usar:** Para montar a vitrine de benefícios disponíveis no programa de fidelidade filtrando por estado ou versão publicada.

**Rota da API:** `GET /loyalty/offer/programs/{pid}/offers`

```go
func (s *RewardService) ListOffers(ctx context.Context, programID string, opts *RewardListOffersOptions) (RewardListOffersResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade cujas ofertas serão listadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de ofertas retornadas por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para navegar pelas páginas de ofertas. |
| `opts.State` | `string` | Não | Filtra as ofertas pelo estado atual em que se encontram no programa. |
| `opts.Version` | `string` | Não | Versão das ofertas que devem ser retornadas na listagem. |

**Retorno:** `(RewardListOffersResult, *Response, error)`. Devolve a lista de ofertas encontradas (RewardListOffersResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]RewardListOffersResultItem` | Lista de ofertas de recompensa retornadas na página atual. |
| `TotalCount` | `int64` | Quantidade total de ofertas disponíveis para os filtros aplicados. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
offers, _, err := client.Reward.ListOffers(ctx, "prog-exemplo-01", &brevo.RewardListOffersOptions{
	Limit:   &limit,
	State:   "active",
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(offers)
```

### Reward.ListVouchers

Lista os vouchers atribuídos em um programa de fidelidade, permitindo filtrar por contato, recompensa ou metadados.

**Quando usar:** Para mostrar ao cliente os vouchers ativos na conta dele ou conferir benefícios já emitidos para uma campanha.

**Rota da API:** `GET /loyalty/offer/programs/{pid}/vouchers`

```go
func (s *RewardService) ListVouchers(ctx context.Context, programID string, opts *RewardListVouchersOptions) (RewardListVouchersResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde os vouchers serão buscados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de vouchers retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para paginar a lista de vouchers. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos vouchers retornados. |
| `opts.SortField` | `string` | Não | Nome do campo usado para ordenar a lista de vouchers retornada. |
| `opts.ContactID` | `*int64` | Não | Identificador numérico do contato para trazer apenas os vouchers atribuídos a ele. |
| `opts.MetadataKeyValue` | `string` | Não | Filtro por par chave e valor gravado nos metadados do voucher. |
| `opts.RewardID` | `string` | Não | Identificador da recompensa para filtrar apenas vouchers ligados a ela. |

**Retorno:** `(RewardListVouchersResult, *Response, error)`. Devolve a lista de vouchers encontrados (RewardListVouchersResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContactID` | `int64` | Identificador numérico do contato associado aos vouchers. |
| `ContactRewards` | `[]RewardListVouchersResultContactRewardItem` | Lista detalhada de todos os vouchers atribuídos a este contato. |
| `Count` | `int64` | Quantidade total de vouchers associados ao contato. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade do contato. |
| `LoyaltySubscriptionID` | `string` | Identificador da assinatura de fidelidade do contato. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(20)
contactID := int64(42)
vouchers, _, err := client.Reward.ListVouchers(ctx, "prog-exemplo-01", &brevo.RewardListVouchersOptions{
	Limit:     &limit,
	ContactID: &contactID,
	Sort:      "desc",
})
if err != nil {
	return err
}
fmt.Println(vouchers)
```

### Reward.RedeemVoucher

Cria uma solicitação de resgate de voucher para um cliente em um programa de fidelidade, podendo vinculá-la a um pedido e concluí-la na hora. Esta operação movimenta recompensas do cliente e pode consumir o voucher imediatamente quando o fechamento automático estiver ligado.

**Quando usar:** No fechamento de uma compra, para reservar ou aplicar imediatamente o voucher escolhido pelo cliente sobre o pedido.

**Rota da API:** `POST /loyalty/offer/programs/{pid}/rewards/redeem`

```go
func (s *RewardService) RedeemVoucher(ctx context.Context, programID string, req RewardRedeemVoucherParams) (Redeem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde o resgate será registrado. |
| `req.AttributedRewardID` | `string` | Não | Identificador único da recompensa já atribuída ao cliente que será resgatada. |
| `req.Code` | `string` | Não | Código do voucher apresentado pelo cliente para realizar o resgate. |
| `req.ContactID` | `*int64` | Não | Identificador numérico do contato que está resgatando a recompensa. |
| `req.LoyaltySubscriptionID` | `string` | Não | Identificador da assinatura de fidelidade vinculada ao cliente. |
| `req.Meta` | `map[string]any` | Não | Dados adicionais em chave e valor associados a esta solicitação de resgate. |
| `req.Order.Amount` | `Decimal` | Não | Valor total do pedido ao qual o resgate do voucher está ligado. |
| `req.Order.Billing.Address` | `string` | Não | Endereço de cobrança informado no pedido do cliente. |
| `req.Order.Billing.City` | `string` | Não | Cidade de cobrança do cliente. |
| `req.Order.Billing.CountryCode` | `string` | Não | Código do país no endereço de cobrança do cliente. |
| `req.Order.Billing.PaymentMethod` | `string` | Não | Meio de pagamento escolhido pelo cliente no pedido. |
| `req.Order.Billing.Phone` | `*int64` | Não | Número de telefone registrado nos dados de cobrança do cliente. |
| `req.Order.Billing.PostCode` | `*int64` | Não | Código postal (CEP) do endereço de cobrança do cliente. |
| `req.Order.Billing.Region` | `string` | Não | Estado ou região de cobrança do cliente. |
| `req.Order.ContactID` | `*int64` | Não | Identificador numérico do contato associado ao pedido. |
| `req.Order.Coupons` | `[]string` | Não | Lista de códigos de cupom aplicados ao pedido. |
| `req.Order.CreatedAt` | `string` | Não | Data e hora em que o pedido foi criado. |
| `req.Order.Email` | `string` | Não | Endereço de e-mail vinculado ao pedido. |
| `req.Order.ID` | `string` | Não | Identificador único do pedido na sua loja ou sistema. |
| `req.Order.Identifiers.ExtID` | `string` | Não | Identificador externo usado pelo seu sistema para referenciar o pedido ou o cliente. |
| `req.Order.Identifiers.LoyaltySubscriptionID` | `string` | Não | Identificador da assinatura de fidelidade vinculada ao pedido. |
| `req.Order.Products.Category` | `[]string` | Não | Lista de categorias às quais cada produto do pedido pertence. |
| `req.Order.Products.Price` | `Decimal` | Não | Preço unitário de cada produto incluído no pedido. |
| `req.Order.Products.ProductID` | `string` | Não | Identificador único de cada produto comprado no pedido. |
| `req.Order.Products.Quantity` | `Decimal` | Não | Quantidade comprada de cada produto no pedido. |
| `req.Order.Products.VariantID` | `string` | Não | Identificador da variação do produto (como cor ou tamanho). |
| `req.Order.Status` | `string` | Não | Situação atual do pedido (por exemplo, pago, pendente ou concluído). |
| `req.Order.StoreID` | `string` | Não | Identificador da loja ou unidade onde o pedido foi realizado. |
| `req.Order.UpdatedAt` | `string` | Não | Data e hora da última atualização registrada no pedido. |
| `req.RewardID` | `string` | Não | Identificador único da recompensa que está sendo resgatada. |
| `req.Ttl` | `*int64` | Não | Tempo de validade em segundos para que a solicitação de resgate permaneça aberta antes de expirar. |
| `req.AutoComplete` | `*bool` | Não | Indica se o resgate deve ser concluído automaticamente na mesma chamada, sem precisar de confirmação posterior. |

**Retorno:** `(Redeem, *Response, error)`. Devolve os dados da transação de resgate criada (Redeem), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CancelledAt` | `string` | Data e hora em que o resgate foi cancelado, se aplicável. |
| `CompletedAt` | `string` | Data e hora em que o resgate foi concluído com sucesso. |
| `ContactID` | `int64` | Identificador numérico único do contato que solicitou o resgate. |
| `CreatedAt` | `string` | Data e hora em que a solicitação de resgate foi criada. |
| `DebitTransactionID` | `string` | Identificador único da transação de débito associada ao resgate. |
| `ExpiresAt` | `string` | Data e hora em que a solicitação de resgate expira se não for concluída. |
| `ID` | `string` | Identificador único da solicitação de resgate. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `Meta` | `map[string]any` | Metadados adicionais associados ao resgate. |
| `RejectReason` | `string` | Motivo informado caso o resgate tenha sido rejeitado. |
| `RejectedAt` | `string` | Data e hora em que o resgate foi rejeitado, se aplicável. |
| `RewardAttributionID` | `string` | Identificador único da atribuição de recompensa que está sendo resgatada. |
| `Status` | `string` | Situação atual da solicitação de resgate. |
| `UpdatedAt` | `string` | Data e hora da última atualização da solicitação de resgate. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
contactID := int64(42)
autoComplete := true
redeem, _, err := client.Reward.RedeemVoucher(ctx, "prog-exemplo-01", brevo.RewardRedeemVoucherParams{
	Code:         "EXEMPLO10",
	ContactID:    &contactID,
	AutoComplete: &autoComplete,
	Order: &brevo.RewardRedeemVoucherParamsOrder{
		ID:     "PED-2026-0099",
		Amount: brevo.Decimal("120.00"),
		Email:  "ana@example.com",
	},
})
if err != nil {
	return err
}
fmt.Println(redeem)
```

### Reward.RevokeVouchers

Revoga vouchers já atribuídos aos clientes em um programa de fidelidade. Esta operação remove benefícios ativos de clientes e não pode ser desfeita.

**Quando usar:** Em casos de estorno de pedido, emissão indevida ou fraude, para cancelar vouchers que já haviam sido entregues aos clientes.

**Rota da API:** `DELETE /loyalty/offer/programs/{pid}/rewards/revoke`

```go
func (s *RewardService) RevokeVouchers(ctx context.Context, programID string, opts *RewardRevokeVouchersOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde os vouchers serão revogados. |
| `opts.AttributedRewardIDs` | `string` | Não | Identificadores das recompensas atribuídas que devem ser revogadas. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Reward.RevokeVouchers(ctx, "prog-exemplo-01", &brevo.RewardRevokeVouchersOptions{
	AttributedRewardIDs: "attr-exemplo-01,attr-exemplo-02",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Reward.Validate

Verifica se um voucher ou recompensa é válido e está apto para uso antes de efetivar o resgate no caixa ou na loja.

**Quando usar:** Antes de aplicar o desconto no carrinho ou no ponto de venda, para confirmar se o código ainda é válido para aquele cliente.

**Rota da API:** `POST /loyalty/offer/programs/{pid}/rewards/validate`

```go
func (s *RewardService) Validate(ctx context.Context, programID string, req RewardValidateParams) (RewardValidateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde a recompensa será validada. |
| `req.AttributedRewardID` | `string` | Não | Identificador único da recompensa atribuída ao cliente. |
| `req.Code` | `string` | Não | Código do voucher que precisa ser conferido. |
| `req.ContactID` | `*int64` | Não | Identificador numérico do contato dono da recompensa. |
| `req.LoyaltySubscriptionID` | `string` | Não | Identificador da assinatura de fidelidade associada ao cliente. |
| `req.PointOfSellID` | `string` | Não | Identificador do ponto de venda onde o cliente tenta usar o voucher. |
| `req.RewardID` | `string` | Não | Identificador único da recompensa no programa de fidelidade. |

**Retorno:** `(RewardValidateResult, *Response, error)`. Devolve o resultado da validação informando se a recompensa pode ser usada (RewardValidateResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Authorize` | `bool` | Indica com verdadeiro ou falso se a recompensa está autorizada para resgate. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
contactID := int64(42)
result, _, err := client.Reward.Validate(ctx, "prog-exemplo-01", brevo.RewardValidateParams{
	Code:          "EXEMPLO10",
	ContactID:     &contactID,
	PointOfSellID: "loja-online",
})
if err != nil {
	return err
}
fmt.Println(result)
```

