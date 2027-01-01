# Contacts (Mautic SDK para Go)

Gestão completa de contatos (leads), pontos, grupos de pontos, DNC, tags UTM, atividades e relacionamentos.

### Contacts.Activity

Consulta o histórico de eventos e interações (e-mails, páginas, formulários) de um contato.

**Quando usar:** Exiba a linha do tempo de engajamento de um lead específico.

**Rota da API:** `GET /api/contacts/{id}/activity`

```go
func (s *ContactsService) Activity(ctx context.Context, id int, opts ListOptions) (ActivityResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(ActivityResponse, *Response, error)`. ActivityResponse com a lista de eventos e contagem total.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `ListMap[ActivityEvent]` | Eventos cronológicos retornados para a consulta. |
| `Total` | `FlexInt` | Contagem total de eventos correspondentes. |
| `Types` | `json.RawMessage` | Mapa JSON de chaves de tipos de atividade para rótulos. |
| `Filters` | `json.RawMessage` | Eco em JSON dos filtros aplicados na requisição. |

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
act, _, err := client.Contacts.Activity(ctx, 101, mautic.ListOptions{Limit: 25})
if err != nil {
	return err
}
fmt.Println(act.Total)
```

### Contacts.AddDNC

Inclui um contato na lista Do Not Contact (DNC) para um canal como "email" ou "sms", bloqueando novos envios.

**Quando usar:** Registre descadastro, bounce ou bloqueio legal vindo de outro sistema para proteger a entregabilidade.

**Rota da API:** `POST /api/contacts/{id}/dnc/{channel}/add`

```go
func (s *ContactsService) AddDNC(ctx context.Context, id int, channel string, in *DNCInput) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |
| `channel` | `string` | Sim | Canal bloqueado (por exemplo, "email" ou "sms"). |
| `in.Reason` | `*int` | Não | Código numérico de motivo do bloqueio (ex.: 1 descadastro, 2 bounce, 3 manual). |
| `in.Comments` | `*string` | Não | Justificativa registrada no histórico de DNC. |
| `in.ChannelID` | `*int` | Não | ID da entidade de canal relacionada ao bloqueio, quando houver. |

**Retorno:** `(Contact, *Response, error)`. Contact atualizado com o registro DNC.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
reason := 1
comment := "Solicitou descadastro no portal"
c, _, err := client.Contacts.AddDNC(ctx, 101, "email", &mautic.DNCInput{Reason: &reason, Comments: &comment})
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.AddUTM

Anexa um registro de parâmetros UTM (origem, mídia, campanha) ao histórico do contato.

**Quando usar:** Grave a atribuição de aquisição capturada no seu site ou checkout.

**Rota da API:** `POST /api/contacts/{id}/utm/add`

