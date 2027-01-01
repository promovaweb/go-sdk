# Notes (Mautic SDK para Go)

Anotações internas (geral, ligação, reunião ou e-mail) vinculadas a contatos.

### Notes.All

Percorre todas as anotações internas registradas em contatos da instância.

**Quando usar:** Exporte o histórico global de ligações, reuniões e notas comerciais.

**Rota da API:** Iterador Go que pagina Notes.List automaticamente.

```go
func (s *NotesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Note, error]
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

**Retorno:** `iter.Seq2[Note, error]`. iter.Seq2[Note, error] emitindo cada anotação.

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
for note, err := range client.Notes.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(note.ID, note.Type)
}
```

### Notes.BatchCreate

Registra várias anotações vinculadas a contatos em uma única chamada.

**Quando usar:** Importe histórico de atendimentos de um CRM ou helpdesk em lote.

**Rota da API:** `POST /api/notes/batch/new`

```go
func (s *NotesService) BatchCreate(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da nota alvo em lotes. |
| `items.Lead` | `*int` | Não | ID do contato dono da anotação. |
| `items.Type` | `*string` | Não | Tipo da nota ("general", "email", "call" ou "meeting"). |
| `items.Text` | `*string` | Não | Corpo textual da anotação. |
| `items.DateTime` | `*string` | Não | Data e hora do acontecimento em texto. |

**Retorno:** `(BatchResult[Note], *Response, error)`. BatchResult[Note] com as notas salvas.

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
lead := 101
tp := "call"
txt := "Ligação de descoberta concluída."
res, _, err := client.Notes.BatchCreate(ctx, []mautic.NoteInput{{Lead: &lead, Type: &tp, Text: &txt}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notes.BatchDelete

Apaga definitivamente as anotações indicadas em ids.

**Quando usar:** Limpe notas duplicadas ou de teste em lote.

**Rota da API:** `DELETE /api/notes/batch/delete`

```go
func (s *NotesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Note], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das notas a excluir. |

**Retorno:** `(BatchResult[Note], *Response, error)`. BatchResult[Note] confirmando as remoções.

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
res, _, err := client.Notes.BatchDelete(ctx, []int{80, 81})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notes.BatchReplace

Substitui integralmente várias anotações via PUT.

**Quando usar:** Reenvie tipo, texto e data completos de múltiplas notas.

**Rota da API:** `PUT /api/notes/batch/edit`

