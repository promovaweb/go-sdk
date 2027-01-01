# Blinket (Eduzz SDK para Go)

Blinket é a plataforma de gestão de eventos presenciais e online da Eduzz; este serviço cobre eventos, ingressos, lista de presença, check-in, reenvio de ingressos e etiquetas de participantes.

### Blinket.AddAttendanceManually

Inclui manualmente um participante na lista de presença de um evento no Blinket. Não repete automaticamente em falha.

**Quando usar:** Use para cortesias, palestrantes ou inscrições feitas fora do checkout.

**Rota da API:** `POST /blinket/v1/attendance-list/add-manually`

```go
func (s *BlinketService) AddAttendanceManually(ctx context.Context, in AddBlinketAttendanceInput) (BlinketAttendance, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.EventID` | `string` | Sim | Identificador do evento onde o participante será incluído. |
| `in.TicketID` | `string` | Sim | Identificador do tipo de ingresso atribuído ao participante. |
| `in.Name` | `string` | Sim | Nome completo do participante. |
| `in.Document` | `string` | Sim | CPF, CNPJ ou outro documento de identificação do participante. |
| `in.DocumentType` | `string` | Sim | Tipo do documento informado (como CPF ou CNPJ). |
| `in.Email` | `string` | Sim | E-mail do participante que receberá o ingresso. |
| `in.Phone` | `string` | Sim | Telefone de contato do participante. |
| `in.UseStock` | `bool` | Sim | Quando true, desconta o ingresso do estoque disponível do lote. |

