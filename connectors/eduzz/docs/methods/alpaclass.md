# Alpaclass (Eduzz SDK para Go)

Alpaclass é a plataforma de escolas online e áreas de membros da Eduzz; este serviço gerencia escolas, pacotes de entrega, alunos, matrículas, certificados e pendências documentais.

### Alpaclass.CreateStudent

Cadastra um novo aluno em uma escola do Alpaclass. Pode disparar e-mail de boas-vindas ao aluno e não repete automaticamente em caso de falha.

**Quando usar:** Use ao provisionar um aluno diretamente via integração externa na escola.

**Rota da API:** `POST /alpaclass/v1/producer/teams/{teamId}/students`

```go
func (s *AlpaclassService) CreateStudent(ctx context.Context, teamID string, in CreateAlpaclassStudentInput) (AlpaclassStudent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `in.Name` | `string` | Sim | Nome completo do aluno. |
| `in.Email` | `string` | Sim | E-mail principal usado pelo aluno para acessar a escola. |
| `in.Phone` | `string` | Sim | Telefone de contato do aluno. |
| `in.Document` | `string` | Sim | CPF ou documento de identificação do aluno. |
| `in.Tags` | `[]string` | Sim | Etiquetas opcionais atribuídas ao cadastro do aluno. |

**Retorno:** `(AlpaclassStudent, *Response, error)`. Devolve o aluno recém-criado com identificador e data de cadastro, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do aluno no Alpaclass. |
| `Name` | `string` | Nome completo do aluno. |
| `Email` | `string` | E-mail usado pelo aluno para acessar a escola. |
| `Document` | `string` | CPF ou documento de identificação do aluno. |
| `Phone` | `string` | Telefone de contato do aluno. |
| `PendingDocuments` | `bool` | Indica se o aluno tem documentos obrigatórios pendentes de envio. |
| `CreatedAt` | `string` | Momento em que o aluno foi cadastrado na escola. |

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
aluno, _, err := client.Alpaclass.CreateStudent(ctx, "team-123", eduzz.CreateAlpaclassStudentInput{
	Name:     "Maria Silva",
	Email:    "maria@example.com",
	Document: "12345678909",
})
if err != nil {
	return err
}
fmt.Println(aluno.ID, aluno.CreatedAt)
```

### Alpaclass.GetDelivery

Consulta os detalhes de um pacote de entrega específico no Alpaclass.

**Quando usar:** Use quando já possui o identificador do pacote e quer ver prazo de acesso, status e tags.

**Rota da API:** `GET /alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}`

```go
func (s *AlpaclassService) GetDelivery(ctx context.Context, teamID, deliveryID string) (AlpaclassDelivery, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `deliveryID` | `string` | Sim | Identificador do pacote de entrega no Alpaclass. |

**Retorno:** `(AlpaclassDelivery, *Response, error)`. Devolve os dados completos do pacote de entrega (AlpaclassDelivery) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do pacote de entrega. |
| `Name` | `string` | Nome do pacote de entrega na escola. |
| `Platform` | `string` | Plataforma de vendas integrada ao pacote (como Eduzz). |
| `PlatformProductID` | `string` | Identificador do produto na plataforma de vendas. |
| `PlatformOfferID` | `string` | Identificador da oferta na plataforma de vendas. |
| `IsActive` | `bool` | Indica se o pacote está ativo para novas matrículas. |
| `IsSubscription` | `bool` | Indica se o acesso do pacote depende de assinatura recorrente. |
| `AutoRemoveAccess` | `bool` | Indica se o acesso é removido automaticamente ao fim do prazo ou cancelamento. |
| `Tags` | `[]string` | Etiquetas aplicadas automaticamente aos alunos deste pacote. |
| `EndsAfter` | `int` | Prazo de validade do acesso concedido pelo pacote. |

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
del, _, err := client.Alpaclass.GetDelivery(ctx, "team-123", "del-456")
if err != nil {
	return err
}
fmt.Println(del.Name, del.IsActive)
```

### Alpaclass.GetStudent

Consulta os dados cadastrais completos de um aluno específico no Alpaclass.

**Quando usar:** Use quando já tem o identificador do aluno e precisa conferir telefone, documento ou pendências.

**Rota da API:** `GET /alpaclass/v1/producer/teams/{teamId}/students/{studentId}`

```go
func (s *AlpaclassService) GetStudent(ctx context.Context, teamID, studentID string) (AlpaclassStudent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `studentID` | `string` | Sim | Identificador único do aluno. |

**Retorno:** `(AlpaclassStudent, *Response, error)`. Devolve o cadastro do aluno (AlpaclassStudent) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do aluno no Alpaclass. |
| `Name` | `string` | Nome completo do aluno. |
| `Email` | `string` | E-mail usado pelo aluno para acessar a escola. |
| `Document` | `string` | CPF ou documento de identificação do aluno. |
| `Phone` | `string` | Telefone de contato do aluno. |
| `PendingDocuments` | `bool` | Indica se o aluno tem documentos obrigatórios pendentes de envio. |
| `CreatedAt` | `string` | Momento em que o aluno foi cadastrado na escola. |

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
aluno, _, err := client.Alpaclass.GetStudent(ctx, "team-123", "stu-789")
if err != nil {
	return err
}
fmt.Println(aluno.Name, aluno.PendingDocuments)
```