```go
func (s *ContactsService) AddUTM(ctx context.Context, id int, in UTMTagInput) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |
| `in.UTMCampaign` | `*string` | Não | Valor de utm_campaign. |
| `in.UTMContent` | `*string` | Não | Valor de utm_content. |
| `in.UTMMedium` | `*string` | Não | Valor de utm_medium. |
| `in.UTMSource` | `*string` | Não | Valor de utm_source. |
| `in.UTMTerm` | `*string` | Não | Valor de utm_term. |
| `in.URL` | `*string` | Não | Endereço da página de entrada acessada. |
| `in.Referer` | `*string` | Não | URL de referência de onde o visitante veio. |
| `in.UserAgent` | `*string` | Não | User-Agent do navegador do visitante. |
| `in.RemoteHost` | `*string` | Não | Host remoto do visitante. |

**Retorno:** `(Contact, *Response, error)`. Contact atualizado com a nova entrada UTM.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
src := "newsletter"
camp := "lancamento"
c, _, err := client.Contacts.AddUTM(ctx, 101, mautic.UTMTagInput{UTMSource: &src, UTMCampaign: &camp})
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.AdjustPointGroup

Ajusta a pontuação de um contato em um grupo de pontos usando operador plus, minus, set, divide ou times.

**Quando usar:** Atualize scores independentes (como engajamento técnico ou fit comercial) de um lead.

**Rota da API:** `POST /api/contacts/{contactID}/points/groups/{groupID}/{operator}/{value}`

```go
func (s *ContactsService) AdjustPointGroup(ctx context.Context, contactID, groupID int, operator string, value int, in *PointsAdjustInput) (PointGroupScore, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `contactID` | `int` | Sim | ID do contato. |
| `groupID` | `int` | Sim | ID do grupo de pontos. |
| `operator` | `string` | Sim | Operador de ajuste (PointOperatorPlus, PointOperatorMinus, PointOperatorSet, PointOperatorDivide ou PointOperatorTimes). |
| `value` | `int` | Sim | Valor inteiro aplicado pelo operador. |
| `in.EventName` | `*string` | Não | Nome do evento exibido na linha do tempo de pontuação. |
| `in.ActionName` | `*string` | Não | Descrição da ação responsável pelo ajuste. |

**Retorno:** `(PointGroupScore, *Response, error)`. PointGroupScore com a pontuação resultante no grupo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Score` | `FlexInt` | Valor numérico acumulado no grupo. |
| `Group` | `PointGroup` | Metadados do grupo de pontos correspondente. |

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
ev := "Participou do webinar"
score, _, err := client.Contacts.AdjustPointGroup(ctx, 101, 2, mautic.PointOperatorPlus, 15, &mautic.PointsAdjustInput{EventName: &ev})
if err != nil {
	return err
}
fmt.Println(score.Score)
```

### Contacts.AdjustPoints

Soma ou subtrai pontos globais de um contato sem repetição automática em falha.

**Quando usar:** Premie ou penalize a pontuação principal do lead a partir de eventos do seu produto.

**Rota da API:** `POST /api/contacts/{leadID}/points/{operator}/{delta}`

```go
func (s *ContactsService) AdjustPoints(ctx context.Context, leadID int, operator string, delta int, in *PointsAdjustInput) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `leadID` | `int` | Sim | ID do contato. |
| `operator` | `string` | Sim | Operador ("plus" ou "minus"). |
| `delta` | `int` | Sim | Quantidade de pontos a somar ou subtrair. |
| `in.EventName` | `*string` | Não | Nome do evento exibido na linha do tempo de pontuação. |
| `in.ActionName` | `*string` | Não | Descrição da ação responsável pelo ajuste. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando o ajuste de pontos.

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
ev := "Ativou conta"
res, _, err := client.Contacts.AdjustPoints(ctx, 101, mautic.PointOperatorPlus, 20, &mautic.PointsAdjustInput{EventName: &ev})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Contacts.All

Itera sobre todos os contatos que atendem aos critérios de busca informados.

**Quando usar:** Percorra toda a base de leads ou um recorte filtrado sem gerenciar offsets.

**Rota da API:** Iterador Go que pagina Contacts.List automaticamente.

```go
func (s *ContactsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Contact, error]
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

**Retorno:** `iter.Seq2[Contact, error]`. iter.Seq2[Contact, error] entregando cada contato.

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
for c, err := range client.Contacts.All(ctx, mautic.ListOptions{Search: "tag:cliente", Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(c.ID, c.Points)
}
```

### Contacts.AllActivity

Consulta o histórico global de atividades de todos os contatos da instância.

**Quando usar:** Monitore eventos recentes da base inteira em relatórios ou pipelines de dados.

**Rota da API:** `GET /api/contacts/activity`

```go
func (s *ContactsService) AllActivity(ctx context.Context, opts ListOptions) (ActivityResponse, *Response, error)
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

**Retorno:** `(ActivityResponse, *Response, error)`. ActivityResponse com eventos globais e total.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `ListMap[ActivityEvent]` | Eventos cronológicos retornados para a consulta. |
| `Total` | `FlexInt` | Contagem total de eventos correspondentes. |
| `Types` | `json.RawMessage` | Mapa JSON de chaves de tipos de atividade para rótulos. |
| `Filters` | `json.RawMessage` | Eco em JSON dos filtros aplicados na requisição. |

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
act, _, err := client.Contacts.AllActivity(ctx, mautic.ListOptions{Limit: 50})
if err != nil {
	return err
}
fmt.Println(act.Total)
```

### Contacts.BatchCreate

Cria até api_batch_max_limit (padrão 200) contatos em uma única chamada.

**Quando usar:** Importe leads em lote respeitando o limite de lote configurado na instância.

**Rota da API:** `POST /api/contacts/batch/new`

```go
func (s *ContactsService) BatchCreate(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do contato alvo em lotes de atualização. |
| `items.FirstName` | `*string` | Não | Primeiro nome do lead. |
| `items.LastName` | `*string` | Não | Sobrenome do lead. |
| `items.Email` | `*string` | Não | Endereço de e-mail principal do contato. |
| `items.Phone` | `*string` | Não | Telefone fixo ou comercial. |
| `items.Mobile` | `*string` | Não | Telefone celular do contato. |
| `items.Company` | `*string` | Não | Nome da empresa informada no perfil. |
| `items.Position` | `*string` | Não | Cargo ou função profissional. |
| `items.City` | `*string` | Não | Cidade de residência ou atuação. |
| `items.State` | `*string` | Não | Estado ou província. |
| `items.Country` | `*string` | Não | País do contato. |
| `items.Zipcode` | `*string` | Não | CEP ou código postal. |
| `items.Points` | `*int` | Não | Pontuação inicial ou atualizada do lead. |
| `items.Owner` | `*int` | Não | ID do usuário proprietário. |
| `items.Stage` | `*int` | Não | ID do estágio no funil. |
| `items.Tags` | `[]string` | Não | Etiquetas a acrescentar ou remover (use prefixo "-" para remover). |
| `items.IPAddress` | `*string` | Não | Endereço IP associado manualmente ao cadastro. |
| `items.LastActive` | `*string` | Não | Timestamp textual de última atividade. |
| `items.OverwriteWithBlank` | `*bool` | Não | Quando true, permite que strings vazias apaguem valores existentes durante mesclagem. |

**Retorno:** `(BatchResult[Contact], *Response, error)`. BatchResult[Contact] com os contatos salvos e falhas por índice.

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
em := "joana@example.com"
fn := "Joana"
res, _, err := client.Contacts.BatchCreate(ctx, []mautic.ContactInput{{Email: &em, FirstName: &fn}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Contacts.BatchDelete

Exclui definitivamente todos os contatos listados em ids. Ação irreversível sem retry automático.

**Quando usar:** Use em rotinas de higienização ou atendimento em lote a pedidos de remoção.

**Rota da API:** `DELETE /api/contacts/batch/delete`

```go
func (s *ContactsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos contatos a excluir permanentemente. |

**Retorno:** `(BatchResult[Contact], *Response, error)`. BatchResult[Contact] com os contatos removidos.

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
res, _, err := client.Contacts.BatchDelete(ctx, []int{101, 102})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Contacts.BatchReplace

Substitui integralmente múltiplos contatos via PUT (apaga campos omitidos e cria novos registros se o ID não existir).

**Quando usar:** Reserve para reescrita total; prefira Contacts.BatchUpdate para editar apenas parte dos campos.

**Rota da API:** `PUT /api/contacts/batch/edit`

```go
func (s *ContactsService) BatchReplace(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do contato alvo em lotes de atualização. |
| `items.FirstName` | `*string` | Não | Primeiro nome do lead. |
| `items.LastName` | `*string` | Não | Sobrenome do lead. |
| `items.Email` | `*string` | Não | Endereço de e-mail principal do contato. |
| `items.Phone` | `*string` | Não | Telefone fixo ou comercial. |
| `items.Mobile` | `*string` | Não | Telefone celular do contato. |
| `items.Company` | `*string` | Não | Nome da empresa informada no perfil. |
| `items.Position` | `*string` | Não | Cargo ou função profissional. |
| `items.City` | `*string` | Não | Cidade de residência ou atuação. |
| `items.State` | `*string` | Não | Estado ou província. |
| `items.Country` | `*string` | Não | País do contato. |
| `items.Zipcode` | `*string` | Não | CEP ou código postal. |
| `items.Points` | `*int` | Não | Pontuação inicial ou atualizada do lead. |
| `items.Owner` | `*int` | Não | ID do usuário proprietário. |
| `items.Stage` | `*int` | Não | ID do estágio no funil. |
| `items.Tags` | `[]string` | Não | Etiquetas a acrescentar ou remover (use prefixo "-" para remover). |
| `items.IPAddress` | `*string` | Não | Endereço IP associado manualmente ao cadastro. |
| `items.LastActive` | `*string` | Não | Timestamp textual de última atividade. |
| `items.OverwriteWithBlank` | `*bool` | Não | Quando true, permite que strings vazias apaguem valores existentes durante mesclagem. |

**Retorno:** `(BatchResult[Contact], *Response, error)`. BatchResult[Contact] resultante do PUT.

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
id := 101
em := "joana@example.com"
res, _, err := client.Contacts.BatchReplace(ctx, []mautic.ContactInput{{ID: &id, Email: &em}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Contacts.BatchUpdate

Atualiza parcialmente vários contatos via PATCH sem apagar campos omitidos.

**Quando usar:** Aplique tags, troque estágio ou atualize telefones de dezenas de leads em uma chamada.

**Rota da API:** `PATCH /api/contacts/batch/edit`

```go
func (s *ContactsService) BatchUpdate(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do contato alvo em lotes de atualização. |
| `items.FirstName` | `*string` | Não | Primeiro nome do lead. |
| `items.LastName` | `*string` | Não | Sobrenome do lead. |
| `items.Email` | `*string` | Não | Endereço de e-mail principal do contato. |
| `items.Phone` | `*string` | Não | Telefone fixo ou comercial. |
| `items.Mobile` | `*string` | Não | Telefone celular do contato. |
| `items.Company` | `*string` | Não | Nome da empresa informada no perfil. |
| `items.Position` | `*string` | Não | Cargo ou função profissional. |
| `items.City` | `*string` | Não | Cidade de residência ou atuação. |
| `items.State` | `*string` | Não | Estado ou província. |
| `items.Country` | `*string` | Não | País do contato. |
| `items.Zipcode` | `*string` | Não | CEP ou código postal. |
| `items.Points` | `*int` | Não | Pontuação inicial ou atualizada do lead. |
| `items.Owner` | `*int` | Não | ID do usuário proprietário. |
| `items.Stage` | `*int` | Não | ID do estágio no funil. |
| `items.Tags` | `[]string` | Não | Etiquetas a acrescentar ou remover (use prefixo "-" para remover). |
| `items.IPAddress` | `*string` | Não | Endereço IP associado manualmente ao cadastro. |
| `items.LastActive` | `*string` | Não | Timestamp textual de última atividade. |
| `items.OverwriteWithBlank` | `*bool` | Não | Quando true, permite que strings vazias apaguem valores existentes durante mesclagem. |

**Retorno:** `(BatchResult[Contact], *Response, error)`. BatchResult[Contact] atualizado.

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
id := 101
res, _, err := client.Contacts.BatchUpdate(ctx, []mautic.ContactInput{{ID: &id, Tags: []string{"ativo"}}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Contacts.Campaigns

Lista as campanhas de automação às quais um contato pertence.

**Quando usar:** Verifique em quais jornadas um lead está inscrito.

**Rota da API:** `GET /api/contacts/{id}/campaigns`

```go
func (s *ContactsService) Campaigns(ctx context.Context, id int) (Page[Campaign], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |

**Retorno:** `(Page[Campaign], *Response, error)`. Page[Campaign] com as campanhas do contato.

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
page, _, err := client.Contacts.Campaigns(ctx, 101)
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.Companies

Lista as empresas vinculadas a um contato.

**Quando usar:** Descubra a quais contas B2B um lead está associado.

**Rota da API:** `GET /api/contacts/{id}/companies`

```go
func (s *ContactsService) Companies(ctx context.Context, id int) (Page[Company], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |

**Retorno:** `(Page[Company], *Response, error)`. Page[Company] com as empresas do contato.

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
page, _, err := client.Contacts.Companies(ctx, 101)
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.Create

Cria um novo contato (ou mescla automaticamente em contato existente pelo campo único configurado no Mautic, como email).

**Quando usar:** Cadastre leads vindos de formulários próprios, checkouts ou integrações de CRM.

**Rota da API:** `POST /api/contacts/new`

```go
func (s *ContactsService) Create(ctx context.Context, in ContactInput) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do contato alvo em lotes de atualização. |
| `in.FirstName` | `*string` | Não | Primeiro nome do lead. |
| `in.LastName` | `*string` | Não | Sobrenome do lead. |
| `in.Email` | `*string` | Não | Endereço de e-mail principal do contato. |
| `in.Phone` | `*string` | Não | Telefone fixo ou comercial. |
| `in.Mobile` | `*string` | Não | Telefone celular do contato. |
| `in.Company` | `*string` | Não | Nome da empresa informada no perfil. |
| `in.Position` | `*string` | Não | Cargo ou função profissional. |
| `in.City` | `*string` | Não | Cidade de residência ou atuação. |
| `in.State` | `*string` | Não | Estado ou província. |
| `in.Country` | `*string` | Não | País do contato. |
| `in.Zipcode` | `*string` | Não | CEP ou código postal. |
| `in.Points` | `*int` | Não | Pontuação inicial ou atualizada do lead. |
| `in.Owner` | `*int` | Não | ID do usuário proprietário. |
| `in.Stage` | `*int` | Não | ID do estágio no funil. |
| `in.Tags` | `[]string` | Não | Etiquetas a acrescentar ou remover (use prefixo "-" para remover). |
| `in.IPAddress` | `*string` | Não | Endereço IP associado manualmente ao cadastro. |
| `in.LastActive` | `*string` | Não | Timestamp textual de última atividade. |
| `in.OverwriteWithBlank` | `*bool` | Não | Quando true, permite que strings vazias apaguem valores existentes durante mesclagem. |

**Retorno:** `(Contact, *Response, error)`. Contact criado ou mesclado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
em := "lucas@example.com"
fn := "Lucas"
c, _, err := client.Contacts.Create(ctx, mautic.ContactInput{Email: &em, FirstName: &fn, Tags: []string{"lead"}})
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.Delete

Exclui permanentemente um contato da base do Mautic sem repetição automática.

**Quando usar:** Atenda a solicitações de exclusão definitiva ou remova leads de teste.

**Rota da API:** `DELETE /api/contacts/{id}/delete`

```go
func (s *ContactsService) Delete(ctx context.Context, id int) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato a excluir. |

**Retorno:** `(Contact, *Response, error)`. Contact excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
c, _, err := client.Contacts.Delete(ctx, 101)
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.Devices

Lista os dispositivos rastreados associados a um contato.

**Quando usar:** Inspecione navegadores, sistemas operacionais e aparelhos usados pelo lead.

**Rota da API:** `GET /api/contacts/{id}/devices`

```go
func (s *ContactsService) Devices(ctx context.Context, id int) (Page[Device], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |

**Retorno:** `(Page[Device], *Response, error)`. Page[Device] com os dispositivos do contato.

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
page, _, err := client.Contacts.Devices(ctx, 101)
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.Get

Busca todos os campos, tags, UTMs, DNC, estágio e pontos de um contato pelo ID.

**Quando usar:** Leia o perfil completo de um lead antes de tomar decisões no seu backend.

**Rota da API:** `GET /api/contacts/{id}`

```go
func (s *ContactsService) Get(ctx context.Context, id int) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |

**Retorno:** `(Contact, *Response, error)`. Contact completo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
c, _, err := client.Contacts.Get(ctx, 101)
if err != nil {
	return err
}
fmt.Println(c.ID, c.Points)
```

### Contacts.GetPointGroup

Consulta a pontuação de um contato em um grupo de pontos específico.

**Quando usar:** Verifique um score segmentado (por exemplo, pontuação de produto) de um lead.

**Rota da API:** `GET /api/contacts/{contactID}/points/groups/{groupID}`

```go
func (s *ContactsService) GetPointGroup(ctx context.Context, contactID, groupID int) (PointGroupScore, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `contactID` | `int` | Sim | ID do contato. |
| `groupID` | `int` | Sim | ID do grupo de pontos. |

**Retorno:** `(PointGroupScore, *Response, error)`. PointGroupScore encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Score` | `FlexInt` | Valor numérico acumulado no grupo. |
| `Group` | `PointGroup` | Metadados do grupo de pontos correspondente. |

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
sc, _, err := client.Contacts.GetPointGroup(ctx, 101, 2)
if err != nil {
	return err
}
fmt.Println(sc.Score)
```

### Contacts.List

Lista uma página de contatos aplicando expressão de busca, ordenação e paginação por offset.

**Quando usar:** Localize leads por email, tag ou data de modificação sob controle manual.

**Rota da API:** `GET /api/contacts`

```go
func (s *ContactsService) List(ctx context.Context, opts ListOptions) (Page[Contact], *Response, error)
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

**Retorno:** `(Page[Contact], *Response, error)`. Page[Contact] com total e contatos da página.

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
page, _, err := client.Contacts.List(ctx, mautic.ListOptions{Search: "email:lucas@example.com", Limit: 10})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.ListFields

Lista os campos disponíveis para contatos pela rota de atalho /api/contacts/list/fields.

**Quando usar:** Descubra rapidamente os aliases de campos aceitos em ContactInput.

**Rota da API:** `GET /api/contacts/list/fields`

```go
func (s *ContactsService) ListFields(ctx context.Context) ([]Field, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Field, *Response, error)`. Slice de Field disponíveis para contatos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do campo. |
| `Label` | `string` | Rótulo exibido na interface. |
| `Alias` | `string` | Nome único da coluna na API e no banco. |
| `Type` | `string` | Tipo de dado (text, email, select, boolean, etc.). |
| `Group` | `string` | Grupo visual (core, social, personal ou professional). |
| `Object` | `string` | Entidade dona do campo ("lead" ou "company"). |
| `DefaultValue` | `string` | Valor padrão preenchido em novos cadastros. |
| `IsPublished` | `bool` | Indica se o campo está ativo. |
| `IsRequired` | `bool` | Torna o preenchimento obrigatório. |
| `IsPubliclyUpdatable` | `bool` | Permite atualizar o campo por pixels ou chamadas públicas de rastreamento. |
| `IsUniqueIdentifier` | `bool` | Inclui o campo na chave de deduplicação de contatos/empresas. |
| `Order` | `FlexInt` | Posição visual do campo no grupo. |
| `Properties` | `json.RawMessage` | Opções JSON específicas do tipo (como lista de opções de select). |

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
fields, _, err := client.Contacts.ListFields(ctx)
if err != nil {
	return err
}
fmt.Println(len(fields))
```

### Contacts.ListOwners

Lista os usuários do Mautic elegíveis para serem proprietários de contatos.

**Quando usar:** Preencha seletores de responsável antes de definir ContactInput.Owner.

**Rota da API:** `GET /api/contacts/list/owners`

```go
func (s *ContactsService) ListOwners(ctx context.Context) ([]User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]User, *Response, error)`. Slice de User elegíveis como proprietários.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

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
owners, _, err := client.Contacts.ListOwners(ctx)
if err != nil {
	return err
}
fmt.Println(len(owners))
```

### Contacts.ListPointGroups

Lista todas as pontuações por grupo registradas para um contato.

**Quando usar:** Leia o painel completo de multi-score de um lead.

**Rota da API:** `GET /api/contacts/{contactID}/points/groups`

```go
func (s *ContactsService) ListPointGroups(ctx context.Context, contactID int) (Page[PointGroupScore], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `contactID` | `int` | Sim | ID do contato. |

**Retorno:** `(Page[PointGroupScore], *Response, error)`. Page[PointGroupScore] com os scores por grupo.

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
page, _, err := client.Contacts.ListPointGroups(ctx, 101)
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.ListSegments

Lista os segmentos da instância pela rota legada /api/contacts/list/segments.

**Quando usar:** Use quando precisar de compatibilidade com a rota resumida de segmentos do módulo de contatos.

**Rota da API:** `GET /api/contacts/list/segments`

```go
func (s *ContactsService) ListSegments(ctx context.Context) ([]Segment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Segment, *Response, error)`. Slice de Segment disponíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do segmento. |
| `Name` | `string` | Nome interno da lista. |
| `PublicName` | `string` | Nome exibido ao contato na central de preferências. |
| `Alias` | `string` | Slug único da lista. |
| `Description` | `string` | Critério ou finalidade da segmentação. |
| `IsPublished` | `bool` | Indica se o segmento está ativo. |
| `IsGlobal` | `bool` | Indica se a lista é visível para todos os usuários. |
| `IsPreferenceCenter` | `bool` | Indica se o segmento aparece na central de preferências do contato. |
| `Filters` | `ListMap[FilterRule]` | Regras dinâmicas que mantêm a lista atualizada. |
| `Category` | `*CategorySummary` | Categoria do segmento, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do segmento. |
| `DateModified` | `Timestamp` | Última edição gravada no segmento. |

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
segs, _, err := client.Contacts.ListSegments(ctx)
if err != nil {
	return err
}
fmt.Println(len(segs))
```

### Contacts.Notes

Lista as notas internas anexadas a um contato.

**Quando usar:** Consulte o histórico de registros de atendimento e ligações de um lead.

**Rota da API:** `GET /api/contacts/{id}/notes`

```go
func (s *ContactsService) Notes(ctx context.Context, id int, opts ListOptions) (Page[Note], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[Note], *Response, error)`. Page[Note] com as anotações do contato.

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
page, _, err := client.Contacts.Notes(ctx, 101, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.RemoveDNC

Retira um contato da lista Do Not Contact de um canal específico, liberando novos disparos.

**Quando usar:** Execute somente quando o contato autorizar novamente o recebimento de mensagens naquele canal.

**Rota da API:** `POST /api/contacts/{id}/dnc/{channel}/remove`

```go
func (s *ContactsService) RemoveDNC(ctx context.Context, id int, channel string) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |
| `channel` | `string` | Sim | Canal a reabilitar (por exemplo, "email"). |

**Retorno:** `(Contact, *Response, error)`. Contact atualizado sem o bloqueio DNC no canal.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
c, _, err := client.Contacts.RemoveDNC(ctx, 101, "email")
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.RemoveUTM

Apaga permanentemente uma tag UTM específica do histórico do contato.

**Quando usar:** Remova registros UTM incorretos ou de teste anexados a um lead.

**Rota da API:** `POST /api/contacts/{id}/utm/{utmID}/remove`

```go
func (s *ContactsService) RemoveUTM(ctx context.Context, id, utmID int) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |
| `utmID` | `int` | Sim | ID do registro UTM a remover. |

**Retorno:** `(Contact, *Response, error)`. Contact atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
c, _, err := client.Contacts.RemoveUTM(ctx, 101, 7)
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.Replace

Substitui integralmente um contato via PUT (zera campos omitidos e cria novo lead se o ID não existir).

**Quando usar:** Adote apenas em sobrescritas completas; prefira Contacts.Update (PATCH) para alterações parciais.

**Rota da API:** `PUT /api/contacts/{id}/edit`

```go
func (s *ContactsService) Replace(ctx context.Context, id int, in ContactInput) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato a substituir. |
| `in.ID` | `*int` | Não | ID do contato alvo em lotes de atualização. |
| `in.FirstName` | `*string` | Não | Primeiro nome do lead. |
| `in.LastName` | `*string` | Não | Sobrenome do lead. |
| `in.Email` | `*string` | Não | Endereço de e-mail principal do contato. |
| `in.Phone` | `*string` | Não | Telefone fixo ou comercial. |
| `in.Mobile` | `*string` | Não | Telefone celular do contato. |
| `in.Company` | `*string` | Não | Nome da empresa informada no perfil. |
| `in.Position` | `*string` | Não | Cargo ou função profissional. |
| `in.City` | `*string` | Não | Cidade de residência ou atuação. |
| `in.State` | `*string` | Não | Estado ou província. |
| `in.Country` | `*string` | Não | País do contato. |
| `in.Zipcode` | `*string` | Não | CEP ou código postal. |
| `in.Points` | `*int` | Não | Pontuação inicial ou atualizada do lead. |
| `in.Owner` | `*int` | Não | ID do usuário proprietário. |
| `in.Stage` | `*int` | Não | ID do estágio no funil. |
| `in.Tags` | `[]string` | Não | Etiquetas a acrescentar ou remover (use prefixo "-" para remover). |
| `in.IPAddress` | `*string` | Não | Endereço IP associado manualmente ao cadastro. |
| `in.LastActive` | `*string` | Não | Timestamp textual de última atividade. |
| `in.OverwriteWithBlank` | `*bool` | Não | Quando true, permite que strings vazias apaguem valores existentes durante mesclagem. |

**Retorno:** `(Contact, *Response, error)`. Contact gravado após o PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
em := "lucas@example.com"
fn := "Lucas"
c, _, err := client.Contacts.Replace(ctx, 101, mautic.ContactInput{Email: &em, FirstName: &fn})
if err != nil {
	return err
}
fmt.Println(c.ID)
```

### Contacts.Segments

Lista os segmentos (listas) aos quais um contato pertence.

**Quando usar:** Confirme a segmentação ativa de um lead antes de disparar campanhas.

**Rota da API:** `GET /api/contacts/{id}/segments`

```go
func (s *ContactsService) Segments(ctx context.Context, id int) (Page[Segment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato. |

**Retorno:** `(Page[Segment], *Response, error)`. Page[Segment] com os segmentos do contato.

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
page, _, err := client.Contacts.Segments(ctx, 101)
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Contacts.Update

Atualiza parcialmente campos e tags de um contato via PATCH sem limpar campos omitidos.

**Quando usar:** Modifique dados cadastrais ou adicione/remova tags (prefixo "-") preservando o resto do perfil.

**Rota da API:** `PATCH /api/contacts/{id}/edit`

```go
func (s *ContactsService) Update(ctx context.Context, id int, in ContactInput) (Contact, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do contato a atualizar. |
| `in.ID` | `*int` | Não | ID do contato alvo em lotes de atualização. |
| `in.FirstName` | `*string` | Não | Primeiro nome do lead. |
| `in.LastName` | `*string` | Não | Sobrenome do lead. |
| `in.Email` | `*string` | Não | Endereço de e-mail principal do contato. |
| `in.Phone` | `*string` | Não | Telefone fixo ou comercial. |
| `in.Mobile` | `*string` | Não | Telefone celular do contato. |
| `in.Company` | `*string` | Não | Nome da empresa informada no perfil. |
| `in.Position` | `*string` | Não | Cargo ou função profissional. |
| `in.City` | `*string` | Não | Cidade de residência ou atuação. |
| `in.State` | `*string` | Não | Estado ou província. |
| `in.Country` | `*string` | Não | País do contato. |
| `in.Zipcode` | `*string` | Não | CEP ou código postal. |
| `in.Points` | `*int` | Não | Pontuação inicial ou atualizada do lead. |
| `in.Owner` | `*int` | Não | ID do usuário proprietário. |
| `in.Stage` | `*int` | Não | ID do estágio no funil. |
| `in.Tags` | `[]string` | Não | Etiquetas a acrescentar ou remover (use prefixo "-" para remover). |
| `in.IPAddress` | `*string` | Não | Endereço IP associado manualmente ao cadastro. |
| `in.LastActive` | `*string` | Não | Timestamp textual de última atividade. |
| `in.OverwriteWithBlank` | `*bool` | Não | Quando true, permite que strings vazias apaguem valores existentes durante mesclagem. |

**Retorno:** `(Contact, *Response, error)`. Contact atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do contato na base. |
| `IsPublished` | `bool` | Indica se o perfil do contato está ativo. |
| `DateAdded` | `Timestamp` | Instante em que o lead entrou na base. |
| `DateModified` | `Timestamp` | Instante da última alteração no perfil. |
| `CreatedBy` | `FlexInt` | ID do usuário que cadastrou o contato. |
| `CreatedByUser` | `string` | Nome do usuário que criou o registro. |
| `ModifiedBy` | `FlexInt` | ID do usuário responsável pela última edição. |
| `ModifiedByUser` | `string` | Nome do usuário da última modificação. |
| `Points` | `FlexInt` | Pontuação global acumulada pelo contato. |
| `Color` | `string` | Cor hexadecimal do selo visual atribuído por gatilhos. |
| `Fields` | `EntityFields` | Campos agrupados (Core/Social/Personal/Professional) e mapa plano All com campos customizados. |
| `LastActive` | `Timestamp` | Data e hora da última interação rastreada do lead. |
| `Owner` | `*UserSummary` | Resumo do usuário proprietário do contato, se houver. |
| `IPAddresses` | `ListMap[IPAddress]` | Endereços IP registrados para o visitante. |
| `Tags` | `ListMap[Tag]` | Etiquetas aplicadas ao perfil. |
| `UTMTags` | `ListMap[UTMTag]` | Registros de parâmetros UTM associados ao lead. |
| `DoNotContact` | `ListMap[DoNotContact]` | Bloqueios DNC ativos por canal. |
| `Stage` | `*StageSummary` | Estágio atual do ciclo de vida do contato, se atribuído. |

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
pos := "Gerente"
c, _, err := client.Contacts.Update(ctx, 101, mautic.ContactInput{Position: &pos, Tags: []string{"qualificado"}})
if err != nil {
	return err
}
fmt.Println(c.ID)
```

