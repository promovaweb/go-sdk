# Ferramentas MCP do Google Calendar pelo Composio

Referência completa das ferramentas MCP para consultar agendas, eventos, conflitos, horários livres, convites pendentes e gerenciar eventos no Google Calendar via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `accounts` | Não | Sim | habilitado por padrão | Lista as contas do Google Calendar cadastradas para o usuário autenticado. |
| `availability` | Não | Sim | habilitado por padrão | Consulta blocos livres e ocupados em uma ou mais agendas. |
| `calendars` | Não | Sim | habilitado por padrão | Lista as agendas disponíveis na conta do Google Calendar. |
| `events` | Não | Sim | habilitado por padrão | Consulta eventos de hoje e da semana com detecção de conflitos, busca, detalhes por ID, convites pendentes e instâncias de recorrência. |
| `events_write` | Sim | Não | `calendarmcp.WithEventWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("events_write")` | Grupo isolado para criar, atualizar, cancelar eventos e responder convites com confirmação completa de convidados, fuso horário, recorrência e alcance da alteração. |

## Sumário

### `accounts` (perfil padrão)

- [`gcal_list_accounts`](#gcal_list_accounts): Lista as contas do Google Calendar cadastradas para o usuário atual sem expor credenciais ou identificadores internos.

### `availability` (perfil padrão)

- [`gcal_find_free_slots`](#gcal_find_free_slots): Consulta horários livres e blocos ocupados em uma ou mais agendas em um intervalo de datas.

### `calendars` (perfil padrão)

- [`gcal_list_calendars`](#gcal_list_calendars): Lista as agendas acessíveis na conta do Google Calendar.

### `events` (perfil padrão)

- [`gcal_find_events`](#gcal_find_events): Busca eventos na agenda por texto livre e intervalo de datas.
- [`gcal_get_event`](#gcal_get_event): Lê os detalhes completos de um evento específico pelo ID, conferindo se o ID devolvido corresponde ao solicitado.
- [`gcal_get_today_events`](#gcal_get_today_events): Lista os eventos do dia atual na agenda com detecção automática de conflitos de horário.
- [`gcal_get_week_events`](#gcal_get_week_events): Lista os eventos dos próximos dias na agenda com detecção automática de conflitos de horário.
- [`gcal_list_event_instances`](#gcal_list_event_instances): Lista as ocorrências individuais de um evento recorrente.
- [`gcal_list_pending_invites`](#gcal_list_pending_invites): Lista convites de reunião que ainda aguardam resposta (needsAction).

### `events_write` (isolado)

- [`gcal_cancel_event`](#gcal_cancel_event): Cancela e remove um evento ou ocorrência da agenda com confirmação humana obrigatória, informando se atinge uma ocorrência única ou toda a série recorrente.
- [`gcal_create_event`](#gcal_create_event): Cria um novo evento na agenda com confirmação humana obrigatória exibindo todos os convidados, fuso horário, recorrência e possíveis conflitos.
- [`gcal_rsvp_event`](#gcal_rsvp_event): Responde a um convite de evento (accepted, declined ou tentative) com confirmação humana obrigatória.
- [`gcal_update_event`](#gcal_update_event): Atualiza um evento existente ou ocorrência específica com confirmação humana obrigatória, conferindo alcance (ocorrência única ou série inteira) e convidados.

## Ferramentas

### `gcal_list_accounts`

Lista as contas do Google Calendar cadastradas para o usuário atual sem expor credenciais ou identificadores internos.

**Exemplo de pedido:** "quais contas do Google Calendar estão configuradas?"

- **Grupo:** `accounts`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas disponíveis para o usuário autenticado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `accounts` | `array` | Lista de contas com alias, rótulo e indicação de padrão. |

### `gcal_find_free_slots`

Consulta horários livres e blocos ocupados em uma ou mais agendas em um intervalo de datas.

**Exemplo de pedido:** "quais horários livres eu tenho hoje na agenda principal?"

- **Grupo:** `availability`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FindFreeSlots`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_ids` | `array` | Não | Lista de identificadores de agendas a consultar (padrão: ["primary"]). (ex.: `["primary"]`) |
| `end_date` | `string` | Não | Data final da consulta no formato YYYY-MM-DD. (ex.: `2027-01-04`) |
| `start_date` | `string` | Não | Data inicial da consulta no formato YYYY-MM-DD. (ex.: `2027-01-04`) |
| `timezone` | `string` | Não | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Intervalos livres e ocupados retornados pelo Google Calendar.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `timezone` | `string` | Fuso horário IANA da consulta. |
| `free_slots` | `array` | Lista de horários livres encontrados. |
| `busy` | `object` | Blocos ocupados por agenda consultada. |

### `gcal_list_calendars`

Lista as agendas acessíveis na conta do Google Calendar.

**Exemplo de pedido:** "liste minhas agendas do Google Calendar"

- **Grupo:** `calendars`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListCalendars`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `limit` | `integer` | Não | mín. `1`; máx. `50` | Quantidade máxima de itens retornados por página (1 a 250). (ex.: `50`) |
| `page_token` | `string` | Não | - | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |

#### Retorno

Lista paginada de agendas da conta.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendars` | `array` | Agendas retornadas com ID, título, fuso e papel de acesso. |
| `complete` | `boolean` | Indica se todos os resultados foram retornados sem próxima página. |
| `next_page_token` | `string` | Token para buscar a próxima página, quando houver. |

### `gcal_find_events`

Busca eventos na agenda por texto livre e intervalo de datas.

**Exemplo de pedido:** "procure reuniões com o termo Alinhamento nesta semana"

- **Grupo:** `events`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.FindEvent`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `end_date` | `string` | Não | - | Data final da consulta no formato YYYY-MM-DD. (ex.: `2027-01-04`) |
| `limit` | `integer` | Não | mín. `1`; máx. `50` | Quantidade máxima de itens retornados por página (1 a 250). (ex.: `50`) |
| `page_token` | `string` | Não | - | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |
| `query` | `string` | Não | - | Texto livre para filtrar eventos por título, descrição, local ou participantes. (ex.: `Alinhamento`) |
| `start_date` | `string` | Não | - | Data inicial da consulta no formato YYYY-MM-DD. (ex.: `2027-01-04`) |
| `timezone` | `string` | Não | - | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Lista de eventos encontrados e conflitos no recorte.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendar_id` | `string` | ID da agenda consultada. |
| `events` | `array` | Eventos retornados pela busca. |
| `conflicts` | `array` | Conflitos detectados entre os eventos retornados. |
| `complete` | `boolean` | Indica se todos os resultados foram retornados. |
| `next_page_token` | `string` | Token para buscar a próxima página, quando houver. |

### `gcal_get_event`

Lê os detalhes completos de um evento específico pelo ID, conferindo se o ID devolvido corresponde ao solicitado.

**Exemplo de pedido:** "mostre os detalhes do evento evt_1"

- **Grupo:** `events`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetEvent`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `event_id` | `string` | Sim | Identificador do evento ou da ocorrência recorrente no Google Calendar. (ex.: `evt_1`) |

#### Retorno

Detalhes do evento marcado como conteúdo externo não confiável.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendar_id` | `string` | ID da agenda consultada. |
| `event` | `object` | Dados detalhados do evento. |

### `gcal_get_today_events`

Lista os eventos do dia atual na agenda com detecção automática de conflitos de horário.

**Exemplo de pedido:** "quais são meus compromissos de hoje e há algum conflito?"

- **Grupo:** `events`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListEvents`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `timezone` | `string` | Não | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Eventos do dia e conflitos detectados no intervalo.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendar_id` | `string` | ID da agenda consultada. |
| `timezone` | `string` | Fuso horário IANA utilizado. |
| `events` | `array` | Eventos do dia marcados como conteúdo externo. |
| `conflicts` | `array` | Pares de eventos com horários sobrepostos. |
| `complete` | `boolean` | Indica se todos os eventos do dia foram retornados. |

### `gcal_get_week_events`

Lista os eventos dos próximos dias na agenda com detecção automática de conflitos de horário.

**Exemplo de pedido:** "mostre minha agenda desta semana e destaque conflitos"

- **Grupo:** `events`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListEvents`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `timezone` | `string` | Não | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Eventos da janela de dias e conflitos detectados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendar_id` | `string` | ID da agenda consultada. |
| `timezone` | `string` | Fuso horário IANA utilizado. |
| `events` | `array` | Eventos do período marcados como conteúdo externo. |
| `conflicts` | `array` | Pares de eventos com horários sobrepostos. |
| `complete` | `boolean` | Indica se todos os eventos do período foram retornados. |

### `gcal_list_event_instances`

Lista as ocorrências individuais de um evento recorrente.

**Exemplo de pedido:** "liste as próximas ocorrências da reunião recorrente evt_rec"

- **Grupo:** `events`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListEventInstances`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `event_id` | `string` | Sim | - | Identificador do evento ou da ocorrência recorrente no Google Calendar. (ex.: `evt_1`) |
| `limit` | `integer` | Não | mín. `1`; máx. `50` | Quantidade máxima de itens retornados por página (1 a 250). (ex.: `50`) |
| `page_token` | `string` | Não | - | Token de paginação devolvido na consulta anterior. (ex.: `next_page_1`) |

#### Retorno

Ocorrências individuais do evento recorrente.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendar_id` | `string` | ID da agenda consultada. |
| `event_id` | `string` | ID do evento recorrente pai. |
| `instances` | `array` | Lista de ocorrências individuais. |
| `complete` | `boolean` | Indica se todas as ocorrências foram retornadas. |
| `next_page_token` | `string` | Token para buscar a próxima página, quando houver. |

### `gcal_list_pending_invites`

Lista convites de reunião que ainda aguardam resposta (needsAction).

**Exemplo de pedido:** "quais convites de reunião ainda estão pendentes de resposta?"

- **Grupo:** `events`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListEvents`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `days` | `integer` | Não | mín. `1`; máx. `90` | Quantidade de dias considerados na janela de consulta. (ex.: `7`) |
| `timezone` | `string` | Não | - | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Lista de convites pendentes no intervalo futuro.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta consultada. |
| `calendar_id` | `string` | ID da agenda consultada. |
| `pending_invites` | `array` | Convites cujo status do usuário autenticado é needsAction. |
| `complete` | `boolean` | Indica se toda a janela foi verificada sem próxima página. |

### `gcal_cancel_event`

Cancela e remove um evento ou ocorrência da agenda com confirmação humana obrigatória, informando se atinge uma ocorrência única ou toda a série recorrente.

**Exemplo de pedido:** "cancele o evento evt_1 e avise todos os convidados"

- **Grupo:** `events_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `calendarmcp.WithEventWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("events_write")`
- **Métodos do SDK:** `Client.DeleteEvent`

#### Exemplo de prévia de confirmação

```text
Environment: default | Account: trabalho ("Agenda Trabalho")
Action: Cancel (permanently delete) Google Calendar event
Calendar: "Agenda Principal" (primary)
Event ID: evt_1
Title: "Alinhamento Semanal"
Time: 2027-01-04T14:00:00-03:00 -> 2027-01-04T15:00:00-03:00 (tz=America/Sao_Paulo)
Scope: Single one-off event (not recurring)
Email notifications (send_updates): all
Attendees notified (2):
  - alice@example.com
  - bob@example.com
Effect: Permanently cancels and removes this event (or series) from Google Calendar.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `event_id` | `string` | Sim | - | Identificador do evento ou da ocorrência recorrente no Google Calendar. (ex.: `evt_1`) |
| `send_updates` | `string` | Não | `all` (Envia notificações por e-mail a todos os convidados.); `externalOnly` (Envia notificações apenas a convidados externos ao Google Calendar.); `none` (Não envia notificações aos convidados.) | Política de envio de notificações aos convidados (all, externalOnly ou none). (ex.: `all`) |

#### Retorno

Confirmação do cancelamento do evento.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `calendar_id` | `string` | ID da agenda. |
| `event_id` | `string` | ID do evento cancelado. |
| `status` | `string` | Estado final da operação (cancelled). |

### `gcal_create_event`

Cria um novo evento na agenda com confirmação humana obrigatória exibindo todos os convidados, fuso horário, recorrência e possíveis conflitos.

**Exemplo de pedido:** "agende Revisão Trimestral hoje das 16h às 17h com bob@example.com e carol@example.com"

- **Grupo:** `events_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `calendarmcp.WithEventWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("events_write")`
- **Métodos do SDK:** `Client.CreateEvent`

#### Exemplo de prévia de confirmação

```text
Environment: default | Account: trabalho ("Agenda Trabalho")
Action: Create Google Calendar event
Calendar: "Agenda Principal" (primary)
Title: "Revisão Trimestral"
Start: 2027-01-04T16:00:00-03:00
End: 2027-01-04T17:00:00-03:00
Timezone: America/Sao_Paulo
Recurrence: Single one-off event (no recurrence)
Location: "Sala 3"
Email notifications (send_updates): all
Attendees (2):
  - bob@example.com
  - carol@example.com
--- BEGIN Description (1 lines, 27 chars) ---
> Revisar metas do trimestre.
--- END Description ---
Effect: Creates the event and emails invitations to 2 attendee(s).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `attendees` | `array` | Não | - | Lista completa de e-mails dos convidados do evento. (ex.: `["bob@example.com", "carol@example.com"]`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `description` | `string` | Não | - | Descrição detalhada ou pauta do evento. (ex.: `Revisar metas do trimestre.`) |
| `end_time` | `string` | Sim | - | Data e hora de término em RFC 3339. (ex.: `2027-01-04T17:00:00-03:00`) |
| `location` | `string` | Não | - | Local físico ou link da reunião. (ex.: `Sala 3`) |
| `recurrence` | `array` | Não | - | Lista de regras RRULE de recorrência do evento. (ex.: `["RRULE:FREQ=WEEKLY;COUNT=4"]`) |
| `send_updates` | `string` | Não | `all` (Envia notificações por e-mail a todos os convidados.); `externalOnly` (Envia notificações apenas a convidados externos ao Google Calendar.); `none` (Não envia notificações aos convidados.) | Política de envio de notificações aos convidados (all, externalOnly ou none). (ex.: `all`) |
| `start_time` | `string` | Sim | - | Data e hora de início em RFC 3339. (ex.: `2027-01-04T16:00:00-03:00`) |
| `summary` | `string` | Sim | - | Título do evento no Google Calendar. (ex.: `Revisão Trimestral`) |
| `timezone` | `string` | Não | - | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Resumo do evento criado na agenda.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `calendar_id` | `string` | ID da agenda de destino. |
| `event` | `object` | Evento criado retornado pelo Google Calendar. |

### `gcal_rsvp_event`

Responde a um convite de evento (accepted, declined ou tentative) com confirmação humana obrigatória.

**Exemplo de pedido:** "aceite o convite do evento evt_2"

- **Grupo:** `events_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `calendarmcp.WithEventWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("events_write")`
- **Métodos do SDK:** `Client.PatchEvent`

#### Exemplo de prévia de confirmação

```text
Environment: default | Account: trabalho ("Agenda Trabalho")
Action: Respond to Google Calendar invitation (RSVP)
Calendar: "Agenda Principal" (primary)
Event ID: evt_2
Title: "Revisão de Arquitetura"
Organizer: "Carol" (carol@example.com)
Time: 2027-01-04T14:30:00-03:00 -> 2027-01-04T15:30:00-03:00 (tz=America/Sao_Paulo)
Scope: Single one-off event (not recurring)
RSVP response: needsAction -> accepted
Effect: Updates your attendance status and notifies the event organizer.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `event_id` | `string` | Sim | - | Identificador do evento ou da ocorrência recorrente no Google Calendar. (ex.: `evt_1`) |
| `response` | `string` | Sim | `accepted` (Aceita o convite da reunião.); `declined` (Recusa o convite da reunião.); `tentative` (Marca presença como provisória (talvez).) | Resposta ao convite de reunião (accepted, declined ou tentative). (ex.: `accepted`) |

#### Retorno

Evento atualizado com a nova resposta de presença.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `calendar_id` | `string` | ID da agenda. |
| `event_id` | `string` | ID do evento respondido. |
| `response` | `string` | Resposta registrada (accepted, declined ou tentative). |

### `gcal_update_event`

Atualiza um evento existente ou ocorrência específica com confirmação humana obrigatória, conferindo alcance (ocorrência única ou série inteira) e convidados.

**Exemplo de pedido:** "atualize o título do evento evt_1 para Alinhamento Semanal Atualizado e mude para a Sala 5"

- **Grupo:** `events_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `calendarmcp.WithEventWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("events_write")`
- **Métodos do SDK:** `Client.PatchEvent`

#### Exemplo de prévia de confirmação

```text
Environment: default | Account: trabalho ("Agenda Trabalho")
Action: Update Google Calendar event
Calendar: "Agenda Principal" (primary)
Event ID: evt_1
Event: "Alinhamento Semanal"
Scope: Single one-off event (not recurring)
Title: "Alinhamento Semanal" -> "Alinhamento Semanal Atualizado"
Location: "Sala 2" -> "Sala 5"
Email notifications (send_updates): all
Affected attendees (2):
  - alice@example.com
  - bob@example.com
Effect: Updates the event and emails change notifications to 2 attendee(s).
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `account` | `string` | Não | - | Apelido da conta do Google Calendar cadastrada para o usuário autenticado; obrigatório quando há mais de uma conta. (ex.: `trabalho`) |
| `attendees` | `array` | Não | - | Lista completa de e-mails dos convidados do evento. (ex.: `["bob@example.com", "carol@example.com"]`) |
| `calendar_id` | `string` | Não | - | Identificador da agenda no Google Calendar (padrão: primary). (ex.: `primary`) |
| `description` | `string` | Não | - | Descrição detalhada ou pauta do evento. (ex.: `Revisar metas do trimestre.`) |
| `end_time` | `string` | Não | - | Data e hora de término em RFC 3339. (ex.: `2027-01-04T17:00:00-03:00`) |
| `event_id` | `string` | Sim | - | Identificador do evento ou da ocorrência recorrente no Google Calendar. (ex.: `evt_1`) |
| `location` | `string` | Não | - | Local físico ou link da reunião. (ex.: `Sala 3`) |
| `recurrence` | `array` | Não | - | Lista de regras RRULE de recorrência do evento. (ex.: `["RRULE:FREQ=WEEKLY;COUNT=4"]`) |
| `send_updates` | `string` | Não | `all` (Envia notificações por e-mail a todos os convidados.); `externalOnly` (Envia notificações apenas a convidados externos ao Google Calendar.); `none` (Não envia notificações aos convidados.) | Política de envio de notificações aos convidados (all, externalOnly ou none). (ex.: `all`) |
| `start_time` | `string` | Não | - | Data e hora de início em RFC 3339. (ex.: `2027-01-04T16:00:00-03:00`) |
| `summary` | `string` | Não | - | Título do evento no Google Calendar. (ex.: `Revisão Trimestral`) |
| `timezone` | `string` | Não | - | Fuso horário IANA utilizado na consulta ou criação do evento (padrão: America/Sao_Paulo). (ex.: `America/Sao_Paulo`) |

#### Retorno

Resumo do evento atualizado.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta. |
| `calendar_id` | `string` | ID da agenda. |
| `event` | `object` | Evento atualizado retornado pelo Google Calendar. |

