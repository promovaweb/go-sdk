# Dashboard (Mautic SDK para Go)

Catálogo de widgets e consulta de séries estatísticas do painel inicial do Mautic.

### Dashboard.GetWidgetData

Consulta os dados numéricos ou tabulares de um widget do painel inicial do Mautic.

**Quando usar:** Alimente painéis internos com métricas de contatos, e-mails ou páginas por período.

**Rota da API:** `GET /api/data/{widgetType}`

```go
func (s *DashboardService) GetWidgetData(ctx context.Context, widgetType string, opts DashboardWidgetOptions) (DashboardWidgetDataResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `widgetType` | `string` | Sim | Chave do widget obtida em Dashboard.ListWidgets (por exemplo, "created.leads.in.time"). |
| `opts.Timezone` | `string` | Não | Fuso horário IANA (ex.: "America/Sao_Paulo"). |
| `opts.DateFrom` | `string` | Não | Data inicial no formato YYYY-MM-DD. |
| `opts.DateTo` | `string` | Não | Data final no formato YYYY-MM-DD. |
| `opts.TimeUnit` | `string` | Não | Unidade de agregação ("Y", "m", "W", "d" ou "H"). |

**Retorno:** `(DashboardWidgetDataResponse, *Response, error)`. DashboardWidgetDataResponse com payload bruto Data, cache e tempo de execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Cached` | `bool` | Indica se o resultado veio do cache de widgets do Mautic. |
| `ExecutionTime` | `float64` | Tempo gasto pelo servidor na consulta em segundos. |
| `Success` | `bool` | Confirma se a consulta do widget teve sucesso. |
| `Data` | `json.RawMessage` | Payload JSON bruto com séries ou linhas do widget. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
data, _, err := client.Dashboard.GetWidgetData(ctx, "created.leads.in.time", mautic.DashboardWidgetOptions{
	Timezone: "America/Sao_Paulo",
	DateFrom: "2026-01-01",
	DateTo:   "2026-01-31",
	TimeUnit: "d",
})
if err != nil {
	return err
}
fmt.Println(data.Success)
```

### Dashboard.ListWidgets

Lista todos os tipos de widgets estatísticos disponíveis no painel da instância.

**Quando usar:** Descubra as chaves válidas para consultar em Dashboard.GetWidgetData.

**Rota da API:** `GET /api/data`

```go
func (s *DashboardService) ListWidgets(ctx context.Context) (DashboardWidgetTypesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(DashboardWidgetTypesResponse, *Response, error)`. DashboardWidgetTypesResponse com o mapa de grupos e chaves.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Types` | `json.RawMessage` | Mapa JSON relacionando grupos de widgets às suas chaves e rótulos. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
types, _, err := client.Dashboard.ListWidgets(ctx)
if err != nil {
	return err
}
fmt.Println(len(types.Types))
```

