# DynamicContents (Mautic SDK para Go)

Blocos de Dynamic Web Content (DWC) injetados em slots HTML de páginas conforme regras de filtro.

### DynamicContents.All

Itera por todos os blocos de conteúdo dinâmico (DWC) configurados no Mautic.

**Quando usar:** Mapeie todos os slots HTML personalizados existentes na instância.

**Rota da API:** Iterador Go que pagina DynamicContents.List automaticamente.

```go
func (s *DynamicContentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[DynamicContent, error]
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

**Retorno:** `iter.Seq2[DynamicContent, error]`. iter.Seq2[DynamicContent, error] com cada bloco DWC.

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
for dwc, err := range client.DynamicContents.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(dwc.ID, dwc.SlotName)
}
```

### DynamicContents.BatchCreate

Cria vários blocos de conteúdo dinâmico (DWC) em uma chamada.

**Quando usar:** Publique variantes de banners ou ofertas personalizadas em lote.

**Rota da API:** `POST /api/dynamiccontents/batch/new`

```go
func (s *DynamicContentsService) BatchCreate(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do bloco DWC em lotes. |
| `items.Name` | `*string` | Não | Nome identificador do bloco. |
| `items.Description` | `*string` | Não | Resumo de uso do slot. |
| `items.SlotName` | `*string` | Não | Chave do slot HTML no site. |
| `items.Content` | `*string` | Não | HTML exibido ao visitante elegível. |
| `items.IsCampaignBased` | `*bool` | Não | Marca se o disparo é controlado por campanha. |
| `items.IsPublished` | `*bool` | Não | Liga ou desliga a entrega do slot. |
| `items.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `items.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `items.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `items.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `items.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `items.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `items.Category` | `*int` | Não | ID da categoria associada. |

**Retorno:** `(BatchResult[DynamicContent], *Response, error)`. BatchResult[DynamicContent] com os itens salvos.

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
n := "Banner Clientes"
slot := "hero-top"
res, _, err := client.DynamicContents.BatchCreate(ctx, []mautic.DynamicContentInput{{Name: &n, SlotName: &slot}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### DynamicContents.BatchDelete

Exclui definitivamente os blocos de conteúdo dinâmico listados em ids.

**Quando usar:** Retire do ar variantes promocionais encerradas em lote.

**Rota da API:** `DELETE /api/dynamiccontents/batch/delete`

```go
func (s *DynamicContentsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[DynamicContent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos blocos DWC a remover. |

**Retorno:** `(BatchResult[DynamicContent], *Response, error)`. BatchResult[DynamicContent] confirmando as remoções.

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
res, _, err := client.DynamicContents.BatchDelete(ctx, []int{50, 51})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### DynamicContents.BatchReplace

Substitui completamente vários blocos DWC via PUT.

**Quando usar:** Reenvie a definição inteira de HTML e filtros de múltiplos slots.

**Rota da API:** `PUT /api/dynamiccontents/batch/edit`

```go
func (s *DynamicContentsService) BatchReplace(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do bloco DWC em lotes. |
| `items.Name` | `*string` | Não | Nome identificador do bloco. |
| `items.Description` | `*string` | Não | Resumo de uso do slot. |
| `items.SlotName` | `*string` | Não | Chave do slot HTML no site. |
| `items.Content` | `*string` | Não | HTML exibido ao visitante elegível. |
| `items.IsCampaignBased` | `*bool` | Não | Marca se o disparo é controlado por campanha. |
| `items.IsPublished` | `*bool` | Não | Liga ou desliga a entrega do slot. |
| `items.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `items.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `items.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `items.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `items.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `items.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `items.Category` | `*int` | Não | ID da categoria associada. |

**Retorno:** `(BatchResult[DynamicContent], *Response, error)`. BatchResult[DynamicContent] atualizado.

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
id := 50
html := "<p>Oferta renovada</p>"
res, _, err := client.DynamicContents.BatchReplace(ctx, []mautic.DynamicContentInput{{ID: &id, Content: &html}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### DynamicContents.BatchUpdate

Altera parcialmente múltiplos blocos DWC via PATCH.

**Quando usar:** Despublique ou atualize HTML de vários slots sem mexer nas regras de filtro.

**Rota da API:** `PATCH /api/dynamiccontents/batch/edit`

```go
func (s *DynamicContentsService) BatchUpdate(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do bloco DWC em lotes. |
| `items.Name` | `*string` | Não | Nome identificador do bloco. |
| `items.Description` | `*string` | Não | Resumo de uso do slot. |
| `items.SlotName` | `*string` | Não | Chave do slot HTML no site. |
| `items.Content` | `*string` | Não | HTML exibido ao visitante elegível. |
| `items.IsCampaignBased` | `*bool` | Não | Marca se o disparo é controlado por campanha. |
| `items.IsPublished` | `*bool` | Não | Liga ou desliga a entrega do slot. |
| `items.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `items.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `items.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `items.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `items.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `items.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `items.Category` | `*int` | Não | ID da categoria associada. |

**Retorno:** `(BatchResult[DynamicContent], *Response, error)`. BatchResult[DynamicContent] modificado.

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
id := 50
pub := false
res, _, err := client.DynamicContents.BatchUpdate(ctx, []mautic.DynamicContentInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### DynamicContents.Create

Cria um novo bloco de Dynamic Web Content vinculado a um slot HTML.

**Quando usar:** Configure conteúdo personalizado exibido no site conforme filtros do visitante.

**Rota da API:** `POST /api/dynamiccontents/new`

```go
func (s *DynamicContentsService) Create(ctx context.Context, in DynamicContentInput) (DynamicContent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do bloco DWC em lotes. |
| `in.Name` | `*string` | Não | Nome identificador do bloco. |
| `in.Description` | `*string` | Não | Resumo de uso do slot. |
| `in.SlotName` | `*string` | Não | Chave do slot HTML no site. |
| `in.Content` | `*string` | Não | HTML exibido ao visitante elegível. |
| `in.IsCampaignBased` | `*bool` | Não | Marca se o disparo é controlado por campanha. |
| `in.IsPublished` | `*bool` | Não | Liga ou desliga a entrega do slot. |
| `in.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `in.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `in.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `in.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `in.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `in.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `in.Category` | `*int` | Não | ID da categoria associada. |

**Retorno:** `(DynamicContent, *Response, error)`. DynamicContent criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do bloco DWC. |
| `Name` | `string` | Nome interno do bloco dinâmico. |
| `Description` | `string` | Explicação da regra de exibição. |
| `SlotName` | `string` | Identificador do slot HTML substituído na página. |
| `Content` | `string` | Trecho HTML renderizado quando o visitante atende aos filtros. |
| `IsCampaignBased` | `bool` | Indica se a entrega depende de uma campanha em vez de filtros diretos. |
| `IsPublished` | `bool` | Indica se o bloco dinâmico está ativo. |
| `Filters` | `ListMap[FilterRule]` | Regras de filtragem que decidem quando exibir este HTML. |
| `Category` | `*CategorySummary` | Categoria do bloco DWC, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro do bloco. |
| `DateModified` | `Timestamp` | Data da última edição do bloco. |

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
n := "CTA Assinantes"
slot := "cta-home"
html := "<a href='https://app.example.com'>Acessar painel</a>"
dwc, _, err := client.DynamicContents.Create(ctx, mautic.DynamicContentInput{Name: &n, SlotName: &slot, Content: &html})
if err != nil {
	return err
}
fmt.Println(dwc.ID)
```

### DynamicContents.Delete

Apaga permanentemente um bloco DWC pelo ID.

**Quando usar:** Exclua um slot dinâmico que não será mais exibido no site.

**Rota da API:** `DELETE /api/dynamiccontents/{id}/delete`

```go
func (s *DynamicContentsService) Delete(ctx context.Context, id int) (DynamicContent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do bloco DWC a apagar. |

**Retorno:** `(DynamicContent, *Response, error)`. DynamicContent removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do bloco DWC. |
| `Name` | `string` | Nome interno do bloco dinâmico. |
| `Description` | `string` | Explicação da regra de exibição. |
| `SlotName` | `string` | Identificador do slot HTML substituído na página. |
| `Content` | `string` | Trecho HTML renderizado quando o visitante atende aos filtros. |
| `IsCampaignBased` | `bool` | Indica se a entrega depende de uma campanha em vez de filtros diretos. |
| `IsPublished` | `bool` | Indica se o bloco dinâmico está ativo. |
| `Filters` | `ListMap[FilterRule]` | Regras de filtragem que decidem quando exibir este HTML. |
| `Category` | `*CategorySummary` | Categoria do bloco DWC, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro do bloco. |
| `DateModified` | `Timestamp` | Data da última edição do bloco. |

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
dwc, _, err := client.DynamicContents.Delete(ctx, 50)
if err != nil {
	return err
}
fmt.Println(dwc.SlotName)
```

### DynamicContents.Get

Consulta o HTML, o nome do slot e os filtros de um bloco de conteúdo dinâmico.

**Quando usar:** Revise o conteúdo servido por um slot específico.

**Rota da API:** `GET /api/dynamiccontents/{id}`

```go
func (s *DynamicContentsService) Get(ctx context.Context, id int) (DynamicContent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do bloco DWC. |

**Retorno:** `(DynamicContent, *Response, error)`. DynamicContent encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do bloco DWC. |
| `Name` | `string` | Nome interno do bloco dinâmico. |
| `Description` | `string` | Explicação da regra de exibição. |
| `SlotName` | `string` | Identificador do slot HTML substituído na página. |
| `Content` | `string` | Trecho HTML renderizado quando o visitante atende aos filtros. |
| `IsCampaignBased` | `bool` | Indica se a entrega depende de uma campanha em vez de filtros diretos. |
| `IsPublished` | `bool` | Indica se o bloco dinâmico está ativo. |
| `Filters` | `ListMap[FilterRule]` | Regras de filtragem que decidem quando exibir este HTML. |
| `Category` | `*CategorySummary` | Categoria do bloco DWC, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro do bloco. |
| `DateModified` | `Timestamp` | Data da última edição do bloco. |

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
dwc, _, err := client.DynamicContents.Get(ctx, 50)
if err != nil {
	return err
}
fmt.Println(dwc.SlotName, dwc.IsPublished)
```

### DynamicContents.List

Lista uma página de blocos de conteúdo dinâmico configurados no Mautic.

**Quando usar:** Pesquise slots DWC por nome ou status com controle de página.

**Rota da API:** `GET /api/dynamiccontents`

```go
func (s *DynamicContentsService) List(ctx context.Context, opts ListOptions) (Page[DynamicContent], *Response, error)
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

**Retorno:** `(Page[DynamicContent], *Response, error)`. Page[DynamicContent] da consulta.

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
page, _, err := client.DynamicContents.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### DynamicContents.Replace

Sobrescreve totalmente um bloco DWC via PUT (campos ausentes são limpos).

**Quando usar:** Use quando substituir tanto o HTML quanto os filtros do slot de uma vez.

**Rota da API:** `PUT /api/dynamiccontents/{id}/edit`

```go
func (s *DynamicContentsService) Replace(ctx context.Context, id int, in DynamicContentInput) (DynamicContent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do bloco DWC a substituir. |
| `in.ID` | `*int` | Não | ID do bloco DWC em lotes. |
| `in.Name` | `*string` | Não | Nome identificador do bloco. |
| `in.Description` | `*string` | Não | Resumo de uso do slot. |
| `in.SlotName` | `*string` | Não | Chave do slot HTML no site. |
| `in.Content` | `*string` | Não | HTML exibido ao visitante elegível. |
| `in.IsCampaignBased` | `*bool` | Não | Marca se o disparo é controlado por campanha. |
| `in.IsPublished` | `*bool` | Não | Liga ou desliga a entrega do slot. |
| `in.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `in.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `in.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `in.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `in.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `in.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `in.Category` | `*int` | Não | ID da categoria associada. |

**Retorno:** `(DynamicContent, *Response, error)`. DynamicContent gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do bloco DWC. |
| `Name` | `string` | Nome interno do bloco dinâmico. |
| `Description` | `string` | Explicação da regra de exibição. |
| `SlotName` | `string` | Identificador do slot HTML substituído na página. |
| `Content` | `string` | Trecho HTML renderizado quando o visitante atende aos filtros. |
| `IsCampaignBased` | `bool` | Indica se a entrega depende de uma campanha em vez de filtros diretos. |
| `IsPublished` | `bool` | Indica se o bloco dinâmico está ativo. |
| `Filters` | `ListMap[FilterRule]` | Regras de filtragem que decidem quando exibir este HTML. |
| `Category` | `*CategorySummary` | Categoria do bloco DWC, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro do bloco. |
| `DateModified` | `Timestamp` | Data da última edição do bloco. |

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
n := "CTA Novo"
slot := "cta-home"
dwc, _, err := client.DynamicContents.Replace(ctx, 50, mautic.DynamicContentInput{Name: &n, SlotName: &slot})
if err != nil {
	return err
}
fmt.Println(dwc.Name)
```

### DynamicContents.Update

Edita parcialmente um bloco de conteúdo dinâmico via PATCH.

**Quando usar:** Troque o HTML ou ative/desative o slot mantendo os filtros intactos.

**Rota da API:** `PATCH /api/dynamiccontents/{id}/edit`

```go
func (s *DynamicContentsService) Update(ctx context.Context, id int, in DynamicContentInput) (DynamicContent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do bloco DWC a editar. |
| `in.ID` | `*int` | Não | ID do bloco DWC em lotes. |
| `in.Name` | `*string` | Não | Nome identificador do bloco. |
| `in.Description` | `*string` | Não | Resumo de uso do slot. |
| `in.SlotName` | `*string` | Não | Chave do slot HTML no site. |
| `in.Content` | `*string` | Não | HTML exibido ao visitante elegível. |
| `in.IsCampaignBased` | `*bool` | Não | Marca se o disparo é controlado por campanha. |
| `in.IsPublished` | `*bool` | Não | Liga ou desliga a entrega do slot. |
| `in.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `in.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `in.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `in.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `in.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `in.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `in.Category` | `*int` | Não | ID da categoria associada. |

**Retorno:** `(DynamicContent, *Response, error)`. DynamicContent atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do bloco DWC. |
| `Name` | `string` | Nome interno do bloco dinâmico. |
| `Description` | `string` | Explicação da regra de exibição. |
| `SlotName` | `string` | Identificador do slot HTML substituído na página. |
| `Content` | `string` | Trecho HTML renderizado quando o visitante atende aos filtros. |
| `IsCampaignBased` | `bool` | Indica se a entrega depende de uma campanha em vez de filtros diretos. |
| `IsPublished` | `bool` | Indica se o bloco dinâmico está ativo. |
| `Filters` | `ListMap[FilterRule]` | Regras de filtragem que decidem quando exibir este HTML. |
| `Category` | `*CategorySummary` | Categoria do bloco DWC, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro do bloco. |
| `DateModified` | `Timestamp` | Data da última edição do bloco. |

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
html := "<p>Bem-vindo de volta</p>"
dwc, _, err := client.DynamicContents.Update(ctx, 50, mautic.DynamicContentInput{Content: &html})
if err != nil {
	return err
}
fmt.Println(dwc.ID)
```

