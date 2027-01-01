# Analytics (Supabase SDK para Go)

Logs do projeto, estatísticas de Edge Functions, contagem de uso da API e raspagem de métricas.

### Analytics.GetProjectFunctionCombinedStats

Consulta estatísticas combinadas de execução e latência das Edge Functions do projeto.

**Quando usar:** Acompanhe volume de invocações e tempo de execução de uma função em determinado intervalo.

**Rota da API:** `GET /v1/projects/{ref}/analytics/endpoints/functions.combined-stats`

```go
func (s *AnalyticsService) GetProjectFunctionCombinedStats(ctx context.Context, ref string, params *AnalyticsGetProjectFunctionCombinedStatsParams) (*AnalyticsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Interval` | `string` | Não | Janela de agregação temporal consultada. |
| `params.FunctionID` | `string` | Não | Identificador da Edge Function filtrada. |

**Retorno:** `(*AnalyticsResponse, *Response, error)`. AnalyticsResponse contendo as linhas de métricas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `*AnalyticsError` | Detalhe de erro retornado em analytics, quando houver. |
| `Result` | `[]json.RawMessage` | Dados resultantes devolvidos em analytics. |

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
res, _, err := mgmt.Analytics.GetProjectFunctionCombinedStats(ctx, "proj_ref_exemplo", &supabase.AnalyticsGetProjectFunctionCombinedStatsParams{Interval: "1hour"})
if err != nil {
	return err
}
fmt.Println(len(res.Result))
```

### Analytics.GetProjectLogs

Executa uma consulta SQL ou LQL sobre os logs unificados do projeto via GET.

**Quando usar:** Investigue erros de Auth, PostgREST, Postgres ou Edge Functions em uma janela de tempo.

**Rota da API:** `GET /v1/projects/{ref}/analytics/endpoints/logs`

```go
func (s *AnalyticsService) GetProjectLogs(ctx context.Context, ref string, params *AnalyticsGetProjectLogsParams) (*AnalyticsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.SQL` | `string` | Não | Consulta SQL informada em analytics get project logs. |
| `params.Lql` | `string` | Não | Consulta na linguagem LQL aplicada sobre logs. |
| `params.IsoTimestampStart` | `string` | Não | Início da janela de consulta em formato ISO-8601. |
| `params.IsoTimestampEnd` | `string` | Não | Fim da janela de consulta em formato ISO-8601. |

**Retorno:** `(*AnalyticsResponse, *Response, error)`. AnalyticsResponse com os eventos retornados pela consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `*AnalyticsError` | Detalhe de erro retornado em analytics, quando houver. |
| `Result` | `[]json.RawMessage` | Dados resultantes devolvidos em analytics. |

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
res, _, err := mgmt.Analytics.GetProjectLogs(ctx, "proj_ref_exemplo", &supabase.AnalyticsGetProjectLogsParams{
	SQL: "select id, timestamp, event_message from edge_logs limit 10",
})
if err != nil {
	return err
}
fmt.Println(len(res.Result))
```

### Analytics.GetProjectLogsAll

Consulta o endpoint /analytics/endpoints/logs.all do projeto.

**Quando usar:** Verifique a disponibilidade do stream geral de logs do projeto.

**Rota da API:** `GET /v1/projects/{ref}/analytics/endpoints/logs.all`

```go
func (s *AnalyticsService) GetProjectLogsAll(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP da consulta de logs.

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
if _, err := mgmt.Analytics.GetProjectLogsAll(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Analytics.GetProjectUsageAPICount

Obtém a contagem de requisições por serviço (REST, Auth, Storage e Realtime) no intervalo escolhido.

**Quando usar:** Monitore consumo da API para dimensionar plano ou detectar picos anômalos.

**Rota da API:** `GET /v1/projects/{ref}/analytics/endpoints/usage.api-counts`

```go
func (s *AnalyticsService) GetProjectUsageAPICount(ctx context.Context, ref string, params *AnalyticsGetProjectUsageAPICountParams) (*GetUsageAPICountResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Interval` | `string` | Não | Janela de agregação temporal consultada. |

**Retorno:** `(*GetUsageAPICountResponse, *Response, error)`. GetUsageAPICountResponse detalhando totais por serviço.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `*AnalyticsError` | Detalhe de erro retornado em get usage apicount, quando houver. |
| `Result` | `[]GetUsageAPICountResponseResultItem` | Dados resultantes devolvidos em get usage apicount. |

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
res, _, err := mgmt.Analytics.GetProjectUsageAPICount(ctx, "proj_ref_exemplo", &supabase.AnalyticsGetProjectUsageAPICountParams{Interval: "1day"})
if err != nil {
	return err
}
fmt.Println(len(res.Result))
```

### Analytics.GetProjectUsageRequestCount

Retorna a contagem agregada de requisições de API do projeto.

**Quando usar:** Consulte o total de chamadas recebidas pelo projeto no período padrão.

**Rota da API:** `GET /v1/projects/{ref}/analytics/endpoints/usage.api-requests-count`

```go
func (s *AnalyticsService) GetProjectUsageRequestCount(ctx context.Context, ref string) (*GetUsageAPIRequestsCountResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*GetUsageAPIRequestsCountResponse, *Response, error)`. GetUsageAPIRequestsCountResponse com os contadores retornados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `*AnalyticsError` | Detalhe de erro retornado em get usage apirequests count, quando houver. |
| `Result` | `[]GetUsageAPIRequestsCountResponseResultItem` | Dados resultantes devolvidos em get usage apirequests count. |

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
res, _, err := mgmt.Analytics.GetProjectUsageRequestCount(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.Result))
```

### Analytics.PostProjectLogs

Executa consultas SQL ou LQL longas sobre os logs do projeto enviando o filtro no corpo POST.

**Quando usar:** Prefira em vez de GetProjectLogs quando a consulta SQL for longa demais para a query string.

**Rota da API:** `POST /v1/projects/{ref}/analytics/endpoints/logs`

```go
func (s *AnalyticsService) PostProjectLogs(ctx context.Context, ref string, body PostProjectLogsBody) (*AnalyticsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.IsoTimestampEnd` | `*string` | Não | Fim da janela de consulta em formato ISO-8601. |
| `body.IsoTimestampStart` | `*string` | Não | Início da janela de consulta em formato ISO-8601. |
| `body.Lql` | `*string` | Não | Consulta na linguagem LQL aplicada sobre logs. |
| `body.SQL` | `*string` | Não | Consulta SQL informada em post project logs. |

**Retorno:** `(*AnalyticsResponse, *Response, error)`. AnalyticsResponse com os resultados da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `*AnalyticsError` | Detalhe de erro retornado em analytics, quando houver. |
| `Result` | `[]json.RawMessage` | Dados resultantes devolvidos em analytics. |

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
q := "select id, event_message from postgres_logs limit 10"
res, _, err := mgmt.Analytics.PostProjectLogs(ctx, "proj_ref_exemplo", supabase.PostProjectLogsBody{SQL: &q})
if err != nil {
	return err
}
fmt.Println(len(res.Result))
```

### Analytics.ScrapeProjectMetrics

Coleta métricas no formato Prometheus do banco primário ou de uma réplica de leitura.

**Quando usar:** Integre o monitoramento do Postgres do Supabase ao seu Prometheus ou Grafana.

**Rota da API:** `GET /v1/projects/{ref}/analytics/metrics`

```go
func (s *AnalyticsService) ScrapeProjectMetrics(ctx context.Context, ref string, params *AnalyticsScrapeProjectMetricsParams) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.InstanceID` | `string` | Não | Identificador da instância (project ref ou réplica de leitura). |

**Retorno:** `(string, *Response, error)`. Texto no formato Prometheus com as métricas coletadas.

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
metrics, _, err := mgmt.Analytics.ScrapeProjectMetrics(ctx, "proj_ref_exemplo", &supabase.AnalyticsScrapeProjectMetricsParams{InstanceID: "proj_ref_exemplo"})
if err != nil {
	return err
}
fmt.Println(len(metrics))
```

### Analytics.ScrapeProjectMetricsLegacy

Coleta métricas Prometheus pela rota legada /analytics/endpoints/metrics.

**Quando usar:** Use apenas para compatibilidade; em novas integrações prefira Analytics.ScrapeProjectMetrics.

**Rota da API:** `GET /v1/projects/{ref}/analytics/endpoints/metrics`

```go
func (s *AnalyticsService) ScrapeProjectMetricsLegacy(ctx context.Context, ref string, params *AnalyticsScrapeProjectMetricsLegacyParams) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.InstanceID` | `string` | Não | Identificador da instância (project ref ou réplica de leitura). |

**Retorno:** `(string, *Response, error)`. Texto no formato Prometheus.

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
metrics, _, err := mgmt.Analytics.ScrapeProjectMetricsLegacy(ctx, "proj_ref_exemplo", &supabase.AnalyticsScrapeProjectMetricsLegacyParams{InstanceID: "proj_ref_exemplo"})
if err != nil {
	return err
}
fmt.Println(len(metrics))
```

