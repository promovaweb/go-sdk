# Ferramentas MCP do Zoom pelo Composio

Referência completa das ferramentas MCP para consulta de reuniões, gravações, transcrições, participantes e ações protegidas por confirmação no Zoom via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `default` | Não | Sim | habilitado por padrão | Perfil padrão somente leitura para contas, usuário autenticado, próximas reuniões, gravações, resumos IA, transcrições, participantes passados e inscritos, sem nunca expor senhas nem start_url. |
| `write` | Não | Não | `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")` | Escrita comum sob confirmação para atualizar reuniões (antes/depois) e inscrever participantes exibindo a reunião pelo nome. |
| `cancel` | Sim | Não | `zoommcp.WithCancelMeeting()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("cancel")` | Grupo isolado para cancelar reuniões no Zoom após ler a reunião alvo, listar os inscritos afetados e confirmar os avisos por e-mail. |
| `delete_recordings` | Sim | Não | `zoommcp.WithDeleteRecordings()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete_recordings")` | Grupo isolado para mover gravações em nuvem para a lixeira de 30 dias ou excluí-las permanentemente após listar todos os arquivos afetados. |
| `meetings` | Sim | Não | `zoommcp.WithCreateMeeting()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("meetings")` | Grupo isolado para criar reuniões no Zoom sob confirmação completa, sem retornar senhas nem links de anfitrião. |

## Sumário

### `default` (perfil padrão)

