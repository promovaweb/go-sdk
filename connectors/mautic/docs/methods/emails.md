# Emails (Mautic SDK para Go)

Templates transacionais, e-mails de segmento, registro de respostas e disparos reais para contatos ou listas.

### Emails.All

Percorre todos os templates e e-mails de segmento existentes no Mautic.

**Quando usar:** Sincronize a biblioteca de peças de e-mail ou audite assuntos e remetentes.

**Rota da API:** Iterador Go que pagina Emails.List automaticamente.

```go
func (s *EmailsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Email, error]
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

**Retorno:** `iter.Seq2[Email, error]`. Sequência iter.Seq2[Email, error] entregando cada e-mail.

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
for em, err := range client.Emails.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(em.ID, em.Subject)
}
```

### Emails.BatchCreate

Cadastra vários modelos de e-mail em uma única chamada ao servidor.

**Quando usar:** Suba uma régua completa de nutrição de uma só vez.

**Rota da API:** `POST /api/emails/batch/new`

```go
func (s *EmailsService) BatchCreate(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do e-mail alvo em lotes de edição. |
| `items.Name` | `*string` | Não | Nome interno da peça. |
| `items.Subject` | `*string` | Não | Assunto exibido na caixa de entrada. |
| `items.FromAddress` | `*string` | Não | E-mail remetente configurado. |
| `items.FromName` | `*string` | Não | Nome do remetente. |
| `items.ReplyToAddress` | `*string` | Não | Endereço de resposta opcional. |
| `items.CustomHTML` | `*string` | Não | Conteúdo HTML do corpo do e-mail. |
| `items.PlainText` | `*string` | Não | Conteúdo em texto puro do e-mail. |
| `items.EmailType` | `*string` | Não | Define "template" ou "list". |
| `items.Language` | `*string` | Não | Idioma da peça (ex.: "pt_BR"). |
| `items.IsPublished` | `*bool` | Não | Publica ou despublica a peça de e-mail. |
| `items.PublishUp` | `*string` | Não | Início agendado de publicação em texto. |
| `items.PublishDown` | `*string` | Não | Fim agendado de publicação em texto. |
| `items.Lists` | `[]int` | Não | IDs dos segmentos destinatários em e-mails "list". |
| `items.Category` | `*int` | Não | ID da categoria organizacional do e-mail. |

**Retorno:** `(BatchResult[Email], *Response, error)`. BatchResult[Email] com os e-mails criados.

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
n := "Dia 1"
s := "Bem-vindo"
res, _, err := client.Emails.BatchCreate(ctx, []mautic.EmailInput{{Name: &n, Subject: &s}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Emails.BatchDelete

Exclui definitivamente os e-mails listados em ids.

**Quando usar:** Remova rascunhos antigos ou campanhas de e-mail encerradas em lote.

**Rota da API:** `DELETE /api/emails/batch/delete`

```go
func (s *EmailsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Email], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos e-mails a apagar. |

**Retorno:** `(BatchResult[Email], *Response, error)`. BatchResult[Email] confirmando os itens removidos.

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
res, _, err := client.Emails.BatchDelete(ctx, []int{12, 13})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Emails.BatchReplace

Substitui inteiramente vários e-mails via PUT (campos omitidos são apagados).

**Quando usar:** Reenvie o HTML completo e metadados de vários templates simultaneamente.

**Rota da API:** `PUT /api/emails/batch/edit`

