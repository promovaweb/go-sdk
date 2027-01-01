# Ferramentas do servidor MCP do Google Tarefas

Referência das ferramentas do servidor MCP do Google Tarefas pelo Composio, com leitura segura por padrão e grupos isolados sob confirmação humana.

## Grupos

| Grupo | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- |
| `accounts` | Sim | Ativo por padrão no perfil somente leitura. | Consulta as contas Google Tarefas cadastradas para o usuário autenticado. |
| `lists` | Sim | Ativo por padrão no perfil somente leitura. | Leitura de listas de tarefas e metadados no perfil padrão somente leitura. |
| `tasks` | Sim | Ativo por padrão no perfil somente leitura. | Leitura de tarefas, pendências e atrasadas em America/Sao_Paulo no perfil padrão somente leitura. |
| `permanent_delete` | Não | Desligado por padrão; habilite com `tasksmcp.WithPermanentDelete()`, `sdkmcp.AllowDelete()` e `sdkmcp.WithGroups("permanent_delete")`. | Grupo isolado desligado por padrão (ativado com WithPermanentDelete()) para exclusão irreversível de tarefas e listas sob confirmação humana. |
| `tasks_write` | Não | Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`. | Grupo isolado desligado por padrão (ativado com WithTasksWrite()) para criar, editar, concluir, reabrir, mover, gerenciar listas e ocultar concluídas sob confirmação humana. |

## Sumário

### `accounts` (perfil padrão)

- [`tasks_list_accounts`](#tasks_list_accounts): Lista as contas Google Tarefas cadastradas para o usuário autenticado.

### `lists` (perfil padrão)

- [`tasks_get_task_list`](#tasks_get_task_list): Lê os detalhes de uma lista de tarefas pelo ID.
- [`tasks_list_task_lists`](#tasks_list_task_lists): Lista as listas de tarefas da conta Google Tarefas.

### `tasks` (perfil padrão)

- [`tasks_get_task`](#tasks_get_task): Lê os detalhes completos de uma tarefa pelo ID.
- [`tasks_list_overdue_tasks`](#tasks_list_overdue_tasks): Lista tarefas pendentes com prazo anterior à data de referência em America/Sao_Paulo.
- [`tasks_list_pending_tasks`](#tasks_list_pending_tasks): Lista as tarefas pendentes (não concluídas) de uma lista.
- [`tasks_list_tasks`](#tasks_list_tasks): Lista tarefas de uma lista específica com filtros opcionais de data e conclusão.

### `permanent_delete`

- [`tasks_delete_task`](#tasks_delete_task): Exclui permanentemente uma tarefa (e suas subtarefas) do Google Tarefas.
- [`tasks_delete_task_list`](#tasks_delete_task_list): Exclui permanentemente uma lista de tarefas não padrão e todas as tarefas nela contidas.

### `tasks_write`

- [`tasks_clear_completed_tasks`](#tasks_clear_completed_tasks): Oculta as tarefas concluídas da visualização padrão de uma lista (sem apagá-las definitivamente).
- [`tasks_complete_task`](#tasks_complete_task): Marca uma tarefa aberta como concluída, informando o efeito sobre subtarefas.
- [`tasks_create_task`](#tasks_create_task): Cria uma nova tarefa (ou subtarefa) em uma lista do Google Tarefas.
- [`tasks_create_task_list`](#tasks_create_task_list): Cria uma nova lista de tarefas na conta.
- [`tasks_move_task`](#tasks_move_task): Move uma tarefa para outra lista ou altera seu pai/irmão anterior.
- [`tasks_rename_task_list`](#tasks_rename_task_list): Renomeia uma lista de tarefas existente mostrando título anterior e novo.
- [`tasks_reopen_task`](#tasks_reopen_task): Reabre uma tarefa concluída para o status needsAction.
- [`tasks_update_task`](#tasks_update_task): Edita título, notas ou data de vencimento de uma tarefa existente mostrando antes e depois.

## Ferramentas

### `tasks_list_accounts`

Lista as contas Google Tarefas cadastradas para o usuário autenticado.

**Exemplo de pedido:** "Quais contas do Google Tarefas estão cadastradas?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas com apelido e rótulo legível.

### `tasks_get_task_list`

Lê os detalhes de uma lista de tarefas pelo ID.

**Exemplo de pedido:** "Mostre os detalhes da lista principal do Google Tarefas."

- **Grupo:** `lists`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetTaskList`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_list_id` | `string` | Sim | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Metadados da lista de tarefas com ID verificado e título em Untrusted.

### `tasks_list_task_lists`

Lista as listas de tarefas da conta Google Tarefas.

**Exemplo de pedido:** "Liste minhas listas de tarefas no Google Tarefas."

- **Grupo:** `lists`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListTaskLists`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 100). (ex.: `20`) |
| `page_token` | `string` | Não | Cursor de paginação retornado pela chamada anterior. (ex.: `page_2`) |

