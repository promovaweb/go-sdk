# Categories (Mautic SDK para Go)

Categorias organizacionais compartilhadas entre e-mails, campanhas, formulários, páginas e segmentos.

### Categories.All

Percorre todas as categorias organizacionais cadastradas nos diversos módulos do Mautic.

**Quando usar:** Carregue a árvore completa de categorias para mapear IDs por bundle.

**Rota da API:** Iterador Go que pagina Categories.List automaticamente.

```go
func (s *CategoriesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Category, error]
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

**Retorno:** `iter.Seq2[Category, error]`. iter.Seq2[Category, error] emitindo cada categoria.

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
for cat, err := range client.Categories.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(cat.ID, cat.Bundle)
}
```

### Categories.BatchCreate

Cria várias categorias organizacionais em uma única chamada.

**Quando usar:** Padronize rapidamente categorias por área ou produto em uma instância nova.

**Rota da API:** `POST /api/categories/batch/new`

```go
func (s *CategoriesService) BatchCreate(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da categoria alvo em lotes. |
| `items.Title` | `*string` | Não | Título da categoria. |
| `items.Alias` | `*string` | Não | Slug opcional. |
| `items.Description` | `*string` | Não | Descrição do agrupamento. |
| `items.Color` | `*string` | Não | Cor hexadecimal sem "#". |
| `items.Bundle` | `*string` | Não | Módulo alvo (ex.: "global", "email"). |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a categoria. |

**Retorno:** `(BatchResult[Category], *Response, error)`. BatchResult[Category] com as categorias criadas.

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
t := "Comercial"
b := "global"
res, _, err := client.Categories.BatchCreate(ctx, []mautic.CategoryInput{{Title: &t, Bundle: &b}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Categories.BatchDelete

Apaga definitivamente as categorias indicadas em ids.

**Quando usar:** Remova categorias sem uso em lote.

**Rota da API:** `DELETE /api/categories/batch/delete`

```go
func (s *CategoriesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Category], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das categorias a apagar. |

**Retorno:** `(BatchResult[Category], *Response, error)`. BatchResult[Category] com as exclusões processadas.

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
res, _, err := client.Categories.BatchDelete(ctx, []int{3, 4})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Categories.BatchReplace

Substitui integralmente várias categorias via PUT.

**Quando usar:** Reescreva cor, título e bundle de várias categorias enviando todos os campos.

**Rota da API:** `PUT /api/categories/batch/edit`

