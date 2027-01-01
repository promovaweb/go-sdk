# SMSes (Mautic SDK para Go)

Templates de SMS e envio real de SMS para contatos individuais.

### SMSes.All

Percorre todos os templates de SMS cadastrados na instância Mautic.

**Quando usar:** Audite todas as mensagens de texto prontas para envio sem paginar manualmente.

**Rota da API:** Iterador Go que pagina SMSes.List automaticamente.

```go
func (s *SMSesService) All(ctx context.Context, opts ListOptions) iter.Seq2[SMS, error]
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

**Retorno:** `iter.Seq2[SMS, error]`. iter.Seq2[SMS, error] entregando cada SMS.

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
for sms, err := range client.SMSes.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(sms.ID, sms.Name)
}
```

### SMSes.BatchCreate

Cadastra vários modelos de SMS em uma única chamada.

**Quando usar:** Suba em lote avisos curtos para réguas de cobrança ou confirmação.

**Rota da API:** `POST /api/smses/batch/new`

```go
func (s *SMSesService) BatchCreate(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do SMS alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do SMS. |
| `items.Description` | `*string` | Não | Observação interna sobre a mensagem. |
| `items.Message` | `*string` | Não | Conteúdo textual disparado por SMS. |
| `items.SMSType` | `*string` | Não | Define "template" ou "list". |
| `items.Language` | `*string` | Não | Código de idioma. |
| `items.IsPublished` | `*bool` | Não | Libera ou bloqueia o uso do SMS. |
| `items.Category` | `*int` | Não | ID da categoria do SMS. |

**Retorno:** `(BatchResult[SMS], *Response, error)`. BatchResult[SMS] com os SMS salvos.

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
n := "Lembrete Consulta"
m := "Sua sessão começa em 1 hora."
res, _, err := client.SMSes.BatchCreate(ctx, []mautic.SMSInput{{Name: &n, Message: &m}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### SMSes.BatchDelete

Apaga definitivamente os modelos de SMS listados em ids.

**Quando usar:** Remova em lote SMS de campanhas encerradas.

**Rota da API:** `DELETE /api/smses/batch/delete`

```go
func (s *SMSesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[SMS], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos SMS a apagar. |

**Retorno:** `(BatchResult[SMS], *Response, error)`. BatchResult[SMS] confirmando a exclusão.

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
res, _, err := client.SMSes.BatchDelete(ctx, []int{17, 18})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### SMSes.BatchReplace

Substitui integralmente vários modelos de SMS via PUT.

**Quando usar:** Reenvie nome, texto e idioma completos de múltiplos SMS.

**Rota da API:** `PUT /api/smses/batch/edit`

```go
func (s *SMSesService) BatchReplace(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do SMS alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do SMS. |
| `items.Description` | `*string` | Não | Observação interna sobre a mensagem. |
| `items.Message` | `*string` | Não | Conteúdo textual disparado por SMS. |
| `items.SMSType` | `*string` | Não | Define "template" ou "list". |
| `items.Language` | `*string` | Não | Código de idioma. |
| `items.IsPublished` | `*bool` | Não | Libera ou bloqueia o uso do SMS. |
| `items.Category` | `*int` | Não | ID da categoria do SMS. |

**Retorno:** `(BatchResult[SMS], *Response, error)`. BatchResult[SMS] após PUT.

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
id := 17
m := "Novo texto do aviso."
res, _, err := client.SMSes.BatchReplace(ctx, []mautic.SMSInput{{ID: &id, Message: &m}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### SMSes.BatchUpdate

Atualiza parcialmente múltiplos modelos de SMS via PATCH.

**Quando usar:** Ajuste publicação ou texto de vários templates em lote.

**Rota da API:** `PATCH /api/smses/batch/edit`

```go
func (s *SMSesService) BatchUpdate(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do SMS alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do SMS. |
| `items.Description` | `*string` | Não | Observação interna sobre a mensagem. |
| `items.Message` | `*string` | Não | Conteúdo textual disparado por SMS. |
| `items.SMSType` | `*string` | Não | Define "template" ou "list". |
| `items.Language` | `*string` | Não | Código de idioma. |
| `items.IsPublished` | `*bool` | Não | Libera ou bloqueia o uso do SMS. |
| `items.Category` | `*int` | Não | ID da categoria do SMS. |

**Retorno:** `(BatchResult[SMS], *Response, error)`. BatchResult[SMS] modificado.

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
id := 17
pub := true
res, _, err := client.SMSes.BatchUpdate(ctx, []mautic.SMSInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### SMSes.Create

Cria um novo template de mensagem SMS no Mautic.

**Quando usar:** Cadastre um texto SMS antes de vinculá-lo a uma campanha ou disparar via SendToContact.

**Rota da API:** `POST /api/smses/new`

```go
func (s *SMSesService) Create(ctx context.Context, in SMSInput) (SMS, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do SMS alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do SMS. |
| `in.Description` | `*string` | Não | Observação interna sobre a mensagem. |
| `in.Message` | `*string` | Não | Conteúdo textual disparado por SMS. |
| `in.SMSType` | `*string` | Não | Define "template" ou "list". |
| `in.Language` | `*string` | Não | Código de idioma. |
| `in.IsPublished` | `*bool` | Não | Libera ou bloqueia o uso do SMS. |
| `in.Category` | `*int` | Não | ID da categoria do SMS. |

**Retorno:** `(SMS, *Response, error)`. SMS criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do SMS. |
| `Name` | `string` | Nome interno do modelo de SMS. |
| `Description` | `string` | Contexto de uso do SMS. |
| `Message` | `string` | Texto efetivamente enviado ao celular do contato. |
| `SMSType` | `string` | Modalidade "template" ou "list". |
| `Language` | `string` | Idioma do texto. |
| `IsPublished` | `bool` | Indica se o SMS está liberado para envio. |
| `SentCount` | `FlexInt` | Total de envios contabilizados. |
| `Category` | `*CategorySummary` | Categoria do SMS, se houver. |
| `DateAdded` | `Timestamp` | Data de cadastro do modelo. |
| `DateModified` | `Timestamp` | Data da última modificação do modelo. |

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
n := "Código Verificação"
m := "Seu código de acesso chegou."
sms, _, err := client.SMSes.Create(ctx, mautic.SMSInput{Name: &n, Message: &m})
if err != nil {
	return err
}
fmt.Println(sms.ID)
```

### SMSes.Delete

Exclui permanentemente um template de SMS pelo ID.

**Quando usar:** Apague um SMS que não será mais disparado.

**Rota da API:** `DELETE /api/smses/{id}/delete`

```go
func (s *SMSesService) Delete(ctx context.Context, id int) (SMS, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do SMS. |

**Retorno:** `(SMS, *Response, error)`. SMS removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do SMS. |
| `Name` | `string` | Nome interno do modelo de SMS. |
| `Description` | `string` | Contexto de uso do SMS. |
| `Message` | `string` | Texto efetivamente enviado ao celular do contato. |
| `SMSType` | `string` | Modalidade "template" ou "list". |
| `Language` | `string` | Idioma do texto. |
| `IsPublished` | `bool` | Indica se o SMS está liberado para envio. |
| `SentCount` | `FlexInt` | Total de envios contabilizados. |
| `Category` | `*CategorySummary` | Categoria do SMS, se houver. |
| `DateAdded` | `Timestamp` | Data de cadastro do modelo. |
| `DateModified` | `Timestamp` | Data da última modificação do modelo. |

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
sms, _, err := client.SMSes.Delete(ctx, 17)
if err != nil {
	return err
}
fmt.Println(sms.Name)
```

### SMSes.Get

Consulta texto, tipo, idioma e contador SentCount de um modelo de SMS.

**Quando usar:** Revise o conteúdo exato e a contagem de envios de um SMS.

**Rota da API:** `GET /api/smses/{id}`

```go
func (s *SMSesService) Get(ctx context.Context, id int) (SMS, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do SMS. |

**Retorno:** `(SMS, *Response, error)`. SMS encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do SMS. |
| `Name` | `string` | Nome interno do modelo de SMS. |
| `Description` | `string` | Contexto de uso do SMS. |
| `Message` | `string` | Texto efetivamente enviado ao celular do contato. |
| `SMSType` | `string` | Modalidade "template" ou "list". |
| `Language` | `string` | Idioma do texto. |
| `IsPublished` | `bool` | Indica se o SMS está liberado para envio. |
| `SentCount` | `FlexInt` | Total de envios contabilizados. |
| `Category` | `*CategorySummary` | Categoria do SMS, se houver. |
| `DateAdded` | `Timestamp` | Data de cadastro do modelo. |
| `DateModified` | `Timestamp` | Data da última modificação do modelo. |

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
sms, _, err := client.SMSes.Get(ctx, 17)
if err != nil {
	return err
}
fmt.Println(sms.Name, sms.SentCount)
```

### SMSes.List

Lista uma página de templates de SMS cadastrados.

**Quando usar:** Consulte modelos de SMS com pesquisa e paginação manual.

**Rota da API:** `GET /api/smses`

```go
func (s *SMSesService) List(ctx context.Context, opts ListOptions) (Page[SMS], *Response, error)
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

**Retorno:** `(Page[SMS], *Response, error)`. Page[SMS] da consulta.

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
page, _, err := client.SMSes.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### SMSes.Replace

Sobrescreve integralmente um modelo de SMS via PUT.

**Quando usar:** Substitua todo o texto e metadados de um SMS de uma só vez.

**Rota da API:** `PUT /api/smses/{id}/edit`

```go
func (s *SMSesService) Replace(ctx context.Context, id int, in SMSInput) (SMS, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do SMS. |
| `in.ID` | `*int` | Não | ID do SMS alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do SMS. |
| `in.Description` | `*string` | Não | Observação interna sobre a mensagem. |
| `in.Message` | `*string` | Não | Conteúdo textual disparado por SMS. |
| `in.SMSType` | `*string` | Não | Define "template" ou "list". |
| `in.Language` | `*string` | Não | Código de idioma. |
| `in.IsPublished` | `*bool` | Não | Libera ou bloqueia o uso do SMS. |
| `in.Category` | `*int` | Não | ID da categoria do SMS. |

**Retorno:** `(SMS, *Response, error)`. SMS gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do SMS. |
| `Name` | `string` | Nome interno do modelo de SMS. |
| `Description` | `string` | Contexto de uso do SMS. |
| `Message` | `string` | Texto efetivamente enviado ao celular do contato. |
| `SMSType` | `string` | Modalidade "template" ou "list". |
| `Language` | `string` | Idioma do texto. |
| `IsPublished` | `bool` | Indica se o SMS está liberado para envio. |
| `SentCount` | `FlexInt` | Total de envios contabilizados. |
| `Category` | `*CategorySummary` | Categoria do SMS, se houver. |
| `DateAdded` | `Timestamp` | Data de cadastro do modelo. |
| `DateModified` | `Timestamp` | Data da última modificação do modelo. |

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
n := "Aviso Atualizado"
m := "Confirme presença até amanhã."
sms, _, err := client.SMSes.Replace(ctx, 17, mautic.SMSInput{Name: &n, Message: &m})
if err != nil {
	return err
}
fmt.Println(sms.Message)
```

### SMSes.SendToContact

Envia um SMS real ao telefone de um contato (apesar de usar HTTP GET no Mautic, causa envio real e nunca repete nem segue redirecionamentos).

**Quando usar:** Dispare um SMS individual somente após confirmar que o contato possui telefone válido e não está em DNC.

**Rota da API:** `GET /api/smses/{id}/contact/{contactID}/send`

```go
func (s *SMSesService) SendToContact(ctx context.Context, id, contactID int) (SMSSendResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do modelo de SMS. |
| `contactID` | `int` | Sim | ID do contato destinatário. |

**Retorno:** `(SMSSendResponse, *Response, error)`. SMSSendResponse com status do provedor de SMS.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o provedor aceitou o disparo. |
| `Status` | `string` | Mensagem de status devolvida pelo provedor de SMS. |
| `Result` | `json.RawMessage` | Detalhes brutos em JSON retornados pelo gateway. |

**Erros para tratar:**

- `ErrAcceptedWriteResponse`: O Mautic aceitou o disparo do SMS com HTTP 2xx, mas a resposta veio ilegível. Verifique a entrega antes de tentar de novo.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.SMSes.SendToContact(ctx, 17, 101)
if err != nil {
	return err
}
fmt.Println(res.Success, res.Status)
```

### SMSes.Update

Edita parcialmente texto, idioma ou publicação de um modelo de SMS via PATCH.

**Quando usar:** Ajuste a redação do SMS preservando categoria e tipo.

**Rota da API:** `PATCH /api/smses/{id}/edit`

```go
func (s *SMSesService) Update(ctx context.Context, id int, in SMSInput) (SMS, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do SMS. |
| `in.ID` | `*int` | Não | ID do SMS alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do SMS. |
| `in.Description` | `*string` | Não | Observação interna sobre a mensagem. |
| `in.Message` | `*string` | Não | Conteúdo textual disparado por SMS. |
| `in.SMSType` | `*string` | Não | Define "template" ou "list". |
| `in.Language` | `*string` | Não | Código de idioma. |
| `in.IsPublished` | `*bool` | Não | Libera ou bloqueia o uso do SMS. |
| `in.Category` | `*int` | Não | ID da categoria do SMS. |

**Retorno:** `(SMS, *Response, error)`. SMS atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do SMS. |
| `Name` | `string` | Nome interno do modelo de SMS. |
| `Description` | `string` | Contexto de uso do SMS. |
| `Message` | `string` | Texto efetivamente enviado ao celular do contato. |
| `SMSType` | `string` | Modalidade "template" ou "list". |
| `Language` | `string` | Idioma do texto. |
| `IsPublished` | `bool` | Indica se o SMS está liberado para envio. |
| `SentCount` | `FlexInt` | Total de envios contabilizados. |
| `Category` | `*CategorySummary` | Categoria do SMS, se houver. |
| `DateAdded` | `Timestamp` | Data de cadastro do modelo. |
| `DateModified` | `Timestamp` | Data da última modificação do modelo. |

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
m := "Lembrete: evento hoje às 19h."
sms, _, err := client.SMSes.Update(ctx, 17, mautic.SMSInput{Message: &m})
if err != nil {
	return err
}
fmt.Println(sms.ID)
```

