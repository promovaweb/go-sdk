# CampaignEvents (Mautic SDK para Go)

Nós de ação, decisão e condição de campanhas e logs agendados por contato.

### CampaignEvents.All

Itera sobre todos os nós de ação, decisão e condição cadastrados em campanhas.

**Quando usar:** Útil para auditar todos os passos de automação sem paginar manualmente.

**Rota da API:** Iterador Go que pagina CampaignEvents.List automaticamente.

```go
func (s *CampaignEventsService) All(ctx context.Context, opts ListOptions) iter.Seq2[CampaignEvent, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `iter.Seq2[CampaignEvent, error]`. Sequência iter.Seq2[CampaignEvent, error] com cada passo de campanha.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
for ev, err := range client.CampaignEvents.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(ev.ID, ev.Type)
}
```

### CampaignEvents.BatchCreate

Insere vários passos de campanha em uma única chamada.

**Quando usar:** Acelere a montagem de fluxos com múltiplas ações ou decisões.

**Rota da API:** `POST /api/campaigns/events/batch/new`

```go
func (s *CampaignEventsService) BatchCreate(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `items.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `items.Description` | `*string` | Não | Observação explicando a função do nó. |
| `items.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `items.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `items.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `items.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `items.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `items.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `items.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `items.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |

**Retorno:** `(BatchResult[CampaignEvent], *Response, error)`. BatchResult[CampaignEvent] com os passos criados e eventuais erros.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Enviar boas-vindas"
res, _, err := client.CampaignEvents.BatchCreate(ctx, []mautic.CampaignEventInput{{Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### CampaignEvents.BatchDelete

Remove permanentemente os passos de campanha listados em ids.

**Quando usar:** Elimine nós obsoletos de campanhas em lote.

**Rota da API:** `DELETE /api/campaigns/events/batch/delete`

```go
func (s *CampaignEventsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos passos de campanha a remover. |

**Retorno:** `(BatchResult[CampaignEvent], *Response, error)`. BatchResult[CampaignEvent] detalhando os nós excluídos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.CampaignEvents.BatchDelete(ctx, []int{30, 31})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### CampaignEvents.BatchReplace

Substitui completamente via PUT vários passos de campanha.

**Quando usar:** Utilize somente com o payload integral de cada passo, sabendo que PUT zera campos ausentes.

**Rota da API:** `PUT /api/campaigns/events/batch/edit`

```go
func (s *CampaignEventsService) BatchReplace(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `items.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `items.Description` | `*string` | Não | Observação explicando a função do nó. |
| `items.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `items.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `items.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `items.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `items.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `items.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `items.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `items.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |

**Retorno:** `(BatchResult[CampaignEvent], *Response, error)`. BatchResult[CampaignEvent] atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 30
n := "Aguardar 2 dias"
res, _, err := client.CampaignEvents.BatchReplace(ctx, []mautic.CampaignEventInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### CampaignEvents.BatchUpdate

Altera parcialmente múltiplos passos de campanha via PATCH.

**Quando usar:** Ajuste intervalos ou nomes de vários passos sem reenviar todas as propriedades.

**Rota da API:** `PATCH /api/campaigns/events/batch/edit`

```go
func (s *CampaignEventsService) BatchUpdate(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `items.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `items.Description` | `*string` | Não | Observação explicando a função do nó. |
| `items.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `items.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `items.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `items.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `items.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `items.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `items.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `items.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |

**Retorno:** `(BatchResult[CampaignEvent], *Response, error)`. BatchResult[CampaignEvent] com os passos modificados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 30
order := 2
res, _, err := client.CampaignEvents.BatchUpdate(ctx, []mautic.CampaignEventInput{{ID: &id, Order: &order}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### CampaignEvents.Create

Adiciona um novo evento (ação, decisão ou condição) de campanha.

**Quando usar:** Crie passos individuais ao montar automações programaticamente.

**Rota da API:** `POST /api/campaigns/events/new`

```go
func (s *CampaignEventsService) Create(ctx context.Context, in CampaignEventInput) (CampaignEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `in.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `in.Description` | `*string` | Não | Observação explicando a função do nó. |
| `in.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `in.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `in.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `in.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `in.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `in.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `in.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `in.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |

**Retorno:** `(CampaignEvent, *Response, error)`. CampaignEvent recém-criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do evento na campanha. |
| `Name` | `string` | Rótulo do passo exibido no construtor visual. |
| `Description` | `string` | Detalhamento interno do papel deste nó. |
| `Type` | `string` | Chave técnica do tipo de ação ou decisão (por exemplo, "email.send"). |
| `EventType` | `string` | Classificação do nó ("action", "decision" ou "condition"). |
| `Order` | `FlexInt` | Posição de execução do passo dentro do fluxo. |
| `TriggerMode` | `string` | Regra de disparo ("immediate", "interval" ou "date"). |
| `TriggerDate` | `Timestamp` | Data fixa agendada quando TriggerMode é "date". |
| `TriggerInterval` | `FlexInt` | Quantidade numérica de espera quando TriggerMode é "interval". |
| `TriggerIntervalUnit` | `string` | Unidade da espera ("i" minutos, "h" horas, "d" dias, "m" meses, "y" anos). |
| `Properties` | `json.RawMessage` | Configuração JSON específica do tipo de evento escolhido. |
| `Channel` | `string` | Canal associado ao passo (como "email" ou "sms"), quando aplicável. |
| `ChannelID` | `FlexInt` | ID da entidade de canal vinculada (por exemplo, ID do e-mail). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Adicionar tag cliente"
et := "action"
ev, _, err := client.CampaignEvents.Create(ctx, mautic.CampaignEventInput{Name: &n, EventType: &et})
if err != nil {
	return err
}
fmt.Println(ev.ID)
```

### CampaignEvents.Delete

Apaga de forma definitiva um evento de campanha pelo ID.

**Quando usar:** Retire um passo específico que não deve mais ser executado.

**Rota da API:** `DELETE /api/campaigns/events/{id}/delete`

```go
func (s *CampaignEventsService) Delete(ctx context.Context, id int) (CampaignEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do evento de campanha a excluir. |

**Retorno:** `(CampaignEvent, *Response, error)`. CampaignEvent removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do evento na campanha. |
| `Name` | `string` | Rótulo do passo exibido no construtor visual. |
| `Description` | `string` | Detalhamento interno do papel deste nó. |
| `Type` | `string` | Chave técnica do tipo de ação ou decisão (por exemplo, "email.send"). |
| `EventType` | `string` | Classificação do nó ("action", "decision" ou "condition"). |
| `Order` | `FlexInt` | Posição de execução do passo dentro do fluxo. |
| `TriggerMode` | `string` | Regra de disparo ("immediate", "interval" ou "date"). |
| `TriggerDate` | `Timestamp` | Data fixa agendada quando TriggerMode é "date". |
| `TriggerInterval` | `FlexInt` | Quantidade numérica de espera quando TriggerMode é "interval". |
| `TriggerIntervalUnit` | `string` | Unidade da espera ("i" minutos, "h" horas, "d" dias, "m" meses, "y" anos). |
| `Properties` | `json.RawMessage` | Configuração JSON específica do tipo de evento escolhido. |
| `Channel` | `string` | Canal associado ao passo (como "email" ou "sms"), quando aplicável. |
| `ChannelID` | `FlexInt` | ID da entidade de canal vinculada (por exemplo, ID do e-mail). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
ev, _, err := client.CampaignEvents.Delete(ctx, 30)
if err != nil {
	return err
}
fmt.Println(ev.Name)
```

### CampaignEvents.EditContactLog

Reagenda ou altera via PUT o log de execução de um evento de campanha para um contato específico (PUT sobrescreve campos omitidos).

**Quando usar:** Corrija a data de disparo agendada ou marque o desfecho de um passo para um lead.

**Rota da API:** `PUT /api/campaigns/events/{eventID}/contact/{contactID}/edit`

```go
func (s *CampaignEventsService) EditContactLog(ctx context.Context, eventID, contactID int, in CampaignEventLogEditInput) (CampaignEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `eventID` | `int` | Sim | ID do evento na campanha. |
| `contactID` | `int` | Sim | ID do contato cujo log será editado. |
| `in.EventID` | `*int` | Não | ID do evento da campanha em edições em lote. |
| `in.ContactID` | `*int` | Não | ID do contato em edições em lote. |
| `in.TriggerDate` | `*string` | Não | Nova data e hora agendada para o disparo. |
| `in.DateTriggered` | `*string` | Não | Instante em que o evento foi efetivamente executado. |
| `in.IsScheduled` | `*bool` | Não | Indica se o passo permanece agendado para execução futura. |
| `in.NonActionPathTaken` | `*bool` | Não | Marca que o contato seguiu o ramo negativo da decisão. |
| `in.Metadata` | `json.RawMessage` | Não | Metadados livres em JSON anexados ao log. |

**Retorno:** `(CampaignEvent, *Response, error)`. CampaignEvent refletindo o log atualizado do contato.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do evento na campanha. |
| `Name` | `string` | Rótulo do passo exibido no construtor visual. |
| `Description` | `string` | Detalhamento interno do papel deste nó. |
| `Type` | `string` | Chave técnica do tipo de ação ou decisão (por exemplo, "email.send"). |
| `EventType` | `string` | Classificação do nó ("action", "decision" ou "condition"). |
| `Order` | `FlexInt` | Posição de execução do passo dentro do fluxo. |
| `TriggerMode` | `string` | Regra de disparo ("immediate", "interval" ou "date"). |
| `TriggerDate` | `Timestamp` | Data fixa agendada quando TriggerMode é "date". |
| `TriggerInterval` | `FlexInt` | Quantidade numérica de espera quando TriggerMode é "interval". |
| `TriggerIntervalUnit` | `string` | Unidade da espera ("i" minutos, "h" horas, "d" dias, "m" meses, "y" anos). |
| `Properties` | `json.RawMessage` | Configuração JSON específica do tipo de evento escolhido. |
| `Channel` | `string` | Canal associado ao passo (como "email" ou "sms"), quando aplicável. |
| `ChannelID` | `FlexInt` | ID da entidade de canal vinculada (por exemplo, ID do e-mail). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
dt := "2026-06-01 10:00:00"
sched := true
ev, _, err := client.CampaignEvents.EditContactLog(ctx, 30, 101, mautic.CampaignEventLogEditInput{TriggerDate: &dt, IsScheduled: &sched})
if err != nil {
	return err
}
fmt.Println(ev.ID)
```

### CampaignEvents.Get

Consulta a configuração de um passo de campanha pelo ID.

**Quando usar:** Inspecione tipo, ordem, intervalo e propriedades de um evento conhecido.

**Rota da API:** `GET /api/campaigns/events/{id}`

```go
func (s *CampaignEventsService) Get(ctx context.Context, id int) (CampaignEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do evento consultado. |

**Retorno:** `(CampaignEvent, *Response, error)`. CampaignEvent correspondente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do evento na campanha. |
| `Name` | `string` | Rótulo do passo exibido no construtor visual. |
| `Description` | `string` | Detalhamento interno do papel deste nó. |
| `Type` | `string` | Chave técnica do tipo de ação ou decisão (por exemplo, "email.send"). |
| `EventType` | `string` | Classificação do nó ("action", "decision" ou "condition"). |
| `Order` | `FlexInt` | Posição de execução do passo dentro do fluxo. |
| `TriggerMode` | `string` | Regra de disparo ("immediate", "interval" ou "date"). |
| `TriggerDate` | `Timestamp` | Data fixa agendada quando TriggerMode é "date". |
| `TriggerInterval` | `FlexInt` | Quantidade numérica de espera quando TriggerMode é "interval". |
| `TriggerIntervalUnit` | `string` | Unidade da espera ("i" minutos, "h" horas, "d" dias, "m" meses, "y" anos). |
| `Properties` | `json.RawMessage` | Configuração JSON específica do tipo de evento escolhido. |
| `Channel` | `string` | Canal associado ao passo (como "email" ou "sms"), quando aplicável. |
| `ChannelID` | `FlexInt` | ID da entidade de canal vinculada (por exemplo, ID do e-mail). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
ev, _, err := client.CampaignEvents.Get(ctx, 30)
if err != nil {
	return err
}
fmt.Println(ev.Name, ev.TriggerMode)
```

### CampaignEvents.List

Lista uma página de eventos de campanha configurados na instância.

**Quando usar:** Filtre ou pagine passos de automação com controle manual de Start e Limit.

**Rota da API:** `GET /api/campaigns/events`

```go
func (s *CampaignEventsService) List(ctx context.Context, opts ListOptions) (Page[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[CampaignEvent], *Response, error)`. Page[CampaignEvent] com total e eventos da página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.CampaignEvents.List(ctx, mautic.ListOptions{Limit: 25})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### CampaignEvents.ListByCampaignAndContact

Lista os logs de execução de eventos de um contato dentro de uma campanha específica.

**Quando usar:** Diagnostique em qual etapa da jornada um contato parou ou o que está agendado para ele.

**Rota da API:** `GET /api/campaigns/{campaignID}/events/contact/{contactID}`

```go
func (s *CampaignEventsService) ListByCampaignAndContact(ctx context.Context, campaignID, contactID int, opts ListOptions) (Page[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `int` | Sim | ID da campanha inspecionada. |
| `contactID` | `int` | Sim | ID do contato consultado. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[CampaignEvent], *Response, error)`. Page[CampaignEvent] com o histórico do contato nessa campanha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.CampaignEvents.ListByCampaignAndContact(ctx, 5, 101, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### CampaignEvents.ListByContact

Lista todos os logs de eventos de campanha registrados para um contato em toda a instância.

**Quando usar:** Veja a linha do tempo completa de automações que atingiram um lead.

**Rota da API:** `GET /api/campaigns/events/contact/{contactID}`

```go
func (s *CampaignEventsService) ListByContact(ctx context.Context, contactID int, opts ListOptions) (Page[CampaignEvent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `contactID` | `int` | Sim | ID do contato consultado. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[CampaignEvent], *Response, error)`. Page[CampaignEvent] com todos os logs do contato.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.CampaignEvents.ListByContact(ctx, 101, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### CampaignEvents.Replace

Substitui inteiramente um passo de campanha via PUT (campos omitidos são apagados e IDs inexistentes criam registro novo).

**Quando usar:** Reserve para reescrita completa do nó; prefira CampaignEvents.Update para ajustes parciais.

**Rota da API:** `PUT /api/campaigns/events/{id}/edit`

```go
func (s *CampaignEventsService) Replace(ctx context.Context, id int, in CampaignEventInput) (CampaignEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do evento a substituir. |
| `in.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `in.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `in.Description` | `*string` | Não | Observação explicando a função do nó. |
| `in.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `in.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `in.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `in.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `in.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `in.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `in.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `in.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |

**Retorno:** `(CampaignEvent, *Response, error)`. CampaignEvent gravado após o PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do evento na campanha. |
| `Name` | `string` | Rótulo do passo exibido no construtor visual. |
| `Description` | `string` | Detalhamento interno do papel deste nó. |
| `Type` | `string` | Chave técnica do tipo de ação ou decisão (por exemplo, "email.send"). |
| `EventType` | `string` | Classificação do nó ("action", "decision" ou "condition"). |
| `Order` | `FlexInt` | Posição de execução do passo dentro do fluxo. |
| `TriggerMode` | `string` | Regra de disparo ("immediate", "interval" ou "date"). |
| `TriggerDate` | `Timestamp` | Data fixa agendada quando TriggerMode é "date". |
| `TriggerInterval` | `FlexInt` | Quantidade numérica de espera quando TriggerMode é "interval". |
| `TriggerIntervalUnit` | `string` | Unidade da espera ("i" minutos, "h" horas, "d" dias, "m" meses, "y" anos). |
| `Properties` | `json.RawMessage` | Configuração JSON específica do tipo de evento escolhido. |
| `Channel` | `string` | Canal associado ao passo (como "email" ou "sms"), quando aplicável. |
| `ChannelID` | `FlexInt` | ID da entidade de canal vinculada (por exemplo, ID do e-mail). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Enviar lembrete"
ev, _, err := client.CampaignEvents.Replace(ctx, 30, mautic.CampaignEventInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(ev.Name)
```

### CampaignEvents.Update

Atualiza parcialmente um evento de campanha via PATCH sem limpar campos não enviados.

**Quando usar:** Troque nome, ordem ou temporizador de um passo específico com segurança.

**Rota da API:** `PATCH /api/campaigns/events/{id}/edit`

```go
func (s *CampaignEventsService) Update(ctx context.Context, id int, in CampaignEventInput) (CampaignEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do evento a editar. |
| `in.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `in.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `in.Description` | `*string` | Não | Observação explicando a função do nó. |
| `in.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `in.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `in.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `in.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `in.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `in.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `in.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `in.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |

**Retorno:** `(CampaignEvent, *Response, error)`. CampaignEvent com as alterações aplicadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do evento na campanha. |
| `Name` | `string` | Rótulo do passo exibido no construtor visual. |
| `Description` | `string` | Detalhamento interno do papel deste nó. |
| `Type` | `string` | Chave técnica do tipo de ação ou decisão (por exemplo, "email.send"). |
| `EventType` | `string` | Classificação do nó ("action", "decision" ou "condition"). |
| `Order` | `FlexInt` | Posição de execução do passo dentro do fluxo. |
| `TriggerMode` | `string` | Regra de disparo ("immediate", "interval" ou "date"). |
| `TriggerDate` | `Timestamp` | Data fixa agendada quando TriggerMode é "date". |
| `TriggerInterval` | `FlexInt` | Quantidade numérica de espera quando TriggerMode é "interval". |
| `TriggerIntervalUnit` | `string` | Unidade da espera ("i" minutos, "h" horas, "d" dias, "m" meses, "y" anos). |
| `Properties` | `json.RawMessage` | Configuração JSON específica do tipo de evento escolhido. |
| `Channel` | `string` | Canal associado ao passo (como "email" ou "sms"), quando aplicável. |
| `ChannelID` | `FlexInt` | ID da entidade de canal vinculada (por exemplo, ID do e-mail). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
interval := 3
ev, _, err := client.CampaignEvents.Update(ctx, 30, mautic.CampaignEventInput{TriggerInterval: &interval})
if err != nil {
	return err
}
fmt.Println(ev.TriggerInterval)
```

