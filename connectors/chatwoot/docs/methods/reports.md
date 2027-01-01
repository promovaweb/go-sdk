# Reports (Chatwoot SDK para Go)

Consulta métricas, resumos, séries temporais e desempenho de agentes, caixas, equipes e etiquetas.

### Reports.AgentSummary

Consulta o resumo de estatísticas de conversas (total, resolvidas e tempos médios de resposta e resolução) agrupado por agente.

**Quando usar:** Para comparar volume de atendimentos e tempos médios entre operadores em um período fechado.

**Rota da API:** `GET /api/v2/accounts/{account_id}/summary_reports/agent`

```go
func (s *ReportsService) AgentSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `([]EntitySummaryReport, *Response, error)`. Devolve a lista de resumos estatísticos por agente, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do agente, caixa de entrada ou equipe analisada. |
| `ConversationsCount` | `int` | Quantidade total de conversas registradas para a entidade no período. |
| `ResolvedConversationsCount` | `int` | Quantidade de conversas marcadas como resolvidas no período. |
| `AvgFirstResponseTime` | `*float64` | Tempo médio da primeira resposta em segundos, ou nulo quando não há dados suficientes no período. |
| `AvgReplyTime` | `*float64` | Tempo médio entre respostas em segundos, ou nulo quando não há dados disponíveis. |
| `AvgResolutionTime` | `*float64` | Tempo médio até a resolução da conversa em segundos, ou nulo quando não há dados disponíveis. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
summary, _, err := client.Reports.AgentSummary(ctx, 1, chatwoot.ReportQueryOptions{
	Since: 1700000000,
	Until: 1702592000,
})
if err != nil {
	return err
}
_ = summary
```

### Reports.ChannelSummary

Consulta o resumo de estatísticas de conversas agrupado por tipo de canal da conta.

**Quando usar:** Para avaliar quais tipos de canal concentram mais demanda ou levam mais tempo de resolução na operação.

**Rota da API:** `GET /api/v2/accounts/{account_id}/summary_reports/channel`

```go
func (s *ReportsService) ChannelSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `(json.RawMessage, *Response, error)`. Devolve o payload JSON bruto com os totais por canal, a resposta HTTP e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
raw, _, err := client.Reports.ChannelSummary(ctx, 1, chatwoot.ReportQueryOptions{
	Since: 1700000000,
	Until: 1702592000,
})
if err != nil {
	return err
}
_ = raw
```

### Reports.ConversationMetrics

Consulta os indicadores em tempo real de conversas abertas, não atendidas e sem responsável na conta, ou por agente quando o tipo informado for agent.