```go
func (s *NotesService) BatchReplace(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da nota alvo em lotes. |
| `items.Lead` | `*int` | Não | ID do contato dono da anotação. |
| `items.Type` | `*string` | Não | Tipo da nota ("general", "email", "call" ou "meeting"). |
| `items.Text` | `*string` | Não | Corpo textual da anotação. |
| `items.DateTime` | `*string` | Não | Data e hora do acontecimento em texto. |

**Retorno:** `(BatchResult[Note], *Response, error)`. BatchResult[Note] após PUT.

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
id := 80
txt := "Resumo revisado da reunião."
res, _, err := client.Notes.BatchReplace(ctx, []mautic.NoteInput{{ID: &id, Text: &txt}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notes.BatchUpdate

Edita parcialmente múltiplas anotações via PATCH.

**Quando usar:** Corrija o texto ou o tipo de várias notas sem sobrescrever o contato vinculado.

**Rota da API:** `PATCH /api/notes/batch/edit`

```go
func (s *NotesService) BatchUpdate(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da nota alvo em lotes. |
| `items.Lead` | `*int` | Não | ID do contato dono da anotação. |
| `items.Type` | `*string` | Não | Tipo da nota ("general", "email", "call" ou "meeting"). |
| `items.Text` | `*string` | Não | Corpo textual da anotação. |
| `items.DateTime` | `*string` | Não | Data e hora do acontecimento em texto. |

**Retorno:** `(BatchResult[Note], *Response, error)`. BatchResult[Note] atualizado.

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
id := 80
tp := "meeting"
res, _, err := client.Notes.BatchUpdate(ctx, []mautic.NoteInput{{ID: &id, Type: &tp}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notes.Create

Adiciona uma anotação (general, email, call ou meeting) ao histórico de um contato.

**Quando usar:** Registre resumos de ligação ou atendimento no perfil do lead.

**Rota da API:** `POST /api/notes/new`

```go
func (s *NotesService) Create(ctx context.Context, in NoteInput) (Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da nota alvo em lotes. |
| `in.Lead` | `*int` | Não | ID do contato dono da anotação. |
| `in.Type` | `*string` | Não | Tipo da nota ("general", "email", "call" ou "meeting"). |
| `in.Text` | `*string` | Não | Corpo textual da anotação. |
| `in.DateTime` | `*string` | Não | Data e hora do acontecimento em texto. |

**Retorno:** `(Note, *Response, error)`. Note criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da anotação. |
| `Lead` | `*ContactSummary` | Resumo do contato ao qual a nota pertence. |
| `Type` | `string` | Categoria da anotação ("general", "email", "call" ou "meeting"). |
| `Text` | `string` | Conteúdo textual da anotação. |
| `DateTime` | `Timestamp` | Data e hora do evento registrado na nota. |
| `DateAdded` | `Timestamp` | Data em que a nota foi salva. |
| `DateModified` | `Timestamp` | Data da última edição da nota. |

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
lead := 101
tp := "meeting"
txt := "Apresentação da proposta comercial."
note, _, err := client.Notes.Create(ctx, mautic.NoteInput{Lead: &lead, Type: &tp, Text: &txt})
if err != nil {
	return err
}
fmt.Println(note.ID)
```

### Notes.Delete

Exclui permanentemente uma anotação pelo ID.

**Quando usar:** Apague uma nota lançada por engano no histórico do contato.

**Rota da API:** `DELETE /api/notes/{id}/delete`

```go
func (s *NotesService) Delete(ctx context.Context, id int) (Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da nota a apagar. |

**Retorno:** `(Note, *Response, error)`. Note removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da anotação. |
| `Lead` | `*ContactSummary` | Resumo do contato ao qual a nota pertence. |
| `Type` | `string` | Categoria da anotação ("general", "email", "call" ou "meeting"). |
| `Text` | `string` | Conteúdo textual da anotação. |
| `DateTime` | `Timestamp` | Data e hora do evento registrado na nota. |
| `DateAdded` | `Timestamp` | Data em que a nota foi salva. |
| `DateModified` | `Timestamp` | Data da última edição da nota. |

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
note, _, err := client.Notes.Delete(ctx, 80)
if err != nil {
	return err
}
fmt.Println(note.ID)
```

### Notes.Get

Busca conteúdo, tipo, data e contato associado de uma anotação.

**Quando usar:** Leia os detalhes completos de uma nota específica.

**Rota da API:** `GET /api/notes/{id}`

```go
func (s *NotesService) Get(ctx context.Context, id int) (Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da nota. |

**Retorno:** `(Note, *Response, error)`. Note encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da anotação. |
| `Lead` | `*ContactSummary` | Resumo do contato ao qual a nota pertence. |
| `Type` | `string` | Categoria da anotação ("general", "email", "call" ou "meeting"). |
| `Text` | `string` | Conteúdo textual da anotação. |
| `DateTime` | `Timestamp` | Data e hora do evento registrado na nota. |
| `DateAdded` | `Timestamp` | Data em que a nota foi salva. |
| `DateModified` | `Timestamp` | Data da última edição da nota. |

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
note, _, err := client.Notes.Get(ctx, 80)
if err != nil {
	return err
}
fmt.Println(note.Type, note.Text)
```

### Notes.List

Lista uma página de anotações registradas na instância.

**Quando usar:** Consulte notas recentes com filtro textual e paginação manual.

**Rota da API:** `GET /api/notes`

```go
func (s *NotesService) List(ctx context.Context, opts ListOptions) (Page[Note], *Response, error)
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

**Retorno:** `(Page[Note], *Response, error)`. Page[Note] da consulta.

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
page, _, err := client.Notes.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Notes.Replace

Sobrescreve integralmente uma anotação via PUT.

**Quando usar:** Substitua todo o texto, tipo e data da nota de uma vez.

**Rota da API:** `PUT /api/notes/{id}/edit`

```go
func (s *NotesService) Replace(ctx context.Context, id int, in NoteInput) (Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da nota. |
| `in.ID` | `*int` | Não | ID da nota alvo em lotes. |
| `in.Lead` | `*int` | Não | ID do contato dono da anotação. |
| `in.Type` | `*string` | Não | Tipo da nota ("general", "email", "call" ou "meeting"). |
| `in.Text` | `*string` | Não | Corpo textual da anotação. |
| `in.DateTime` | `*string` | Não | Data e hora do acontecimento em texto. |

**Retorno:** `(Note, *Response, error)`. Note gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da anotação. |
| `Lead` | `*ContactSummary` | Resumo do contato ao qual a nota pertence. |
| `Type` | `string` | Categoria da anotação ("general", "email", "call" ou "meeting"). |
| `Text` | `string` | Conteúdo textual da anotação. |
| `DateTime` | `Timestamp` | Data e hora do evento registrado na nota. |
| `DateAdded` | `Timestamp` | Data em que a nota foi salva. |
| `DateModified` | `Timestamp` | Data da última edição da nota. |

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
txt := "Ata completa da reunião."
note, _, err := client.Notes.Replace(ctx, 80, mautic.NoteInput{Text: &txt})
if err != nil {
	return err
}
fmt.Println(note.Text)
```

### Notes.Update

Altera parcialmente o texto ou tipo de uma anotação via PATCH.

**Quando usar:** Corrija um detalhe da nota preservando vínculo e data originais.

**Rota da API:** `PATCH /api/notes/{id}/edit`

```go
func (s *NotesService) Update(ctx context.Context, id int, in NoteInput) (Note, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da nota. |
| `in.ID` | `*int` | Não | ID da nota alvo em lotes. |
| `in.Lead` | `*int` | Não | ID do contato dono da anotação. |
| `in.Type` | `*string` | Não | Tipo da nota ("general", "email", "call" ou "meeting"). |
| `in.Text` | `*string` | Não | Corpo textual da anotação. |
| `in.DateTime` | `*string` | Não | Data e hora do acontecimento em texto. |

**Retorno:** `(Note, *Response, error)`. Note atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da anotação. |
| `Lead` | `*ContactSummary` | Resumo do contato ao qual a nota pertence. |
| `Type` | `string` | Categoria da anotação ("general", "email", "call" ou "meeting"). |
| `Text` | `string` | Conteúdo textual da anotação. |
| `DateTime` | `Timestamp` | Data e hora do evento registrado na nota. |
| `DateAdded` | `Timestamp` | Data em que a nota foi salva. |
| `DateModified` | `Timestamp` | Data da última edição da nota. |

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
txt := "Proposta aprovada pelo cliente."
note, _, err := client.Notes.Update(ctx, 80, mautic.NoteInput{Text: &txt})
if err != nil {
	return err
}
fmt.Println(note.ID)
```