### Alpaclass.ListDeliveries

Lista uma página de pacotes de entrega configurados para uma equipe no Alpaclass.

**Quando usar:** Use para consultar os pacotes de acesso e ofertas vinculados à escola.

**Rota da API:** `GET /alpaclass/v1/producer/teams/{teamId}/deliveries`

```go
func (s *AlpaclassService) ListDeliveries(ctx context.Context, teamID string, opts ListAlpaclassDeliveriesOptions) (Page[AlpaclassDelivery], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Sort` | `string` | Não | Critério de ordenação da listagem (por exemplo, name ou created_at). |

**Retorno:** `(Page[AlpaclassDelivery], *Response, error)`. Devolve uma página de pacotes de entrega do Alpaclass com totais de paginação e metadados HTTP.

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
page, _, err := client.Alpaclass.ListDeliveries(ctx, "team-123", eduzz.ListAlpaclassDeliveriesOptions{})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Alpaclass.ListDeliveryCourses

Lista uma página de cursos incluídos em um pacote de entrega do Alpaclass.

**Quando usar:** Use para saber quais cursos o aluno recebe ao adquirir um pacote específico.

**Rota da API:** `GET /alpaclass/v1/producer/teams/{teamId}/deliveries/{deliveryId}/courses`

```go
func (s *AlpaclassService) ListDeliveryCourses(ctx context.Context, teamID, deliveryID string, opts ListAlpaclassDeliveriesOptions) (Page[AlpaclassCourse], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `deliveryID` | `string` | Sim | Identificador do pacote de entrega no Alpaclass. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Sort` | `string` | Não | Critério de ordenação da listagem (por exemplo, name ou created_at). |

**Retorno:** `(Page[AlpaclassCourse], *Response, error)`. Devolve uma página de cursos do pacote de entrega e os metadados HTTP.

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
page, _, err := client.Alpaclass.ListDeliveryCourses(ctx, "team-123", "del-456", eduzz.ListAlpaclassDeliveriesOptions{})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Alpaclass.ListStudentEnrollments

Lista uma página de matrículas de um aluno em uma escola do Alpaclass.

**Quando usar:** Use para consultar em quais cursos o aluno está matriculado e obter o identificador da matrícula.

**Rota da API:** `GET /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/enrollments`

