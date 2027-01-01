# Account (Brevo SDK para Go)

Consulta os dados da conta Brevo autenticada, incluindo plano, créditos e atividades recentes.

### Account.Get

Consulta os dados principais da sua conta Brevo, como informações da empresa, plano contratado e créditos disponíveis.

**Quando usar:** Ideal para verificar o saldo de créditos disponíveis e o plano ativo antes de disparar grandes lotes de mensagens.

**Rota da API:** `GET /account`

```go
func (s *AccountService) Get(ctx context.Context) (Account, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(Account, *Response, error)`. Retorna os detalhes da conta em Account, a resposta HTTP completa e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `OrganizationID` | `string` | Identificador único da organização à qual a conta pertence. |
| `UserID` | `int64` | Identificador numérico único do usuário na Brevo. |
| `Enterprise` | `bool` | Indica se a conta possui recursos do plano Enterprise habilitados. |
| `CompanyName` | `string` | Nome da empresa associada à conta na Brevo. |
| `Email` | `string` | Endereço de e-mail usado para entrar na conta. |
| `FirstName` | `string` | Primeiro nome do titular da conta. |
| `LastName` | `string` | Sobrenome do titular da conta. |
| `Address` | `*AccountAddress` | Endereço comercial cadastrado na conta. |
| `MarketingAutomation` | `*AccountMarketingAutomation` | Configurações e chave de rastreamento da automação de marketing da conta. |
| `Plan` | `[]AccountPlanItem` | Lista com os planos ativos da conta e o saldo de créditos de cada um. |
| `PlanVerticals` | `[]AccountPlanVerticalItem` | Lista detalhada com as categorias de plano contratadas e assentos de usuários. |
| `Relay` | `AccountRelay` | Dados de configuração do serviço de envio de e-mails transacionais (SMTP Relay). |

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
acc, _, err := client.Account.Get(ctx)
if err != nil {
	return err
}
fmt.Println(acc.CompanyName, acc.Email)
```

### Account.ListActivities

Lista os registros de atividades dos usuários da sua organização na Brevo para acompanhamento de segurança e auditoria.

**Quando usar:** Serve para acompanhar acessos e alterações feitas por membros da equipe durante revisões periódicas de segurança.

**Rota da API:** `GET /organization/activities`

```go
func (s *AccountService) ListActivities(ctx context.Context, opts *AccountListActivitiesOptions) (AccountListActivitiesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do período desejado para filtrar as atividades. |
| `opts.EndDate` | `string` | Não | Data final do período desejado para filtrar as atividades. |
| `opts.Email` | `string` | Não | Endereço de e-mail do usuário da organização usado para filtrar apenas as atividades feitas por ele. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros de atividade retornados por página. |
| `opts.Offset` | `*int64` | Não | Quantidade inicial de registros a pular para paginação dos resultados. |

**Retorno:** `(AccountListActivitiesResult, *Response, error)`. Retorna a lista de atividades registradas em AccountListActivitiesResult, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Logs` | `[]AccountListActivitiesResultLogItem` | Lista de registros de atividades executadas na conta. |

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
res, _, err := client.Account.ListActivities(ctx, &brevo.AccountListActivitiesOptions{
	StartDate: "2026-01-01",
	EndDate:   "2026-01-31",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(len(res.Logs))
```

