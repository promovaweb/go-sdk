# Segments (Mautic SDK para Go)

Segmentos (listas) dinâmicos ou manuais e inclusão ou remoção de contatos.

### Segments.AddContact

Adiciona manualmente um contato a um segmento (lista) do Mautic.

**Quando usar:** Coloque um lead em uma lista estática para disparar campanhas ou e-mails de segmento.

**Rota da API:** `POST /api/segments/{id}/contact/{leadID}/add`

```go
func (s *SegmentsService) AddContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |
| `leadID` | `int` | Sim | ID do contato a incluir. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando a inclusão.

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
res, _, err := client.Segments.AddContact(ctx, 4, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Segments.AddContacts

Inclui múltiplos contatos em um segmento de uma só vez.

**Quando usar:** Preencha listas manuais em lote sem chamar AddContact contato por contato.

**Rota da API:** `POST /api/segments/{id}/contacts/add`

```go
func (s *SegmentsService) AddContacts(ctx context.Context, id int, in SegmentAddContactsInput) (SegmentAddContactsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |
| `in.IDs` | `[]int` | Sim | IDs dos contatos a adicionar ao segmento. |

**Retorno:** `(SegmentAddContactsResponse, *Response, error)`. SegmentAddContactsResponse com sucesso geral e detalhes por contato.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o lote foi processado com sucesso geral. |
| `Details` | `json.RawMessage` | Detalhes por contato em JSON bruto retornados pelo Mautic. |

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
res, _, err := client.Segments.AddContacts(ctx, 4, mautic.SegmentAddContactsInput{IDs: []int{101, 102, 103}})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Segments.All

Percorre todos os segmentos (listas) dinâmicos e manuais cadastrados na instância.

**Quando usar:** Sincronize a relação completa de públicos-alvo sem controlar paginação.

**Rota da API:** Iterador Go que pagina Segments.List automaticamente.

```go
func (s *SegmentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Segment, error]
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

**Retorno:** `iter.Seq2[Segment, error]`. iter.Seq2[Segment, error] entregando cada segmento.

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
for seg, err := range client.Segments.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(seg.ID, seg.Alias)
}
```

### Segments.BatchCreate

Cria vários segmentos de contatos em uma chamada.

**Quando usar:** Estruture em lote listas por plano, região ou interesse.

**Rota da API:** `POST /api/segments/batch/new`

```go
func (s *SegmentsService) BatchCreate(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do segmento alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do segmento. |
| `items.PublicName` | `*string` | Não | Nome público na central de preferências. |
| `items.Alias` | `*string` | Não | Alias único da lista. |
| `items.Description` | `*string` | Não | Descrição da audiência. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o segmento. |
| `items.IsGlobal` | `*bool` | Não | Compartilha o segmento globalmente na instância. |
| `items.IsPreferenceCenter` | `*bool` | Não | Exibe a lista na central de preferências. |
| `items.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `items.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `items.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `items.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `items.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `items.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `items.Category` | `*int` | Não | ID da categoria do segmento. |

**Retorno:** `(BatchResult[Segment], *Response, error)`. BatchResult[Segment] com os segmentos criados.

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
n := "Assinantes Ativos"
res, _, err := client.Segments.BatchCreate(ctx, []mautic.SegmentInput{{Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Segments.BatchDelete

Apaga definitivamente os segmentos listados em ids.

**Quando usar:** Remova em lote listas de campanhas antigas.

**Rota da API:** `DELETE /api/segments/batch/delete`

```go
func (s *SegmentsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Segment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos segmentos a apagar. |

**Retorno:** `(BatchResult[Segment], *Response, error)`. BatchResult[Segment] confirmando a exclusão.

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
res, _, err := client.Segments.BatchDelete(ctx, []int{4, 5})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Segments.BatchReplace

Substitui inteiramente vários segmentos via PUT (limpa campos omitidos e cria registros se IDs não existirem).

**Quando usar:** Reserve para reescrita total de filtros e nomes; prefira Segments.BatchUpdate em edições parciais.

**Rota da API:** `PUT /api/segments/batch/edit`

```go
func (s *SegmentsService) BatchReplace(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do segmento alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do segmento. |
| `items.PublicName` | `*string` | Não | Nome público na central de preferências. |
| `items.Alias` | `*string` | Não | Alias único da lista. |
| `items.Description` | `*string` | Não | Descrição da audiência. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o segmento. |
| `items.IsGlobal` | `*bool` | Não | Compartilha o segmento globalmente na instância. |
| `items.IsPreferenceCenter` | `*bool` | Não | Exibe a lista na central de preferências. |
| `items.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `items.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `items.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `items.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `items.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `items.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `items.Category` | `*int` | Não | ID da categoria do segmento. |

**Retorno:** `(BatchResult[Segment], *Response, error)`. BatchResult[Segment] após PUT.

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
id := 4
n := "Assinantes Pro"
res, _, err := client.Segments.BatchReplace(ctx, []mautic.SegmentInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Segments.BatchUpdate

Edita parcialmente múltiplos segmentos via PATCH sem perder filtros existentes.

**Quando usar:** Atualize nomes públicos, categorias ou publicação em lote.

**Rota da API:** `PATCH /api/segments/batch/edit`

```go
func (s *SegmentsService) BatchUpdate(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do segmento alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do segmento. |
| `items.PublicName` | `*string` | Não | Nome público na central de preferências. |
| `items.Alias` | `*string` | Não | Alias único da lista. |
| `items.Description` | `*string` | Não | Descrição da audiência. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o segmento. |
| `items.IsGlobal` | `*bool` | Não | Compartilha o segmento globalmente na instância. |
| `items.IsPreferenceCenter` | `*bool` | Não | Exibe a lista na central de preferências. |
| `items.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `items.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `items.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `items.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `items.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `items.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `items.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `items.Category` | `*int` | Não | ID da categoria do segmento. |

**Retorno:** `(BatchResult[Segment], *Response, error)`. BatchResult[Segment] modificado.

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
id := 4
pub := true
res, _, err := client.Segments.BatchUpdate(ctx, []mautic.SegmentInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Segments.Create

Cria um novo segmento manual ou dinâmico com regras de filtro.

**Quando usar:** Cadastre uma nova lista para segmentar e-mails e campanhas.

**Rota da API:** `POST /api/segments/new`

```go
func (s *SegmentsService) Create(ctx context.Context, in SegmentInput) (Segment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do segmento alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do segmento. |
| `in.PublicName` | `*string` | Não | Nome público na central de preferências. |
| `in.Alias` | `*string` | Não | Alias único da lista. |
| `in.Description` | `*string` | Não | Descrição da audiência. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o segmento. |
| `in.IsGlobal` | `*bool` | Não | Compartilha o segmento globalmente na instância. |
| `in.IsPreferenceCenter` | `*bool` | Não | Exibe a lista na central de preferências. |
| `in.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `in.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `in.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `in.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `in.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `in.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `in.Category` | `*int` | Não | ID da categoria do segmento. |

**Retorno:** `(Segment, *Response, error)`. Segment criado.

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
n := "Leads Qualificados"
a := "leads-qualificados"
seg, _, err := client.Segments.Create(ctx, mautic.SegmentInput{Name: &n, Alias: &a})
if err != nil {
	return err
}
fmt.Println(seg.ID)
```

### Segments.Delete

Remove permanentemente um segmento pelo ID.

**Quando usar:** Apague uma lista que não será mais utilizada.

**Rota da API:** `DELETE /api/segments/{id}/delete`

```go
func (s *SegmentsService) Delete(ctx context.Context, id int) (Segment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |

**Retorno:** `(Segment, *Response, error)`. Segment removido.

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
seg, _, err := client.Segments.Delete(ctx, 4)
if err != nil {
	return err
}
fmt.Println(seg.Name)
```

### Segments.Get

Consulta alias, nome público, visibilidade na central de preferências e filtros de um segmento.

**Quando usar:** Inspecione as regras dinâmicas ou configurações de uma lista.

**Rota da API:** `GET /api/segments/{id}`

```go
func (s *SegmentsService) Get(ctx context.Context, id int) (Segment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |

**Retorno:** `(Segment, *Response, error)`. Segment encontrado.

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
seg, _, err := client.Segments.Get(ctx, 4)
if err != nil {
	return err
}
fmt.Println(seg.Name, seg.IsGlobal)
```

### Segments.List

Lista uma página de segmentos com suporte a pesquisa e ordenação.

**Quando usar:** Localize listas por nome ou alias sob paginação controlada.

**Rota da API:** `GET /api/segments`

```go
func (s *SegmentsService) List(ctx context.Context, opts ListOptions) (Page[Segment], *Response, error)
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

**Retorno:** `(Page[Segment], *Response, error)`. Page[Segment] da consulta.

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
page, _, err := client.Segments.List(ctx, mautic.ListOptions{Search: "assinantes", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Segments.RemoveContact

Retira manualmente um contato de um segmento.

**Quando usar:** Remova o lead da lista assim que ele sair do critério da campanha.

**Rota da API:** `POST /api/segments/{id}/contact/{leadID}/remove`

```go
func (s *SegmentsService) RemoveContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |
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
res, _, err := client.Segments.RemoveContact(ctx, 4, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Segments.Replace

Sobrescreve totalmente um segmento via PUT (campos omitidos são limpos e IDs inexistentes criam novo registro).

**Quando usar:** Adote apenas quando regravar toda a definição; prefira Segments.Update para alterações parciais.

**Rota da API:** `PUT /api/segments/{id}/edit`

```go
func (s *SegmentsService) Replace(ctx context.Context, id int, in SegmentInput) (Segment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |
| `in.ID` | `*int` | Não | ID do segmento alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do segmento. |
| `in.PublicName` | `*string` | Não | Nome público na central de preferências. |
| `in.Alias` | `*string` | Não | Alias único da lista. |
| `in.Description` | `*string` | Não | Descrição da audiência. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o segmento. |
| `in.IsGlobal` | `*bool` | Não | Compartilha o segmento globalmente na instância. |
| `in.IsPreferenceCenter` | `*bool` | Não | Exibe a lista na central de preferências. |
| `in.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `in.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `in.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `in.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `in.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `in.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `in.Category` | `*int` | Não | ID da categoria do segmento. |

**Retorno:** `(Segment, *Response, error)`. Segment gravado.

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
n := "Clientes VIP"
seg, _, err := client.Segments.Replace(ctx, 4, mautic.SegmentInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(seg.Name)
```

### Segments.Update

Edita parcialmente nome, visibilidade ou filtros de um segmento via PATCH.

**Quando usar:** Ajuste nome público ou exibição na central de preferências preservando os filtros.

**Rota da API:** `PATCH /api/segments/{id}/edit`

```go
func (s *SegmentsService) Update(ctx context.Context, id int, in SegmentInput) (Segment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do segmento. |
| `in.ID` | `*int` | Não | ID do segmento alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do segmento. |
| `in.PublicName` | `*string` | Não | Nome público na central de preferências. |
| `in.Alias` | `*string` | Não | Alias único da lista. |
| `in.Description` | `*string` | Não | Descrição da audiência. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o segmento. |
| `in.IsGlobal` | `*bool` | Não | Compartilha o segmento globalmente na instância. |
| `in.IsPreferenceCenter` | `*bool` | Não | Exibe a lista na central de preferências. |
| `in.Filters.Glue` | `string` | Não | Operador lógico que une à regra anterior ("and" ou "or"). |
| `in.Filters.Field` | `string` | Não | Alias do campo filtrado. |
| `in.Filters.Object` | `string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.Filters.Type` | `string` | Não | Tipo de dado do campo (text, email, select, boolean, etc.). |
| `in.Filters.Operator` | `string` | Não | Operador de comparação ("=", "!=", "like", "in", "empty", etc.). |
| `in.Filters.Filter.Raw` | `json.RawMessage` | Não | Bytes JSON brutos preservados (nil quando nulo ou vazio). |
| `in.Filters.Display` | `string` | Não | Rótulo legível opcional exibido na interface. |
| `in.Filters.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de filtro. |
| `in.Category` | `*int` | Não | ID da categoria do segmento. |

**Retorno:** `(Segment, *Response, error)`. Segment atualizado.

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
pref := true
seg, _, err := client.Segments.Update(ctx, 4, mautic.SegmentInput{IsPreferenceCenter: &pref})
if err != nil {
	return err
}
fmt.Println(seg.IsPreferenceCenter)
```

