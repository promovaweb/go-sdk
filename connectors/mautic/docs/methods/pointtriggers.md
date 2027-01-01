# PointTriggers (Mautic SDK para Go)

Gatilhos disparados automaticamente quando um contato atinge um limiar de pontos.

### PointTriggers.All

Percorre todos os gatilhos de limiar de pontos configurados no Mautic.

**Quando usar:** Audite todas as automações disparadas por pontuação mínima.

**Rota da API:** Iterador Go que pagina PointTriggers.List automaticamente.

```go
func (s *PointTriggersService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointTrigger, error]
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

**Retorno:** `iter.Seq2[PointTrigger, error]`. iter.Seq2[PointTrigger, error] entregando cada gatilho.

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
for tr, err := range client.PointTriggers.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(tr.ID, tr.Points)
}
```

### PointTriggers.BatchCreate

Cadastra vários gatilhos de pontos em uma única requisição.

**Quando usar:** Configure degraus de qualificação (MQL, SQL) em lote.

**Rota da API:** `POST /api/points/triggers/batch/new`

```go
func (s *PointTriggersService) BatchCreate(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do gatilho alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do gatilho. |
| `items.Description` | `*string` | Não | Descrição do comportamento. |
| `items.Points` | `*int` | Não | Limiar mínimo de pontuação. |
| `items.Color` | `*string` | Não | Cor hexadecimal do selo. |
| `items.TriggerExistingLeads` | `*bool` | Não | Aplica também aos contatos que já atingiram a meta. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o gatilho. |
| `items.Events.ID` | `FlexInt` | Não | Identificador do evento do gatilho. |
| `items.Events.Name` | `string` | Não | Nome do evento. |
| `items.Events.Description` | `string` | Não | Descrição da ação executada. |
| `items.Events.Type` | `string` | Não | Chave técnica do evento (ex.: "email.send"). |
| `items.Events.Order` | `FlexInt` | Não | Ordem de execução. |
| `items.Events.Properties` | `json.RawMessage` | Não | Configuração JSON específica do evento. |
| `items.Category` | `*int` | Não | ID da categoria. |
| `items.Group` | `*int` | Não | ID do grupo de pontos monitorado. |

**Retorno:** `(BatchResult[PointTrigger], *Response, error)`. BatchResult[PointTrigger] com os gatilhos salvos.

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
n := "Atingiu MQL"
pts := 50
res, _, err := client.PointTriggers.BatchCreate(ctx, []mautic.PointTriggerInput{{Name: &n, Points: &pts}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointTriggers.BatchDelete

Apaga definitivamente os gatilhos de pontos indicados em ids.

**Quando usar:** Exclua em lote gatilhos obsoletos.

**Rota da API:** `DELETE /api/points/triggers/batch/delete`

```go
func (s *PointTriggersService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointTrigger], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos gatilhos a apagar. |

**Retorno:** `(BatchResult[PointTrigger], *Response, error)`. BatchResult[PointTrigger] confirmando a exclusão.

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
res, _, err := client.PointTriggers.BatchDelete(ctx, []int{6, 7})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointTriggers.BatchReplace

Substitui inteiramente vários gatilhos de pontos via PUT.

**Quando usar:** Reenvie limiares e eventos completos de vários gatilhos.

**Rota da API:** `PUT /api/points/triggers/batch/edit`

