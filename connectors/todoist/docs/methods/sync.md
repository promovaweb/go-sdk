# Sync (Todoist SDK para Go)

Executa sincronização incremental e lotes atômicos de comandos na API Sync v1 do Todoist.

### Sync.Do

Executa leituras completas ou incrementais de recursos e envia lotes de até cem comandos na API de sincronização.

**Quando usar:** Indicado para manter o estado local sincronizado por token ou aplicar várias escritas relacionadas em uma única chamada idempotente.

**Rota da API:** `POST /api/v1/sync`

```go
func (s *SyncService) Do(ctx context.Context, req SyncRequest) (SyncResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.SyncToken` | `string` | Não | Cursor da sincronização anterior, asterisco para leitura completa ou vazio para lotes somente de escrita. |
| `req.ResourceTypes` | `[]string` | Não | Tipos de recurso solicitados para leitura, como all, projects, items, sections, labels ou filters. |
| `req.Commands.Type` | `string` | Sim | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `req.Commands.UUID` | `string` | Sim | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `req.Commands.TempID` | `string` | Não | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `req.Commands.Args` | `map[string]any` | Sim | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Retorno:** `(SyncResponse, *Response, error)`. A resposta de sincronização com o novo token, os recursos solicitados, o mapa de identificadores temporários e o estado de cada comando, além da resposta HTTP e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SyncToken` | `string` | Novo cursor incremental que deve ser guardado para a próxima sincronização. |
| `FullSync` | `bool` | Confirma se os dados representam uma cópia completa do estado da conta. |
| `TempIDMapping` | `map[string]string` | Relação entre cada identificador temporário enviado e o código definitivo criado pelo servidor. |
| `SyncStatus` | `map[string]json.RawMessage` | Mapa do UUID de cada comando enviado para ok ou para o objeto JSON do erro. |
| `Projects` | `[]Project` | Projetos retornados quando requisitados. |
| `Items` | `[]Task` | Tarefas sincronizadas incluídas na resposta. |
| `Sections` | `[]Section` | Seções de projetos devolvidas na consulta. |
| `Labels` | `[]Label` | Etiquetas retornadas nesta sincronização. |
| `Filters` | `[]Filter` | Filtros salvos retornados quando incluídos na consulta. |
| `Notes` | `[]Comment` | Comentários de tarefas devolvidos pela chamada. |
| `ProjectNotes` | `[]Comment` | Comentários de projetos incluídos na resposta. |
| `Reminders` | `[]Reminder` | Lembretes de horário sincronizados. |
| `Folders` | `[]Folder` | Pastas de workspace devolvidas quando solicitadas. |
| `Workspaces` | `[]Workspace` | Espaços de equipe retornados na resposta. |
| `User` | `*User` | Perfil do usuário autenticado quando solicitado na sincronização. |

**Erros para tratar:**

- `ErrSyncPartialFailure`: Retornado quando o servidor responde com sucesso HTTP, mas um ou mais comandos do lote falham individualmente no estado de sincronização.
- `ErrBadRequest`: Retornado quando o servidor rejeita parâmetros malformados, tipos de recurso inválidos ou argumentos incorretos.
- `ErrUnauthorized`: Retornado quando o token de autenticação está ausente, expirado ou inválido.
- `ErrRateLimited`: Retornado quando o limite de requisições da conta é atingido.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncItemAdd(map[string]any{
	"content":    "Revisar cronograma de lançamento",
	"project_id": "6c8g9h2k4m",
})
if err != nil {
	return err
}
syncResp, _, err := client.Sync.Do(ctx, todoist.SyncRequest{
	SyncToken:     "*",
	ResourceTypes: []string{"projects", "items"},
	Commands:      []todoist.SyncCommand{cmd},
})
if err != nil {
	if errors.Is(err, todoist.ErrSyncPartialFailure) {
		fmt.Println("Falha parcial no lote:", err)
	}
	return err
}
realID, _ := syncResp.ResolveTempID(cmd.TempID)
fmt.Println("Token:", syncResp.SyncToken, "Tarefa criada:", realID)
```

