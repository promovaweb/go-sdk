# Primeiros passos

Este pacote acessa o Google Tarefas através da [Composio](https://composio.dev). Você precisa de uma conta Composio, uma chave de API (`COMPOSIO_API_KEY`) e uma conta Google Tasks conectada.

## 1. Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-tasks@latest
```

## 2. Criar o cliente

Para um projeto que usa apenas Google Tarefas:

```go
client, err := tasks.NewClientFromEnv()
```

Para reutilizar a mesma conexão Composio em vários pacotes (por exemplo, Gmail, Agenda e Tarefas):

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
client, err := tasks.NewClient(
	base,
	tasks.WithConnectedAccountID("ca_sua_conta"),
)
```

## 3. Datas de vencimento sem hora (`Date`)

O Google Tarefas armazena **apenas a data** do vencimento (`AAAA-MM-DD`) e descarta qualquer horário. Para impedir que uma conversão para UTC mude o dia próximo à meia-noite e para nunca devolver um horário inventado, o pacote usa o tipo `Date`:

- `tasks.NewDate(2027, time.January, 15)` cria e valida uma data do calendário gregoriano.
- `tasks.DateFromTime(time.Now())` extrai ano, mês e dia no fuso local do `time.Time`, sem converter para UTC.
- `tasks.ParseDate("2027-01-15T00:00:00.000Z")` lê somente a parte `AAAA-MM-DD` da resposta.

Já o campo `CompletedAt` (momento em que a tarefa foi concluída) preserva a hora real no Google Tarefas e é exposto como `*time.Time`.

## 4. Atalhos principais

- `CreateTask`: cria uma tarefa (e, opcionalmente, subtarefas filhas) preservando `Title` e `Notes` exatamente como informados, sem `TrimSpace`. Valida tudo antes da primeira chamada. Se falhar no meio das subtarefas, devolve a tarefa mãe, as subtarefas já criadas, `LogIDs` e `Raws` de todas as chamadas junto com o erro.
- `ListDueTasks`: lista tarefas pendentes (enviando `showCompleted: false` explícito e `dueMax` no fim da data de referência para não gastar cota nem o limite de 1.000 tarefas com prazos futuros, garantindo que tarefas do próprio dia entrem) e separa `Today` e `Overdue`. Com `TaskListID` vazio, consulta todas as listas via `ListAllTasks`, levando o aviso de corte para `Truncated` e preservando `TaskListID` e `TaskListTitle` em cada tarefa para permitir concluir ou mover depois. Use `IncludeAssigned: true` para incluir tarefas atribuídas pelo Google Docs ou Google Chat (que ficam de fora por padrão). Com `TaskListID` preenchido, pagina `ListTasks` até `MaxPages` (padrão 50), devolve `LogIDs` e `Raws` de todas as páginas e interrompe com `ErrRepeatedPageToken` se o cursor se repetir. Opções que não existem na ação escolhida (`IncludeAssigned`/`MaxTasksTotal` com `TaskListID` preenchido, ou `MaxPages`/`PageSize` com `TaskListID` vazio) são recusadas antes do envio.
- `CompleteTask` e `ReopenTask`: concluem (`completed`) ou reabrem (`needsAction`) uma tarefa via `EditTask`, sem repetição automática.
- `MoveTaskToList`: move uma tarefa entre listas usando `GOOGLETASKS_MOVE_TASK` (`destinationTasklist`). Pela especificação oficial do Google Tarefas, tarefas recorrentes não podem ser movidas entre listas.
- `ClearCompletedTasks` e `RemoveTaskList`: ações irreversíveis que exigem `ConfirmClear: true` e `ConfirmDelete: true`, respectivamente; sem isso retornam `ErrConfirmationRequired` antes de chamar a API.

## 5. Próximos passos

- [Conectar conta no Composio](connect-account.md)
- [Lista completa das 18 ferramentas](tools.md)
- [Exemplos executáveis](../examples/README.md)
