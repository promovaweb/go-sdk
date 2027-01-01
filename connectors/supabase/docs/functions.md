# Edge Functions

O SDK cobre tanto a **invocação** de Edge Functions no endereço do projeto
(`FunctionsClient`) quanto o **gerenciamento e deploy** pela Management API
(`ManagementClient.Functions`).

## Invocação (`FunctionsClient`)

Funciona em Supabase Cloud (`https://<ref>.supabase.co`) e em instâncias
self-hosted ou locais (`http://127.0.0.1:54321`). Envia a chave do projeto
somente em `apikey` e o JWT opcional de pessoa usuária em `Authorization`.

```go
fns, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://abcdefghijklmnopqrst.supabase.co"),
	supabase.WithAPIKey(supabase.NewSecret(projectKey)),
)

// 1. JSON
var out struct {
	OK bool `json:"ok"`
}
_, err = fns.InvokeJSON(ctx, "hello-world", &supabase.InvokeOptions{
	Body: map[string]string{"name": "Go"},
}, &out)

// 2. Texto
text, _, err := fns.InvokeText(ctx, "plain-fn", nil)

// 3. Binário
raw, _, err := fns.InvokeBytes(ctx, "pdf-fn", nil)

// 4. Fluxo (streaming) com prazo de inatividade e limite por chamada
rc, _, err := fns.InvokeStream(ctx, "stream-fn", &supabase.InvokeOptions{
	Download: &supabase.DownloadOptions{MaxBytes: 5 << 20},
})
if err == nil {
	defer rc.Close()
	// leia de rc
}

// 5. Rota interna dentro da mesma Edge Function (/functions/v1/api/v2/orders/42)
var order struct {
	ID string `json:"id"`
}
_, err = fns.InvokeJSON(ctx, "api", &supabase.InvokeOptions{
	Method: http.MethodGet,
	Path:   "v2/orders/42",
}, &order)
```

O nome da função (`slug`) não aceita `/` nem `..`. Para rotas internas, use
`InvokeOptions.Path`: cada segmento é validado (sem `.`, `..` nem segmento
vazio) e escapado individualmente antes do envio.

Todas as invocações são marcadas como operações com efeito colateral: **nunca**
se repetem automaticamente e **nunca** seguem redirecionamentos.

## Deploy e gestão (`ManagementClient.Functions`)

- `ListFunctions`, `GetFunction`, `CreateFunction`, `UpdateFunction`,
  `BulkUpdateFunctions`, `DeleteFunction`
- `CreateFunctionESZIP`, `UpdateFunctionESZIP` (`application/vnd.denoland.eszip`)
- `DownloadBody` (`GET /v1/projects/{ref}/functions/{function_slug}/body`)
- `Deploy` (`POST /v1/projects/{ref}/functions/deploy`): envio em stream via
  `multipart/form-data` com validação `mime.ParseMediaType`,
  `multipart.FileContentDisposition`, prazo de inatividade renovado por byte e
  retorno imediato quando o contexto é cancelado.
- **`DeleteAll`** (`DELETE /v1/projects/{ref}/functions`): **atenção** — apaga
  **todas** as Edge Functions do projeto de uma vez; nomeado explicitamente para
  evitar acidentes e nunca repetido automaticamente.
