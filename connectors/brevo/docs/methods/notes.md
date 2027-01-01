# Notes (Brevo SDK para Go)

Cria, consulta, edita e remove anotações vinculadas a contatos, empresas ou negócios no CRM.

### Notes.Create

Cria uma nova anotação de texto no CRM da Brevo e a vincula a contatos, empresas ou negócios.

**Quando usar:** Após uma ligação, reunião ou atendimento, para deixar o histórico registrado no CRM ligado ao contato, à empresa ou à negociação.

**Rota da API:** `POST /crm/notes`

```go
func (s *NotesService) Create(ctx context.Context, req NoteDataParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.CompanyIDs` | `[]string` | Não | Lista de identificadores textuais das empresas no CRM vinculadas à anotação. |
| `req.ContactIDs` | `[]int64` | Não | Lista de identificadores numéricos dos contatos no CRM vinculados à anotação. |
| `req.DealIDs` | `[]string` | Não | Lista de identificadores textuais dos negócios no CRM vinculados à anotação. |
| `req.Text` | `string` | Sim | Conteúdo de texto da anotação registrada no CRM. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador textual da anotação criada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
out, _, err := client.Notes.Create(ctx, brevo.NoteDataParams{
	Text:       "Cliente solicitou proposta revisada para 50 licenças.",
	ContactIDs: []int64{42},
	CompanyIDs: []string{"comp-exemplo-01"},
	DealIDs:    []string{"deal-exemplo-01"},
})
if err != nil {
	return err
}
fmt.Println(out.ID)
```

### Notes.Delete

Exclui permanentemente uma anotação do CRM da Brevo. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Para remover anotações duplicadas, lançadas no cadastro errado ou que não devem mais constar no histórico do CRM.

**Rota da API:** `DELETE /crm/notes/{id}`

```go
func (s *NotesService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual da anotação no CRM que será removida permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da anotação e um eventual erro.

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
resp, err := client.Notes.Delete(ctx, "note-exemplo-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Notes.Get

Consulta o texto e os vínculos de uma anotação específica do CRM da Brevo.

**Quando usar:** Ao abrir o detalhe de uma anotação específica no CRM para leitura completa ou antes de propor uma edição.

**Rota da API:** `GET /crm/notes/{id}`

```go
func (s *NotesService) Get(ctx context.Context, id string) (Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual da anotação no CRM que você deseja consultar. |

**Retorno:** `(Note, *Response, error)`. Devolve os dados completos da anotação, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da anotação no CRM. |
| `Text` | `string` | Conteúdo escrito na anotação. |
| `ContactIDs` | `[]int64` | Identificadores numéricos dos contatos vinculados a esta anotação. |
| `CompanyIDs` | `[]string` | Identificadores das empresas vinculadas a esta anotação. |
| `DealIDs` | `[]string` | Identificadores dos negócios (deals) vinculados a esta anotação. |
| `AuthorID` | `map[string]any` | Dados da conta do usuário que criou a anotação no CRM. |
| `CreatedAt` | `string` | Data e hora em que a anotação foi criada. |
| `UpdatedAt` | `string` | Data e hora da última edição feita na anotação. |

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
note, _, err := client.Notes.Get(ctx, "note-exemplo-01")
if err != nil {
	return err
}
fmt.Println(note)
```

### Notes.List

Lista as anotações registradas no CRM da Brevo, com filtros opcionais por período e por entidade vinculada.

**Quando usar:** Para montar a linha do tempo de interações de um contato, empresa ou negócio dentro de um período escolhido.

**Rota da API:** `GET /crm/notes`

```go
func (s *NotesService) List(ctx context.Context, opts *NotesListOptions) ([]Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Entity` | `string` | Não | Tipo de entidade do CRM (como contatos, empresas ou negócios) usado para filtrar as anotações. |
| `opts.EntityIDs` | `string` | Não | Identificadores específicos das entidades escolhidas para restringir as anotações listadas. |
| `opts.DateFrom` | `*int64` | Não | Data inicial usada para filtrar anotações criadas a partir desse momento. |
| `opts.DateTo` | `*int64` | Não | Data final usada para filtrar anotações criadas até esse momento. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada na paginação da lista de anotações. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de anotações retornadas por página. |
| `opts.Sort` | `string` | Não | Ordem de classificação das anotações retornadas. |

**Retorno:** `([]Note, *Response, error)`. Devolve a lista de anotações encontradas, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da anotação no CRM. |
| `Text` | `string` | Conteúdo escrito na anotação. |
| `ContactIDs` | `[]int64` | Identificadores numéricos dos contatos vinculados a esta anotação. |
| `CompanyIDs` | `[]string` | Identificadores das empresas vinculadas a esta anotação. |
| `DealIDs` | `[]string` | Identificadores dos negócios (deals) vinculados a esta anotação. |
| `AuthorID` | `map[string]any` | Dados da conta do usuário que criou a anotação no CRM. |
| `CreatedAt` | `string` | Data e hora em que a anotação foi criada. |
| `UpdatedAt` | `string` | Data e hora da última edição feita na anotação. |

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
notes, _, err := client.Notes.List(ctx, &brevo.NotesListOptions{
	Entity:    "contacts",
	EntityIDs: "42",
	Limit:     &limit,
	Sort:      "desc",
})
if err != nil {
	return err
}
fmt.Println(len(notes))
```

### Notes.Update

Atualiza o texto ou os vínculos com contatos, empresas e negócios de uma anotação existente no CRM.

**Quando usar:** Para corrigir o texto de uma anotação existente ou ajustar os contatos, empresas e negócios associados a ela.

**Rota da API:** `PATCH /crm/notes/{id}`

```go
func (s *NotesService) Update(ctx context.Context, id string, req NoteDataParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual da anotação no CRM que será atualizada. |
| `req.CompanyIDs` | `[]string` | Não | Nova lista de identificadores textuais das empresas vinculadas à anotação. |
| `req.ContactIDs` | `[]int64` | Não | Nova lista de identificadores numéricos dos contatos vinculados à anotação. |
| `req.DealIDs` | `[]string` | Não | Nova lista de identificadores textuais dos negócios vinculados à anotação. |
| `req.Text` | `string` | Sim | Novo conteúdo de texto da anotação. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização da anotação e um eventual erro.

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
resp, err := client.Notes.Update(ctx, "note-exemplo-01", brevo.NoteDataParams{
	Text:       "Proposta aprovada em reunião; aguardando assinatura.",
	ContactIDs: []int64{42},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

