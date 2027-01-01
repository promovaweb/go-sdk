# Points (Mautic SDK para Go)

Ações de pontuação que somam ou subtraem pontos quando um contato interage com o Mautic.

### Points.ActionTypes

Lista todos os tipos de ações de pontuação disponíveis na instância (como "email.open" ou "page.hit").

**Quando usar:** Consulte as chaves válidas para preencher PointActionInput.Type.

**Rota da API:** `GET /api/points/actions/types`

```go
func (s *PointsService) ActionTypes(ctx context.Context) (TypesMapResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(TypesMapResponse, *Response, error)`. TypesMapResponse com o catálogo JSON de tipos.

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
types, _, err := client.Points.ActionTypes(ctx)
if err != nil {
	return err
}
fmt.Println(len(types.Types))
```

### Points.All

Percorre todas as regras de pontuação configuradas na instância.

**Quando usar:** Revise a tabela completa de pesos e regras de lead scoring.

**Rota da API:** Iterador Go que pagina Points.List automaticamente.

```go
func (s *PointsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointAction, error]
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

**Retorno:** `iter.Seq2[PointAction, error]`. iter.Seq2[PointAction, error] entregando cada ação de pontuação.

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
for pa, err := range client.Points.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(pa.ID, pa.Delta)
}
```

### Points.BatchCreate

Cadastra várias regras de pontuação em uma única chamada.

**Quando usar:** Suba toda a matriz de lead scoring de uma só vez.

**Rota da API:** `POST /api/points/batch/new`

```go
func (s *PointsService) BatchCreate(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da ação alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da regra de pontos. |
| `items.Description` | `*string` | Não | Descrição do critério. |
| `items.Type` | `*string` | Não | Chave do tipo de ação do Mautic. |
| `items.Delta` | `*int` | Não | Valor de pontos somado ou deduzido. |
| `items.IsPublished` | `*bool` | Não | Ativa ou pausa a regra. |
| `items.Repeatable` | `*bool` | Não | Controla se o lead pode ganhar pontos repetidamente. |
| `items.Properties` | `json.RawMessage` | Não | Configuração JSON própria do tipo escolhido. |
| `items.Category` | `*int` | Não | ID da categoria. |
| `items.Group` | `*int` | Não | ID do grupo de pontos (multi-score). |

**Retorno:** `(BatchResult[PointAction], *Response, error)`. BatchResult[PointAction] com as ações criadas.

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
n := "Abriu e-mail"
tp := "email.open"
d := 5
res, _, err := client.Points.BatchCreate(ctx, []mautic.PointActionInput{{Name: &n, Type: &tp, Delta: &d}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Points.BatchDelete

Apaga definitivamente as ações de pontuação indicadas em ids.

**Quando usar:** Remova regras antigas de pontuação em lote.

**Rota da API:** `DELETE /api/points/batch/delete`

```go
func (s *PointsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointAction], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das ações de pontuação a apagar. |

**Retorno:** `(BatchResult[PointAction], *Response, error)`. BatchResult[PointAction] confirmando a exclusão.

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
res, _, err := client.Points.BatchDelete(ctx, []int{11, 12})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Points.BatchReplace

Substitui integralmente várias regras de pontuação via PUT.

**Quando usar:** Reescreva pesos e condições de múltiplas ações de pontuação.

**Rota da API:** `PUT /api/points/batch/edit`

```go
func (s *PointsService) BatchReplace(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da ação alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da regra de pontos. |
| `items.Description` | `*string` | Não | Descrição do critério. |
| `items.Type` | `*string` | Não | Chave do tipo de ação do Mautic. |
| `items.Delta` | `*int` | Não | Valor de pontos somado ou deduzido. |
| `items.IsPublished` | `*bool` | Não | Ativa ou pausa a regra. |
| `items.Repeatable` | `*bool` | Não | Controla se o lead pode ganhar pontos repetidamente. |
| `items.Properties` | `json.RawMessage` | Não | Configuração JSON própria do tipo escolhido. |
| `items.Category` | `*int` | Não | ID da categoria. |
| `items.Group` | `*int` | Não | ID do grupo de pontos (multi-score). |

**Retorno:** `(BatchResult[PointAction], *Response, error)`. BatchResult[PointAction] após PUT.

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
id := 11
d := 10
res, _, err := client.Points.BatchReplace(ctx, []mautic.PointActionInput{{ID: &id, Delta: &d}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Points.BatchUpdate

Edita parcialmente múltiplas ações de pontuação via PATCH.

**Quando usar:** Recalibre os pesos (Delta) de várias regras mantendo seus tipos.

**Rota da API:** `PATCH /api/points/batch/edit`

```go
func (s *PointsService) BatchUpdate(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da ação alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da regra de pontos. |
| `items.Description` | `*string` | Não | Descrição do critério. |
| `items.Type` | `*string` | Não | Chave do tipo de ação do Mautic. |
| `items.Delta` | `*int` | Não | Valor de pontos somado ou deduzido. |
| `items.IsPublished` | `*bool` | Não | Ativa ou pausa a regra. |
| `items.Repeatable` | `*bool` | Não | Controla se o lead pode ganhar pontos repetidamente. |
| `items.Properties` | `json.RawMessage` | Não | Configuração JSON própria do tipo escolhido. |
| `items.Category` | `*int` | Não | ID da categoria. |
| `items.Group` | `*int` | Não | ID do grupo de pontos (multi-score). |

**Retorno:** `(BatchResult[PointAction], *Response, error)`. BatchResult[PointAction] modificado.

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
id := 11
d := 15
res, _, err := client.Points.BatchUpdate(ctx, []mautic.PointActionInput{{ID: &id, Delta: &d}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Points.Create

Cria uma nova ação de pontuação que soma ou subtrai pontos quando um evento ocorre.

**Quando usar:** Defina novos comportamentos que aumentam ou reduzem o score do lead.

**Rota da API:** `POST /api/points/new`

```go
func (s *PointsService) Create(ctx context.Context, in PointActionInput) (PointAction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da ação alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da regra de pontos. |
| `in.Description` | `*string` | Não | Descrição do critério. |
| `in.Type` | `*string` | Não | Chave do tipo de ação do Mautic. |
| `in.Delta` | `*int` | Não | Valor de pontos somado ou deduzido. |
| `in.IsPublished` | `*bool` | Não | Ativa ou pausa a regra. |
| `in.Repeatable` | `*bool` | Não | Controla se o lead pode ganhar pontos repetidamente. |
| `in.Properties` | `json.RawMessage` | Não | Configuração JSON própria do tipo escolhido. |
| `in.Category` | `*int` | Não | ID da categoria. |
| `in.Group` | `*int` | Não | ID do grupo de pontos (multi-score). |

**Retorno:** `(PointAction, *Response, error)`. PointAction criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da ação de pontuação. |
| `Name` | `string` | Nome da regra de scoring. |
| `Description` | `string` | Explicação do critério pontuado. |
| `Type` | `string` | Chave do evento observado (por exemplo, "email.open"). |
| `Delta` | `FlexInt` | Quantidade de pontos somada ou subtraída. |
| `IsPublished` | `bool` | Indica se a regra está pontuando leads. |
| `Repeatable` | `bool` | Permite pontuar mais de uma vez para o mesmo contato. |
| `Properties` | `json.RawMessage` | Parâmetros JSON específicos do tipo de ação. |
| `Category` | `*CategorySummary` | Categoria da regra, se definida. |
| `Group` | `*PointGroupSummary` | Grupo de pontos impactado, quando usar multi-score. |
| `DateAdded` | `Timestamp` | Data de criação da regra. |
| `DateModified` | `Timestamp` | Data da última revisão da regra. |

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
n := "Visitou preços"
tp := "url.hit"
d := 10
pa, _, err := client.Points.Create(ctx, mautic.PointActionInput{Name: &n, Type: &tp, Delta: &d})
if err != nil {
	return err
}
fmt.Println(pa.ID)
```

### Points.Delete

Exclui permanentemente uma ação de pontuação pelo ID.

**Quando usar:** Desative de vez uma regra de scoring.

**Rota da API:** `DELETE /api/points/{id}/delete`

```go
func (s *PointsService) Delete(ctx context.Context, id int) (PointAction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da ação de pontuação. |

**Retorno:** `(PointAction, *Response, error)`. PointAction removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da ação de pontuação. |
| `Name` | `string` | Nome da regra de scoring. |
| `Description` | `string` | Explicação do critério pontuado. |
| `Type` | `string` | Chave do evento observado (por exemplo, "email.open"). |
| `Delta` | `FlexInt` | Quantidade de pontos somada ou subtraída. |
| `IsPublished` | `bool` | Indica se a regra está pontuando leads. |
| `Repeatable` | `bool` | Permite pontuar mais de uma vez para o mesmo contato. |
| `Properties` | `json.RawMessage` | Parâmetros JSON específicos do tipo de ação. |
| `Category` | `*CategorySummary` | Categoria da regra, se definida. |
| `Group` | `*PointGroupSummary` | Grupo de pontos impactado, quando usar multi-score. |
| `DateAdded` | `Timestamp` | Data de criação da regra. |
| `DateModified` | `Timestamp` | Data da última revisão da regra. |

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
pa, _, err := client.Points.Delete(ctx, 11)
if err != nil {
	return err
}
fmt.Println(pa.Name)
```

### Points.Get

Consulta tipo, delta, repetibilidade e grupo de uma ação de pontuação.

**Quando usar:** Verifique quantos pontos uma regra específica concede.

**Rota da API:** `GET /api/points/{id}`

```go
func (s *PointsService) Get(ctx context.Context, id int) (PointAction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da ação de pontuação. |

**Retorno:** `(PointAction, *Response, error)`. PointAction encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da ação de pontuação. |
| `Name` | `string` | Nome da regra de scoring. |
| `Description` | `string` | Explicação do critério pontuado. |
| `Type` | `string` | Chave do evento observado (por exemplo, "email.open"). |
| `Delta` | `FlexInt` | Quantidade de pontos somada ou subtraída. |
| `IsPublished` | `bool` | Indica se a regra está pontuando leads. |
| `Repeatable` | `bool` | Permite pontuar mais de uma vez para o mesmo contato. |
| `Properties` | `json.RawMessage` | Parâmetros JSON específicos do tipo de ação. |
| `Category` | `*CategorySummary` | Categoria da regra, se definida. |
| `Group` | `*PointGroupSummary` | Grupo de pontos impactado, quando usar multi-score. |
| `DateAdded` | `Timestamp` | Data de criação da regra. |
| `DateModified` | `Timestamp` | Data da última revisão da regra. |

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
pa, _, err := client.Points.Get(ctx, 11)
if err != nil {
	return err
}
fmt.Println(pa.Name, pa.Delta)
```

### Points.List

Lista uma página de regras de pontuação cadastradas.

**Quando usar:** Pesquise ações de lead scoring com paginação manual.

**Rota da API:** `GET /api/points`

```go
func (s *PointsService) List(ctx context.Context, opts ListOptions) (Page[PointAction], *Response, error)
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

**Retorno:** `(Page[PointAction], *Response, error)`. Page[PointAction] da consulta.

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
page, _, err := client.Points.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Points.Replace

Sobrescreve totalmente uma ação de pontuação via PUT (limpa campos omitidos e cria novo registro se o ID não existir).

**Quando usar:** Use apenas em substituições integrais; prefira Points.Update para ajustar só o Delta.

**Rota da API:** `PUT /api/points/{id}/edit`

```go
func (s *PointsService) Replace(ctx context.Context, id int, in PointActionInput) (PointAction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da ação de pontuação. |
| `in.ID` | `*int` | Não | ID da ação alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da regra de pontos. |
| `in.Description` | `*string` | Não | Descrição do critério. |
| `in.Type` | `*string` | Não | Chave do tipo de ação do Mautic. |
| `in.Delta` | `*int` | Não | Valor de pontos somado ou deduzido. |
| `in.IsPublished` | `*bool` | Não | Ativa ou pausa a regra. |
| `in.Repeatable` | `*bool` | Não | Controla se o lead pode ganhar pontos repetidamente. |
| `in.Properties` | `json.RawMessage` | Não | Configuração JSON própria do tipo escolhido. |
| `in.Category` | `*int` | Não | ID da categoria. |
| `in.Group` | `*int` | Não | ID do grupo de pontos (multi-score). |

**Retorno:** `(PointAction, *Response, error)`. PointAction gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da ação de pontuação. |
| `Name` | `string` | Nome da regra de scoring. |
| `Description` | `string` | Explicação do critério pontuado. |
| `Type` | `string` | Chave do evento observado (por exemplo, "email.open"). |
| `Delta` | `FlexInt` | Quantidade de pontos somada ou subtraída. |
| `IsPublished` | `bool` | Indica se a regra está pontuando leads. |
| `Repeatable` | `bool` | Permite pontuar mais de uma vez para o mesmo contato. |
| `Properties` | `json.RawMessage` | Parâmetros JSON específicos do tipo de ação. |
| `Category` | `*CategorySummary` | Categoria da regra, se definida. |
| `Group` | `*PointGroupSummary` | Grupo de pontos impactado, quando usar multi-score. |
| `DateAdded` | `Timestamp` | Data de criação da regra. |
| `DateModified` | `Timestamp` | Data da última revisão da regra. |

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
n := "Visitou preços"
d := 20
pa, _, err := client.Points.Replace(ctx, 11, mautic.PointActionInput{Name: &n, Delta: &d})
if err != nil {
	return err
}
fmt.Println(pa.Delta)
```

### Points.Update

Altera parcialmente o peso, nome ou publicação de uma ação de pontuação via PATCH.

**Quando usar:** Ajuste a pontuação concedida sem recriar a regra.

**Rota da API:** `PATCH /api/points/{id}/edit`

```go
func (s *PointsService) Update(ctx context.Context, id int, in PointActionInput) (PointAction, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da ação de pontuação. |
| `in.ID` | `*int` | Não | ID da ação alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da regra de pontos. |
| `in.Description` | `*string` | Não | Descrição do critério. |
| `in.Type` | `*string` | Não | Chave do tipo de ação do Mautic. |
| `in.Delta` | `*int` | Não | Valor de pontos somado ou deduzido. |
| `in.IsPublished` | `*bool` | Não | Ativa ou pausa a regra. |
| `in.Repeatable` | `*bool` | Não | Controla se o lead pode ganhar pontos repetidamente. |
| `in.Properties` | `json.RawMessage` | Não | Configuração JSON própria do tipo escolhido. |
| `in.Category` | `*int` | Não | ID da categoria. |
| `in.Group` | `*int` | Não | ID do grupo de pontos (multi-score). |

**Retorno:** `(PointAction, *Response, error)`. PointAction atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da ação de pontuação. |
| `Name` | `string` | Nome da regra de scoring. |
| `Description` | `string` | Explicação do critério pontuado. |
| `Type` | `string` | Chave do evento observado (por exemplo, "email.open"). |
| `Delta` | `FlexInt` | Quantidade de pontos somada ou subtraída. |
| `IsPublished` | `bool` | Indica se a regra está pontuando leads. |
| `Repeatable` | `bool` | Permite pontuar mais de uma vez para o mesmo contato. |
| `Properties` | `json.RawMessage` | Parâmetros JSON específicos do tipo de ação. |
| `Category` | `*CategorySummary` | Categoria da regra, se definida. |
| `Group` | `*PointGroupSummary` | Grupo de pontos impactado, quando usar multi-score. |
| `DateAdded` | `Timestamp` | Data de criação da regra. |
| `DateModified` | `Timestamp` | Data da última revisão da regra. |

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
rep := true
pa, _, err := client.Points.Update(ctx, 11, mautic.PointActionInput{Repeatable: &rep})
if err != nil {
	return err
}
fmt.Println(pa.Repeatable)
```

