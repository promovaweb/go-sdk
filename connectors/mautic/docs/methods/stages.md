# Stages (Mautic SDK para Go)

Estágios do ciclo de vida dos contatos e movimentação entre etapas.

### Stages.AddContact

Move um contato para um estágio do ciclo de vida do funil.

**Quando usar:** Promova o lead para a próxima etapa (por exemplo, de Lead para MQL ou Cliente).

**Rota da API:** `POST /api/stages/{id}/contact/{contactID}/add`

```go
func (s *StagesService) AddContact(ctx context.Context, id, contactID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do estágio destino. |
| `contactID` | `int` | Sim | ID do contato a mover. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando a troca de estágio.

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
res, _, err := client.Stages.AddContact(ctx, 3, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Stages.All

Percorre todos os estágios do ciclo de vida cadastrados na instância.

**Quando usar:** Carregue a sequência completa de etapas e seus pesos de prioridade.

**Rota da API:** Iterador Go que pagina Stages.List automaticamente.

```go
func (s *StagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Stage, error]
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

**Retorno:** `iter.Seq2[Stage, error]`. iter.Seq2[Stage, error] entregando cada estágio.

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
for st, err := range client.Stages.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(st.ID, st.Name, st.Weight)
}
```

### Stages.BatchCreate

Cadastra vários estágios do funil de vida em uma única chamada.

**Quando usar:** Configure de uma vez todas as etapas comerciais (Visitante, Lead, MQL, Cliente).

**Rota da API:** `POST /api/stages/batch/new`

```go
func (s *StagesService) BatchCreate(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do estágio alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da etapa. |
| `items.Description` | `*string` | Não | Descrição do estágio. |
| `items.Weight` | `*int` | Não | Peso numérico de prioridade. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a etapa. |
| `items.Category` | `*int` | Não | ID da categoria do estágio. |

**Retorno:** `(BatchResult[Stage], *Response, error)`. BatchResult[Stage] com os estágios criados.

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
n := "MQL"
weight := 20
res, _, err := client.Stages.BatchCreate(ctx, []mautic.StageInput{{Name: &n, Weight: &weight}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Stages.BatchDelete

Apaga definitivamente os estágios listados em ids.

**Quando usar:** Remova em lote etapas antigas do funil.

**Rota da API:** `DELETE /api/stages/batch/delete`

```go
func (s *StagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Stage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos estágios a apagar. |

**Retorno:** `(BatchResult[Stage], *Response, error)`. BatchResult[Stage] confirmando a exclusão.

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
res, _, err := client.Stages.BatchDelete(ctx, []int{3, 4})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Stages.BatchReplace

Substitui inteiramente vários estágios do funil via PUT.

**Quando usar:** Reenvie nome, peso e categoria completos de múltiplas etapas.

**Rota da API:** `PUT /api/stages/batch/edit`

```go
func (s *StagesService) BatchReplace(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do estágio alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da etapa. |
| `items.Description` | `*string` | Não | Descrição do estágio. |
| `items.Weight` | `*int` | Não | Peso numérico de prioridade. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a etapa. |
| `items.Category` | `*int` | Não | ID da categoria do estágio. |

**Retorno:** `(BatchResult[Stage], *Response, error)`. BatchResult[Stage] após PUT.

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
weight := 30
res, _, err := client.Stages.BatchReplace(ctx, []mautic.StageInput{{ID: &id, Weight: &weight}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Stages.BatchUpdate

Altera parcialmente múltiplos estágios via PATCH.

**Quando usar:** Reordene pesos de várias etapas sem apagar descrições.

**Rota da API:** `PATCH /api/stages/batch/edit`

```go
func (s *StagesService) BatchUpdate(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do estágio alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da etapa. |
| `items.Description` | `*string` | Não | Descrição do estágio. |
| `items.Weight` | `*int` | Não | Peso numérico de prioridade. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a etapa. |
| `items.Category` | `*int` | Não | ID da categoria do estágio. |

**Retorno:** `(BatchResult[Stage], *Response, error)`. BatchResult[Stage] modificado.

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
pub := true
res, _, err := client.Stages.BatchUpdate(ctx, []mautic.StageInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Stages.Create

Cria um novo estágio de ciclo de vida com nome e peso numérico.

**Quando usar:** Adicione uma etapa intermediária ao funil de contatos.

**Rota da API:** `POST /api/stages/new`

```go
func (s *StagesService) Create(ctx context.Context, in StageInput) (Stage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do estágio alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da etapa. |
| `in.Description` | `*string` | Não | Descrição do estágio. |
| `in.Weight` | `*int` | Não | Peso numérico de prioridade. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a etapa. |
| `in.Category` | `*int` | Não | ID da categoria do estágio. |

**Retorno:** `(Stage, *Response, error)`. Stage criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do estágio. |
| `Name` | `string` | Nome exibido da etapa. |
| `Description` | `string` | Critério de entrada nesta etapa. |
| `Weight` | `FlexInt` | Peso numérico que define prioridade entre estágios. |
| `IsPublished` | `bool` | Indica se o estágio está ativo. |
| `Category` | `*CategorySummary` | Categoria do estágio, se definida. |
| `DateAdded` | `Timestamp` | Data de criação do estágio. |
| `DateModified` | `Timestamp` | Data da última edição do estágio. |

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
n := "Oportunidade"
weight := 40
st, _, err := client.Stages.Create(ctx, mautic.StageInput{Name: &n, Weight: &weight})
if err != nil {
	return err
}
fmt.Println(st.ID)
```

### Stages.Delete

Remove permanentemente um estágio pelo ID.

**Quando usar:** Apague uma etapa que não é mais utilizada.

**Rota da API:** `DELETE /api/stages/{id}/delete`

```go
func (s *StagesService) Delete(ctx context.Context, id int) (Stage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do estágio. |

**Retorno:** `(Stage, *Response, error)`. Stage removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do estágio. |
| `Name` | `string` | Nome exibido da etapa. |
| `Description` | `string` | Critério de entrada nesta etapa. |
| `Weight` | `FlexInt` | Peso numérico que define prioridade entre estágios. |
| `IsPublished` | `bool` | Indica se o estágio está ativo. |
| `Category` | `*CategorySummary` | Categoria do estágio, se definida. |
| `DateAdded` | `Timestamp` | Data de criação do estágio. |
| `DateModified` | `Timestamp` | Data da última edição do estágio. |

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
st, _, err := client.Stages.Delete(ctx, 3)
if err != nil {
	return err
}
fmt.Println(st.Name)
```

### Stages.Get

Consulta nome, peso e status de publicação de um estágio.

**Quando usar:** Verifique a prioridade numérica de uma etapa específica.

**Rota da API:** `GET /api/stages/{id}`

```go
func (s *StagesService) Get(ctx context.Context, id int) (Stage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do estágio. |

**Retorno:** `(Stage, *Response, error)`. Stage encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do estágio. |
| `Name` | `string` | Nome exibido da etapa. |
| `Description` | `string` | Critério de entrada nesta etapa. |
| `Weight` | `FlexInt` | Peso numérico que define prioridade entre estágios. |
| `IsPublished` | `bool` | Indica se o estágio está ativo. |
| `Category` | `*CategorySummary` | Categoria do estágio, se definida. |
| `DateAdded` | `Timestamp` | Data de criação do estágio. |
| `DateModified` | `Timestamp` | Data da última edição do estágio. |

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
st, _, err := client.Stages.Get(ctx, 3)
if err != nil {
	return err
}
fmt.Println(st.Name, st.Weight)
```

### Stages.List

Lista uma página de estágios configurados no Mautic.

**Quando usar:** Consulte etapas do funil com controle de página.

**Rota da API:** `GET /api/stages`

```go
func (s *StagesService) List(ctx context.Context, opts ListOptions) (Page[Stage], *Response, error)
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

**Retorno:** `(Page[Stage], *Response, error)`. Page[Stage] da consulta.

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
page, _, err := client.Stages.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Stages.RemoveContact

Retira um contato de um estágio específico.

**Quando usar:** Limpe o estágio de um lead que regrediu ou foi desqualificado.

**Rota da API:** `POST /api/stages/{id}/contact/{contactID}/remove`

```go
func (s *StagesService) RemoveContact(ctx context.Context, id, contactID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do estágio. |
| `contactID` | `int` | Sim | ID do contato a remover do estágio. |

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
res, _, err := client.Stages.RemoveContact(ctx, 3, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Stages.Replace

Sobrescreve integralmente um estágio via PUT.

**Quando usar:** Substitua nome, descrição e peso de uma etapa de uma vez.

**Rota da API:** `PUT /api/stages/{id}/edit`

```go
func (s *StagesService) Replace(ctx context.Context, id int, in StageInput) (Stage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do estágio. |
| `in.ID` | `*int` | Não | ID do estágio alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da etapa. |
| `in.Description` | `*string` | Não | Descrição do estágio. |
| `in.Weight` | `*int` | Não | Peso numérico de prioridade. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a etapa. |
| `in.Category` | `*int` | Não | ID da categoria do estágio. |

**Retorno:** `(Stage, *Response, error)`. Stage gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do estágio. |
| `Name` | `string` | Nome exibido da etapa. |
| `Description` | `string` | Critério de entrada nesta etapa. |
| `Weight` | `FlexInt` | Peso numérico que define prioridade entre estágios. |
| `IsPublished` | `bool` | Indica se o estágio está ativo. |
| `Category` | `*CategorySummary` | Categoria do estágio, se definida. |
| `DateAdded` | `Timestamp` | Data de criação do estágio. |
| `DateModified` | `Timestamp` | Data da última edição do estágio. |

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
n := "Cliente Ativo"
weight := 100
st, _, err := client.Stages.Replace(ctx, 3, mautic.StageInput{Name: &n, Weight: &weight})
if err != nil {
	return err
}
fmt.Println(st.Name)
```

### Stages.Update

Edita parcialmente nome ou peso de um estágio via PATCH.

**Quando usar:** Reajuste o peso de prioridade mantendo descrição e categoria.

**Rota da API:** `PATCH /api/stages/{id}/edit`

```go
func (s *StagesService) Update(ctx context.Context, id int, in StageInput) (Stage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do estágio. |
| `in.ID` | `*int` | Não | ID do estágio alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da etapa. |
| `in.Description` | `*string` | Não | Descrição do estágio. |
| `in.Weight` | `*int` | Não | Peso numérico de prioridade. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a etapa. |
| `in.Category` | `*int` | Não | ID da categoria do estágio. |

**Retorno:** `(Stage, *Response, error)`. Stage atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do estágio. |
| `Name` | `string` | Nome exibido da etapa. |
| `Description` | `string` | Critério de entrada nesta etapa. |
| `Weight` | `FlexInt` | Peso numérico que define prioridade entre estágios. |
| `IsPublished` | `bool` | Indica se o estágio está ativo. |
| `Category` | `*CategorySummary` | Categoria do estágio, se definida. |
| `DateAdded` | `Timestamp` | Data de criação do estágio. |
| `DateModified` | `Timestamp` | Data da última edição do estágio. |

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
weight := 50
st, _, err := client.Stages.Update(ctx, 3, mautic.StageInput{Weight: &weight})
if err != nil {
	return err
}
fmt.Println(st.Weight)
```

