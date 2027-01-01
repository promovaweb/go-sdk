# Lista de ferramentas do toolkit Google Tasks (18 ações)

Referência das 18 ferramentas do toolkit Google Tasks na Composio cobertas pelo pacote `tasks`.

- **Fonte oficial**: <https://docs.composio.dev/toolkits/googletasks>
- **Versão fixada padrão (`DefaultVersion`)**: `20261116_00`
- **Data da conferência**: 01/01/2027

| Método Go | Slug Composio | Categoria | Observação |
| --- | --- | --- | --- |
| `BatchExecute` | `GOOGLETASKS_BATCH_EXECUTE` | Lote | Escrita irreversível, sem retry |
| `BulkInsertTasks` | `GOOGLETASKS_BULK_INSERT_TASKS` | Lote | `Deprecated`, prefira `BatchExecute`; Escrita, sem retry |
| `ClearTasks` | `GOOGLETASKS_CLEAR_TASKS` | Tarefas | Exclusão definitiva, sem retry |
| `CreateTaskList` | `GOOGLETASKS_CREATE_TASK_LIST` | Listas | Escrita, sem retry |
| `DeleteTask` | `GOOGLETASKS_DELETE_TASK` | Tarefas | Exclusão definitiva, sem retry |
| `DeleteTaskList` | `GOOGLETASKS_DELETE_TASK_LIST` | Listas | Exclusão definitiva, sem retry |
| `EditTask` | `GOOGLETASKS_PATCH_TASK` | Tarefas | Escrita, sem retry |
| `EditTaskList` | `GOOGLETASKS_PATCH_TASK_LIST` | Listas | Escrita, sem retry |
| `GetTask` | `GOOGLETASKS_GET_TASK` | Tarefas | Leitura |
| `GetTaskList` | `GOOGLETASKS_GET_TASK_LIST` | Listas | Leitura |
| `InsertTask` | `GOOGLETASKS_INSERT_TASK` | Tarefas | Escrita, sem retry |
| `ListAllTasks` | `GOOGLETASKS_LIST_ALL_TASKS` | Tarefas | Leitura |
| `ListTaskLists` | `GOOGLETASKS_LIST_TASK_LISTS` | Listas | Leitura |
| `ListTasks` | `GOOGLETASKS_LIST_TASKS` | Tarefas | Leitura |
| `MoveTask` | `GOOGLETASKS_MOVE_TASK` | Tarefas | Escrita, sem retry |
| `UpdateTask` | `GOOGLETASKS_UPDATE_TASK` | Tarefas | `Deprecated`, prefira `EditTask`; Escrita, sem retry |
| `UpdateTaskFull` | `GOOGLETASKS_UPDATE_TASK_FULL` | Tarefas | Escrita, sem retry |
| `UpdateTaskList` | `GOOGLETASKS_UPDATE_TASK_LIST` | Listas | Escrita, sem retry |
