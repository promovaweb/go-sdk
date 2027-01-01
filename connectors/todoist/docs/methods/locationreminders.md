# LocationReminders (Todoist SDK para Go)

Cria, lista, consulta, atualiza e remove lembretes disparados por localização geográfica.

### LocationReminders.All

Percorre todos os lembretes de localização da conta, avançando automaticamente pelas páginas até o fim dos resultados.

**Quando usar:** Em rotinas de sincronização ou auditoria que precisam ler cada lembrete geográfico sem controlar cursores manualmente.

**Rota da API:** O iterador executa chamadas paginadas sucessivas à listagem de lembretes de localização até não haver mais páginas disponíveis.

```go
func (s *LocationRemindersService) All(ctx context.Context, opts ReminderListOptions) iter.Seq2[LocationReminder, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.TaskID` | `string` | Não | Restringe a busca aos lembretes vinculados a uma tarefa específica. |

**Retorno:** `iter.Seq2[LocationReminder, error]`. Devolve um iterador que entrega cada lembrete de localização por vez acompanhado de eventual erro de rede ou paginação.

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
for reminder, err := range client.LocationReminders.All(ctx, todoist.ReminderListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
	TaskID:      "8485093748",
}) {
	if err != nil {
		return err
	}
	fmt.Println(reminder.ID, reminder.Name, reminder.LocTrigger)
}
```

### LocationReminders.Create

Cria um novo lembrete de localização vinculado a uma tarefa, disparado ao entrar ou sair de um ponto geográfico.

**Quando usar:** Para cadastrar alertas baseados em endereço, latitude, longitude e raio de alcance quando o usuário chega ou sai de um local.

**Rota da API:** `POST /api/v1/location_reminders`

```go
func (s *LocationRemindersService) Create(ctx context.Context, params LocationReminderCreate) (LocationReminder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.TaskID` | `string` | Sim | Identificador obrigatório da tarefa que receberá o lembrete. |
| `params.Name` | `string` | Sim | Nome obrigatório exibido para identificar o local. |
| `params.LocLat` | `string` | Sim | Latitude obrigatória do local escolhido, como texto. |
| `params.LocLong` | `string` | Sim | Longitude obrigatória do local escolhido, como texto. |
| `params.LocTrigger` | `LocationTrigger` | Sim | Evento obrigatório que aciona o aviso: entrada ("on_enter") ou saída ("on_leave"). |
| `params.Radius` | `*int` | Não | Raio opcional da área de detecção, medido em metros. |
| `params.NotifyUID` | `string` | Não | Permite indicar outro usuário para receber o aviso em vez do padrão. |

**Retorno:** `(LocationReminder, *Response, error)`. Devolve o lembrete de localização recém-criado, a resposta HTTP e um erro se algum campo obrigatório faltar ou a API recusar o pedido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código opaco em base32 que identifica o lembrete. |
| `ItemID` | `string` | Identificador da tarefa vinculada a esse lembrete. |
| `ProjectID` | `string` | Código do projeto ao qual a tarefa pertence. |
| `NotifyUID` | `string` | Identificador da pessoa que receberá a notificação. |
| `Type` | `string` | Tipo fixo do registro, sempre preenchido como "location". |
| `Name` | `string` | Nome legível dado ao endereço ou local do lembrete. |
| `LocLat` | `string` | Latitude do ponto geográfico monitorado, em formato textual. |
| `LocLong` | `string` | Longitude do ponto geográfico monitorado, em formato textual. |
| `LocTrigger` | `LocationTrigger` | Define se o alerta dispara ao entrar ("on_enter") ou ao sair ("on_leave") do local. |
| `Radius` | `int` | Raio da cerca geográfica em metros ao redor das coordenadas. |
| `IsDeleted` | `bool` | Informa se o lembrete de localização foi removido. |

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
radius := 150
reminder, _, err := client.LocationReminders.Create(ctx, todoist.LocationReminderCreate{
	TaskID:     "8485093748",
	Name:       "Escritório central",
	LocLat:     "-23.561414",
	LocLong:    "-46.655881",
	LocTrigger: todoist.LocationTriggerOnEnter,
	Radius:     &radius,
})
if err != nil {
	return err
}
fmt.Println(reminder.ID, reminder.Name, reminder.Radius)
```

### LocationReminders.Delete

Remove definitivamente um lembrete de localização da conta pelo identificador informado.

**Quando usar:** Quando um alerta geográfico deixa de fazer sentido e precisa ser excluído sem possibilidade de restauração.

**Rota da API:** `DELETE /api/v1/location_reminders/{reminder_id}`

```go
func (s *LocationRemindersService) Delete(ctx context.Context, reminderID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `reminderID` | `string` | Sim | Identificador único do lembrete de localização que será apagado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da exclusão e um erro caso o identificador seja inválido ou o servidor recuse a remoção.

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
resp, err := client.LocationReminders.Delete(ctx, "6X7r9k2mPq")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### LocationReminders.Get

Consulta os detalhes de um único lembrete de localização a partir do seu identificador.

**Quando usar:** Antes de editar um alerta geográfico ou exibir suas coordenadas, raio e gatilho em uma tela de detalhes.

**Rota da API:** `GET /api/v1/location_reminders/{reminder_id}`

```go
func (s *LocationRemindersService) Get(ctx context.Context, reminderID string) (LocationReminder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `reminderID` | `string` | Sim | Identificador único do lembrete de localização a ser consultado. |

**Retorno:** `(LocationReminder, *Response, error)`. Devolve o lembrete de localização encontrado, os metadados HTTP da consulta e um erro se o registro não existir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código opaco em base32 que identifica o lembrete. |
| `ItemID` | `string` | Identificador da tarefa vinculada a esse lembrete. |
| `ProjectID` | `string` | Código do projeto ao qual a tarefa pertence. |
| `NotifyUID` | `string` | Identificador da pessoa que receberá a notificação. |
| `Type` | `string` | Tipo fixo do registro, sempre preenchido como "location". |
| `Name` | `string` | Nome legível dado ao endereço ou local do lembrete. |
| `LocLat` | `string` | Latitude do ponto geográfico monitorado, em formato textual. |
| `LocLong` | `string` | Longitude do ponto geográfico monitorado, em formato textual. |
| `LocTrigger` | `LocationTrigger` | Define se o alerta dispara ao entrar ("on_enter") ou ao sair ("on_leave") do local. |
| `Radius` | `int` | Raio da cerca geográfica em metros ao redor das coordenadas. |
| `IsDeleted` | `bool` | Informa se o lembrete de localização foi removido. |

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
reminder, _, err := client.LocationReminders.Get(ctx, "6X7r9k2mPq")
if err != nil {
	return err
}
fmt.Println(reminder.Name, reminder.LocLat, reminder.LocLong)
```

### LocationReminders.List

Retorna uma única página de lembretes de localização, com suporte a filtro por tarefa e paginação por cursor.

**Quando usar:** Em interfaces paginadas ou consultas sob demanda que carregam lembretes geográficos em lotes controlados.

**Rota da API:** `GET /api/v1/location_reminders`

```go
func (s *LocationRemindersService) List(ctx context.Context, opts ReminderListOptions) (Page[LocationReminder], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.TaskID` | `string` | Não | Restringe a busca aos lembretes vinculados a uma tarefa específica. |

**Retorno:** `(Page[LocationReminder], *Response, error)`. Devolve uma página contendo os lembretes de localização e o próximo cursor, junto com a resposta HTTP e eventual erro.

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
page, _, err := client.LocationReminders.List(ctx, todoist.ReminderListOptions{
	ListOptions: todoist.ListOptions{Limit: 20},
	TaskID:      "8485093748",
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor)
```

### LocationReminders.Update

Altera os campos informados de um lembrete de localização existente, como nome, coordenadas, gatilho ou raio.

**Quando usar:** Para ajustar o raio de detecção, trocar o ponto geográfico ou mudar o disparo entre chegada e saída do local.

**Rota da API:** `POST /api/v1/location_reminders/{reminder_id}`

```go
func (s *LocationRemindersService) Update(ctx context.Context, reminderID string, params LocationReminderUpdate) (LocationReminder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `reminderID` | `string` | Sim | Identificador único do lembrete de localização que receberá as alterações. |
| `params.Name` | `Optional[string]` | Não | Altera o nome exibido para o local. |
| `params.LocLat` | `Optional[string]` | Não | Atualiza a latitude do ponto monitorado. |
| `params.LocLong` | `Optional[string]` | Não | Atualiza a longitude do ponto monitorado. |
| `params.LocTrigger` | `Optional[LocationTrigger]` | Não | Muda o gatilho entre entrada ("on_enter") e saída ("on_leave"). |
| `params.Radius` | `Optional[int]` | Não | Redefine o raio da cerca geográfica em metros. |
| `params.NotifyUID` | `Optional[string]` | Não | Troca o destinatário da notificação. |

**Retorno:** `(LocationReminder, *Response, error)`. Devolve o lembrete de localização já atualizado, a resposta HTTP e um erro se a atualização não puder ser concluída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código opaco em base32 que identifica o lembrete. |
| `ItemID` | `string` | Identificador da tarefa vinculada a esse lembrete. |
| `ProjectID` | `string` | Código do projeto ao qual a tarefa pertence. |
| `NotifyUID` | `string` | Identificador da pessoa que receberá a notificação. |
| `Type` | `string` | Tipo fixo do registro, sempre preenchido como "location". |
| `Name` | `string` | Nome legível dado ao endereço ou local do lembrete. |
| `LocLat` | `string` | Latitude do ponto geográfico monitorado, em formato textual. |
| `LocLong` | `string` | Longitude do ponto geográfico monitorado, em formato textual. |
| `LocTrigger` | `LocationTrigger` | Define se o alerta dispara ao entrar ("on_enter") ou ao sair ("on_leave") do local. |
| `Radius` | `int` | Raio da cerca geográfica em metros ao redor das coordenadas. |
| `IsDeleted` | `bool` | Informa se o lembrete de localização foi removido. |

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
reminder, _, err := client.LocationReminders.Update(ctx, "6X7r9k2mPq", todoist.LocationReminderUpdate{
	Name:       todoist.Some("Filial Paulista"),
	LocTrigger: todoist.Some(todoist.LocationTriggerOnLeave),
	Radius:     todoist.Some(250),
})
if err != nil {
	return err
}
fmt.Println(reminder.ID, reminder.Name, reminder.Radius)
```

