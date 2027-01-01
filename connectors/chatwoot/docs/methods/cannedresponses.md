# CannedResponses (Chatwoot SDK para Go)

Gerencia respostas prontas (atalhos de texto) usadas pelos agentes nas conversas.

### CannedResponses.Create

Cria um atalho de resposta pronta para a equipe reaproveitar mensagens frequentes no atendimento. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao importar um catálogo de macros padrão para que novos times respondam dúvidas recorrentes com o mesmo texto.

**Rota da API:** `POST /api/v1/accounts/{account_id}/canned_responses`

```go
func (s *CannedResponsesService) Create(ctx context.Context, accountID int64, in CannedResponseCreate) (CannedResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.ShortCode` | `string` | Sim | Palavra-chave curta digitada pelo agente para acionar a resposta pronta. |
| `in.Content` | `string` | Sim | Texto completo inserido na conversa quando o agente usa o atalho. |
| `in.Visibility` | `*string` | Não | Define quem pode usar a resposta pronta (por exemplo, shared para toda a equipe ou personal para uso individual). |
| `in.Files` | `[]string` | Não | Lista opcional com até 15 identificadores assinados (signed_id) de arquivos já enviados para anexar à resposta pronta. |

**Retorno:** `(CannedResponse, *Response, error)`. Devolve a resposta pronta criada em CannedResponse, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a resposta pronta. |
| `AccountID` | `int64` | Identificador da conta dona da resposta pronta. |
| `ShortCode` | `string` | Palavra-chave curta que o agente digita para puxar a resposta pronta. |
| `Content` | `string` | Texto completo inserido na conversa quando o agente aciona o atalho. |
| `Visibility` | `string` | Define quem pode usar a resposta pronta (por exemplo, "shared" para toda a equipe ou "personal" para uso individual). |
| `Files` | `[]CannedResponseFile` | Lista de metadados dos arquivos anexados à resposta pronta. |
| `CreatedAt` | `Timestamp` | Data e hora em que a resposta pronta foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na resposta pronta. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
canned, _, err := client.CannedResponses.Create(ctx, 1, chatwoot.CannedResponseCreate{
	ShortCode: "boasvindas",
	Content:   "Olá! Como posso ajudar você hoje?",
})
if err != nil {
	return err
}
_ = canned
```

### CannedResponses.Delete

Exclui permanentemente uma resposta pronta da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Para limpar atalhos desatualizados que passaram a conter políticas ou links inválidos.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/canned_responses/{id}`

```go
func (s *CannedResponsesService) Delete(ctx context.Context, accountID, cannedResponseID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `cannedResponseID` | `int64` | Sim | Identificador numérico positivo da resposta pronta que será removida. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e um erro se a exclusão falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.CannedResponses.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### CannedResponses.List

Lista todas as respostas prontas cadastradas na conta.

**Quando usar:** Para fazer backup dos atalhos da equipe ou sincronizar o catálogo de respostas prontas com um repositório interno.

**Rota da API:** `GET /api/v1/accounts/{account_id}/canned_responses`

```go
func (s *CannedResponsesService) List(ctx context.Context, accountID int64) ([]CannedResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]CannedResponse, *Response, error)`. Devolve a lista em []CannedResponse, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a resposta pronta. |
| `AccountID` | `int64` | Identificador da conta dona da resposta pronta. |
| `ShortCode` | `string` | Palavra-chave curta que o agente digita para puxar a resposta pronta. |
| `Content` | `string` | Texto completo inserido na conversa quando o agente aciona o atalho. |
| `Visibility` | `string` | Define quem pode usar a resposta pronta (por exemplo, "shared" para toda a equipe ou "personal" para uso individual). |
| `Files` | `[]CannedResponseFile` | Lista de metadados dos arquivos anexados à resposta pronta. |
| `CreatedAt` | `Timestamp` | Data e hora em que a resposta pronta foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na resposta pronta. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
items, _, err := client.CannedResponses.List(ctx, 1)
if err != nil {
	return err
}
_ = items
```

### CannedResponses.Update

Atualiza o atalho, o texto, a visibilidade ou os anexos de uma resposta pronta existente. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao revisar o texto ou o código curto de uma macro existente quando muda o tom de voz ou uma instrução operacional.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/canned_responses/{id}`

```go
func (s *CannedResponsesService) Update(ctx context.Context, accountID, cannedResponseID int64, in CannedResponseUpdate) (CannedResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `cannedResponseID` | `int64` | Sim | Identificador numérico positivo da resposta pronta que será alterada. |
| `in.ShortCode` | `*string` | Não | Nova palavra-chave curta usada para acionar a resposta pronta. |
| `in.Content` | `*string` | Não | Novo texto completo inserido quando o agente aciona o atalho. |
| `in.Visibility` | `*string` | Não | Nova configuração de visibilidade da resposta pronta (por exemplo, shared ou personal). |
| `in.Files` | `[]string` | Não | Nova lista de identificadores assinados (signed_id) de arquivos que substitui os anexos atuais. |

**Retorno:** `(CannedResponse, *Response, error)`. Devolve a resposta pronta atualizada em CannedResponse, os metadados da resposta HTTP e um erro se a alteração falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a resposta pronta. |
| `AccountID` | `int64` | Identificador da conta dona da resposta pronta. |
| `ShortCode` | `string` | Palavra-chave curta que o agente digita para puxar a resposta pronta. |
| `Content` | `string` | Texto completo inserido na conversa quando o agente aciona o atalho. |
| `Visibility` | `string` | Define quem pode usar a resposta pronta (por exemplo, "shared" para toda a equipe ou "personal" para uso individual). |
| `Files` | `[]CannedResponseFile` | Lista de metadados dos arquivos anexados à resposta pronta. |
| `CreatedAt` | `Timestamp` | Data e hora em que a resposta pronta foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na resposta pronta. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
content := "Olá! Nosso suporte funciona de segunda a sexta, das 9h às 18h."
canned, _, err := client.CannedResponses.Update(ctx, 1, 42, chatwoot.CannedResponseUpdate{
	Content: &content,
})
if err != nil {
	return err
}
_ = canned
```

