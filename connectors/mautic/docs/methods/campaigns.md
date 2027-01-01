# Campaigns (Mautic SDK para Go)

Jornadas de automação de marketing, vínculo manual de contatos, clonagem, exportação e importação.

### Campaigns.AddContact

Inscreve manualmente um contato em uma campanha. Atenção: em campanhas publicadas, pode disparar e-mails, SMS ou webhooks reais imediatamente.

**Quando usar:** Acione quando um evento externo no seu sistema precisar colocar o lead na jornada do Mautic.

**Rota da API:** `POST /api/campaigns/{id}/contact/{leadID}/add`

```go
func (s *CampaignsService) AddContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha. |
| `leadID` | `int` | Sim | ID do contato a inscrever. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse indicando se a inclusão foi aceita.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Campaigns.AddContact(ctx, 5, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Campaigns.All

Itera por todas as campanhas de automação cadastradas na instância.

**Quando usar:** Percorra o catálogo completo de jornadas em rotinas de auditoria ou sincronização.

**Rota da API:** Iterador Go que pagina Campaigns.List automaticamente.

```go
func (s *CampaignsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Campaign, error]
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

**Retorno:** `iter.Seq2[Campaign, error]`. iter.Seq2[Campaign, error] entregando cada campanha.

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
for camp, err := range client.Campaigns.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(camp.ID, camp.Name)
}
```

### Campaigns.BatchCreate

Cria múltiplas campanhas de automação em uma única chamada.

**Quando usar:** Provisione várias jornadas de uma só vez ao replicar estruturas entre ambientes.

**Rota da API:** `POST /api/campaigns/batch/new`

```go
func (s *CampaignsService) BatchCreate(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da campanha alvo em operações em lote. |
| `items.Name` | `*string` | Não | Nome da campanha de automação. |
| `items.Description` | `*string` | Não | Texto explicativo da jornada. |
| `items.IsPublished` | `*bool` | Não | Define se a campanha fica publicada e ativa. |
| `items.PublishUp` | `*string` | Não | Data de início da publicação em texto. |
| `items.PublishDown` | `*string` | Não | Data de encerramento da publicação em texto. |
| `items.AllowRestart` | `*bool` | Não | Libera reentrada de contatos que já passaram pela campanha. |
| `items.Category` | `*int` | Não | ID da categoria atribuída à campanha. |
| `items.Events.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `items.Events.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `items.Events.Description` | `*string` | Não | Observação explicando a função do nó. |
| `items.Events.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `items.Events.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `items.Events.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `items.Events.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `items.Events.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `items.Events.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `items.Events.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `items.Events.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |
| `items.Forms.ID` | `int` | Sim | Identificador numérico do formulário referenciado. |
| `items.Lists.ID` | `int` | Sim | Identificador numérico do segmento referenciado. |

**Retorno:** `(BatchResult[Campaign], *Response, error)`. BatchResult[Campaign] contendo as jornadas criadas.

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
n := "Onboarding Trial"
res, _, err := client.Campaigns.BatchCreate(ctx, []mautic.CampaignInput{{Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Campaigns.BatchDelete

Apaga definitivamente todas as campanhas informadas em ids.

**Quando usar:** Limpe jornadas antigas ou de teste em lote.

**Rota da API:** `DELETE /api/campaigns/batch/delete`

```go
func (s *CampaignsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Campaign], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das campanhas a excluir. |

**Retorno:** `(BatchResult[Campaign], *Response, error)`. BatchResult[Campaign] com o resultado de cada exclusão.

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
res, _, err := client.Campaigns.BatchDelete(ctx, []int{5, 6})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Campaigns.BatchReplace

Substitui integralmente várias campanhas via PUT (campos ausentes são zerados e IDs inexistentes criam registros).

**Quando usar:** Use somente ao reenviar o modelo completo de cada campanha; prefira Campaigns.BatchUpdate para ajustes parciais.

**Rota da API:** `PUT /api/campaigns/batch/edit`

```go
func (s *CampaignsService) BatchReplace(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da campanha alvo em operações em lote. |
| `items.Name` | `*string` | Não | Nome da campanha de automação. |
| `items.Description` | `*string` | Não | Texto explicativo da jornada. |
| `items.IsPublished` | `*bool` | Não | Define se a campanha fica publicada e ativa. |
| `items.PublishUp` | `*string` | Não | Data de início da publicação em texto. |
| `items.PublishDown` | `*string` | Não | Data de encerramento da publicação em texto. |
| `items.AllowRestart` | `*bool` | Não | Libera reentrada de contatos que já passaram pela campanha. |
| `items.Category` | `*int` | Não | ID da categoria atribuída à campanha. |
| `items.Events.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `items.Events.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `items.Events.Description` | `*string` | Não | Observação explicando a função do nó. |
| `items.Events.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `items.Events.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `items.Events.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `items.Events.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `items.Events.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `items.Events.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `items.Events.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `items.Events.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |
| `items.Forms.ID` | `int` | Sim | Identificador numérico do formulário referenciado. |
| `items.Lists.ID` | `int` | Sim | Identificador numérico do segmento referenciado. |

**Retorno:** `(BatchResult[Campaign], *Response, error)`. BatchResult[Campaign] após substituição.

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
id := 5
n := "Onboarding v2"
res, _, err := client.Campaigns.BatchReplace(ctx, []mautic.CampaignInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Campaigns.BatchUpdate

Edita parcialmente várias campanhas via PATCH sem apagar campos omitidos.

**Quando usar:** Publique, despublique ou recategorize múltiplas jornadas de uma vez.

**Rota da API:** `PATCH /api/campaigns/batch/edit`

```go
func (s *CampaignsService) BatchUpdate(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da campanha alvo em operações em lote. |
| `items.Name` | `*string` | Não | Nome da campanha de automação. |
| `items.Description` | `*string` | Não | Texto explicativo da jornada. |
| `items.IsPublished` | `*bool` | Não | Define se a campanha fica publicada e ativa. |
| `items.PublishUp` | `*string` | Não | Data de início da publicação em texto. |
| `items.PublishDown` | `*string` | Não | Data de encerramento da publicação em texto. |
| `items.AllowRestart` | `*bool` | Não | Libera reentrada de contatos que já passaram pela campanha. |
| `items.Category` | `*int` | Não | ID da categoria atribuída à campanha. |
| `items.Events.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `items.Events.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `items.Events.Description` | `*string` | Não | Observação explicando a função do nó. |
| `items.Events.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `items.Events.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `items.Events.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `items.Events.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `items.Events.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `items.Events.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `items.Events.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `items.Events.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |
| `items.Forms.ID` | `int` | Sim | Identificador numérico do formulário referenciado. |
| `items.Lists.ID` | `int` | Sim | Identificador numérico do segmento referenciado. |

**Retorno:** `(BatchResult[Campaign], *Response, error)`. BatchResult[Campaign] com as campanhas alteradas.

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
id := 5
pub := false
res, _, err := client.Campaigns.BatchUpdate(ctx, []mautic.CampaignInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Campaigns.Clone

Duplica uma campanha existente criando uma cópia independente.

**Quando usar:** Aproveite uma jornada validada como base para uma nova campanha sem recriar eventos manualmente.

**Rota da API:** `POST /api/campaigns/clone/{campaignID}`

```go
func (s *CampaignsService) Clone(ctx context.Context, campaignID int) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `int` | Sim | ID da campanha original a clonar. |

**Retorno:** `(Campaign, *Response, error)`. Nova Campaign clonada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da campanha. |
| `Name` | `string` | Título interno exibido na listagem de campanhas. |
| `Description` | `string` | Resumo do objetivo desta jornada de automação. |
| `IsPublished` | `bool` | Indica se a jornada está ativa para processar contatos. |
| `PublishUp` | `Timestamp` | Data e hora programada para iniciar a campanha. |
| `PublishDown` | `Timestamp` | Data e hora programada para encerrar a campanha. |
| `AllowRestart` | `bool` | Permite que o mesmo contato entre novamente na jornada após sair. |
| `Events` | `ListMap[CampaignEvent]` | Mapa de nós de ação, decisão e condição da campanha. |
| `Forms` | `ListMap[FormSummary]` | Formulários configurados como fonte de entrada de leads. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos configurados como fonte de entrada de contatos. |
| `Category` | `*CategorySummary` | Categoria organizacional atribuída à campanha, quando houver. |
| `DateAdded` | `Timestamp` | Momento em que a campanha foi registrada. |
| `DateModified` | `Timestamp` | Última alteração gravada na definição da campanha. |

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
clone, _, err := client.Campaigns.Clone(ctx, 5)
if err != nil {
	return err
}
fmt.Println(clone.ID, clone.Name)
```

### Campaigns.Contacts

Lista os contatos que participam atualmente de uma campanha.

**Quando usar:** Verifique quem está ativo em determinada jornada antes de alterá-la ou pausá-la.

**Rota da API:** `GET /api/campaigns/{id}/contacts`

```go
func (s *CampaignsService) Contacts(ctx context.Context, id int, opts ListOptions) (Page[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha consultada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[Contact], *Response, error)`. Page[Contact] com os contatos inscritos.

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
page, _, err := client.Campaigns.Contacts(ctx, 5, mautic.ListOptions{Limit: 50})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Campaigns.Create

Cria uma nova campanha de automação com suas fontes (segmentos/formulários) e eventos.

**Quando usar:** Cadastre uma nova jornada de nutrição ou onboarding na instância.

**Rota da API:** `POST /api/campaigns/new`

```go
func (s *CampaignsService) Create(ctx context.Context, in CampaignInput) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da campanha alvo em operações em lote. |
| `in.Name` | `*string` | Não | Nome da campanha de automação. |
| `in.Description` | `*string` | Não | Texto explicativo da jornada. |
| `in.IsPublished` | `*bool` | Não | Define se a campanha fica publicada e ativa. |
| `in.PublishUp` | `*string` | Não | Data de início da publicação em texto. |
| `in.PublishDown` | `*string` | Não | Data de encerramento da publicação em texto. |
| `in.AllowRestart` | `*bool` | Não | Libera reentrada de contatos que já passaram pela campanha. |
| `in.Category` | `*int` | Não | ID da categoria atribuída à campanha. |
| `in.Events.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `in.Events.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `in.Events.Description` | `*string` | Não | Observação explicando a função do nó. |
| `in.Events.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `in.Events.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `in.Events.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `in.Events.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `in.Events.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `in.Events.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `in.Events.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `in.Events.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |
| `in.Forms.ID` | `int` | Sim | Identificador numérico do formulário referenciado. |
| `in.Lists.ID` | `int` | Sim | Identificador numérico do segmento referenciado. |

**Retorno:** `(Campaign, *Response, error)`. Campaign criada com ID atribuído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da campanha. |
| `Name` | `string` | Título interno exibido na listagem de campanhas. |
| `Description` | `string` | Resumo do objetivo desta jornada de automação. |
| `IsPublished` | `bool` | Indica se a jornada está ativa para processar contatos. |
| `PublishUp` | `Timestamp` | Data e hora programada para iniciar a campanha. |
| `PublishDown` | `Timestamp` | Data e hora programada para encerrar a campanha. |
| `AllowRestart` | `bool` | Permite que o mesmo contato entre novamente na jornada após sair. |
| `Events` | `ListMap[CampaignEvent]` | Mapa de nós de ação, decisão e condição da campanha. |
| `Forms` | `ListMap[FormSummary]` | Formulários configurados como fonte de entrada de leads. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos configurados como fonte de entrada de contatos. |
| `Category` | `*CategorySummary` | Categoria organizacional atribuída à campanha, quando houver. |
| `DateAdded` | `Timestamp` | Momento em que a campanha foi registrada. |
| `DateModified` | `Timestamp` | Última alteração gravada na definição da campanha. |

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
n := "Nutrição Leads"
pub := false
camp, _, err := client.Campaigns.Create(ctx, mautic.CampaignInput{Name: &n, IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(camp.ID)
```

### Campaigns.Delete

Remove permanentemente uma campanha pelo ID.

**Quando usar:** Apague definitivamente uma jornada encerrada.

**Rota da API:** `DELETE /api/campaigns/{id}/delete`

```go
func (s *CampaignsService) Delete(ctx context.Context, id int) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha a excluir. |

**Retorno:** `(Campaign, *Response, error)`. Campaign removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da campanha. |
| `Name` | `string` | Título interno exibido na listagem de campanhas. |
| `Description` | `string` | Resumo do objetivo desta jornada de automação. |
| `IsPublished` | `bool` | Indica se a jornada está ativa para processar contatos. |
| `PublishUp` | `Timestamp` | Data e hora programada para iniciar a campanha. |
| `PublishDown` | `Timestamp` | Data e hora programada para encerrar a campanha. |
| `AllowRestart` | `bool` | Permite que o mesmo contato entre novamente na jornada após sair. |
| `Events` | `ListMap[CampaignEvent]` | Mapa de nós de ação, decisão e condição da campanha. |
| `Forms` | `ListMap[FormSummary]` | Formulários configurados como fonte de entrada de leads. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos configurados como fonte de entrada de contatos. |
| `Category` | `*CategorySummary` | Categoria organizacional atribuída à campanha, quando houver. |
| `DateAdded` | `Timestamp` | Momento em que a campanha foi registrada. |
| `DateModified` | `Timestamp` | Última alteração gravada na definição da campanha. |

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
camp, _, err := client.Campaigns.Delete(ctx, 5)
if err != nil {
	return err
}
fmt.Println(camp.Name)
```

### Campaigns.Export

Baixa em streaming o arquivo de exportação de uma campanha gravando direto em dst com limite de tamanho e idle timeout.

**Quando usar:** Faça backup ou transporte uma campanha completa para outra instalação Mautic.

**Rota da API:** `GET /api/campaigns/export/{campaignID}`

```go
func (s *CampaignsService) Export(ctx context.Context, campaignID int, dst io.Writer, opts DownloadOptions) (int64, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `campaignID` | `int` | Sim | ID da campanha a exportar. |
| `dst` | `io.Writer` | Sim | Destino io.Writer onde os bytes do pacote serão gravados. |
| `opts.MaxBytes` | `int64` | Não | Teto de bytes gravados em dst antes de retornar ErrResponseTooLarge. |
| `opts.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem receber bytes durante o download. |

**Retorno:** `(int64, *Response, error)`. Número de bytes gravados em dst, *Response HTTP e eventual erro.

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
var buf bytes.Buffer
n, _, err := client.Campaigns.Export(ctx, 5, &buf, mautic.DownloadOptions{MaxBytes: 10 << 20})
if err != nil {
	return err
}
fmt.Println(n)
```

### Campaigns.Get

Busca os detalhes, eventos, formulários e segmentos ligados a uma campanha.

**Quando usar:** Inspecione a estrutura completa de uma jornada conhecida.

**Rota da API:** `GET /api/campaigns/{id}`

```go
func (s *CampaignsService) Get(ctx context.Context, id int) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha. |

**Retorno:** `(Campaign, *Response, error)`. Campaign encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da campanha. |
| `Name` | `string` | Título interno exibido na listagem de campanhas. |
| `Description` | `string` | Resumo do objetivo desta jornada de automação. |
| `IsPublished` | `bool` | Indica se a jornada está ativa para processar contatos. |
| `PublishUp` | `Timestamp` | Data e hora programada para iniciar a campanha. |
| `PublishDown` | `Timestamp` | Data e hora programada para encerrar a campanha. |
| `AllowRestart` | `bool` | Permite que o mesmo contato entre novamente na jornada após sair. |
| `Events` | `ListMap[CampaignEvent]` | Mapa de nós de ação, decisão e condição da campanha. |
| `Forms` | `ListMap[FormSummary]` | Formulários configurados como fonte de entrada de leads. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos configurados como fonte de entrada de contatos. |
| `Category` | `*CategorySummary` | Categoria organizacional atribuída à campanha, quando houver. |
| `DateAdded` | `Timestamp` | Momento em que a campanha foi registrada. |
| `DateModified` | `Timestamp` | Última alteração gravada na definição da campanha. |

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
camp, _, err := client.Campaigns.Get(ctx, 5)
if err != nil {
	return err
}
fmt.Println(camp.Name, camp.IsPublished)
```

### Campaigns.Import

Envia um pacote exportado de campanha via multipart/form-data para importação na instância.

**Quando usar:** Restaure ou promova uma campanha exportada de homologação para produção.

**Rota da API:** `POST /api/campaigns/import`

```go
func (s *CampaignsService) Import(ctx context.Context, in UploadInput) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.Filename` | `string` | Não | Nome do arquivo informado no cabeçalho Content-Disposition. |
| `in.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.Body` | `io.Reader` | Não | Fluxo io.Reader com o conteúdo binário a transmitir. |
| `in.Fields` | `map[string]string` | Não | Campos extras do formulário multipart (por exemplo, "subDir"). |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade durante a transmissão do arquivo. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse indicando se a importação foi aceita.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Campaigns.Import(ctx, mautic.UploadInput{
	Filename: "campanha.zip",
	Body:     strings.NewReader("zip-exemplo"),
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Campaigns.List

Retorna uma página de campanhas com suporte a busca, ordenação e filtro de publicadas.

**Quando usar:** Mostre campanhas paginadas ou procure jornadas pelo nome.

**Rota da API:** `GET /api/campaigns`

```go
func (s *CampaignsService) List(ctx context.Context, opts ListOptions) (Page[Campaign], *Response, error)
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

**Retorno:** `(Page[Campaign], *Response, error)`. Page[Campaign] com total e itens da página.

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
page, _, err := client.Campaigns.List(ctx, mautic.ListOptions{Search: "onboarding", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Campaigns.RemoveContact

Retira manualmente um contato de uma campanha para interromper as próximas ações agendadas.

**Quando usar:** Remova o lead da jornada assim que ele converter ou cancelar o interesse.

**Rota da API:** `POST /api/campaigns/{id}/contact/{leadID}/remove`

```go
func (s *CampaignsService) RemoveContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha. |
| `leadID` | `int` | Sim | ID do contato a remover. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando a retirada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Campaigns.RemoveContact(ctx, 5, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Campaigns.Replace

Substitui completamente uma campanha via PUT (zera campos não enviados e cria registro novo se o ID não existir).

**Quando usar:** Use só quando enviar toda a definição da campanha; para edições parciais prefira Campaigns.Update.

**Rota da API:** `PUT /api/campaigns/{id}/edit`

```go
func (s *CampaignsService) Replace(ctx context.Context, id int, in CampaignInput) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha a substituir. |
| `in.ID` | `*int` | Não | ID da campanha alvo em operações em lote. |
| `in.Name` | `*string` | Não | Nome da campanha de automação. |
| `in.Description` | `*string` | Não | Texto explicativo da jornada. |
| `in.IsPublished` | `*bool` | Não | Define se a campanha fica publicada e ativa. |
| `in.PublishUp` | `*string` | Não | Data de início da publicação em texto. |
| `in.PublishDown` | `*string` | Não | Data de encerramento da publicação em texto. |
| `in.AllowRestart` | `*bool` | Não | Libera reentrada de contatos que já passaram pela campanha. |
| `in.Category` | `*int` | Não | ID da categoria atribuída à campanha. |
| `in.Events.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `in.Events.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `in.Events.Description` | `*string` | Não | Observação explicando a função do nó. |
| `in.Events.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `in.Events.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `in.Events.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `in.Events.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `in.Events.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `in.Events.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `in.Events.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `in.Events.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |
| `in.Forms.ID` | `int` | Sim | Identificador numérico do formulário referenciado. |
| `in.Lists.ID` | `int` | Sim | Identificador numérico do segmento referenciado. |

**Retorno:** `(Campaign, *Response, error)`. Campaign gravada após PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da campanha. |
| `Name` | `string` | Título interno exibido na listagem de campanhas. |
| `Description` | `string` | Resumo do objetivo desta jornada de automação. |
| `IsPublished` | `bool` | Indica se a jornada está ativa para processar contatos. |
| `PublishUp` | `Timestamp` | Data e hora programada para iniciar a campanha. |
| `PublishDown` | `Timestamp` | Data e hora programada para encerrar a campanha. |
| `AllowRestart` | `bool` | Permite que o mesmo contato entre novamente na jornada após sair. |
| `Events` | `ListMap[CampaignEvent]` | Mapa de nós de ação, decisão e condição da campanha. |
| `Forms` | `ListMap[FormSummary]` | Formulários configurados como fonte de entrada de leads. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos configurados como fonte de entrada de contatos. |
| `Category` | `*CategorySummary` | Categoria organizacional atribuída à campanha, quando houver. |
| `DateAdded` | `Timestamp` | Momento em que a campanha foi registrada. |
| `DateModified` | `Timestamp` | Última alteração gravada na definição da campanha. |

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
n := "Jornada Completa"
camp, _, err := client.Campaigns.Replace(ctx, 5, mautic.CampaignInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(camp.Name)
```

### Campaigns.Update

Atualiza parcialmente nome, datas de publicação ou status de uma campanha via PATCH.

**Quando usar:** Altere configurações pontuais de uma jornada mantendo eventos e fontes intactos.

**Rota da API:** `PATCH /api/campaigns/{id}/edit`

```go
func (s *CampaignsService) Update(ctx context.Context, id int, in CampaignInput) (Campaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da campanha a atualizar. |
| `in.ID` | `*int` | Não | ID da campanha alvo em operações em lote. |
| `in.Name` | `*string` | Não | Nome da campanha de automação. |
| `in.Description` | `*string` | Não | Texto explicativo da jornada. |
| `in.IsPublished` | `*bool` | Não | Define se a campanha fica publicada e ativa. |
| `in.PublishUp` | `*string` | Não | Data de início da publicação em texto. |
| `in.PublishDown` | `*string` | Não | Data de encerramento da publicação em texto. |
| `in.AllowRestart` | `*bool` | Não | Libera reentrada de contatos que já passaram pela campanha. |
| `in.Category` | `*int` | Não | ID da categoria atribuída à campanha. |
| `in.Events.ID` | `*int` | Não | ID do evento alvo ao enviar edições em lote. |
| `in.Events.Name` | `*string` | Não | Rótulo dado ao passo da jornada. |
| `in.Events.Description` | `*string` | Não | Observação explicando a função do nó. |
| `in.Events.Type` | `*string` | Não | Chave do tipo de evento do Mautic. |
| `in.Events.EventType` | `*string` | Não | Categoria do nó ("action", "decision" ou "condition"). |
| `in.Events.Order` | `*int` | Não | Ordem de execução no fluxo. |
| `in.Events.TriggerMode` | `*string` | Não | Modo de agendamento do disparo. |
| `in.Events.TriggerDate` | `*string` | Não | Data e hora de disparo em texto quando agendado por data. |
| `in.Events.TriggerInterval` | `*int` | Não | Valor numérico do atraso. |
| `in.Events.TriggerIntervalUnit` | `*string` | Não | Unidade temporal do atraso. |
| `in.Events.Properties` | `json.RawMessage` | Não | Propriedades JSON próprias do tipo de evento. |
| `in.Forms.ID` | `int` | Sim | Identificador numérico do formulário referenciado. |
| `in.Lists.ID` | `int` | Sim | Identificador numérico do segmento referenciado. |

**Retorno:** `(Campaign, *Response, error)`. Campaign atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da campanha. |
| `Name` | `string` | Título interno exibido na listagem de campanhas. |
| `Description` | `string` | Resumo do objetivo desta jornada de automação. |
| `IsPublished` | `bool` | Indica se a jornada está ativa para processar contatos. |
| `PublishUp` | `Timestamp` | Data e hora programada para iniciar a campanha. |
| `PublishDown` | `Timestamp` | Data e hora programada para encerrar a campanha. |
| `AllowRestart` | `bool` | Permite que o mesmo contato entre novamente na jornada após sair. |
| `Events` | `ListMap[CampaignEvent]` | Mapa de nós de ação, decisão e condição da campanha. |
| `Forms` | `ListMap[FormSummary]` | Formulários configurados como fonte de entrada de leads. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos configurados como fonte de entrada de contatos. |
| `Category` | `*CategorySummary` | Categoria organizacional atribuída à campanha, quando houver. |
| `DateAdded` | `Timestamp` | Momento em que a campanha foi registrada. |
| `DateModified` | `Timestamp` | Última alteração gravada na definição da campanha. |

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
pub := true
camp, _, err := client.Campaigns.Update(ctx, 5, mautic.CampaignInput{IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(camp.IsPublished)
```