```go
func (s *PointTriggersService) BatchReplace(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do gatilho alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do gatilho. |
| `items.Description` | `*string` | Não | Descrição do comportamento. |
| `items.Points` | `*int` | Não | Limiar mínimo de pontuação. |
| `items.Color` | `*string` | Não | Cor hexadecimal do selo. |
| `items.TriggerExistingLeads` | `*bool` | Não | Aplica também aos contatos que já atingiram a meta. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o gatilho. |
| `items.Events.ID` | `FlexInt` | Não | Identificador do evento do gatilho. |
| `items.Events.Name` | `string` | Não | Nome do evento. |
| `items.Events.Description` | `string` | Não | Descrição da ação executada. |
| `items.Events.Type` | `string` | Não | Chave técnica do evento (ex.: "email.send"). |
| `items.Events.Order` | `FlexInt` | Não | Ordem de execução. |
| `items.Events.Properties` | `json.RawMessage` | Não | Configuração JSON específica do evento. |
| `items.Category` | `*int` | Não | ID da categoria. |
| `items.Group` | `*int` | Não | ID do grupo de pontos monitorado. |

**Retorno:** `(BatchResult[PointTrigger], *Response, error)`. BatchResult[PointTrigger] após PUT.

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
id := 6
pts := 75
res, _, err := client.PointTriggers.BatchReplace(ctx, []mautic.PointTriggerInput{{ID: &id, Points: &pts}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointTriggers.BatchUpdate

Altera parcialmente múltiplos gatilhos de pontos via PATCH.

**Quando usar:** Ajuste os limiares mínimos de vários gatilhos mantendo seus eventos.

**Rota da API:** `PATCH /api/points/triggers/batch/edit`

```go
func (s *PointTriggersService) BatchUpdate(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do gatilho alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do gatilho. |
| `items.Description` | `*string` | Não | Descrição do comportamento. |
| `items.Points` | `*int` | Não | Limiar mínimo de pontuação. |
| `items.Color` | `*string` | Não | Cor hexadecimal do selo. |
| `items.TriggerExistingLeads` | `*bool` | Não | Aplica também aos contatos que já atingiram a meta. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o gatilho. |
| `items.Events.ID` | `FlexInt` | Não | Identificador do evento do gatilho. |
| `items.Events.Name` | `string` | Não | Nome do evento. |
| `items.Events.Description` | `string` | Não | Descrição da ação executada. |
| `items.Events.Type` | `string` | Não | Chave técnica do evento (ex.: "email.send"). |
| `items.Events.Order` | `FlexInt` | Não | Ordem de execução. |
| `items.Events.Properties` | `json.RawMessage` | Não | Configuração JSON específica do evento. |
| `items.Category` | `*int` | Não | ID da categoria. |
| `items.Group` | `*int` | Não | ID do grupo de pontos monitorado. |

**Retorno:** `(BatchResult[PointTrigger], *Response, error)`. BatchResult[PointTrigger] modificado.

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
id := 6
pub := true
res, _, err := client.PointTriggers.BatchUpdate(ctx, []mautic.PointTriggerInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointTriggers.Create

Cria um novo gatilho disparado quando o contato alcança a pontuação mínima definida.

**Quando usar:** Automatize troca de estágio, envio de e-mail ou adição em campanha ao cruzar um score.

**Rota da API:** `POST /api/points/triggers/new`

```go
func (s *PointTriggersService) Create(ctx context.Context, in PointTriggerInput) (PointTrigger, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do gatilho alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do gatilho. |
| `in.Description` | `*string` | Não | Descrição do comportamento. |
| `in.Points` | `*int` | Não | Limiar mínimo de pontuação. |
| `in.Color` | `*string` | Não | Cor hexadecimal do selo. |
| `in.TriggerExistingLeads` | `*bool` | Não | Aplica também aos contatos que já atingiram a meta. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o gatilho. |
| `in.Events.ID` | `FlexInt` | Não | Identificador do evento do gatilho. |
| `in.Events.Name` | `string` | Não | Nome do evento. |
| `in.Events.Description` | `string` | Não | Descrição da ação executada. |
| `in.Events.Type` | `string` | Não | Chave técnica do evento (ex.: "email.send"). |
| `in.Events.Order` | `FlexInt` | Não | Ordem de execução. |
| `in.Events.Properties` | `json.RawMessage` | Não | Configuração JSON específica do evento. |
| `in.Category` | `*int` | Não | ID da categoria. |
| `in.Group` | `*int` | Não | ID do grupo de pontos monitorado. |

**Retorno:** `(PointTrigger, *Response, error)`. PointTrigger criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do gatilho. |
| `Name` | `string` | Nome do gatilho de pontuação. |
| `Description` | `string` | Descrição da automação disparada. |
| `Points` | `FlexInt` | Pontuação mínima necessária para acionar o gatilho. |
| `Color` | `string` | Cor hexadecimal aplicada ao selo do contato ao disparar. |
| `TriggerExistingLeads` | `bool` | Indica se contatos que já superam o limiar também são disparados. |
| `IsPublished` | `bool` | Indica se o gatilho está ativo. |
| `Events` | `ListMap[PointTriggerEvent]` | Mapa de eventos executados ao atingir o limiar. |
| `Category` | `*CategorySummary` | Categoria do gatilho, se houver. |
| `Group` | `*PointGroupSummary` | Grupo de pontos monitorado, quando multi-score. |
| `DateAdded` | `Timestamp` | Data de criação do gatilho. |
| `DateModified` | `Timestamp` | Data da última alteração do gatilho. |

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
n := "Lead Quente"
pts := 100
tr, _, err := client.PointTriggers.Create(ctx, mautic.PointTriggerInput{Name: &n, Points: &pts})
if err != nil {
	return err
}
fmt.Println(tr.ID)
```

### PointTriggers.Delete

Remove permanentemente um gatilho de pontos pelo ID.

**Quando usar:** Apague um gatilho que não deve mais ser disparado.

**Rota da API:** `DELETE /api/points/triggers/{id}/delete`

```go
func (s *PointTriggersService) Delete(ctx context.Context, id int) (PointTrigger, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do gatilho. |

**Retorno:** `(PointTrigger, *Response, error)`. PointTrigger removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do gatilho. |
| `Name` | `string` | Nome do gatilho de pontuação. |
| `Description` | `string` | Descrição da automação disparada. |
| `Points` | `FlexInt` | Pontuação mínima necessária para acionar o gatilho. |
| `Color` | `string` | Cor hexadecimal aplicada ao selo do contato ao disparar. |
| `TriggerExistingLeads` | `bool` | Indica se contatos que já superam o limiar também são disparados. |
| `IsPublished` | `bool` | Indica se o gatilho está ativo. |
| `Events` | `ListMap[PointTriggerEvent]` | Mapa de eventos executados ao atingir o limiar. |
| `Category` | `*CategorySummary` | Categoria do gatilho, se houver. |
| `Group` | `*PointGroupSummary` | Grupo de pontos monitorado, quando multi-score. |
| `DateAdded` | `Timestamp` | Data de criação do gatilho. |
| `DateModified` | `Timestamp` | Data da última alteração do gatilho. |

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
tr, _, err := client.PointTriggers.Delete(ctx, 6)
if err != nil {
	return err
}
fmt.Println(tr.Name)
```

### PointTriggers.DeleteEvents

Exclui definitivamente eventos específicos anexados a um gatilho de pontos.

**Quando usar:** Retire uma ação automática de um gatilho sem apagá-lo inteiro.

**Rota da API:** `DELETE /api/points/triggers/{triggerID}/events/delete`

```go
func (s *PointTriggersService) DeleteEvents(ctx context.Context, triggerID int, eventIDs []int) (PointTrigger, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `triggerID` | `int` | Sim | ID do gatilho. |
| `eventIDs` | `[]int` | Sim | IDs dos eventos do gatilho a remover. |

**Retorno:** `(PointTrigger, *Response, error)`. PointTrigger atualizado sem os eventos removidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do gatilho. |
| `Name` | `string` | Nome do gatilho de pontuação. |
| `Description` | `string` | Descrição da automação disparada. |
| `Points` | `FlexInt` | Pontuação mínima necessária para acionar o gatilho. |
| `Color` | `string` | Cor hexadecimal aplicada ao selo do contato ao disparar. |
| `TriggerExistingLeads` | `bool` | Indica se contatos que já superam o limiar também são disparados. |
| `IsPublished` | `bool` | Indica se o gatilho está ativo. |
| `Events` | `ListMap[PointTriggerEvent]` | Mapa de eventos executados ao atingir o limiar. |
| `Category` | `*CategorySummary` | Categoria do gatilho, se houver. |
| `Group` | `*PointGroupSummary` | Grupo de pontos monitorado, quando multi-score. |
| `DateAdded` | `Timestamp` | Data de criação do gatilho. |
| `DateModified` | `Timestamp` | Data da última alteração do gatilho. |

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
tr, _, err := client.PointTriggers.DeleteEvents(ctx, 6, []int{301})
if err != nil {
	return err
}
fmt.Println(tr.ID)
```

### PointTriggers.EventTypes

Lista os tipos de eventos aceitos dentro de gatilhos de pontos na instância.

**Quando usar:** Descubra as chaves válidas para PointTriggerEvent.Type.

**Rota da API:** `GET /api/points/triggers/events/types`

```go
func (s *PointTriggersService) EventTypes(ctx context.Context) (TypesMapResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(TypesMapResponse, *Response, error)`. TypesMapResponse com o mapa de tipos disponíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Types` | `json.RawMessage` | Mapa JSON bruto com chaves de tipo e suas definições. |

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
types, _, err := client.PointTriggers.EventTypes(ctx)
if err != nil {
	return err
}
fmt.Println(len(types.Types))
```

### PointTriggers.Get

Consulta limiar de pontos, cor do selo e eventos de um gatilho.

**Quando usar:** Inspecione o que será disparado quando um lead cruzar o limiar.

**Rota da API:** `GET /api/points/triggers/{id}`

```go
func (s *PointTriggersService) Get(ctx context.Context, id int) (PointTrigger, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do gatilho. |

**Retorno:** `(PointTrigger, *Response, error)`. PointTrigger encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do gatilho. |
| `Name` | `string` | Nome do gatilho de pontuação. |
| `Description` | `string` | Descrição da automação disparada. |
| `Points` | `FlexInt` | Pontuação mínima necessária para acionar o gatilho. |
| `Color` | `string` | Cor hexadecimal aplicada ao selo do contato ao disparar. |
| `TriggerExistingLeads` | `bool` | Indica se contatos que já superam o limiar também são disparados. |
| `IsPublished` | `bool` | Indica se o gatilho está ativo. |
| `Events` | `ListMap[PointTriggerEvent]` | Mapa de eventos executados ao atingir o limiar. |
| `Category` | `*CategorySummary` | Categoria do gatilho, se houver. |
| `Group` | `*PointGroupSummary` | Grupo de pontos monitorado, quando multi-score. |
| `DateAdded` | `Timestamp` | Data de criação do gatilho. |
| `DateModified` | `Timestamp` | Data da última alteração do gatilho. |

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
tr, _, err := client.PointTriggers.Get(ctx, 6)
if err != nil {
	return err
}
fmt.Println(tr.Name, tr.Points)
```

### PointTriggers.List

Lista uma página de gatilhos de pontos configurados.

**Quando usar:** Consulte gatilhos com paginação manual.

**Rota da API:** `GET /api/points/triggers`

```go
func (s *PointTriggersService) List(ctx context.Context, opts ListOptions) (Page[PointTrigger], *Response, error)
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

**Retorno:** `(Page[PointTrigger], *Response, error)`. Page[PointTrigger] da consulta.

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
page, _, err := client.PointTriggers.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### PointTriggers.Replace

Sobrescreve integralmente um gatilho de pontos via PUT (campos omitidos são limpos).

**Quando usar:** Use só quando reenviar o gatilho completo; prefira PointTriggers.Update para ajustes simples.

**Rota da API:** `PUT /api/points/triggers/{id}/edit`

```go
func (s *PointTriggersService) Replace(ctx context.Context, id int, in PointTriggerInput) (PointTrigger, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do gatilho. |
| `in.ID` | `*int` | Não | ID do gatilho alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do gatilho. |
| `in.Description` | `*string` | Não | Descrição do comportamento. |
| `in.Points` | `*int` | Não | Limiar mínimo de pontuação. |
| `in.Color` | `*string` | Não | Cor hexadecimal do selo. |
| `in.TriggerExistingLeads` | `*bool` | Não | Aplica também aos contatos que já atingiram a meta. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o gatilho. |
| `in.Events.ID` | `FlexInt` | Não | Identificador do evento do gatilho. |
| `in.Events.Name` | `string` | Não | Nome do evento. |
| `in.Events.Description` | `string` | Não | Descrição da ação executada. |
| `in.Events.Type` | `string` | Não | Chave técnica do evento (ex.: "email.send"). |
| `in.Events.Order` | `FlexInt` | Não | Ordem de execução. |
| `in.Events.Properties` | `json.RawMessage` | Não | Configuração JSON específica do evento. |
| `in.Category` | `*int` | Não | ID da categoria. |
| `in.Group` | `*int` | Não | ID do grupo de pontos monitorado. |

**Retorno:** `(PointTrigger, *Response, error)`. PointTrigger gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do gatilho. |
| `Name` | `string` | Nome do gatilho de pontuação. |
| `Description` | `string` | Descrição da automação disparada. |
| `Points` | `FlexInt` | Pontuação mínima necessária para acionar o gatilho. |
| `Color` | `string` | Cor hexadecimal aplicada ao selo do contato ao disparar. |
| `TriggerExistingLeads` | `bool` | Indica se contatos que já superam o limiar também são disparados. |
| `IsPublished` | `bool` | Indica se o gatilho está ativo. |
| `Events` | `ListMap[PointTriggerEvent]` | Mapa de eventos executados ao atingir o limiar. |
| `Category` | `*CategorySummary` | Categoria do gatilho, se houver. |
| `Group` | `*PointGroupSummary` | Grupo de pontos monitorado, quando multi-score. |
| `DateAdded` | `Timestamp` | Data de criação do gatilho. |
| `DateModified` | `Timestamp` | Data da última alteração do gatilho. |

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
n := "Lead VIP"
pts := 150
tr, _, err := client.PointTriggers.Replace(ctx, 6, mautic.PointTriggerInput{Name: &n, Points: &pts})
if err != nil {
	return err
}
fmt.Println(tr.Points)
```

### PointTriggers.Update

Edita parcialmente o limiar, cor ou status de um gatilho de pontos via PATCH.

**Quando usar:** Recalibre o mínimo de pontos sem apagar os eventos ligados ao gatilho.

**Rota da API:** `PATCH /api/points/triggers/{id}/edit`

```go
func (s *PointTriggersService) Update(ctx context.Context, id int, in PointTriggerInput) (PointTrigger, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do gatilho. |
| `in.ID` | `*int` | Não | ID do gatilho alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do gatilho. |
| `in.Description` | `*string` | Não | Descrição do comportamento. |
| `in.Points` | `*int` | Não | Limiar mínimo de pontuação. |
| `in.Color` | `*string` | Não | Cor hexadecimal do selo. |
| `in.TriggerExistingLeads` | `*bool` | Não | Aplica também aos contatos que já atingiram a meta. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o gatilho. |
| `in.Events.ID` | `FlexInt` | Não | Identificador do evento do gatilho. |
| `in.Events.Name` | `string` | Não | Nome do evento. |
| `in.Events.Description` | `string` | Não | Descrição da ação executada. |
| `in.Events.Type` | `string` | Não | Chave técnica do evento (ex.: "email.send"). |
| `in.Events.Order` | `FlexInt` | Não | Ordem de execução. |
| `in.Events.Properties` | `json.RawMessage` | Não | Configuração JSON específica do evento. |
| `in.Category` | `*int` | Não | ID da categoria. |
| `in.Group` | `*int` | Não | ID do grupo de pontos monitorado. |

**Retorno:** `(PointTrigger, *Response, error)`. PointTrigger atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do gatilho. |
| `Name` | `string` | Nome do gatilho de pontuação. |
| `Description` | `string` | Descrição da automação disparada. |
| `Points` | `FlexInt` | Pontuação mínima necessária para acionar o gatilho. |
| `Color` | `string` | Cor hexadecimal aplicada ao selo do contato ao disparar. |
| `TriggerExistingLeads` | `bool` | Indica se contatos que já superam o limiar também são disparados. |
| `IsPublished` | `bool` | Indica se o gatilho está ativo. |
| `Events` | `ListMap[PointTriggerEvent]` | Mapa de eventos executados ao atingir o limiar. |
| `Category` | `*CategorySummary` | Categoria do gatilho, se houver. |
| `Group` | `*PointGroupSummary` | Grupo de pontos monitorado, quando multi-score. |
| `DateAdded` | `Timestamp` | Data de criação do gatilho. |
| `DateModified` | `Timestamp` | Data da última alteração do gatilho. |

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
pts := 120
tr, _, err := client.PointTriggers.Update(ctx, 6, mautic.PointTriggerInput{Points: &pts})
if err != nil {
	return err
}
fmt.Println(tr.Points)
```

