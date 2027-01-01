# Tier (Brevo SDK para Go)

Gerencia níveis (tiers), grupos de níveis e classificação de participantes em programas de fidelidade.

### Tier.AssignSubscription

Atribui diretamente um nível (tier) de fidelidade a um contato dentro de um programa de fidelidade.

**Quando usar:** Na promoção manual de um cliente para um patamar específico do programa de fidelidade, como em ações VIP ou migrações.

**Rota da API:** `POST /loyalty/tier/programs/{pid}/contacts/{cid}/tiers/{tid}`

```go
func (s *TierService) AssignSubscription(ctx context.Context, programID string, contactID string, tierID string) (TierAssignSubscriptionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `contactID` | `string` | Sim | Identificador do contato que vai receber o nível de fidelidade. |
| `tierID` | `string` | Sim | Identificador do nível (tier) que será atribuído ao contato. |

**Retorno:** `(TierAssignSubscriptionResult, *Response, error)`. Devolve os dados da atribuição de nível registrada (TierAssignSubscriptionResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContactID` | `int64` | Identificador numérico do contato que recebeu o nível. |
| `CreatedAt` | `string` | Data e hora em que a atribuição do nível foi registrada. |
| `GroupID` | `string` | Identificador do grupo de níveis relacionado à atribuição. |
| `ID` | `string` | Identificador único da atribuição de nível realizada. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade vinculado. |
| `Meta` | `map[string]any` | Metadados livres em formato de objeto associados à atribuição. |
| `UpdatedAt` | `string` | Data e hora da última atualização desta atribuição. |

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
res, _, err := client.Tier.AssignSubscription(ctx, "prog-01", "101", "tier-ouro")
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Tier.Create

Cria um novo nível (tier) dentro de um grupo de níveis de um programa de fidelidade, definindo regras de entrada e recompensas associadas.

**Quando usar:** Ao estruturar um novo patamar de fidelidade com pontuação mínima de entrada e benefícios vinculados.

**Rota da API:** `POST /loyalty/tier/programs/{pid}/tier-groups/{gid}/tiers`

