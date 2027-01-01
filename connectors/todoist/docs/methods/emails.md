# Emails (Todoist SDK para Go)

Gerencia endereços de encaminhamento de e-mail para criação de tarefas e comentários em projetos.

### Emails.Disable

Desativa o endereço de encaminhamento de e-mails de um projeto ou tarefa.

**Quando usar:** Use ao encerrar o recebimento de tarefas ou comentários por e-mail em um projeto específico, evitando novas entradas automáticas por aquele endereço. A remoção do encaminhamento é imediata e não faz novas tentativas sozinha.

**Rota da API:** `DELETE /api/v1/emails`

```go
func (s *EmailsService) Disable(ctx context.Context, objType EmailObjectType, objID string) (StatusOKResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `objType` | `EmailObjectType` | Sim | Tipo do destino vinculado ao endereço de e-mail, como projeto, comentários de projeto ou tarefa. |
| `objID` | `string` | Sim | Identificador do projeto ou da tarefa cujo encaminhamento será desativado. |

**Retorno:** `(StatusOKResponse, *Response, error)`. Confirmação de encerramento retornada pelo serviço, os metadados da resposta HTTP e um erro se a operação não for concluída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Texto de confirmação devolvido pela API, normalmente ok. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
status, _, err := client.Emails.Disable(ctx, todoist.EmailObjectTypeProject, "6X8m2nPq5rS9tV1w")
if err != nil {
	return err
}
fmt.Println(status.Status)
```

### Emails.GetOrCreate

Consulta ou cria o endereço de e-mail exclusivo para encaminhar mensagens a um projeto ou tarefa.

**Quando usar:** Útil em integrações de atendimento ou triagem que transformam mensagens recebidas por e-mail em novas tarefas ou comentários diretamente no destino escolhido. Por poder gerar um novo endereço, o pedido não é reenviado automaticamente.

**Rota da API:** `PUT /api/v1/emails`

```go
func (s *EmailsService) GetOrCreate(ctx context.Context, params EmailRequest) (EmailResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ObjType` | `EmailObjectType` | Sim | Categoria obrigatória do destino, aceitando project, project_comments ou task. |
| `params.ObjID` | `string` | Sim | Identificador obrigatório do projeto ou da tarefa que receberá os e-mails. |

**Retorno:** `(EmailResponse, *Response, error)`. O endereço de encaminhamento gerado ou recuperado, os metadados da resposta HTTP e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Email` | `string` | Endereço de e-mail exclusivo configurado para receber encaminhamentos no recurso escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Emails.GetOrCreate(ctx, todoist.EmailRequest{
	ObjType: todoist.EmailObjectTypeTask,
	ObjID:   "6X9p4qRs7tU2vW5y",
})
if err != nil {
	return err
}
fmt.Println(res.Email)
```

