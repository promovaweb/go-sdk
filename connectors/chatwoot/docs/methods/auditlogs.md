# AuditLogs (Chatwoot SDK para Go)

Lista registros de auditoria das ações realizadas na conta.

### AuditLogs.All

Percorre automaticamente todas as páginas de registros de auditoria da conta que correspondem aos filtros informados.

**Quando usar:** Em rotinas de conformidade ou exportação histórica que precisam varrer todo o rastro de alterações da conta sem paginar à mão.

**Rota da API:** Iterador local de paginação que chama AuditLogs.List repetidamente até esgotar as páginas; não corresponde a um endpoint HTTP próprio.

```go
func (s *AuditLogsService) All(ctx context.Context, accountID int64, opts AuditLogListOptions) iter.Seq2[AuditLog, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.Query` | `string` | Não | Texto de busca livre para filtrar os registros de auditoria. |
| `opts.Types` | `string` | Não | Lista de tipos de recursos auditados separados por vírgula para restringir a consulta. |
| `opts.Since` | `int64` | Não | Data e hora inicial do filtro em formato timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Data e hora final do filtro em formato timestamp Unix (segundos). |
| `opts.Sort` | `string` | Não | Ordem enviada à API para organizar os registros de auditoria retornados. |

**Retorno:** `iter.Seq2[AuditLog, error]`. Devolve um iterador Go (iter.Seq2[AuditLog, error]) que entrega cada registro de auditoria ou o primeiro erro encontrado.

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
for entry, err := range client.AuditLogs.All(ctx, 1, chatwoot.AuditLogListOptions{Types: "Conversation"}) {
	if err != nil {
		return err
	}
	_ = entry
}
```

### AuditLogs.List

Consulta uma página de registros de auditoria da conta para acompanhar quem criou, alterou ou excluiu recursos.

**Quando usar:** Para exibir um trecho paginado do histórico de segurança em um painel interno com filtros por período ou tipo de recurso.

**Rota da API:** `GET /api/v1/accounts/{account_id}/audit_logs`

```go
func (s *AuditLogsService) List(ctx context.Context, accountID int64, opts AuditLogListOptions) (Page[AuditLog], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `opts.Page` | `int` | Não | Número da página de resultados desejada, começando em 1. |
| `opts.Query` | `string` | Não | Texto de busca livre para filtrar os registros de auditoria. |
| `opts.Types` | `string` | Não | Lista de tipos de recursos auditados separados por vírgula para restringir a consulta. |
| `opts.Since` | `int64` | Não | Data e hora inicial do filtro em formato timestamp Unix (segundos). |
| `opts.Until` | `int64` | Não | Data e hora final do filtro em formato timestamp Unix (segundos). |
| `opts.Sort` | `string` | Não | Ordem enviada à API para organizar os registros de auditoria retornados. |

**Retorno:** `(Page[AuditLog], *Response, error)`. Devolve uma página em Page[AuditLog] com itens e total de registros, os metadados da resposta HTTP e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de recursos retornados nesta página. |
| `Page` | `int` | Número desta página na listagem, começando em 1. |
| `TotalCount` | `int` | Quantidade total de registros que atendem à consulta segundo o servidor, quando disponível. |
| `HasMore` | `bool` | Indica se pode existir outra página de resultados depois desta. |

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
page, _, err := client.AuditLogs.List(ctx, 1, chatwoot.AuditLogListOptions{
	Page:  1,
	Types: "AccountUser",
})
if err != nil {
	return err
}
_ = page
```

