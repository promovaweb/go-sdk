# Balance (Brevo SDK para Go)

Gerencia definições de saldo, ordens de crédito e débito, transações e regras de vencimento do programa de fidelidade.

### Balance.BeginTransaction

Cria uma nova transação de crédito ou débito no saldo de fidelidade de um cliente (pontos ou moeda). Esta operação movimenta saldo e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Adequado ao reservar pontos ou créditos de fidelidade assim que um pedido é aberto e aguarda confirmação.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/transactions`

```go
func (s *BalanceService) BeginTransaction(ctx context.Context, programID string, req BalanceBeginTransactionParams) (Transaction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde a transação de saldo será registrada. |
| `req.Amount` | `Decimal` | Sim | Quantia da transação de saldo; valor positivo gera crédito e valor negativo gera débito quando TransactionType não for informado. |
| `req.TransactionType` | `string` | Não | Tipo explícito da movimentação de saldo: credit (crédito) ou debit (débito); se omitido, segue o sinal de Amount. |
| `req.BalanceDefinitionID` | `string` | Sim | Identificador único (UUID) da definição de saldo que receberá o crédito ou débito. |
| `req.ContactID` | `*int64` | Não | Identificador numérico do contato envolvido na transação; obrigatório quando LoyaltySubscriptionID não for informado. |
| `req.LoyaltySubscriptionID` | `string` | Não | Identificador da assinatura do cliente no programa de fidelidade; obrigatório quando ContactID não for informado. |
| `req.Meta` | `map[string]any` | Não | Metadados opcionais em chave e valor para guardar referências extras da transação (como número de pedido). |
| `req.Ttl` | `*int64` | Não | Tempo de vida em segundos para uma transação pendente expirar automaticamente se não for concluída (mínimo de 10 segundos quando informado). |
| `req.EventTime` | `string` | Não | Data e hora em que o evento da transação ocorreu, no formato ISO 8601 / RFC 3339. |
| `req.AutoComplete` | `*bool` | Não | Define se a transação já nasce concluída imediatamente (true) ou fica pendente aguardando CompleteTransaction ou CancelTransaction. |
| `req.BalanceExpiryInMinutes` | `*int64` | Não | Prazo de validade em minutos para o saldo creditado, maior que zero e aplicável apenas quando AutoComplete for verdadeiro. |

**Retorno:** `(Transaction, *Response, error)`. Retorna os detalhes da transação criada em Transaction, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único (UUID) da transação de saldo. |
| `Amount` | `Decimal` | Valor movimentado nesta transação de saldo. |
| `Balance` | `Decimal` | Saldo total do contato nessa definição de saldo após aplicar esta transação. |
| `TransactionType` | `string` | Tipo de movimentação realizada na transação. |
| `Meta` | `map[string]any` | Metadados opcionais em formato chave-valor associados à transação. |
| `Status` | `string` | Situação atual da transação de saldo. |
| `LoyaltyProgramID` | `string` | Identificador único (UUID) do programa de fidelidade vinculado. |
| `BalanceDefinitionID` | `string` | Identificador único (UUID) da definição de saldo movimentada. |
| `ContactID` | `int64` | Identificador numérico único do contato dono da transação. |
| `EventTime` | `string` | Data e hora opcionais em formato ISO 8601 de quando o fato gerador da transação ocorreu. |
| `RejectReason` | `string` | Motivo pelo qual a transação foi recusada, quando rejeitada. |
| `RejectedAt` | `string` | Data e hora em que a transação foi rejeitada, quando aplicável. |
| `ExpirationDate` | `string` | Data de validade dos pontos ou créditos desta transação, quando aplicável. |
| `CompletedAt` | `string` | Data e hora em que a transação foi concluída, quando aplicável. |
| `CancelledAt` | `string` | Data e hora em que a transação foi cancelada, quando aplicável. |
| `CreatedAt` | `string` | Data e hora em que a transação foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização registrada na transação. |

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
contactID := int64(101)
autoComplete := false
tx, _, err := client.Balance.BeginTransaction(ctx, "prog-01", brevo.BalanceBeginTransactionParams{
	Amount:              brevo.Decimal("50.00"),
	BalanceDefinitionID: "bal-def-01",
	ContactID:           &contactID,
	TransactionType:     "credit",
	AutoComplete:        &autoComplete,
})
if err != nil {
	return err
}
fmt.Println(tx.ID, tx.Status)
```

### Balance.CancelTransaction

Cancela uma transação pendente no saldo de fidelidade de um cliente, impedindo que o crédito ou débito seja efetivado. Esta operação altera estado financeiro de fidelidade e nunca é repetida automaticamente.

**Quando usar:** Necessário quando uma compra é estornada ou abandonada antes da efetivação e a reserva de pontos precisa ser desfeita.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/transactions/{tid}/cancel`

```go
func (s *BalanceService) CancelTransaction(ctx context.Context, programID string, transactionID string) (Transaction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a transação pertence. |
| `transactionID` | `string` | Sim | Identificador da transação de saldo pendente que será cancelada. |

**Retorno:** `(Transaction, *Response, error)`. Retorna a transação atualizada com o estado cancelado em Transaction, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único (UUID) da transação de saldo. |
| `Amount` | `Decimal` | Valor movimentado nesta transação de saldo. |
| `Balance` | `Decimal` | Saldo total do contato nessa definição de saldo após aplicar esta transação. |
| `TransactionType` | `string` | Tipo de movimentação realizada na transação. |
| `Meta` | `map[string]any` | Metadados opcionais em formato chave-valor associados à transação. |
| `Status` | `string` | Situação atual da transação de saldo. |
| `LoyaltyProgramID` | `string` | Identificador único (UUID) do programa de fidelidade vinculado. |
| `BalanceDefinitionID` | `string` | Identificador único (UUID) da definição de saldo movimentada. |
| `ContactID` | `int64` | Identificador numérico único do contato dono da transação. |
| `EventTime` | `string` | Data e hora opcionais em formato ISO 8601 de quando o fato gerador da transação ocorreu. |
| `RejectReason` | `string` | Motivo pelo qual a transação foi recusada, quando rejeitada. |
| `RejectedAt` | `string` | Data e hora em que a transação foi rejeitada, quando aplicável. |
| `ExpirationDate` | `string` | Data de validade dos pontos ou créditos desta transação, quando aplicável. |
| `CompletedAt` | `string` | Data e hora em que a transação foi concluída, quando aplicável. |
| `CancelledAt` | `string` | Data e hora em que a transação foi cancelada, quando aplicável. |
| `CreatedAt` | `string` | Data e hora em que a transação foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização registrada na transação. |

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
tx, _, err := client.Balance.CancelTransaction(ctx, "prog-01", "tx-9001")
if err != nil {
	return err
}
fmt.Println(tx.ID, tx.Status)
```

### Balance.CompleteTransaction

Conclui e efetiva uma transação pendente no saldo de fidelidade de um cliente, consolidando o crédito ou débito de pontos ou moeda. Esta operação movimenta saldo e nunca é repetida automaticamente.

**Quando usar:** Acionado assim que o pagamento é aprovado para confirmar em definitivo o crédito ou débito pendente no programa.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/transactions/{tid}/complete`

```go
func (s *BalanceService) CompleteTransaction(ctx context.Context, programID string, transactionID string) (Transaction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a transação pertence. |
| `transactionID` | `string` | Sim | Identificador da transação de saldo pendente que será efetivada. |

**Retorno:** `(Transaction, *Response, error)`. Retorna a transação concluída em Transaction, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único (UUID) da transação de saldo. |
| `Amount` | `Decimal` | Valor movimentado nesta transação de saldo. |
| `Balance` | `Decimal` | Saldo total do contato nessa definição de saldo após aplicar esta transação. |
| `TransactionType` | `string` | Tipo de movimentação realizada na transação. |
| `Meta` | `map[string]any` | Metadados opcionais em formato chave-valor associados à transação. |
| `Status` | `string` | Situação atual da transação de saldo. |
| `LoyaltyProgramID` | `string` | Identificador único (UUID) do programa de fidelidade vinculado. |
| `BalanceDefinitionID` | `string` | Identificador único (UUID) da definição de saldo movimentada. |
| `ContactID` | `int64` | Identificador numérico único do contato dono da transação. |
| `EventTime` | `string` | Data e hora opcionais em formato ISO 8601 de quando o fato gerador da transação ocorreu. |
| `RejectReason` | `string` | Motivo pelo qual a transação foi recusada, quando rejeitada. |
| `RejectedAt` | `string` | Data e hora em que a transação foi rejeitada, quando aplicável. |
| `ExpirationDate` | `string` | Data de validade dos pontos ou créditos desta transação, quando aplicável. |
| `CompletedAt` | `string` | Data e hora em que a transação foi concluída, quando aplicável. |
| `CancelledAt` | `string` | Data e hora em que a transação foi cancelada, quando aplicável. |
| `CreatedAt` | `string` | Data e hora em que a transação foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização registrada na transação. |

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
tx, _, err := client.Balance.CompleteTransaction(ctx, "prog-01", "tx-9001")
if err != nil {
	return err
}
fmt.Println(tx.ID, tx.Balance)
```

### Balance.CreateDefinition

Cria uma nova definição de saldo (como pontos ou cashback em moeda) dentro de um programa de fidelidade, configurando validade, arredondamento e limites. Esta operação nunca é repetida automaticamente.

**Quando usar:** Usado na configuração inicial de um programa de fidelidade para definir moedas internas, pontos ou cashback.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/balance-definitions`

```go
func (s *BalanceService) CreateDefinition(ctx context.Context, programID string, req BalanceCreateDefinitionParams) (BalanceDefinition, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde a nova definição de saldo será criada. |
| `req.BalanceAvailabilityDurationModifier` | `string` | Não | Regra que ajusta o momento exato de expiração dentro do período escolhido: noModification, startOfPeriod ou endOfPeriod. |
| `req.BalanceAvailabilityDurationUnit` | `string` | Não | Unidade de tempo usada para calcular a validade do saldo: day, week, month ou year. |
| `req.BalanceAvailabilityDurationValue` | `*int64` | Não | Quantidade de unidades de tempo até o saldo expirar. |
| `req.BalanceExpirationDate` | `string` | Não | Data fixa de expiração anual no formato dd/mm, usada como alternativa à validade por duração. |
| `req.BalanceOptionAmountOvertakingStrategy` | `string` | Não | Define o que acontece quando um crédito ultrapassa o saldo máximo: strict (recusa) ou partial (credita até atingir o teto). |
| `req.BalanceOptionCreditRounding` | `string` | Não | Regra de arredondamento aplicada em créditos: lower (para baixo), upper (para cima) ou natural (arredondamento comum). |
| `req.BalanceOptionDebitRounding` | `string` | Não | Regra de arredondamento aplicada em débitos: lower (para baixo), upper (para cima) ou natural (arredondamento comum). |
| `req.Description` | `string` | Não | Texto curto explicando como esse saldo funciona no programa de fidelidade. |
| `req.ImageRef` | `string` | Não | URL opcional de uma imagem que representa visualmente esta definição de saldo. |
| `req.MaxAmount` | `Decimal` | Não | Saldo máximo permitido para um contato nesta definição. |
| `req.MaxCreditAmountLimit` | `Decimal` | Não | Valor máximo de crédito permitido em uma única operação. |
| `req.MaxDebitAmountLimit` | `Decimal` | Não | Valor máximo de débito permitido em uma única operação. |
| `req.Meta.IsInternal` | `*bool` | Não | Indica se esta definição de saldo é apenas para controle interno e não deve aparecer diretamente ao cliente final. |
| `req.MinAmount` | `Decimal` | Não | Saldo mínimo permitido para um contato nesta definição. |
| `req.Name` | `string` | Sim | Nome da definição de saldo exibido no programa de fidelidade. |
| `req.Unit` | `string` | Sim | Unidade de medida do saldo, como POINTS ou uma moeda aceita (por exemplo, BRL, USD ou EUR). |

**Retorno:** `(BalanceDefinition, *Response, error)`. Retorna a definição de saldo criada em BalanceDefinition, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da definição de saldo. |
| `Name` | `string` | Nome da definição de saldo. |
| `Description` | `string` | Descrição curta sobre o uso da definição de saldo. |
| `ImageRef` | `string` | URL opcional da imagem associada à definição de saldo. |
| `Meta` | `map[string]any` | Metadados adicionais vinculados à definição de saldo. |
| `Unit` | `string` | Unidade de medida utilizada pelo saldo. |
| `MinAmount` | `Decimal` | Valor mínimo permitido para o saldo. |
| `MaxAmount` | `Decimal` | Valor máximo permitido para o saldo. |
| `MaxCreditAmountLimit` | `Decimal` | Valor máximo de crédito permitido por operação. |
| `MaxDebitAmountLimit` | `Decimal` | Valor máximo de débito permitido por operação. |
| `BalanceOptionAmountOvertakingStrategy` | `string` | Estratégia quando o crédito excede o saldo máximo (como permitir crédito parcial). |
| `BalanceOptionCreditRounding` | `string` | Regra de arredondamento usada em operações de crédito. |
| `BalanceOptionDebitRounding` | `string` | Regra de arredondamento usada em operações de débito. |
| `BalanceAvailabilityDurationValue` | `int64` | Quantidade de unidades de tempo até a expiração do saldo. |
| `BalanceAvailabilityDurationUnit` | `string` | Unidade de tempo da validade do saldo. |
| `BalanceAvailabilityDurationModifier` | `string` | Modificador que ajusta quando o saldo expira dentro da duração configurada. |
| `BalanceExpirationDate` | `string` | Data fixa anual de expiração no formato dd/mm. |
| `CreatedAt` | `string` | Data e hora em que a definição de saldo foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização da definição de saldo. |
| `DeletedAt` | `string` | Data e hora de exclusão da definição de saldo, quando excluída. |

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
def, _, err := client.Balance.CreateDefinition(ctx, "prog-01", brevo.BalanceCreateDefinitionParams{
	Name:        "Pontos Clube",
	Description: "Pontos acumulados em compras",
	Unit:        "POINTS",
	MinAmount:   brevo.Decimal("0"),
	MaxAmount:   brevo.Decimal("100000"),
})
if err != nil {
	return err
}
fmt.Println(def.ID, def.Name)
```

### Balance.CreateLimit

Cria uma regra de limite de crédito ou débito para uma definição de saldo em um programa de fidelidade. Esta operação altera regras de movimentação de saldo e nunca é repetida automaticamente.

**Quando usar:** Ajuda a restringir abusos ou controlar orçamento estabelecendo tetos de acúmulo ou resgate em uma janela de tempo.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits`

```go
func (s *BalanceService) CreateLimit(ctx context.Context, programID string, balanceDefID string, req BalanceCreateLimitParams) (BalanceLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo que receberá esta regra de limite. |
| `req.ConstraintType` | `string` | Sim | Define se o limite controla a quantidade de transações (transaction) ou a soma dos valores movimentados (amount). |
| `req.DurationUnit` | `string` | Sim | Unidade de tempo em que o limite é contabilizado: day, week, month ou year. |
| `req.DurationValue` | `int64` | Sim | Quantidade de unidades de tempo que formam a janela de controle deste limite. |
| `req.SlidingSchedule` | `*bool` | Não | Define se a janela de tempo do limite é móvel (true) ou reiniciada em períodos fixos de calendário (false). |
| `req.TransactionType` | `string` | Sim | Tipo de movimentação sujeita a este limite: credit (crédito) ou debit (débito). |
| `req.Value` | `int64` | Sim | Teto numérico máximo permitido dentro da janela configurada para o tipo de restrição escolhido. |

**Retorno:** `(BalanceLimit, *Response, error)`. Retorna o limite criado com seu UUID em BalanceLimit, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do limite de saldo. |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo à qual o limite pertence. |
| `TransactionType` | `string` | Indica se o limite se aplica a transações de crédito ou de débito. |
| `ConstraintType` | `string` | Tipo de restrição aplicada pelo limite (quantidade de transações ou valor). |
| `DurationValue` | `int64` | Quantidade de unidades de tempo cobertas pelo limite. |
| `DurationUnit` | `string` | Unidade de tempo da janela em que o limite atua. |
| `Value` | `Decimal` | Valor máximo permitido pela restrição configurada. |
| `SlidingSchedule` | `bool` | Indica se o limite é reiniciado periodicamente em janela móvel. |
| `CreatedAt` | `string` | Data e hora de criação do limite de saldo. |
| `UpdatedAt` | `string` | Data e hora da última alteração no limite de saldo. |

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
sliding := true
lim, _, err := client.Balance.CreateLimit(ctx, "prog-01", "bal-def-01", brevo.BalanceCreateLimitParams{
	ConstraintType:  "amount",
	TransactionType: "credit",
	DurationUnit:    "day",
	DurationValue:   1,
	Value:           500,
	SlidingSchedule: &sliding,
})
if err != nil {
	return err
}
fmt.Println(lim.ID, lim.Value)
```

### Balance.CreateOrder

Cria uma ordem de movimentação de saldo de fidelidade vinculada a um contato e a uma definição de saldo, com data de vencimento e expiração opcional. Esta operação movimenta saldo e nunca é repetida automaticamente.

**Quando usar:** Útil para agendar um lançamento futuro de pontos com data de liberação e expiração vinculadas a um pedido.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/create-order`

```go
func (s *BalanceService) CreateOrder(ctx context.Context, programID string, req BalanceCreateOrderParams) (BalanceCreateOrderResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde a ordem de saldo será registrada. |
| `req.Amount` | `Decimal` | Sim | Quantia da ordem de saldo; deve ser diferente de zero. |
| `req.BalanceDefinitionID` | `string` | Sim | Identificador único (UUID) da definição de saldo associada a esta ordem. |
| `req.ContactID` | `int64` | Sim | Identificador numérico do contato dono da ordem (deve ser maior ou igual a 1). |
| `req.DueAt` | `string` | Sim | Data e hora de vencimento da ordem no formato RFC 3339. |
| `req.ExpiresAt` | `string` | Não | Data e hora opcionais de expiração da ordem no formato RFC 3339. |
| `req.Meta` | `map[string]any` | Não | Metadados opcionais em chave e valor para anexar informações extras à ordem. |
| `req.Source` | `string` | Sim | Origem que gerou esta ordem de saldo: engine (motor automático) ou user (ação de usuário). |

**Retorno:** `(BalanceCreateOrderResult, *Response, error)`. Retorna os dados da ordem criada em BalanceCreateOrderResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Amount` | `Decimal` | Valor do pedido vinculado ao saldo (diferente de zero). |
| `BalanceDefinitionID` | `string` | Identificador único (UUID) opcional da definição de saldo associada. |
| `ContactID` | `int64` | Identificador numérico do contato que realizou o pedido (maior ou igual a 1). |
| `CreatedAt` | `string` | Data e hora de criação do pedido em formato RFC 3339. |
| `DueAt` | `string` | Data e hora futura de vencimento do pedido em formato RFC 3339. |
| `ExpiresAt` | `string` | Data e hora futura opcional de expiração do pedido em formato RFC 3339. |
| `ID` | `string` | Identificador único do pedido de saldo. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade associado ao pedido. |
| `Meta` | `map[string]any` | Metadados opcionais registrados no pedido. |
| `ProcessedAt` | `string` | Data e hora opcional em que o pedido foi processado em formato RFC 3339. |
| `TransactionID` | `string` | Identificador opcional da transação associada ao pedido. |
| `UpdatedAt` | `string` | Data e hora da última atualização do pedido em formato RFC 3339. |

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
res, _, err := client.Balance.CreateOrder(ctx, "prog-01", brevo.BalanceCreateOrderParams{
	Amount:              brevo.Decimal("120"),
	BalanceDefinitionID: "bal-def-01",
	ContactID:           101,
	DueAt:               "2026-06-01T12:00:00Z",
	ExpiresAt:           "2026-12-31T23:59:59Z",
	Source:              "order_checkout",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.CreateSubscription

Inicializa um saldo específico para a assinatura de um contato em um programa de fidelidade. Esta operação altera o estado da conta e nunca é repetida automaticamente.

**Quando usar:** Indicado ao habilitar uma nova carteira de pontos para um cliente que acabou de aderir ao programa de fidelidade.

**Rota da API:** `POST /loyalty/balance/programs/{pid}/subscriptions/{cid}/balances`

```go
func (s *BalanceService) CreateSubscription(ctx context.Context, programID string, contactID string, req BalanceCreateSubscriptionParams) (BalanceCreateSubscriptionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde a assinatura está registrada. |
| `contactID` | `string` | Sim | Identificador do contato ou da assinatura no programa de fidelidade que receberá o saldo. |
| `req.BalanceDefinitionID` | `string` | Sim | Identificador único (UUID) da definição de saldo que será ativada para esta assinatura. |

**Retorno:** `(BalanceCreateSubscriptionResult, *Response, error)`. Retorna o saldo criado para a assinatura em BalanceCreateSubscriptionResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do registro de saldo criado. |
| `Amount` | `Decimal` | Valor atual disponível neste saldo. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `OrganizationID` | `int64` | Identificador numérico da organização proprietária do programa. |
| `ContactID` | `int64` | Identificador numérico do contato dono do saldo. |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo associada. |
| `CreatedAt` | `string` | Data e hora de criação do saldo. |
| `ExpiresAt` | `string` | Data e hora de expiração do saldo. |
| `ConsumedAt` | `string` | Data e hora em que o saldo foi consumido pela última vez. |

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
res, _, err := client.Balance.CreateSubscription(ctx, "prog-01", "101", brevo.BalanceCreateSubscriptionParams{
	BalanceDefinitionID: "bal-def-01",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.DeleteDefinition

Exclui permanentemente uma definição de saldo de um programa de fidelidade. Esta ação não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Aplicado ao encerrar um tipo de saldo descontinuado que não deve mais receber movimentações no programa.

**Rota da API:** `DELETE /loyalty/balance/programs/{pid}/balance-definitions/{bdid}`

```go
func (s *BalanceService) DeleteDefinition(ctx context.Context, programID string, balanceDefID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo que será removida permanentemente. |

**Retorno:** `(*Response, error)`. Retorna a resposta HTTP da exclusão e um eventual erro.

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
resp, err := client.Balance.DeleteDefinition(ctx, "prog-01", "bal-def-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Balance.DeleteLimit

Exclui permanentemente uma regra de limite associada a uma definição de saldo. Esta ação não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Serve para retirar uma trava de acúmulo ou resgate que deixou de fazer sentido nas regras comerciais atuais.

**Rota da API:** `DELETE /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}`

```go
func (s *BalanceService) DeleteLimit(ctx context.Context, programID string, balanceDefID string, balanceLimitID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo da qual o limite será removido. |
| `balanceLimitID` | `string` | Sim | Identificador da regra de limite que será apagada permanentemente. |

**Retorno:** `(*Response, error)`. Retorna a resposta HTTP da exclusão e um eventual erro.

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
resp, err := client.Balance.DeleteLimit(ctx, "prog-01", "bal-def-01", "limit-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Balance.GetActive

Consulta os saldos ativos de um programa de fidelidade, com opções de filtro por contato, definição de saldo e saldos internos.

**Quando usar:** Permite exibir no checkout ou na área do cliente o saldo realmente disponível para resgate naquele instante.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/active-balance`

```go
func (s *BalanceService) GetActive(ctx context.Context, programID string, opts *BalanceGetActiveOptions) (BalanceGetActiveResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade cujos saldos ativos serão consultados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de registros a pular na paginação. |
| `opts.SortField` | `string` | Não | Nome do campo usado para ordenar os saldos ativos retornados pela API. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos resultados (crescente ou decrescente). |
| `opts.ContactID` | `*int64` | Não | Identificador numérico opcional do contato para consultar apenas os saldos ativos dele. |
| `opts.BalanceDefinitionID` | `string` | Não | Identificador opcional da definição de saldo para restringir a consulta a um único tipo de saldo. |
| `opts.IncludeInternal` | `*bool` | Não | Quando verdadeiro, inclui também definições de saldo marcadas como internas na resposta. |

**Retorno:** `(BalanceGetActiveResult, *Response, error)`. Retorna a lista de saldos ativos em BalanceGetActiveResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de saldos ativos encontrados. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `ContactID` | `int64` | Identificador numérico do contato consultado. |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo consultada. |
| `ActiveBalances` | `[]BalanceGetActiveResultActiveBalanceItem` | Lista de entradas de saldo ativas encontradas. |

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
contactID := int64(101)
res, _, err := client.Balance.GetActive(ctx, "prog-01", &brevo.BalanceGetActiveOptions{
	ContactID:           &contactID,
	BalanceDefinitionID: "bal-def-01",
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.GetDefinition

Obtém os detalhes completos de uma definição de saldo específica dentro de um programa de fidelidade.

**Quando usar:** Indicado para conferir regras de validade, unidade e arredondamento de um saldo antes de calcular benefícios no sistema.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/balance-definitions/{bdid}`

```go
func (s *BalanceService) GetDefinition(ctx context.Context, programID string, balanceDefID string, opts *BalanceGetDefinitionOptions) (BalanceDefinition, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo que será consultada. |
| `opts.Version` | `string` | Não | Versão opcional da definição de saldo que você deseja consultar (por exemplo, ativa ou rascunho, conforme aceito pela API). |

**Retorno:** `(BalanceDefinition, *Response, error)`. Retorna a definição de saldo em BalanceDefinition, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da definição de saldo. |
| `Name` | `string` | Nome da definição de saldo. |
| `Description` | `string` | Descrição curta sobre o uso da definição de saldo. |
| `ImageRef` | `string` | URL opcional da imagem associada à definição de saldo. |
| `Meta` | `map[string]any` | Metadados adicionais vinculados à definição de saldo. |
| `Unit` | `string` | Unidade de medida utilizada pelo saldo. |
| `MinAmount` | `Decimal` | Valor mínimo permitido para o saldo. |
| `MaxAmount` | `Decimal` | Valor máximo permitido para o saldo. |
| `MaxCreditAmountLimit` | `Decimal` | Valor máximo de crédito permitido por operação. |
| `MaxDebitAmountLimit` | `Decimal` | Valor máximo de débito permitido por operação. |
| `BalanceOptionAmountOvertakingStrategy` | `string` | Estratégia quando o crédito excede o saldo máximo (como permitir crédito parcial). |
| `BalanceOptionCreditRounding` | `string` | Regra de arredondamento usada em operações de crédito. |
| `BalanceOptionDebitRounding` | `string` | Regra de arredondamento usada em operações de débito. |
| `BalanceAvailabilityDurationValue` | `int64` | Quantidade de unidades de tempo até a expiração do saldo. |
| `BalanceAvailabilityDurationUnit` | `string` | Unidade de tempo da validade do saldo. |
| `BalanceAvailabilityDurationModifier` | `string` | Modificador que ajusta quando o saldo expira dentro da duração configurada. |
| `BalanceExpirationDate` | `string` | Data fixa anual de expiração no formato dd/mm. |
| `CreatedAt` | `string` | Data e hora em que a definição de saldo foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização da definição de saldo. |
| `DeletedAt` | `string` | Data e hora de exclusão da definição de saldo, quando excluída. |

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
def, _, err := client.Balance.GetDefinition(ctx, "prog-01", "bal-def-01", &brevo.BalanceGetDefinitionOptions{
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(def.Name, def.Unit)
```

### Balance.GetLimit

Consulta os detalhes de uma regra de limite específica vinculada a uma definição de saldo.

**Quando usar:** Útil para inspecionar uma regra de teto específica ao investigar por que uma transação de fidelidade foi recusada.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}`

```go
func (s *BalanceService) GetLimit(ctx context.Context, programID string, balanceDefID string, balanceLimitID string, opts *BalanceGetLimitOptions) (BalanceLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo à qual o limite está vinculado. |
| `balanceLimitID` | `string` | Sim | Identificador da regra de limite que será consultada. |
| `opts.Version` | `string` | Não | Versão opcional da regra de limite a consultar. |

**Retorno:** `(BalanceLimit, *Response, error)`. Retorna a regra de limite em BalanceLimit, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do limite de saldo. |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo à qual o limite pertence. |
| `TransactionType` | `string` | Indica se o limite se aplica a transações de crédito ou de débito. |
| `ConstraintType` | `string` | Tipo de restrição aplicada pelo limite (quantidade de transações ou valor). |
| `DurationValue` | `int64` | Quantidade de unidades de tempo cobertas pelo limite. |
| `DurationUnit` | `string` | Unidade de tempo da janela em que o limite atua. |
| `Value` | `Decimal` | Valor máximo permitido pela restrição configurada. |
| `SlidingSchedule` | `bool` | Indica se o limite é reiniciado periodicamente em janela móvel. |
| `CreatedAt` | `string` | Data e hora de criação do limite de saldo. |
| `UpdatedAt` | `string` | Data e hora da última alteração no limite de saldo. |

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
lim, _, err := client.Balance.GetLimit(ctx, "prog-01", "bal-def-01", "limit-01", &brevo.BalanceGetLimitOptions{
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(lim.ConstraintType, lim.Value)
```

### Balance.ListContactBalances

Lista os saldos dos contatos de um programa de fidelidade em todas as assinaturas, podendo filtrar por definição de saldo.

**Quando usar:** Facilita gerar relatórios consolidados com o saldo acumulado pelos participantes de um programa de fidelidade.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/contact-balances`

```go
func (s *BalanceService) ListContactBalances(ctx context.Context, programID string, opts *BalanceListContactBalancesOptions) (BalanceListContactBalancesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade cujos saldos de contatos serão listados. |
| `opts.IncludeInternal` | `*bool` | Não | Quando verdadeiro, inclui também saldos marcados como internos. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de registros a pular na paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos saldos retornados. |
| `opts.SortField` | `string` | Não | Nome do campo usado para ordenar os registros de saldo retornados. |
| `opts.BalanceDefinitionID` | `string` | Não | Identificador opcional da definição de saldo para listar apenas os saldos desse tipo. |

**Retorno:** `(BalanceListContactBalancesResult, *Response, error)`. Retorna a lista de saldos por contato em BalanceListContactBalancesResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo consultada. |
| `Balances` | `[]BalanceListContactBalancesResultBalanceItem` | Lista com o saldo consolidado de cada contato encontrado. |
| `Count` | `int64` | Quantidade total de saldos retornados na consulta. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade associado. |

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
limit := int64(50)
res, _, err := client.Balance.ListContactBalances(ctx, "prog-01", &brevo.BalanceListContactBalancesOptions{
	BalanceDefinitionID: "bal-def-01",
	Limit:               &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.ListDefinitions

Lista as definições de saldo configuradas em um programa de fidelidade.

**Quando usar:** Ajuda a mapear todas as carteiras de pontos e cashback configuradas em um programa para preencher seletores na interface.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/balance-definitions`

```go
func (s *BalanceService) ListDefinitions(ctx context.Context, programID string, opts *BalanceListDefinitionsOptions) (BalanceListDefinitionsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade cujas definições serão listadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de definições de saldo retornadas por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de definições a pular na paginação. |
| `opts.SortField` | `string` | Não | Nome do campo usado para ordenar as definições de saldo retornadas. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos resultados. |
| `opts.Version` | `string` | Não | Versão opcional das definições de saldo a listar. |

**Retorno:** `(BalanceListDefinitionsResult, *Response, error)`. Retorna a página de definições de saldo em BalanceListDefinitionsResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]BalanceDefinition` | Lista de definições de saldo encontradas. |
| `Code` | `string` | Código de erro retornado pela API quando ocorre alguma falha. |
| `Message` | `string` | Mensagem legível descrevendo a falha, quando houver erro. |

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
res, _, err := client.Balance.ListDefinitions(ctx, "prog-01", &brevo.BalanceListDefinitionsOptions{
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.ListSubscriptionBalances

Lista todos os saldos associados à assinatura de um contato específico em um programa de fidelidade.

**Quando usar:** Apropriado para mostrar o resumo de todas as carteiras vinculadas à assinatura de um cliente específico.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/subscriptions/{cid}/balances`

```go
func (s *BalanceService) ListSubscriptionBalances(ctx context.Context, contactID string, programID string, opts *BalanceListSubscriptionBalancesOptions) (BalanceListSubscriptionBalancesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `contactID` | `string` | Sim | Identificador do contato ou da assinatura cujos saldos serão consultados. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a assinatura pertence. |
| `opts.IncludeInternal` | `*bool` | Não | Quando verdadeiro, inclui também saldos internos na listagem. |

**Retorno:** `(BalanceListSubscriptionBalancesResult, *Response, error)`. Retorna os saldos da assinatura em BalanceListSubscriptionBalancesResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `ContactID` | `int64` | Identificador numérico do contato titular da assinatura. |
| `Balance` | `[]BalanceListSubscriptionResultBalanceItem` | Lista com o valor agregado disponível para cada definição de saldo. |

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
includeInternal := false
res, _, err := client.Balance.ListSubscriptionBalances(ctx, "101", "prog-01", &brevo.BalanceListSubscriptionBalancesOptions{
	IncludeInternal: &includeInternal,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.ListTransactionHistory

Lista o histórico de transações de crédito e débito de saldo em um programa de fidelidade, com filtros por contato, assinatura, definição, status e tipo.

**Quando usar:** Serve para montar o extrato detalhado de créditos e débitos de um cliente ou conciliar movimentações do programa.

**Rota da API:** `GET /loyalty/balance/programs/{pid}/transaction-history`

```go
func (s *BalanceService) ListTransactionHistory(ctx context.Context, programID string, opts *BalanceListTransactionHistoryOptions) (BalanceListTransactionHistoryResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade cujo histórico de transações será consultado. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de transações retornadas por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de transações a pular na paginação. |
| `opts.SortField` | `string` | Não | Nome do campo usado para ordenar o histórico de transações. |
| `opts.Sort` | `string` | Não | Direção da ordenação do histórico. |
| `opts.ContactID` | `*int64` | Não | Identificador numérico opcional do contato para listar apenas suas transações. |
| `opts.BalanceDefinitionID` | `string` | Não | Identificador opcional da definição de saldo para filtrar apenas transações ligadas a ela. |
| `opts.Status` | `string` | Não | Filtro opcional pelo estado da transação (como pendente, concluída ou cancelada). |
| `opts.TransactionType` | `string` | Não | Filtro opcional pelo tipo de movimentação: credit (crédito) ou debit (débito). |
| `opts.LoyaltySubscriptionID` | `string` | Não | Identificador opcional da assinatura de fidelidade para filtrar as movimentações dessa assinatura. |

**Retorno:** `(BalanceListTransactionHistoryResult, *Response, error)`. Retorna o histórico de transações em BalanceListTransactionHistoryResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo associada. |
| `ContactID` | `int64` | Identificador numérico do contato relacionado às transações. |
| `Count` | `int64` | Quantidade total de transações no histórico consultado. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `TransactionHistory` | `[]BalanceListTransactionHistoryItem` | Lista de transações passadas registradas para o saldo. |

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
contactID := int64(101)
limit := int64(25)
res, _, err := client.Balance.ListTransactionHistory(ctx, "prog-01", &brevo.BalanceListTransactionHistoryOptions{
	ContactID: &contactID,
	Status:    "completed",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res)
```

### Balance.UpdateDefinition

Atualiza as configurações de uma definição de saldo existente em um programa de fidelidade, como validade, limites por operação e regras de arredondamento. Esta operação nunca é repetida automaticamente.

**Quando usar:** Necessário ao ajustar nome, teto máximo ou regras de expiração de um tipo de saldo já em operação.

**Rota da API:** `PUT /loyalty/balance/programs/{pid}/balance-definitions/{bdid}`

```go
func (s *BalanceService) UpdateDefinition(ctx context.Context, programID string, balanceDefID string, req BalanceUpdateDefinitionParams) (BalanceDefinition, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo que será atualizada. |
| `req.BalanceAvailabilityDurationModifier` | `string` | Não | Regra que ajusta quando o saldo expira dentro do período configurado: noModification, startOfPeriod ou endOfPeriod. |
| `req.BalanceAvailabilityDurationUnit` | `string` | Não | Unidade de tempo de validade do saldo: day, week, month ou year. |
| `req.BalanceAvailabilityDurationValue` | `*int64` | Não | Quantidade de unidades de tempo antes de o saldo expirar. |
| `req.BalanceExpirationDate` | `string` | Não | Data fixa de expiração anual no formato dd/mm, como alternativa à validade por duração. |
| `req.BalanceOptionAmountOvertakingStrategy` | `string` | Não | Comportamento quando um crédito excede o saldo máximo: strict (recusa) ou partial (credita parcialmente até o limite). |
| `req.BalanceOptionCreditRounding` | `string` | Não | Regra de arredondamento para créditos: lower, upper ou natural. |
| `req.BalanceOptionDebitRounding` | `string` | Não | Regra de arredondamento para débitos: lower, upper ou natural. |
| `req.Description` | `string` | Não | Texto curto que explica a finalidade desta definição de saldo. |
| `req.ImageRef` | `string` | Não | URL opcional da imagem que representa esta definição de saldo. |
| `req.MaxAmount` | `Decimal` | Não | Saldo máximo permitido para um contato nesta definição. |
| `req.MaxCreditAmountLimit` | `Decimal` | Não | Valor máximo permitido em uma única operação de crédito. |
| `req.MaxDebitAmountLimit` | `Decimal` | Não | Valor máximo permitido em uma única operação de débito. |
| `req.Meta.IsInternal` | `*bool` | Não | Indica se esta definição de saldo é restrita ao uso interno. |
| `req.MinAmount` | `Decimal` | Não | Saldo mínimo permitido para um contato nesta definição. |
| `req.Name` | `string` | Sim | Nome atualizado da definição de saldo. |
| `req.Unit` | `string` | Sim | Unidade de medida do saldo, como POINTS ou uma moeda aceita (por exemplo, BRL, USD ou EUR). |

**Retorno:** `(BalanceDefinition, *Response, error)`. Retorna a definição de saldo atualizada em BalanceDefinition, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da definição de saldo. |
| `Name` | `string` | Nome da definição de saldo. |
| `Description` | `string` | Descrição curta sobre o uso da definição de saldo. |
| `ImageRef` | `string` | URL opcional da imagem associada à definição de saldo. |
| `Meta` | `map[string]any` | Metadados adicionais vinculados à definição de saldo. |
| `Unit` | `string` | Unidade de medida utilizada pelo saldo. |
| `MinAmount` | `Decimal` | Valor mínimo permitido para o saldo. |
| `MaxAmount` | `Decimal` | Valor máximo permitido para o saldo. |
| `MaxCreditAmountLimit` | `Decimal` | Valor máximo de crédito permitido por operação. |
| `MaxDebitAmountLimit` | `Decimal` | Valor máximo de débito permitido por operação. |
| `BalanceOptionAmountOvertakingStrategy` | `string` | Estratégia quando o crédito excede o saldo máximo (como permitir crédito parcial). |
| `BalanceOptionCreditRounding` | `string` | Regra de arredondamento usada em operações de crédito. |
| `BalanceOptionDebitRounding` | `string` | Regra de arredondamento usada em operações de débito. |
| `BalanceAvailabilityDurationValue` | `int64` | Quantidade de unidades de tempo até a expiração do saldo. |
| `BalanceAvailabilityDurationUnit` | `string` | Unidade de tempo da validade do saldo. |
| `BalanceAvailabilityDurationModifier` | `string` | Modificador que ajusta quando o saldo expira dentro da duração configurada. |
| `BalanceExpirationDate` | `string` | Data fixa anual de expiração no formato dd/mm. |
| `CreatedAt` | `string` | Data e hora em que a definição de saldo foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização da definição de saldo. |
| `DeletedAt` | `string` | Data e hora de exclusão da definição de saldo, quando excluída. |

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
def, _, err := client.Balance.UpdateDefinition(ctx, "prog-01", "bal-def-01", brevo.BalanceUpdateDefinitionParams{
	Name:        "Pontos Clube Plus",
	Description: "Regra revisada de acúmulo",
	Unit:        "POINTS",
	MaxAmount:   brevo.Decimal("200000"),
})
if err != nil {
	return err
}
fmt.Println(def.ID, def.Name)
```

### Balance.UpdateLimit

Atualiza uma regra de limite de crédito ou débito já existente em uma definição de saldo. Esta operação altera regras de movimentação de saldo e nunca é repetida automaticamente.

**Quando usar:** Usado durante campanhas promocionais ou ajustes de segurança para alterar o limite de crédito ou débito de um saldo.

**Rota da API:** `PUT /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}`

```go
func (s *BalanceService) UpdateLimit(ctx context.Context, programID string, balanceDefID string, balanceLimitID string, req BalanceUpdateLimitParams) (BalanceLimit, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade ao qual a definição pertence. |
| `balanceDefID` | `string` | Sim | Identificador da definição de saldo à qual o limite pertence. |
| `balanceLimitID` | `string` | Sim | Identificador da regra de limite que será modificada. |
| `req.ConstraintType` | `string` | Sim | Define se o limite controla a contagem de transações (transaction) ou a soma de valores (amount). |
| `req.DurationUnit` | `string` | Sim | Unidade de tempo em que o limite é apurado: day, week, month ou year. |
| `req.DurationValue` | `int64` | Sim | Número de unidades de tempo da janela de apuração do limite. |
| `req.SlidingSchedule` | `*bool` | Não | Define se o limite usa janela móvel (true) ou reinício em calendário fixo (false). |
| `req.TransactionType` | `string` | Sim | Tipo de transação controlada pelo limite: credit (crédito) ou debit (débito). |
| `req.Value` | `int64` | Sim | Teto numérico máximo permitido para a restrição dentro da janela configurada. |

**Retorno:** `(BalanceLimit, *Response, error)`. Retorna a regra de limite atualizada em BalanceLimit, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do limite de saldo. |
| `BalanceDefinitionID` | `string` | Identificador único da definição de saldo à qual o limite pertence. |
| `TransactionType` | `string` | Indica se o limite se aplica a transações de crédito ou de débito. |
| `ConstraintType` | `string` | Tipo de restrição aplicada pelo limite (quantidade de transações ou valor). |
| `DurationValue` | `int64` | Quantidade de unidades de tempo cobertas pelo limite. |
| `DurationUnit` | `string` | Unidade de tempo da janela em que o limite atua. |
| `Value` | `Decimal` | Valor máximo permitido pela restrição configurada. |
| `SlidingSchedule` | `bool` | Indica se o limite é reiniciado periodicamente em janela móvel. |
| `CreatedAt` | `string` | Data e hora de criação do limite de saldo. |
| `UpdatedAt` | `string` | Data e hora da última alteração no limite de saldo. |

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
sliding := false
lim, _, err := client.Balance.UpdateLimit(ctx, "prog-01", "bal-def-01", "limit-01", brevo.BalanceUpdateLimitParams{
	ConstraintType:  "amount",
	TransactionType: "credit",
	DurationUnit:    "day",
	DurationValue:   1,
	Value:           1000,
	SlidingSchedule: &sliding,
})
if err != nil {
	return err
}
fmt.Println(lim.ID, lim.Value)
```

