# Focus (Mautic SDK para Go)

Widgets Focus (barras, modais, notificações e telas cheias) e geração do script JavaScript de incorporação.

### Focus.All

Itera sobre todos os itens Focus (barras, modais e notificações) da instância.

**Quando usar:** Liste todos os widgets de conversão ativos no site sem controlar páginas.

**Rota da API:** Iterador Go que pagina Focus.List automaticamente.

```go
func (s *FocusService) All(ctx context.Context, opts ListOptions) iter.Seq2[FocusItem, error]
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

**Retorno:** `iter.Seq2[FocusItem, error]`. iter.Seq2[FocusItem, error] emitindo cada widget Focus.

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
for item, err := range client.Focus.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(item.ID, item.Style)
}
```

### Focus.BatchCreate

Cria vários widgets Focus em uma única chamada.

**Quando usar:** Cadastre conjuntos de barras ou modais promocionais simultaneamente.

**Rota da API:** `POST /api/focus/batch/new`

```go
func (s *FocusService) BatchCreate(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do widget alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do widget. |
| `items.Description` | `*string` | Não | Descrição da peça Focus. |
| `items.Type` | `*string` | Não | Tipo de ação ("form", "notice" ou "link"). |
| `items.Style` | `*string` | Não | Estilo visual ("bar", "modal", "notification" ou "page"). |
| `items.Website` | `*string` | Não | Endereço do site de destino. |
| `items.IsPublished` | `*bool` | Não | Publica ou pausa o widget. |
| `items.Properties` | `json.RawMessage` | Não | Parâmetros JSON de aparência e comportamento. |
| `items.Category` | `*int` | Não | ID da categoria do widget. |

**Retorno:** `(BatchResult[FocusItem], *Response, error)`. BatchResult[FocusItem] com os widgets salvos.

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
n := "Barra Topo"
st := "bar"
res, _, err := client.Focus.BatchCreate(ctx, []mautic.FocusItemInput{{Name: &n, Style: &st}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Focus.BatchDelete

Exclui definitivamente os widgets Focus listados em ids.

**Quando usar:** Remova em lote modais e barras de campanhas encerradas.

**Rota da API:** `DELETE /api/focus/batch/delete`

```go
func (s *FocusService) BatchDelete(ctx context.Context, ids []int) (BatchResult[FocusItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos widgets Focus a apagar. |

**Retorno:** `(BatchResult[FocusItem], *Response, error)`. BatchResult[FocusItem] confirmando as remoções.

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
res, _, err := client.Focus.BatchDelete(ctx, []int{70, 71})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Focus.BatchReplace

Substitui integralmente múltiplos widgets Focus via PUT.

**Quando usar:** Reenvie estilo, tipo e propriedades completas de vários widgets.

**Rota da API:** `PUT /api/focus/batch/edit`

```go
func (s *FocusService) BatchReplace(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do widget alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do widget. |
| `items.Description` | `*string` | Não | Descrição da peça Focus. |
| `items.Type` | `*string` | Não | Tipo de ação ("form", "notice" ou "link"). |
| `items.Style` | `*string` | Não | Estilo visual ("bar", "modal", "notification" ou "page"). |
| `items.Website` | `*string` | Não | Endereço do site de destino. |
| `items.IsPublished` | `*bool` | Não | Publica ou pausa o widget. |
| `items.Properties` | `json.RawMessage` | Não | Parâmetros JSON de aparência e comportamento. |
| `items.Category` | `*int` | Não | ID da categoria do widget. |

**Retorno:** `(BatchResult[FocusItem], *Response, error)`. BatchResult[FocusItem] atualizado.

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
id := 70
n := "Modal Renovado"
res, _, err := client.Focus.BatchReplace(ctx, []mautic.FocusItemInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Focus.BatchUpdate

Atualiza parcialmente vários widgets Focus via PATCH.

**Quando usar:** Ative ou pause múltiplos modais e barras de uma só vez.

**Rota da API:** `PATCH /api/focus/batch/edit`

```go
func (s *FocusService) BatchUpdate(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do widget alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do widget. |
| `items.Description` | `*string` | Não | Descrição da peça Focus. |
| `items.Type` | `*string` | Não | Tipo de ação ("form", "notice" ou "link"). |
| `items.Style` | `*string` | Não | Estilo visual ("bar", "modal", "notification" ou "page"). |
| `items.Website` | `*string` | Não | Endereço do site de destino. |
| `items.IsPublished` | `*bool` | Não | Publica ou pausa o widget. |
| `items.Properties` | `json.RawMessage` | Não | Parâmetros JSON de aparência e comportamento. |
| `items.Category` | `*int` | Não | ID da categoria do widget. |

**Retorno:** `(BatchResult[FocusItem], *Response, error)`. BatchResult[FocusItem] modificado.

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
id := 70
pub := false
res, _, err := client.Focus.BatchUpdate(ctx, []mautic.FocusItemInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Focus.Create

Cria um novo widget Focus (tipo form, notice ou link; estilo bar, modal, notification ou page).

**Quando usar:** Configure um novo elemento visual de captura ou aviso para incorporar no site.

**Rota da API:** `POST /api/focus/new`

```go
func (s *FocusService) Create(ctx context.Context, in FocusItemInput) (FocusItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do widget alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do widget. |
| `in.Description` | `*string` | Não | Descrição da peça Focus. |
| `in.Type` | `*string` | Não | Tipo de ação ("form", "notice" ou "link"). |
| `in.Style` | `*string` | Não | Estilo visual ("bar", "modal", "notification" ou "page"). |
| `in.Website` | `*string` | Não | Endereço do site de destino. |
| `in.IsPublished` | `*bool` | Não | Publica ou pausa o widget. |
| `in.Properties` | `json.RawMessage` | Não | Parâmetros JSON de aparência e comportamento. |
| `in.Category` | `*int` | Não | ID da categoria do widget. |

**Retorno:** `(FocusItem, *Response, error)`. FocusItem criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do widget Focus. |
| `Name` | `string` | Nome interno do widget. |
| `Description` | `string` | Objetivo da peça de conversão. |
| `Type` | `string` | Ação do widget ("form", "notice" ou "link"). |
| `Style` | `string` | Formato visual ("bar", "modal", "notification" ou "page"). |
| `Website` | `string` | URL do site alvo onde o Focus é configurado. |
| `IsPublished` | `bool` | Indica se o widget está publicado. |
| `Properties` | `json.RawMessage` | Configurações visuais e de gatilho em JSON bruto. |
| `Category` | `*CategorySummary` | Categoria do widget Focus, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do widget. |
| `DateModified` | `Timestamp` | Última revisão gravada no widget. |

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
n := "Aviso Webinar"
tp := "link"
st := "bar"
item, _, err := client.Focus.Create(ctx, mautic.FocusItemInput{Name: &n, Type: &tp, Style: &st})
if err != nil {
	return err
}
fmt.Println(item.ID)
```

### Focus.Delete

Apaga permanentemente um widget Focus pelo ID.

**Quando usar:** Exclua um modal ou barra que não será mais exibido.

**Rota da API:** `DELETE /api/focus/{id}/delete`

```go
func (s *FocusService) Delete(ctx context.Context, id int) (FocusItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do widget Focus. |

**Retorno:** `(FocusItem, *Response, error)`. FocusItem removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do widget Focus. |
| `Name` | `string` | Nome interno do widget. |
| `Description` | `string` | Objetivo da peça de conversão. |
| `Type` | `string` | Ação do widget ("form", "notice" ou "link"). |
| `Style` | `string` | Formato visual ("bar", "modal", "notification" ou "page"). |
| `Website` | `string` | URL do site alvo onde o Focus é configurado. |
| `IsPublished` | `bool` | Indica se o widget está publicado. |
| `Properties` | `json.RawMessage` | Configurações visuais e de gatilho em JSON bruto. |
| `Category` | `*CategorySummary` | Categoria do widget Focus, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do widget. |
| `DateModified` | `Timestamp` | Última revisão gravada no widget. |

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
item, _, err := client.Focus.Delete(ctx, 70)
if err != nil {
	return err
}
fmt.Println(item.Name)
```

### Focus.GenerateJS

Gera o trecho JavaScript incorporável para exibir um widget Focus em páginas externas.

**Quando usar:** Obtenha o script pronto para injetar no HTML do seu site após criar ou editar o widget.

**Rota da API:** `POST /api/focus/{id}/js`

```go
func (s *FocusService) GenerateJS(ctx context.Context, id int) (FocusJSResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do widget Focus. |

**Retorno:** `(FocusJSResponse, *Response, error)`. FocusJSResponse contendo o código em JS.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `JS` | `string` | Trecho de script pronto para colar no HTML da página. |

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
js, _, err := client.Focus.GenerateJS(ctx, 70)
if err != nil {
	return err
}
fmt.Println(js.JS)
```

### Focus.Get

Consulta estilo, tipo, URL alvo e propriedades de um widget Focus.

**Quando usar:** Verifique a configuração atual de um modal ou barra.

**Rota da API:** `GET /api/focus/{id}`

```go
func (s *FocusService) Get(ctx context.Context, id int) (FocusItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do widget Focus. |

**Retorno:** `(FocusItem, *Response, error)`. FocusItem encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do widget Focus. |
| `Name` | `string` | Nome interno do widget. |
| `Description` | `string` | Objetivo da peça de conversão. |
| `Type` | `string` | Ação do widget ("form", "notice" ou "link"). |
| `Style` | `string` | Formato visual ("bar", "modal", "notification" ou "page"). |
| `Website` | `string` | URL do site alvo onde o Focus é configurado. |
| `IsPublished` | `bool` | Indica se o widget está publicado. |
| `Properties` | `json.RawMessage` | Configurações visuais e de gatilho em JSON bruto. |
| `Category` | `*CategorySummary` | Categoria do widget Focus, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do widget. |
| `DateModified` | `Timestamp` | Última revisão gravada no widget. |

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
item, _, err := client.Focus.Get(ctx, 70)
if err != nil {
	return err
}
fmt.Println(item.Name, item.Type)
```

### Focus.List

Lista uma página de widgets Focus com filtros de busca.

**Quando usar:** Mostre os widgets Focus configurados com paginação controlada.

**Rota da API:** `GET /api/focus`

```go
func (s *FocusService) List(ctx context.Context, opts ListOptions) (Page[FocusItem], *Response, error)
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

**Retorno:** `(Page[FocusItem], *Response, error)`. Page[FocusItem] da consulta.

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
page, _, err := client.Focus.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Focus.Replace

Sobrescreve integralmente um widget Focus via PUT.

**Quando usar:** Troque completamente o estilo, texto e comportamento do widget.

**Rota da API:** `PUT /api/focus/{id}/edit`

```go
func (s *FocusService) Replace(ctx context.Context, id int, in FocusItemInput) (FocusItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do widget Focus. |
| `in.ID` | `*int` | Não | ID do widget alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do widget. |
| `in.Description` | `*string` | Não | Descrição da peça Focus. |
| `in.Type` | `*string` | Não | Tipo de ação ("form", "notice" ou "link"). |
| `in.Style` | `*string` | Não | Estilo visual ("bar", "modal", "notification" ou "page"). |
| `in.Website` | `*string` | Não | Endereço do site de destino. |
| `in.IsPublished` | `*bool` | Não | Publica ou pausa o widget. |
| `in.Properties` | `json.RawMessage` | Não | Parâmetros JSON de aparência e comportamento. |
| `in.Category` | `*int` | Não | ID da categoria do widget. |

**Retorno:** `(FocusItem, *Response, error)`. FocusItem gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do widget Focus. |
| `Name` | `string` | Nome interno do widget. |
| `Description` | `string` | Objetivo da peça de conversão. |
| `Type` | `string` | Ação do widget ("form", "notice" ou "link"). |
| `Style` | `string` | Formato visual ("bar", "modal", "notification" ou "page"). |
| `Website` | `string` | URL do site alvo onde o Focus é configurado. |
| `IsPublished` | `bool` | Indica se o widget está publicado. |
| `Properties` | `json.RawMessage` | Configurações visuais e de gatilho em JSON bruto. |
| `Category` | `*CategorySummary` | Categoria do widget Focus, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do widget. |
| `DateModified` | `Timestamp` | Última revisão gravada no widget. |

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
n := "Modal Principal"
st := "modal"
item, _, err := client.Focus.Replace(ctx, 70, mautic.FocusItemInput{Name: &n, Style: &st})
if err != nil {
	return err
}
fmt.Println(item.Style)
```

### Focus.Update

Edita parcialmente campos de um widget Focus via PATCH.

**Quando usar:** Altere URL alvo ou publicação mantendo o visual intacto.

**Rota da API:** `PATCH /api/focus/{id}/edit`

```go
func (s *FocusService) Update(ctx context.Context, id int, in FocusItemInput) (FocusItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do widget Focus. |
| `in.ID` | `*int` | Não | ID do widget alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do widget. |
| `in.Description` | `*string` | Não | Descrição da peça Focus. |
| `in.Type` | `*string` | Não | Tipo de ação ("form", "notice" ou "link"). |
| `in.Style` | `*string` | Não | Estilo visual ("bar", "modal", "notification" ou "page"). |
| `in.Website` | `*string` | Não | Endereço do site de destino. |
| `in.IsPublished` | `*bool` | Não | Publica ou pausa o widget. |
| `in.Properties` | `json.RawMessage` | Não | Parâmetros JSON de aparência e comportamento. |
| `in.Category` | `*int` | Não | ID da categoria do widget. |

**Retorno:** `(FocusItem, *Response, error)`. FocusItem atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do widget Focus. |
| `Name` | `string` | Nome interno do widget. |
| `Description` | `string` | Objetivo da peça de conversão. |
| `Type` | `string` | Ação do widget ("form", "notice" ou "link"). |
| `Style` | `string` | Formato visual ("bar", "modal", "notification" ou "page"). |
| `Website` | `string` | URL do site alvo onde o Focus é configurado. |
| `IsPublished` | `bool` | Indica se o widget está publicado. |
| `Properties` | `json.RawMessage` | Configurações visuais e de gatilho em JSON bruto. |
| `Category` | `*CategorySummary` | Categoria do widget Focus, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do widget. |
| `DateModified` | `Timestamp` | Última revisão gravada no widget. |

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
item, _, err := client.Focus.Update(ctx, 70, mautic.FocusItemInput{IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(item.IsPublished)
```

