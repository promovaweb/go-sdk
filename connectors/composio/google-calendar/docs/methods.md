# Referência de métodos do Google Agenda (Composio) SDK para Go

SDK da Promovaweb para você integrar o Google Agenda pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.BatchEvents`](#clientbatchevents): Executa várias operações de eventos em lote (como criar, atualizar ou apagar eventos permanentemente), sem retentativa automática.
  - [`Client.ClearCalendar`](#clientclearcalendar): Apaga permanentemente todos os eventos da agenda principal da conta, sem possibilidade de desfazer.
  - [`Client.CreateCalendar`](#clientcreatecalendar): Cria uma nova agenda secundária na conta conectada com título, fuso horário e descrição.
  - [`Client.CreateEvent`](#clientcreateevent): Cria um evento em uma agenda usando os parâmetros diretos da ferramenta; quando SendUpdates está ativo e há convidados, envia convites por e-mail aos participantes.
  - [`Client.CreateMeeting`](#clientcreatemeeting): Agenda uma reunião com conversão automática de fuso horário, convidados e opção explícita de Google Meet; envia convites por e-mail conforme SendUpdates.
  - [`Client.DeleteACL`](#clientdeleteacl): Apaga permanentemente uma regra de controle de acesso, revogando a permissão de compartilhamento da agenda.
  - [`Client.DeleteCalendar`](#clientdeletecalendar): Exclui permanentemente uma agenda secundária e todos os seus compromissos, sem possibilidade de recuperação.
  - [`Client.DeleteCalendarListEntry`](#clientdeletecalendarlistentry): Remove uma agenda da lista pessoal do usuário autenticado, sem excluir a agenda para os demais participantes.
  - [`Client.DeleteEvent`](#clientdeleteevent): Remove um evento da agenda e pode enviar avisos de cancelamento por e-mail aos convidados conforme SendUpdates.
  - [`Client.DuplicateCalendar`](#clientduplicatecalendar): Cria uma nova agenda secundária informando apenas o título desejado.
  - [`Client.FindEvent`](#clientfindevent): Pesquisa eventos em uma agenda combinando termos de texto, intervalo de datas, ordenação e paginação.
  - [`Client.FindFreeSlots`](#clientfindfreeslots): Consulta diretamente a ferramenta do Composio que calcula intervalos livres em uma ou mais agendas.
  - [`Client.FreeSlots`](#clientfreeslots): Calcula os horários livres em comum entre uma ou mais agendas, filtrando pela duração mínima e rejeitando respostas com erro parcial.
  - [`Client.GetACL`](#clientgetacl): Consulta os detalhes de uma regra de controle de acesso específica em uma agenda.
  - [`Client.GetCalendar`](#clientgetcalendar): Obtém os metadados principais de uma agenda, como título, descrição, localização e fuso horário.
  - [`Client.GetCalendarListEntry`](#clientgetcalendarlistentry): Lê as preferências pessoais de uma agenda na lista do usuário, como cores, lembretes padrão e apelido.
  - [`Client.GetCalendarProfile`](#clientgetcalendarprofile): Consulta o perfil de agenda do usuário usando a ferramenta descontinuada do Composio; prefira GetCalendarListEntry.
  - [`Client.GetColors`](#clientgetcolors): Retorna a paleta oficial de cores disponíveis para agendas e eventos no Google Agenda.
  - [`Client.GetCurrentDateTime`](#clientgetcurrentdatetime): Consulta a data e a hora atuais segundo o fuso horário informado.
  - [`Client.GetCurrentUser`](#clientgetcurrentuser): Obtém os dados básicos da conta Google Agenda vinculada à conexão ativa no Composio.
  - [`Client.GetEvent`](#clientgetevent): Busca todos os detalhes de um evento específico a partir do seu identificador.
  - [`Client.GetSetting`](#clientgetsetting): Lê o valor de uma configuração individual da conta no Google Agenda.
  - [`Client.ImportEvent`](#clientimportevent): Importa uma cópia privada de um evento existente usando seu iCalUID, sem disparar convites de criação.
  - [`Client.InsertACL`](#clientinsertacl): Cria uma nova regra de acesso para compartilhar uma agenda; quando SendNotifications é verdadeiro, envia e-mail avisando o destinatário.
  - [`Client.InsertCalendarListEntry`](#clientinsertcalendarlistentry): Adiciona uma agenda existente à lista pessoal do usuário autenticado com cor e apelido opcionais.
  - [`Client.ListACLs`](#clientlistacls): Lista todas as regras de compartilhamento configuradas em uma agenda, com suporte a paginação e sincronização incremental.
  - [`Client.ListBuildings`](#clientlistbuildings): Lista os prédios cadastrados na conta do Google Workspace.
  - [`Client.ListCalendarResources`](#clientlistcalendarresources): Lista salas de reunião e demais recursos agendáveis do Google Workspace.
  - [`Client.ListCalendars`](#clientlistcalendars): Lista as agendas vinculadas à conta conectada, podendo filtrar por nível mínimo de acesso ou sincronizar incrementalmente.
  - [`Client.ListEventInstances`](#clientlisteventinstances): Lista as ocorrências individuais expandidas de um evento recorrente dentro de um recorte opcional de datas.
  - [`Client.ListEvents`](#clientlistevents): Lista eventos de uma agenda com todos os filtros da API, incluindo propriedades estendidas, sincronização por SyncToken e seleção parcial de campos.
  - [`Client.ListEventsAllCalendars`](#clientlisteventsallcalendars): Consulta eventos em várias agendas da conta em uma única operação dentro de um intervalo obrigatório.
  - [`Client.ListSettings`](#clientlistsettings): Lista todas as configurações do usuário autenticado no Google Agenda, com suporte a sincronização incremental.
  - [`Client.ListSettingsLegacy`](#clientlistsettingslegacy): Lista configurações da agenda pela ferramenta descontinuada do Composio; prefira ListSettings em código novo.
  - [`Client.MoveEvent`](#clientmoveevent): Transfere um evento de uma agenda para outra e pode notificar os participantes por e-mail conforme SendUpdates.
  - [`Client.PatchACL`](#clientpatchacl): Atualiza parcialmente uma regra de acesso existente e pode enviar aviso por e-mail se SendNotifications for verdadeiro.
  - [`Client.PatchCalendar`](#clientpatchcalendar): Altera somente os campos informados nos metadados de uma agenda, mantendo intacto o restante.
  - [`Client.PatchCalendarListEntry`](#clientpatchcalendarlistentry): Atualiza parcialmente as preferências de exibição de uma agenda na lista pessoal do usuário.
  - [`Client.PatchEvent`](#clientpatchevent): Modifica apenas os campos preenchidos de um evento existente e pode enviar avisos por e-mail aos convidados conforme SendUpdates.
  - [`Client.QueryFreeBusy`](#clientqueryfreebusy): Consulta os blocos de horário ocupados em agendas ou grupos durante um período específico.
  - [`Client.QuickAddEvent`](#clientquickaddevent): Cria um evento interpretando uma frase em linguagem natural; pode disparar notificações por e-mail se SendUpdates estiver configurado.
  - [`Client.RemoveAttendee`](#clientremoveattendee): Remove um participante específico de um evento existente sem apagar o compromisso.
  - [`Client.RescheduleEvent`](#clientrescheduleevent): Move um evento existente para um novo horário sem apagar campos omitidos e envia avisos por e-mail aos convidados conforme SendUpdates.
  - [`Client.StopChannel`](#clientstopchannel): Encerra um canal ativo de notificações push para interromper o envio de webhooks pelo Google Agenda.
  - [`Client.SyncEvents`](#clientsyncevents): Executa sincronização incremental de eventos pela ferramenta descontinuada do Composio; prefira ListEvents com SyncToken.
  - [`Client.UpcomingEvents`](#clientupcomingevents): Lista próximos compromissos em ordem cronológica, expandindo séries recorrentes em ocorrências individuais.
  - [`Client.UpdateACL`](#clientupdateacl): Substitui completamente a permissão de uma regra de acesso existente e pode enviar e-mail de aviso quando SendNotifications é verdadeiro.
  - [`Client.UpdateCalendar`](#clientupdatecalendar): Substitui os metadados de uma agenda existente informando obrigatoriamente o título.
  - [`Client.UpdateCalendarListEntry`](#clientupdatecalendarlistentry): Substitui integralmente as configurações de exibição de uma agenda na lista pessoal do usuário.
  - [`Client.UpdateEvent`](#clientupdateevent): Atualiza um evento existente informando obrigatoriamente EventID e StartDatetime; envia avisos por e-mail aos convidados conforme SendUpdates.
  - [`Client.Version`](#clientversion): Retorna a versão do toolkit Google Calendar atualmente fixada no cliente.
  - [`Client.WatchACLs`](#clientwatchacls): Registra um canal de notificações push para avisar um endpoint HTTPS quando regras de acesso da agenda mudarem.
  - [`Client.WatchCalendarList`](#clientwatchcalendarlist): Abre um canal de notificações push para monitorar adições, remoções ou alterações na lista de agendas do usuário.
  - [`Client.WatchEvents`](#clientwatchevents): Registra um webhook para receber notificações sempre que eventos da agenda forem criados, alterados ou excluídos.
  - [`Client.WatchSettings`](#clientwatchsettings): Abre um canal de notificações push para receber avisos quando configurações da conta mudarem.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do Google Agenda enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão de usuário final enviado ao Composio em cada execução de ferramenta.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do toolkit Google Calendar usada nas execuções pelo Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Cria um cliente do Google Agenda reutilizando um cliente base do Composio já configurado.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do Google Agenda diretamente a partir das variáveis de ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado para executar as 50 ferramentas do Google Agenda no Composio e os 4 atalhos de alto nível (criar reunião, listar próximos eventos, buscar horários livres e reagendar evento). É seguro para uso concorrente.

### Client.BatchEvents

Executa várias operações de eventos em lote (como criar, atualizar ou apagar eventos permanentemente), sem retentativa automática.

**Quando usar:** Ao sincronizar dezenas de compromissos de uma vez reduzindo o número de chamadas individuais ao Composio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchEvents(ctx context.Context, in BatchEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.FailFast` | `*bool` | Não | Interrompe o processamento após o primeiro lote que devolver erro 4xx (exceto 404 em exclusão). |
| `in.Operations` | `[]json.RawMessage` | Sim | Lista de objetos JSON descrevendo cada operação a executar no lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto do lote com o log da execução e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: Parte ou todo o lote pode ter sido gravado no Google Agenda sem confirmação legível. Inspecione os eventos antes de reenviar o lote.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
failFast := true
op := json.RawMessage(`{"method":"DELETE","event_id":"evt_exemplo_01","calendar_id":"primary"}`)
res, _, err := client.BatchEvents(ctx, calendar.BatchEventsParams{
	Operations: []json.RawMessage{op},
	FailFast:   &failFast,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ClearCalendar

Apaga permanentemente todos os eventos da agenda principal da conta, sem possibilidade de desfazer.

**Quando usar:** Ao zerar completamente uma agenda principal de testes ou de uma conta dedicada antes de uma nova importação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ClearCalendar(ctx context.Context, in ClearCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda principal a limpar, normalmente "primary" ou o e-mail da conta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O envelope de execução do Composio confirmando o processamento da limpeza e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A limpeza pode ter sido aplicada mesmo sem resposta legível. Confira a agenda principal antes de repetir a chamada.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ClearCalendar(ctx, calendar.ClearCalendarParams{
	CalendarID: "primary",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateCalendar

Cria uma nova agenda secundária na conta conectada com título, fuso horário e descrição.

**Quando usar:** Ao separar compromissos de um projeto, equipe ou sala em uma agenda própria.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateCalendar(ctx context.Context, in CreateCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Summary` | `string` | Sim | Título exibido para a nova agenda. |
| `in.Location` | `string` | Não | Localização geográfica associada à agenda em texto livre. |
| `in.Timezone` | `string` | Não | Nome IANA do fuso horário padrão da agenda, como "America/Sao_Paulo". |
| `in.Description` | `string` | Não | Texto descritivo sobre a finalidade da nova agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os metadados brutos da agenda criada (incluindo o novo identificador) junto à resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateCalendar(ctx, calendar.CreateCalendarParams{
	Summary:     "Atendimentos Comerciais",
	Timezone:    "America/Sao_Paulo",
	Description: "Agenda dedicada às reuniões de demonstração.",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateEvent

Cria um evento em uma agenda usando os parâmetros diretos da ferramenta; quando SendUpdates está ativo e há convidados, envia convites por e-mail aos participantes.

**Quando usar:** Quando você precisa configurar recursos avançados como recorrência, propriedades estendidas, tempo de foco ou eventos de dia inteiro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateEvent(ctx context.Context, in CreateEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Summary` | `string` | Não | Título principal do compromisso. |
| `in.EndDate` | `string` | Não | Data final exclusiva (AAAA-MM-DD) para eventos de dia inteiro. |
| `in.Location` | `string` | Não | Endereço físico ou sala onde o encontro acontece. |
| `in.Timezone` | `string` | Não | Nome IANA do fuso horário usado para interpretar início e término. |
| `in.Attendees` | `[]json.RawMessage` | Não | Participantes convidados em formato JSON aceito pela ferramenta. |
| `in.EventType` | `string` | Não | Categoria imutável do evento, como "default", "focusTime" ou "outOfOffice". |
| `in.Reminders` | `json.RawMessage` | Não | Objeto JSON com lembretes personalizados ou uso do padrão da agenda. |
| `in.Recurrence` | `[]string` | Não | Linhas RRULE, EXRULE, RDATE ou EXDATE no padrão RFC 5545 para repetição. |
| `in.StartDate` | `string` | Não | Data inicial inclusiva (AAAA-MM-DD) para eventos de dia inteiro. |
| `in.Visibility` | `string` | Não | Nível de visibilidade do evento: "default", "public", "private" ou "confidential". |
| `in.CalendarID` | `string` | Não | Agenda de destino; quando omitida, a ferramenta usa "primary". |
| `in.Description` | `string` | Não | Detalhes ou pauta do compromisso. |
| `in.EndDatetime` | `string` | Não | Data e hora de término sem offset (AAAA-MM-DDTHH:MM:SS). |
| `in.SendUpdates` | `string` | Não | Define quem recebe aviso por e-mail sobre a criação: "all", "externalOnly" ou "none". |
| `in.Transparency` | `string` | Não | Indica se o evento bloqueia a agenda ("opaque") ou mantém livre ("transparent"). |
| `in.StartDatetime` | `string` | Não | Data e hora de início sem offset (AAAA-MM-DDTHH:MM:SS). |
| `in.GuestsCanModify` | `*bool` | Não | Autoriza convidados a alterar título, horário e demais campos do evento. |
| `in.ExcludeOrganizer` | `*bool` | Não | Quando verdadeiro, impede que o organizador seja adicionado automaticamente como convidado. |
| `in.BirthdayProperties` | `json.RawMessage` | Não | Propriedades extras quando o evento representa um aniversário. |
| `in.CreateMeetingRoom` | `*bool` | Não | Define se deve gerar sala do Google Meet; o padrão na ferramenta é verdadeiro. |
| `in.EventDurationHour` | `*int64` | Não | Duração em horas inteiras quando o término não é informado diretamente. |
| `in.ExtendedProperties` | `json.RawMessage` | Não | Metadados personalizados privados ou compartilhados gravados no evento. |
| `in.FocusTimeProperties` | `json.RawMessage` | Não | Configurações específicas para blocos de tempo de foco. |
| `in.GuestsCanInviteOthers` | `*bool` | Não | Permite que convidados chamem outras pessoas para o compromisso. |
| `in.OutOfOfficeProperties` | `json.RawMessage` | Não | Configurações para eventos de ausência, como recusa automática de convites. |
| `in.EventDurationMinutes` | `*int64` | Não | Parcela em minutos da duração, entre 0 e 59. |
| `in.GuestsCanSeeOtherGuests` | `*bool` | Não | Controla se convidados podem visualizar a lista completa de participantes. |
| `in.WorkingLocationProperties` | `json.RawMessage` | Não | Propriedades que informam o local de trabalho (escritório, casa ou personalizado). |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento criado no Google Agenda, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
comMeet := true
convidado := json.RawMessage(`"ana@example.com"`)
res, _, err := client.CreateEvent(ctx, calendar.CreateEventParams{
	CalendarID:        "primary",
	Summary:           "Revisão trimestral",
	StartDatetime:     "2027-02-10T14:00:00",
	EndDatetime:       "2027-02-10T15:00:00",
	Timezone:          "America/Sao_Paulo",
	Attendees:         []json.RawMessage{convidado},
	CreateMeetingRoom: &comMeet,
	SendUpdates:       "all",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateMeeting

Agenda uma reunião com conversão automática de fuso horário, convidados e opção explícita de Google Meet; envia convites por e-mail conforme SendUpdates.

**Quando usar:** No fluxo comum de marcar reuniões com hora marcada usando time.Time do Go sem montar JSON manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMeeting(ctx context.Context, req CreateMeetingRequest) (MeetingResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `req.CalendarID` | `string` | Não | Agenda onde a reunião será criada; assume "primary" quando vazio. |
| `req.Summary` | `string` | Não | Título obrigatório da reunião. |
| `req.Start` | `time.Time` | Não | Instante de início da reunião. |
| `req.End` | `time.Time` | Não | Instante de encerramento da reunião, obrigatoriamente posterior ao início. |
| `req.Description` | `string` | Não | Pauta ou observações exibidas no convite. |
| `req.Location` | `string` | Não | Sala física ou referência de local do encontro. |
| `req.TimeZone` | `string` | Não | Nome IANA do fuso horário de envio; quando vazio, usa a localização de Start ou "UTC". |
| `req.Attendees` | `[]string` | Não | E-mails dos participantes que serão convidados para a reunião. |
| `req.WithMeet` | `bool` | Não | Indica se a reunião deve incluir link do Google Meet; enviado sempre de forma explícita. |
| `req.SendUpdates` | `string` | Não | Política de envio de convites por e-mail: "all", "externalOnly" ou "none". |

**Retorno:** `(MeetingResult, error)`. Um MeetingResult tipado com EventID, horários interpretados, link web, link do Meet e o payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EventID` | `string` | Identificador único do evento criado ou atualizado. |
| `Summary` | `string` | Título confirmado para o evento. |
| `Start` | `time.Time` | Horário de início interpretado; permanece zerado se o payload vier sem fuso reconhecível. |
| `End` | `time.Time` | Horário de término interpretado; permanece zerado se o payload vier sem fuso reconhecível. |
| `HTMLLink` | `string` | Link web para abrir o compromisso no Google Agenda. |
| `MeetLink` | `string` | Endereço da sala do Google Meet gerada para o encontro, quando existir. |
| `Status` | `string` | Estado do compromisso retornado pelo Google Agenda. |
| `LogID` | `string` | Identificador da execução registrada no Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta devolvida pela ferramenta. |

**Erros para tratar:**

- `ErrEventResultUncertain`: A ferramenta concluiu sem devolver o identificador do evento. Confira a agenda antes de tentar agendar novamente para evitar reunião duplicada.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
inicio := time.Date(2027, 2, 12, 10, 0, 0, 0, time.UTC)
res, err := client.CreateMeeting(ctx, calendar.CreateMeetingRequest{
	CalendarID:  "primary",
	Summary:     "Alinhamento de produto",
	Start:       inicio,
	End:         inicio.Add(45 * time.Minute),
	TimeZone:    "America/Sao_Paulo",
	Attendees:   []string{"ana@example.com"},
	WithMeet:    true,
	SendUpdates: "all",
})
if err != nil {
	return err
}
fmt.Println(res.EventID, res.MeetLink)
```

### Client.DeleteACL

Apaga permanentemente uma regra de controle de acesso, revogando a permissão de compartilhamento da agenda.

**Quando usar:** Ao retirar o acesso de um colaborador, grupo ou domínio a uma agenda compartilhada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteACL(ctx context.Context, in DeleteACLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.RuleID` | `string` | Sim | Identificador da regra de acesso que será apagada. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda da qual a regra será removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado de execução do Composio confirmando a remoção da regra e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteACL(ctx, calendar.DeleteACLParams{
	CalendarID: "primary",
	RuleID:     "user:ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteCalendar

Exclui permanentemente uma agenda secundária e todos os seus compromissos, sem possibilidade de recuperação.

**Quando usar:** Ao encerrar definitivamente uma agenda secundária que não precisa mais ser mantida.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteCalendar(ctx context.Context, in DeleteCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda secundária que será apagada definitivamente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O envelope de execução do Composio e a resposta HTTP confirmando a exclusão da agenda.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A agenda pode já ter sido apagada no Google Agenda. Liste as agendas antes de repetir a exclusão.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteCalendar(ctx, calendar.DeleteCalendarParams{
	CalendarID: "cal_exemplo_01@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteCalendarListEntry

Remove uma agenda da lista pessoal do usuário autenticado, sem excluir a agenda para os demais participantes.

**Quando usar:** Ao cancelar a assinatura ou ocultar definitivamente uma agenda compartilhada da visualização do usuário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteCalendarListEntry(ctx context.Context, in DeleteCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda que deixará de aparecer na lista do usuário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução no Composio confirmando a retirada da lista e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteCalendarListEntry(ctx, calendar.DeleteCalendarListEntryParams{
	CalendarID: "cal_exemplo_01@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteEvent

Remove um evento da agenda e pode enviar avisos de cancelamento por e-mail aos convidados conforme SendUpdates.

**Quando usar:** Ao cancelar definitivamente um compromisso que não vai mais ocorrer.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteEvent(ctx context.Context, in DeleteEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.EventID` | `string` | Sim | Identificador único do evento a remover. |
| `in.CalendarID` | `string` | Não | Agenda onde o evento está gravado; usa "primary" se omitido. |
| `in.SendUpdates` | `string` | Não | Define quem recebe notificação de cancelamento por e-mail: "all", "externalOnly" ou "none". |
| `in.SendNotifications` | `*bool` | Não | Campo legado que controla avisos por e-mail na exclusão; prefira SendUpdates. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado de execução do Composio com o LogID da exclusão e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O evento pode ter sido excluído mesmo com a resposta ilegível. Consulte o evento antes de tentar apagar outra vez.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteEvent(ctx, calendar.DeleteEventParams{
	CalendarID:  "primary",
	EventID:     "evt_exemplo_01",
	SendUpdates: "all",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DuplicateCalendar

Cria uma nova agenda secundária informando apenas o título desejado.

**Quando usar:** Ao precisar abrir rapidamente uma agenda vazia com nome definido sem configurar descrição ou fuso horário no ato.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DuplicateCalendar(ctx context.Context, in DuplicateCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Summary` | `string` | Sim | Título atribuído à nova agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O payload JSON bruto da nova agenda criada, acompanhado do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DuplicateCalendar(ctx, calendar.DuplicateCalendarParams{
	Summary: "Agenda de Plantão",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FindEvent

Pesquisa eventos em uma agenda combinando termos de texto, intervalo de datas, ordenação e paginação.

**Quando usar:** Para localizar compromissos específicos pelo título, participante ou palavra-chave sem varrer a agenda inteira.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindEvent(ctx context.Context, in FindEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Query` | `string` | Não | Termos de busca livre comparados contra título, descrição, local e participantes. |
| `in.OrderBy` | `string` | Não | Critério de ordenação: "startTime" ou "updated". |
| `in.TimeMax` | `string` | Não | Limite superior exclusivo em RFC 3339 para o início dos eventos. |
| `in.TimeMin` | `string` | Não | Limite inferior exclusivo em RFC 3339 para o término dos eventos. |
| `in.PageToken` | `string` | Não | Cursor retornado na página anterior para continuar a leitura. |
| `in.CalendarID` | `string` | Não | Agenda pesquisada; assume "primary" se não informada. |
| `in.EventTypes` | `[]string` | Não | Tipos de evento aceitos no resultado, como "default" ou "outOfOffice". |
| `in.MaxResults` | `*int64` | Não | Limite máximo de eventos por página, de 1 a 2500. |
| `in.UpdatedMin` | `string` | Não | Retorna apenas eventos modificados após esse instante em RFC 3339. |
| `in.ShowDeleted` | `*bool` | Não | Inclui compromissos cancelados na listagem quando verdadeiro. |
| `in.SingleEvents` | `*bool` | Não | Expande séries recorrentes em ocorrências avulsas quando verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os eventos encontrados e eventual token de próxima página, mais a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
expandir := true
limite := int64(10)
res, _, err := client.FindEvent(ctx, calendar.FindEventParams{
	CalendarID:   "primary",
	Query:        "planejamento",
	TimeMin:      "2027-02-01T00:00:00Z",
	SingleEvents: &expandir,
	OrderBy:      "startTime",
	MaxResults:   &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FindFreeSlots

Consulta diretamente a ferramenta do Composio que calcula intervalos livres em uma ou mais agendas.

**Quando usar:** Quando você precisa do retorno bruto de disponibilidade ou quer controlar os limites de expansão de grupos e agendas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindFreeSlots(ctx context.Context, in FindFreeSlotsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Items` | `[]string` | Não | Identificadores das agendas verificadas no intervalo. |
| `in.TimeMax` | `string` | Não | Instante final da janela consultada em RFC 3339. |
| `in.TimeMin` | `string` | Não | Instante inicial da janela consultada em RFC 3339. |
| `in.Timezone` | `string` | Não | Nome IANA do fuso horário aplicado ao cálculo. |
| `in.GroupExpansionMax` | `*int64` | Não | Limite de agendas expandidas para cada grupo consultado. |
| `in.CalendarExpansionMax` | `*int64` | Não | Número máximo de agendas incluídas na expansão de disponibilidade. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O payload JSON bruto com as janelas livres e eventuais erros por agenda, junto à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.FindFreeSlots(ctx, calendar.FindFreeSlotsParams{
	Items:    []string{"primary", "ana@example.com"},
	TimeMin:  "2027-02-15T12:00:00Z",
	TimeMax:  "2027-02-15T21:00:00Z",
	Timezone: "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FreeSlots

Calcula os horários livres em comum entre uma ou mais agendas, filtrando pela duração mínima e rejeitando respostas com erro parcial.

**Quando usar:** Para oferecer opções reais de agendamento ao usuário sem cruzar manualmente os intervalos ocupados de cada participante.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FreeSlots(ctx context.Context, req FreeSlotsRequest) (FreeSlotsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `req.Calendars` | `[]string` | Não | Lista de agendas a cruzar; assume ["primary"] quando vazia. |
| `req.From` | `time.Time` | Não | Início obrigatório da janela de busca. |
| `req.Until` | `time.Time` | Não | Fim obrigatório da janela de busca, posterior a From. |
| `req.TimeZone` | `string` | Não | Nome IANA do fuso horário; usa a localização de From ou "UTC" se omitido. |
| `req.MinDuration` | `time.Duration` | Não | Descarta janelas livres menores que essa duração quando positiva. |

**Retorno:** `(FreeSlotsResult, error)`. Um FreeSlotsResult tipado contendo os blocos livres ordenados, o LogID e o JSON bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slots` | `[]TimeSlot` | Lista ordenada de janelas disponíveis que atendem à duração mínima. |
| `LogID` | `string` | Identificador do log de execução no Composio para depuração. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrFreeSlotsUnavailable`: Uma ou mais agendas consultadas retornaram erro no Google Agenda. Confirme as permissões de leitura antes de sugerir horários.
- `ErrUnrecognizedResponse`: O payload devolvido não trouxe lista de janelas livres em formato válido. Inspecione Raw e LogID.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
de := time.Date(2027, 2, 16, 12, 0, 0, 0, time.UTC)
res, err := client.FreeSlots(ctx, calendar.FreeSlotsRequest{
	Calendars:   []string{"primary", "ana@example.com"},
	From:        de,
	Until:       de.Add(8 * time.Hour),
	TimeZone:    "America/Sao_Paulo",
	MinDuration: 30 * time.Minute,
})
if err != nil {
	return err
}
fmt.Println(len(res.Slots))
```

### Client.GetACL

Consulta os detalhes de uma regra de controle de acesso específica em uma agenda.

**Quando usar:** Para conferir qual papel e escopo estão atribuídos a uma regra ACL conhecida antes de alterá-la.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetACL(ctx context.Context, in GetACLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.RuleID` | `string` | Sim | Identificador único da regra ACL desejada. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda proprietária da regra. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da regra ACL encontrada, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetACL(ctx, calendar.GetACLParams{
	CalendarID: "primary",
	RuleID:     "user:ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCalendar

Obtém os metadados principais de uma agenda, como título, descrição, localização e fuso horário.

**Quando usar:** Antes de criar eventos quando você precisa descobrir o fuso horário configurado na agenda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCalendar(ctx context.Context, in GetCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.CalendarID` | `string` | Não | Identificador da agenda a consultar; usa "primary" se omitido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os metadados da agenda e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetCalendar(ctx, calendar.GetCalendarParams{
	CalendarID: "primary",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCalendarListEntry

Lê as preferências pessoais de uma agenda na lista do usuário, como cores, lembretes padrão e apelido.

**Quando usar:** Para verificar como uma agenda aparece na conta conectada ou qual papel de acesso o usuário tem nela.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCalendarListEntry(ctx context.Context, in GetCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda na lista, como "primary" ou o e-mail da agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da entrada na lista de agendas do usuário junto à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetCalendarListEntry(ctx, calendar.GetCalendarListEntryParams{
	CalendarID: "primary",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCalendarProfile

Consulta o perfil de agenda do usuário usando a ferramenta descontinuada do Composio; prefira GetCalendarListEntry.

**Quando usar:** Apenas ao manter integrações legadas que ainda dependem do formato retornado por essa ferramenta antiga.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCalendarProfile(ctx context.Context, in GetCalendarProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in` | `GetCalendarProfileParams` | Sim | Estrutura de entrada sem campos exigidos pela assinatura da ferramenta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com o perfil retornado pela ferramenta legada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
var params calendar.GetCalendarProfileParams
res, _, err := client.GetCalendarProfile(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetColors

Retorna a paleta oficial de cores disponíveis para agendas e eventos no Google Agenda.

**Quando usar:** Para exibir um seletor de cores válido na interface ou mapear ColorID para códigos hexadecimais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetColors(ctx context.Context, in GetColorsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in` | `GetColorsParams` | Sim | Estrutura de entrada vazia exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto contendo os mapas de cores de agendas e de eventos, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
var params calendar.GetColorsParams
res, _, err := client.GetColors(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCurrentDateTime

Consulta a data e a hora atuais segundo o fuso horário informado.

**Quando usar:** Quando um fluxo automatizado precisa de uma referência atual de relógio no fuso do usuário antes de calcular janelas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCurrentDateTime(ctx context.Context, in GetCurrentDateTimeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Timezone` | `string` | Não | Nome IANA do fuso horário de referência, como "America/Sao_Paulo". |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com data e hora atuais no fuso solicitado e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetCurrentDateTime(ctx, calendar.GetCurrentDateTimeParams{
	Timezone: "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCurrentUser

Obtém os dados básicos da conta Google Agenda vinculada à conexão ativa no Composio.

**Quando usar:** Para identificar o e-mail e o fuso padrão da conta autenticada antes de exibir a agenda ao usuário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCurrentUser(ctx context.Context, in GetCurrentUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in` | `GetCurrentUserParams` | Sim | Estrutura de entrada vazia exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com informações da conta autenticada e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
var params calendar.GetCurrentUserParams
res, _, err := client.GetCurrentUser(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetEvent

Busca todos os detalhes de um evento específico a partir do seu identificador.

**Quando usar:** Para inspecionar convidados, status de confirmação, anexos ou link do Meet de um compromisso já conhecido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetEvent(ctx context.Context, in GetEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.EventID` | `string` | Sim | Identificador obrigatório do evento a consultar. |
| `in.TimeZone` | `string` | Não | Nome IANA do fuso horário usado para formatar as datas na resposta. |
| `in.CalendarID` | `string` | Não | Agenda onde o evento reside; assume "primary" quando vazio. |
| `in.MaxAttendees` | `*int64` | Não | Quantidade máxima de participantes retornados no corpo do evento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto completo do evento, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetEvent(ctx, calendar.GetEventParams{
	CalendarID: "primary",
	EventID:    "evt_exemplo_01",
	TimeZone:   "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSetting

Lê o valor de uma configuração individual da conta no Google Agenda.

**Quando usar:** Para descobrir uma preferência específica do usuário, como idioma, formato de 24 horas ou fuso horário padrão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSetting(ctx context.Context, in GetSettingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Setting` | `string` | Sim | Chave da configuração desejada, como "timezone", "locale" ou "format24HourTime". |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da configuração solicitada junto à resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetSetting(ctx, calendar.GetSettingParams{
	Setting: "timezone",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ImportEvent

Importa uma cópia privada de um evento existente usando seu iCalUID, sem disparar convites de criação.

**Quando usar:** Ao migrar eventos de outro sistema ou arquivo ICS preservando o identificador iCalendar original.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ImportEvent(ctx context.Context, in ImportEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.End` | `json.RawMessage` | Sim | Objeto JSON com a data ou data e hora de término exclusiva do evento. |
| `in.Start` | `json.RawMessage` | Sim | Objeto JSON com a data ou data e hora de início inclusiva do evento. |
| `in.Source` | `json.RawMessage` | Não | Objeto JSON identificando a origem externa do evento. |
| `in.Status` | `string` | Não | Estado inicial do evento importado, como "confirmed" ou "tentative". |
| `in.ColorID` | `string` | Não | Código da cor aplicada ao evento na agenda. |
| `in.ICalUid` | `string` | Sim | Identificador global único do evento no formato RFC 5545. |
| `in.Summary` | `string` | Não | Título do evento importado. |
| `in.Location` | `string` | Não | Localização geográfica ou endereço do evento. |
| `in.Sequence` | `*int64` | Não | Número de sequência do evento segundo o padrão iCalendar. |
| `in.Attendees` | `[]json.RawMessage` | Não | Participantes registrados no evento importado. |
| `in.Reminders` | `json.RawMessage` | Não | Configuração de lembretes do evento em JSON. |
| `in.Recurrence` | `[]string` | Não | Regras de recorrência no padrão RFC 5545. |
| `in.Visibility` | `string` | Não | Nível de privacidade do evento na agenda. |
| `in.Attachments` | `[]json.RawMessage` | Não | Anexos do evento em formato JSON. |
| `in.CalendarID` | `string` | Não | Agenda de destino; usa "primary" se não informada. |
| `in.Description` | `string` | Não | Texto descritivo do compromisso importado. |
| `in.Transparency` | `string` | Não | Define se o evento bloqueia horários ("opaque") ou não ("transparent"). |
| `in.GuestsCanModify` | `*bool` | Não | Indica se convidados podem editar o evento. |
| `in.ExtendedProperties` | `json.RawMessage` | Não | Metadados personalizados preservados na importação. |
| `in.SupportsAttachments` | `*bool` | Não | Informa que o cliente aceita anexos vinculados ao evento. |
| `in.ConferenceDataVersion` | `*int64` | Não | Versão do esquema de videoconferência suportada pelo chamador. |
| `in.GuestsCanInviteOthers` | `*bool` | Não | Indica se convidados podem adicionar outros participantes. |
| `in.GuestsCanSeeOtherGuests` | `*bool` | Não | Indica se convidados podem ver os demais participantes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento importado, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ImportEvent(ctx, calendar.ImportEventParams{
	CalendarID: "primary",
	ICalUid:    "evento-importado-01@example.com",
	Summary:    "Conferência anual",
	Start:      json.RawMessage(`{"dateTime":"2027-03-05T13:00:00Z"}`),
	End:        json.RawMessage(`{"dateTime":"2027-03-05T14:00:00Z"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InsertACL

Cria uma nova regra de acesso para compartilhar uma agenda; quando SendNotifications é verdadeiro, envia e-mail avisando o destinatário.

**Quando usar:** Ao conceder permissão de leitura, edição ou administração de uma agenda a outra pessoa, grupo ou domínio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertACL(ctx context.Context, in InsertACLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Role` | `string` | Sim | Nível de permissão concedido, como "reader", "writer", "owner" ou "freeBusyReader". |
| `in.Scope` | `json.RawMessage` | Sim | Objeto JSON definindo quem recebe o acesso (tipo e valor, como usuário, grupo ou domínio). |
| `in.CalendarID` | `string` | Sim | Agenda que receberá a nova regra de compartilhamento. |
| `in.SendNotifications` | `*bool` | Não | Quando verdadeiro, envia e-mail avisando sobre o compartilhamento da agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da regra ACL recém-criada e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
avisar := true
res, _, err := client.InsertACL(ctx, calendar.InsertACLParams{
	CalendarID:        "primary",
	Role:              "reader",
	Scope:             json.RawMessage(`{"type":"user","value":"ana@example.com"}`),
	SendNotifications: &avisar,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InsertCalendarListEntry

Adiciona uma agenda existente à lista pessoal do usuário autenticado com cor e apelido opcionais.

**Quando usar:** Para inscrever o usuário em uma agenda compartilhada ou de equipe já criada anteriormente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertCalendarListEntry(ctx context.Context, in InsertCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador obrigatório da agenda a inserir na lista. |
| `in.Hidden` | `*bool` | Não | Oculta a agenda na lista principal quando verdadeiro. |
| `in.ColorID` | `string` | Não | Identificador de cor pré-definida obtida pela paleta oficial. |
| `in.Selected` | `*bool` | Não | Marca a agenda como selecionada e visível na grade. |
| `in.BackgroundColor` | `string` | Não | Cor hexadecimal de fundo usada na interface web. |
| `in.ForegroundColor` | `string` | Não | Cor hexadecimal do texto exibido sobre o fundo da agenda. |
| `in.SummaryOverride` | `string` | Não | Apelido local escolhido pelo usuário para exibir a agenda. |
| `in.ColorRGBFormat` | `*bool` | Não | Ativa o uso de cores RGB personalizadas em vez de ColorID. |
| `in.DefaultReminders` | `[]json.RawMessage` | Não | Lembretes padrão aplicados aos novos eventos dessa agenda. |
| `in.NotificationSettings` | `json.RawMessage` | Não | Preferências de notificação do usuário para eventos dessa agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da entrada inserida na lista de agendas e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
visivel := true
res, _, err := client.InsertCalendarListEntry(ctx, calendar.InsertCalendarListEntryParams{
	ID:              "cal_exemplo_01@example.com",
	SummaryOverride: "Equipe de Operações",
	Selected:        &visivel,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListACLs

Lista todas as regras de compartilhamento configuradas em uma agenda, com suporte a paginação e sincronização incremental.

**Quando usar:** Para auditar quem tem permissão de leitura ou edição em uma agenda ou obter o RuleID antes de revogar um acesso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListACLs(ctx context.Context, in ListACLsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.PageToken` | `string` | Não | Cursor de paginação para continuar a leitura. |
| `in.SyncToken` | `string` | Não | Token incremental para trazer apenas alterações desde a última consulta. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda consultada. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de regras devolvidas por página. |
| `in.ShowDeleted` | `*bool` | Não | Inclui regras já removidas quando verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto contendo a coleção de regras ACL, tokens de paginação ou sincronização e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListACLs(ctx, calendar.ListACLsParams{
	CalendarID: "primary",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListBuildings

Lista os prédios cadastrados na conta do Google Workspace.

**Quando usar:** Em ambientes corporativos que precisam mapear salas de reunião por unidade física ou edifício.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListBuildings(ctx context.Context, in ListBuildingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Customer` | `string` | Não | Identificador da conta Google Workspace, normalmente "my_customer". |
| `in.PageToken` | `string` | Não | Token da página anterior para continuar a listagem. |
| `in.MaxResults` | `*int64` | Não | Número máximo de prédios retornados por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os prédios encontrados e eventual cursor de página, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListBuildings(ctx, calendar.ListBuildingsParams{
	Customer:   "my_customer",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListCalendarResources

Lista salas de reunião e demais recursos agendáveis do Google Workspace.

**Quando usar:** Para montar um catálogo de salas disponíveis que podem ser convidadas em eventos corporativos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCalendarResources(ctx context.Context, in ListCalendarResourcesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Query` | `string` | Não | Expressão de filtro para localizar recursos específicos. |
| `in.OrderBy` | `string` | Não | Campo e direção de ordenação dos recursos. |
| `in.Customer` | `string` | Não | Identificador da conta Google Workspace, como "my_customer". |
| `in.PageToken` | `string` | Não | Token para buscar a próxima página de resultados. |
| `in.MaxResults` | `*int64` | Não | Limite de recursos devolvidos em cada página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os recursos retornados, paginação e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListCalendarResources(ctx, calendar.ListCalendarResourcesParams{
	Customer:   "my_customer",
	Query:      "Sala",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListCalendars

Lista as agendas vinculadas à conta conectada, podendo filtrar por nível mínimo de acesso ou sincronizar incrementalmente.

**Quando usar:** Para permitir que o usuário escolha em qual agenda criar compromissos ou consultar horários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCalendars(ctx context.Context, in ListCalendarsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.PageToken` | `string` | Não | Token de paginação para avançar na listagem. |
| `in.SyncToken` | `string` | Não | Token incremental para consultar somente mudanças recentes. |
| `in.MaxResults` | `*int64` | Não | Limite de agendas retornadas por página. |
| `in.ShowHidden` | `*bool` | Não | Inclui agendas marcadas como ocultas na interface. |
| `in.ShowDeleted` | `*bool` | Não | Inclui agendas removidas na resposta quando verdadeiro. |
| `in.MinAccessRole` | `string` | Não | Filtra agendas cujo nível mínimo de acesso seja "freeBusyReader", "reader", "writer" ou "owner". |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com as agendas da lista do usuário, tokens de página ou sincronização e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListCalendars(ctx, calendar.ListCalendarsParams{
	MinAccessRole: "writer",
	MaxResults:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListEventInstances

Lista as ocorrências individuais expandidas de um evento recorrente dentro de um recorte opcional de datas.

**Quando usar:** Quando você precisa localizar o identificador de uma ocorrência específica de uma série semanal para editar só aquele dia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListEventInstances(ctx context.Context, in ListEventInstancesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.EventID` | `string` | Sim | Identificador obrigatório do evento recorrente principal. |
| `in.TimeMax` | `string` | Não | Limite superior exclusivo em RFC 3339 para o início das ocorrências. |
| `in.TimeMin` | `string` | Não | Limite inferior inclusivo em RFC 3339 para o término das ocorrências. |
| `in.TimeZone` | `string` | Não | Nome IANA do fuso horário usado ao formatar as datas devolvidas. |
| `in.PageToken` | `string` | Não | Cursor para buscar a página seguinte. |
| `in.CalendarID` | `string` | Sim | Agenda onde o evento recorrente está cadastrado. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de ocorrências por página. |
| `in.ShowDeleted` | `*bool` | Não | Inclui ocorrências canceladas no retorno. |
| `in.MaxAttendees` | `*int64` | Não | Limite de participantes incluídos em cada ocorrência. |
| `in.OriginalStart` | `string` | Não | Filtra pela data e hora originais de uma ocorrência específica. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com as ocorrências da série recorrente e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ListEventInstances(ctx, calendar.ListEventInstancesParams{
	CalendarID: "primary",
	EventID:    "evt_recorrente_01",
	TimeMin:    "2027-02-01T00:00:00Z",
	TimeMax:    "2027-03-01T00:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListEvents

Lista eventos de uma agenda com todos os filtros da API, incluindo propriedades estendidas, sincronização por SyncToken e seleção parcial de campos.

**Quando usar:** Quando o atalho UpcomingEvents não basta e você precisa de SyncToken, filtros por propriedade estendida ou resposta bruta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListEvents(ctx context.Context, in ListEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Query` | `string` | Não | Termos de busca textual livre nos campos do evento. |
| `in.Fields` | `string` | Não | Seletor de resposta parcial do Google para reduzir os campos trafegados. |
| `in.ICalUid` | `string` | Não | Filtra pelo identificador iCalendar do evento. |
| `in.OrderBy` | `string` | Não | Ordenação dos resultados: "startTime" (exige SingleEvents verdadeiro) ou "updated". |
| `in.TimeMax` | `string` | Não | Limite superior exclusivo em RFC 3339 para o início dos eventos. |
| `in.TimeMin` | `string` | Não | Limite inferior exclusivo em RFC 3339 para o término dos eventos. |
| `in.TimeZone` | `string` | Não | Nome IANA do fuso horário usado na formatação das datas. |
| `in.PageToken` | `string` | Não | Token de paginação devolvido pela chamada anterior. |
| `in.SyncToken` | `string` | Não | Token incremental para receber apenas alterações desde a última listagem. |
| `in.CalendarID` | `string` | Não | Agenda consultada; usa "primary" quando omitida. |
| `in.EventTypes` | `[]string` | Não | Filtra os tipos de evento desejados. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de eventos por página. |
| `in.UpdatedMin` | `string` | Não | Retorna somente eventos alterados após o instante informado em RFC 3339. |
| `in.ShowDeleted` | `*bool` | Não | Inclui eventos com status cancelado na resposta. |
| `in.MaxAttendees` | `*int64` | Não | Limite de convidados retornados em cada item. |
| `in.SingleEvents` | `*bool` | Não | Expande eventos recorrentes em ocorrências individuais. |
| `in.AlwaysIncludeEmail` | `*bool` | Não | Campo legado ignorado pela API atual. |
| `in.ShowHiddenInvitations` | `*bool` | Não | Inclui convites ocultos na listagem. |
| `in.SharedExtendedProperty` | `string` | Não | Filtro por propriedade estendida compartilhada no formato chave=valor. |
| `in.PrivateExtendedProperty` | `string` | Não | Filtro por propriedade estendida privada no formato chave=valor. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com a lista de eventos, tokens de continuação e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
expandir := true
res, _, err := client.ListEvents(ctx, calendar.ListEventsParams{
	CalendarID:   "primary",
	TimeMin:      "2027-02-01T00:00:00Z",
	TimeMax:      "2027-02-28T23:59:59Z",
	SingleEvents: &expandir,
	OrderBy:      "startTime",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListEventsAllCalendars

Consulta eventos em várias agendas da conta em uma única operação dentro de um intervalo obrigatório.

**Quando usar:** Para montar uma visão consolidada do dia ou da semana combinando agenda principal e agendas secundárias.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListEventsAllCalendars(ctx context.Context, in ListEventsAllCalendarsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Q` | `string` | Não | Texto livre para filtrar compromissos em campos padrão. |
| `in.TimeMax` | `string` | Sim | Limite superior exclusivo obrigatório em RFC 3339. |
| `in.TimeMin` | `string` | Sim | Limite inferior exclusivo obrigatório em RFC 3339. |
| `in.EventTypes` | `[]string` | Não | Tipos de evento incluídos no resultado. |
| `in.CalendarIDs` | `[]string` | Não | Lista opcional com até 50 agendas específicas para restringir a busca. |
| `in.ShowDeleted` | `*bool` | Não | Inclui eventos cancelados quando verdadeiro. |
| `in.SingleEvents` | `*bool` | Não | Expande séries recorrentes em ocorrências individuais. |
| `in.ResponseDetail` | `string` | Não | Nível de detalhamento devolvido para cada evento. |
| `in.MaxResultsPerCalendar` | `*int64` | Não | Limite de eventos solicitados por página em cada agenda (1 a 2500). |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto agrupando os eventos encontrados nas agendas consultadas e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
expandir := true
res, _, err := client.ListEventsAllCalendars(ctx, calendar.ListEventsAllCalendarsParams{
	TimeMin:      "2027-02-10T00:00:00Z",
	TimeMax:      "2027-02-17T23:59:59Z",
	CalendarIDs:  []string{"primary"},
	SingleEvents: &expandir,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListSettings

Lista todas as configurações do usuário autenticado no Google Agenda, com suporte a sincronização incremental.

**Quando usar:** Para carregar de uma só vez preferências de idioma, fuso horário, início da semana e formato de data da conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSettings(ctx context.Context, in ListSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.PageToken` | `string` | Não | Cursor de paginação da consulta anterior. |
| `in.SyncToken` | `string` | Não | Token para sincronizar somente preferências alteradas. |
| `in.MaxResults` | `*int64` | Não | Limite de configurações devolvidas por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com as preferências da conta, tokens de paginação ou sincronização e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListSettings(ctx, calendar.ListSettingsParams{
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListSettingsLegacy

Lista configurações da agenda pela ferramenta descontinuada do Composio; prefira ListSettings em código novo.

**Quando usar:** Somente ao sustentar integrações antigas que ainda esperam o formato da ferramenta anterior.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSettingsLegacy(ctx context.Context, in ListSettingsLegacyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.PageToken` | `string` | Não | Cursor para solicitar a página seguinte. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de configurações por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto devolvido pela ferramenta legada de configurações e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListSettingsLegacy(ctx, calendar.ListSettingsLegacyParams{
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.MoveEvent

Transfere um evento de uma agenda para outra e pode notificar os participantes por e-mail conforme SendUpdates.

**Quando usar:** Quando um compromisso foi criado na agenda errada ou precisa mudar de responsável entre agendas da organização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveEvent(ctx context.Context, in MoveEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.EventID` | `string` | Sim | Identificador do evento que será movido. |
| `in.CalendarID` | `string` | Sim | Identificador da agenda de origem. |
| `in.Destination` | `string` | Sim | Identificador da agenda de destino que passará a abrigar o evento. |
| `in.SendUpdates` | `string` | Não | Define quem recebe e-mail sobre a transferência: "all", "externalOnly" ou "none". |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento já na agenda de destino, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.MoveEvent(ctx, calendar.MoveEventParams{
	CalendarID:  "primary",
	EventID:     "evt_exemplo_01",
	Destination: "cal_exemplo_01@example.com",
	SendUpdates: "none",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PatchACL

Atualiza parcialmente uma regra de acesso existente e pode enviar aviso por e-mail se SendNotifications for verdadeiro.

**Quando usar:** Para trocar apenas o papel de acesso de um usuário sem reenviar todos os campos da regra ACL.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchACL(ctx context.Context, in PatchACLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Role` | `string` | Não | Novo nível de acesso atribuído quando informado. |
| `in.Scope` | `json.RawMessage` | Não | Novo escopo em JSON caso precise alterar o destinatário da permissão. |
| `in.RuleID` | `string` | Sim | Identificador da regra existente que será ajustada. |
| `in.CalendarID` | `string` | Sim | Agenda à qual a regra pertence. |
| `in.SendNotifications` | `*bool` | Não | Envia aviso por e-mail sobre a alteração de compartilhamento quando verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da regra ACL modificada e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
avisar := false
res, _, err := client.PatchACL(ctx, calendar.PatchACLParams{
	CalendarID:        "primary",
	RuleID:            "user:ana@example.com",
	Role:              "writer",
	SendNotifications: &avisar,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PatchCalendar

Altera somente os campos informados nos metadados de uma agenda, mantendo intacto o restante.

**Quando usar:** Para renomear uma agenda ou corrigir seu fuso horário sem precisar ler e reenviar todos os campos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchCalendar(ctx context.Context, in PatchCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Summary` | `string` | Não | Novo título da agenda; não pode ser vazio quando enviado. |
| `in.Location` | `string` | Não | Nova localização geográfica da agenda. |
| `in.Timezone` | `string` | Não | Novo fuso horário IANA da agenda. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda a editar. |
| `in.Description` | `string` | Não | Nova descrição da agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os metadados atualizados da agenda e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.PatchCalendar(ctx, calendar.PatchCalendarParams{
	CalendarID: "cal_exemplo_01@example.com",
	Summary:    "Agenda Comercial 2027",
	Timezone:   "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PatchCalendarListEntry

Atualiza parcialmente as preferências de exibição de uma agenda na lista pessoal do usuário.

**Quando usar:** Para trocar cor, apelido ou visibilidade de uma agenda na lista sem sobrescrever lembretes nem notificações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchCalendarListEntry(ctx context.Context, in PatchCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Hidden` | `*bool` | Não | Define se a agenda fica oculta na lista. |
| `in.ColorID` | `string` | Não | Novo código de cor pré-definida da paleta oficial. |
| `in.Selected` | `*bool` | Não | Controla se os eventos da agenda aparecem marcados na grade. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda na lista. |
| `in.ColorRGBFormat` | `*bool` | Não | Habilita o uso de cores RGB personalizadas. |
| `in.BackgroundColor` | `string` | Não | Nova cor hexadecimal de fundo na interface web. |
| `in.ForegroundColor` | `string` | Não | Nova cor hexadecimal de texto na interface web. |
| `in.SummaryOverride` | `string` | Não | Novo apelido local exibido apenas para o usuário. |
| `in.DefaultReminders` | `[]json.RawMessage` | Não | Nova lista de lembretes padrão para a agenda. |
| `in.NotificationSettings` | `json.RawMessage` | Não | Ajuste das notificações recebidas para a agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da entrada atualizada na lista de agendas e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
visivel := true
res, _, err := client.PatchCalendarListEntry(ctx, calendar.PatchCalendarListEntryParams{
	CalendarID:      "primary",
	SummaryOverride: "Minha Agenda Principal",
	Selected:        &visivel,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PatchEvent

Modifica apenas os campos preenchidos de um evento existente e pode enviar avisos por e-mail aos convidados conforme SendUpdates.

**Quando usar:** Para alterar título, local, resposta RSVP ou horários de um evento mantendo preservados os campos que você não enviou.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchEvent(ctx context.Context, in PatchEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Source` | `json.RawMessage` | Não | Metadados da origem externa do evento. |
| `in.Status` | `string` | Não | Novo status do evento, como "confirmed" ou "tentative". |
| `in.Summary` | `string` | Não | Novo título do evento. |
| `in.ColorID` | `string` | Não | Código numérico de cor do evento entre 1 e 11. |
| `in.EndTime` | `string` | Não | Novo horário de término em formato RFC 3339. |
| `in.EventID` | `string` | Sim | Identificador obrigatório do evento a modificar. |
| `in.Location` | `string` | Não | Novo endereço físico ou link de sala. |
| `in.Sequence` | `*int64` | Não | Número de sequência iCalendar da revisão. |
| `in.Timezone` | `string` | Não | Nome IANA do fuso horário para os novos horários. |
| `in.Attendees` | `[]string` | Não | E-mails dos participantes que substituirão a lista atual quando enviados. |
| `in.Reminders` | `json.RawMessage` | Não | Configuração de lembretes em JSON. |
| `in.Recurrence` | `[]string` | Não | Novas regras RFC 5545 para eventos recorrentes. |
| `in.StartTime` | `string` | Não | Novo horário de início em formato RFC 3339. |
| `in.Visibility` | `string` | Não | Novo nível de visibilidade do evento. |
| `in.Attachments` | `[]json.RawMessage` | Não | Lista de anexos do evento em JSON (até 25 itens). |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda do evento. |
| `in.Description` | `string` | Não | Nova descrição do compromisso, podendo conter HTML. |
| `in.SendUpdates` | `string` | Não | Define quem recebe e-mail sobre a atualização: "all", "externalOnly" ou "none". |
| `in.Transparency` | `string` | Não | Define se o horário fica ocupado ("opaque") ou livre ("transparent"). |
| `in.MaxAttendees` | `*int64` | Não | Limite de convidados devolvidos na resposta da atualização. |
| `in.RsvpResponse` | `string` | Não | Resposta de presença do usuário autenticado, como "accepted" ou "declined". |
| `in.ConferenceData` | `json.RawMessage` | Não | Objeto JSON com dados de videoconferência do evento. |
| `in.AttendeesOmitted` | `*bool` | Não | Sinaliza se parte dos participantes foi omitida na representação. |
| `in.GuestsCanModify` | `*bool` | Não | Define se convidados podem alterar o compromisso. |
| `in.AnyoneCanAddSelf` | `*bool` | Não | Permite que qualquer pessoa se adicione como convidada quando verdadeiro. |
| `in.ExtendedProperties` | `json.RawMessage` | Não | Propriedades estendidas personalizadas em JSON. |
| `in.SupportsAttachments` | `*bool` | Não | Informa suporte a anexos na requisição. |
| `in.FocusTimeProperties` | `json.RawMessage` | Não | Configurações específicas de tempo de foco. |
| `in.ConferenceDataVersion` | `*int64` | Não | Versão do suporte a dados de conferência do cliente. |
| `in.GuestsCanInviteOthers` | `*bool` | Não | Define se convidados podem convidar outras pessoas. |
| `in.OutOfOfficeProperties` | `json.RawMessage` | Não | Configurações específicas de ausência. |
| `in.GuestsCanSeeOtherGuests` | `*bool` | Não | Define se convidados enxergam a lista de participantes. |
| `in.WorkingLocationProperties` | `json.RawMessage` | Não | Propriedades atualizadas de local de trabalho. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento atualizado, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.PatchEvent(ctx, calendar.PatchEventParams{
	CalendarID:  "primary",
	EventID:     "evt_exemplo_01",
	Summary:     "Revisão trimestral (sala 2)",
	SendUpdates: "all",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QueryFreeBusy

Consulta os blocos de horário ocupados em agendas ou grupos durante um período específico.

**Quando usar:** Quando você quer receber exatamente os intervalos ocupados reportados pelo Google para aplicar sua própria lógica de agenda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryFreeBusy(ctx context.Context, in QueryFreeBusyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Items` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON identificando cada agenda ou grupo (ex.: {"id":"primary"}). |
| `in.TimeMax` | `string` | Sim | Fim do intervalo em RFC 3339. |
| `in.TimeMin` | `string` | Sim | Início do intervalo em RFC 3339. |
| `in.TimeZone` | `string` | Não | Nome IANA do fuso horário usado na resposta. |
| `in.GroupExpansionMax` | `*int64` | Não | Limite máximo de agendas retornadas por grupo. |
| `in.CalendarExpansionMax` | `*int64` | Não | Limite máximo de agendas expandidas na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os períodos ocupados e eventuais erros por agenda, junto à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
item := json.RawMessage(`{"id":"primary"}`)
res, _, err := client.QueryFreeBusy(ctx, calendar.QueryFreeBusyParams{
	Items:    []json.RawMessage{item},
	TimeMin:  "2027-02-18T12:00:00Z",
	TimeMax:  "2027-02-18T21:00:00Z",
	TimeZone: "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QuickAddEvent

Cria um evento interpretando uma frase em linguagem natural; pode disparar notificações por e-mail se SendUpdates estiver configurado.

**Quando usar:** Ao transformar rapidamente um comando curto digitado pelo usuário em um compromisso na agenda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QuickAddEvent(ctx context.Context, in QuickAddEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Text` | `string` | Sim | Frase obrigatória descrevendo o evento, como "Almoço com Ana amanhã às 12h30". |
| `in.CalendarID` | `string` | Não | Agenda de destino; assume "primary" quando omitida. |
| `in.SendUpdates` | `string` | Não | Controla o envio de e-mails de notificação: "all", "externalOnly" ou "none". |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento gerado a partir do texto e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.QuickAddEvent(ctx, calendar.QuickAddEventParams{
	CalendarID:  "primary",
	Text:        "Café com a equipe amanhã às 10h",
	SendUpdates: "none",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RemoveAttendee

Remove um participante específico de um evento existente sem apagar o compromisso.

**Quando usar:** Quando um convidado não precisa mais participar de uma reunião que continua confirmada para os demais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveAttendee(ctx context.Context, in RemoveAttendeeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.EventID` | `string` | Sim | Identificador obrigatório do evento. |
| `in.CalendarID` | `string` | Não | Agenda do evento; usa "primary" se não informada. |
| `in.AttendeeEmail` | `string` | Sim | Endereço de e-mail obrigatório do convidado a remover. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento sem o participante removido e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.RemoveAttendee(ctx, calendar.RemoveAttendeeParams{
	CalendarID:    "primary",
	EventID:       "evt_exemplo_01",
	AttendeeEmail: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RescheduleEvent

Move um evento existente para um novo horário sem apagar campos omitidos e envia avisos por e-mail aos convidados conforme SendUpdates.

**Quando usar:** Para remarcar uma reunião usando time.Time do Go com conversão de fuso horário e retorno tipado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RescheduleEvent(ctx context.Context, req RescheduleEventRequest) (MeetingResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `req.CalendarID` | `string` | Não | Agenda onde o evento está salvo; assume "primary" quando vazio. |
| `req.EventID` | `string` | Não | Identificador obrigatório do evento a reagendar. |
| `req.Start` | `time.Time` | Não | Novo instante de início. |
| `req.End` | `time.Time` | Não | Novo instante de término, posterior ao novo início. |
| `req.TimeZone` | `string` | Não | Nome IANA do fuso horário; usa a localização de Start ou "UTC" se omitido. |
| `req.Summary` | `string` | Não | Novo título opcional; deixe vazio para preservar o atual. |
| `req.Description` | `string` | Não | Nova descrição opcional; deixe vazio para manter a atual. |
| `req.Location` | `string` | Não | Novo local opcional; deixe vazio para manter o atual. |
| `req.SendUpdates` | `string` | Não | Controla avisos por e-mail sobre a mudança: "all", "externalOnly" ou "none". |

**Retorno:** `(MeetingResult, error)`. Um MeetingResult tipado com EventID, novos horários interpretados, links e o JSON bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EventID` | `string` | Identificador único do evento criado ou atualizado. |
| `Summary` | `string` | Título confirmado para o evento. |
| `Start` | `time.Time` | Horário de início interpretado; permanece zerado se o payload vier sem fuso reconhecível. |
| `End` | `time.Time` | Horário de término interpretado; permanece zerado se o payload vier sem fuso reconhecível. |
| `HTMLLink` | `string` | Link web para abrir o compromisso no Google Agenda. |
| `MeetLink` | `string` | Endereço da sala do Google Meet gerada para o encontro, quando existir. |
| `Status` | `string` | Estado do compromisso retornado pelo Google Agenda. |
| `LogID` | `string` | Identificador da execução registrada no Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta devolvida pela ferramenta. |

**Erros para tratar:**

- `ErrEventResultUncertain`: A atualização terminou sem retornar o identificador do evento. Confira o compromisso na agenda antes de repetir o reagendamento.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
novoInicio := time.Date(2027, 2, 19, 15, 0, 0, 0, time.UTC)
res, err := client.RescheduleEvent(ctx, calendar.RescheduleEventRequest{
	CalendarID:  "primary",
	EventID:     "evt_exemplo_01",
	Start:       novoInicio,
	End:         novoInicio.Add(time.Hour),
	TimeZone:    "America/Sao_Paulo",
	SendUpdates: "all",
})
if err != nil {
	return err
}
fmt.Println(res.EventID, res.Start)
```

### Client.StopChannel

Encerra um canal ativo de notificações push para interromper o envio de webhooks pelo Google Agenda.

**Quando usar:** Ao desativar uma integração ou substituir um canal de monitoramento antes da expiração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) StopChannel(ctx context.Context, in StopChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do canal criado anteriormente. |
| `in.Token` | `string` | Não | Token opcional enviado junto às notificações para verificação. |
| `in.ResourceID` | `string` | Sim | Identificador opaco do recurso monitorado devolvido na criação do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado de execução do Composio confirmando o encerramento do canal e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.StopChannel(ctx, calendar.StopChannelParams{
	ID:         "canal_exemplo_01",
	ResourceID: "recurso_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SyncEvents

Executa sincronização incremental de eventos pela ferramenta descontinuada do Composio; prefira ListEvents com SyncToken.

**Quando usar:** Apenas em integrações antigas que ainda dependem diretamente do slug legado de sincronização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SyncEvents(ctx context.Context, in SyncEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.PageToken` | `string` | Não | Cursor de paginação da resposta anterior. |
| `in.SyncToken` | `string` | Não | Token incremental para trazer somente mudanças desde a última execução. |
| `in.CalendarID` | `string` | Não | Agenda sincronizada; usa "primary" se omitida. |
| `in.EventTypes` | `[]string` | Não | Tipos de evento filtrados na sincronização. |
| `in.MaxResults` | `*int64` | Não | Limite de eventos retornados por página (até 2500). |
| `in.SingleEvents` | `*bool` | Não | Expande séries recorrentes em ocorrências individuais quando verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com as alterações de eventos e o próximo token de sincronização, mais a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
limite := int64(100)
res, _, err := client.SyncEvents(ctx, calendar.SyncEventsParams{
	CalendarID: "primary",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpcomingEvents

Lista próximos compromissos em ordem cronológica, expandindo séries recorrentes em ocorrências individuais.

**Quando usar:** Para exibir a agenda do dia ou da semana em telas, resumos diários ou bots sem interpretar manualmente o JSON do Google.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpcomingEvents(ctx context.Context, req UpcomingEventsRequest) (UpcomingEventsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `req.CalendarID` | `string` | Não | Agenda consultada; usa "primary" quando vazio. |
| `req.From` | `time.Time` | Não | Início inclusivo do período; assume o instante atual em UTC quando zerado. |
| `req.Until` | `time.Time` | Não | Fim exclusivo opcional do período; quando preenchido, deve ser posterior a From. |
| `req.MaxResults` | `int` | Não | Limite opcional de eventos por página. |
| `req.Query` | `string` | Não | Texto livre para filtrar compromissos. |
| `req.TimeZone` | `string` | Não | Nome IANA do fuso horário para formatar datas e interpretar horários sem offset. |
| `req.PageToken` | `string` | Não | Cursor de paginação obtido na chamada anterior. |

**Retorno:** `(UpcomingEventsResult, error)`. Um UpcomingEventsResult tipado com a lista de EventSummary, NextPageToken, LogID e payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `[]EventSummary` | Lista de eventos normalizados ordenados pelo horário de início. |
| `NextPageToken` | `string` | Token para buscar a próxima página quando houver mais compromissos. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original retornado pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A resposta veio sem lista reconhecida de eventos ou com item inválido. Examine Raw e LogID no resultado.
- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
agora := time.Now().UTC()
res, err := client.UpcomingEvents(ctx, calendar.UpcomingEventsRequest{
	CalendarID: "primary",
	From:       agora,
	Until:      agora.Add(7 * 24 * time.Hour),
	MaxResults: 20,
	TimeZone:   "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(len(res.Events))
```

### Client.UpdateACL

Substitui completamente a permissão de uma regra de acesso existente e pode enviar e-mail de aviso quando SendNotifications é verdadeiro.

**Quando usar:** Quando você deseja sobrescrever integralmente uma regra ACL conhecida com um novo papel.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateACL(ctx context.Context, in UpdateACLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Role` | `string` | Sim | Novo nível de acesso obrigatório para a regra. |
| `in.RuleID` | `string` | Sim | Identificador obrigatório da regra ACL a atualizar. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda. |
| `in.SendNotifications` | `*bool` | Não | Quando verdadeiro, envia e-mail comunicando a alteração de acesso. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da regra ACL atualizada e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
avisar := true
res, _, err := client.UpdateACL(ctx, calendar.UpdateACLParams{
	CalendarID:        "primary",
	RuleID:            "user:ana@example.com",
	Role:              "writer",
	SendNotifications: &avisar,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateCalendar

Substitui os metadados de uma agenda existente informando obrigatoriamente o título.

**Quando usar:** Ao regravar de forma completa título, descrição, localização e fuso horário de uma agenda secundária.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateCalendar(ctx context.Context, in UpdateCalendarParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Summary` | `string` | Sim | Novo título obrigatório da agenda. |
| `in.Location` | `string` | Não | Nova localização geográfica. |
| `in.TimeZone` | `string` | Não | Novo fuso horário IANA da agenda. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda a atualizar. |
| `in.Description` | `string` | Não | Nova descrição completa da agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com o estado final da agenda atualizada e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateCalendar(ctx, calendar.UpdateCalendarParams{
	CalendarID: "cal_exemplo_01@example.com",
	Summary:    "Eventos Institucionais",
	TimeZone:   "America/Sao_Paulo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateCalendarListEntry

Substitui integralmente as configurações de exibição de uma agenda na lista pessoal do usuário.

**Quando usar:** Quando você já possui o conjunto completo de cores, apelido e lembretes padrão e quer aplicá-lo de uma vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateCalendarListEntry(ctx context.Context, in UpdateCalendarListEntryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Hidden` | `*bool` | Não | Define se a agenda permanece oculta na lista. |
| `in.ColorID` | `string` | Não | Código da cor na paleta oficial do Google Agenda. |
| `in.Selected` | `*bool` | Não | Define se a agenda aparece marcada na grade. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda na lista. |
| `in.ColorRGBFormat` | `*bool` | Não | Ativa a gravação de cores em formato RGB. |
| `in.BackgroundColor` | `string` | Não | Cor hexadecimal de fundo na interface web. |
| `in.ForegroundColor` | `string` | Não | Cor hexadecimal de primeiro plano na interface web. |
| `in.SummaryOverride` | `string` | Não | Apelido personalizado da agenda para o usuário. |
| `in.DefaultReminders` | `[]json.RawMessage` | Não | Lista completa de lembretes padrão da agenda. |
| `in.NotificationSettings` | `json.RawMessage` | Não | Configuração completa de notificações da agenda. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto da entrada atualizada na lista de agendas e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
visivel := true
res, _, err := client.UpdateCalendarListEntry(ctx, calendar.UpdateCalendarListEntryParams{
	CalendarID:      "primary",
	SummaryOverride: "Agenda Principal",
	Selected:        &visivel,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateEvent

Atualiza um evento existente informando obrigatoriamente EventID e StartDatetime; envia avisos por e-mail aos convidados conforme SendUpdates.

**Quando usar:** Quando você quer substituir os campos principais de um compromisso pela ferramenta direta de atualização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateEvent(ctx context.Context, in UpdateEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Summary` | `string` | Não | Novo título do evento. |
| `in.EventID` | `string` | Sim | Identificador obrigatório do evento a atualizar. |
| `in.Location` | `string` | Não | Novo endereço físico ou virtual. |
| `in.Timezone` | `string` | Não | Nome IANA do fuso horário aplicado aos horários. |
| `in.Attendees` | `[]json.RawMessage` | Não | Lista completa de convidados em JSON que ficará gravada no evento. |
| `in.EventType` | `string` | Não | Tipo do evento (imutável após a criação). |
| `in.Recurrence` | `[]string` | Não | Regras de recorrência no padrão RFC 5545. |
| `in.Visibility` | `string` | Não | Nível de visibilidade do evento. |
| `in.CalendarID` | `string` | Não | Agenda do evento; usa "primary" quando omitida. |
| `in.Description` | `string` | Não | Nova descrição do evento. |
| `in.EndDatetime` | `string` | Não | Nova data e hora de término sem offset (AAAA-MM-DDTHH:MM:SS). |
| `in.SendUpdates` | `string` | Não | Define quem recebe e-mail sobre a atualização: "all", "externalOnly" ou "none". |
| `in.Transparency` | `string` | Não | Define se o evento bloqueia a agenda ("opaque") ou deixa livre ("transparent"). |
| `in.StartDatetime` | `string` | Sim | Nova data e hora de início obrigatória (AAAA-MM-DDTHH:MM:SS). |
| `in.GuestsCanModify` | `*bool` | Não | Permite que convidados editem o evento. |
| `in.BirthdayProperties` | `json.RawMessage` | Não | Propriedades extras para eventos de aniversário. |
| `in.CreateMeetingRoom` | `*bool` | Não | Define se deve manter ou criar sala do Google Meet. |
| `in.EventDurationHour` | `*int64` | Não | Duração em horas inteiras quando EndDatetime não é informado. |
| `in.ExtendedProperties` | `json.RawMessage` | Não | Metadados personalizados em JSON. |
| `in.FocusTimeProperties` | `json.RawMessage` | Não | Configurações de tempo de foco. |
| `in.GuestsCanInviteOthers` | `*bool` | Não | Permite que convidados chamem outras pessoas. |
| `in.OutOfOfficeProperties` | `json.RawMessage` | Não | Configurações de evento de ausência. |
| `in.EventDurationMinutes` | `*int64` | Não | Duração em minutos (0 a 59) somada às horas. |
| `in.GuestsCanSeeOtherGuests` | `*bool` | Não | Permite que convidados vejam a lista de participantes. |
| `in.WorkingLocationProperties` | `json.RawMessage` | Não | Propriedades de local de trabalho. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto do evento gravado no Google Agenda, o LogID e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateEvent(ctx, calendar.UpdateEventParams{
	CalendarID:    "primary",
	EventID:       "evt_exemplo_01",
	Summary:       "Sessão de arquitetura",
	StartDatetime: "2027-02-20T14:00:00",
	EndDatetime:   "2027-02-20T15:30:00",
	Timezone:      "America/Sao_Paulo",
	SendUpdates:   "all",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Retorna a versão do toolkit Google Calendar atualmente fixada no cliente.

**Quando usar:** Para registrar em logs ou diagnósticos qual versão do toolkit do Composio está sendo enviada nas execuções.

**Rota da API:** Método local que apenas lê o campo de versão configurado no cliente, sem realizar chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. A string com a versão ativa do toolkit configurada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

### Client.WatchACLs

Registra um canal de notificações push para avisar um endpoint HTTPS quando regras de acesso da agenda mudarem.

**Quando usar:** Para reagir automaticamente a novos compartilhamentos ou revogações de permissão sem fazer polling contínuo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WatchACLs(ctx context.Context, in WatchACLsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do canal (por exemplo, um UUID). |
| `in.Type` | `string` | Não | Mecanismo de entrega do canal, normalmente "web_hook". |
| `in.Token` | `string` | Não | Valor arbitrário enviado de volta no cabeçalho de cada notificação. |
| `in.Params` | `json.RawMessage` | Não | Parâmetros adicionais do canal de entrega em JSON. |
| `in.Address` | `string` | Sim | URL HTTPS que receberá as notificações push. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda monitorada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os dados do canal aberto (incluindo ResourceID e expiração) e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.WatchACLs(ctx, calendar.WatchACLsParams{
	CalendarID: "primary",
	ID:         "canal_acl_01",
	Type:       "web_hook",
	Address:    "https://hooks.example.com/google-calendar/acl",
	Token:      "token_verificacao_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.WatchCalendarList

Abre um canal de notificações push para monitorar adições, remoções ou alterações na lista de agendas do usuário.

**Quando usar:** Para manter sincronizada em tempo real a lista de agendas disponíveis para a conta conectada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WatchCalendarList(ctx context.Context, in WatchCalendarListParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do canal. |
| `in.Type` | `string` | Sim | Tipo do canal de entrega, como "web_hook". |
| `in.Token` | `string` | Não | Token opcional reenviado pelo Google para validação da origem. |
| `in.Params` | `json.RawMessage` | Não | Opções extras de entrega em JSON. |
| `in.Address` | `string` | Sim | URL HTTPS de destino das notificações. |
| `in.Expiration` | `*int64` | Não | Timestamp Unix em milissegundos indicando quando o canal expira. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto descrevendo o canal criado e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.WatchCalendarList(ctx, calendar.WatchCalendarListParams{
	ID:      "canal_lista_01",
	Type:    "web_hook",
	Address: "https://hooks.example.com/google-calendar/lista",
	Token:   "token_verificacao_02",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.WatchEvents

Registra um webhook para receber notificações sempre que eventos da agenda forem criados, alterados ou excluídos.

**Quando usar:** Para acionar sincronização incremental imediata assim que qualquer compromisso mudar na agenda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WatchEvents(ctx context.Context, in WatchEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do canal. |
| `in.Type` | `string` | Não | Mecanismo de entrega, como "web_hook". |
| `in.Token` | `string` | Não | Token arbitrário entregue em cada aviso para conferência. |
| `in.Params` | `json.RawMessage` | Não | Configurações extras do canal em JSON. |
| `in.Address` | `string` | Sim | URL HTTPS que receberá os avisos push. |
| `in.Payload` | `*bool` | Não | Indica se o canal deve incluir corpo de dados nas notificações. |
| `in.CalendarID` | `string` | Sim | Identificador obrigatório da agenda monitorada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os dados do canal de eventos criado e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.WatchEvents(ctx, calendar.WatchEventsParams{
	CalendarID: "primary",
	ID:         "canal_eventos_01",
	Type:       "web_hook",
	Address:    "https://hooks.example.com/google-calendar/eventos",
	Token:      "token_verificacao_03",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.WatchSettings

Abre um canal de notificações push para receber avisos quando configurações da conta mudarem.

**Quando usar:** Para detectar automaticamente mudanças de fuso horário ou preferências da conta conectada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WatchSettings(ctx context.Context, in WatchSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador único do canal. |
| `in.Type` | `string` | Sim | Tipo do canal de entrega, como "web_hook". |
| `in.Token` | `string` | Não | Token opcional entregue nos cabeçalhos das notificações. |
| `in.Params` | `json.RawMessage` | Não | Parâmetros adicionais de entrega em JSON. |
| `in.Address` | `string` | Sim | URL HTTPS que receberá as notificações. |
| `in.Expiration` | `*int64` | Não | Timestamp Unix em milissegundos para encerramento automático do canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O JSON bruto com os metadados do canal de configurações e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados pelo Composio junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.WatchSettings(ctx, calendar.WatchSettingsParams{
	ID:      "canal_config_01",
	Type:    "web_hook",
	Address: "https://hooks.example.com/google-calendar/config",
	Token:   "token_verificacao_04",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do Google Agenda enviado em todas as chamadas do cliente.

**Quando usar:** Quando o cliente atende sempre a mesma conta conectada do Composio e você quer evitar repetir a configuração.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio, como "ca_exemplo_01". |

**Retorno:** `Option`. Uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := calendar.WithConnectedAccountID("ca_exemplo_01")
c, err := calendar.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Define o identificador padrão de usuário final enviado ao Composio em cada execução de ferramenta.

**Quando usar:** Quando o roteamento da conexão no Composio é feito por identificador de usuário em vez de conta conectada fixa.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final no Composio, como "usr_exemplo_01". |

**Retorno:** `Option`. Uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := calendar.WithUserID("usr_exemplo_01")
c, err := calendar.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada do toolkit Google Calendar usada nas execuções pelo Composio.

**Quando usar:** Ao testar ou fixar explicitamente uma revisão diferente do toolkit sem alterar o código do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Versão do toolkit Google Calendar no Composio, como "20261221_00". |

**Retorno:** `Option`. Uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := calendar.WithVersion(calendar.DefaultVersion)
c, err := calendar.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Cria um cliente do Google Agenda reutilizando um cliente base do Composio já configurado.

**Quando usar:** Quando sua aplicação compartilha o mesmo *composio.Client entre vários toolkits ou aplica transporte HTTP próprio.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base do Composio já inicializado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções funcionais para definir conta conectada, usuário ou versão do toolkit. |

**Retorno:** `(*Client, error)`. O *Client configurado para o Google Agenda ou erro de validação.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := calendar.NewClient(cc,
	calendar.WithConnectedAccountID("ca_exemplo_01"),
	calendar.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do Google Agenda diretamente a partir das variáveis de ambiente.

**Quando usar:** No arranque de serviços, CLIs ou workers configurados por variáveis de ambiente como COMPOSIO_API_KEY.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas que sobrescrevem os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. O *Client pronto para uso ou erro caso falte configuração obrigatória.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Agenda rejeitou a operação (por exemplo, permissão negada, recurso inexistente ou limite de cota). Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale tentar novamente.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Agenda não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se o token OAuth ainda está ativo.
- `composio.ErrRateLimited`: O Composio ou o Google Agenda limitou temporariamente o volume de chamadas. Aguarde o intervalo indicado antes de repetir leituras.
- `composio.ErrWriteResponseUnreadable`: Uma operação de escrita ou exclusão pode ter sido aplicada no Google Agenda, mas a resposta se perdeu ou veio ilegível. Consulte a agenda antes de repetir a chamada para evitar duplicidade.
- `context.DeadlineExceeded`: O tempo limite definido no contexto expirou antes da conclusão da chamada. Aumente o prazo do contexto ou verifique a conectividade de rede.

**Exemplo:**

```go
c, err := calendar.NewClientFromEnv(
	calendar.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261221_00"` | Versão fixa do toolkit Google Calendar no Composio usada por padrão quando nenhuma versão é informada. |
| `SlugBatchEvents` | `"GOOGLECALENDAR_BATCH_EVENTS"` | Identificador da ferramenta do Composio que executa operações de eventos em lote. |
| `SlugClearCalendar` | `"GOOGLECALENDAR_CLEAR_CALENDAR"` | Identificador da ferramenta do Composio que apaga todos os eventos da agenda principal. |
| `SlugCreateCalendar` | `"GOOGLECALENDAR_CREATE_CALENDAR"` | Identificador da ferramenta do Composio que cria uma nova agenda secundária. |
| `SlugCreateEvent` | `"GOOGLECALENDAR_CREATE_EVENT"` | Identificador da ferramenta do Composio que cria um evento em uma agenda. |
| `SlugDeleteACL` | `"GOOGLECALENDAR_ACL_DELETE"` | Identificador da ferramenta do Composio que remove uma regra de controle de acesso de uma agenda. |
| `SlugDeleteCalendar` | `"GOOGLECALENDAR_CALENDARS_DELETE"` | Identificador da ferramenta do Composio que exclui permanentemente uma agenda secundária. |
| `SlugDeleteCalendarListEntry` | `"GOOGLECALENDAR_CALENDAR_LIST_DELETE"` | Identificador da ferramenta do Composio que remove uma agenda da lista visível do usuário. |
| `SlugDeleteEvent` | `"GOOGLECALENDAR_DELETE_EVENT"` | Identificador da ferramenta do Composio que exclui um evento de uma agenda. |
| `SlugDuplicateCalendar` | `"GOOGLECALENDAR_DUPLICATE_CALENDAR"` | Identificador da ferramenta do Composio que cria uma nova agenda secundária a partir de um título. |
| `SlugFindEvent` | `"GOOGLECALENDAR_FIND_EVENT"` | Identificador da ferramenta do Composio que busca eventos com filtros de texto e período. |
| `SlugFindFreeSlots` | `"GOOGLECALENDAR_FIND_FREE_SLOTS"` | Identificador da ferramenta do Composio que calcula janelas livres entre uma ou mais agendas. |
| `SlugGetACL` | `"GOOGLECALENDAR_ACL_GET"` | Identificador da ferramenta do Composio que consulta uma regra de acesso específica. |
| `SlugGetCalendar` | `"GOOGLECALENDAR_GET_CALENDAR"` | Identificador da ferramenta do Composio que obtém os metadados de uma agenda. |
| `SlugGetCalendarListEntry` | `"GOOGLECALENDAR_CALENDAR_LIST_GET"` | Identificador da ferramenta do Composio que consulta uma agenda na lista do usuário. |
| `SlugGetCalendarProfile` | `"GOOGLECALENDAR_GET_CALENDAR_PROFILE"` | Identificador da ferramenta descontinuada do Composio que retorna o perfil de agenda do usuário. |
| `SlugGetColors` | `"GOOGLECALENDAR_COLORS_GET"` | Identificador da ferramenta do Composio que retorna a paleta oficial de cores de agendas e eventos. |
| `SlugGetCurrentDateTime` | `"GOOGLECALENDAR_GET_CURRENT_DATE_TIME"` | Identificador da ferramenta do Composio que consulta data e hora atuais em um fuso horário. |
| `SlugGetCurrentUser` | `"GOOGLECALENDAR_GET_CURRENT_USER"` | Identificador da ferramenta do Composio que retorna dados da conta autenticada no Google Agenda. |
| `SlugGetEvent` | `"GOOGLECALENDAR_EVENTS_GET"` | Identificador da ferramenta do Composio que obtém os detalhes completos de um evento. |
| `SlugGetSetting` | `"GOOGLECALENDAR_SETTINGS_GET"` | Identificador da ferramenta do Composio que lê uma preferência específica da conta. |
| `SlugImportEvent` | `"GOOGLECALENDAR_EVENTS_IMPORT"` | Identificador da ferramenta do Composio que importa uma cópia privada de evento via iCalendar. |
| `SlugInsertACL` | `"GOOGLECALENDAR_ACL_INSERT"` | Identificador da ferramenta do Composio que concede acesso a uma agenda criando uma regra ACL. |
| `SlugInsertCalendarListEntry` | `"GOOGLECALENDAR_CALENDAR_LIST_INSERT"` | Identificador da ferramenta do Composio que adiciona uma agenda existente à lista do usuário. |
| `SlugListACLs` | `"GOOGLECALENDAR_ACL_LIST"` | Identificador da ferramenta do Composio que lista as regras de compartilhamento de uma agenda. |
| `SlugListBuildings` | `"GOOGLECALENDAR_LIST_BUILDINGS"` | Identificador da ferramenta do Composio que lista os prédios cadastrados no Google Workspace. |
| `SlugListCalendarResources` | `"GOOGLECALENDAR_LIST_CALENDAR_RESOURCES"` | Identificador da ferramenta do Composio que lista salas e recursos agendáveis no Google Workspace. |
| `SlugListCalendars` | `"GOOGLECALENDAR_LIST_CALENDARS"` | Identificador da ferramenta do Composio que lista as agendas da lista do usuário. |
| `SlugListEventInstances` | `"GOOGLECALENDAR_EVENTS_INSTANCES"` | Identificador da ferramenta do Composio que lista ocorrências individuais de um evento recorrente. |
| `SlugListEvents` | `"GOOGLECALENDAR_EVENTS_LIST"` | Identificador da ferramenta do Composio que lista eventos de uma agenda com filtros e paginação. |
| `SlugListEventsAllCalendars` | `"GOOGLECALENDAR_EVENTS_LIST_ALL_CALENDARS"` | Identificador da ferramenta do Composio que consulta eventos em várias agendas de uma só vez. |
| `SlugListSettings` | `"GOOGLECALENDAR_SETTINGS_LIST"` | Identificador da ferramenta do Composio que lista todas as configurações da conta no Google Agenda. |
| `SlugListSettingsLegacy` | `"GOOGLECALENDAR_LIST_SETTINGS"` | Identificador da ferramenta descontinuada do Composio para listar configurações da agenda. |
| `SlugMoveEvent` | `"GOOGLECALENDAR_EVENTS_MOVE"` | Identificador da ferramenta do Composio que transfere um evento para outra agenda. |
| `SlugPatchACL` | `"GOOGLECALENDAR_ACL_PATCH"` | Identificador da ferramenta do Composio que altera parcialmente uma regra de acesso. |
| `SlugPatchCalendar` | `"GOOGLECALENDAR_PATCH_CALENDAR"` | Identificador da ferramenta do Composio que atualiza parcialmente os metadados de uma agenda. |
| `SlugPatchCalendarListEntry` | `"GOOGLECALENDAR_CALENDAR_LIST_PATCH"` | Identificador da ferramenta do Composio que ajusta parcialmente a exibição de uma agenda na lista. |
| `SlugPatchEvent` | `"GOOGLECALENDAR_PATCH_EVENT"` | Identificador da ferramenta do Composio que modifica apenas os campos informados de um evento. |
| `SlugQueryFreeBusy` | `"GOOGLECALENDAR_FREE_BUSY_QUERY"` | Identificador da ferramenta do Composio que consulta intervalos ocupados de agendas ou grupos. |
| `SlugQuickAddEvent` | `"GOOGLECALENDAR_QUICK_ADD"` | Identificador da ferramenta do Composio que cria um evento a partir de texto em linguagem natural. |
| `SlugRemoveAttendee` | `"GOOGLECALENDAR_REMOVE_ATTENDEE"` | Identificador da ferramenta do Composio que retira um participante de um evento. |
| `SlugStopChannel` | `"GOOGLECALENDAR_CHANNELS_STOP"` | Identificador da ferramenta do Composio que encerra um canal de notificações push ativo. |
| `SlugSyncEvents` | `"GOOGLECALENDAR_SYNC_EVENTS"` | Identificador da ferramenta descontinuada do Composio para sincronização incremental de eventos. |
| `SlugUpdateACL` | `"GOOGLECALENDAR_ACL_UPDATE"` | Identificador da ferramenta do Composio que substitui uma regra de acesso existente. |
| `SlugUpdateCalendar` | `"GOOGLECALENDAR_CALENDARS_UPDATE"` | Identificador da ferramenta do Composio que substitui os metadados de uma agenda. |
| `SlugUpdateCalendarListEntry` | `"GOOGLECALENDAR_CALENDAR_LIST_UPDATE"` | Identificador da ferramenta do Composio que substitui as preferências de uma agenda na lista. |
| `SlugUpdateEvent` | `"GOOGLECALENDAR_UPDATE_EVENT"` | Identificador da ferramenta do Composio que substitui os dados de um evento existente. |
| `SlugWatchACLs` | `"GOOGLECALENDAR_ACL_WATCH"` | Identificador da ferramenta do Composio que abre um canal de notificações para mudanças de ACL. |
| `SlugWatchCalendarList` | `"GOOGLECALENDAR_CALENDAR_LIST_WATCH"` | Identificador da ferramenta do Composio que abre um canal de notificações para mudanças na lista de agendas. |
| `SlugWatchEvents` | `"GOOGLECALENDAR_EVENTS_WATCH"` | Identificador da ferramenta do Composio que abre um canal de notificações para mudanças de eventos. |
| `SlugWatchSettings` | `"GOOGLECALENDAR_SETTINGS_WATCH"` | Identificador da ferramenta do Composio que abre um canal de notificações para mudanças de configurações. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrEventResultUncertain` | A criação ou o reagendamento terminou sem retornar o identificador do evento. O evento pode já ter sido gravado no Google Agenda; consulte a agenda antes de repetir a operação para não criar duplicatas. |
| `ErrFreeSlotsUnavailable` | A resposta do Google Agenda trouxe erros para uma ou mais agendas consultadas, impedindo calcular disponibilidade confiável. Revise as permissões das agendas informadas e o payload bruto antes de oferecer horários. |
| `ErrProviderAPI` | A execução falhou na própria API do Google Agenda, e não na plataforma do Composio. Faça errors.As para *ProviderError para inspecionar o código, o status HTTP e a mensagem devolvidos pelo Google. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sem erro, mas o JSON veio vazio, inválido ou fora do formato esperado pelo atalho. Verifique Raw e LogID no resultado para diagnosticar a mudança no payload. |