**Quando usar:** Para alimentar painéis de monitoramento ao vivo com a fila atual de conversas abertas e sem responsável.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports/conversations`

```go
func (s *ReportsService) ConversationMetrics(ctx context.Context, accountID int64, opts ReportQueryOptions) (ConversationMetrics, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `(ConversationMetrics, *Response, error)`. Devolve os contadores ao vivo da conta ou por agente, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Open` | `int` | Quantidade atual de conversas abertas na conta. |
| `Unattended` | `int` | Quantidade atual de conversas que ainda não receberam atendimento. |
| `Unassigned` | `int` | Quantidade atual de conversas sem nenhum agente atribuído. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
metrics, _, err := client.Reports.ConversationMetrics(ctx, 1, chatwoot.ReportQueryOptions{
	Type: "account",
})
if err != nil {
	return err
}
_ = metrics
```

### Reports.DownloadConversationsSummary

Baixa o resumo agregado de conversas em formato CSV diretamente em streaming para um escritor Go, sem carregar o arquivo inteiro na memória.

**Quando usar:** Ao exportar o consolidado de conversas em CSV para planilhas ou pipelines de BI sem estourar a memória.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports/conversations_summary`

```go
func (s *ReportsService) DownloadConversationsSummary(ctx context.Context, accountID int64, opts ReportQueryOptions, dst io.Writer, dlOpts ...DownloadOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |
| `dst` | `io.Writer` | Sim | Destino Go (io.Writer) onde os bytes do relatório CSV são gravados à medida que chegam. |
| `dlOpts.MaxBytes` | `int64` | Não | Limite máximo de bytes permitido para este download; quando zero ou menor, o SDK aplica o limite padrão configurado no cliente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP do download e um erro se a transferência falhar ou ultrapassar o limite de bytes.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
var buf bytes.Buffer
_, err := client.Reports.DownloadConversationsSummary(ctx, 1, chatwoot.ReportQueryOptions{
	Type:  "account",
	Since: 1700000000,
	Until: 1702592000,
}, &buf)
if err != nil {
	return err
}
```

### Reports.FirstResponseTimeDistribution

Consulta a distribuição do tempo da primeira resposta separada por canal de atendimento.

**Quando usar:** Para analisar em quais faixas de tempo a equipe costuma responder pela primeira vez em cada canal.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports/first_response_time_distribution`

```go
func (s *ReportsService) FirstResponseTimeDistribution(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `(json.RawMessage, *Response, error)`. Devolve o payload JSON bruto com a distribuição dos tempos de primeira resposta, a resposta HTTP e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
raw, _, err := client.Reports.FirstResponseTimeDistribution(ctx, 1, chatwoot.ReportQueryOptions{
	Since: 1700000000,
	Until: 1702592000,
})
if err != nil {
	return err
}
_ = raw
```

### Reports.Get

Consulta pontos de série temporal de relatórios analíticos v2 da conta para montar gráficos de evolução por período.

**Quando usar:** Ao desenhar gráficos de evolução diária, semanal ou mensal de uma métrica específica no seu dashboard.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports`

```go
func (s *ReportsService) Get(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]ReportPoint, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `([]ReportPoint, *Response, error)`. Devolve a lista de pontos com valor e carimbo de data/hora, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `json.RawMessage` | Valor bruto em JSON da métrica medida neste intervalo de tempo. |
| `Timestamp` | `Timestamp` | Data e hora de início do intervalo deste ponto no relatório. |
| `Count` | `int` | Quantidade de eventos usados para calcular médias neste intervalo, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
points, _, err := client.Reports.Get(ctx, 1, chatwoot.ReportQueryOptions{
	Metric:  "conversations_count",
	Type:    "account",
	Since:   1700000000,
	Until:   1702592000,
	GroupBy: "day",
})
if err != nil {
	return err
}
_ = points
```

### Reports.InboxLabelMatrix

Consulta a matriz que cruza caixas de entrada e etiquetas, mostrando quantas conversas existem em cada combinação.

**Quando usar:** Para identificar quais motivos de contato (etiquetas) ocorrem com mais frequência em cada caixa de entrada.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports/inbox_label_matrix`

```go
func (s *ReportsService) InboxLabelMatrix(ctx context.Context, accountID int64, opts ReportQueryOptions) (InboxLabelMatrixResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `(InboxLabelMatrixResult, *Response, error)`. Devolve as listas de caixas de entrada e etiquetas e a matriz numérica de contagens, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Inboxes` | `[]Inbox` | Lista de caixas de entrada que formam as linhas da matriz do relatório. |
| `Labels` | `[]Label` | Lista de etiquetas que formam as colunas da matriz do relatório. |
| `Matrix` | `[][]int` | Tabela numérica com a contagem de conversas em cada cruzamento, indexada por posição de caixa de entrada e posição de etiqueta. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
matrix, _, err := client.Reports.InboxLabelMatrix(ctx, 1, chatwoot.ReportQueryOptions{
	Since:    1700000000,
	Until:    1702592000,
	InboxIDs: []int64{10},
	LabelIDs: []int64{5},
})
if err != nil {
	return err
}
_ = matrix
```

### Reports.InboxSummary

Consulta o resumo de estatísticas de conversas (total, resolvidas e tempos médios) agrupado por caixa de entrada.

**Quando usar:** Para comparar o desempenho de atendimento entre caixas de entrada diferentes no mesmo intervalo de datas.

**Rota da API:** `GET /api/v2/accounts/{account_id}/summary_reports/inbox`

```go
func (s *ReportsService) InboxSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `([]EntitySummaryReport, *Response, error)`. Devolve a lista de resumos estatísticos por caixa de entrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do agente, caixa de entrada ou equipe analisada. |
| `ConversationsCount` | `int` | Quantidade total de conversas registradas para a entidade no período. |
| `ResolvedConversationsCount` | `int` | Quantidade de conversas marcadas como resolvidas no período. |
| `AvgFirstResponseTime` | `*float64` | Tempo médio da primeira resposta em segundos, ou nulo quando não há dados suficientes no período. |
| `AvgReplyTime` | `*float64` | Tempo médio entre respostas em segundos, ou nulo quando não há dados disponíveis. |
| `AvgResolutionTime` | `*float64` | Tempo médio até a resolução da conversa em segundos, ou nulo quando não há dados disponíveis. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
summary, _, err := client.Reports.InboxSummary(ctx, 1, chatwoot.ReportQueryOptions{
	Since: 1700000000,
	Until: 1702592000,
})
if err != nil {
	return err
}
_ = summary
```

### Reports.OutgoingMessagesCount

Consulta a quantidade de mensagens enviadas pela equipe agrupada pela entidade escolhida no filtro.

**Quando usar:** Para medir o volume de respostas enviadas pela operação agrupado por agente, equipe ou caixa.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports/outgoing_messages_count`

```go
func (s *ReportsService) OutgoingMessagesCount(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `(json.RawMessage, *Response, error)`. Devolve o payload JSON bruto com as contagens de mensagens enviadas, a resposta HTTP e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
raw, _, err := client.Reports.OutgoingMessagesCount(ctx, 1, chatwoot.ReportQueryOptions{
	GroupBy: "agent",
	Since:   1700000000,
	Until:   1702592000,
})
if err != nil {
	return err
}
_ = raw
```

### Reports.ReportingEvents

Lista os eventos individuais de relatório da conta (como primeira resposta e resolução) com paginação e filtros por caixa, agente e nome do evento.

**Quando usar:** Quando você precisa auditar os eventos brutos de SLA, como cada primeira resposta ou resolução registrada.

**Rota da API:** `GET /api/v1/accounts/{account_id}/reporting_events`

```go
func (s *ReportsService) ReportingEvents(ctx context.Context, accountID int64, opts ReportingEventsOptions) (ReportingEventsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Since` | `int64` | Não | Instante inicial do período filtrado em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período filtrado em timestamp Unix (segundos). |
| `opts.InboxID` | `int64` | Não | Identificador numérico opcional da caixa de entrada para restringir os eventos retornados. |
| `opts.UserID` | `int64` | Não | Identificador numérico opcional do agente para filtrar apenas eventos ligados a ele. |
| `opts.Name` | `string` | Não | Nome opcional do tipo de evento buscado (por exemplo, first_response). |
| `opts.Page` | `int` | Não | Número da página desejada, começando em 1. |

**Retorno:** `(ReportingEventsResult, *Response, error)`. Devolve a página de eventos de relatório e os metadados de paginação, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Meta` | `ReportingEventMeta` | Totais e contadores de paginação da consulta. |
| `Payload` | `[]ReportingEvent` | Lista de eventos de relatório retornados nesta página. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
events, _, err := client.Reports.ReportingEvents(ctx, 1, chatwoot.ReportingEventsOptions{
	Name: "first_response",
	Page: 1,
})
if err != nil {
	return err
}
_ = events
```

### Reports.Summary

Consulta o resumo consolidado de indicadores da conta (conversas, mensagens recebidas e enviadas, resoluções e tempos médios), incluindo o período anterior para comparação.

**Quando usar:** Para exibir cards de KPI consolidados com comparação direta frente ao período anterior.

**Rota da API:** `GET /api/v2/accounts/{account_id}/reports/summary`

```go
func (s *ReportsService) Summary(ctx context.Context, accountID int64, opts ReportQueryOptions) (ReportSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `(ReportSummary, *Response, error)`. Devolve o resumo de indicadores do período e o comparativo anterior, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AvgFirstResponseTime` | `json.RawMessage` | Tempo médio até a primeira resposta da equipe, em formato bruto JSON (texto ou número). |
| `AvgResolutionTime` | `json.RawMessage` | Tempo médio até a resolução da conversa, em formato bruto JSON (texto ou número). |
| `ConversationsCount` | `int` | Quantidade total de conversas no período consultado. |
| `IncomingMessagesCount` | `int` | Quantidade de mensagens recebidas dos clientes no período. |
| `OutgoingMessagesCount` | `int` | Quantidade de mensagens enviadas pela equipe no período. |
| `ResolutionsCount` | `int` | Quantidade de conversas marcadas como resolvidas no período. |
| `Previous` | `*ReportSummary` | Resumo equivalente do período imediatamente anterior para facilitar comparações. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
summary, _, err := client.Reports.Summary(ctx, 1, chatwoot.ReportQueryOptions{
	Type:  "account",
	Since: 1700000000,
	Until: 1702592000,
})
if err != nil {
	return err
}
_ = summary
```

### Reports.TeamSummary

Consulta o resumo de estatísticas de conversas (total, resolvidas e tempos médios) agrupado por equipe.

**Quando usar:** Para acompanhar a produtividade e os tempos médios de cada equipe da conta em relatórios gerenciais.

**Rota da API:** `GET /api/v2/accounts/{account_id}/summary_reports/team`

```go
func (s *ReportsService) TeamSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Metric` | `string` | Não | Nome da métrica consultada no relatório (por exemplo, conversations_count). |
| `opts.Type` | `string` | Não | Escopo do relatório, indicando se os dados se referem à conta inteira ou a uma entidade específica (account, agent, inbox, label ou team). |
| `opts.ID` | `string` | Não | Identificador da entidade filtrada (como agente, caixa de entrada, etiqueta ou equipe) quando o tipo do relatório não for account. |
| `opts.Since` | `int64` | Não | Instante inicial do período do relatório em timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Instante final do período do relatório em timestamp Unix (segundos). |
| `opts.GroupBy` | `string` | Não | Intervalo usado para agrupar os pontos da série temporal (por exemplo, day, week ou month). |
| `opts.BusinessHours` | `*bool` | Não | Quando verdadeiro, calcula os números considerando apenas o horário comercial configurado na conta; quando falso, considera o período corrido. |
| `opts.TimezoneOffset` | `string` | Não | Deslocamento de fuso horário do cliente em horas para alinhar os cortes de data do relatório. |
| `opts.InboxIDs` | `[]int64` | Não | Lista de identificadores numéricos das caixas de entrada usadas para filtrar relatórios por caixa de entrada, como a matriz de caixas e etiquetas. |
| `opts.LabelIDs` | `[]int64` | Não | Lista de identificadores numéricos das etiquetas usadas para filtrar relatórios por etiqueta, como a matriz de caixas e etiquetas. |
| `opts.Page` | `int` | Não | Número da página (começando em 1) para endpoints de relatório paginados. |

**Retorno:** `([]EntitySummaryReport, *Response, error)`. Devolve a lista de resumos estatísticos por equipe, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do agente, caixa de entrada ou equipe analisada. |
| `ConversationsCount` | `int` | Quantidade total de conversas registradas para a entidade no período. |
| `ResolvedConversationsCount` | `int` | Quantidade de conversas marcadas como resolvidas no período. |
| `AvgFirstResponseTime` | `*float64` | Tempo médio da primeira resposta em segundos, ou nulo quando não há dados suficientes no período. |
| `AvgReplyTime` | `*float64` | Tempo médio entre respostas em segundos, ou nulo quando não há dados disponíveis. |
| `AvgResolutionTime` | `*float64` | Tempo médio até a resolução da conversa em segundos, ou nulo quando não há dados disponíveis. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
summary, _, err := client.Reports.TeamSummary(ctx, 1, chatwoot.ReportQueryOptions{
	Since: 1700000000,
	Until: 1702592000,
})
if err != nil {
	return err
}
_ = summary
```