```go
func (s *CategoriesService) BatchReplace(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da categoria alvo em lotes. |
| `items.Title` | `*string` | Não | Título da categoria. |
| `items.Alias` | `*string` | Não | Slug opcional. |
| `items.Description` | `*string` | Não | Descrição do agrupamento. |
| `items.Color` | `*string` | Não | Cor hexadecimal sem "#". |
| `items.Bundle` | `*string` | Não | Módulo alvo (ex.: "global", "email"). |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a categoria. |

**Retorno:** `(BatchResult[Category], *Response, error)`. BatchResult[Category] após o PUT.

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
id := 3
t := "Marketing"
res, _, err := client.Categories.BatchReplace(ctx, []mautic.CategoryInput{{ID: &id, Title: &t}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Categories.BatchUpdate

Aplica alterações parciais via PATCH em múltiplas categorias.

**Quando usar:** Atualize cores ou descrições de várias categorias sem sobrescrever o restante.

**Rota da API:** `PATCH /api/categories/batch/edit`

```go
func (s *CategoriesService) BatchUpdate(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da categoria alvo em lotes. |
| `items.Title` | `*string` | Não | Título da categoria. |
| `items.Alias` | `*string` | Não | Slug opcional. |
| `items.Description` | `*string` | Não | Descrição do agrupamento. |
| `items.Color` | `*string` | Não | Cor hexadecimal sem "#". |
| `items.Bundle` | `*string` | Não | Módulo alvo (ex.: "global", "email"). |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a categoria. |

**Retorno:** `(BatchResult[Category], *Response, error)`. BatchResult[Category] atualizado.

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
id := 3
c := "2563eb"
res, _, err := client.Categories.BatchUpdate(ctx, []mautic.CategoryInput{{ID: &id, Color: &c}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Categories.Create

Cadastra uma nova categoria para agrupar e-mails, campanhas, formulários ou segmentos.

**Quando usar:** Crie uma categoria antes de vincular entidades a ela.

**Rota da API:** `POST /api/categories/new`

```go
func (s *CategoriesService) Create(ctx context.Context, in CategoryInput) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da categoria alvo em lotes. |
| `in.Title` | `*string` | Não | Título da categoria. |
| `in.Alias` | `*string` | Não | Slug opcional. |
| `in.Description` | `*string` | Não | Descrição do agrupamento. |
| `in.Color` | `*string` | Não | Cor hexadecimal sem "#". |
| `in.Bundle` | `*string` | Não | Módulo alvo (ex.: "global", "email"). |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a categoria. |

**Retorno:** `(Category, *Response, error)`. Category criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da categoria. |
| `Title` | `string` | Título exibido da categoria. |
| `Alias` | `string` | Slug da categoria. |
| `Description` | `string` | Notas sobre o agrupamento. |
| `Color` | `string` | Cor hexadecimal exibida nas listagens. |
| `Bundle` | `string` | Módulo associado ("global", "email", "campaign", etc.). |
| `IsPublished` | `bool` | Indica se a categoria está disponível para seleção. |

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
t := "Newsletters"
b := "email"
cat, _, err := client.Categories.Create(ctx, mautic.CategoryInput{Title: &t, Bundle: &b})
if err != nil {
	return err
}
fmt.Println(cat.ID)
```

### Categories.Delete

Exclui permanentemente uma categoria pelo ID.

**Quando usar:** Remova uma categoria que não é mais utilizada.

**Rota da API:** `DELETE /api/categories/{id}/delete`

```go
func (s *CategoriesService) Delete(ctx context.Context, id int) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da categoria a excluir. |

**Retorno:** `(Category, *Response, error)`. Category removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da categoria. |
| `Title` | `string` | Título exibido da categoria. |
| `Alias` | `string` | Slug da categoria. |
| `Description` | `string` | Notas sobre o agrupamento. |
| `Color` | `string` | Cor hexadecimal exibida nas listagens. |
| `Bundle` | `string` | Módulo associado ("global", "email", "campaign", etc.). |
| `IsPublished` | `bool` | Indica se a categoria está disponível para seleção. |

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
cat, _, err := client.Categories.Delete(ctx, 3)
if err != nil {
	return err
}
fmt.Println(cat.Title)
```

### Categories.Get

Busca título, bundle, cor e estado de publicação de uma categoria.

**Quando usar:** Consulte detalhes de uma categoria referenciada em outra entidade.

**Rota da API:** `GET /api/categories/{id}`

```go
func (s *CategoriesService) Get(ctx context.Context, id int) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da categoria consultada. |

**Retorno:** `(Category, *Response, error)`. Category encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da categoria. |
| `Title` | `string` | Título exibido da categoria. |
| `Alias` | `string` | Slug da categoria. |
| `Description` | `string` | Notas sobre o agrupamento. |
| `Color` | `string` | Cor hexadecimal exibida nas listagens. |
| `Bundle` | `string` | Módulo associado ("global", "email", "campaign", etc.). |
| `IsPublished` | `bool` | Indica se a categoria está disponível para seleção. |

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
cat, _, err := client.Categories.Get(ctx, 3)
if err != nil {
	return err
}
fmt.Println(cat.Title, cat.Bundle)
```

### Categories.List

Lista uma página de categorias com suporte a filtro textual.

**Quando usar:** Mostre categorias filtradas por bundle ou título com paginação controlada.

**Rota da API:** `GET /api/categories`

```go
func (s *CategoriesService) List(ctx context.Context, opts ListOptions) (Page[Category], *Response, error)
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

**Retorno:** `(Page[Category], *Response, error)`. Page[Category] da consulta.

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
page, _, err := client.Categories.List(ctx, mautic.ListOptions{Search: "bundle:email", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Categories.Replace

Substitui totalmente uma categoria via PUT (campos omitidos são limpos).

**Quando usar:** Use quando quiser regravar todos os campos da categoria de uma vez.

**Rota da API:** `PUT /api/categories/{id}/edit`

```go
func (s *CategoriesService) Replace(ctx context.Context, id int, in CategoryInput) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da categoria a substituir. |
| `in.ID` | `*int` | Não | ID da categoria alvo em lotes. |
| `in.Title` | `*string` | Não | Título da categoria. |
| `in.Alias` | `*string` | Não | Slug opcional. |
| `in.Description` | `*string` | Não | Descrição do agrupamento. |
| `in.Color` | `*string` | Não | Cor hexadecimal sem "#". |
| `in.Bundle` | `*string` | Não | Módulo alvo (ex.: "global", "email"). |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a categoria. |

**Retorno:** `(Category, *Response, error)`. Category gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da categoria. |
| `Title` | `string` | Título exibido da categoria. |
| `Alias` | `string` | Slug da categoria. |
| `Description` | `string` | Notas sobre o agrupamento. |
| `Color` | `string` | Cor hexadecimal exibida nas listagens. |
| `Bundle` | `string` | Módulo associado ("global", "email", "campaign", etc.). |
| `IsPublished` | `bool` | Indica se a categoria está disponível para seleção. |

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
t := "Institucional"
b := "global"
cat, _, err := client.Categories.Replace(ctx, 3, mautic.CategoryInput{Title: &t, Bundle: &b})
if err != nil {
	return err
}
fmt.Println(cat.Title)
```

### Categories.Update

Altera parcialmente campos de uma categoria via PATCH.

**Quando usar:** Renomeie ou mude a cor de uma categoria preservando o bundle e demais dados.

**Rota da API:** `PATCH /api/categories/{id}/edit`

```go
func (s *CategoriesService) Update(ctx context.Context, id int, in CategoryInput) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da categoria a atualizar. |
| `in.ID` | `*int` | Não | ID da categoria alvo em lotes. |
| `in.Title` | `*string` | Não | Título da categoria. |
| `in.Alias` | `*string` | Não | Slug opcional. |
| `in.Description` | `*string` | Não | Descrição do agrupamento. |
| `in.Color` | `*string` | Não | Cor hexadecimal sem "#". |
| `in.Bundle` | `*string` | Não | Módulo alvo (ex.: "global", "email"). |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a categoria. |

**Retorno:** `(Category, *Response, error)`. Category atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da categoria. |
| `Title` | `string` | Título exibido da categoria. |
| `Alias` | `string` | Slug da categoria. |
| `Description` | `string` | Notas sobre o agrupamento. |
| `Color` | `string` | Cor hexadecimal exibida nas listagens. |
| `Bundle` | `string` | Módulo associado ("global", "email", "campaign", etc.). |
| `IsPublished` | `bool` | Indica se a categoria está disponível para seleção. |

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
t := "Campanhas Ativas"
cat, _, err := client.Categories.Update(ctx, 3, mautic.CategoryInput{Title: &t})
if err != nil {
	return err
}
fmt.Println(cat.Title)
```

