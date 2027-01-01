# Reminders (Todoist SDK para Go)

Cria, lista, consulta, atualiza e remove lembretes agendados por data ou horário em tarefas.

### Reminders.All

Percorre todos os lembretes baseados em horário atravessando automaticamente todas as páginas disponíveis.

**Quando usar:** Mais prático quando o objetivo é varrer o conjunto inteiro de lembretes de uma conta ou tarefa sem gerenciar cursores manualmente.

**Rota da API:** Iterador de alto nível que chama internamente a listagem paginada de lembretes (GET /api/v1/reminders) até esgotar os cursores.

```go
func (s *RemindersService) All(ctx context.Context, opts ReminderListOptions) iter.Seq2[Reminder, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.TaskID` | `string` | Não | Restringe a busca aos lembretes vinculados a uma tarefa específica. |

**Retorno:** `iter.Seq2[Reminder, error]`. Sequência iterável que entrega cada lembrete encontrado acompanhado de eventual erro de rede, API ou cursor repetido.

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
for lembrete, err := range client.Reminders.All(ctx, todoist.ReminderListOptions{
	TaskID: "9x4k2m7p1q8w",
}) {
	if err != nil {
		return err
	}
	fmt.Printf("Lembrete %s (%s)\n", lembrete.ID, lembrete.Type)
}
```

### Reminders.Create

Cria um lembrete baseado em horário para uma tarefa específica, seja em data fixa ou com antecedência relativa em minutos.

**Quando usar:** Use ao agendar alertas por notificação push ou e-mail vinculados ao prazo de uma tarefa.

**Rota da API:** `POST /api/v1/reminders`

```go
func (s *RemindersService) Create(ctx context.Context, params ReminderCreate) (Reminder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.TaskID` | `string` | Sim | Identificador obrigatório da tarefa que receberá o lembrete. |
| `params.ReminderType` | `ReminderType` | Não | Escolhe entre lembrete absoluto ("absolute") ou relativo ("relative"). |
| `params.Due.Date` | `string` | Não | Data ou data e hora programadas para o disparo do lembrete. |
| `params.Due.Timezone` | `string` | Não | Fuso horário no padrão IANA para lembretes com horário fixo. |
| `params.Due.String` | `string` | Não | Expressão em linguagem natural que descreve o momento do lembrete. |
| `params.Due.Lang` | `string` | Não | Código de duas letras do idioma usado para interpretar o texto da data. |
| `params.Due.IsRecurring` | `*bool` | Não | Define se o lembrete se repete de forma periódica. |
| `params.MinuteOffset` | `*int` | Não | Antecedência em minutos antes do horário da tarefa para lembretes relativos. |
| `params.NotifyUID` | `string` | Não | Permite direcionar o lembrete a outro usuário específico. |
| `params.Service` | `ReminderServiceChannel` | Não | Canal de entrega do aviso, podendo ser "email" ou "push". |
| `params.IsUrgent` | `*bool` | Não | Quando verdadeiro, cria o lembrete marcado como urgente. |

**Retorno:** `(Reminder, *Response, error)`. Lembrete recém-criado com seu identificador atribuído pela API, metadados HTTP e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do lembrete. |
| `ItemID` | `string` | Código da tarefa associada a esse lembrete. |
| `NotifyUID` | `string` | Código do usuário que receberá o alerta. |
| `Type` | `ReminderType` | Define se o agendamento é fixo ("absolute") ou relativo ao vencimento ("relative"). |
| `Due` | `*Due` | Data e horário exatos do disparo em lembretes absolutos. |
| `MinuteOffset` | `*int` | Minutos de antecedência antes do vencimento em lembretes relativos. |
| `IsUrgent` | `bool` | Indica se o lembrete foi marcado com destaque de urgência. |
| `IsDeleted` | `bool` | Informa se o lembrete foi excluído. |

**Erros para tratar:**

- `ErrBadRequest`: Os parâmetros de data, deslocamento em minutos ou tarefa são inválidos.
- `ErrForbidden`: O recurso de lembretes não está habilitado para o plano da conta.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
lembrete, _, err := client.Reminders.Create(ctx, todoist.ReminderCreate{
	TaskID:       "9x4k2m7p1q8w",
	ReminderType: todoist.ReminderTypeAbsolute,
	Due: &todoist.ReminderDueInput{
		String: "amanhã às 9h",
		Lang:   "pt",
	},
	Service: todoist.ReminderServicePush,
})
if err != nil {
	return err
}
fmt.Printf("Lembrete criado: %s (%s)\n", lembrete.ID, lembrete.Type)
```

### Reminders.Delete

Remove definitivamente um lembrete baseado em horário.

**Quando usar:** Acione quando o alerta não fizer mais sentido ou precisar ser descartado permanentemente da tarefa.

**Rota da API:** `DELETE /api/v1/reminders/{reminder_id}`

```go
func (s *RemindersService) Delete(ctx context.Context, reminderID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `reminderID` | `string` | Sim | Identificador do lembrete baseado em horário que será excluído. |

**Retorno:** `(*Response, error)`. Metadados da resposta HTTP da exclusão e eventual erro.

**Erros para tratar:**

- `ErrNotFound`: O lembrete informado não existe ou já foi removido.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Reminders.Delete(ctx, "7m2p9k4x1q5z")
if err != nil {
	return err
}
fmt.Println("Lembrete excluído com status HTTP:", resp.StatusCode)
```

### Reminders.Get

Recupera os detalhes de um único lembrete baseado em horário a partir do seu identificador.

**Quando usar:** Indicado para conferir o horário, canal ou urgência atuais de um lembrete antes de exibi-lo ou alterá-lo.

**Rota da API:** `GET /api/v1/reminders/{reminder_id}`

```go
func (s *RemindersService) Get(ctx context.Context, reminderID string) (Reminder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `reminderID` | `string` | Sim | Identificador do lembrete baseado em horário que será consultado. |

**Retorno:** `(Reminder, *Response, error)`. Dados do lembrete encontrado, metadados da resposta HTTP e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do lembrete. |
| `ItemID` | `string` | Código da tarefa associada a esse lembrete. |
| `NotifyUID` | `string` | Código do usuário que receberá o alerta. |
| `Type` | `ReminderType` | Define se o agendamento é fixo ("absolute") ou relativo ao vencimento ("relative"). |
| `Due` | `*Due` | Data e horário exatos do disparo em lembretes absolutos. |
| `MinuteOffset` | `*int` | Minutos de antecedência antes do vencimento em lembretes relativos. |
| `IsUrgent` | `bool` | Indica se o lembrete foi marcado com destaque de urgência. |
| `IsDeleted` | `bool` | Informa se o lembrete foi excluído. |

**Erros para tratar:**

- `ErrNotFound`: Nenhum lembrete foi localizado para o identificador informado.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
lembrete, _, err := client.Reminders.Get(ctx, "7m2p9k4x1q5z")
if err != nil {
	return err
}
fmt.Printf("Lembrete da tarefa %s (%s)\n", lembrete.ItemID, lembrete.Type)
```

### Reminders.List

Retorna uma única página de lembretes baseados em horário, com filtro opcional por tarefa.

**Quando usar:** Adequado para interfaces que carregam lembretes em lotes menores ou precisam guardar o cursor para retomar depois.

**Rota da API:** `GET /api/v1/reminders`

```go
func (s *RemindersService) List(ctx context.Context, opts ReminderListOptions) (Page[Reminder], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.TaskID` | `string` | Não | Restringe a busca aos lembretes vinculados a uma tarefa específica. |

**Retorno:** `(Page[Reminder], *Response, error)`. Página com os lembretes encontrados e cursor da próxima página, junto da resposta HTTP e de eventual erro.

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
pagina, _, err := client.Reminders.List(ctx, todoist.ReminderListOptions{
	ListOptions: todoist.ListOptions{Limit: 30},
	TaskID:      "9x4k2m7p1q8w",
})
if err != nil {
	return err
}
for _, lembrete := range pagina.Results {
	fmt.Printf("%s (urgente=%v)\n", lembrete.ID, lembrete.IsUrgent)
}
```

### Reminders.Update

Altera configurações de um lembrete baseado em horário, como data, antecedência em minutos, destinatário, canal de entrega ou urgência.

**Quando usar:** Use ao reagendar um alerta já criado ou trocar o envio entre notificação push e e-mail sem precisar apagar e recriar o lembrete.

**Rota da API:** `POST /api/v1/reminders/{reminder_id}`

```go
func (s *RemindersService) Update(ctx context.Context, reminderID string, params ReminderUpdate) (Reminder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `reminderID` | `string` | Sim | Identificador do lembrete baseado em horário que será modificado. |
| `params.Due` | `Optional[ReminderDueInput]` | Não | Altera ou remove a data e hora programadas para o disparo. |
| `params.MinuteOffset` | `Optional[int]` | Não | Ajusta ou remove a antecedência em minutos em relação ao prazo da tarefa. |
| `params.NotifyUID` | `Optional[string]` | Não | Troca ou limpa o usuário que receberá a notificação. |
| `params.Service` | `ReminderServiceChannel` | Não | Muda o canal de entrega entre e-mail e notificação push. |
| `params.IsUrgent` | `*bool` | Não | Ativa ou desativa a marcação de urgência do aviso. |

**Retorno:** `(Reminder, *Response, error)`. Lembrete com as alterações aplicadas, resposta HTTP e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do lembrete. |
| `ItemID` | `string` | Código da tarefa associada a esse lembrete. |
| `NotifyUID` | `string` | Código do usuário que receberá o alerta. |
| `Type` | `ReminderType` | Define se o agendamento é fixo ("absolute") ou relativo ao vencimento ("relative"). |
| `Due` | `*Due` | Data e horário exatos do disparo em lembretes absolutos. |
| `MinuteOffset` | `*int` | Minutos de antecedência antes do vencimento em lembretes relativos. |
| `IsUrgent` | `bool` | Indica se o lembrete foi marcado com destaque de urgência. |
| `IsDeleted` | `bool` | Informa se o lembrete foi excluído. |

**Erros para tratar:**

- `ErrNotFound`: O lembrete indicado não foi encontrado na conta.
- `ErrBadRequest`: Os valores enviados para data ou deslocamento em minutos não são aceitos.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
lembrete, _, err := client.Reminders.Update(ctx, "7m2p9k4x1q5z", todoist.ReminderUpdate{
	MinuteOffset: todoist.Some(15),
	Service:      todoist.ReminderServiceEmail,
})
if err != nil {
	return err
}
fmt.Printf("Lembrete atualizado: %s (%s)\n", lembrete.ID, lembrete.Type)
```

