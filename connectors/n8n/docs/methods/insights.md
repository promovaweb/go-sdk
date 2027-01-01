# Insights (n8n SDK para Go)

Descoberta de capacidades e escopos da API Pública e métricas consolidadas de execuções e tempo economizado.

### Insights.Discover

Consulta os recursos, operações e escopos da API Pública liberados para a chave atual.

**Quando usar:** Use para detectar dinamicamente quais recursos a instância e a chave suportam.

**Rota da API:** `GET /discover` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *InsightsService) Discover(ctx context.Context, opts DiscoverOptions) (*DiscoverResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Include` | `string` | Não | Metadados extras solicitados (por exemplo, "schemas"). |
| `opts.Resource` | `string` | Não | Restringe a descoberta a um recurso específico. |
| `opts.Operation` | `string` | Não | Restringe a descoberta a uma operação específica. |

**Retorno:** `(*DiscoverResponse, *Response, error)`. Devolve DiscoverResponse com URL do OpenAPI, escopos e recursos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `DiscoverData` | Dados descobertos de capacidades e escopos. |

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
disc, _, err := client.Insights.Discover(ctx, n8n.DiscoverOptions{Resource: "workflows"})
if err != nil {
	return err
}
fmt.Println(disc.Data.SpecURL, len(disc.Data.Scopes))
```

### Insights.Summary

Retorna métricas agregadas de execuções (total, falhas, taxa de falha, tempo economizado e duração média) no período.

**Quando usar:** Use para dashboards executivos de automação por instância ou projeto.

**Rota da API:** `GET /insights/summary` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *InsightsService) Summary(ctx context.Context, opts InsightsSummaryOptions) (*InsightsSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.StartDate` | `*time.Time` | Não | Início inclusivo da janela de consulta (RFC 3339). |
| `opts.EndDate` | `*time.Time` | Não | Fim inclusivo da janela de consulta (RFC 3339). |
| `opts.ProjectID` | `string` | Não | Restringe os indicadores a um projeto específico. |

**Retorno:** `(*InsightsSummary, *Response, error)`. Devolve InsightsSummary com os cinco indicadores consolidados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `InsightsMetric` | Quantidade total de execuções no período. |
| `Failed` | `InsightsMetric` | Quantidade de execuções que falharam. |
| `FailureRate` | `InsightsMetric` | Proporção de falhas sobre o total. |
| `TimeSaved` | `InsightsMetric` | Estimativa de tempo economizado em minutos. |
| `AverageRunTime` | `InsightsMetric` | Duração média das execuções em milissegundos. |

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
sum, _, err := client.Insights.Summary(ctx, n8n.InsightsSummaryOptions{ProjectID: "proj_exemplo_001"})
if err != nil {
	return err
}
fmt.Println(sum.Total.Value, sum.Failed.Value)
```