- [`zoom_get_current_user`](#zoom_get_current_user): Consulta o perfil do usuário autenticado na conta Zoom conectada.
- [`zoom_get_meeting`](#zoom_get_meeting): Lê os detalhes de uma reunião do Zoom por ID com conferência de identidade, sem nunca expor senha, pwd= ou start_url.
- [`zoom_get_meeting_recordings`](#zoom_get_meeting_recordings): Lista os arquivos de gravação em nuvem de uma reunião do Zoom omitindo tokens de download e senhas.
- [`zoom_get_meeting_summary`](#zoom_get_meeting_summary): Lê o resumo gerado pelo AI Companion de uma reunião passada no Zoom marcado como Untrusted.
- [`zoom_get_meeting_transcript`](#zoom_get_meeting_transcript): Lê a transcrição textual de uma reunião gravada no Zoom marcada como Untrusted e sem download_token.
- [`zoom_list_accounts`](#zoom_list_accounts): Lista os apelidos e rótulos das contas Zoom cadastradas para o usuário autenticado sem expor credenciais.
- [`zoom_list_meeting_registrants`](#zoom_list_meeting_registrants): Lista os inscritos de uma reunião do Zoom com paginação fiel por page_token.
- [`zoom_list_past_participants`](#zoom_list_past_participants): Lista os participantes de uma reunião passada do Zoom com paginação fiel.
- [`zoom_list_recordings`](#zoom_list_recordings): Lista reuniões com gravações em nuvem em um período, omitindo senhas e tokens de download.
- [`zoom_list_upcoming_meetings`](#zoom_list_upcoming_meetings): Lista reuniões futuras ou agendadas da conta Zoom conectada com paginação fiel e links higienizados.

### `write`

- [`zoom_add_meeting_registrant`](#zoom_add_meeting_registrant): Inscreve um participante em uma reunião do Zoom após ler a reunião pelo nome e horário e confirmar nome, e-mail e aviso de envio do link pessoal.
- [`zoom_update_meeting`](#zoom_update_meeting): Atualiza campos selecionados de uma reunião existente no Zoom após confirmar apenas o antes e o depois dos campos pedidos, preservando o fuso original quando omitido.

### `cancel` (isolado)

- [`zoom_cancel_meeting`](#zoom_cancel_meeting): Cancela uma reunião existente no Zoom após exibir título, horário com fuso e dia da semana, inscritos afetados e envio explícito de avisos por e-mail.

### `delete_recordings` (isolado)

- [`zoom_delete_meeting_recordings`](#zoom_delete_meeting_recordings): Move gravações em nuvem de uma reunião para a lixeira de 30 dias (trash) ou apaga permanentemente (delete) após listar todos os arquivos afetados na prévia.

### `meetings` (isolado)

- [`zoom_create_meeting`](#zoom_create_meeting): Cria uma nova reunião no Zoom após confirmação completa; nunca devolve senha/passcode nem link start_url de anfitrião.

## Ferramentas

### `zoom_get_current_user`

Consulta o perfil do usuário autenticado na conta Zoom conectada.

**Exemplo de pedido:** "qual conta do Zoom está conectada agora?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetUser`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |

#### Retorno

Dados do usuário conectado marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `user_id` | `string` | Identificador do usuário no Zoom. |

### `zoom_get_meeting`

Lê os detalhes de uma reunião do Zoom por ID com conferência de identidade, sem nunca expor senha, pwd= ou start_url.

**Exemplo de pedido:** "mostre os detalhes da reunião 98765432101"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMeeting`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |
| `occurrence_id` | `string` | Não | Identificador opcional de uma ocorrência específica em uma reunião recorrente. (ex.: `1736517600000`) |

#### Retorno

Metadados da reunião higienizados e textos marcados como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `join_url` | `string` | Link de entrada sem senha embutida. |
| `meeting_id` | `string` | Identificador verificado da reunião. |

### `zoom_get_meeting_recordings`

Lista os arquivos de gravação em nuvem de uma reunião do Zoom omitindo tokens de download e senhas.

**Exemplo de pedido:** "quais arquivos de gravação existem na reunião 98765432101?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMeetingRecordings`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |

#### Retorno

Metadados dos arquivos de gravação sem download_token.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `files` | `array` | Lista de arquivos de gravação (sempre [] quando vazia). |
| `meeting_id` | `string` | Identificador verificado da reunião. |

### `zoom_get_meeting_summary`

Lê o resumo gerado pelo AI Companion de uma reunião passada no Zoom marcado como Untrusted.

**Exemplo de pedido:** "mostre o resumo de IA da reunião 98765432101"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMeetingSummary`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |

#### Retorno

Resumo estruturado da reunião marcado como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `meeting_id` | `string` | Identificador verificado da reunião. |

### `zoom_get_meeting_transcript`

Lê a transcrição textual de uma reunião gravada no Zoom marcada como Untrusted e sem download_token.

**Exemplo de pedido:** "leia a transcrição da reunião 98765432101"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetMeetingTranscript`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |

#### Retorno

Transcrição higienizada e marcada como Untrusted.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `meeting_id` | `string` | Identificador verificado da reunião. |

### `zoom_list_accounts`

Lista os apelidos e rótulos das contas Zoom cadastradas para o usuário autenticado sem expor credenciais.

**Exemplo de pedido:** "quais contas do Zoom estão disponíveis?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas cadastradas para o usuário.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `count` | `integer` | Quantidade de contas cadastradas. |
| `items` | `array` | Lista de contas (sempre [] quando vazia). |

### `zoom_list_meeting_registrants`

Lista os inscritos de uma reunião do Zoom com paginação fiel por page_token.

**Exemplo de pedido:** "quem está inscrito na reunião 98765432101?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListMeetingRegistrants`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página (de 1 a 50; padrão 20). (ex.: `20`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |
| `occurrence_id` | `string` | Não | Identificador opcional de uma ocorrência específica em uma reunião recorrente. (ex.: `1736517600000`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `token_pagina_2`) |
| `status` | `string` | Não | Filtro opcional de status dos inscritos: pending, approved ou denied. (ex.: `approved`) |

#### Retorno

Inscritos encontrados e estado fiel da paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `complete` | `boolean` | Indica se a listagem retornou todos os inscritos. |
| `items` | `array` | Lista de inscritos (sempre [] quando vazia). |
| `meeting_id` | `string` | Identificador da reunião. |

### `zoom_list_past_participants`

Lista os participantes de uma reunião passada do Zoom com paginação fiel.

**Exemplo de pedido:** "quem participou da reunião passada 98765432101?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetPastMeetingParticipants`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página (de 1 a 50; padrão 20). (ex.: `20`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `token_pagina_2`) |

#### Retorno

Participantes da reunião passada e estado fiel da paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `complete` | `boolean` | Indica se a listagem retornou todos os participantes. |
| `items` | `array` | Lista de participantes (sempre [] quando vazia). |
| `meeting_id` | `string` | Identificador da reunião passada. |

### `zoom_list_recordings`

Lista reuniões com gravações em nuvem em um período, omitindo senhas e tokens de download.

**Exemplo de pedido:** "liste minhas gravações do Zoom deste mês"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListAllRecordings`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `from` | `string` | Não | Data inicial opcional do filtro no formato YYYY-MM-DD. (ex.: `2027-01-01`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página (de 1 a 50; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `token_pagina_2`) |
| `to` | `string` | Não | Data final opcional do filtro no formato YYYY-MM-DD. (ex.: `2027-01-31`) |

#### Retorno

Reuniões com gravações e estado fiel da paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `complete` | `boolean` | Indica se a listagem retornou todas as gravações do período. |
| `items` | `array` | Lista de reuniões gravadas (sempre [] quando vazia). |

### `zoom_list_upcoming_meetings`

Lista reuniões futuras ou agendadas da conta Zoom conectada com paginação fiel e links higienizados.

**Exemplo de pedido:** "quais são minhas próximas reuniões no Zoom?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListMeetings`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `from` | `string` | Não | Data inicial opcional do filtro no formato YYYY-MM-DD. (ex.: `2027-01-01`) |
| `limit` | `integer` | Não | Quantidade máxima de itens devolvidos por página (de 1 a 50; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `token_pagina_2`) |
| `timezone` | `string` | Não | Fuso horário IANA da reunião (por exemplo, America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |
| `to` | `string` | Não | Data final opcional do filtro no formato YYYY-MM-DD. (ex.: `2027-01-31`) |
| `type` | `string` | Não | Filtro de listagem de reuniões: upcoming (padrão), upcoming_meetings, scheduled, live ou previous_meetings. (ex.: `upcoming`) |

#### Retorno

Reuniões listadas e estado fiel da paginação.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `complete` | `boolean` | Indica se a listagem retornou todas as reuniões. |
| `items` | `array` | Lista de reuniões (sempre [] quando vazia). |

### `zoom_add_meeting_registrant`

Inscreve um participante em uma reunião do Zoom após ler a reunião pelo nome e horário e confirmar nome, e-mail e aviso de envio do link pessoal.

**Exemplo de pedido:** "inscreva Carla Mendes (carla@example.com) na reunião 98765432101"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.AddMeetingRegistrant`

#### Exemplo de prévia de confirmação

```text
Register participant in Zoom meeting (account "Zoom Equipe" ("trabalho"))
Meeting: "Revisão de Arquitetura" (ID 98765432101)
Scheduled time: Sun, 2027-01-10 11:00 (America/Sao_Paulo)
Registrant: "Carla Mendes" <carla@example.com>
Organization: "Promovaweb"
Email notice: Zoom may send a confirmation email with a personal join link to carla@example.com.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `auto_approve` | `boolean` | Não | Define se a inscrição deve ser aprovada automaticamente quando a reunião usa aprovação manual. (ex.: `true`) |
| `comments` | `string` | Não | Perguntas ou comentários opcionais enviados na inscrição do participante. (ex.: `Gostaria de receber os slides após a sessão.`) |
| `email` | `string` | Sim | Endereço de e-mail do participante a inscrever na reunião. (ex.: `carla@example.com`) |
| `first_name` | `string` | Sim | Primeiro nome do participante a inscrever na reunião. (ex.: `Carla`) |
| `job_title` | `string` | Não | Cargo opcional do participante inscrito. (ex.: `Gerente de Produto`) |
| `last_name` | `string` | Sim | Sobrenome do participante a inscrever na reunião. (ex.: `Mendes`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |
| `occurrence_ids` | `string` | Não | Lista opcional de IDs de ocorrências separados por vírgula para inscrição em reunião recorrente. (ex.: `1736517600000,1737122400000`) |
| `org` | `string` | Não | Empresa ou organização opcional do participante inscrito. (ex.: `Promovaweb`) |

#### Retorno

Confirmação da inscrição criada para o participante.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `meeting_id` | `string` | Identificador da reunião. |
| `registrant_id` | `string` | Identificador do inscrito retornado pelo Zoom. |

### `zoom_update_meeting`

Atualiza campos selecionados de uma reunião existente no Zoom após confirmar apenas o antes e o depois dos campos pedidos, preservando o fuso original quando omitido.

**Exemplo de pedido:** "mude o título da reunião 98765432101 para Revisão Trimestral de Produto e duração para 45 minutos"

- **Grupo:** `write`
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("write")`
- **Métodos do SDK:** `Client.UpdateMeeting`

#### Exemplo de prévia de confirmação

```text
Update Zoom meeting in account "Zoom Equipe" ("trabalho")
Meeting: "Revisão de Arquitetura" (ID 98765432101)
Scope: scheduled meeting
Current start time: Sun, 2027-01-10 11:00 (America/Sao_Paulo)
Changes (before -> after):
- Topic: "Revisão de Arquitetura" -> "Revisão Trimestral de Produto"
- Duration: 60 min -> 45 min
- Timezone preserved: "America/Sao_Paulo"
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `agenda` | `string` | Não | - | Pauta ou descrição textual da reunião no Zoom. (ex.: `Alinhamento de entregas e prioridades da semana.`) |
| `duration` | `integer` | Não | mín. `1`; máx. `1440` | Duração agendada da reunião em minutos (de 1 a 1440). (ex.: `45`) |
| `meeting_id` | `string` | Sim | - | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |
| `occurrence_id` | `string` | Não | - | Identificador opcional de uma ocorrência específica em uma reunião recorrente. (ex.: `1736517600000`) |
| `start_time` | `string` | Não | - | Data e hora de início em RFC3339 (2027-01-20T14:00:00Z) ou ISO local (2027-01-20T11:00:00). (ex.: `2027-01-20T14:00:00Z`) |
| `timezone` | `string` | Não | - | Fuso horário IANA da reunião (por exemplo, America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |
| `topic` | `string` | Não | - | Título da reunião no Zoom. (ex.: `Kickoff da Nova Sprint`) |

#### Retorno

Confirmação dos campos atualizados na reunião.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `meeting_id` | `string` | Identificador da reunião atualizada. |
| `updated` | `boolean` | Indica se a atualização foi concluída. |

### `zoom_cancel_meeting`

Cancela uma reunião existente no Zoom após exibir título, horário com fuso e dia da semana, inscritos afetados e envio explícito de avisos por e-mail.

**Exemplo de pedido:** "cancele a reunião 98765432101 avisando os inscritos por e-mail"

- **Grupo:** `cancel` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `zoommcp.WithCancelMeeting()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("cancel")`
- **Métodos do SDK:** `Client.DeleteMeeting`

#### Exemplo de prévia de confirmação

```text
Cancel Zoom meeting in account "Zoom Equipe" ("trabalho")
Meeting: "Revisão de Arquitetura" (ID 98765432101)
Scheduled time: Sun, 2027-01-10 11:00 (America/Sao_Paulo)
Scope: scheduled meeting
Affected registrants: 1 — Carla Dias <carla@example.com>
Registrant email notification: YES (cancel_meeting_reminder=true; Zoom will email registrants)
Host email notification: NO (schedule_for_reminder=false; Zoom will not notify host/alternative hosts by email)
Effect: the meeting will be removed from Zoom and join links will stop working.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `cancel_meeting_reminder` | `boolean` | Não | Define se o Zoom deve enviar e-mail de cancelamento aos inscritos (enviado explicitamente como false quando omitido). (ex.: `true`) |
| `meeting_id` | `string` | Sim | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |
| `occurrence_id` | `string` | Não | Identificador opcional de uma ocorrência específica em uma reunião recorrente. (ex.: `1736517600000`) |
| `schedule_for_reminder` | `boolean` | Não | Define se o Zoom deve enviar e-mail de cancelamento ao anfitrião e aos anfitriões alternativos (enviado explicitamente como false quando omitido). (ex.: `false`) |

#### Retorno

Confirmação do cancelamento da reunião e dos sinalizadores de aviso enviados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `canceled` | `boolean` | Indica se a reunião foi cancelada. |
| `cancel_meeting_reminder` | `boolean` | Valor enviado em cancel_meeting_reminder. |
| `meeting_id` | `string` | Identificador da reunião cancelada. |
| `schedule_for_reminder` | `boolean` | Valor enviado em schedule_for_reminder. |

### `zoom_delete_meeting_recordings`

Move gravações em nuvem de uma reunião para a lixeira de 30 dias (trash) ou apaga permanentemente (delete) após listar todos os arquivos afetados na prévia.

**Exemplo de pedido:** "mova para a lixeira as gravações da reunião 98765432101"

- **Grupo:** `delete_recordings` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `zoommcp.WithDeleteRecordings()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("delete_recordings")`
- **Métodos do SDK:** `Client.DeleteMeetingRecordings`

#### Exemplo de prévia de confirmação

```text
Delete Zoom cloud recordings in account "Zoom Equipe" ("trabalho")
Meeting: "Gravação Sprint" (ID 98765432101)
Recorded at: Sat, 2027-01-02 12:00 (America/Sao_Paulo)
Action: Move to Zoom trash (action=trash; recoverable in Zoom trash for 30 days before permanent deletion)
Files affected: 1 file(s), total 2.0 KB
- "audio_transcript" ("VTT", 2.0 KB)
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `action` | `string` | Não | `trash` (Move os arquivos de gravação para a lixeira do Zoom, onde podem ser recuperados por 30 dias (padrão).); `delete` (Exclusão permanente e irreversível de todos os arquivos de gravação da reunião.) | Modo de remoção das gravações na nuvem do Zoom. (ex.: `trash`) |
| `meeting_id` | `string` | Sim | - | Identificador numérico da reunião ou UUID de instância passada no Zoom. (ex.: `98765432101`) |

#### Retorno

Confirmação da ação aplicada às gravações da reunião.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `action` | `string` | Ação executada (trash ou delete). |
| `meeting_id` | `string` | Identificador da reunião afetada. |

### `zoom_create_meeting`

Cria uma nova reunião no Zoom após confirmação completa; nunca devolve senha/passcode nem link start_url de anfitrião.

**Exemplo de pedido:** "crie uma reunião agendada chamada Kickoff da Nova Sprint para 2027-01-20 às 11h em America/Sao_Paulo"

- **Grupo:** `meetings` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `zoommcp.WithCreateMeeting()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("meetings")`
- **Métodos do SDK:** `Client.CreateMeeting`

#### Exemplo de prévia de confirmação

```text
Create Zoom meeting in account "Zoom Equipe" ("trabalho")
Topic: "Kickoff da Nova Sprint"
Type: scheduled (2)
Start time: Wed, 2027-01-20 11:00 (America/Sao_Paulo)
Duration: 45 min
Timezone: "America/Sao_Paulo"
--- BEGIN Agenda (1 lines, 48 chars) ---
> Alinhamento de entregas e prioridades da semana.
--- END Agenda ---
Security: passcode and host start_url will not be shown in tool responses.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta Zoom cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `agenda` | `string` | Não | - | Pauta ou descrição textual da reunião no Zoom. (ex.: `Alinhamento de entregas e prioridades da semana.`) |
| `duration` | `integer` | Não | mín. `1`; máx. `1440` | Duração agendada da reunião em minutos (de 1 a 1440). (ex.: `45`) |
| `start_time` | `string` | Não | - | Data e hora de início em RFC3339 (2027-01-20T14:00:00Z) ou ISO local (2027-01-20T11:00:00). (ex.: `2027-01-20T14:00:00Z`) |
| `timezone` | `string` | Não | - | Fuso horário IANA da reunião (por exemplo, America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |
| `topic` | `string` | Sim | - | Título da reunião no Zoom. (ex.: `Kickoff da Nova Sprint`) |
| `type` | `integer` | Não | `1` (Reunião instantânea (inicia imediatamente; não aceita start_time).); `2` (Reunião agendada com data e hora definidas (padrão).); `3` (Reunião recorrente sem horário fixo.) | Tipo da reunião no Zoom (tipo 8 recorrente com horário fixo exige objeto recurrence e não é aceito nesta ferramenta). (ex.: `2`) |

#### Retorno

Dados públicos da reunião criada e aviso explicando onde consultar a senha no Zoom.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Zoom. |
| `created` | `boolean` | Indica se a reunião foi criada. |
| `join_url` | `string` | Link de entrada higienizado (sem parâmetro pwd=). |
| `meeting_id` | `string` | Identificador numérico da reunião criada. |
| `password_notice` | `string` | Aviso explicando que senha e start_url foram omitidos por segurança. |

