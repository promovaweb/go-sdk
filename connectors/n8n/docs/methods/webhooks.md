# Webhooks (n8n SDK para Go)

Disparo de webhooks do n8n em produção, teste e nós Wait fora do /api/v1, sem enviar X-N8N-API-KEY, com suporte a JSON, formulário, multipart e streaming.

### Webhooks.Call

Dispara um webhook de produção em <webhookBaseURL>/<webhookPath>/<path> sem enviar X-N8N-API-KEY. Atenção: executa o workflow em produção e nunca repete sozinha.

**Quando usar:** Use para acionar um workflow publicado no n8n a partir do seu backend Go.

**Rota da API:** Dispara o endpoint dinâmico de webhook fora do /api/v1 (<webhookBaseURL>/<webhookPath>/<path>).

```go
func (s *WebhooksService) Call(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `path` | `string` | Sim | Caminho configurado no nó Webhook do workflow (sem barra inicial). |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookResponse, error)`. Devolve WebhookResponse com status HTTP, cabeçalhos e corpo em bytes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `[]byte` | Bytes brutos da resposta (JSON, texto ou binário). |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Webhooks.Call(ctx, "novo-pedido", n8n.WebhookRequest{
	JSON: map[string]any{"pedido": "PED-001"},
	Auth: n8n.WebhookAuthHeader("X-Webhook-Token", n8n.NewSecret("segredo_exemplo_001")),
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode, len(resp.Body))
```

### Webhooks.CallProduction

Alias explícito de Webhooks.Call para disparar um webhook de produção sem enviar X-N8N-API-KEY e sem retry automático.

**Quando usar:** Use quando quiser deixar explícito no código que o disparo aponta para produção e não para teste.

**Rota da API:** Dispara o endpoint dinâmico de webhook de produção fora do /api/v1 (<webhookBaseURL>/<webhookPath>/<path>).

```go
func (s *WebhooksService) CallProduction(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `path` | `string` | Sim | Caminho configurado no nó Webhook do workflow. |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookResponse, error)`. Devolve WebhookResponse com status HTTP, cabeçalhos e corpo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `[]byte` | Bytes brutos da resposta (JSON, texto ou binário). |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Webhooks.CallProduction(ctx, "novo-pedido", n8n.WebhookRequest{
	JSON: map[string]any{"pedido": "PED-002"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.CallRaw

Dispara um webhook de produção e devolve o WebhookStream aberto para respostas binárias grandes ou streaming SSE/chunked. Quem chama deve fechar Body.

**Quando usar:** Use quando o nó Webhook responde com arquivos grandes (PDF, vídeo) ou fluxo SSE contínuo.

**Rota da API:** Dispara o endpoint dinâmico de webhook de produção fora do /api/v1 retornando stream ao vivo.

```go
func (s *WebhooksService) CallRaw(ctx context.Context, path string, in WebhookRequest) (*WebhookStream, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `path` | `string` | Sim | Caminho configurado no nó Webhook do workflow. |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookStream, error)`. Devolve WebhookStream aberto com status, cabeçalhos e io.ReadCloser em Body.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `io.ReadCloser` | Stream io.ReadCloser dos bytes da resposta com proteção de IdleTimeout. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
stream, err := client.Webhooks.CallRaw(ctx, "gerar-relatorio", n8n.WebhookRequest{
	JSON: map[string]any{"mes": "2027-01"},
})
if err != nil {
	return err
}
defer stream.Body.Close()
fmt.Println(stream.StatusCode, stream.ContentType)
```

### Webhooks.CallTest

Dispara um webhook de teste em <webhookBaseURL>/<webhookTestPath>/<path>. Se o editor não estiver escutando (janela de cerca de 120s), retorna ErrWebhookNotRegistered.

**Quando usar:** Use durante o desenvolvimento de workflows enquanto o editor do n8n está em Listen for test event.

**Rota da API:** Dispara o endpoint dinâmico de webhook de teste fora do /api/v1 (<webhookBaseURL>/<webhookTestPath>/<path>).

```go
func (s *WebhooksService) CallTest(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `path` | `string` | Sim | Caminho configurado no nó Webhook em teste. |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookResponse, error)`. Devolve WebhookResponse com status HTTP e corpo da execução de teste.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `[]byte` | Bytes brutos da resposta (JSON, texto ou binário). |

**Erros para tratar:**

- `ErrWebhookNotRegistered`: O editor do n8n não está escutando o evento de teste. Clique em Listen for test event no editor e dispare novamente.
- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Webhooks.CallTest(ctx, "novo-pedido", n8n.WebhookRequest{
	JSON: map[string]any{"teste": true},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.CallTestRaw

Dispara um webhook de teste e devolve o WebhookStream aberto para respostas binárias ou streaming. Quem chama deve fechar Body.

**Quando usar:** Use ao testar workflows que retornam streaming ou arquivos grandes diretamente no editor.

**Rota da API:** Dispara o endpoint dinâmico de webhook de teste fora do /api/v1 retornando stream ao vivo.

```go
func (s *WebhooksService) CallTestRaw(ctx context.Context, path string, in WebhookRequest) (*WebhookStream, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `path` | `string` | Sim | Caminho configurado no nó Webhook em teste. |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookStream, error)`. Devolve WebhookStream aberto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `io.ReadCloser` | Stream io.ReadCloser dos bytes da resposta com proteção de IdleTimeout. |

**Erros para tratar:**

- `ErrWebhookNotRegistered`: O editor do n8n não está escutando o evento de teste. Ative Listen for test event e tente novamente.
- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
stream, err := client.Webhooks.CallTestRaw(ctx, "gerar-relatorio", n8n.WebhookRequest{
	JSON: map[string]any{"teste": true},
})
if err != nil {
	return err
}
defer stream.Body.Close()
fmt.Println(stream.StatusCode)
```

### Webhooks.CallWaiting

Retoma uma execução pausada em um nó Wait chamando <webhookBaseURL>/<webhookWaitingPath>/<executionID>, sem X-N8N-API-KEY e sem retry automático.

**Quando usar:** Use em fluxos de aprovação humana ou callbacks externos que retomam um workflow pausado no nó Wait.

**Rota da API:** Dispara o endpoint dinâmico de retomada de nó Wait fora do /api/v1 (<webhookBaseURL>/<webhookWaitingPath>/<executionID>).

```go
func (s *WebhooksService) CallWaiting(ctx context.Context, executionID string, in WebhookRequest) (*WebhookResponse, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução pausada aguardando retomada. |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookResponse, error)`. Devolve WebhookResponse com a resposta da retomada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `[]byte` | Bytes brutos da resposta (JSON, texto ou binário). |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Webhooks.CallWaiting(ctx, "exec_exemplo_001", n8n.WebhookRequest{
	JSON: map[string]any{"aprovado": true},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.CallWaitingRaw

Retoma uma execução pausada em nó Wait devolvendo o WebhookStream aberto para respostas binárias ou streaming. Quem chama deve fechar Body.

**Quando usar:** Use quando o workflow retomado após o nó Wait responde em streaming ou arquivo grande.

**Rota da API:** Dispara o endpoint dinâmico de retomada de nó Wait fora do /api/v1 retornando stream ao vivo.

```go
func (s *WebhooksService) CallWaitingRaw(ctx context.Context, executionID string, in WebhookRequest) (*WebhookStream, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `executionID` | `string` | Sim | Identificador da execução pausada. |
| `in.Method` | `string` | Não | Verbo HTTP enviado ao webhook (padrão POST). |
| `in.Query` | `url.Values` | Não | Parâmetros opcionais de query string. |
| `in.Headers` | `http.Header` | Não | Cabeçalhos HTTP personalizados enviados na chamada. |
| `in.Auth` | `WebhookAuth` | Não | Autenticação configurada no nó Webhook (None, Basic, Header ou Bearer). |
| `in.JSON` | `any` | Não | Valor Go serializado como corpo application/json. |
| `in.Form` | `url.Values` | Não | Campos codificados como application/x-www-form-urlencoded. |
| `in.RawBody` | `[]byte` | Não | Bytes brutos enviados com RawContentType. |
| `in.RawContentType` | `string` | Não | Cabeçalho Content-Type quando RawBody é usado (padrão application/octet-stream). |
| `in.MultipartFields` | `map[string]string` | Não | Campos de texto em requisições multipart/form-data. |
| `in.MultipartFiles.FieldName` | `string` | Não | Nome do campo do formulário multipart (por exemplo, "file"). |
| `in.MultipartFiles.FileName` | `string` | Não | Nome do arquivo informado no Content-Disposition. |
| `in.MultipartFiles.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.MultipartFiles.Reader` | `io.Reader` | Não | Leitor io.Reader que fornece os bytes do arquivo. |
| `in.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta em memória. |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade por leitura em streaming (padrão 30s). |

**Retorno:** `(*WebhookStream, error)`. Devolve WebhookStream aberto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo webhook. |
| `Header` | `http.Header` | Cópia dos cabeçalhos HTTP da resposta. |
| `ContentType` | `string` | Valor do cabeçalho Content-Type da resposta. |
| `Body` | `io.ReadCloser` | Stream io.ReadCloser dos bytes da resposta com proteção de IdleTimeout. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
stream, err := client.Webhooks.CallWaitingRaw(ctx, "exec_exemplo_001", n8n.WebhookRequest{
	JSON: map[string]any{"aprovado": true},
})
if err != nil {
	return err
}
defer stream.Body.Close()
fmt.Println(stream.StatusCode)
```

