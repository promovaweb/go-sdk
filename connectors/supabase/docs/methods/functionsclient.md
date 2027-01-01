# FunctionsClient (Supabase SDK para Go)

Cliente de projeto para invocar Edge Functions em /functions/v1/{slug} (JSON, texto, bytes ou streaming) no Cloud ou self-hosted.

### FunctionsClient.InvokeBytes

Invoca uma Edge Function em /functions/v1/{slug} e devolve o corpo bruto da resposta em bytes sem retry automático.

**Quando usar:** Use quando a Edge Function retornar PDFs, imagens ou payloads binários.

**Rota da API:** `POST /functions/v1/{slug}`

```go
func (f *FunctionsClient) InvokeBytes(ctx context.Context, slug string, opts *InvokeOptions) ([]byte, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug da Edge Function implantada no projeto. |
| `opts.Method` | `string` | Não | Método HTTP usado na chamada da Edge Function (padrão POST). |
| `opts.Path` | `string` | Não | Subcaminho opcional anexado após /functions/v1/{slug} (por exemplo, "v2/orders/42"). |
| `opts.Query` | `url.Values` | Não | Parâmetros de query string anexados à URL da função. |
| `opts.Headers` | `http.Header` | Não | Cabeçalhos HTTP extras por chamada (Authorization e apikey são definidos no cliente). |
| `opts.Body` | `any` | Não | Valor Go serializado como JSON quando RawBody e StreamBody não são informados. |
| `opts.RawBody` | `[]byte` | Não | Corpo pré-codificado em bytes (texto ou binário) enviado diretamente. |
| `opts.StreamBody` | `io.Reader` | Não | Corpo em streaming io.Reader usado em FunctionsClient.InvokeStream. |
| `opts.ContentType` | `string` | Não | Cabeçalho Content-Type aplicado quando RawBody ou StreamBody é usado. |
| `opts.Download.MaxBytes` | `int64` | Não | Tamanho máximo em bytes aceito no stream antes de retornar ErrResponseTooLarge. |

**Retorno:** `([]byte, *Response, error)`. Slice de bytes devolvido pela função, *Response HTTP e eventual erro.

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
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
)
if err != nil {
	return err
}
raw, _, err := fn.InvokeBytes(ctx, "gerar-pdf", &supabase.InvokeOptions{Body: map[string]string{"id": "42"}})
if err != nil {
	return err
}
fmt.Println(len(raw))
```

### FunctionsClient.InvokeJSON

Invoca uma Edge Function em /functions/v1/{slug} e decodifica a resposta JSON diretamente em out sem retry automático.

**Quando usar:** Use na maioria das chamadas de Edge Functions que recebem e devolvem JSON.

**Rota da API:** `POST /functions/v1/{slug}`

```go
func (f *FunctionsClient) InvokeJSON(ctx context.Context, slug string, opts *InvokeOptions, out any) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug da Edge Function. |
| `opts.Method` | `string` | Não | Método HTTP usado na chamada da Edge Function (padrão POST). |
| `opts.Path` | `string` | Não | Subcaminho opcional anexado após /functions/v1/{slug} (por exemplo, "v2/orders/42"). |
| `opts.Query` | `url.Values` | Não | Parâmetros de query string anexados à URL da função. |
| `opts.Headers` | `http.Header` | Não | Cabeçalhos HTTP extras por chamada (Authorization e apikey são definidos no cliente). |
| `opts.Body` | `any` | Não | Valor Go serializado como JSON quando RawBody e StreamBody não são informados. |
| `opts.RawBody` | `[]byte` | Não | Corpo pré-codificado em bytes (texto ou binário) enviado diretamente. |
| `opts.StreamBody` | `io.Reader` | Não | Corpo em streaming io.Reader usado em FunctionsClient.InvokeStream. |
| `opts.ContentType` | `string` | Não | Cabeçalho Content-Type aplicado quando RawBody ou StreamBody é usado. |
| `opts.Download.MaxBytes` | `int64` | Não | Tamanho máximo em bytes aceito no stream antes de retornar ErrResponseTooLarge. |
| `out` | `any` | Sim | Ponteiro para a struct ou mapa Go onde a resposta JSON será decodificada (pode ser nil). |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP e eventual erro de invocação ou decodificação.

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
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
)
if err != nil {
	return err
}
var out map[string]any
if _, err := fn.InvokeJSON(ctx, "hello-world", &supabase.InvokeOptions{Body: map[string]string{"name": "Ana"}}, &out); err != nil {
	return err
}
fmt.Println(len(out))
```

