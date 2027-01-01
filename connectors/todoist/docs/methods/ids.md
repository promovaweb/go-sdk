# IDs (Todoist SDK para Go)

Converte identificadores antigos da API REST v2 para os novos identificadores da API v1.

### IDs.Mappings

Converte identificadores numéricos antigos para o formato atual da primeira versão da interface de programação.

**Quando usar:** Indispensável durante migrações de bancos locais ou integrações antigas que ainda guardam números de projetos, seções, tarefas, comentários ou lembretes. Cada consulta aceita até cem identificadores por vez.

**Rota da API:** `GET /api/v1/id_mappings/{obj_name}/{obj_ids}`

```go
func (s *IDsService) Mappings(ctx context.Context, objName IDMappingObject, objIDs []string) ([]IDMapping, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `objName` | `IDMappingObject` | Sim | Categoria dos recursos informados, como projetos, seções, tarefas, comentários ou lembretes. |
| `objIDs` | `[]string` | Sim | Lista com de um a cem identificadores numéricos legados para tradução. |

**Retorno:** `([]IDMapping, *Response, error)`. Lista com o pareamento entre cada identificador antigo e o novo código, os metadados da resposta HTTP e um erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `OldID` | `string` | Código numérico legado usado nas versões anteriores da API, quando encontrado. |
| `NewID` | `string` | Novo código opaco em base32 adotado pela API v1, quando encontrado. |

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
mappings, _, err := client.IDs.Mappings(ctx, todoist.IDMappingObjectTasks, []string{"2995104339", "2995104340"})
if err != nil {
	return err
}
for _, m := range mappings {
	fmt.Println(m.OldID, m.NewID)
}
```

