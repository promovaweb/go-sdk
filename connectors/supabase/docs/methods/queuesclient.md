# QueuesClient (Supabase SDK para Go)

Cliente de projeto para enfileirar, ler, consumir (pop), arquivar e apagar mensagens em filas Supabase Queues (pgmq_public).

### QueuesClient.Archive

Move uma mensagem processada da fila ativa para a tabela de arquivo permanente via POST /rest/v1/rpc/archive.

**Quando usar:** Chame ao finalizar o processamento de uma mensagem lida por Read/ReadQueueMessages quando quiser manter histórico para auditoria.

**Rota da API:** `POST /rest/v1/rpc/archive`

```go
func (q *QueuesClient) Archive(ctx context.Context, queueName string, messageID int64) (bool, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `messageID` | `int64` | Sim | ID numérico (MsgID) da mensagem a arquivar. |

**Retorno:** `(bool, *Response, error)`. Booleano indicando se a mensagem existia e foi arquivada, *Response e erro.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
ok, _, err := q.Archive(ctx, "emails", 1001)
if err != nil {
	return err
}
fmt.Println(ok)
```

### QueuesClient.Delete

Exclui definitivamente uma mensagem da fila via POST /rest/v1/rpc/delete sem guardá-la em arquivo.

**Quando usar:** Chame após processar a mensagem com sucesso quando não precisar reter histórico no banco.

**Rota da API:** `POST /rest/v1/rpc/delete`

```go
func (q *QueuesClient) Delete(ctx context.Context, queueName string, messageID int64) (bool, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `messageID` | `int64` | Sim | ID numérico (MsgID) da mensagem a remover. |

**Retorno:** `(bool, *Response, error)`. Booleano confirmando se a mensagem foi excluída, *Response e erro.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
ok, _, err := q.Delete(ctx, "emails", 1001)
if err != nil {
	return err
}
fmt.Println(ok)
```

### QueuesClient.Pop

Lê e remove imediatamente a próxima mensagem em JSON bruto da fila via POST /rest/v1/rpc/pop (semântica at-most-once).

**Quando usar:** Use quando quiser consumir sem tipagem estática e puder tolerar perda em caso de falha do worker.

**Rota da API:** `POST /rest/v1/rpc/pop`

```go
func (q *QueuesClient) Pop(ctx context.Context, queueName string) (*QueueMessage[json.RawMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |

**Retorno:** `(*QueueMessage[json.RawMessage], *Response, error)`. Ponteiro para QueueMessage[json.RawMessage] (ou nil se a fila estiver vazia).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MsgID` | `int64` | Identificador numérico único e crescente da mensagem na fila. |
| `ReadCt` | `int64` | Quantidade de vezes que esta mensagem já foi lida por consumidores. |
| `EnqueuedAt` | `time.Time` | Data e hora em que a mensagem entrou na fila. |
| `VT` | `time.Time` | Instante até o qual a mensagem permanece oculta de outros consumidores (visibility timeout). |
| `Message` | `T` | Payload JSON tipado armazenado na fila. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
msg, _, err := q.Pop(ctx, "emails")
if err != nil {
	return err
}
fmt.Println(msg != nil)
```

### QueuesClient.Read

Lê até qty mensagens em JSON bruto via POST /rest/v1/rpc/read ocultando-as por vtSeconds segundos.

**Quando usar:** Use para consumir lotes de mensagens com garantia at-least-once antes de arquivar ou deletar cada item.

**Rota da API:** `POST /rest/v1/rpc/read`

```go
func (q *QueuesClient) Read(ctx context.Context, queueName string, vtSeconds int, qty int) ([]QueueMessage[json.RawMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `vtSeconds` | `int` | Sim | Tempo de invisibilidade (visibility timeout) em segundos. |
| `qty` | `int` | Sim | Número máximo de mensagens a buscar. |

**Retorno:** `([]QueueMessage[json.RawMessage], *Response, error)`. Slice de QueueMessage[json.RawMessage] lidas da fila.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MsgID` | `int64` | Identificador numérico único e crescente da mensagem na fila. |
| `ReadCt` | `int64` | Quantidade de vezes que esta mensagem já foi lida por consumidores. |
| `EnqueuedAt` | `time.Time` | Data e hora em que a mensagem entrou na fila. |
| `VT` | `time.Time` | Instante até o qual a mensagem permanece oculta de outros consumidores (visibility timeout). |
| `Message` | `T` | Payload JSON tipado armazenado na fila. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
msgs, _, err := q.Read(ctx, "emails", 30, 10)
if err != nil {
	return err
}
fmt.Println(len(msgs))
```

### QueuesClient.Send

Enfileira uma única mensagem JSON na fila via POST /rest/v1/rpc/send sem repetição automática.

**Quando usar:** Publique um evento assíncrono com atraso opcional de visibilidade (sleepSeconds).

**Rota da API:** `POST /rest/v1/rpc/send`

```go
func (q *QueuesClient) Send(ctx context.Context, queueName string, message any, sleepSeconds int) (int64, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `message` | `any` | Sim | Valor Go serializado como JSON. |
| `sleepSeconds` | `int` | Sim | Atraso em segundos antes de a mensagem ficar visível. |

**Retorno:** `(int64, *Response, error)`. ID numérico (int64) da mensagem criada na fila.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
id, _, err := q.Send(ctx, "emails", map[string]string{"to": "ana@example.com"}, 0)
if err != nil {
	return err
}
fmt.Println(id)
```

### QueuesClient.SendBatch

Enfileira várias mensagens JSON em uma única chamada via POST /rest/v1/rpc/send_batch sem retry automático.

**Quando usar:** Reduza chamadas HTTP ao publicar múltiplos trabalhos de uma só vez.

**Rota da API:** `POST /rest/v1/rpc/send_batch`

```go
func (q *QueuesClient) SendBatch(ctx context.Context, queueName string, messages []any, sleepSeconds int) ([]int64, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `messages` | `[]any` | Sim | Lista de payloads serializados em JSON. |
| `sleepSeconds` | `int` | Sim | Atraso em segundos antes de liberar leitura. |

**Retorno:** `([]int64, *Response, error)`. Slice de IDs numéricos atribuídos às mensagens.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
ids, _, err := q.SendBatch(ctx, "emails", []any{map[string]string{"id": "1"}, map[string]string{"id": "2"}}, 0)
if err != nil {
	return err
}
fmt.Println(len(ids))
```

