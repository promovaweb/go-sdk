# EmailEditor (Brevo SDK para Go)

Consulta modelos e recursos criados no editor visual de e-mails da Brevo.

### EmailEditor.ConvertHTML

Converte um código HTML de e-mail em uma estrutura compatível com o editor visual de arrastar e soltar da Brevo.

**Quando usar:** Transformar um layout escrito em HTML em blocos editáveis antes de abrir no editor visual da conta.

**Rota da API:** `POST /smtp/template/convert-html`

```go
func (s *EmailEditorService) ConvertHTML(ctx context.Context, req EditorConvertHTMLParams) (EditorConvertHTMLResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.HTML` | `string` | Sim | Código HTML completo do e-mail que será convertido para o editor visual. |
| `req.Normalize` | `*bool` | Não | Quando verdadeiro, reorganiza o HTML antes da conversão para formatos que o conversor interpreta melhor. |
| `req.Format` | `string` | Não | Formato desejado para a estrutura de desenho devolvida na resposta. |
| `req.Subject` | `string` | Não | Linha de assunto do e-mail armazenada dentro do desenho convertido. |
| `req.Name` | `string` | Não | Nome do modelo armazenado dentro da estrutura do desenho convertido. |

**Retorno:** `(EditorConvertHTMLResult, *Response, error)`. Devolve o desenho convertido para o editor visual, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Format` | `string` | Formato estrutural do design retornado, conforme solicitado. |
| `Design` | `json.RawMessage` | Estrutura JSON do design gerado para o editor arrastar-e-soltar. |
| `Normalizer` | `*EditorConvertHTMLResultNormalizer` | Relatório detalhando as reescritas e avisos produzidos pelo normalizador de HTML. |
| `NotKept` | `*EditorConvertHTMLResultNotKept` | Relatório dos trechos que o editor arrastar-e-soltar não suporta e deixou de fora propositalmente. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.EmailEditor.ConvertHTML(ctx, brevo.EditorConvertHTMLParams{
	HTML:    "<html><body><h1>Boas-vindas</h1></body></html>",
	Subject: "Boas-vindas",
})
if err != nil {
	return err
}
fmt.Println(res.Format, len(res.Design))
```

### EmailEditor.CreateTemplate

Cria um novo modelo de e-mail no editor visual de arrastar e soltar da Brevo, a partir de HTML ou de um desenho já convertido.

**Quando usar:** Salvar um modelo reutilizável no editor visual para que a equipe de marketing ajuste textos sem mexer em código.

**Rota da API:** `POST /smtp/template/user-templates`

```go
func (s *EmailEditorService) CreateTemplate(ctx context.Context, req EditorCreateTemplateParams) (EditorCreateTemplateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome do modelo exibido na listagem de modelos da conta. |
| `req.Type` | `string` | Não | Categoria ou tipo de modelo de e-mail que será criado. |
| `req.Subject` | `string` | Não | Linha de assunto padrão definida para o modelo de e-mail. |
| `req.PreviewText` | `string` | Não | Texto de prévia (pré-cabeçalho) exibido ao lado do assunto na caixa de entrada. |
| `req.SenderID` | `*int64` | Não | Identificador numérico de um remetente cadastrado na conta da Brevo. |
| `req.SenderName` | `string` | Não | Nome de exibição do remetente associado ao modelo. |
| `req.Locale` | `string` | Não | Idioma e região configurados no editor visual para este modelo. |
| `req.NewsletterContent` | `map[string]any` | Não | Estrutura JSON do desenho no formato do editor visual, como a devolvida pela conversão de HTML. |
| `req.HTML` | `string` | Não | Código HTML do e-mail para salvar diretamente como desenho do modelo. |
| `req.Normalize` | `*bool` | Não | Quando verdadeiro e usado junto com HTML, ajusta o código antes de converter para o editor visual. |

**Retorno:** `(EditorCreateTemplateResult, *Response, error)`. Devolve os dados do modelo criado (incluindo avisos sobre trechos perdidos na conversão, se houver), a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do modelo de e-mail criado. |
| `ThumbnailURL` | `string` | Endereço URL da imagem em miniatura gerada para o modelo. |
| `Sender` | `*EmailSenderResult` | Dados do remetente salvo no modelo. |
| `Conversion` | `*EditorCreateTemplateResultConversion` | Relatório detalhando como o HTML enviado foi convertido para o editor visual. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.EmailEditor.CreateTemplate(ctx, brevo.EditorCreateTemplateParams{
	Name:    "Boas-vindas v1",
	Subject: "Bem-vindo",
	HTML:    "<html><body><p>Ola!</p></body></html>",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### EmailEditor.UpdateTemplate

Atualiza o conteúdo, o assunto, o remetente ou o desenho de um modelo de e-mail existente no editor visual de arrastar e soltar.

**Quando usar:** Publicar uma nova revisão de assunto, remetente ou desenho em um modelo já salvo no editor visual.

**Rota da API:** `PUT /smtp/template/user-templates/{templateId}`

```go
func (s *EmailEditorService) UpdateTemplate(ctx context.Context, templateID int64, req EditorUpdateTemplateParams) (EditorCreateTemplateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `int64` | Sim | Identificador numérico do modelo do editor visual que será atualizado. |
| `req.Name` | `string` | Não | Novo nome do modelo exibido na listagem de modelos da conta. |
| `req.Subject` | `string` | Não | Nova linha de assunto padrão do modelo. |
| `req.PreviewText` | `string` | Não | Novo texto de prévia (pré-cabeçalho) exibido ao lado do assunto na caixa de entrada. |
| `req.SenderID` | `*int64` | Não | Identificador numérico do remetente cadastrado na conta que ficará associado ao modelo. |
| `req.SenderName` | `string` | Não | Novo nome de exibição do remetente associado ao modelo. |
| `req.Locale` | `string` | Não | Idioma e região configurados no editor visual para este modelo. |
| `req.NewsletterContent` | `map[string]any` | Não | Nova estrutura JSON do desenho no formato do editor visual. |
| `req.HTML` | `string` | Não | Novo código HTML do e-mail para substituir o desenho do modelo. |
| `req.Normalize` | `*bool` | Não | Quando verdadeiro e usado junto com HTML, ajusta o código antes de salvar no editor visual. |

**Retorno:** `(EditorCreateTemplateResult, *Response, error)`. Devolve os dados atualizados do modelo, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do modelo de e-mail criado. |
| `ThumbnailURL` | `string` | Endereço URL da imagem em miniatura gerada para o modelo. |
| `Sender` | `*EmailSenderResult` | Dados do remetente salvo no modelo. |
| `Conversion` | `*EditorCreateTemplateResultConversion` | Relatório detalhando como o HTML enviado foi convertido para o editor visual. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.EmailEditor.UpdateTemplate(ctx, 7, brevo.EditorUpdateTemplateParams{
	Name:    "Boas-vindas v2",
	Subject: "Bem-vindo a equipe",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

