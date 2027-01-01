# AuditLogs (ClickUp SDK para Go)

Consulta registros de auditoria das atividades executadas no workspace corporativo.

### AuditLogs.Query

Consulta eventos de auditoria do espaço de trabalho no ClickUp filtrando por usuário, tipo de evento, status e janela de tempo. Requer o plano Enterprise do ClickUp.

**Quando usar:** Use para investigar acessos, alterações de segurança ou ações administrativas em um intervalo específico para conformidade e rastreamento.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/auditlogs`

```go
func (s *AuditLogsService) Query(ctx context.Context, workspaceID string, req AuditLogsQueryRequest, opts *AuditLogsQueryOptions) (AuditLogsQueryResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Filter.UserID` | `[]string` | Não | Identificadores dos usuários cujos eventos devem ser retornados. |
| `req.Filter.EventType` | `[]string` | Não | Tipos de evento de auditoria a incluir no resultado. |
| `req.Filter.EventStatus` | `[]string` | Não | Estados de evento que devem ser incluídos no resultado. |
| `req.Filter.StartTime` | `*int64` | Não | Retorna apenas eventos iniciados a partir deste instante, em milissegundos desde a época Unix. |
| `req.Filter.EndTime` | `*int64` | Não | Retorna apenas eventos iniciados até este instante, em milissegundos desde a época Unix. |
| `req.Applicability` | `*string` | Não | Categoria de registros de auditoria a consultar, normalmente eventos de autenticação e segurança. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de eventos de auditoria. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de eventos retornados por página. |

**Retorno:** `(AuditLogsQueryResponse, *Response, error)`. Uma página de eventos de auditoria contendo ator, horário, tipo, status, recurso afetado e cursor para a página seguinte, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para buscar a próxima página de eventos, ou vazio ao concluir. |
| `Data` | `[]AuditLogsQueryResponseDataItem` | Lista de eventos de auditoria encontrados na página atual. |

**Erros para tratar:**

- `ErrBadRequest`: Os filtros ou o intervalo de tempo enviados são inválidos. Revise as datas em milissegundos e os valores do filtro.
- `ErrForbidden`: O espaço de trabalho não está no plano Enterprise ou a conta não tem permissão para consultar logs de auditoria.
- `ErrNotFound`: O espaço de trabalho informado não foi encontrado.
- `ErrRateLimited`: A cota de chamadas foi atingida. Aguarde antes de consultar a próxima página.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
app := "auth-and-security"
limit := int64(50)
res, _, err := client.AuditLogs.Query(ctx, "90123456", clickup.AuditLogsQueryRequest{
	Applicability: &app,
	Filter: clickup.AuditLogsQueryRequestFilter{
		EventStatus: []string{"success"},
	},
}, &clickup.AuditLogsQueryOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

