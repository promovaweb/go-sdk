# Program (Brevo SDK para Go)

Gerencia programas de fidelidade, assinaturas de participantes e status de adesão.

### Program.AddSubscriptionMember

Adiciona contatos como membros adicionais de uma assinatura existente em um programa de fidelidade.

**Quando usar:** Em planos familiares ou corporativos de fidelidade, para vincular dependentes ou colegas à mesma assinatura principal.

**Rota da API:** `POST /loyalty/config/programs/{pid}/subscription-members`

```go
func (s *ProgramService) AddSubscriptionMember(ctx context.Context, programID string, req ProgramAddSubscriptionMemberParams) (ProgramAddSubscriptionMemberResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade ao qual a assinatura pertence. |
| `req.ContactID` | `*int64` | Não | Identificador numérico positivo do contato titular da assinatura. Obrigatório se o identificador da assinatura de fidelidade não for informado. |
| `req.LoyaltySubscriptionID` | `string` | Não | Identificador textual da assinatura de fidelidade (até 64 caracteres). Obrigatório se o identificador do contato titular não for informado. |
| `req.MemberContactIDs` | `[]int64` | Sim | Lista obrigatória de identificadores numéricos (maiores ou iguais a 1) dos contatos que serão adicionados como membros. |

**Retorno:** `(ProgramAddSubscriptionMemberResult, *Response, error)`. Devolve o resultado da inclusão dos membros na assinatura, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `OrganizationID` | `int64` | Identificador numérico único da organização dona do programa. |
| `OwnerContactID` | `int64` | Identificador numérico do contato titular da assinatura. |
| `MemberContactIDs` | `[]int64` | Lista de identificadores únicos dos contatos membros vinculados à assinatura. |
| `CreatedAt` | `string` | Data e hora em que o vínculo dos membros na assinatura foi criado. |
| `UpdatedAt` | `string` | Data e hora da última atualização dos membros da assinatura. |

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
out, _, err := client.Program.AddSubscriptionMember(ctx, "prog-exemplo-01", brevo.ProgramAddSubscriptionMemberParams{
	ContactID:        &contactID,
	MemberContactIDs: []int64{43, 44},
})
if err != nil {
	return err
}
fmt.Println(out)
```

### Program.Create

Cria um novo programa de fidelidade na conta da Brevo, pronto para receber regras, assinaturas e publicação.

**Quando usar:** Ao estruturar um novo clube de pontos ou programa de benefícios antes de cadastrar ofertas, assinantes e ativar a publicação.

**Rota da API:** `POST /loyalty/config/programs`

```go
func (s *ProgramService) Create(ctx context.Context, req ProgramCreateParams) (LoyaltyProgram, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Description` | `string` | Não | Descrição opcional explicando o objetivo do programa de fidelidade (máximo de 256 caracteres). |
| `req.DocumentID` | `string` | Não | Identificador único opcional de documento associado ao programa. |
| `req.Meta` | `map[string]any` | Não | Mapa opcional de metadados personalizados ligados ao programa de fidelidade. |
| `req.Name` | `string` | Sim | Nome obrigatório do programa de fidelidade (máximo de 128 caracteres). |