```go
func (s *EmailsService) BatchReplace(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do e-mail alvo em lotes de edição. |
| `items.Name` | `*string` | Não | Nome interno da peça. |
| `items.Subject` | `*string` | Não | Assunto exibido na caixa de entrada. |
| `items.FromAddress` | `*string` | Não | E-mail remetente configurado. |
| `items.FromName` | `*string` | Não | Nome do remetente. |
| `items.ReplyToAddress` | `*string` | Não | Endereço de resposta opcional. |
| `items.CustomHTML` | `*string` | Não | Conteúdo HTML do corpo do e-mail. |
| `items.PlainText` | `*string` | Não | Conteúdo em texto puro do e-mail. |
| `items.EmailType` | `*string` | Não | Define "template" ou "list". |
| `items.Language` | `*string` | Não | Idioma da peça (ex.: "pt_BR"). |
| `items.IsPublished` | `*bool` | Não | Publica ou despublica a peça de e-mail. |
| `items.PublishUp` | `*string` | Não | Início agendado de publicação em texto. |
| `items.PublishDown` | `*string` | Não | Fim agendado de publicação em texto. |
| `items.Lists` | `[]int` | Não | IDs dos segmentos destinatários em e-mails "list". |
| `items.Category` | `*int` | Não | ID da categoria organizacional do e-mail. |

**Retorno:** `(BatchResult[Email], *Response, error)`. BatchResult[Email] após o PUT.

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
id := 12
s := "Novo Assunto"
res, _, err := client.Emails.BatchReplace(ctx, []mautic.EmailInput{{ID: &id, Subject: &s}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Emails.BatchUpdate

Atualiza parcialmente múltiplos e-mails via PATCH mantendo HTML e segmentos não enviados.

**Quando usar:** Ajuste remetente, assunto ou publicação em lote.

**Rota da API:** `PATCH /api/emails/batch/edit`

```go
func (s *EmailsService) BatchUpdate(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do e-mail alvo em lotes de edição. |
| `items.Name` | `*string` | Não | Nome interno da peça. |
| `items.Subject` | `*string` | Não | Assunto exibido na caixa de entrada. |
| `items.FromAddress` | `*string` | Não | E-mail remetente configurado. |
| `items.FromName` | `*string` | Não | Nome do remetente. |
| `items.ReplyToAddress` | `*string` | Não | Endereço de resposta opcional. |
| `items.CustomHTML` | `*string` | Não | Conteúdo HTML do corpo do e-mail. |
| `items.PlainText` | `*string` | Não | Conteúdo em texto puro do e-mail. |
| `items.EmailType` | `*string` | Não | Define "template" ou "list". |
| `items.Language` | `*string` | Não | Idioma da peça (ex.: "pt_BR"). |
| `items.IsPublished` | `*bool` | Não | Publica ou despublica a peça de e-mail. |
| `items.PublishUp` | `*string` | Não | Início agendado de publicação em texto. |
| `items.PublishDown` | `*string` | Não | Fim agendado de publicação em texto. |
| `items.Lists` | `[]int` | Não | IDs dos segmentos destinatários em e-mails "list". |
| `items.Category` | `*int` | Não | ID da categoria organizacional do e-mail. |

**Retorno:** `(BatchResult[Email], *Response, error)`. BatchResult[Email] com os e-mails modificados.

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
id := 12
pub := true
res, _, err := client.Emails.BatchUpdate(ctx, []mautic.EmailInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Emails.Create

Cria um novo template de e-mail ("template") ou e-mail de segmento ("list").

**Quando usar:** Cadastre uma mensagem transacional ou newsletter antes de enviá-la.

**Rota da API:** `POST /api/emails/new`

```go
func (s *EmailsService) Create(ctx context.Context, in EmailInput) (Email, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do e-mail alvo em lotes de edição. |
| `in.Name` | `*string` | Não | Nome interno da peça. |
| `in.Subject` | `*string` | Não | Assunto exibido na caixa de entrada. |
| `in.FromAddress` | `*string` | Não | E-mail remetente configurado. |
| `in.FromName` | `*string` | Não | Nome do remetente. |
| `in.ReplyToAddress` | `*string` | Não | Endereço de resposta opcional. |
| `in.CustomHTML` | `*string` | Não | Conteúdo HTML do corpo do e-mail. |
| `in.PlainText` | `*string` | Não | Conteúdo em texto puro do e-mail. |
| `in.EmailType` | `*string` | Não | Define "template" ou "list". |
| `in.Language` | `*string` | Não | Idioma da peça (ex.: "pt_BR"). |
| `in.IsPublished` | `*bool` | Não | Publica ou despublica a peça de e-mail. |
| `in.PublishUp` | `*string` | Não | Início agendado de publicação em texto. |
| `in.PublishDown` | `*string` | Não | Fim agendado de publicação em texto. |
| `in.Lists` | `[]int` | Não | IDs dos segmentos destinatários em e-mails "list". |
| `in.Category` | `*int` | Não | ID da categoria organizacional do e-mail. |

**Retorno:** `(Email, *Response, error)`. Email salvo com ID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do e-mail. |
| `Name` | `string` | Nome interno da peça no painel do Mautic. |
| `Subject` | `string` | Linha de assunto entregue ao destinatário. |
| `FromAddress` | `string` | Endereço de e-mail exibido como remetente. |
| `FromName` | `string` | Nome de exibição do remetente. |
| `ReplyToAddress` | `string` | Endereço configurado para receber respostas. |
| `CustomHTML` | `string` | Corpo HTML completo da mensagem. |
| `PlainText` | `string` | Versão em texto puro alternativa ao HTML. |
| `EmailType` | `string` | Modalidade da peça: "template" (transacional/campanha) ou "list" (broadcast). |
| `Language` | `string` | Código de idioma da mensagem (por exemplo, "pt_BR"). |
| `IsPublished` | `bool` | Indica se o e-mail pode ser disparado. |
| `PublishUp` | `Timestamp` | Agendamento de início de disponibilidade. |
| `PublishDown` | `Timestamp` | Agendamento de encerramento de disponibilidade. |
| `ReadCount` | `FlexInt` | Total de aberturas contabilizadas. |
| `SentCount` | `FlexInt` | Total de envios realizados. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos de destino vinculados a e-mails de broadcast. |
| `Category` | `*CategorySummary` | Categoria organizacional da peça, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da peça de e-mail. |
| `DateModified` | `Timestamp` | Data da última revisão da peça. |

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
n := "Boas-vindas"
s := "Sua conta está pronta"
et := "template"
em, _, err := client.Emails.Create(ctx, mautic.EmailInput{Name: &n, Subject: &s, EmailType: &et})
if err != nil {
	return err
}
fmt.Println(em.ID)
```

### Emails.Delete

Remove permanentemente um e-mail pelo ID.

**Quando usar:** Exclua um template ou broadcast que não será mais usado.

**Rota da API:** `DELETE /api/emails/{id}/delete`

```go
func (s *EmailsService) Delete(ctx context.Context, id int) (Email, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do e-mail a apagar. |

**Retorno:** `(Email, *Response, error)`. Email removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do e-mail. |
| `Name` | `string` | Nome interno da peça no painel do Mautic. |
| `Subject` | `string` | Linha de assunto entregue ao destinatário. |
| `FromAddress` | `string` | Endereço de e-mail exibido como remetente. |
| `FromName` | `string` | Nome de exibição do remetente. |
| `ReplyToAddress` | `string` | Endereço configurado para receber respostas. |
| `CustomHTML` | `string` | Corpo HTML completo da mensagem. |
| `PlainText` | `string` | Versão em texto puro alternativa ao HTML. |
| `EmailType` | `string` | Modalidade da peça: "template" (transacional/campanha) ou "list" (broadcast). |
| `Language` | `string` | Código de idioma da mensagem (por exemplo, "pt_BR"). |
| `IsPublished` | `bool` | Indica se o e-mail pode ser disparado. |
| `PublishUp` | `Timestamp` | Agendamento de início de disponibilidade. |
| `PublishDown` | `Timestamp` | Agendamento de encerramento de disponibilidade. |
| `ReadCount` | `FlexInt` | Total de aberturas contabilizadas. |
| `SentCount` | `FlexInt` | Total de envios realizados. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos de destino vinculados a e-mails de broadcast. |
| `Category` | `*CategorySummary` | Categoria organizacional da peça, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da peça de e-mail. |
| `DateModified` | `Timestamp` | Data da última revisão da peça. |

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
em, _, err := client.Emails.Delete(ctx, 12)
if err != nil {
	return err
}
fmt.Println(em.Subject)
```

### Emails.Get

Consulta assunto, HTML, texto puro, remetente e métricas de envio e leitura de um e-mail.

**Quando usar:** Inspecione o conteúdo ou os contadores SentCount e ReadCount de uma peça.

**Rota da API:** `GET /api/emails/{id}`

```go
func (s *EmailsService) Get(ctx context.Context, id int) (Email, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do e-mail. |

**Retorno:** `(Email, *Response, error)`. Email encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do e-mail. |
| `Name` | `string` | Nome interno da peça no painel do Mautic. |
| `Subject` | `string` | Linha de assunto entregue ao destinatário. |
| `FromAddress` | `string` | Endereço de e-mail exibido como remetente. |
| `FromName` | `string` | Nome de exibição do remetente. |
| `ReplyToAddress` | `string` | Endereço configurado para receber respostas. |
| `CustomHTML` | `string` | Corpo HTML completo da mensagem. |
| `PlainText` | `string` | Versão em texto puro alternativa ao HTML. |
| `EmailType` | `string` | Modalidade da peça: "template" (transacional/campanha) ou "list" (broadcast). |
| `Language` | `string` | Código de idioma da mensagem (por exemplo, "pt_BR"). |
| `IsPublished` | `bool` | Indica se o e-mail pode ser disparado. |
| `PublishUp` | `Timestamp` | Agendamento de início de disponibilidade. |
| `PublishDown` | `Timestamp` | Agendamento de encerramento de disponibilidade. |
| `ReadCount` | `FlexInt` | Total de aberturas contabilizadas. |
| `SentCount` | `FlexInt` | Total de envios realizados. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos de destino vinculados a e-mails de broadcast. |
| `Category` | `*CategorySummary` | Categoria organizacional da peça, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da peça de e-mail. |
| `DateModified` | `Timestamp` | Data da última revisão da peça. |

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
em, _, err := client.Emails.Get(ctx, 12)
if err != nil {
	return err
}
fmt.Println(em.Subject, em.SentCount, em.ReadCount)
```

### Emails.List

Lista uma página de e-mails com busca por nome ou assunto.

**Quando usar:** Pagine peças de e-mail em painéis ou scripts de conferência.

**Rota da API:** `GET /api/emails`

```go
func (s *EmailsService) List(ctx context.Context, opts ListOptions) (Page[Email], *Response, error)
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

**Retorno:** `(Page[Email], *Response, error)`. Page[Email] com total e peças retornadas.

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
page, _, err := client.Emails.List(ctx, mautic.ListOptions{Search: "newsletter", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Emails.RecordReply

Registra no Mautic que o destinatário respondeu a um e-mail identificado pelo trackingHash.

**Quando usar:** Integre com seu servidor de entrada de e-mails para disparar decisões "Respondeu ao e-mail" em campanhas.

**Rota da API:** `POST /api/emails/reply/{trackingHash}`

```go
func (s *EmailsService) RecordReply(ctx context.Context, trackingHash string) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `trackingHash` | `string` | Sim | Hash de rastreamento do envio original. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando o registro da resposta.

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
res, _, err := client.Emails.RecordReply(ctx, "hash_rastreamento_exemplo")
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Emails.Replace

Sobrescreve integralmente um e-mail via PUT (limpa campos omitidos e cria novo registro se o ID não existir).

**Quando usar:** Use só quando enviar toda a peça novamente; prefira Emails.Update (PATCH) para ajustes pontuais.

**Rota da API:** `PUT /api/emails/{id}/edit`

```go
func (s *EmailsService) Replace(ctx context.Context, id int, in EmailInput) (Email, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do e-mail a substituir. |
| `in.ID` | `*int` | Não | ID do e-mail alvo em lotes de edição. |
| `in.Name` | `*string` | Não | Nome interno da peça. |
| `in.Subject` | `*string` | Não | Assunto exibido na caixa de entrada. |
| `in.FromAddress` | `*string` | Não | E-mail remetente configurado. |
| `in.FromName` | `*string` | Não | Nome do remetente. |
| `in.ReplyToAddress` | `*string` | Não | Endereço de resposta opcional. |
| `in.CustomHTML` | `*string` | Não | Conteúdo HTML do corpo do e-mail. |
| `in.PlainText` | `*string` | Não | Conteúdo em texto puro do e-mail. |
| `in.EmailType` | `*string` | Não | Define "template" ou "list". |
| `in.Language` | `*string` | Não | Idioma da peça (ex.: "pt_BR"). |
| `in.IsPublished` | `*bool` | Não | Publica ou despublica a peça de e-mail. |
| `in.PublishUp` | `*string` | Não | Início agendado de publicação em texto. |
| `in.PublishDown` | `*string` | Não | Fim agendado de publicação em texto. |
| `in.Lists` | `[]int` | Não | IDs dos segmentos destinatários em e-mails "list". |
| `in.Category` | `*int` | Não | ID da categoria organizacional do e-mail. |

**Retorno:** `(Email, *Response, error)`. Email gravado após PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do e-mail. |
| `Name` | `string` | Nome interno da peça no painel do Mautic. |
| `Subject` | `string` | Linha de assunto entregue ao destinatário. |
| `FromAddress` | `string` | Endereço de e-mail exibido como remetente. |
| `FromName` | `string` | Nome de exibição do remetente. |
| `ReplyToAddress` | `string` | Endereço configurado para receber respostas. |
| `CustomHTML` | `string` | Corpo HTML completo da mensagem. |
| `PlainText` | `string` | Versão em texto puro alternativa ao HTML. |
| `EmailType` | `string` | Modalidade da peça: "template" (transacional/campanha) ou "list" (broadcast). |
| `Language` | `string` | Código de idioma da mensagem (por exemplo, "pt_BR"). |
| `IsPublished` | `bool` | Indica se o e-mail pode ser disparado. |
| `PublishUp` | `Timestamp` | Agendamento de início de disponibilidade. |
| `PublishDown` | `Timestamp` | Agendamento de encerramento de disponibilidade. |
| `ReadCount` | `FlexInt` | Total de aberturas contabilizadas. |
| `SentCount` | `FlexInt` | Total de envios realizados. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos de destino vinculados a e-mails de broadcast. |
| `Category` | `*CategorySummary` | Categoria organizacional da peça, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da peça de e-mail. |
| `DateModified` | `Timestamp` | Data da última revisão da peça. |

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
n := "Boas-vindas v2"
s := "Bem-vindo à plataforma"
em, _, err := client.Emails.Replace(ctx, 12, mautic.EmailInput{Name: &n, Subject: &s})
if err != nil {
	return err
}
fmt.Println(em.Subject)
```

### Emails.SendBroadcast

Dispara um envio em massa do e-mail de segmento para todos os contatos das listas vinculadas. Atenção: envia e-mails reais em escala, nunca repete sozinha e devolve ErrAcceptedWriteResponse se a resposta 2xx falhar na leitura.

**Quando usar:** Acione somente após conferir os segmentos anexados e aprovar o disparo da newsletter ou comunicado.

**Rota da API:** `POST /api/emails/{id}/send`

```go
func (s *EmailsService) SendBroadcast(ctx context.Context, id int) (EmailSendBroadcastResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do e-mail de segmento (EmailType "list"). |

**Retorno:** `(EmailSendBroadcastResponse, *Response, error)`. EmailSendBroadcastResponse com SentCount e FailedRecipients.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Confirma se o disparo em massa foi aceito. |
| `SentCount` | `FlexInt` | Quantidade de envios enfileirados ou concluídos. |
| `FailedRecipients` | `FlexInt` | Quantidade de destinatários cuja entrega falhou. |

**Erros para tratar:**

- `ErrAcceptedWriteResponse`: O Mautic aceitou o disparo em massa, mas a resposta 2xx não pôde ser lida. Confira SentCount no painel antes de tentar de novo.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.Emails.SendBroadcast(ctx, 12)
if err != nil {
	return err
}
fmt.Println(res.SentCount, res.FailedRecipients)
```

### Emails.SendToContact

Envia um e-mail transacional real para um contato específico, aceitando tokens personalizados e anexos. Nunca repete sozinha.

**Quando usar:** Dispare confirmações, códigos ou alertas individuais para um lead cadastrado.

**Rota da API:** `POST /api/emails/{id}/contact/{leadID}/send`

```go
func (s *EmailsService) SendToContact(ctx context.Context, id, leadID int, in *EmailSendContactInput) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do e-mail template. |
| `leadID` | `int` | Sim | ID do contato destinatário. |
| `in.Tokens` | `map[string]string` | Não | Mapa de placeholders (como "{pedido}") substituídos no texto. |
| `in.AssetAttachments` | `[]int` | Não | IDs de materiais (Assets) anexados ao e-mail. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse indicando que o envio foi aceito.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

**Erros para tratar:**

- `ErrAcceptedWriteResponse`: O envio ao contato foi aceito com HTTP 2xx, mas a resposta veio ilegível. Verifique a atividade do contato antes de reenviar.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.

**Exemplo:**

```go
res, _, err := client.Emails.SendToContact(ctx, 12, 101, &mautic.EmailSendContactInput{
	Tokens: map[string]string{"{pedido}": "PED-9001"},
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Emails.Update

Edita parcialmente assunto, HTML, remetente ou status de um e-mail via PATCH.

**Quando usar:** Corrija texto ou agendamento sem perder os demais campos do template.

**Rota da API:** `PATCH /api/emails/{id}/edit`

```go
func (s *EmailsService) Update(ctx context.Context, id int, in EmailInput) (Email, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do e-mail a editar. |
| `in.ID` | `*int` | Não | ID do e-mail alvo em lotes de edição. |
| `in.Name` | `*string` | Não | Nome interno da peça. |
| `in.Subject` | `*string` | Não | Assunto exibido na caixa de entrada. |
| `in.FromAddress` | `*string` | Não | E-mail remetente configurado. |
| `in.FromName` | `*string` | Não | Nome do remetente. |
| `in.ReplyToAddress` | `*string` | Não | Endereço de resposta opcional. |
| `in.CustomHTML` | `*string` | Não | Conteúdo HTML do corpo do e-mail. |
| `in.PlainText` | `*string` | Não | Conteúdo em texto puro do e-mail. |
| `in.EmailType` | `*string` | Não | Define "template" ou "list". |
| `in.Language` | `*string` | Não | Idioma da peça (ex.: "pt_BR"). |
| `in.IsPublished` | `*bool` | Não | Publica ou despublica a peça de e-mail. |
| `in.PublishUp` | `*string` | Não | Início agendado de publicação em texto. |
| `in.PublishDown` | `*string` | Não | Fim agendado de publicação em texto. |
| `in.Lists` | `[]int` | Não | IDs dos segmentos destinatários em e-mails "list". |
| `in.Category` | `*int` | Não | ID da categoria organizacional do e-mail. |

**Retorno:** `(Email, *Response, error)`. Email atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do e-mail. |
| `Name` | `string` | Nome interno da peça no painel do Mautic. |
| `Subject` | `string` | Linha de assunto entregue ao destinatário. |
| `FromAddress` | `string` | Endereço de e-mail exibido como remetente. |
| `FromName` | `string` | Nome de exibição do remetente. |
| `ReplyToAddress` | `string` | Endereço configurado para receber respostas. |
| `CustomHTML` | `string` | Corpo HTML completo da mensagem. |
| `PlainText` | `string` | Versão em texto puro alternativa ao HTML. |
| `EmailType` | `string` | Modalidade da peça: "template" (transacional/campanha) ou "list" (broadcast). |
| `Language` | `string` | Código de idioma da mensagem (por exemplo, "pt_BR"). |
| `IsPublished` | `bool` | Indica se o e-mail pode ser disparado. |
| `PublishUp` | `Timestamp` | Agendamento de início de disponibilidade. |
| `PublishDown` | `Timestamp` | Agendamento de encerramento de disponibilidade. |
| `ReadCount` | `FlexInt` | Total de aberturas contabilizadas. |
| `SentCount` | `FlexInt` | Total de envios realizados. |
| `Lists` | `ListMap[SegmentSummary]` | Segmentos de destino vinculados a e-mails de broadcast. |
| `Category` | `*CategorySummary` | Categoria organizacional da peça, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da peça de e-mail. |
| `DateModified` | `Timestamp` | Data da última revisão da peça. |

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
s := "Novo assunto revisado"
em, _, err := client.Emails.Update(ctx, 12, mautic.EmailInput{Subject: &s})
if err != nil {
	return err
}
fmt.Println(em.Subject)
```

