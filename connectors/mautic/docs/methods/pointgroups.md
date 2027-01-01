# PointGroups (Mautic SDK para Go)

Grupos independentes de pontuação (multi-score) para qualificar contatos por diferentes critérios.

### PointGroups.All

Percorre todos os grupos independentes de pontuação (multi-score) configurados na instância.

**Quando usar:** Carregue todos os grupos de score antes de atribuir pontos segmentados a contatos.

**Rota da API:** Iterador Go que pagina PointGroups.List automaticamente.

```go
func (s *PointGroupsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointGroup, error]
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

**Retorno:** `iter.Seq2[PointGroup, error]`. iter.Seq2[PointGroup, error] entregando cada grupo de pontos.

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
for pg, err := range client.PointGroups.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(pg.ID, pg.Name)
}
```

### PointGroups.BatchCreate

Cadastra vários grupos de pontuação em uma única requisição.

**Quando usar:** Configure de uma vez múltiplas dimensões de qualificação (fit, engajamento, produto).

**Rota da API:** `POST /api/points/groups/batch/new`

```go
func (s *PointGroupsService) BatchCreate(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do grupo alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do grupo de pontuação. |
| `items.Description` | `*string` | Não | Descrição do escopo do score. |
| `items.IsPublished` | `*bool` | Não | Publica ou desativa o grupo. |

**Retorno:** `(BatchResult[PointGroup], *Response, error)`. BatchResult[PointGroup] com os grupos criados.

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
n := "Engajamento Produto"
res, _, err := client.PointGroups.BatchCreate(ctx, []mautic.PointGroupInput{{Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointGroups.BatchDelete

Remove permanentemente os grupos de pontuação indicados em ids.

**Quando usar:** Apague em lote dimensões de score descontinuadas.

**Rota da API:** `DELETE /api/points/groups/batch/delete`

```go
func (s *PointGroupsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointGroup], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos grupos de pontos a apagar. |

**Retorno:** `(BatchResult[PointGroup], *Response, error)`. BatchResult[PointGroup] confirmando as remoções.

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
res, _, err := client.PointGroups.BatchDelete(ctx, []int{2, 3})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointGroups.BatchReplace

Substitui inteiramente vários grupos de pontuação via PUT.

**Quando usar:** Reenvie nome, descrição e status completos de vários grupos.

**Rota da API:** `PUT /api/points/groups/batch/edit`

