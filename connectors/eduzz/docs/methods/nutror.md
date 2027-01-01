# Nutror (Eduzz SDK para Go)

Nutror é a área de membros clássica de cursos da Eduzz; este serviço cobre cursos, módulos, aulas, alunos, matrículas, liberação de conteúdo e moderação de comentários.

### Nutror.BlockEnrollment

Bloqueia o acesso de uma matrícula específica no Nutror. Não repete automaticamente em falha.

**Quando usar:** Use para suspender o acesso de um aluno ao curso sem excluir o histórico da matrícula.

**Rota da API:** `PUT /nutror/v1/enrollments/{id}/block`

```go
func (s *NutrorService) BlockEnrollment(ctx context.Context, enrollmentID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `enrollmentID` | `string` | Sim | Identificador da matrícula do aluno. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando o bloqueio.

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
resp, err := client.Nutror.BlockEnrollment(ctx, "enr-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.CreateCommentAnswer

Publica uma resposta em um comentário de aula no Nutror. Não repete automaticamente em falha.

**Quando usar:** Use para responder dúvidas de alunos diretamente pelo seu sistema de atendimento.

**Rota da API:** `POST /nutror/v1/comments/{id}/answers`

```go
func (s *NutrorService) CreateCommentAnswer(ctx context.Context, commentID string, in CreateNutrorAnswerInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `commentID` | `string` | Sim | Identificador do comentário de aula no Nutror. |
| `in.Text` | `string` | Sim | Conteúdo da resposta exibida ao aluno. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a publicação da resposta.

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
resp, err := client.Nutror.CreateCommentAnswer(ctx, "com-123", eduzz.CreateNutrorAnswerInput{
	Text: "Obrigado pela pergunta! O material esta anexado abaixo da aula.",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.DeleteAnswer

Remove permanentemente uma resposta de comentário no Nutror. Não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use para apagar definitivamente uma resposta publicada em um comentário.

**Rota da API:** `DELETE /nutror/v1/answers/{id}`

```go
func (s *NutrorService) DeleteAnswer(ctx context.Context, answerID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `answerID` | `string` | Sim | Identificador da resposta de comentário no Nutror. |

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
resp, err := client.Nutror.DeleteAnswer(ctx, "ans-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.DeleteComment

Exclui permanentemente um comentário de aula no Nutror. Não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use na moderação para remover definitivamente um comentário inadequado ou duplicado.

**Rota da API:** `DELETE /nutror/v1/comments/{id}`

```go
func (s *NutrorService) DeleteComment(ctx context.Context, id string) (*Response, error)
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
resp, err := client.Nutror.DeleteComment(ctx, "com-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.DeleteCourse

Exclui permanentemente um curso no Nutror. Atenção: ação destrutiva que não pode ser desfeita e nunca repete automaticamente.

**Quando usar:** Use apenas quando tiver certeza absoluta de que o curso deve ser apagado em definitivo.

**Rota da API:** `DELETE /nutror/v1/courses/{courseId}`

```go
func (s *NutrorService) DeleteCourse(ctx context.Context, courseID string) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação da exclusão (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.Nutror.DeleteCourse(ctx, "crs-123")
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### Nutror.DeleteCourseModule

Exclui permanentemente um módulo de um curso no Nutror. Não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use para remover definitivamente um módulo obsoleto da estrutura do curso.

**Rota da API:** `DELETE /nutror/v1/courses/{courseId}/modules/{moduleId}`

```go
func (s *NutrorService) DeleteCourseModule(ctx context.Context, courseID, moduleID string) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |
| `moduleID` | `string` | Sim | Identificador do módulo do curso no Nutror. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.Nutror.DeleteCourseModule(ctx, "crs-123", "mod-10")
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### Nutror.DeleteEnrollment

Remove permanentemente uma matrícula no Nutror. Não pode ser desfeita e não repete automaticamente.

**Quando usar:** Use para revogar definitivamente a matrícula de um aluno em um curso.

**Rota da API:** `DELETE /nutror/v1/enrollments/{id}`

```go
func (s *NutrorService) DeleteEnrollment(ctx context.Context, enrollmentID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `enrollmentID` | `string` | Sim | Identificador da matrícula do aluno. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a exclusão da matrícula.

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
resp, err := client.Nutror.DeleteEnrollment(ctx, "enr-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.DeleteStudent

Remove permanentemente um aluno no Nutror. Atenção: ação irreversível que apaga o cadastro do aluno e nunca repete automaticamente.

**Quando usar:** Use apenas quando precisar excluir definitivamente um aluno da área de membros.

**Rota da API:** `DELETE /nutror/v1/students/{id}`

```go
func (s *NutrorService) DeleteStudent(ctx context.Context, id string) (*Response, error)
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
resp, err := client.Nutror.DeleteStudent(ctx, "stu-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.ExtendEnrollmentAccess

Estende a data de expiração do acesso de uma matrícula no Nutror. Não repete automaticamente.

**Quando usar:** Use quando precisar conceder mais prazo para o aluno continuar assistindo ao curso.

**Rota da API:** `PUT /nutror/v1/enrollments/{id}/extend-access`

```go
func (s *NutrorService) ExtendEnrollmentAccess(ctx context.Context, enrollmentID string, in ExtendEnrollmentAccessInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `enrollmentID` | `string` | Sim | Identificador da matrícula do aluno. |
| `in.ExpiredAt` | `string` | Sim | Nova data e hora limite de acesso em formato ISO 8601 UTC. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a prorrogação do acesso.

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
resp, err := client.Nutror.ExtendEnrollmentAccess(ctx, "enr-123", eduzz.ExtendEnrollmentAccessInput{
	ExpiredAt: "2027-12-31T23:59:59Z",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.GetComment

Consulta os detalhes de um comentário específico de aula no Nutror.

**Quando usar:** Use para ler o texto completo, autor e sinalizadores de moderação de um comentário.

**Rota da API:** `GET /nutror/v1/comments/{id}`

```go
func (s *NutrorService) GetComment(ctx context.Context, id string) (NutrorComment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(NutrorComment, *Response, error)`. Devolve o comentário completo (NutrorComment) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do comentário. |
| `Text` | `string` | Conteúdo textual do comentário. |
| `IsRead` | `bool` | Indica se o comentário já foi marcado como lido pela equipe. |
| `IsFavorite` | `bool` | Indica se o comentário foi marcado como favorito. |
| `CreatedAt` | `string` | Data e hora em que o comentário foi publicado. |
| `IsFixed` | `bool` | Indica se o comentário está fixado no topo da aula. |
| `Status` | `string` | Situação de moderação do comentário. |
| `Type` | `string` | Tipo do comentário (como dúvida ou observação). |
| `Author` | `string` | Nome ou identificação de quem escreveu o comentário. |
| `LessonID` | `int64` | Identificador da aula onde o comentário foi publicado. |
| `IsAnswered` | `bool` | Indica se o comentário já recebeu resposta. |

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
com, _, err := client.Nutror.GetComment(ctx, "com-123")
if err != nil {
	return err
}
fmt.Println(com.Text, com.Status)
```

### Nutror.GetCourse

Consulta os detalhes completos de um curso no Nutror, incluindo personalização, certificado e pixels.

**Quando usar:** Use quando já tem o identificador do curso e precisa conferir configurações antes de editar.

**Rota da API:** `GET /nutror/v1/courses/{courseId}`

```go
func (s *NutrorService) GetCourse(ctx context.Context, courseID string) (NutrorCourse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |

**Retorno:** `(NutrorCourse, *Response, error)`. Devolve os dados completos do curso (NutrorCourse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do curso. |
| `Title` | `string` | Título do curso exibido aos alunos. |
| `Description` | `string` | Descrição editorial do curso. |
| `Hash` | `string` | Código hash público do curso no Nutror. |
| `CreatedAt` | `string` | Data e hora de criação do curso. |
| `UpdatedAt` | `string` | Data e hora da última atualização do curso. |
| `Published` | `bool` | Indica se o curso está publicado para os alunos. |
| `ReplyEmail` | `string` | E-mail configurado para receber respostas dos alunos. |
| `DaysAvailable` | `*int` | Quantidade de dias que o curso fica disponível após a matrícula. |
| `ReleaseDate` | `string` | Data programada de liberação do curso. |
| `ProgressBar` | `bool` | Indica se a barra de progresso fica visível aos alunos. |
| `PixelFacebook` | `string` | Identificador do pixel do Facebook configurado no curso. |
| `PixelGoogleAnalytics` | `string` | Identificador do Google Analytics configurado no curso. |
| `Duration` | `*int` | Carga horária ou duração configurada do curso. |
| `CertificateProgress` | `*int` | Percentual mínimo de conclusão exigido para liberar o certificado. |
| `CertificateEnabled` | `bool` | Indica se o curso emite certificado de conclusão. |
| `SupportExternalURL` | `string` | Endereço de página externa de suporte para os alunos. |
| `AllowMultipleAccess` | `bool` | Indica se o aluno pode acessar o curso em vários dispositivos simultaneamente. |
| `SecretaryStatus` | `bool` | Indica se o botão de secretaria online está ativo no curso. |
| `SecretaryURL` | `string` | Endereço da secretaria online do curso. |
| `Customization` | `*NutrorCourseCustomization` | Imagens padrão e fundo visual do curso. |
| `MyEduzzAssociation` | `*NutrorMyEduzzAssociation` | Vínculo do curso com o produto correspondente no MyEduzz. |
| `Category` | `*NutrorCategory` | Categoria temática do curso. |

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
curso, _, err := client.Nutror.GetCourse(ctx, "crs-123")
if err != nil {
	return err
}
fmt.Println(curso.Title, curso.Published)
```

### Nutror.GetCourseModule

Consulta os detalhes de um módulo específico de um curso no Nutror.

**Quando usar:** Use para conferir título, sequência, dias de bloqueio e data de liberação do módulo.

**Rota da API:** `GET /nutror/v1/courses/{courseId}/modules/{moduleId}`

```go
func (s *NutrorService) GetCourseModule(ctx context.Context, courseID, moduleID string) (NutrorModule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |
| `moduleID` | `string` | Sim | Identificador do módulo do curso no Nutror. |

**Retorno:** `(NutrorModule, *Response, error)`. Devolve os dados completos do módulo (NutrorModule) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do módulo. |
| `CourseID` | `string` | Identificador do curso ao qual o módulo pertence. |
| `Title` | `string` | Título do módulo exibido aos alunos. |
| `DaysLocked` | `*int` | Quantidade de dias após a matrícula em que o módulo permanece bloqueado. |
| `IsDraft` | `bool` | Indica se o módulo está em rascunho. |
| `AvailableDays` | `*int` | Quantidade de dias em que o módulo permanece disponível. |
| `ReleaseDate` | `string` | Data fixa de liberação do módulo. |
| `Sequence` | `int` | Ordem de exibição do módulo no curso. |
| `IsFree` | `bool` | Indica se o módulo é gratuito. |
| `CreatedAt` | `string` | Data e hora de criação do módulo. |
| `Banner` | `string` | Endereço da imagem de capa do módulo. |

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
mod, _, err := client.Nutror.GetCourseModule(ctx, "crs-123", "mod-10")
if err != nil {
	return err
}
fmt.Println(mod.Title, mod.Sequence)
```

### Nutror.GetLesson

Consulta os detalhes de uma aula específica no Nutror.

**Quando usar:** Use para obter título, módulo pai, curso pai e data de liberação de uma aula.

**Rota da API:** `GET /nutror/v1/lessons/{lessonId}`

```go
func (s *NutrorService) GetLesson(ctx context.Context, lessonID string) (NutrorLesson, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `lessonID` | `string` | Sim | Identificador da aula no Nutror. |

**Retorno:** `(NutrorLesson, *Response, error)`. Devolve os metadados da aula (NutrorLesson) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único da aula. |
| `Title` | `string` | Título da aula exibido ao aluno. |
| `ModuleID` | `int64` | Identificador do módulo ao qual a aula pertence. |
| `ModuleTitle` | `string` | Título do módulo pai. |
| `CourseID` | `int64` | Identificador do curso ao qual a aula pertence. |
| `CourseTitle` | `string` | Título do curso pai. |
| `Sequence` | `*int` | Posição de ordenação da aula dentro do módulo. |
| `IsDraft` | `bool` | Indica se a aula ainda está em rascunho. |
| `IsFree` | `bool` | Indica se a aula tem acesso gratuito de degustação. |
| `ReleaseDate` | `string` | Data programada para liberação da aula. |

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
aula, _, err := client.Nutror.GetLesson(ctx, "les-50")
if err != nil {
	return err
}
fmt.Println(aula.Title, aula.ModuleTitle)
```

### Nutror.GetStudent

Consulta o perfil de um aluno específico no Nutror pelo identificador.

**Quando usar:** Use quando já possui o ID do aluno e quer conferir nome, e-mail e foto.

**Rota da API:** `GET /nutror/v1/students/{id}`

```go
func (s *NutrorService) GetStudent(ctx context.Context, id string) (NutrorStudent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(NutrorStudent, *Response, error)`. Devolve o cadastro do aluno (NutrorStudent) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do aluno no Nutror. |
| `Name` | `string` | Nome completo do aluno. |
| `Email` | `string` | E-mail usado pelo aluno para entrar no Nutror. |
| `Avatar` | `string` | Endereço da foto de perfil do aluno. |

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
aluno, _, err := client.Nutror.GetStudent(ctx, "stu-123")
if err != nil {
	return err
}
fmt.Println(aluno.Name, aluno.Email)
```

### Nutror.ListCommentAnswers

Lista uma página de respostas publicadas em um comentário de aula no Nutror.

**Quando usar:** Use para exibir o histórico de respostas dadas a uma dúvida de aluno.

**Rota da API:** `GET /nutror/v1/comments/{id}/answers`

```go
func (s *NutrorService) ListCommentAnswers(ctx context.Context, commentID string, opts PageOptions) (Page[NutrorAnswer], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `commentID` | `string` | Sim | Identificador do comentário de aula no Nutror. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[NutrorAnswer], *Response, error)`. Devolve uma página de respostas do comentário (Page[NutrorAnswer]) e os metadados HTTP.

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
page, _, err := client.Nutror.ListCommentAnswers(ctx, "com-123", eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Nutror.ListComments

Lista uma página de comentários feitos nas aulas do Nutror com filtros por curso, aula, status e leitura.

**Quando usar:** Use para montar a fila de suporte e moderação de dúvidas dos alunos.

**Rota da API:** `GET /nutror/v1/comments`

```go
func (s *NutrorService) ListComments(ctx context.Context, opts ListNutrorCommentsOptions) (Page[NutrorComment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.CourseID` | `int64` | Não | Filtra comentários de um curso específico. |
| `opts.LessonID` | `int64` | Não | Filtra comentários de uma aula específica. |
| `opts.Status` | `string` | Não | Filtra pelo status de moderação do comentário. |
| `opts.Favorite` | `*bool` | Não | Filtra comentários marcados como favoritos. |
| `opts.Answered` | `*bool` | Não | Filtra comentários já respondidos ou sem resposta. |
| `opts.Read` | `*bool` | Não | Filtra comentários lidos ou não lidos. |
| `opts.Fixed` | `*bool` | Não | Filtra comentários fixados no topo da aula. |
| `opts.Email` | `string` | Não | Filtra comentários feitos por um aluno específico. |

**Retorno:** `(Page[NutrorComment], *Response, error)`. Devolve uma página de comentários (Page[NutrorComment]) e os metadados HTTP.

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
page, _, err := client.Nutror.ListComments(ctx, eduzz.ListNutrorCommentsOptions{CourseID: 123})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Nutror.ListCourseModules

Lista todos os módulos cadastrados em um curso do Nutror.

**Quando usar:** Use para visualizar a grade de módulos, ordem de exibição e regras de liberação.

**Rota da API:** `GET /nutror/v1/courses/{courseId}/modules`

```go
func (s *NutrorService) ListCourseModules(ctx context.Context, courseID string) ([]NutrorModule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |

**Retorno:** `([]NutrorModule, *Response, error)`. Devolve a lista de módulos do curso (slice de NutrorModule) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do módulo. |
| `CourseID` | `string` | Identificador do curso ao qual o módulo pertence. |
| `Title` | `string` | Título do módulo exibido aos alunos. |
| `DaysLocked` | `*int` | Quantidade de dias após a matrícula em que o módulo permanece bloqueado. |
| `IsDraft` | `bool` | Indica se o módulo está em rascunho. |
| `AvailableDays` | `*int` | Quantidade de dias em que o módulo permanece disponível. |
| `ReleaseDate` | `string` | Data fixa de liberação do módulo. |
| `Sequence` | `int` | Ordem de exibição do módulo no curso. |
| `IsFree` | `bool` | Indica se o módulo é gratuito. |
| `CreatedAt` | `string` | Data e hora de criação do módulo. |
| `Banner` | `string` | Endereço da imagem de capa do módulo. |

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
mods, _, err := client.Nutror.ListCourseModules(ctx, "crs-123")
if err != nil {
	return err
}
fmt.Println(len(mods))
```

### Nutror.ListCourses

Lista os cursos cadastrados na área de membros Nutror da conta.

**Quando usar:** Use para descobrir os identificadores e títulos dos cursos antes de gerenciar módulos ou alunos.

**Rota da API:** `GET /nutror/v1/courses`

```go
func (s *NutrorService) ListCourses(ctx context.Context) ([]NutrorCourse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |

**Retorno:** `([]NutrorCourse, *Response, error)`. Devolve a lista de cursos do Nutror (slice de NutrorCourse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único do curso. |
| `Title` | `string` | Título do curso exibido aos alunos. |
| `Description` | `string` | Descrição editorial do curso. |
| `Hash` | `string` | Código hash público do curso no Nutror. |
| `CreatedAt` | `string` | Data e hora de criação do curso. |
| `UpdatedAt` | `string` | Data e hora da última atualização do curso. |
| `Published` | `bool` | Indica se o curso está publicado para os alunos. |
| `ReplyEmail` | `string` | E-mail configurado para receber respostas dos alunos. |
| `DaysAvailable` | `*int` | Quantidade de dias que o curso fica disponível após a matrícula. |
| `ReleaseDate` | `string` | Data programada de liberação do curso. |
| `ProgressBar` | `bool` | Indica se a barra de progresso fica visível aos alunos. |
| `PixelFacebook` | `string` | Identificador do pixel do Facebook configurado no curso. |
| `PixelGoogleAnalytics` | `string` | Identificador do Google Analytics configurado no curso. |
| `Duration` | `*int` | Carga horária ou duração configurada do curso. |
| `CertificateProgress` | `*int` | Percentual mínimo de conclusão exigido para liberar o certificado. |
| `CertificateEnabled` | `bool` | Indica se o curso emite certificado de conclusão. |
| `SupportExternalURL` | `string` | Endereço de página externa de suporte para os alunos. |
| `AllowMultipleAccess` | `bool` | Indica se o aluno pode acessar o curso em vários dispositivos simultaneamente. |
| `SecretaryStatus` | `bool` | Indica se o botão de secretaria online está ativo no curso. |
| `SecretaryURL` | `string` | Endereço da secretaria online do curso. |
| `Customization` | `*NutrorCourseCustomization` | Imagens padrão e fundo visual do curso. |
| `MyEduzzAssociation` | `*NutrorMyEduzzAssociation` | Vínculo do curso com o produto correspondente no MyEduzz. |
| `Category` | `*NutrorCategory` | Categoria temática do curso. |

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
cursos, _, err := client.Nutror.ListCourses(ctx)
if err != nil {
	return err
}
fmt.Println(len(cursos))
```

### Nutror.ListStudentEnrollments

Lista uma página de matrículas de um aluno no Nutror.

**Quando usar:** Use para consultar os cursos ativos do aluno e obter o identificador da matrícula.

**Rota da API:** `GET /nutror/v1/students/{id}/enrollments`

```go
func (s *NutrorService) ListStudentEnrollments(ctx context.Context, studentID string, opts PageOptions) (Page[NutrorEnrollment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `studentID` | `string` | Sim | Identificador único do aluno. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[NutrorEnrollment], *Response, error)`. Devolve uma página de matrículas do aluno (Page[NutrorEnrollment]) e os metadados HTTP.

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
page, _, err := client.Nutror.ListStudentEnrollments(ctx, "stu-123", eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Nutror.ListStudents

Lista uma página de alunos cadastrados no Nutror com filtros opcionais por e-mail ou ID.

**Quando usar:** Use para localizar alunos na área de membros antes de consultar matrículas.

**Rota da API:** `GET /nutror/v1/students`

```go
func (s *NutrorService) ListStudents(ctx context.Context, opts ListNutrorStudentsOptions) (Page[NutrorStudent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de aluno. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do aluno. |

**Retorno:** `(Page[NutrorStudent], *Response, error)`. Devolve uma página de alunos do Nutror (Page[NutrorStudent]) e os metadados HTTP.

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
page, _, err := client.Nutror.ListStudents(ctx, eduzz.ListNutrorStudentsOptions{Email: "maria@example.com"})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### Nutror.PatchComment

Altera sinalizadores de moderação de um comentário no Nutror (fixado, aprovado, lido ou favorito). Não repete automaticamente.

**Quando usar:** Use para aprovar, fixar ou marcar como lido um comentário na fila de suporte.

**Rota da API:** `PATCH /nutror/v1/comments/{id}`

```go
func (s *NutrorService) PatchComment(ctx context.Context, id string, in PatchNutrorCommentInput) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.IsFixed` | `*bool` | Não | Quando informado, fixa (true) ou desfixa (false) o comentário no topo. |
| `in.IsApproved` | `*bool` | Não | Quando informado, aprova (true) ou reprova (false) a exibição do comentário. |
| `in.IsRead` | `*bool` | Não | Quando informado, marca o comentário como lido (true) ou não lido (false). |
| `in.IsFavorite` | `*bool` | Não | Quando informado, marca (true) ou desmarca (false) como favorito. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a atualização.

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
aprovado := true
resp, err := client.Nutror.PatchComment(ctx, "com-123", eduzz.PatchNutrorCommentInput{
	IsApproved: &aprovado,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.ReleaseEnrollmentModules

Libera imediatamente todos os módulos bloqueados por prazo para uma matrícula no Nutror. Não repete automaticamente.

**Quando usar:** Use quando quiser antecipar a liberação completa do curso para um aluno específico.

**Rota da API:** `PUT /nutror/v1/enrollments/{id}/release-modules`

```go
func (s *NutrorService) ReleaseEnrollmentModules(ctx context.Context, enrollmentID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `enrollmentID` | `string` | Sim | Identificador da matrícula do aluno. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a liberação dos módulos.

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
resp, err := client.Nutror.ReleaseEnrollmentModules(ctx, "enr-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Nutror.StudentsIter

Percorre automaticamente todas as páginas de alunos cadastrados no Nutror.

**Quando usar:** Use para sincronizar toda a base de alunos do Nutror sem controlar páginas.

**Rota da API:** Iterador local que chama Nutror.ListStudents página a página até o fim.

```go
func (s *NutrorService) StudentsIter(ctx context.Context, opts ListNutrorStudentsOptions) iter.Seq2[NutrorStudent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de aluno. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do aluno. |

**Retorno:** `iter.Seq2[NutrorStudent, error]`. Devolve um iterador Go (iter.Seq2) que entrega um aluno do Nutror por vez.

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
for aluno, err := range client.Nutror.StudentsIter(ctx, eduzz.ListNutrorStudentsOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(aluno.ID, aluno.Email)
}
```

### Nutror.UpdateCourse

Atualiza informações básicas (título, descrição, autor e publicação) de um curso no Nutror. Não repete automaticamente.

**Quando usar:** Use para editar nome, descrição ou estado de publicação de um curso existente.

**Rota da API:** `PUT /nutror/v1/courses/{courseId}`

```go
func (s *NutrorService) UpdateCourse(ctx context.Context, courseID string, in UpdateNutrorCourseInput) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |
| `in.Title` | `string` | Sim | Novo título do curso. |
| `in.Description` | `string` | Sim | Nova descrição do curso. |
| `in.AuthorID` | `int64` | Sim | Identificador numérico do autor responsável pelo curso. |
| `in.Published` | `bool` | Sim | Define se o curso fica publicado (true) ou oculto (false). |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.Nutror.UpdateCourse(ctx, "crs-123", eduzz.UpdateNutrorCourseInput{
	Title:       "Curso Go Completo",
	Description: "Do zero a producao.",
	AuthorID:    100,
	Published:   true,
})
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### Nutror.UpdateCourseAdvanced

Atualiza configurações avançadas de um curso no Nutror, como prazo de acesso, certificado, pixels e suporte. Não repete automaticamente.

**Quando usar:** Use para configurar regras de certificado, barra de progresso, pixels ou acesso simultâneo.

**Rota da API:** `PUT /nutror/v1/courses/{courseId}/advanced`

```go
func (s *NutrorService) UpdateCourseAdvanced(ctx context.Context, courseID string, in UpdateNutrorCourseAdvancedInput) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |
| `in.DaysAvailable` | `int` | Sim | Quantidade de dias de acesso ao curso após a matrícula. |
| `in.ReleaseDate` | `string` | Sim | Data de liberação do curso. |
| `in.ProgressBar` | `bool` | Sim | Liga ou desliga a barra de progresso para os alunos. |
| `in.PixelFacebook` | `string` | Sim | ID do pixel do Facebook. |
| `in.PixelGoogleAnalytics` | `string` | Sim | ID do Google Analytics. |
| `in.Duration` | `int` | Sim | Carga horária exibida no certificado e no curso. |
| `in.CertificateProgress` | `int` | Sim | Percentual mínimo de aulas concluídas para liberar certificado. |
| `in.CertificateEnabled` | `bool` | Sim | Habilita ou desabilita emissão de certificado. |
| `in.SupportExternalURL` | `string` | Sim | Link externo de suporte exibido aos alunos. |
| `in.AllowMultipleAccess` | `bool` | Sim | Permite ou bloqueia acessos simultâneos na mesma conta. |
| `in.SecretaryStatus` | `bool` | Sim | Ativa ou desativa a secretaria online do curso. |
| `in.SecretaryURL` | `string` | Sim | Endereço da secretaria online. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.Nutror.UpdateCourseAdvanced(ctx, "crs-123", eduzz.UpdateNutrorCourseAdvancedInput{
	DaysAvailable:       365,
	ProgressBar:         true,
	CertificateEnabled:  true,
	CertificateProgress: 80,
})
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### Nutror.UpdateCourseCustomization

Atualiza imagens padrão de aulas, módulos e fundo visual de um curso no Nutror. Não repete automaticamente.

**Quando usar:** Use para personalizar a identidade visual do curso na área de membros.

**Rota da API:** `PUT /nutror/v1/courses/{courseId}/customization`

```go
func (s *NutrorService) UpdateCourseCustomization(ctx context.Context, courseID string, in UpdateNutrorCourseCustomizationInput) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |
| `in.LessonsDefaultImage` | `string` | Sim | Imagem padrão aplicada às aulas do curso. |
| `in.ModulesDefaultImage` | `string` | Sim | Imagem padrão aplicada aos módulos do curso. |
| `in.Background` | `string` | Sim | Imagem de fundo da página do curso. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.Nutror.UpdateCourseCustomization(ctx, "crs-123", eduzz.UpdateNutrorCourseCustomizationInput{
	Background:          "https://example.com/bg.jpg",
	LessonsDefaultImage: "https://example.com/aula.jpg",
})
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### Nutror.UpdateCourseModule

Atualiza título, sequência, liberação e visibilidade de um módulo de curso no Nutror. Não repete automaticamente.

**Quando usar:** Use para reorganizar módulos ou ajustar datas de liberação progressiva.

**Rota da API:** `PUT /nutror/v1/courses/{courseId}/modules/{moduleId}`

```go
func (s *NutrorService) UpdateCourseModule(ctx context.Context, courseID, moduleID string, in UpdateNutrorModuleInput) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `courseID` | `string` | Sim | Identificador do curso no Nutror. |
| `moduleID` | `string` | Sim | Identificador do módulo do curso no Nutror. |
| `in.Title` | `string` | Sim | Novo título do módulo. |
| `in.DaysLocked` | `int` | Sim | Dias de espera após a matrícula antes de liberar o módulo. |
| `in.IsDraft` | `bool` | Sim | Define se o módulo permanece em rascunho. |
| `in.AvailableDays` | `int` | Sim | Dias em que o módulo fica disponível. |
| `in.ReleaseDate` | `string` | Sim | Data fixa de liberação do módulo. |
| `in.Sequence` | `int` | Sim | Nova posição de ordenação do módulo. |
| `in.IsFree` | `bool` | Sim | Define se o módulo tem acesso gratuito. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.Nutror.UpdateCourseModule(ctx, "crs-123", "mod-10", eduzz.UpdateNutrorModuleInput{
	Title:    "Modulo 1 - Fundamentos",
	Sequence: 1,
})
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