**Retorno:** `(BlinketAttendance, *Response, error)`. Devolve o registro do participante criado com chave de convite e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da participação no evento. |
| `InviteKey` | `string` | Chave única do ingresso usada para check-in e edição cadastral. |
| `Name` | `string` | Nome completo do participante. |
| `Email` | `string` | E-mail do participante. |
| `Document` | `string` | Número do documento de identificação do participante. |
| `DocumentType` | `string` | Tipo de documento informado (como CPF ou RG). |
| `Phone` | `string` | Telefone informado pelo participante. |
| `PhoneNumber` | `string` | Número de telefone formatado do participante. |
| `Status` | `string` | Código da situação atual do ingresso. |
| `TicketID` | `string` | Identificador do tipo de ingresso adquirido. |
| `TicketName` | `string` | Nome da categoria do ingresso. |
| `CheckinDate` | `string` | Data e hora em que o participante fez check-in no evento. |
| `ManuallyCreated` | `bool` | Indica se o participante foi incluído manualmente fora do checkout. |
| `FromSqueeze` | `bool` | Indica se o participante veio de uma página de captura. |
| `EduzzID` | `string` | Identificador do usuário na Eduzz. |
| `FirstEduzzID` | `string` | Identificador original do usuário Eduzz vinculado ao ingresso. |
| `InvoiceID` | `string` | Identificador da fatura que originou o ingresso. |
| `EventID` | `string` | Identificador do evento associado. |
| `CreatedAt` | `string` | Data e hora de criação da inscrição. |
| `ModifiedAt` | `string` | Data e hora da última alteração na inscrição. |
| `InvoiceCustomerName` | `string` | Nome completo de quem comprou o ingresso. |
| `InvoiceCustomerEmail` | `string` | E-mail de quem comprou o ingresso. |
| `InvoiceCustomerEduzzID` | `string` | Identificador Eduzz de quem comprou o ingresso. |
| `InvoiceCustomerDocument` | `string` | Documento de quem comprou o ingresso. |
| `InvoiceCreatedAt` | `string` | Data e hora de emissão da fatura. |
| `InvoicePaidAt` | `string` | Data e hora de confirmação do pagamento da fatura. |
| `InvoiceAmount` | `Decimal` | Valor pago na fatura do ingresso. |
| `CustomFields` | `json.RawMessage` | Respostas de campos personalizados preenchidos na inscrição. |
| `StatusDescription` | `string` | Descrição legível da situação do ingresso. |
| `Tags` | `[]string` | Etiquetas associadas ao participante no evento. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
att, _, err := client.Blinket.AddAttendanceManually(ctx, eduzz.AddBlinketAttendanceInput{
	EventID:      "evt-123",
	TicketID:     "tkt-456",
	Name:         "Maria Silva",
	Email:        "maria@example.com",
	Document:     "12345678909",
	DocumentType: "CPF",
})
if err != nil {
	return err
}
fmt.Println(att.ID, att.InviteKey)
```

### Blinket.AssignAttendanceTag

Vincula participantes (por ID ou por e-mail) a uma etiqueta no Blinket. Não repete automaticamente.

**Quando usar:** Use para marcar grupos de inscritos com etiquetas de acesso ou atendimento.

**Rota da API:** `POST /blinket/v2/attendance-tags/{id}/attendance-list`

```go
func (s *BlinketService) AssignAttendanceTag(ctx context.Context, tagID string, in AssignAttendanceTagInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `tagID` | `string` | Sim | Identificador da etiqueta de participantes no Blinket. |
| `in.AttendanceIDs` | `[]string` | Sim | Identificadores dos participantes que receberão a etiqueta. |
| `in.AttendanceEmails` | `[]string` | Sim | E-mails dos participantes que receberão a etiqueta. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a associação.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.Blinket.AssignAttendanceTag(ctx, "tag-123", eduzz.AssignAttendanceTagInput{
	AttendanceEmails: []string{"maria@example.com"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Blinket.CheckIn

Registra ou desfaz o check-in de um ou mais participantes em um dia do evento no Blinket. Não repete automaticamente.

**Quando usar:** Use no credenciamento de portaria ou aplicativo de leitura de QR Code.

**Rota da API:** `PUT /blinket/v1/attendance-list/check-in`

```go
func (s *BlinketService) CheckIn(ctx context.Context, in BlinketCheckInInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.Checkin` | `*bool` | Não | Quando true, registra presença; quando false, desfaz o check-in. |
| `in.Day` | `string` | Não | Data do dia de evento em que o check-in está sendo registrado. |
| `in.Attendances.InviteKey` | `string` | Sim | Chave única do ingresso do participante. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando o registro do check-in.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
confirmar := true
resp, err := client.Blinket.CheckIn(ctx, eduzz.BlinketCheckInInput{
	Checkin:     &confirmar,
	Day:         "2026-05-10",
	Attendances: []eduzz.BlinketCheckInItem{{InviteKey: "inv-789"}},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Blinket.CreateAttendanceTag

Cria uma nova etiqueta colorida para segmentar participantes no Blinket. Não repete automaticamente.

**Quando usar:** Use para criar classificações de credenciamento antes de atribuí-las aos inscritos.

**Rota da API:** `POST /blinket/v1/attendance-tags`

```go
func (s *BlinketService) CreateAttendanceTag(ctx context.Context, in BlinketAttendanceTagInput) (BlinketAttendanceTag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.Title` | `string` | Sim | Nome da etiqueta exibido no credenciamento. |
| `in.Color` | `string` | Sim | Cor hexadecimal da etiqueta (por exemplo, #FF9900). |

**Retorno:** `(BlinketAttendanceTag, *Response, error)`. Devolve a etiqueta criada com identificador, título e cor, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta. |
| `Title` | `string` | Nome exibido na etiqueta (como VIP ou Staff). |
| `Color` | `string` | Cor hexadecimal da etiqueta na interface. |
| `CreatedAt` | `string` | Data e hora de criação da etiqueta. |
| `ModifiedAt` | `string` | Data e hora da última alteração da etiqueta. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
tag, _, err := client.Blinket.CreateAttendanceTag(ctx, eduzz.BlinketAttendanceTagInput{
	Title: "VIP",
	Color: "#FF9900",
})
if err != nil {
	return err
}
fmt.Println(tag.ID, tag.Title)
```

### Blinket.DeleteAttendanceTag

Remove permanentemente uma etiqueta de participantes no Blinket. Esta ação não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use para apagar definitivamente uma etiqueta que não será mais usada.

**Rota da API:** `DELETE /blinket/v1/attendance-tags/{id}`

```go
func (s *BlinketService) DeleteAttendanceTag(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.Blinket.DeleteAttendanceTag(ctx, "tag-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Blinket.EventsIter

Percorre automaticamente todas as páginas de eventos do Blinket.

**Quando usar:** Use quando precisar carregar todos os eventos da conta sem gerenciar páginas manualmente.

**Rota da API:** Iterador local que chama Blinket.ListEvents página a página até o fim.

```go
func (s *BlinketService) EventsIter(ctx context.Context, opts ListBlinketEventsOptions) iter.Seq2[BlinketEvent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Order` | `string` | Não | Critério de ordenação dos eventos. |
| `opts.Type` | `string` | Não | Filtra pela modalidade do evento (presencial, online ou híbrido). |
| `opts.Search` | `string` | Não | Texto livre para buscar eventos pelo título. |
| `opts.StartDate` | `time.Time` | Não | Início do intervalo de datas dos eventos. |
| `opts.EndDate` | `time.Time` | Não | Fim do intervalo de datas dos eventos. |

**Retorno:** `iter.Seq2[BlinketEvent, error]`. Devolve um iterador Go (iter.Seq2) que entrega um evento do Blinket por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for ev, err := range client.Blinket.EventsIter(ctx, eduzz.ListBlinketEventsOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(ev.ID, ev.Title)
}
```

### Blinket.GetEvent

Consulta os detalhes completos de um evento no Blinket, incluindo endereço, ingressos e lotes.

**Quando usar:** Use quando já possui o identificador do evento e precisa dos lotes, links de venda ou transmissão.

**Rota da API:** `GET /blinket/v1/events/{id}`

```go
func (s *BlinketService) GetEvent(ctx context.Context, id string) (BlinketEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(BlinketEvent, *Response, error)`. Devolve os dados completos do evento (BlinketEvent) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do evento. |
| `UserID` | `string` | Identificador do produtor responsável pelo evento. |
| `Type` | `string` | Modalidade do evento (presencial, online ou híbrido). |
| `Title` | `string` | Nome público do evento. |
| `Description` | `string` | Descrição apresentada na página do evento. |
| `SaleURL` | `string` | Link público da página de venda de ingressos. |
| `StreamURL` | `string` | Endereço da transmissão ao vivo, quando online. |
| `ReserveTime` | `int` | Tempo de reserva do ingresso durante o checkout. |
| `TransmissionLinks` | `[]string` | Links adicionais de transmissão por dia ou sala. |
| `IsLive` | `bool` | Indica se o evento está publicado e ativo. |
| `Files` | `[]string` | Materiais ou anexos vinculados ao evento. |
| `ActivePrecheckout` | `bool` | Indica se o pré-checkout está habilitado. |
| `ImageURL` | `string` | Endereço da imagem de capa do evento. |
| `StartAt` | `string` | Data e hora de início do evento. |
| `EndAt` | `string` | Data e hora de encerramento do evento. |
| `CreatedAt` | `string` | Data e hora de criação do evento. |
| `ModifiedAt` | `string` | Data e hora da última edição do evento. |
| `Tickets` | `[]BlinketTicket` | Tipos de ingresso configurados para o evento. |
| `Address` | `BlinketAddress` | Endereço físico do evento, quando presencial. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
ev, _, err := client.Blinket.GetEvent(ctx, "evt-123")
if err != nil {
	return err
}
fmt.Println(ev.Title, len(ev.Tickets))
```

### Blinket.ListAttendanceTagMembers

Lista os identificadores dos participantes associados a uma etiqueta no Blinket.

**Quando usar:** Use para conferir quem está marcado com determinada etiqueta antes de alterar ou remover vínculos.

**Rota da API:** `GET /blinket/v1/attendance-tags/{id}/attendance-list`

```go
func (s *BlinketService) ListAttendanceTagMembers(ctx context.Context, tagID string) (ItemsEnvelope[string], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `tagID` | `string` | Sim | Identificador da etiqueta de participantes no Blinket. |

**Retorno:** `(ItemsEnvelope[string], *Response, error)`. Devolve um envelope contendo a lista de identificadores de participantes da etiqueta e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de registros retornados pelo endpoint. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Blinket.ListAttendanceTagMembers(ctx, "tag-123")
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Blinket.ListAttendanceTags

Lista uma página de etiquetas usadas para agrupar participantes nos eventos do Blinket.

**Quando usar:** Use para consultar as etiquetas já criadas (como VIP, Palestrante ou Imprensa) e seus IDs.

**Rota da API:** `GET /blinket/v1/attendance-tags`

```go
func (s *BlinketService) ListAttendanceTags(ctx context.Context, opts PageOptions) (Page[BlinketAttendanceTag], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[BlinketAttendanceTag], *Response, error)`. Devolve uma página de etiquetas de participantes (BlinketAttendanceTag) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Blinket.ListAttendanceTags(ctx, eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Blinket.ListAttendancesByEvent

Lista uma página de participantes inscritos em um evento do Blinket com filtros por busca, ingresso, tag e status.

**Quando usar:** Use para montar listas de credenciamento, conferência de check-in ou relatórios de inscritos.

**Rota da API:** `GET /blinket/v1/attendance-list/by-event/{id}`

```go
func (s *BlinketService) ListAttendancesByEvent(ctx context.Context, eventID string, opts ListBlinketAttendancesOptions) (Page[BlinketAttendance], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `eventID` | `string` | Sim | Identificador do evento no Blinket. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de participante. |
| `opts.Search` | `string` | Não | Texto livre para buscar por nome, e-mail ou documento. |
| `opts.Order` | `string` | Não | Critério de ordenação da lista de participantes. |
| `opts.Tickets` | `string` | Não | Filtra por identificadores de tipos de ingresso. |
| `opts.Tags` | `string` | Não | Filtra por etiquetas vinculadas ao participante. |
| `opts.AttendanceSituation` | `string` | Não | Filtra pela situação de presença ou credenciamento. |
| `opts.Status` | `string` | Não | Filtra pela situação do ingresso. |
| `opts.ModifiedAtGte` | `time.Time` | Não | Traz apenas inscrições alteradas a partir desta data e hora. |
| `opts.ModifiedAtLte` | `time.Time` | Não | Traz apenas inscrições alteradas até esta data e hora. |

**Retorno:** `(Page[BlinketAttendance], *Response, error)`. Devolve uma página de participantes do evento (BlinketAttendance) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Blinket.ListAttendancesByEvent(ctx, "evt-123", eduzz.ListBlinketAttendancesOptions{Search: "Maria"})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Blinket.ListEvents

Lista uma página de eventos cadastrados no Blinket, com filtros por busca, tipo e período.

**Quando usar:** Use para exibir a agenda de eventos e obter o identificador antes de consultar participantes.

**Rota da API:** `GET /blinket/v1/events`

```go
func (s *BlinketService) ListEvents(ctx context.Context, opts ListBlinketEventsOptions) (Page[BlinketEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Order` | `string` | Não | Critério de ordenação dos eventos. |
| `opts.Type` | `string` | Não | Filtra pela modalidade do evento (presencial, online ou híbrido). |
| `opts.Search` | `string` | Não | Texto livre para buscar eventos pelo título. |
| `opts.StartDate` | `time.Time` | Não | Início do intervalo de datas dos eventos. |
| `opts.EndDate` | `time.Time` | Não | Fim do intervalo de datas dos eventos. |

**Retorno:** `(Page[BlinketEvent], *Response, error)`. Devolve uma página de eventos do Blinket com totais de paginação e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Blinket.ListEvents(ctx, eduzz.ListBlinketEventsOptions{Search: "Imersao"})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Blinket.RemoveAttendanceTagMembers

Desvincula todos os participantes associados a uma etiqueta no Blinket. Atenção: altera os vínculos em lote e não repete automaticamente.

**Quando usar:** Use quando precisar esvaziar completamente a lista de membros de uma etiqueta.

**Rota da API:** `DELETE /blinket/v1/attendance-tags/{id}/attendance-list`

```go
func (s *BlinketService) RemoveAttendanceTagMembers(ctx context.Context, tagID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `tagID` | `string` | Sim | Identificador da etiqueta de participantes no Blinket. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a remoção dos vínculos.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.Blinket.RemoveAttendanceTagMembers(ctx, "tag-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Blinket.ResendTicketEmail

Reenvia o e-mail com o ingresso do evento para o participante no Blinket. Atenção: envia e-mail diretamente ao cliente final e não repete automaticamente.

**Quando usar:** Use quando o participante não encontrar o ingresso na caixa de entrada e pedir segunda via.

**Rota da API:** `POST /blinket/v1/attendance-list/resend-ticket-email`

```go
func (s *BlinketService) ResendTicketEmail(ctx context.Context, in ResendTicketEmailInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.UserEmail` | `string` | Sim | E-mail do participante que receberá o ingresso novamente. |
| `in.EventID` | `string` | Sim | Identificador do evento no Blinket. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando o disparo do e-mail.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.Blinket.ResendTicketEmail(ctx, eduzz.ResendTicketEmailInput{
	EventID:   "evt-123",
	UserEmail: "maria@example.com",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Blinket.UpdateAttendanceByInviteKey

Atualiza os dados cadastrais de um participante no Blinket usando a chave única do ingresso (inviteKey). Não repete automaticamente.

**Quando usar:** Use para corrigir nome, documento, e-mail ou telefone de um participante já inscrito.

**Rota da API:** `PUT /blinket/v1/attendance-list/update-by-invitekey/{id}`

```go
func (s *BlinketService) UpdateAttendanceByInviteKey(ctx context.Context, inviteKey string, in UpdateBlinketAttendanceInput) (BlinketAttendance, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `inviteKey` | `string` | Sim | Chave única do ingresso do participante no Blinket. |
| `in.Name` | `string` | Sim | Novo nome completo do participante. |
| `in.Document` | `string` | Sim | Novo número de documento do participante. |
| `in.DocumentType` | `string` | Sim | Tipo de documento informado (como CPF ou RG). |
| `in.Email` | `string` | Sim | Novo endereço de e-mail do participante. |
| `in.Phone` | `string` | Não | Novo telefone de contato do participante. |

**Retorno:** `(BlinketAttendance, *Response, error)`. Devolve os dados atualizados do participante (BlinketAttendance) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da participação no evento. |
| `InviteKey` | `string` | Chave única do ingresso usada para check-in e edição cadastral. |
| `Name` | `string` | Nome completo do participante. |
| `Email` | `string` | E-mail do participante. |
| `Document` | `string` | Número do documento de identificação do participante. |
| `DocumentType` | `string` | Tipo de documento informado (como CPF ou RG). |
| `Phone` | `string` | Telefone informado pelo participante. |
| `PhoneNumber` | `string` | Número de telefone formatado do participante. |
| `Status` | `string` | Código da situação atual do ingresso. |
| `TicketID` | `string` | Identificador do tipo de ingresso adquirido. |
| `TicketName` | `string` | Nome da categoria do ingresso. |
| `CheckinDate` | `string` | Data e hora em que o participante fez check-in no evento. |
| `ManuallyCreated` | `bool` | Indica se o participante foi incluído manualmente fora do checkout. |
| `FromSqueeze` | `bool` | Indica se o participante veio de uma página de captura. |
| `EduzzID` | `string` | Identificador do usuário na Eduzz. |
| `FirstEduzzID` | `string` | Identificador original do usuário Eduzz vinculado ao ingresso. |
| `InvoiceID` | `string` | Identificador da fatura que originou o ingresso. |
| `EventID` | `string` | Identificador do evento associado. |
| `CreatedAt` | `string` | Data e hora de criação da inscrição. |
| `ModifiedAt` | `string` | Data e hora da última alteração na inscrição. |
| `InvoiceCustomerName` | `string` | Nome completo de quem comprou o ingresso. |
| `InvoiceCustomerEmail` | `string` | E-mail de quem comprou o ingresso. |
| `InvoiceCustomerEduzzID` | `string` | Identificador Eduzz de quem comprou o ingresso. |
| `InvoiceCustomerDocument` | `string` | Documento de quem comprou o ingresso. |
| `InvoiceCreatedAt` | `string` | Data e hora de emissão da fatura. |
| `InvoicePaidAt` | `string` | Data e hora de confirmação do pagamento da fatura. |
| `InvoiceAmount` | `Decimal` | Valor pago na fatura do ingresso. |
| `CustomFields` | `json.RawMessage` | Respostas de campos personalizados preenchidos na inscrição. |
| `StatusDescription` | `string` | Descrição legível da situação do ingresso. |
| `Tags` | `[]string` | Etiquetas associadas ao participante no evento. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
att, _, err := client.Blinket.UpdateAttendanceByInviteKey(ctx, "inv-789", eduzz.UpdateBlinketAttendanceInput{
	Name:  "Maria Souza",
	Email: "maria@example.com",
})
if err != nil {
	return err
}
fmt.Println(att.ID, att.Name)
```

### Blinket.UpdateAttendanceTag

Atualiza título ou cor de uma etiqueta de participantes existente no Blinket. Não repete automaticamente.

**Quando usar:** Use para renomear ou trocar a cor de uma etiqueta já cadastrada.

**Rota da API:** `PUT /blinket/v1/attendance-tags/{id}`

```go
func (s *BlinketService) UpdateAttendanceTag(ctx context.Context, id string, in BlinketAttendanceTagInput) (BlinketAttendanceTag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.Title` | `string` | Sim | Nome da etiqueta exibido no credenciamento. |
| `in.Color` | `string` | Sim | Cor hexadecimal da etiqueta (por exemplo, #FF9900). |

**Retorno:** `(BlinketAttendanceTag, *Response, error)`. Devolve a etiqueta atualizada com os novos dados e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da etiqueta. |
| `Title` | `string` | Nome exibido na etiqueta (como VIP ou Staff). |
| `Color` | `string` | Cor hexadecimal da etiqueta na interface. |
| `CreatedAt` | `string` | Data e hora de criação da etiqueta. |
| `ModifiedAt` | `string` | Data e hora da última alteração da etiqueta. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
tag, _, err := client.Blinket.UpdateAttendanceTag(ctx, "tag-123", eduzz.BlinketAttendanceTagInput{
	Title: "VIP Gold",
	Color: "#CC7700",
})
if err != nil {
	return err
}
fmt.Println(tag.ID, tag.Title)
```

