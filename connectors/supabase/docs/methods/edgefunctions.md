# EdgeFunctions (Supabase SDK para Go)

Gestão, criação (JSON ou ESZIP), deploy multipart, download de código e exclusão de Edge Functions via Management API.

### EdgeFunctions.BulkUpdateFunctions

Atualiza em lote metadados de várias Edge Functions do projeto via PUT.

**Quando usar:** Ajuste nome, verify_jwt ou entrypoint de múltiplas funções em uma chamada.

**Rota da API:** `PUT /v1/projects/{ref}/functions`

```go
func (s *EdgeFunctionsService) BulkUpdateFunctions(ctx context.Context, ref string, body []BulkUpdateFunctionItem) (*BulkUpdateFunctionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.CreatedAt` | `*int64` | Não | Data e hora de criação registrada em bulk update function. |
| `body.EntrypointPath` | `*string` | Não | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `body.EzbrSHA256` | `*string` | Não | Hash SHA-256 do bundle ESZIP comprimido. |
| `body.ID` | `string` | Sim | Identificador único no contexto de bulk update function. |
| `body.ImportMap` | `*bool` | Não | Indica se a Edge Function utiliza import map. |
| `body.ImportMapPath` | `*string` | Não | Caminho do arquivo import_map.json da Edge Function. |
| `body.Name` | `string` | Sim | Nome exibido em bulk update function. |
| `body.Slug` | `string` | Sim | Identificador textual curto (slug) em bulk update function. |
| `body.SourceSHA256` | `*string` | Não | Hash SHA-256 do código-fonte da função. |
| `body.Status` | `string` | Sim | Estado operacional atual em bulk update function. |
| `body.VerifyJWT` | `*bool` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `body.Version` | `int64` | Sim | Identificador de versão em bulk update function. |

**Retorno:** `(*BulkUpdateFunctionResponse, *Response, error)`. BulkUpdateFunctionResponse com as funções atualizadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Functions` | `[]BulkUpdateFunctionResponseFunctionsItem` | Campo de configuração ou resposta referente a functions em bulk update function. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Functions.BulkUpdateFunctions(ctx, "proj_ref_exemplo", []supabase.BulkUpdateFunctionItem{
	{ID: "fn_exemplo_001", Name: "hello-world", Slug: "hello-world"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Functions))
```

### EdgeFunctions.CreateFunction

Cria uma nova Edge Function enviando o código-fonte em JSON.

**Quando usar:** Publique rapidamente uma função simples de arquivo único via API.

**Rota da API:** `POST /v1/projects/{ref}/functions`

```go
func (s *EdgeFunctionsService) CreateFunction(ctx context.Context, ref string, body CreateFunctionBody, params *FunctionsCreateFunctionParams) (*FunctionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Body` | `string` | Sim | Campo de configuração ou resposta referente a body em create function. |
| `body.Name` | `string` | Sim | Nome exibido em create function. |
| `body.Slug` | `string` | Sim | Identificador textual curto (slug) em create function. |
| `body.VerifyJWT` | `*bool` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `params.Slug` | `string` | Não | Identificador textual curto (slug) em functions create function. |
| `params.Name` | `string` | Não | Nome exibido em functions create function. |
| `params.VerifyJWT` | `string` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `params.ImportMap` | `string` | Não | Indica se a Edge Function utiliza import map. |
| `params.EntrypointPath` | `string` | Não | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `params.ImportMapPath` | `string` | Não | Caminho do arquivo import_map.json da Edge Function. |
| `params.SourceSHA256` | `string` | Não | Hash SHA-256 do código-fonte da função. |
| `params.EzbrSHA256` | `string` | Não | Hash SHA-256 do bundle ESZIP comprimido. |

