# Filters (Todoist SDK para Go)

Cria, consulta, atualiza e remove filtros salvos de busca de tarefas no Todoist.

### Filters.Delete

Remove definitivamente um filtro salvo na conta.

**Quando usar:** Indicado em rotinas de limpeza de visualizações antigas ou quando o usuário exclui um filtro personalizado no seu aplicativo. A exclusão não pode ser desfeita e não dispara repetições automáticas.

**Rota da API:** `DELETE /api/v1/filters/{filter_id}`

```go
func (s *FiltersService) Delete(ctx context.Context, filterID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `filterID` | `string` | Sim | Identificador do filtro que será excluído. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e um erro caso o filtro não possa ser apagado.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Filters.Delete(ctx, "6X4k8mNp1qR6sT9u")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

