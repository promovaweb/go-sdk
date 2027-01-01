# Limites do Google Tasks

Referência de limites operacionais documentados para o toolkit `googletasks` (versão `20261116_00`).

## Cotas e autenticação

- **Cotas por minuto e diárias**: o Google Tasks aplica cotas por minuto e por dia (`Quota Exhausted` / `rate limit exhausted`). No aplicativo gerenciado pelo Composio as cotas são compartilhadas; um aplicativo OAuth próprio no Google Cloud oferece cota dedicada.
- **Refresh tokens**: há um limite aproximado de ~50 refresh tokens ativos por conta Google.
- **Modo Testing no Google Cloud**: autorizações de apps próprios em Testing expiram em cerca de 7 dias.

## Tamanhos e paginação

- **Título de lista ou tarefa**: máximo de 1.024 caracteres.
- **Notas da tarefa (`notes`)**: texto puro (sem HTML nem Markdown), máximo de 8.192 caracteres.
- **`ListTasks` e `ListTaskLists`**: até 100 itens por página (valores acima de 100 são truncados para 100 pelo serviço).
- **`ListAllTasks`**: limite padrão de 1.000 tarefas no total (`max_tasks_total`), com indicador de truncamento refletido em `DueTasksResult.Truncated`. Por padrão, `showAssigned` é `false`, o que deixa de fora tarefas atribuídas pelo Google Docs ou Google Chat; habilite `IncludeAssigned: true` em `ListDueTasks` (ou `ShowAssigned` em `ListAllTasks`) quando precisar incluí-las.
- **`BatchExecute`**: limite típico de 1.000 sub-requisições por lote (`max_requests`); cada sub-requisição conta para as cotas da API.

## Datas e movimentação

- **Vencimento (`due`)**: o Google Tasks armazena **apenas a data** (`AAAA-MM-DD`) e descarta qualquer componente de hora. O pacote usa o tipo `Date` para enviar e ler somente a data sem virar o dia pelo fuso horário.
- **Conclusão (`completed`)**: ao contrário de `due`, o campo de conclusão preserva data e hora em RFC 3339.
- **Tarefas recorrentes**: o Google Tasks não permite mover tarefas recorrentes entre listas diferentes via `MoveTask`.

## Ações irreversíveis e sem repetição automática

Nenhuma ferramenta de escrita ou exclusão é repetida automaticamente pela base. As ações abaixo não podem ser desfeitas:

- `ClearTasks` / `ClearCompletedTasks` (apaga permanentemente todas as tarefas concluídas da lista; o atalho exige `ConfirmClear: true`).
- `DeleteTask` (exclui permanentemente uma tarefa).
- `DeleteTaskList` / `RemoveTaskList` (exclui permanentemente a lista e todas as suas tarefas; o atalho exige `ConfirmDelete: true`).
- `BatchExecute` (quando o lote contém operações de exclusão ou escrita).