#### Retorno

Página de listas de tarefas (títulos em Untrusted), cursor next_page_token e indicador complete.

### `tasks_get_task`

Lê os detalhes completos de uma tarefa pelo ID.

**Exemplo de pedido:** "Mostre as notas e o prazo da tarefa task_open."

- **Grupo:** `tasks`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetTask`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_id` | `string` | Sim | Identificador da tarefa no Google Tarefas. (ex.: `task_open`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Dados da tarefa com ID conferido e conteúdo externo em Untrusted.

### `tasks_list_overdue_tasks`

Lista tarefas pendentes com prazo anterior à data de referência em America/Sao_Paulo.

**Exemplo de pedido:** "Quais tarefas estão atrasadas hoje?"

- **Grupo:** `tasks`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListTasks`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 100). (ex.: `20`) |
| `reference_date` | `string` | Não | Data de referência no formato AAAA-MM-DD para cálculo de atraso (padrão: hoje em America/Sao_Paulo). (ex.: `2027-02-15`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Tarefas atrasadas, reference_date usada, timezone America/Sao_Paulo e indicador complete.

### `tasks_list_pending_tasks`

Lista as tarefas pendentes (não concluídas) de uma lista.

**Exemplo de pedido:** "Quais tarefas ainda estão pendentes na minha lista principal?"

- **Grupo:** `tasks`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListTasks`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 100). (ex.: `20`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Tarefas pendentes limitadas ao limite pedido e indicador complete.

### `tasks_list_tasks`

Lista tarefas de uma lista específica com filtros opcionais de data e conclusão.

**Exemplo de pedido:** "Liste as tarefas da minha lista principal com prazo nesta semana."

- **Grupo:** `tasks`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListTasks`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `due_max` | `string` | Não | Data máxima de vencimento (inclusiva, formato AAAA-MM-DD). (ex.: `2027-02-28`) |
| `due_min` | `string` | Não | Data mínima de vencimento (inclusiva, formato AAAA-MM-DD). (ex.: `2027-02-01`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (1 a 100). (ex.: `20`) |
| `page_token` | `string` | Não | Cursor de paginação retornado pela chamada anterior. (ex.: `page_2`) |
| `show_completed` | `boolean` | Não | Inclui tarefas concluídas na listagem quando true. (ex.: `true`) |
| `show_hidden` | `boolean` | Não | Inclui tarefas ocultas (limpas anteriormente) quando true. (ex.: `false`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Página de tarefas (títulos e notas em Untrusted), next_page_token e indicador complete.

### `tasks_delete_task`

Exclui permanentemente uma tarefa (e suas subtarefas) do Google Tarefas.

**Exemplo de pedido:** "Apague permanentemente a tarefa task_open."

- **Grupo:** `permanent_delete`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithPermanentDelete()`, `sdkmcp.AllowDelete()` e `sdkmcp.WithGroups("permanent_delete")`.
- **Métodos do SDK:** `Client.DeleteTask`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Google Task "Enviar proposta" (task_open) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Pessoal" (list_main)
Task: "Enviar proposta" (task_open)
Status: needsAction
Due: 2027-02-10
--- BEGIN Notes (2 lines, 26 chars) ---
> Revisar valores
> Anexar PDF
--- END Notes ---
Subtasks: 0 subtasks
WARNING: Permanent deletion cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_id` | `string` | Sim | Identificador da tarefa no Google Tarefas. (ex.: `task_open`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Confirmação da exclusão definitiva da tarefa.

### `tasks_delete_task_list`

Exclui permanentemente uma lista de tarefas não padrão e todas as tarefas nela contidas.

**Exemplo de pedido:** "Exclua permanentemente a lista Trabalho."

- **Grupo:** `permanent_delete`
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithPermanentDelete()`, `sdkmcp.AllowDelete()` e `sdkmcp.WithGroups("permanent_delete")`.
- **Métodos do SDK:** `Client.DeleteTaskList`

#### Exemplo de prévia de confirmação

```text
PERMANENTLY delete Google Tasks list "Trabalho" (list_work) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Trabalho" (list_work)
Tasks lost: 4 task(s) (including 0 hidden) will be permanently deleted with this list ["Enviar proposta" (task_open), "Pagar boleto" (task_done), "Projeto Alpha" (task_parent), "Etapa anterior" (task_prev)]
Assigned tasks: unknown (Composio list_tasks does not expose showAssigned; per Google Tasks API documentation, if this list contains tasks assigned from Google Docs or Google Chat, BOTH the assigned tasks and the original tasks on those surfaces will be permanently deleted)
WARNING: Permanent deletion of the task list and all its tasks cannot be undone.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_list_id` | `string` | Sim | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Confirmação da exclusão definitiva da lista.

### `tasks_clear_completed_tasks`

Oculta as tarefas concluídas da visualização padrão de uma lista (sem apagá-las definitivamente).

**Exemplo de pedido:** "Oculte as tarefas concluídas da minha lista principal."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.ClearTasks`

#### Exemplo de prévia de confirmação

```text
Hide completed tasks in Google Tasks list "Pessoal" (list_main) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Pessoal" (list_main)
Affected tasks: 1 completed task(s) will be hidden
NOTE: Google Tasks clear only hides completed tasks (hidden=true) from the default view; it does NOT permanently delete them.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Confirmação de limpeza com permanently_deleted=false e aviso explícito de que apenas oculta.

### `tasks_complete_task`

Marca uma tarefa aberta como concluída, informando o efeito sobre subtarefas.

**Exemplo de pedido:** "Marque a tarefa task_open como concluída."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.EditTask`

#### Exemplo de prévia de confirmação

```text
Complete Google Task "Enviar proposta" (task_open) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Pessoal" (list_main)
Task: "Enviar proposta" (task_open)
Status: needsAction -> completed
Due: 2027-02-10
--- BEGIN Notes (2 lines, 26 chars) ---
> Revisar valores
> Anexar PDF
--- END Notes ---
Subtasks: 0 subtasks
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_id` | `string` | Sim | Identificador da tarefa no Google Tarefas. (ex.: `task_open`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Dados atualizados da tarefa com status completed.

### `tasks_create_task`

Cria uma nova tarefa (ou subtarefa) em uma lista do Google Tarefas.

**Exemplo de pedido:** "Crie a tarefa "Revisar contrato anual" para 2027-02-20."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.InsertTask`

#### Exemplo de prévia de confirmação

```text
Create Google Task on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Pessoal" (list_main)
Title: "Revisar contrato 2027"
Notes: "Conferir cláusula de renovação"
Due: 2027-02-20
Parent task: (none)
Previous sibling: (none)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `due` | `string` | Não | Data de vencimento no formato AAAA-MM-DD (a API guarda apenas a data calendário, sem horário). (ex.: `2027-02-20`) |
| `notes` | `string` | Não | Notas ou detalhes adicionais da tarefa (até 8.192 caracteres). (ex.: `Conferir cláusula de renovação`) |
| `parent_task_id` | `string` | Não | ID da tarefa pai para criar ou mover como subtarefa. (ex.: `task_parent`) |
| `previous_task_id` | `string` | Não | ID da tarefa irmã anterior para posicionamento na mesma hierarquia. (ex.: `task_prev`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |
| `title` | `string` | Sim | Título da tarefa ou lista de tarefas (até 1.024 caracteres). (ex.: `Revisar contrato anual`) |

#### Retorno

Dados da tarefa criada com ID verificado.

### `tasks_create_task_list`

Cria uma nova lista de tarefas na conta.

**Exemplo de pedido:** "Crie uma nova lista de tarefas chamada "Projeto Q2"."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.CreateTaskList`

#### Exemplo de prévia de confirmação

```text
Create Google Tasks list on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Title: "Projeto Q2"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `title` | `string` | Sim | Título da tarefa ou lista de tarefas (até 1.024 caracteres). (ex.: `Revisar contrato anual`) |

#### Retorno

Dados da lista criada com ID verificado.

### `tasks_move_task`

Move uma tarefa para outra lista ou altera seu pai/irmão anterior.

**Exemplo de pedido:** "Mova a tarefa task_open para a lista Trabalho."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.MoveTask`

#### Exemplo de prévia de confirmação

```text
Move Google Task "Enviar proposta" (task_open) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task: "Enviar proposta" (task_open)
Task list: "Pessoal" (list_main) -> "Trabalho" (list_work)
New parent: (none)
New previous sibling: (none)
Subtasks: 0 subtasks
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `destination_task_list_id` | `string` | Não | ID da lista de destino para mover a tarefa. (ex.: `list_work`) |
| `parent_task_id` | `string` | Não | ID da tarefa pai para criar ou mover como subtarefa. (ex.: `task_parent`) |
| `previous_task_id` | `string` | Não | ID da tarefa irmã anterior para posicionamento na mesma hierarquia. (ex.: `task_prev`) |
| `task_id` | `string` | Sim | Identificador da tarefa no Google Tarefas. (ex.: `task_open`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Dados da tarefa movida e ID da lista de destino.

### `tasks_rename_task_list`

Renomeia uma lista de tarefas existente mostrando título anterior e novo.

**Exemplo de pedido:** "Renomeie a lista Trabalho para "Projetos Equipe"."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.EditTaskList`

#### Exemplo de prévia de confirmação

```text
Rename Google Tasks list "Trabalho" (list_work) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list ID: list_work
Title: "Trabalho" -> "Projetos Equipe"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_list_id` | `string` | Sim | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |
| `title` | `string` | Sim | Título da tarefa ou lista de tarefas (até 1.024 caracteres). (ex.: `Revisar contrato anual`) |

#### Retorno

Dados atualizados da lista de tarefas.

### `tasks_reopen_task`

Reabre uma tarefa concluída para o status needsAction.

**Exemplo de pedido:** "Reabra a tarefa concluída task_done."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.EditTask`

#### Exemplo de prévia de confirmação

```text
Reopen Google Task "Pagar boleto" (task_done) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Pessoal" (list_main)
Task: "Pagar boleto" (task_done)
Status: completed -> needsAction
Due: (none)
Notes: "Comprovante salvo"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `task_id` | `string` | Sim | Identificador da tarefa no Google Tarefas. (ex.: `task_open`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |

#### Retorno

Dados atualizados da tarefa com status needsAction.

### `tasks_update_task`

Edita título, notas ou data de vencimento de uma tarefa existente mostrando antes e depois.

**Exemplo de pedido:** "Atualize o título da tarefa task_open para "Enviar proposta final" com prazo 2027-02-25."

- **Grupo:** `tasks_write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** Desligado por padrão; habilite com `tasksmcp.WithTasksWrite()`, `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("tasks_write")`.
- **Métodos do SDK:** `Client.EditTask`

#### Exemplo de prévia de confirmação

```text
Update Google Task "Enviar proposta" (task_open) on "pessoal" ("Tarefas Pessoais").
Account: "pessoal" ("Tarefas Pessoais")
Task list: "Pessoal" (list_main)
Task: "Enviar proposta" (task_open)
Changes:
Title: "Enviar proposta" -> "Enviar proposta final"
Due: 2027-02-10 -> 2027-02-25
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Tarefas cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `pessoal`) |
| `due` | `string` | Não | Data de vencimento no formato AAAA-MM-DD (a API guarda apenas a data calendário, sem horário). (ex.: `2027-02-20`) |
| `notes` | `string` | Não | Notas ou detalhes adicionais da tarefa (até 8.192 caracteres). (ex.: `Conferir cláusula de renovação`) |
| `task_id` | `string` | Sim | Identificador da tarefa no Google Tarefas. (ex.: `task_open`) |
| `task_list_id` | `string` | Não | Identificador da lista de tarefas (ou @default para a lista principal). (ex.: `list_main`) |
| `title` | `string` | Não | Título da tarefa ou lista de tarefas (até 1.024 caracteres). (ex.: `Revisar contrato anual`) |

#### Retorno

Dados atualizados da tarefa após conferir que cada campo pedido foi aplicado.

