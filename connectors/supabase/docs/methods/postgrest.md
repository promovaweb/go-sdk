# PostgREST (Supabase SDK para Go)

Leitura e atualização das configurações do serviço PostgREST (schemas expostos, pool e limite de linhas).

### PostgREST.GetPostgrestServiceConfig

Consulta a configuração do PostgREST do projeto (schemas expostos, max_rows, pool e segredo JWT em Secret).

**Quando usar:** Verifique quais schemas (como public ou pgmq_public) estão expostos via API REST.

**Rota da API:** `GET /v1/projects/{ref}/postgrest`

```go
func (s *PostgRESTService) GetPostgrestServiceConfig(ctx context.Context, ref string) (*PostgrestConfigWithJwtsecretResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*PostgrestConfigWithJwtsecretResponse, *Response, error)`. PostgrestConfigWithJwtsecretResponse com as diretivas atuais.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DBExtraSearchPath` | `string` | Schemas extras incluídos no search_path do PostgREST. |
| `DBPool` | `int64` | Número de conexões do pool do PostgREST. |
| `DBPoolAcquisitionTimeout` | `int64` | Campo de configuração ou resposta referente a do banco pool acquisition timeout em postgrest config with jwtsecret. |
| `DBPoolMaxIdletime` | `int64` | Campo de configuração ou resposta referente a do banco pool max idletime em postgrest config with jwtsecret. |
| `DBPoolMaxLifetime` | `int64` | Campo de configuração ou resposta referente a do banco pool max lifetime em postgrest config with jwtsecret. |
| `DBSchema` | `string` | Schemas Postgres expostos pela API REST do PostgREST. |
| `JWTSecret` | `Secret` | Campo de configuração ou resposta referente a JWT secret em postgrest config with jwtsecret. |
| `MaxRows` | `int64` | Limite máximo de linhas devolvidas por consulta no PostgREST. |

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
cfg, _, err := mgmt.PostgREST.GetPostgrestServiceConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.DBSchema, cfg.MaxRows)
```

### PostgREST.UpdatePostgrestServiceConfig

Atualiza schemas expostos, search_path, pool ou limite máximo de linhas do PostgREST.

**Quando usar:** Exponha um novo schema (como pgmq_public) ou ajuste MaxRows do projeto.

**Rota da API:** `PATCH /v1/projects/{ref}/postgrest`

```go
func (s *PostgRESTService) UpdatePostgrestServiceConfig(ctx context.Context, ref string, body UpdatePostgrestConfigBody) (*PostgrestConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.DBExtraSearchPath` | `*string` | Não | Schemas extras incluídos no search_path do PostgREST. |
| `body.DBPool` | `*int64` | Não | Número de conexões do pool do PostgREST. |
| `body.DBPoolAcquisitionTimeout` | `*int64` | Não | Campo de configuração ou resposta referente a do banco pool acquisition timeout em update postgrest config. |
| `body.DBPoolMaxIdletime` | `*int64` | Não | Campo de configuração ou resposta referente a do banco pool max idletime em update postgrest config. |
| `body.DBPoolMaxLifetime` | `*int64` | Não | Campo de configuração ou resposta referente a do banco pool max lifetime em update postgrest config. |
| `body.DBSchema` | `*string` | Não | Schemas Postgres expostos pela API REST do PostgREST. |
| `body.MaxRows` | `*int64` | Não | Limite máximo de linhas devolvidas por consulta no PostgREST. |

**Retorno:** `(*PostgrestConfigResponse, *Response, error)`. PostgrestConfigResponse atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DBExtraSearchPath` | `string` | Schemas extras incluídos no search_path do PostgREST. |
| `DBPool` | `int64` | Número de conexões do pool do PostgREST. |
| `DBPoolAcquisitionTimeout` | `int64` | Campo de configuração ou resposta referente a do banco pool acquisition timeout em postgrest config. |
| `DBPoolMaxIdletime` | `int64` | Campo de configuração ou resposta referente a do banco pool max idletime em postgrest config. |
| `DBPoolMaxLifetime` | `int64` | Campo de configuração ou resposta referente a do banco pool max lifetime em postgrest config. |
| `DBSchema` | `string` | Schemas Postgres expostos pela API REST do PostgREST. |
| `MaxRows` | `int64` | Limite máximo de linhas devolvidas por consulta no PostgREST. |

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
schemas := "public, graphql_public, pgmq_public"
cfg, _, err := mgmt.PostgREST.UpdatePostgrestServiceConfig(ctx, "proj_ref_exemplo", supabase.UpdatePostgrestConfigBody{DBSchema: &schemas})
if err != nil {
	return err
}
fmt.Println(cfg.DBSchema)
```