### FunctionsClient.InvokeStream

Invoca uma Edge Function e devolve a resposta como io.ReadCloser protegido por timeout de inatividade e limite de bytes.

**Quando usar:** Use para consumir respostas em streaming (como SSE ou downloads grandes); feche o stream após ler.

**Rota da API:** `POST /functions/v1/{slug}`

```go
func (f *FunctionsClient) InvokeStream(ctx context.Context, slug string, opts *InvokeOptions) (io.ReadCloser, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug da Edge Function. |
| `opts.Method` | `string` | Não | Método HTTP usado na chamada da Edge Function (padrão POST). |
| `opts.Path` | `string` | Não | Subcaminho opcional anexado após /functions/v1/{slug} (por exemplo, "v2/orders/42"). |
| `opts.Query` | `url.Values` | Não | Parâmetros de query string anexados à URL da função. |
| `opts.Headers` | `http.Header` | Não | Cabeçalhos HTTP extras por chamada (Authorization e apikey são definidos no cliente). |
| `opts.Body` | `any` | Não | Valor Go serializado como JSON quando RawBody e StreamBody não são informados. |
| `opts.RawBody` | `[]byte` | Não | Corpo pré-codificado em bytes (texto ou binário) enviado diretamente. |
| `opts.StreamBody` | `io.Reader` | Não | Corpo em streaming io.Reader usado em FunctionsClient.InvokeStream. |
| `opts.ContentType` | `string` | Não | Cabeçalho Content-Type aplicado quando RawBody ou StreamBody é usado. |
| `opts.Download.MaxBytes` | `int64` | Não | Tamanho máximo em bytes aceito no stream antes de retornar ErrResponseTooLarge. |

**Retorno:** `(io.ReadCloser, *Response, error)`. Stream io.ReadCloser da resposta, *Response HTTP e eventual erro.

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
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
)
if err != nil {
	return err
}
stream, _, err := fn.InvokeStream(ctx, "chat-stream", &supabase.InvokeOptions{Body: map[string]string{"prompt": "olá"}})
if err != nil {
	return err
}
defer stream.Close()
```

### FunctionsClient.InvokeText

Invoca uma Edge Function em /functions/v1/{slug} e retorna o corpo da resposta como string sem retry automático.

**Quando usar:** Use quando a função devolver texto puro, HTML ou CSV.

**Rota da API:** `POST /functions/v1/{slug}`

```go
func (f *FunctionsClient) InvokeText(ctx context.Context, slug string, opts *InvokeOptions) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug da Edge Function. |
| `opts.Method` | `string` | Não | Método HTTP usado na chamada da Edge Function (padrão POST). |
| `opts.Path` | `string` | Não | Subcaminho opcional anexado após /functions/v1/{slug} (por exemplo, "v2/orders/42"). |
| `opts.Query` | `url.Values` | Não | Parâmetros de query string anexados à URL da função. |
| `opts.Headers` | `http.Header` | Não | Cabeçalhos HTTP extras por chamada (Authorization e apikey são definidos no cliente). |
| `opts.Body` | `any` | Não | Valor Go serializado como JSON quando RawBody e StreamBody não são informados. |
| `opts.RawBody` | `[]byte` | Não | Corpo pré-codificado em bytes (texto ou binário) enviado diretamente. |
| `opts.StreamBody` | `io.Reader` | Não | Corpo em streaming io.Reader usado em FunctionsClient.InvokeStream. |
| `opts.ContentType` | `string` | Não | Cabeçalho Content-Type aplicado quando RawBody ou StreamBody é usado. |
| `opts.Download.MaxBytes` | `int64` | Não | Tamanho máximo em bytes aceito no stream antes de retornar ErrResponseTooLarge. |

**Retorno:** `(string, *Response, error)`. Texto devolvido pela função, *Response HTTP e eventual erro.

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
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
)
if err != nil {
	return err
}
txt, _, err := fn.InvokeText(ctx, "status", &supabase.InvokeOptions{Method: http.MethodGet})
if err != nil {
	return err
}
fmt.Println(txt)
```

