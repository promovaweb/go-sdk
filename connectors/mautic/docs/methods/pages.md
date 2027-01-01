# Pages (Mautic SDK para Go)

Landing pages hospedadas no Mautic com contagem de visitas totais e únicas.

### Pages.All

Percorre todas as landing pages criadas no Mautic.

**Quando usar:** Audite slugs, templates e visitas de todas as páginas de captura.

**Rota da API:** Iterador Go que pagina Pages.List automaticamente.

```go
func (s *PagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[LandingPage, error]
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

**Retorno:** `iter.Seq2[LandingPage, error]`. iter.Seq2[LandingPage, error] entregando cada página.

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
for lp, err := range client.Pages.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(lp.ID, lp.Alias, lp.Hits)
}
```

### Pages.BatchCreate

Cria várias landing pages em uma única chamada.

**Quando usar:** Publique páginas de campanha para múltiplas ofertas ou regiões em lote.

**Rota da API:** `POST /api/pages/batch/new`

```go
func (s *PagesService) BatchCreate(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da página alvo em lotes. |
| `items.Title` | `*string` | Não | Título da landing page. |
| `items.Alias` | `*string` | Não | Slug público da URL. |
| `items.CustomHTML` | `*string` | Não | HTML do corpo da página. |
| `items.Template` | `*string` | Não | Tema visual selecionado. |
| `items.Language` | `*string` | Não | Idioma da página. |
| `items.IsPublished` | `*bool` | Não | Coloca a página no ar ou em rascunho. |
| `items.Category` | `*int` | Não | ID da categoria da página. |

**Retorno:** `(BatchResult[LandingPage], *Response, error)`. BatchResult[LandingPage] com as páginas criadas.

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
t := "Webinar Abril"
a := "webinar-abril"
res, _, err := client.Pages.BatchCreate(ctx, []mautic.LandingPageInput{{Title: &t, Alias: &a}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Pages.BatchDelete

Apaga definitivamente as landing pages listadas em ids.

**Quando usar:** Retire do ar páginas temporárias encerradas em lote.

**Rota da API:** `DELETE /api/pages/batch/delete`

```go
func (s *PagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[LandingPage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das landing pages a excluir. |

**Retorno:** `(BatchResult[LandingPage], *Response, error)`. BatchResult[LandingPage] confirmando as exclusões.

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
res, _, err := client.Pages.BatchDelete(ctx, []int{21, 22})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Pages.BatchReplace

Substitui integralmente várias landing pages via PUT.

**Quando usar:** Reenvie HTML completo, título e tema de múltiplas páginas.

**Rota da API:** `PUT /api/pages/batch/edit`

```go
func (s *PagesService) BatchReplace(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da página alvo em lotes. |
| `items.Title` | `*string` | Não | Título da landing page. |
| `items.Alias` | `*string` | Não | Slug público da URL. |
| `items.CustomHTML` | `*string` | Não | HTML do corpo da página. |
| `items.Template` | `*string` | Não | Tema visual selecionado. |
| `items.Language` | `*string` | Não | Idioma da página. |
| `items.IsPublished` | `*bool` | Não | Coloca a página no ar ou em rascunho. |
| `items.Category` | `*int` | Não | ID da categoria da página. |

**Retorno:** `(BatchResult[LandingPage], *Response, error)`. BatchResult[LandingPage] após PUT.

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
id := 21
t := "Webinar Atualizado"
res, _, err := client.Pages.BatchReplace(ctx, []mautic.LandingPageInput{{ID: &id, Title: &t}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Pages.BatchUpdate

Atualiza parcialmente múltiplas landing pages via PATCH.

**Quando usar:** Despublique várias páginas promocionais ao fim de uma campanha.

**Rota da API:** `PATCH /api/pages/batch/edit`

```go
func (s *PagesService) BatchUpdate(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da página alvo em lotes. |
| `items.Title` | `*string` | Não | Título da landing page. |
| `items.Alias` | `*string` | Não | Slug público da URL. |
| `items.CustomHTML` | `*string` | Não | HTML do corpo da página. |
| `items.Template` | `*string` | Não | Tema visual selecionado. |
| `items.Language` | `*string` | Não | Idioma da página. |
| `items.IsPublished` | `*bool` | Não | Coloca a página no ar ou em rascunho. |
| `items.Category` | `*int` | Não | ID da categoria da página. |

**Retorno:** `(BatchResult[LandingPage], *Response, error)`. BatchResult[LandingPage] modificado.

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
id := 21
pub := false
res, _, err := client.Pages.BatchUpdate(ctx, []mautic.LandingPageInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Pages.Create

Cria uma nova landing page hospedada no Mautic com HTML, slug e tema.

**Quando usar:** Publique uma página de captura ou agradecimento via API.

**Rota da API:** `POST /api/pages/new`

```go
func (s *PagesService) Create(ctx context.Context, in LandingPageInput) (LandingPage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da página alvo em lotes. |
| `in.Title` | `*string` | Não | Título da landing page. |
| `in.Alias` | `*string` | Não | Slug público da URL. |
| `in.CustomHTML` | `*string` | Não | HTML do corpo da página. |
| `in.Template` | `*string` | Não | Tema visual selecionado. |
| `in.Language` | `*string` | Não | Idioma da página. |
| `in.IsPublished` | `*bool` | Não | Coloca a página no ar ou em rascunho. |
| `in.Category` | `*int` | Não | ID da categoria da página. |

**Retorno:** `(LandingPage, *Response, error)`. LandingPage criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da landing page. |
| `Title` | `string` | Título exibido na aba e na listagem. |
| `Alias` | `string` | Slug da URL pública da página. |
| `CustomHTML` | `string` | Código HTML completo da página. |
| `Template` | `string` | Nome do tema aplicado à página. |
| `Language` | `string` | Código de idioma da página. |
| `IsPublished` | `bool` | Indica se a página está acessível ao público. |
| `Hits` | `FlexInt` | Total de visualizações registradas. |
| `UniqueHits` | `FlexInt` | Total de visitantes únicos contabilizados. |
| `Category` | `*CategorySummary` | Categoria da landing page, se houver. |
| `DateAdded` | `Timestamp` | Momento em que a página foi criada. |
| `DateModified` | `Timestamp` | Momento da última alteração na página. |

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
t := "Página de Obrigado"
a := "obrigado"
html := "<h1>Inscrição confirmada</h1>"
lp, _, err := client.Pages.Create(ctx, mautic.LandingPageInput{Title: &t, Alias: &a, CustomHTML: &html})
if err != nil {
	return err
}
fmt.Println(lp.ID)
```

### Pages.Delete

Remove permanentemente uma landing page pelo ID.

**Quando usar:** Apague uma página que não deve mais ficar disponível.

**Rota da API:** `DELETE /api/pages/{id}/delete`

```go
func (s *PagesService) Delete(ctx context.Context, id int) (LandingPage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da landing page. |

**Retorno:** `(LandingPage, *Response, error)`. LandingPage removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da landing page. |
| `Title` | `string` | Título exibido na aba e na listagem. |
| `Alias` | `string` | Slug da URL pública da página. |
| `CustomHTML` | `string` | Código HTML completo da página. |
| `Template` | `string` | Nome do tema aplicado à página. |
| `Language` | `string` | Código de idioma da página. |
| `IsPublished` | `bool` | Indica se a página está acessível ao público. |
| `Hits` | `FlexInt` | Total de visualizações registradas. |
| `UniqueHits` | `FlexInt` | Total de visitantes únicos contabilizados. |
| `Category` | `*CategorySummary` | Categoria da landing page, se houver. |
| `DateAdded` | `Timestamp` | Momento em que a página foi criada. |
| `DateModified` | `Timestamp` | Momento da última alteração na página. |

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
lp, _, err := client.Pages.Delete(ctx, 21)
if err != nil {
	return err
}
fmt.Println(lp.Title)
```

### Pages.Get

Consulta HTML, slug, idioma e contadores Hits e UniqueHits de uma landing page.

**Quando usar:** Meça acessos ou revise o conteúdo publicado de uma página específica.

**Rota da API:** `GET /api/pages/{id}`

```go
func (s *PagesService) Get(ctx context.Context, id int) (LandingPage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da landing page. |

**Retorno:** `(LandingPage, *Response, error)`. LandingPage encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da landing page. |
| `Title` | `string` | Título exibido na aba e na listagem. |
| `Alias` | `string` | Slug da URL pública da página. |
| `CustomHTML` | `string` | Código HTML completo da página. |
| `Template` | `string` | Nome do tema aplicado à página. |
| `Language` | `string` | Código de idioma da página. |
| `IsPublished` | `bool` | Indica se a página está acessível ao público. |
| `Hits` | `FlexInt` | Total de visualizações registradas. |
| `UniqueHits` | `FlexInt` | Total de visitantes únicos contabilizados. |
| `Category` | `*CategorySummary` | Categoria da landing page, se houver. |
| `DateAdded` | `Timestamp` | Momento em que a página foi criada. |
| `DateModified` | `Timestamp` | Momento da última alteração na página. |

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
lp, _, err := client.Pages.Get(ctx, 21)
if err != nil {
	return err
}
fmt.Println(lp.Title, lp.Hits, lp.UniqueHits)
```

### Pages.List

Lista uma página de landing pages com suporte a busca e ordenação.

**Quando usar:** Consulte páginas de captura com controle de offset e limite.

**Rota da API:** `GET /api/pages`

```go
func (s *PagesService) List(ctx context.Context, opts ListOptions) (Page[LandingPage], *Response, error)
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

**Retorno:** `(Page[LandingPage], *Response, error)`. Page[LandingPage] da consulta.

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
page, _, err := client.Pages.List(ctx, mautic.ListOptions{Search: "webinar", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Pages.Replace

Sobrescreve integralmente uma landing page via PUT.

**Quando usar:** Substitua todo o HTML e metadados de uma página de uma só vez.

**Rota da API:** `PUT /api/pages/{id}/edit`

```go
func (s *PagesService) Replace(ctx context.Context, id int, in LandingPageInput) (LandingPage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da landing page. |
| `in.ID` | `*int` | Não | ID da página alvo em lotes. |
| `in.Title` | `*string` | Não | Título da landing page. |
| `in.Alias` | `*string` | Não | Slug público da URL. |
| `in.CustomHTML` | `*string` | Não | HTML do corpo da página. |
| `in.Template` | `*string` | Não | Tema visual selecionado. |
| `in.Language` | `*string` | Não | Idioma da página. |
| `in.IsPublished` | `*bool` | Não | Coloca a página no ar ou em rascunho. |
| `in.Category` | `*int` | Não | ID da categoria da página. |

**Retorno:** `(LandingPage, *Response, error)`. LandingPage gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da landing page. |
| `Title` | `string` | Título exibido na aba e na listagem. |
| `Alias` | `string` | Slug da URL pública da página. |
| `CustomHTML` | `string` | Código HTML completo da página. |
| `Template` | `string` | Nome do tema aplicado à página. |
| `Language` | `string` | Código de idioma da página. |
| `IsPublished` | `bool` | Indica se a página está acessível ao público. |
| `Hits` | `FlexInt` | Total de visualizações registradas. |
| `UniqueHits` | `FlexInt` | Total de visitantes únicos contabilizados. |
| `Category` | `*CategorySummary` | Categoria da landing page, se houver. |
| `DateAdded` | `Timestamp` | Momento em que a página foi criada. |
| `DateModified` | `Timestamp` | Momento da última alteração na página. |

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
t := "Oferta Encerrada"
html := "<p>Vagas esgotadas.</p>"
lp, _, err := client.Pages.Replace(ctx, 21, mautic.LandingPageInput{Title: &t, CustomHTML: &html})
if err != nil {
	return err
}
fmt.Println(lp.Title)
```

### Pages.Update

Altera parcialmente título, HTML ou publicação de uma landing page via PATCH.

**Quando usar:** Ajuste o texto ou tire a página do ar preservando o tema e a categoria.

**Rota da API:** `PATCH /api/pages/{id}/edit`

```go
func (s *PagesService) Update(ctx context.Context, id int, in LandingPageInput) (LandingPage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da landing page. |
| `in.ID` | `*int` | Não | ID da página alvo em lotes. |
| `in.Title` | `*string` | Não | Título da landing page. |
| `in.Alias` | `*string` | Não | Slug público da URL. |
| `in.CustomHTML` | `*string` | Não | HTML do corpo da página. |
| `in.Template` | `*string` | Não | Tema visual selecionado. |
| `in.Language` | `*string` | Não | Idioma da página. |
| `in.IsPublished` | `*bool` | Não | Coloca a página no ar ou em rascunho. |
| `in.Category` | `*int` | Não | ID da categoria da página. |

**Retorno:** `(LandingPage, *Response, error)`. LandingPage atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da landing page. |
| `Title` | `string` | Título exibido na aba e na listagem. |
| `Alias` | `string` | Slug da URL pública da página. |
| `CustomHTML` | `string` | Código HTML completo da página. |
| `Template` | `string` | Nome do tema aplicado à página. |
| `Language` | `string` | Código de idioma da página. |
| `IsPublished` | `bool` | Indica se a página está acessível ao público. |
| `Hits` | `FlexInt` | Total de visualizações registradas. |
| `UniqueHits` | `FlexInt` | Total de visitantes únicos contabilizados. |
| `Category` | `*CategorySummary` | Categoria da landing page, se houver. |
| `DateAdded` | `Timestamp` | Momento em que a página foi criada. |
| `DateModified` | `Timestamp` | Momento da última alteração na página. |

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
lp, _, err := client.Pages.Update(ctx, 21, mautic.LandingPageInput{IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(lp.IsPublished)
```