**Retorno:** `(LoyaltyProgram, *Response, error)`. Devolve os dados do programa de fidelidade criado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do programa de fidelidade. |
| `Name` | `string` | Nome do programa de fidelidade. |
| `Description` | `string` | Texto explicativo sobre o objetivo ou funcionamento do programa de fidelidade. |
| `Meta` | `map[string]any` | Metadados adicionais armazenados em formato chave-valor para o programa. |
| `State` | `string` | Estado atual de funcionamento do programa de fidelidade. |
| `SubscriptionPoolID` | `string` | Identificador do conjunto (pool) de códigos de assinatura vinculado ao programa. |
| `SubscriptionGeneratorID` | `string` | Identificador do gerador de códigos de assinatura vinculado ao programa. |
| `Pattern` | `string` | Padrão de formatação usado para gerar os códigos de assinatura do programa. |
| `CodeCount` | `int64` | Quantidade de códigos de assinatura disponíveis no programa de fidelidade. |
| `DocumentID` | `string` | Identificador do documento associado ao programa de fidelidade. |
| `BirthdayAttribute` | `string` | Nome do atributo de contato usado pelo programa para acompanhar aniversários. |
| `CreatedAt` | `string` | Data e hora em que o programa de fidelidade foi criado. |
| `UpdatedAt` | `string` | Data e hora da última atualização feita no programa de fidelidade. |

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
prog, _, err := client.Program.Create(ctx, brevo.ProgramCreateParams{
	Name:        "Clube Pontos Exemplo",
	Description: "Programa de fidelidade para compras recorrentes.",
	Meta:        map[string]any{"canal": "loja-online"},
})
if err != nil {
	return err
}
fmt.Println(prog)
```

### Program.CreateSubscription

Inscreve um contato em um programa de fidelidade criando uma nova assinatura para ele.

**Quando usar:** Quando um cliente adere ao programa de fidelidade e passa a acumular pontos e benefícios.

**Rota da API:** `POST /loyalty/config/programs/{pid}/subscriptions`

```go
func (s *ProgramService) CreateSubscription(ctx context.Context, programID string, req ProgramCreateSubscriptionParams) (ProgramCreateSubscriptionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade onde o contato será inscrito. |
| `req.ContactID` | `int64` | Sim | Identificador numérico obrigatório (maior que zero) do contato que será inscrito no programa. |
| `req.LoyaltySubscriptionID` | `string` | Não | Identificador textual personalizado opcional para a assinatura (máximo de 64 caracteres). |
| `req.CreationDate` | `string` | Não | Data e hora opcionais de criação da assinatura em formato ISO 8601 (YYYY-MM-DDThh:mm:ss.ffffff+HH:MM). |
| `req.Meta` | `map[string]any` | Não | Mapa opcional de metadados adicionais associados à assinatura. |

**Retorno:** `(ProgramCreateSubscriptionResult, *Response, error)`. Devolve os dados da assinatura criada no programa de fidelidade, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `OrganizationID` | `int64` | Identificador numérico único da organização. |
| `LoyaltyProgramID` | `string` | Identificador único do programa de fidelidade. |
| `VersionID` | `int64` | Número de versão da assinatura no programa de fidelidade. |
| `ContactID` | `int64` | Identificador numérico do contato inscrito. |
| `LoyaltySubscriptionID` | `string` | Identificador único da assinatura criada. |
| `Meta` | `map[string]any` | Metadados associados à assinatura. |
| `CreatedAt` | `string` | Data e hora em que a assinatura foi criada. |
| `UpdatedAt` | `string` | Data e hora da última atualização da assinatura. |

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
sub, _, err := client.Program.CreateSubscription(ctx, "prog-exemplo-01", brevo.ProgramCreateSubscriptionParams{
	ContactID:             42,
	LoyaltySubscriptionID: "sub-exemplo-42",
	Meta:                  map[string]any{"origem": "checkout"},
})
if err != nil {
	return err
}
fmt.Println(sub)
```

### Program.Delete

Exclui permanentemente um programa de fidelidade da conta. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Para descartar um programa de fidelidade criado para testes ou encerrado em definitivo na conta.

**Rota da API:** `DELETE /loyalty/config/programs/{pid}`

```go
func (s *ProgramService) Delete(ctx context.Context, programID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade que será excluído permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão do programa e um eventual erro.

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
resp, err := client.Program.Delete(ctx, "prog-exemplo-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Program.DeleteContactSubscription

Remove permanentemente a assinatura de um contato em um programa de fidelidade. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Quando um participante pede cancelamento ou exclusão da sua adesão a um programa de fidelidade específico.

**Rota da API:** `DELETE /loyalty/config/programs/{pid}/contact/{cid}`

```go
func (s *ProgramService) DeleteContactSubscription(ctx context.Context, programID string, contactID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade do qual a assinatura será removida. |
| `contactID` | `int64` | Sim | Identificador numérico do contato cuja assinatura será excluída. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a remoção da assinatura e um eventual erro.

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
resp, err := client.Program.DeleteContactSubscription(ctx, "prog-exemplo-01", 42)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Program.Get

Consulta as informações e configurações completas de um programa de fidelidade específico.

**Quando usar:** Para carregar a configuração atual de um programa de fidelidade antes de exibir regras no painel ou preparar alterações.

**Rota da API:** `GET /loyalty/config/programs/{pid}`

```go
func (s *ProgramService) Get(ctx context.Context, programID string) (LoyaltyProgram, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade que você deseja consultar. |

**Retorno:** `(LoyaltyProgram, *Response, error)`. Devolve os dados do programa de fidelidade encontrado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do programa de fidelidade. |
| `Name` | `string` | Nome do programa de fidelidade. |
| `Description` | `string` | Texto explicativo sobre o objetivo ou funcionamento do programa de fidelidade. |
| `Meta` | `map[string]any` | Metadados adicionais armazenados em formato chave-valor para o programa. |
| `State` | `string` | Estado atual de funcionamento do programa de fidelidade. |
| `SubscriptionPoolID` | `string` | Identificador do conjunto (pool) de códigos de assinatura vinculado ao programa. |
| `SubscriptionGeneratorID` | `string` | Identificador do gerador de códigos de assinatura vinculado ao programa. |
| `Pattern` | `string` | Padrão de formatação usado para gerar os códigos de assinatura do programa. |
| `CodeCount` | `int64` | Quantidade de códigos de assinatura disponíveis no programa de fidelidade. |
| `DocumentID` | `string` | Identificador do documento associado ao programa de fidelidade. |
| `BirthdayAttribute` | `string` | Nome do atributo de contato usado pelo programa para acompanhar aniversários. |
| `CreatedAt` | `string` | Data e hora em que o programa de fidelidade foi criado. |
| `UpdatedAt` | `string` | Data e hora da última atualização feita no programa de fidelidade. |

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
prog, _, err := client.Program.Get(ctx, "prog-exemplo-01")
if err != nil {
	return err
}
fmt.Println(prog)
```

### Program.GetAccountInfo

Consulta os dados da conta e da assinatura de um participante dentro de um programa de fidelidade.

**Quando usar:** Na área logada do cliente ou no caixa da loja, para mostrar os dados da assinatura e a situação do participante no programa.

**Rota da API:** `GET /loyalty/config/programs/{pid}/account-info`

```go
func (s *ProgramService) GetAccountInfo(ctx context.Context, programID string, opts *ProgramGetAccountInfoOptions) (ProgramGetAccountInfoResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade consultado. |
| `opts.ContactID` | `string` | Não | Identificador do contato usado para localizar a assinatura no programa. |
| `opts.Params` | `string` | Não | Parâmetros adicionais de consulta aceitos pela API para detalhar o retorno da conta de fidelidade. |
| `opts.LoyaltySubscriptionID` | `string` | Não | Identificador textual da assinatura de fidelidade usada para buscar os dados da conta. |
| `opts.IncludeInternal` | `*bool` | Não | Quando verdadeiro, inclui informações internas adicionais nos dados retornados da assinatura. |

**Retorno:** `(ProgramGetAccountInfoResult, *Response, error)`. Devolve as informações da assinatura e da conta de fidelidade do participante, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Balance` | `*ProgramGetAccountInfoResultBalance` | Saldos acumulados pela assinatura no programa de fidelidade. |
| `LoyaltyProgramName` | `string` | Nome do programa de fidelidade consultado. |
| `Members` | `[]ProgramGetAccountInfoResultMemberItem` | Lista de contatos membros vinculados à assinatura. |
| `Membership` | `*ProgramGetAccountInfoResultMembership` | Dados cadastrais básicos da assinatura no programa. |
| `Reward` | `[]ProgramGetAccountInfoResultRewardItem` | Lista de recompensas ou vouchers atribuídos à assinatura. |
| `Tier` | `[]ProgramGetAccountInfoResultTierItem` | Lista de níveis (tiers) de fidelidade atribuídos à assinatura. |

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
info, _, err := client.Program.GetAccountInfo(ctx, "prog-exemplo-01", &brevo.ProgramGetAccountInfoOptions{
	ContactID: "42",
})
if err != nil {
	return err
}
fmt.Println(info)
```

### Program.List

Lista os programas de fidelidade cadastrados na conta da Brevo, com opção de ordenação.

**Quando usar:** Para listar os programas de fidelidade disponíveis na conta ao configurar integrações de loja ou selecionar qual programa administrar.

**Rota da API:** `GET /loyalty/config/programs`

```go
func (s *ProgramService) List(ctx context.Context, opts *ProgramListOptions) (ProgramListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de programas retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para navegar pelas páginas de resultados. |
| `opts.SortField` | `string` | Não | Nome do campo usado para ordenar a listagem de programas de fidelidade. |
| `opts.Sort` | `string` | Não | Direção da ordenação dos programas retornados. |

**Retorno:** `(ProgramListResult, *Response, error)`. Devolve a lista de programas de fidelidade encontrados, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]LoyaltyProgram` | Lista com os programas de fidelidade retornados pela consulta. |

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
out, _, err := client.Program.List(ctx, &brevo.ProgramListOptions{
	Limit:     &limit,
	SortField: "created_at",
	Sort:      "desc",
})
if err != nil {
	return err
}
fmt.Println(out)
```

### Program.Publish

Publica um programa de fidelidade em rascunho para torná-lo ativo e disponível para uso.

**Quando usar:** Depois de revisar regras e ofertas em rascunho, para colocar o programa de fidelidade no ar e aceitar inscrições reais.

**Rota da API:** `POST /loyalty/config/programs/{pid}/publish`

```go
func (s *ProgramService) Publish(ctx context.Context, programID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade que será publicado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a publicação do programa e um eventual erro.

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
resp, err := client.Program.Publish(ctx, "prog-exemplo-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Program.RemoveSubscriptionMembers

Remove permanentemente contatos da lista de membros de uma assinatura em um programa de fidelidade. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Para desvincular participantes adicionais de uma assinatura compartilhada sem encerrar a assinatura principal.

**Rota da API:** `DELETE /loyalty/config/programs/{pid}/subscription-members`

```go
func (s *ProgramService) RemoveSubscriptionMembers(ctx context.Context, programID string, opts *ProgramRemoveSubscriptionMembersOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade do qual os membros serão removidos. |
| `opts.MemberContactIDs` | `string` | Não | Identificadores dos contatos membros que serão removidos da assinatura. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a remoção dos membros e um eventual erro.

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
resp, err := client.Program.RemoveSubscriptionMembers(ctx, "prog-exemplo-01", &brevo.ProgramRemoveSubscriptionMembersOptions{
	MemberContactIDs: "43,44",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Program.Update

Substitui completamente o nome, a descrição e os metadados de um programa de fidelidade existente.

**Quando usar:** Para regravar por completo o nome, a descrição e os metadados de um programa de fidelidade em uma atualização fechada.

**Rota da API:** `PUT /loyalty/config/programs/{pid}`

```go
func (s *ProgramService) Update(ctx context.Context, programID string, req ProgramUpdateParams) (LoyaltyProgram, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade que será atualizado. |
| `req.Description` | `string` | Não | Nova descrição do programa de fidelidade. |
| `req.Meta` | `map[string]any` | Não | Novo mapa de metadados associados ao programa de fidelidade. |
| `req.Name` | `string` | Sim | Novo nome do programa de fidelidade. |

**Retorno:** `(LoyaltyProgram, *Response, error)`. Devolve os dados atualizados do programa de fidelidade, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do programa de fidelidade. |
| `Name` | `string` | Nome do programa de fidelidade. |
| `Description` | `string` | Texto explicativo sobre o objetivo ou funcionamento do programa de fidelidade. |
| `Meta` | `map[string]any` | Metadados adicionais armazenados em formato chave-valor para o programa. |
| `State` | `string` | Estado atual de funcionamento do programa de fidelidade. |
| `SubscriptionPoolID` | `string` | Identificador do conjunto (pool) de códigos de assinatura vinculado ao programa. |
| `SubscriptionGeneratorID` | `string` | Identificador do gerador de códigos de assinatura vinculado ao programa. |
| `Pattern` | `string` | Padrão de formatação usado para gerar os códigos de assinatura do programa. |
| `CodeCount` | `int64` | Quantidade de códigos de assinatura disponíveis no programa de fidelidade. |
| `DocumentID` | `string` | Identificador do documento associado ao programa de fidelidade. |
| `BirthdayAttribute` | `string` | Nome do atributo de contato usado pelo programa para acompanhar aniversários. |
| `CreatedAt` | `string` | Data e hora em que o programa de fidelidade foi criado. |
| `UpdatedAt` | `string` | Data e hora da última atualização feita no programa de fidelidade. |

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
prog, _, err := client.Program.Update(ctx, "prog-exemplo-01", brevo.ProgramUpdateParams{
	Name:        "Clube Pontos Exemplo 2026",
	Description: "Benefícios atualizados para clientes recorrentes.",
	Meta:        map[string]any{"temporada": "2026"},
})
if err != nil {
	return err
}
fmt.Println(prog)
```

### Program.UpdatePartial

Atualiza parcialmente um programa de fidelidade, alterando apenas os campos enviados (nome, descrição ou metadados).

**Quando usar:** Para ajustar apenas um detalhe do programa de fidelidade, como a descrição ou um metadado, preservando o restante.

**Rota da API:** `PATCH /loyalty/config/programs/{pid}`

```go
func (s *ProgramService) UpdatePartial(ctx context.Context, programID string, req ProgramUpdatePartialParams) (LoyaltyProgram, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `programID` | `string` | Sim | Identificador textual do programa de fidelidade que receberá a atualização parcial. |
| `req.Description` | `string` | Não | Nova descrição do programa quando você quiser alterar apenas esse campo. |
| `req.Meta` | `map[string]any` | Não | Novos metadados do programa quando você quiser atualizar apenas essas informações. |
| `req.Name` | `string` | Não | Novo nome do programa quando você quiser renomeá-lo. |

**Retorno:** `(LoyaltyProgram, *Response, error)`. Devolve os dados atualizados do programa de fidelidade, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do programa de fidelidade. |
| `Name` | `string` | Nome do programa de fidelidade. |
| `Description` | `string` | Texto explicativo sobre o objetivo ou funcionamento do programa de fidelidade. |
| `Meta` | `map[string]any` | Metadados adicionais armazenados em formato chave-valor para o programa. |
| `State` | `string` | Estado atual de funcionamento do programa de fidelidade. |
| `SubscriptionPoolID` | `string` | Identificador do conjunto (pool) de códigos de assinatura vinculado ao programa. |
| `SubscriptionGeneratorID` | `string` | Identificador do gerador de códigos de assinatura vinculado ao programa. |
| `Pattern` | `string` | Padrão de formatação usado para gerar os códigos de assinatura do programa. |
| `CodeCount` | `int64` | Quantidade de códigos de assinatura disponíveis no programa de fidelidade. |
| `DocumentID` | `string` | Identificador do documento associado ao programa de fidelidade. |
| `BirthdayAttribute` | `string` | Nome do atributo de contato usado pelo programa para acompanhar aniversários. |
| `CreatedAt` | `string` | Data e hora em que o programa de fidelidade foi criado. |
| `UpdatedAt` | `string` | Data e hora da última atualização feita no programa de fidelidade. |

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
prog, _, err := client.Program.UpdatePartial(ctx, "prog-exemplo-01", brevo.ProgramUpdatePartialParams{
	Description: "Descrição revisada do programa de fidelidade.",
})
if err != nil {
	return err
}
fmt.Println(prog)
```