```go
func (s *TierService) Create(ctx context.Context, programID string, groupID string, req TierCreateParams) (Tier, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `groupID` | `string` | Sim | Identificador do grupo de níveis ao qual o novo nível vai pertencer. |
| `req.AccessConditions.BalanceDefinitionID` | `string` | Não | Identificador da definição de saldo usada para avaliar se o cliente entra neste nível. |
| `req.AccessConditions.MinimumValue` | `*int64` | Não | Valor mínimo de saldo necessário para o cliente alcançar este nível. |
| `req.ImageRef` | `string` | Não | Referência ou endereço da imagem que representa o nível para o cliente. |
| `req.Name` | `string` | Sim | Nome do novo nível de fidelidade (por exemplo, Prata ou Ouro). |
| `req.TierRewards.RewardID` | `string` | Não | Identificador de cada recompensa liberada automaticamente para quem atinge este nível. |

**Retorno:** `(Tier, *Response, error)`. Devolve os dados do nível criado (Tier), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessConditions` | `[]TierAccessConditionItem` | Condições de saldo mínimo necessárias para que um contato alcance este nível. |
| `CreatedAt` | `string` | Data e hora em que o nível foi criado. |
| `GroupID` | `string` | Identificador do grupo de níveis ao qual este nível pertence. |
| `ImageRef` | `string` | Referência ou endereço da imagem que representa visualmente este nível. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade associado ao nível. |
| `Name` | `string` | Nome público do nível dentro do programa de fidelidade. |
| `TierID` | `string` | Identificador único deste nível na Brevo. |
| `TierRewards` | `[]TierRewardItem` | Lista de recompensas concedidas quando o contato atinge este nível. |
| `UpdatedAt` | `string` | Data e hora da última alteração feita neste nível. |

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
minPoints := int64(1000)
tier, _, err := client.Tier.Create(ctx, "prog-01", "grp-01", brevo.TierCreateParams{
	Name: "Ouro",
	AccessConditions: []brevo.TierCreateParamsAccessConditionItem{
		{BalanceDefinitionID: "bal-pontos", MinimumValue: &minPoints},
	},
	TierRewards: []brevo.TierCreateParamsTierRewardItem{
		{RewardID: "rew-frete"},
	},
})
if err != nil {
	return err
}
fmt.Println(tier.TierID)
```

### Tier.CreateGroup

Cria um grupo de níveis (tier group) em um programa de fidelidade, definindo a ordem dos níveis e as regras de subida e descida dos clientes.

**Quando usar:** Na configuração inicial de uma trilha de fidelidade que agrupa níveis ordenados e regras de evolução.

**Rota da API:** `POST /loyalty/tier/programs/{pid}/tier-groups`

```go
func (s *TierService) CreateGroup(ctx context.Context, programID string, req TierCreateGroupParams) (TierGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade onde o grupo será criado. |
| `req.DowngradeStrategy` | `string` | Não | Estratégia que define quando o cliente desce de nível (por exemplo, em tempo real ao atualizar o saldo). |
| `req.Name` | `string` | Sim | Nome identificador do grupo de níveis. |
| `req.Meta.IsInternal` | `*bool` | Não | Indica se o grupo de níveis é apenas para controle interno ou visível no programa. |
| `req.TierOrder` | `[]string` | Não | Lista com os identificadores dos níveis em ordem crescente de progressão. |
| `req.UpgradeStrategy` | `string` | Não | Estratégia que define quando o cliente sobe de nível (por exemplo, em tempo real ao atualizar o saldo). |
| `req.UpgradeSchedule.DurationValue` | `*int64` | Não | Quantidade numérica do período configurada para o agendamento de promoção. |
| `req.UpgradeSchedule.DurationUnit` | `string` | Não | Unidade de tempo usada no agendamento de promoção de nível. |
| `req.UpgradeSchedule.DurationModifier` | `string` | Não | Modificador aplicado ao cálculo do período de promoção de nível. |
| `req.UpgradeSchedule.ScheduledDate` | `string` | Não | Data fixa no formato DD/MM em que a promoção de nível é avaliada. |
| `req.DowngradeSchedule.DurationValue` | `*int64` | Não | Quantidade numérica do período configurada para o agendamento de rebaixamento. |
| `req.DowngradeSchedule.DurationUnit` | `string` | Não | Unidade de tempo usada no agendamento de rebaixamento de nível. |
| `req.DowngradeSchedule.DurationModifier` | `string` | Não | Modificador aplicado ao cálculo do período de rebaixamento de nível. |
| `req.DowngradeSchedule.ScheduledDate` | `string` | Não | Data fixa no formato DD/MM em que o rebaixamento de nível é avaliado. |

**Retorno:** `(TierGroup, *Response, error)`. Devolve os dados do grupo de níveis criado (TierGroup), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em que o grupo de níveis foi criado. |
| `DowngradeStrategy` | `string` | Estratégia usada para rebaixar contatos (use real_time para rebaixar em tempo real conforme o saldo muda). |
| `ID` | `string` | Identificador único do grupo de níveis. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade ao qual o grupo pertence. |
| `Name` | `string` | Nome identificador do grupo de níveis. |
| `TierOrder` | `[]string` | Lista de identificadores dos níveis dispostos em ordem crescente dentro do grupo. |
| `UpdatedAt` | `string` | Data e hora da última alteração feita no grupo de níveis. |
| `UpgradeStrategy` | `string` | Estratégia usada para promover contatos (use real_time para promover em tempo real conforme o saldo muda). |
| `UpgradeSchedule` | `*TierGroupUpgradeSchedule` | Configuração de agenda aplicada às promoções de nível do grupo. |
| `DowngradeSchedule` | `*TierGroupUpgradeSchedule` | Configuração de agenda aplicada aos rebaixamentos de nível do grupo. |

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
group, _, err := client.Tier.CreateGroup(ctx, "prog-01", brevo.TierCreateGroupParams{
	Name:              "Clube Anual",
	UpgradeStrategy:   "real_time",
	DowngradeStrategy: "real_time",
	TierOrder:         []string{"tier-prata", "tier-ouro"},
})
if err != nil {
	return err
}
fmt.Println(group.ID)
```

### Tier.Delete

Exclui permanentemente um nível (tier) de um programa de fidelidade. Esta ação não pode ser desfeita.

**Quando usar:** Para retirar definitivamente um patamar descontinuado do programa de fidelidade.

**Rota da API:** `DELETE /loyalty/tier/programs/{pid}/tiers/{tid}`

```go
func (s *TierService) Delete(ctx context.Context, programID string, tierID string) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `tierID` | `string` | Sim | Identificador do nível que será excluído. |

**Retorno:** `(string, *Response, error)`. Devolve a mensagem ou identificador de confirmação da exclusão (string), a resposta HTTP e um erro se a operação falhar.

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
deleted, _, err := client.Tier.Delete(ctx, "prog-01", "tier-bronze")
if err != nil {
	return err
}
fmt.Println(deleted)
```

### Tier.DeleteGroup

Exclui permanentemente um grupo de níveis (tier group) de um programa de fidelidade. Esta ação não pode ser desfeita.

**Quando usar:** Ao encerrar um conjunto inteiro de patamares que não será mais mantido no programa de fidelidade.

**Rota da API:** `DELETE /loyalty/tier/programs/{pid}/tier-groups/{gid}`

```go
func (s *TierService) DeleteGroup(ctx context.Context, programID string, groupID string) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `groupID` | `string` | Sim | Identificador do grupo de níveis que será excluído. |

**Retorno:** `(string, *Response, error)`. Devolve a mensagem ou identificador de confirmação da exclusão (string), a resposta HTTP e um erro se a operação falhar.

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
deleted, _, err := client.Tier.DeleteGroup(ctx, "prog-01", "grp-01")
if err != nil {
	return err
}
fmt.Println(deleted)
```

### Tier.GetGroup

Consulta os detalhes de um grupo de níveis específico dentro de um programa de fidelidade.

**Quando usar:** Para conferir a hierarquia de níveis e as regras de subida e descida de um grupo específico.

**Rota da API:** `GET /loyalty/tier/programs/{pid}/tier-groups/{gid}`

```go
func (s *TierService) GetGroup(ctx context.Context, programID string, groupID string, opts *TierGetGroupOptions) (TierGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `groupID` | `string` | Sim | Identificador do grupo de níveis que será consultado. |
| `opts.Version` | `string` | Não | Versão da configuração do grupo de níveis que você deseja consultar. |

**Retorno:** `(TierGroup, *Response, error)`. Devolve as informações do grupo de níveis (TierGroup), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em que o grupo de níveis foi criado. |
| `DowngradeStrategy` | `string` | Estratégia usada para rebaixar contatos (use real_time para rebaixar em tempo real conforme o saldo muda). |
| `ID` | `string` | Identificador único do grupo de níveis. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade ao qual o grupo pertence. |
| `Name` | `string` | Nome identificador do grupo de níveis. |
| `TierOrder` | `[]string` | Lista de identificadores dos níveis dispostos em ordem crescente dentro do grupo. |
| `UpdatedAt` | `string` | Data e hora da última alteração feita no grupo de níveis. |
| `UpgradeStrategy` | `string` | Estratégia usada para promover contatos (use real_time para promover em tempo real conforme o saldo muda). |
| `UpgradeSchedule` | `*TierGroupUpgradeSchedule` | Configuração de agenda aplicada às promoções de nível do grupo. |
| `DowngradeSchedule` | `*TierGroupUpgradeSchedule` | Configuração de agenda aplicada aos rebaixamentos de nível do grupo. |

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
group, _, err := client.Tier.GetGroup(ctx, "prog-01", "grp-01", &brevo.TierGetGroupOptions{
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(group.Name, len(group.TierOrder))
```

### Tier.List

Lista todos os níveis (tiers) cadastrados em um programa de fidelidade.

**Quando usar:** Ao carregar todos os patamares ativos ou em rascunho de um programa de fidelidade para exibição ou auditoria.

**Rota da API:** `GET /loyalty/tier/programs/{pid}/tiers`

```go
func (s *TierService) List(ctx context.Context, programID string, opts *TierListOptions) (TierListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `opts.Version` | `string` | Não | Versão dos níveis que devem ser retornados na listagem. |

**Retorno:** `(TierListResult, *Response, error)`. Devolve a lista de níveis encontrados (TierListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]Tier` | Lista de níveis cadastrados no programa de fidelidade consultado. |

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
res, _, err := client.Tier.List(ctx, "prog-01", &brevo.TierListOptions{
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tier.ListGroups

Lista todos os grupos de níveis cadastrados em um programa de fidelidade.

**Quando usar:** Para mapear quais conjuntos de níveis existem em um programa de fidelidade antes de gerenciar seus patamares.

**Rota da API:** `GET /loyalty/tier/programs/{pid}/tier-groups`

```go
func (s *TierService) ListGroups(ctx context.Context, programID string, opts *TierListGroupsOptions) (TierListGroupsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `opts.Version` | `string` | Não | Versão dos grupos de níveis que devem ser retornados. |

**Retorno:** `(TierListGroupsResult, *Response, error)`. Devolve a lista de grupos de níveis encontrados (TierListGroupsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]TierGroup` | Lista de grupos de níveis encontrados para o programa consultado. |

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
res, _, err := client.Tier.ListGroups(ctx, "prog-01", &brevo.TierListGroupsOptions{
	Version: "active",
})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tier.Update

Atualiza as configurações de um nível (tier) existente em um programa de fidelidade, incluindo condições de acesso, imagem e recompensas.

**Quando usar:** Ao revisar a pontuação exigida, o nome ou as recompensas oferecidas por um patamar já cadastrado.

**Rota da API:** `PUT /loyalty/tier/programs/{pid}/tiers/{tid}`

```go
func (s *TierService) Update(ctx context.Context, programID string, tierID string, req TierUpdateParams) (Tier, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `tierID` | `string` | Sim | Identificador do nível que será atualizado. |
| `req.AccessConditions.BalanceDefinitionID` | `string` | Não | Identificador da definição de saldo usada na regra de acesso ao nível. |
| `req.AccessConditions.MinimumValue` | `*int64` | Não | Novo valor mínimo de saldo exigido para alcançar o nível. |
| `req.ImageRef` | `string` | Não | Nova referência ou endereço da imagem associada ao nível. |
| `req.Name` | `string` | Sim | Novo nome do nível de fidelidade. |
| `req.TierRewards.RewardID` | `string` | Não | Identificador de cada recompensa vinculada a este nível. |

**Retorno:** `(Tier, *Response, error)`. Devolve os dados atualizados do nível (Tier), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessConditions` | `[]TierAccessConditionItem` | Condições de saldo mínimo necessárias para que um contato alcance este nível. |
| `CreatedAt` | `string` | Data e hora em que o nível foi criado. |
| `GroupID` | `string` | Identificador do grupo de níveis ao qual este nível pertence. |
| `ImageRef` | `string` | Referência ou endereço da imagem que representa visualmente este nível. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade associado ao nível. |
| `Name` | `string` | Nome público do nível dentro do programa de fidelidade. |
| `TierID` | `string` | Identificador único deste nível na Brevo. |
| `TierRewards` | `[]TierRewardItem` | Lista de recompensas concedidas quando o contato atinge este nível. |
| `UpdatedAt` | `string` | Data e hora da última alteração feita neste nível. |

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
minPoints := int64(2500)
tier, _, err := client.Tier.Update(ctx, "prog-01", "tier-ouro", brevo.TierUpdateParams{
	Name: "Ouro Plus",
	AccessConditions: []brevo.TierUpdateParamsAccessConditionItem{
		{BalanceDefinitionID: "bal-pontos", MinimumValue: &minPoints},
	},
	TierRewards: []brevo.TierUpdateParamsTierRewardItem{
		{RewardID: "rew-frete"},
	},
})
if err != nil {
	return err
}
fmt.Println(tier.Name)
```

### Tier.UpdateGroup

Atualiza as configurações de um grupo de níveis existente, como nome, ordem dos níveis e estratégias de promoção ou rebaixamento.

**Quando usar:** Para reordenar os patamares ou ajustar a política de promoção e rebaixamento de um grupo existente.

**Rota da API:** `PUT /loyalty/tier/programs/{pid}/tier-groups/{gid}`

```go
func (s *TierService) UpdateGroup(ctx context.Context, programID string, groupID string, req TierUpdateGroupParams) (TierGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador do programa de fidelidade. |
| `groupID` | `string` | Sim | Identificador do grupo de níveis que será atualizado. |
| `req.DowngradeStrategy` | `string` | Sim | Nova estratégia que controla quando um cliente desce de nível. |
| `req.Name` | `string` | Sim | Novo nome do grupo de níveis. |
| `req.Meta.IsInternal` | `*bool` | Não | Atualiza se o grupo de níveis é apenas interno ou visível no programa. |
| `req.TierOrder` | `[]string` | Sim | Nova lista com os identificadores dos níveis em ordem crescente. |
| `req.UpgradeStrategy` | `string` | Sim | Nova estratégia que controla quando um cliente sobe de nível. |

**Retorno:** `(TierGroup, *Response, error)`. Devolve os dados atualizados do grupo de níveis (TierGroup), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em que o grupo de níveis foi criado. |
| `DowngradeStrategy` | `string` | Estratégia usada para rebaixar contatos (use real_time para rebaixar em tempo real conforme o saldo muda). |
| `ID` | `string` | Identificador único do grupo de níveis. |
| `LoyaltyProgramID` | `string` | Identificador do programa de fidelidade ao qual o grupo pertence. |
| `Name` | `string` | Nome identificador do grupo de níveis. |
| `TierOrder` | `[]string` | Lista de identificadores dos níveis dispostos em ordem crescente dentro do grupo. |
| `UpdatedAt` | `string` | Data e hora da última alteração feita no grupo de níveis. |
| `UpgradeStrategy` | `string` | Estratégia usada para promover contatos (use real_time para promover em tempo real conforme o saldo muda). |
| `UpgradeSchedule` | `*TierGroupUpgradeSchedule` | Configuração de agenda aplicada às promoções de nível do grupo. |
| `DowngradeSchedule` | `*TierGroupUpgradeSchedule` | Configuração de agenda aplicada aos rebaixamentos de nível do grupo. |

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
group, _, err := client.Tier.UpdateGroup(ctx, "prog-01", "grp-01", brevo.TierUpdateGroupParams{
	Name:              "Clube Anual",
	UpgradeStrategy:   "real_time",
	DowngradeStrategy: "membership_anniversary",
	TierOrder:         []string{"tier-prata", "tier-ouro"},
})
if err != nil {
	return err
}
fmt.Println(group.Name)
```

