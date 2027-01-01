# Exemplos do Google Tarefas SDK para Go

Cinco programas curtos, prontos para executar com a sua conta conectada no Composio.

## Variáveis de ambiente

Defina as credenciais antes de rodar qualquer exemplo:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID="ca_..."
```

Os exemplos que escrevem ou apagam dados exigem confirmação explícita:

```bash
export COMPOSIO_CONFIRM_WRITE=yes
```

## Lista de exemplos

| Exemplo | O que faz | Escreve na conta? |
| --- | --- | --- |
| [`01-daily-briefing`](./01-daily-briefing/main.go) | Separa tarefas pendentes de hoje e atrasadas em todas as listas com `ListDueTasks`. | Não |
| [`02-onboarding-batch`](./02-onboarding-batch/main.go) | Cria um checklist de onboarding em lote usando `BatchExecute`. | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) |
| [`03-subtasks-hierarchy`](./03-subtasks-hierarchy/main.go) | Cria tarefa mãe com subtarefas filhas e prazos sem hora via `CreateTask`. | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) |
| [`04-weekly-cleanup`](./04-weekly-cleanup/main.go) | Move tarefa pendente entre listas (`MoveTaskToList`) e limpa concluídas (`ClearCompletedTasks`). | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) |
| [`05-recent-tasks-sync`](./05-recent-tasks-sync/main.go) | Consulta tarefas alteradas nas últimas 24h com `ListTasks` (`UpdatedMin`), útil em fluxos com `GOOGLETASKS_NEW_TASK_CREATED_TRIGGER`. | Não |

## Como rodar

```bash
go run ./examples/01-daily-briefing
```

Para os exemplos de escrita:

```bash
COMPOSIO_CONFIRM_WRITE=yes GOOGLETASKS_TASKLIST_ID="@default" go run ./examples/03-subtasks-hierarchy
```

Para a faxina semanal (`04-weekly-cleanup`), informe também as listas e a tarefa:

```bash
COMPOSIO_CONFIRM_WRITE=yes \
  GOOGLETASKS_SOURCE_LIST_ID="lista_origem" \
  GOOGLETASKS_DEST_LIST_ID="lista_destino" \
  GOOGLETASKS_TASK_ID="tarefa_id" \
  go run ./examples/04-weekly-cleanup
```
