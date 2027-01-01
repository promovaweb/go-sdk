# Advisors (Supabase SDK para Go)

Recomendações automatizadas de desempenho e segurança do projeto na Management API.

### Advisors.GetPerformanceAdvisors

Obtém alertas e sugestões de desempenho (índices ausentes, consultas lentas) do projeto.

**Quando usar:** Audite gargalos de banco de dados de forma automatizada após deploys ou migrações.

**Rota da API:** `GET /v1/projects/{ref}/advisors/performance`

```go
func (s *AdvisorsService) GetPerformanceAdvisors(ctx context.Context, ref string) (*ProjectAdvisorsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ProjectAdvisorsResponse, *Response, error)`. ProjectAdvisorsResponse com a lista de lints de desempenho.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Lints` | `[]ProjectAdvisorsResponseLintsItem` | Campo de configuração ou resposta referente a lints em project advisors. |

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
res, _, err := mgmt.Advisors.GetPerformanceAdvisors(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.Lints))
```

### Advisors.GetSecurityAdvisors

Obtém alertas de segurança (como tabelas sem RLS ou permissões amplas) do projeto.

**Quando usar:** Verifique vulnerabilidades de configuração no banco antes de liberar o projeto em produção.

**Rota da API:** `GET /v1/projects/{ref}/advisors/security`

```go
func (s *AdvisorsService) GetSecurityAdvisors(ctx context.Context, ref string, params *AdvisorsGetSecurityAdvisorsParams) (*ProjectAdvisorsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.LintType` | `string` | Não | Filtro opcional do tipo de alerta de segurança. |

**Retorno:** `(*ProjectAdvisorsResponse, *Response, error)`. ProjectAdvisorsResponse com a lista de lints de segurança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Lints` | `[]ProjectAdvisorsResponseLintsItem` | Campo de configuração ou resposta referente a lints em project advisors. |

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
res, _, err := mgmt.Advisors.GetSecurityAdvisors(ctx, "proj_ref_exemplo", &supabase.AdvisorsGetSecurityAdvisorsParams{LintType: "sql"})
if err != nil {
	return err
}
fmt.Println(len(res.Lints))
```