**Retorno:** `(*FunctionResponse, *Response, error)`. FunctionResponse da função criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em function. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de function. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em function. |
| `Slug` | `string` | Identificador textual curto (slug) em function. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em function. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em function. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em function. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
fn, _, err := mgmt.Functions.CreateFunction(ctx, "proj_ref_exemplo", supabase.CreateFunctionBody{
	Slug: "hello-world",
	Name: "Hello World",
	Body: "Deno.serve(() => new Response('ok'))",
}, nil)
if err != nil {
	return err
}
fmt.Println(fn.ID, fn.Version)
```

### EdgeFunctions.CreateFunctionESZIP

Cria uma nova Edge Function enviando um pacote binário ESZIP comprimido com Brotli.

**Quando usar:** Use em ferramentas de build que já geram o bundle ESZIP localmente.

**Rota da API:** `POST /v1/projects/{ref}/functions`

```go
func (s *EdgeFunctionsService) CreateFunctionESZIP(ctx context.Context, ref string, eszip []byte, params *FunctionsCreateFunctionParams) (*FunctionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `eszip` | `[]byte` | Sim | Bytes do bundle ESZIP comprimido com Brotli. |
| `params.Slug` | `string` | Não | Identificador textual curto (slug) em functions create function. |
| `params.Name` | `string` | Não | Nome exibido em functions create function. |
| `params.VerifyJWT` | `string` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `params.ImportMap` | `string` | Não | Indica se a Edge Function utiliza import map. |
| `params.EntrypointPath` | `string` | Não | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `params.ImportMapPath` | `string` | Não | Caminho do arquivo import_map.json da Edge Function. |
| `params.SourceSHA256` | `string` | Não | Hash SHA-256 do código-fonte da função. |
| `params.EzbrSHA256` | `string` | Não | Hash SHA-256 do bundle ESZIP comprimido. |

**Retorno:** `(*FunctionResponse, *Response, error)`. FunctionResponse da função criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em function. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de function. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em function. |
| `Slug` | `string` | Identificador textual curto (slug) em function. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em function. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em function. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em function. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
fn, _, err := mgmt.Functions.CreateFunctionESZIP(ctx, "proj_ref_exemplo", []byte("eszip-bytes"), &supabase.FunctionsCreateFunctionParams{Slug: "hello-world", Name: "Hello World"})
if err != nil {
	return err
}
fmt.Println(fn.ID)
```

### EdgeFunctions.DeleteAll

Exclui todas as Edge Functions do projeto de uma só vez em chamada irreversível.

**Quando usar:** Use apenas ao limpar completamente ambientes de teste ou homologação.

**Rota da API:** `DELETE /v1/projects/{ref}/functions`

```go
func (s *EdgeFunctionsService) DeleteAll(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a exclusão total.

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Functions.DeleteAll(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### EdgeFunctions.DeleteFunction

Apaga permanentemente uma Edge Function pelo seu slug sem repetição automática.

**Quando usar:** Retire do ar uma função que não deve mais atender requisições.

**Rota da API:** `DELETE /v1/projects/{ref}/functions/{function_slug}`

```go
func (s *EdgeFunctionsService) DeleteFunction(ctx context.Context, ref string, functionSlug string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `functionSlug` | `string` | Sim | Slug da Edge Function a excluir. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a exclusão.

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Functions.DeleteFunction(ctx, "proj_ref_exemplo", "hello-world"); err != nil {
	return err
}
```

### EdgeFunctions.Deploy

Implanta uma Edge Function enviando metadados e múltiplos arquivos de código em streaming multipart/form-data.

**Quando usar:** Use em pipelines CI/CD para publicar funções com múltiplos módulos e import map.

**Rota da API:** `POST /v1/projects/{ref}/functions/deploy`

```go
func (s *EdgeFunctionsService) Deploy(ctx context.Context, ref string, metadata FunctionDeployBodyMetadata, files []MultipartFile, params *FunctionsDeployParams) (*DeployFunctionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `metadata.EntrypointPath` | `string` | Sim | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `metadata.ImportMapPath` | `*string` | Não | Caminho do arquivo import_map.json da Edge Function. |
| `metadata.Name` | `*string` | Não | Nome exibido em function deploy body metadata. |
| `metadata.StaticPatterns` | `[]string` | Não | Campo de configuração ou resposta referente a static patterns em function deploy body metadata. |
| `metadata.VerifyJWT` | `*bool` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `files.FieldName` | `string` | Não | Nome do campo de formulário multipart (por exemplo, "file"). |
| `files.Filename` | `string` | Sim | Nome do arquivo informado em Content-Disposition. |
| `files.ContentType` | `string` | Não | Tipo MIME opcional do arquivo (padrão "application/octet-stream"). |
| `files.Reader` | `io.Reader` | Não | Leitor io.Reader com os bytes do arquivo (o chamador continua responsável por fechar). |
| `params.Slug` | `string` | Não | Identificador textual curto (slug) em functions deploy. |
| `params.BundleOnly` | `string` | Não | Quando "true", gera apenas o bundle sem publicar a função. |
| `params.ForceBundle` | `string` | Não | Quando "true", força nova geração do bundle mesmo sem mudanças no código. |

**Retorno:** `(*DeployFunctionResponse, *Response, error)`. DeployFunctionResponse com versão, status e ID da função implantada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em deploy function. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de deploy function. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em deploy function. |
| `Slug` | `string` | Identificador textual curto (slug) em deploy function. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em deploy function. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em deploy function. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em deploy function. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Functions.Deploy(ctx, "proj_ref_exemplo",
	supabase.FunctionDeployBodyMetadata{EntrypointPath: "index.ts"},
	[]supabase.MultipartFile{{FieldName: "file", Filename: "index.ts", Reader: strings.NewReader("Deno.serve(() => new Response('ok'))")}},
	&supabase.FunctionsDeployParams{Slug: "hello-world"},
)
if err != nil {
	return err
}
fmt.Println(res.ID, res.Version)
```

### EdgeFunctions.DownloadBody

Baixa o código empacotado implantado de uma Edge Function.

**Quando usar:** Audite ou arquive o artefato atualmente publicado em produção.

**Rota da API:** `GET /v1/projects/{ref}/functions/{function_slug}/body`

```go
func (s *EdgeFunctionsService) DownloadBody(ctx context.Context, ref string, functionSlug string) ([]byte, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `functionSlug` | `string` | Sim | Slug da Edge Function. |

**Retorno:** `([]byte, *Response, error)`. Slice de bytes do pacote da função.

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
body, _, err := mgmt.Functions.DownloadBody(ctx, "proj_ref_exemplo", "hello-world")
if err != nil {
	return err
}
fmt.Println(len(body))
```

### EdgeFunctions.GetFunction

Consulta metadados, versão, verify_jwt e status de uma Edge Function pelo slug.

**Quando usar:** Verifique qual versão está ativa e como a função está configurada.

**Rota da API:** `GET /v1/projects/{ref}/functions/{function_slug}`

```go
func (s *EdgeFunctionsService) GetFunction(ctx context.Context, ref string, functionSlug string) (*FunctionSlugResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `functionSlug` | `string` | Sim | Slug da Edge Function. |

**Retorno:** `(*FunctionSlugResponse, *Response, error)`. FunctionSlugResponse encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em function slug. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de function slug. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em function slug. |
| `Slug` | `string` | Identificador textual curto (slug) em function slug. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em function slug. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em function slug. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em function slug. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
fn, _, err := mgmt.Functions.GetFunction(ctx, "proj_ref_exemplo", "hello-world")
if err != nil {
	return err
}
fmt.Println(fn.Slug, fn.Version, fn.Status)
```

### EdgeFunctions.ListFunctions

Lista todas as Edge Functions implantadas no projeto.

**Quando usar:** Audite slugs, versões e status de todas as funções do projeto.

**Rota da API:** `GET /v1/projects/{ref}/functions`

```go
func (s *EdgeFunctionsService) ListFunctions(ctx context.Context, ref string) ([]FunctionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]FunctionResponse, *Response, error)`. Slice de FunctionResponse do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em function. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de function. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em function. |
| `Slug` | `string` | Identificador textual curto (slug) em function. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em function. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em function. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em function. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
fns, _, err := mgmt.Functions.ListFunctions(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(fns))
```

### EdgeFunctions.UpdateFunction

Atualiza código-fonte ou configurações de uma Edge Function existente via JSON.

**Quando usar:** Altere verify_jwt, nome ou código de uma função simples já publicada.

**Rota da API:** `PATCH /v1/projects/{ref}/functions/{function_slug}`

```go
func (s *EdgeFunctionsService) UpdateFunction(ctx context.Context, ref string, functionSlug string, body UpdateFunctionBodyJSON, params *FunctionsUpdateFunctionParams) (*FunctionSlugResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `functionSlug` | `string` | Sim | Slug da Edge Function. |
| `body.Body` | `*string` | Não | Campo de configuração ou resposta referente a body em update function body json. |
| `body.Name` | `*string` | Não | Nome exibido em update function body json. |
| `body.VerifyJWT` | `*bool` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `params.Slug` | `string` | Não | Identificador textual curto (slug) em functions update function. |
| `params.Name` | `string` | Não | Nome exibido em functions update function. |
| `params.VerifyJWT` | `string` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `params.ImportMap` | `string` | Não | Indica se a Edge Function utiliza import map. |
| `params.EntrypointPath` | `string` | Não | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `params.ImportMapPath` | `string` | Não | Caminho do arquivo import_map.json da Edge Function. |
| `params.SourceSHA256` | `string` | Não | Hash SHA-256 do código-fonte da função. |
| `params.EzbrSHA256` | `string` | Não | Hash SHA-256 do bundle ESZIP comprimido. |

**Retorno:** `(*FunctionSlugResponse, *Response, error)`. FunctionSlugResponse atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em function slug. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de function slug. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em function slug. |
| `Slug` | `string` | Identificador textual curto (slug) em function slug. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em function slug. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em function slug. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em function slug. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
v := true
fn, _, err := mgmt.Functions.UpdateFunction(ctx, "proj_ref_exemplo", "hello-world", supabase.UpdateFunctionBodyJSON{VerifyJWT: &v}, nil)
if err != nil {
	return err
}
fmt.Println(fn.VerifyJWT)
```

### EdgeFunctions.UpdateFunctionESZIP

Atualiza uma Edge Function existente enviando um novo bundle binário ESZIP comprimido com Brotli.

**Quando usar:** Publique novas versões pré-empacotadas em ESZIP sem passar por multipart.

**Rota da API:** `PATCH /v1/projects/{ref}/functions/{function_slug}`

```go
func (s *EdgeFunctionsService) UpdateFunctionESZIP(ctx context.Context, ref string, functionSlug string, eszip []byte, params *FunctionsUpdateFunctionParams) (*FunctionSlugResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `functionSlug` | `string` | Sim | Slug da Edge Function. |
| `eszip` | `[]byte` | Sim | Bytes do bundle ESZIP comprimido com Brotli. |
| `params.Slug` | `string` | Não | Identificador textual curto (slug) em functions update function. |
| `params.Name` | `string` | Não | Nome exibido em functions update function. |
| `params.VerifyJWT` | `string` | Não | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `params.ImportMap` | `string` | Não | Indica se a Edge Function utiliza import map. |
| `params.EntrypointPath` | `string` | Não | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `params.ImportMapPath` | `string` | Não | Caminho do arquivo import_map.json da Edge Function. |
| `params.SourceSHA256` | `string` | Não | Hash SHA-256 do código-fonte da função. |
| `params.EzbrSHA256` | `string` | Não | Hash SHA-256 do bundle ESZIP comprimido. |

**Retorno:** `(*FunctionSlugResponse, *Response, error)`. FunctionSlugResponse com a nova versão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `int64` | Data e hora de criação registrada em function slug. |
| `EntrypointPath` | `string` | Caminho do arquivo principal (ex.: "index.ts") da Edge Function. |
| `EzbrSHA256` | `string` | Hash SHA-256 do bundle ESZIP comprimido. |
| `ID` | `string` | Identificador único no contexto de function slug. |
| `ImportMap` | `bool` | Indica se a Edge Function utiliza import map. |
| `ImportMapPath` | `string` | Caminho do arquivo import_map.json da Edge Function. |
| `Name` | `string` | Nome exibido em function slug. |
| `Slug` | `string` | Identificador textual curto (slug) em function slug. |
| `SourceSHA256` | `string` | Hash SHA-256 do código-fonte da função. |
| `Status` | `string` | Estado operacional atual em function slug. |
| `UpdatedAt` | `int64` | Data e hora da última atualização em function slug. |
| `VerifyJWT` | `bool` | Controla se a Edge Function exige JWT válido no cabeçalho Authorization. |
| `Version` | `int64` | Identificador de versão em function slug. |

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
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
fn, _, err := mgmt.Functions.UpdateFunctionESZIP(ctx, "proj_ref_exemplo", "hello-world", []byte("eszip-bytes"), &supabase.FunctionsUpdateFunctionParams{VerifyJWT: "true"})
if err != nil {
	return err
}
fmt.Println(fn.Version)
```