```go
func (s *PointGroupsService) BatchReplace(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do grupo alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do grupo de pontuação. |
| `items.Description` | `*string` | Não | Descrição do escopo do score. |
| `items.IsPublished` | `*bool` | Não | Publica ou desativa o grupo. |

**Retorno:** `(BatchResult[PointGroup], *Response, error)`. BatchResult[PointGroup] atualizado.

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
id := 2
n := "Fit Comercial"
res, _, err := client.PointGroups.BatchReplace(ctx, []mautic.PointGroupInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointGroups.BatchUpdate

Edita parcialmente múltiplos grupos de pontuação via PATCH.

**Quando usar:** Ative ou renomeie vários grupos de score preservando descrições.

**Rota da API:** `PATCH /api/points/groups/batch/edit`

```go
func (s *PointGroupsService) BatchUpdate(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do grupo alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do grupo de pontuação. |
| `items.Description` | `*string` | Não | Descrição do escopo do score. |
| `items.IsPublished` | `*bool` | Não | Publica ou desativa o grupo. |

**Retorno:** `(BatchResult[PointGroup], *Response, error)`. BatchResult[PointGroup] modificado.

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
id := 2
pub := true
res, _, err := client.PointGroups.BatchUpdate(ctx, []mautic.PointGroupInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### PointGroups.Create

Cria um novo grupo de pontuação independente para qualificação de leads.

**Quando usar:** Separe pontuações de marketing, vendas ou uso de produto.

**Rota da API:** `POST /api/points/groups/new`

```go
func (s *PointGroupsService) Create(ctx context.Context, in PointGroupInput) (PointGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do grupo alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do grupo de pontuação. |
| `in.Description` | `*string` | Não | Descrição do escopo do score. |
| `in.IsPublished` | `*bool` | Não | Publica ou desativa o grupo. |

**Retorno:** `(PointGroup, *Response, error)`. PointGroup criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do grupo de pontos. |
| `Name` | `string` | Nome da dimensão de pontuação. |
| `Description` | `string` | Critério medido por este grupo. |
| `IsPublished` | `bool` | Indica se o grupo está ativo. |
| `DateAdded` | `Timestamp` | Data de cadastro do grupo. |
| `DateModified` | `Timestamp` | Data da última alteração do grupo. |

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
n := "Score Técnico"
pg, _, err := client.PointGroups.Create(ctx, mautic.PointGroupInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(pg.ID)
```

### PointGroups.Delete

Exclui definitivamente um grupo de pontuação pelo ID.

**Quando usar:** Remova um grupo de score que não será mais mantido.

**Rota da API:** `DELETE /api/points/groups/{id}/delete`

```go
func (s *PointGroupsService) Delete(ctx context.Context, id int) (PointGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do grupo de pontos. |

**Retorno:** `(PointGroup, *Response, error)`. PointGroup removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do grupo de pontos. |
| `Name` | `string` | Nome da dimensão de pontuação. |
| `Description` | `string` | Critério medido por este grupo. |
| `IsPublished` | `bool` | Indica se o grupo está ativo. |
| `DateAdded` | `Timestamp` | Data de cadastro do grupo. |
| `DateModified` | `Timestamp` | Data da última alteração do grupo. |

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
pg, _, err := client.PointGroups.Delete(ctx, 2)
if err != nil {
	return err
}
fmt.Println(pg.Name)
```

### PointGroups.Get

Consulta nome, descrição e estado de publicação de um grupo de pontos.

**Quando usar:** Verifique os detalhes de um grupo antes de ajustar scores de contatos.

**Rota da API:** `GET /api/points/groups/{id}`

```go
func (s *PointGroupsService) Get(ctx context.Context, id int) (PointGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do grupo de pontos. |

**Retorno:** `(PointGroup, *Response, error)`. PointGroup encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do grupo de pontos. |
| `Name` | `string` | Nome da dimensão de pontuação. |
| `Description` | `string` | Critério medido por este grupo. |
| `IsPublished` | `bool` | Indica se o grupo está ativo. |
| `DateAdded` | `Timestamp` | Data de cadastro do grupo. |
| `DateModified` | `Timestamp` | Data da última alteração do grupo. |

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
pg, _, err := client.PointGroups.Get(ctx, 2)
if err != nil {
	return err
}
fmt.Println(pg.Name, pg.IsPublished)
```

### PointGroups.List

Lista uma página de grupos de pontuação configurados.

**Quando usar:** Consulte grupos de score com controle manual de paginação.

**Rota da API:** `GET /api/points/groups`

```go
func (s *PointGroupsService) List(ctx context.Context, opts ListOptions) (Page[PointGroup], *Response, error)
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

**Retorno:** `(Page[PointGroup], *Response, error)`. Page[PointGroup] da consulta.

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
page, _, err := client.PointGroups.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### PointGroups.Replace

Sobrescreve integralmente um grupo de pontos via PUT (campos omitidos são limpos e IDs inexistentes criam registro novo).

**Quando usar:** Adote apenas em substituições totais; prefira PointGroups.Update para ajustes pontuais.

**Rota da API:** `PUT /api/points/groups/{id}/edit`

```go
func (s *PointGroupsService) Replace(ctx context.Context, id int, in PointGroupInput) (PointGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do grupo de pontos. |
| `in.ID` | `*int` | Não | ID do grupo alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do grupo de pontuação. |
| `in.Description` | `*string` | Não | Descrição do escopo do score. |
| `in.IsPublished` | `*bool` | Não | Publica ou desativa o grupo. |

**Retorno:** `(PointGroup, *Response, error)`. PointGroup gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do grupo de pontos. |
| `Name` | `string` | Nome da dimensão de pontuação. |
| `Description` | `string` | Critério medido por este grupo. |
| `IsPublished` | `bool` | Indica se o grupo está ativo. |
| `DateAdded` | `Timestamp` | Data de cadastro do grupo. |
| `DateModified` | `Timestamp` | Data da última alteração do grupo. |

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
n := "Score Comercial"
pg, _, err := client.PointGroups.Replace(ctx, 2, mautic.PointGroupInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(pg.Name)
```

### PointGroups.Update

Atualiza parcialmente um grupo de pontuação via PATCH.

**Quando usar:** Renomeie ou mude o status de publicação sem apagar a descrição.

**Rota da API:** `PATCH /api/points/groups/{id}/edit`

```go
func (s *PointGroupsService) Update(ctx context.Context, id int, in PointGroupInput) (PointGroup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do grupo de pontos. |
| `in.ID` | `*int` | Não | ID do grupo alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do grupo de pontuação. |
| `in.Description` | `*string` | Não | Descrição do escopo do score. |
| `in.IsPublished` | `*bool` | Não | Publica ou desativa o grupo. |

**Retorno:** `(PointGroup, *Response, error)`. PointGroup atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do grupo de pontos. |
| `Name` | `string` | Nome da dimensão de pontuação. |
| `Description` | `string` | Critério medido por este grupo. |
| `IsPublished` | `bool` | Indica se o grupo está ativo. |
| `DateAdded` | `Timestamp` | Data de cadastro do grupo. |
| `DateModified` | `Timestamp` | Data da última alteração do grupo. |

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
desc := "Pontos de uso semanal"
pg, _, err := client.PointGroups.Update(ctx, 2, mautic.PointGroupInput{Description: &desc})
if err != nil {
	return err
}
fmt.Println(pg.ID)
```