```go
func (s *AlpaclassService) ListStudentEnrollments(ctx context.Context, teamID, studentID string, opts PageOptions) (Page[AlpaclassEnrollment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `studentID` | `string` | Sim | Identificador único do aluno. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[AlpaclassEnrollment], *Response, error)`. Devolve uma página com as matrículas do aluno e os metadados HTTP.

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
page, _, err := client.Alpaclass.ListStudentEnrollments(ctx, "team-123", "stu-789", eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Alpaclass.ListStudents

Lista uma página de alunos cadastrados em uma escola do Alpaclass com filtros por e-mail, documento e período.

**Quando usar:** Use para buscar alunos específicos ou consultar a base de alunos página por página.

**Rota da API:** `GET /alpaclass/v1/producer/teams/{teamId}/students`

```go
func (s *AlpaclassService) ListStudents(ctx context.Context, teamID string, opts ListAlpaclassStudentsOptions) (Page[AlpaclassStudent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Sort` | `string` | Não | Critério de ordenação dos alunos retornados. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de aluno. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do aluno. |
| `opts.Document` | `string` | Não | Filtra pelo CPF ou documento do aluno. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do intervalo de cadastro (UTC). |
| `opts.EndDate` | `time.Time` | Não | Data final do intervalo de cadastro (UTC). |
| `opts.IsFrozen` | `*bool` | Não | Filtra alunos com acesso congelado (true) ou ativo (false). |

**Retorno:** `(Page[AlpaclassStudent], *Response, error)`. Devolve uma página de alunos do Alpaclass com totais de paginação e metadados HTTP.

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
page, _, err := client.Alpaclass.ListStudents(ctx, "team-123", eduzz.ListAlpaclassStudentsOptions{Email: "aluno@example.com"})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Alpaclass.ListTeams

Lista as escolas e equipes cadastradas no Alpaclass vinculadas à conta do produtor.

**Quando usar:** Use para descobrir o identificador da equipe antes de consultar alunos ou pacotes de entrega.

**Rota da API:** `GET /alpaclass/v1/producer/teams`

```go
func (s *AlpaclassService) ListTeams(ctx context.Context, opts ListAlpaclassTeamsOptions) (ItemsEnvelope[AlpaclassTeam], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Sort` | `string` | Não | Critério de ordenação das equipes retornadas. |

**Retorno:** `(ItemsEnvelope[AlpaclassTeam], *Response, error)`. Devolve o envelope com a lista de equipes do Alpaclass e os metadados HTTP.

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
res, _, err := client.Alpaclass.ListTeams(ctx, eduzz.ListAlpaclassTeamsOptions{Sort: "name"})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Alpaclass.ReplaceEnrollmentCertificate

Substitui o arquivo de certificado vinculado a uma matrícula no Alpaclass. Atenção: sobrescreve o certificado anterior sem desfazer automaticamente e não repete em falha.

**Quando usar:** Use quando precisar trocar o link do certificado emitido para um aluno específico.

**Rota da API:** `POST /alpaclass/v1/producer/teams/{teamSlug}/enrollments/{enrollmentId}/certificate`

```go
func (s *AlpaclassService) ReplaceEnrollmentCertificate(ctx context.Context, teamSlug, enrollmentID string, in ReplaceAlpaclassCertificateInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamSlug` | `string` | Sim | Identificador curto (slug) da escola no Alpaclass. |
| `enrollmentID` | `string` | Sim | Identificador da matrícula do aluno. |
| `in.URL` | `string` | Sim | Link HTTPS para o arquivo do novo certificado. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a substituição.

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
resp, err := client.Alpaclass.ReplaceEnrollmentCertificate(ctx, "minha-escola", "enr-123", eduzz.ReplaceAlpaclassCertificateInput{
	URL: "https://example.com/certificados/enr-123.pdf",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Alpaclass.SetStudentPendingDocuments

Marca ou remove o sinalizador de pendência documental de um aluno no Alpaclass. Não repete automaticamente em falha.

**Quando usar:** Use quando sua operação controla entrega de documentos obrigatórios do aluno na escola.

**Rota da API:** `PUT /alpaclass/v1/producer/teams/{teamId}/students/{studentId}/pending-documents`

```go
func (s *AlpaclassService) SetStudentPendingDocuments(ctx context.Context, teamID, studentID string, in SetAlpaclassPendingDocumentsInput) (AlpaclassStudent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `studentID` | `string` | Sim | Identificador único do aluno. |
| `in.PendingDocuments` | `bool` | Sim | Quando true, marca o aluno como pendente de documentos; quando false, limpa a pendência. |

**Retorno:** `(AlpaclassStudent, *Response, error)`. Devolve o cadastro atualizado do aluno com o novo estado de pendência documental e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do aluno no Alpaclass. |
| `Name` | `string` | Nome completo do aluno. |
| `Email` | `string` | E-mail usado pelo aluno para acessar a escola. |
| `Document` | `string` | CPF ou documento de identificação do aluno. |
| `Phone` | `string` | Telefone de contato do aluno. |
| `PendingDocuments` | `bool` | Indica se o aluno tem documentos obrigatórios pendentes de envio. |
| `CreatedAt` | `string` | Momento em que o aluno foi cadastrado na escola. |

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
aluno, _, err := client.Alpaclass.SetStudentPendingDocuments(ctx, "team-123", "stu-789", eduzz.SetAlpaclassPendingDocumentsInput{
	PendingDocuments: false,
})
if err != nil {
	return err
}
fmt.Println(aluno.ID, aluno.PendingDocuments)
```

### Alpaclass.StudentsIter

Percorre automaticamente todas as páginas de alunos de uma escola no Alpaclass.

**Quando usar:** Use quando precisar exportar ou sincronizar toda a base de alunos sem controlar o número da página.

**Rota da API:** Iterador local que chama Alpaclass.ListStudents página a página até o fim.

```go
func (s *AlpaclassService) StudentsIter(ctx context.Context, teamID string, opts ListAlpaclassStudentsOptions) iter.Seq2[AlpaclassStudent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `teamID` | `string` | Sim | Identificador da escola ou equipe no Alpaclass. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Sort` | `string` | Não | Critério de ordenação dos alunos retornados. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de aluno. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do aluno. |
| `opts.Document` | `string` | Não | Filtra pelo CPF ou documento do aluno. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do intervalo de cadastro (UTC). |
| `opts.EndDate` | `time.Time` | Não | Data final do intervalo de cadastro (UTC). |
| `opts.IsFrozen` | `*bool` | Não | Filtra alunos com acesso congelado (true) ou ativo (false). |

**Retorno:** `iter.Seq2[AlpaclassStudent, error]`. Devolve um iterador Go (iter.Seq2) que entrega um aluno do Alpaclass por vez.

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
for aluno, err := range client.Alpaclass.StudentsIter(ctx, "team-123", eduzz.ListAlpaclassStudentsOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(aluno.ID, aluno.Email)
}
```

