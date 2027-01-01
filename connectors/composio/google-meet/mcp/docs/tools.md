# Ferramentas MCP do Google Meet pelo Composio

Referência completa das ferramentas MCP para consultar reuniões, salas, participantes, transcrições, gravações e notas inteligentes, criar ou alterar salas e encerrar conferências ativas no Google Meet via Composio.

## Grupos

Grupos isolados nunca entram no perfil padrão nem em ativações gerais; só ficam disponíveis quando ligados explicitamente pelo nome.

| Grupo | Isolado | Perfil padrão | Como ligar | Descrição |
| --- | --- | --- | --- | --- |
| `default` | Não | Sim | habilitado por padrão | Perfil padrão somente leitura para listar contas, conferências, salas, participantes, sessões, transcrições, gravações e notas inteligentes. |
| `conference_control` | Sim | Não | `meetmcp.WithConferenceControl()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("conference_control")` | Grupo isolado destrutivo para encerrar imediatamente uma conferência ativa, desconectando todos os participantes ainda na sala. |
| `spaces_write` | Sim | Não | `meetmcp.WithSpacesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("spaces_write")` | Grupo isolado para criar ou alterar configurações de salas do Google Meet sob confirmação humana completa. |

## Sumário

### `default` (perfil padrão)

- [`meet_get_conference`](#meet_get_conference): Lê um registro de conferência pelo ID ou nome completo, conferindo que o identificador devolvido coincide com o solicitado.
- [`meet_get_space`](#meet_get_space): Lê detalhes, política de acesso, moderação e conferência ativa de uma sala pelo nome ou código, conferindo o identificador devolvido.
- [`meet_list_accounts`](#meet_list_accounts): Lista as contas Google Meet cadastradas para o usuário autenticado, sem expor chaves ou credenciais.
- [`meet_list_conferences`](#meet_list_conferences): Lista registros de conferências do Google Meet com filtro EBNF opcional e paginação fiel.
- [`meet_list_participant_sessions`](#meet_list_participant_sessions): Lista as sessões de entrada e saída de um participante em uma conferência do Google Meet.
- [`meet_list_participants`](#meet_list_participants): Lista participantes de uma conferência do Google Meet com dados pessoais mascarados e marcados como untrusted_content.
- [`meet_list_recordings`](#meet_list_recordings): Lista gravações geradas para uma conferência do Google Meet (requer edição compatível do Google Workspace).
- [`meet_list_smart_notes`](#meet_list_smart_notes): Lista notas inteligentes do Gemini geradas para uma conferência do Google Meet (requer edição compatível do Google Workspace).
- [`meet_list_transcript_entries`](#meet_list_transcript_entries): Lista as falas transcritas de uma transcrição do Google Meet com conteúdo mascarado e marcado como untrusted_content.
- [`meet_list_transcripts`](#meet_list_transcripts): Lista transcrições disponíveis para uma conferência do Google Meet.

### `conference_control` (isolado)

- [`meet_end_active_conference`](#meet_end_active_conference): Encerra imediatamente a conferência em andamento de uma sala, desconectando todos os participantes ainda presentes.

### `spaces_write` (isolado)

- [`meet_create_space`](#meet_create_space): Cria uma nova sala do Google Meet com opções de acesso, ponto de entrada e moderação, sob confirmação humana e aviso em destaque para salas abertas (OPEN).
- [`meet_update_space`](#meet_update_space): Altera política de acesso, ponto de entrada ou moderação de uma sala existente sob confirmação humana mostrando antes e depois, aviso de conferência ativa e conferência do valor aplicado.

## Ferramentas

### `meet_get_conference`

Lê um registro de conferência pelo ID ou nome completo, conferindo que o identificador devolvido coincide com o solicitado.

**Exemplo de pedido:** "mostre os detalhes da conferência conferenceRecords/conf-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetConferenceRecord`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |

#### Retorno

Dados da conferência solicitada.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference` | `object` | Objeto da conferência com horários, estado ativo e sala em untrusted_content. |

### `meet_get_space`

Lê detalhes, política de acesso, moderação e conferência ativa de uma sala pelo nome ou código, conferindo o identificador devolvido.

**Exemplo de pedido:** "verifique a configuração atual da sala spaces/spc-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.GetSpace`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `space_name` | `string` | Sim | Nome do recurso da sala (spaces/{id}), ID bruto ou código da reunião (abc-defg-hij). (ex.: `spaces/spc-100`) |

#### Retorno

Detalhes e configuração da sala.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `space` | `object` | Dados da sala com nome, código e link em untrusted_content. |

### `meet_list_accounts`

Lista as contas Google Meet cadastradas para o usuário autenticado, sem expor chaves ou credenciais.

**Exemplo de pedido:** "quais contas do Google Meet estão disponíveis?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.

#### Parâmetros

Esta ferramenta não recebe parâmetros.

#### Retorno

Lista de contas cadastradas para o usuário atual.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `items` | `array` | Lista de apelidos e rótulos (sempre array, nunca null). |
| `count` | `integer` | Quantidade de contas retornadas. |
| `complete` | `boolean` | Indica que a listagem foi concluída integralmente. |

### `meet_list_conferences`

Lista registros de conferências do Google Meet com filtro EBNF opcional e paginação fiel.

**Exemplo de pedido:** "liste as últimas conferências registradas no Google Meet"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListConferenceRecords`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `filter` | `string` | Não | Filtro opcional na sintaxe EBNF da API do Google Meet (por exemplo, end_time IS NULL). (ex.: `end_time IS NULL`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Página de registros de conferência.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `items` | `array` | Conferências retornadas (sempre array, nunca null). |
| `count` | `integer` | Quantidade de conferências nesta página. |
| `next_page_token` | `string` | Token para buscar a próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_list_participant_sessions`

Lista as sessões de entrada e saída de um participante em uma conferência do Google Meet.

**Exemplo de pedido:** "mostre os horários de entrada e saída do participante p-1 na conferência conf-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListParticipantSessions`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |
| `filter` | `string` | Não | Filtro opcional na sintaxe EBNF da API do Google Meet (por exemplo, end_time IS NULL). (ex.: `end_time IS NULL`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |
| `participant_id` | `string` | Sim | Identificador ou nome completo do participante dentro da conferência. (ex.: `p-1`) |

#### Retorno

Página de sessões do participante.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference_record_id` | `string` | Identificador da conferência. |
| `participant_id` | `string` | Identificador do participante. |
| `items` | `array` | Sessões de entrada e saída (sempre array, nunca null). |
| `count` | `integer` | Quantidade de sessões nesta página. |
| `next_page_token` | `string` | Token da próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_list_participants`

Lista participantes de uma conferência do Google Meet com dados pessoais mascarados e marcados como untrusted_content.

**Exemplo de pedido:** "quem participou da conferência conferenceRecords/conf-100?"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListParticipants`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |
| `filter` | `string` | Não | Filtro opcional na sintaxe EBNF da API do Google Meet (por exemplo, end_time IS NULL). (ex.: `end_time IS NULL`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Página de participantes da conferência.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference` | `string` | Nome completo da conferência consultada. |
| `items` | `array` | Participantes com nomes e e-mails mascarados em untrusted_content. |
| `count` | `integer` | Quantidade de participantes nesta página. |
| `next_page_token` | `string` | Token da próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_list_recordings`

Lista gravações geradas para uma conferência do Google Meet (requer edição compatível do Google Workspace).

**Exemplo de pedido:** "liste as gravações da conferência conferenceRecords/conf-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListRecordings`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Página de gravações da conferência.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference` | `string` | Nome completo da conferência consultada. |
| `items` | `array` | Gravações com destino no Drive em untrusted_content. |
| `count` | `integer` | Quantidade de gravações nesta página. |
| `next_page_token` | `string` | Token da próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_list_smart_notes`

Lista notas inteligentes do Gemini geradas para uma conferência do Google Meet (requer edição compatível do Google Workspace).

**Exemplo de pedido:** "busque as Smart Notes da conferência conferenceRecords/conf-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListSmartNotes`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Página de notas inteligentes da conferência.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference` | `string` | Nome completo da conferência consultada. |
| `items` | `array` | Notas inteligentes com links e resumos mascarados em untrusted_content. |
| `count` | `integer` | Quantidade de notas nesta página. |
| `next_page_token` | `string` | Token da próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_list_transcript_entries`

Lista as falas transcritas de uma transcrição do Google Meet com conteúdo mascarado e marcado como untrusted_content.

**Exemplo de pedido:** "leia as falas da transcrição tr-1 da conferência conf-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListTranscriptEntries`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |
| `transcript_id` | `string` | Sim | Identificador ou nome completo da transcrição dentro da conferência. (ex.: `tr-1`) |

#### Retorno

Página de falas da transcrição.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference_record_id` | `string` | Identificador da conferência. |
| `transcript_id` | `string` | Identificador da transcrição. |
| `items` | `array` | Falas transcritas em untrusted_content. |
| `count` | `integer` | Quantidade de falas nesta página. |
| `next_page_token` | `string` | Token da próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_list_transcripts`

Lista transcrições disponíveis para uma conferência do Google Meet.

**Exemplo de pedido:** "liste as transcrições da conferência conferenceRecords/conf-100"

- **Grupo:** `default`
- **Ligada por padrão:** Sim
- **Permissão:** `read`
- **Confirmação:** Não
- **Como ligar:** Ligada no perfil padrão.
- **Métodos do SDK:** `Client.ListTranscripts`

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `conference_record_id` | `string` | Sim | Identificador ou nome completo do registro de conferência (conferenceRecords/{id}). (ex.: `conferenceRecords/conf-100`) |
| `limit` | `integer` | Não | Quantidade máxima de itens retornados por página (entre 1 e 100; padrão 20). (ex.: `20`) |
| `page_token` | `string` | Não | Token de paginação devolvido em next_page_token na chamada anterior. (ex.: `tok_page_2`) |

#### Retorno

Página de transcrições da conferência.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `conference_record_id` | `string` | Identificador da conferência. |
| `items` | `array` | Transcrições com destino no Google Docs em untrusted_content. |
| `count` | `integer` | Quantidade de transcrições nesta página. |
| `next_page_token` | `string` | Token da próxima página, vazio quando terminou. |
| `complete` | `boolean` | Verdadeiro somente quando não há próxima página. |

### `meet_end_active_conference`

Encerra imediatamente a conferência em andamento de uma sala, desconectando todos os participantes ainda presentes. Recusa salas sem reunião ativa e exige confirmação destrutiva.

**Exemplo de pedido:** "encerre a reunião ativa na sala spaces/spc-100"

- **Grupo:** `conference_control` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `delete`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `meetmcp.WithConferenceControl()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("conference_control")`
- **Métodos do SDK:** `Client.EndActiveConference`

#### Exemplo de prévia de confirmação

```text
Destructive: end active Google Meet conference conferenceRecords/conf-100 in spaces/spc-100 on trabalho ("Meet Trabalho"), immediately disconnecting all participants.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `account` | `string` | Não | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `space_name` | `string` | Sim | Nome do recurso da sala (spaces/{id}), ID bruto ou código da reunião (abc-defg-hij). (ex.: `spaces/spc-100`) |

#### Retorno

Confirmação do encerramento da conferência ativa.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `space_name` | `string` | Nome canônico da sala (spaces/{id}). |
| `active_conference` | `string` | Identificador da conferência ativa encerrada. |
| `ended` | `boolean` | Verdadeiro somente quando o encerramento foi confirmado pela resposta ou por releitura da sala. |

### `meet_create_space`

Cria uma nova sala do Google Meet com opções de acesso, ponto de entrada e moderação, sob confirmação humana e aviso em destaque para salas abertas (OPEN).

**Exemplo de pedido:** "crie uma sala no Google Meet com acesso restrito e moderação ligada"

- **Grupo:** `spaces_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `meetmcp.WithSpacesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("spaces_write")`
- **Métodos do SDK:** `Client.CreateSpace`

#### Exemplo de prévia de confirmação

```text
Create Google Meet space on trabalho ("Meet Trabalho") (access_type=OPEN, entry_point_access=ALL, moderation=ON). WARNING: OPEN access allows external people outside your organization to join without asking.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `access_type` | `string` | Não | `OPEN` (Qualquer pessoa com o link, inclusive fora da organização, entra diretamente.); `TRUSTED` (Pessoas da mesma organização entram diretamente; externas precisam de aprovação.); `RESTRICTED` (Apenas pessoas convidadas no evento ou adicionadas à sala entram sem pedir permissão.) | Política de entrada na sala do Google Meet sem precisar pedir permissão. (ex.: `TRUSTED`) |
| `account` | `string` | Não | - | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `entry_point_access` | `string` | Não | `ALL` (Todos os pontos de entrada habilitados no Google Workspace.); `CREATOR_APP_ONLY` (Apenas pontos de entrada pertencentes ao aplicativo criador.) | Define quais pontos de entrada podem acessar a sala. (ex.: `ALL`) |
| `moderation` | `string` | Não | `ON` (Ativa a moderação pelo organizador.); `OFF` (Desativa a moderação pelo organizador.) | Ativa ou desativa a moderação pelo organizador da sala. (ex.: `ON`) |

#### Retorno

Dados da sala criada, acesso efetivamente aplicado pelo Google e aviso quando a sala ficou aberta.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `space` | `object` | Detalhes sanitizados da sala criada (identificadores externos em untrusted_content). |
| `applied_access_type` | `string` | Tipo de acesso efetivamente aplicado pelo Google Meet (ou unknown quando ausente). |
| `external_access_warning` | `string` | Aviso em destaque quando a sala criada ficou com acesso OPEN. |

### `meet_update_space`

Altera política de acesso, ponto de entrada ou moderação de uma sala existente sob confirmação humana mostrando antes e depois, aviso de conferência ativa e conferência do valor aplicado.

**Exemplo de pedido:** "mude a moderação da sala spaces/spc-100 para OFF"

- **Grupo:** `spaces_write` (isolado)
- **Ligada por padrão:** Não
- **Permissão:** `write`
- **Confirmação:** Sim (obrigatória)
- **Como ligar:** `meetmcp.WithSpacesWrite()` + `sdkmcp.AllowWrite()` + `sdkmcp.WithGroups("spaces_write")`
- **Métodos do SDK:** `Client.UpdateSpace`

#### Exemplo de prévia de confirmação

```text
Update Google Meet space spaces/spc-100 on trabalho ("Meet Trabalho") (access_type: TRUSTED -> OPEN; moderation: ON -> OFF). WARNING: an active conference (conferenceRecords/conf-100) is currently in progress in this space. WARNING: Changing access type to OPEN allows external people outside your organization to join without asking.
```

#### Parâmetros

| Parâmetro | Tipo | Obrigatório | Valores aceitos | Descrição |
| --- | --- | --- | --- | --- |
| `access_type` | `string` | Não | `OPEN` (Qualquer pessoa com o link, inclusive fora da organização, entra diretamente.); `TRUSTED` (Pessoas da mesma organização entram diretamente; externas precisam de aprovação.); `RESTRICTED` (Apenas pessoas convidadas no evento ou adicionadas à sala entram sem pedir permissão.) | Política de entrada na sala do Google Meet sem precisar pedir permissão. (ex.: `TRUSTED`) |
| `account` | `string` | Não | - | Apelido da conta Google Meet cadastrada para o usuário autenticado; opcional quando há apenas uma conta. (ex.: `trabalho`) |
| `entry_point_access` | `string` | Não | `ALL` (Todos os pontos de entrada habilitados no Google Workspace.); `CREATOR_APP_ONLY` (Apenas pontos de entrada pertencentes ao aplicativo criador.) | Define quais pontos de entrada podem acessar a sala. (ex.: `ALL`) |
| `moderation` | `string` | Não | `ON` (Ativa a moderação pelo organizador.); `OFF` (Desativa a moderação pelo organizador.) | Ativa ou desativa a moderação pelo organizador da sala. (ex.: `ON`) |
| `space_name` | `string` | Sim | - | Nome do recurso da sala (spaces/{id}), ID bruto ou código da reunião (abc-defg-hij). (ex.: `spaces/spc-100`) |

#### Retorno

Estado atualizado da sala e campos aplicados.

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `account` | `string` | Apelido da conta Google Meet. |
| `space` | `object` | Dados atualizados da sala confirmados pela API. |
| `updated_fields` | `array` | Máscara de campos atualizados na sala. |

