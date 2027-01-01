# Activity (Todoist SDK para Go)

Consulta o histórico de atividades e eventos ocorridos nos projetos e tarefas da conta.

### Activity.All

Percorre todos os eventos do registro de atividades que correspondem aos filtros informados, avançando automaticamente pelas páginas até o fim.

**Quando usar:** Para montar relatórios de auditoria ou sincronizar o histórico completo de ações em projetos, tarefas e seções sem controlar cursores manualmente.

**Rota da API:** Iterador de paginação que chama a listagem de atividades página por página até esgotar os resultados.

```go
func (s *ActivityService) All(ctx context.Context, opts ActivityListOptions) iter.Seq2[ActivityEvent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ObjectType` | `string` | Não | Tipo de recurso filtrado, como project, item, note ou section, aceitando negação com ponto de exclamação. |
| `opts.ObjectID` | `string` | Não | Limita os resultados aos eventos que afetaram este identificador de recurso. |
| `opts.ParentProjectID` | `string` | Não | Exibe somente atividades vinculadas ao projeto pai informado. |
| `opts.ParentItemID` | `string` | Não | Restringe a busca a eventos cujo item pai seja a tarefa identificada por este valor. |
| `opts.IncludeParentObject` | `*bool` | Não | Agrega eventos do objeto pai correspondente quando definido como verdadeiro. |
| `opts.IncludeChildObjects` | `*bool` | Não | Traz também eventos ocorridos em objetos filhos quando marcado como verdadeiro. |
| `opts.InitiatorID` | `string` | Não | Restringe o histórico às ações disparadas pelo usuário com este identificador. |
| `opts.InitiatorIDNull` | `*bool` | Não | Quando verdadeiro, filtra apenas eventos registrados sem usuário iniciador associado. |
| `opts.EventType` | `string` | Não | Seleciona apenas registros que correspondam ao tipo de evento informado, como criação ou conclusão. |
| `opts.EnsureLastState` | `*bool` | Não | Garante o retorno dos metadados do estado mais recente do item quando definido como verdadeiro. |
| `opts.ObjectEventTypes` | `string` | Não | Filtra por combinações no formato objeto:evento para buscar ocorrências específicas. |
| `opts.WorkspaceID` | `string` | Não | Identificador do workspace a consultar, ou a string "null" para listar apenas eventos pessoais. |
| `opts.AnnotateNotes` | `*bool` | Não | Quando verdadeiro, acrescenta detalhes extras nos eventos ligados a comentários. |
| `opts.AnnotateParents` | `*bool` | Não | Quando verdadeiro, inclui informações resumidas dos objetos pai em cada evento retornado. |
| `opts.DateFrom` | `string` | Não | Limite inicial inclusivo de data e hora para restringir os eventos consultados. |
| `opts.DateTo` | `string` | Não | Limite final inclusivo de data e hora para encerrar o intervalo da consulta. |

**Retorno:** `iter.Seq2[ActivityEvent, error]`. Sequência iterável que entrega cada evento de atividade encontrado ou um erro caso alguma página falhe ou repita o cursor.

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
for ev, err := range client.Activity.All(ctx, todoist.ActivityListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	ObjectType:  "item",
	EventType:   "completed",
	DateFrom:    "2026-01-01T00:00:00Z",
}) {
	if err != nil {
		return err
	}
	fmt.Println(ev.EventDate, ev.ObjectType, ev.ObjectID)
}
```

### Activity.List

Busca uma única página do registro de atividades da conta, com filtros por tipo de objeto, ação, período, autor e espaço de trabalho.

**Quando usar:** Para exibir um histórico paginado sob demanda na interface ou retomar a leitura a partir de um cursor salvo anteriormente.

**Rota da API:** `GET /api/v1/activities`

```go
func (s *ActivityService) List(ctx context.Context, opts ActivityListOptions) (Page[ActivityEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.ObjectType` | `string` | Não | Tipo de recurso filtrado, como project, item, note ou section, aceitando negação com ponto de exclamação. |
| `opts.ObjectID` | `string` | Não | Limita os resultados aos eventos que afetaram este identificador de recurso. |
| `opts.ParentProjectID` | `string` | Não | Exibe somente atividades vinculadas ao projeto pai informado. |
| `opts.ParentItemID` | `string` | Não | Restringe a busca a eventos cujo item pai seja a tarefa identificada por este valor. |
| `opts.IncludeParentObject` | `*bool` | Não | Agrega eventos do objeto pai correspondente quando definido como verdadeiro. |
| `opts.IncludeChildObjects` | `*bool` | Não | Traz também eventos ocorridos em objetos filhos quando marcado como verdadeiro. |
| `opts.InitiatorID` | `string` | Não | Restringe o histórico às ações disparadas pelo usuário com este identificador. |
| `opts.InitiatorIDNull` | `*bool` | Não | Quando verdadeiro, filtra apenas eventos registrados sem usuário iniciador associado. |
| `opts.EventType` | `string` | Não | Seleciona apenas registros que correspondam ao tipo de evento informado, como criação ou conclusão. |
| `opts.EnsureLastState` | `*bool` | Não | Garante o retorno dos metadados do estado mais recente do item quando definido como verdadeiro. |
| `opts.ObjectEventTypes` | `string` | Não | Filtra por combinações no formato objeto:evento para buscar ocorrências específicas. |
| `opts.WorkspaceID` | `string` | Não | Identificador do workspace a consultar, ou a string "null" para listar apenas eventos pessoais. |
| `opts.AnnotateNotes` | `*bool` | Não | Quando verdadeiro, acrescenta detalhes extras nos eventos ligados a comentários. |
| `opts.AnnotateParents` | `*bool` | Não | Quando verdadeiro, inclui informações resumidas dos objetos pai em cada evento retornado. |
| `opts.DateFrom` | `string` | Não | Limite inicial inclusivo de data e hora para restringir os eventos consultados. |
| `opts.DateTo` | `string` | Não | Limite final inclusivo de data e hora para encerrar o intervalo da consulta. |

**Retorno:** `(Page[ActivityEvent], *Response, error)`. Página com a lista de eventos de atividade e o cursor para a próxima página, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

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
page, _, err := client.Activity.List(ctx, todoist.ActivityListOptions{
	ListOptions: todoist.ListOptions{Limit: 25},
	ObjectType:  "project",
	EventType:   "added",
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

