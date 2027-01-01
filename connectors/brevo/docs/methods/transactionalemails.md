# TransactionalEmails (Brevo SDK para Go)

Envia e-mails transacionais, gerencia templates SMTP, eventos de entrega, bloqueios e estatísticas.

### TransactionalEmails.BlockDomain

Adiciona um domínio à lista de bloqueio de e-mails transacionais, impedindo envios futuros para qualquer endereço desse domínio.

**Quando usar:** Para barrar disparos transacionais para domínios descartáveis, inválidos ou com alto índice de rejeição.

**Rota da API:** `POST /smtp/blockedDomains`

```go
func (s *TransactionalEmailsService) BlockDomain(ctx context.Context, req EmailBlockDomainParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Domain` | `string` | Sim | Nome do domínio que passará a ser bloqueado para envios transacionais (por exemplo, exemplo.com). |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.BlockDomain(ctx, brevo.EmailBlockDomainParams{
	Domain: "descartavel.example.com",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.CreateTemplate

Cria um novo modelo (template) de e-mail transacional na conta, com assunto, remetente, conteúdo HTML e opção de ativação.

**Quando usar:** Ao cadastrar via automação um novo modelo de e-mail transacional, como boas-vindas ou confirmação de pedido.

**Rota da API:** `POST /smtp/templates`

```go
func (s *TransactionalEmailsService) CreateTemplate(ctx context.Context, req EmailCreateTemplateParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.AttachmentURL` | `string` | Não | Endereço público (URL) de um arquivo que será anexado aos e-mails enviados com este modelo (não aceita arquivo local). |
| `req.HTMLContent` | `string` | Não | Conteúdo em HTML do corpo do e-mail do modelo. |
| `req.HTMLURL` | `string` | Não | Endereço público (URL) de onde a Brevo busca o conteúdo HTML do modelo. |
| `req.IsActive` | `*bool` | Não | Define se o modelo já fica ativo para uso imediato em envios (true) ou inativo (false). |
| `req.ReplyTo` | `string` | Não | Endereço de e-mail que receberá as respostas quando o cliente clicar em responder. |
| `req.Sender.Email` | `string` | Não | Endereço de e-mail do remetente padrão deste modelo. |
| `req.Sender.ID` | `*int64` | Não | Identificador numérico de um remetente já cadastrado na conta (alternativa ao endereço de e-mail). |
| `req.Sender.Name` | `string` | Não | Nome de exibição do remetente padrão deste modelo. |
| `req.Subject` | `string` | Sim | Linha de assunto padrão dos e-mails enviados com este modelo. |
| `req.Tag` | `string` | Não | Etiqueta usada para agrupar e filtrar estatísticas dos envios feitos com este modelo. |
| `req.TemplateName` | `string` | Sim | Nome interno do modelo para identificação no painel da Brevo. |
| `req.ToField` | `string` | Não | Expressão para personalizar o campo Para (To) com o nome do destinatário. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador do modelo criado (IDResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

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
active := true
res, _, err := client.TransactionalEmails.CreateTemplate(ctx, brevo.EmailCreateTemplateParams{
	TemplateName: "Confirmacao de Pedido",
	Subject:      "Pedido recebido com sucesso",
	Sender: brevo.EmailSender{
		Email: "suporte@example.com",
		Name:  "Equipe Exemplo",
	},
	HTMLContent: "<html><body><h1>Pedido confirmado</h1></body></html>",
	IsActive:    &active,
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### TransactionalEmails.DeleteHardBounces

Remove registros de rejeição permanente (hard bounces) da conta para um e-mail ou período. Esta exclusão não pode ser desfeita.

**Quando usar:** Para limpar rejeições permanentes antigas após corrigir a caixa postal de um cliente ou revisar um período específico.

**Rota da API:** `POST /smtp/deleteHardbounces`

```go
func (s *TransactionalEmailsService) DeleteHardBounces(ctx context.Context, req EmailDeleteHardBouncesParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ContactEmail` | `string` | Não | Endereço de e-mail específico cujos registros de hard bounce serão apagados. |
| `req.EndDate` | `string` | Não | Data final do intervalo de exclusão no formato AAAA-MM-DD. |
| `req.StartDate` | `string` | Não | Data inicial do intervalo de exclusão no formato AAAA-MM-DD. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.DeleteHardBounces(ctx, brevo.EmailDeleteHardBouncesParams{
	ContactEmail: "ana@example.com",
	StartDate:    "2026-01-01",
	EndDate:      "2026-01-31",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.DeleteLog

Apaga permanentemente um registro (log) de e-mail transacional SMTP pelo identificador informado. Esta exclusão não pode ser desfeita.

**Quando usar:** Para atender a solicitações de privacidade ou remoção de histórico apagando o rastro de um envio específico.

**Rota da API:** `DELETE /smtp/log/{identifier}`

```go
func (s *TransactionalEmailsService) DeleteLog(ctx context.Context, identifier string, opts *EmailDeleteLogOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `identifier` | `string` | Sim | Identificador do log ou endereço de e-mail alvo da exclusão. |
| `opts.FromDate` | `string` | Não | Data inicial do intervalo de logs que devem ser removidos. |
| `opts.ToDate` | `string` | Não | Data final do intervalo de logs que devem ser removidos. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.DeleteLog(ctx, "52a3f8e0-1b2c-4d5e-8f9a-000000000001", &brevo.EmailDeleteLogOptions{
	FromDate: "2026-01-01",
	ToDate:   "2026-01-31",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.DeleteScheduled

Cancela e exclui permanentemente e-mails transacionais agendados antes do envio, usando o identificador do lote ou da mensagem. Esta ação não pode ser desfeita.

**Quando usar:** Quando um lembrete ou notificação programada perde a validade antes da hora marcada e precisa ser abortado.

**Rota da API:** `DELETE /smtp/email/{identifier}`

```go
func (s *TransactionalEmailsService) DeleteScheduled(ctx context.Context, identifier string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `identifier` | `string` | Sim | Identificador do lote (batchId) ou da mensagem (messageId) cujo agendamento será cancelado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.DeleteScheduled(ctx, "52a3f8e0-1b2c-4d5e-8f9a-000000000002")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.DeleteTemplate

Exclui permanentemente um modelo de e-mail transacional que esteja inativo. Esta ação não pode ser desfeita.

**Quando usar:** Na limpeza de modelos transacionais desativados que não fazem mais parte do fluxo da aplicação.

**Rota da API:** `DELETE /smtp/templates/{templateId}`

```go
func (s *TransactionalEmailsService) DeleteTemplate(ctx context.Context, templateID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `int64` | Sim | Identificador numérico do modelo de e-mail inativo que será excluído. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.DeleteTemplate(ctx, 12)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.Get

Consulta o conteúdo personalizado real de um e-mail transacional já enviado pelo seu UUID.

**Quando usar:** Durante o atendimento ao cliente ou depuração, para inspecionar exatamente o texto e o assunto entregues em um disparo.

**Rota da API:** `GET /smtp/emails/{uuid}`

```go
func (s *TransactionalEmailsService) Get(ctx context.Context, uuid string) (EmailGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `uuid` | `string` | Sim | Identificador único (UUID) do e-mail transacional enviado. |

**Retorno:** `(EmailGetResult, *Response, error)`. Devolve o conteúdo e os metadados do e-mail enviado (EmailGetResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AttachmentCount` | `int64` | Quantidade de anexos enviados junto com o e-mail transacional. |
| `Body` | `string` | Conteúdo efetivo da mensagem que foi entregue ao destinatário. |
| `Date` | `string` | Data e hora em que o e-mail transacional foi enviado. |
| `Email` | `string` | Endereço de e-mail do destinatário para quem a mensagem foi enviada. |
| `Events` | `[]EmailGetResultEventItem` | Sequência de eventos ocorridos com este e-mail após o disparo (como entrega, abertura ou clique). |
| `Subject` | `string` | Linha de assunto do e-mail transacional enviado. |
| `TemplateID` | `int64` | Identificador numérico do modelo utilizado no envio, quando aplicável. |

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
email, _, err := client.TransactionalEmails.Get(ctx, "52a3f8e0-1b2c-4d5e-8f9a-000000000001")
if err != nil {
	return err
}
fmt.Println(email.Email, email.Subject)
```

### TransactionalEmails.GetAggregatedReport

Retorna o resumo consolidado das métricas de e-mail transacional em um período (envios, entregas, aberturas, cliques e rejeições).

**Quando usar:** Ao alimentar um painel gerencial com totais consolidados de entrega, abertura, cliques e rejeições de e-mail.

**Rota da API:** `GET /smtp/statistics/aggregatedReport`

```go
func (s *TransactionalEmailsService) GetAggregatedReport(ctx context.Context, opts *EmailGetAggregatedReportOptions) (EmailGetAggregatedReportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do período consultado no relatório agregado. |
| `opts.EndDate` | `string` | Não | Data final do período consultado no relatório agregado. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, considerada no cálculo do relatório. |
| `opts.Tag` | `string` | Não | Filtra as estatísticas apenas para e-mails enviados com uma etiqueta específica. |

**Retorno:** `(EmailGetAggregatedReportResult, *Response, error)`. Devolve o relatório agregado do período (EmailGetAggregatedReportResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Blocked` | `int64` | Quantidade de e-mails bloqueados no período consultado. |
| `Clicks` | `int64` | Quantidade total de cliques registrados nos e-mails do período. |
| `Delivered` | `int64` | Quantidade de e-mails entregues com sucesso no período. |
| `HardBounces` | `int64` | Quantidade de rejeições permanentes (hard bounces) registradas no período. |
| `Invalid` | `int64` | Quantidade de envios descartados por endereço de e-mail inválido no período. |
| `Opens` | `int64` | Quantidade total de aberturas de e-mail registradas no período. |
| `Range` | `string` | Intervalo de datas coberto pelo relatório agregado. |
| `Requests` | `int64` | Quantidade total de solicitações de envio de e-mail recebidas no período. |
| `SoftBounces` | `int64` | Quantidade de rejeições temporárias (soft bounces) registradas no período. |
| `SpamReports` | `int64` | Quantidade de reclamações de spam recebidas no período. |
| `UniqueClicks` | `int64` | Quantidade de cliques únicos contabilizados no período. |
| `UniqueOpens` | `int64` | Quantidade de aberturas únicas contabilizadas no período. |
| `Unsubscribed` | `int64` | Quantidade de descadastros registrados no período. |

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
days := int64(7)
report, _, err := client.TransactionalEmails.GetAggregatedReport(ctx, &brevo.EmailGetAggregatedReportOptions{
	Days: &days,
	Tag:  "fatura",
})
if err != nil {
	return err
}
fmt.Println(report.Delivered, report.Opens)
```

### TransactionalEmails.GetTemplate

Consulta os detalhes completos de um modelo de e-mail transacional específico.

**Quando usar:** Para verificar o HTML, o assunto e o estado de ativação de um modelo transacional antes de usá-lo ou alterá-lo.

**Rota da API:** `GET /smtp/templates/{templateId}`

```go
func (s *TransactionalEmailsService) GetTemplate(ctx context.Context, templateID string) (SMTPTemplate, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo de e-mail que você deseja consultar. |

**Retorno:** `(SMTPTemplate, *Response, error)`. Devolve a estrutura do modelo de e-mail (SMTPTemplate), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em UTC em que o modelo de e-mail foi criado. |
| `DOITemplate` | `bool` | Indica se o modelo é válido para fluxos de confirmação dupla de cadastro (Double Opt-In). |
| `HTMLContent` | `string` | Código HTML que forma o corpo visual do e-mail do modelo. |
| `ID` | `int64` | Identificador numérico único do modelo de e-mail na Brevo. |
| `IsActive` | `bool` | Indica se o modelo está ativo para uso em envios (verdadeiro) ou inativo (falso). |
| `ModifiedAt` | `string` | Data e hora em UTC da última modificação feita no modelo. |
| `Name` | `string` | Nome de identificação do modelo de e-mail na conta. |
| `ReplyTo` | `string` | Endereço de e-mail configurado para receber respostas dos destinatários. |
| `Sender` | `SMTPTemplateSender` | Dados do remetente padrão associado ao modelo de e-mail. |
| `Subject` | `string` | Assunto padrão exibido na caixa de entrada ao usar este modelo. |
| `Tag` | `string` | Etiqueta usada para categorizar o modelo e seus envios. |
| `TestSent` | `bool` | Indica se um e-mail de teste já foi enviado com este modelo. |
| `ToField` | `string` | Personalização do campo de destinatário configurada para o modelo. |
| `CustomTemplateID` | `string` | Identificador personalizado atribuído ao modelo na criação, quando configurado. |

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
tpl, _, err := client.TransactionalEmails.GetTemplate(ctx, "12")
if err != nil {
	return err
}
fmt.Println(tpl.Name, tpl.IsActive)
```

### TransactionalEmails.List

Lista e-mails transacionais enviados usando filtros como destinatário, identificador da mensagem ou modelo utilizado.

**Quando usar:** Para rastrear rapidamente os últimos e-mails transacionais enviados a um destinatário ou gerados por um modelo.

**Rota da API:** `GET /smtp/emails`

```go
func (s *TransactionalEmailsService) List(ctx context.Context, opts *EmailListOptions) (EmailListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Email` | `string` | Não | Filtra os e-mails enviados para um endereço de destinatário específico. |
| `opts.TemplateID` | `*int64` | Não | Filtra os envios feitos a partir de um modelo de e-mail específico. |
| `opts.MessageID` | `string` | Não | Filtra pelo identificador único da mensagem retornado no envio. |
| `opts.StartDate` | `string` | Não | Data inicial do período de envio a consultar. |
| `opts.EndDate` | `string` | Não | Data final do período de envio a consultar. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos e-mails retornados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de e-mails retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para paginar a lista de e-mails. |

**Retorno:** `(EmailListResult, *Response, error)`. Devolve a lista de e-mails transacionais encontrados (EmailListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Total de e-mails transacionais disponíveis na conta para os filtros informados. |
| `TransactionalEmails` | `[]EmailListResultTransactionalEmailItem` | Lista com os resumos dos e-mails transacionais retornados. |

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
limit := int64(20)
res, _, err := client.TransactionalEmails.List(ctx, &brevo.EmailListOptions{
	Email: "ana@example.com",
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(res.Count)
```

### TransactionalEmails.ListBlockedContacts

Lista os contatos bloqueados ou descadastrados para recebimento de e-mails transacionais.

**Quando usar:** Ao auditar quais endereços deixaram de receber e-mails transacionais por bloqueio ou descadastro.

**Rota da API:** `GET /smtp/blockedContacts`

```go
func (s *TransactionalEmailsService) ListBlockedContacts(ctx context.Context, opts *EmailListBlockedContactsOptions) (EmailListBlockedContactsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do período em que o bloqueio ou descadastro ocorreu. |
| `opts.EndDate` | `string` | Não | Data final do período em que o bloqueio ou descadastro ocorreu. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de contatos retornados por página. |
| `opts.Offset` | `*int64` | Não | Deslocamento inicial usado na paginação da consulta. |
| `opts.Senders` | `[]string` | Não | Lista de remetentes usada para filtrar contatos bloqueados apenas para esses endereços. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos registros retornados. |

**Retorno:** `(EmailListBlockedContactsResult, *Response, error)`. Devolve a lista de contatos bloqueados (EmailListBlockedContactsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Contacts` | `[]EmailListBlockedContactsResultContactItem` | Registros detalhados dos contatos bloqueados ou descadastrados. |
| `Count` | `int64` | Quantidade total de contatos bloqueados ou descadastrados que atendem à consulta. |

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
limit := int64(25)
res, _, err := client.TransactionalEmails.ListBlockedContacts(ctx, &brevo.EmailListBlockedContactsOptions{
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count)
```

### TransactionalEmails.ListBlockedDomains

Lista todos os domínios bloqueados para envio de e-mails transacionais na conta.

**Quando usar:** Para revisar quais domínios estão impedidos de receber e-mails transacionais na conta.

**Rota da API:** `GET /smtp/blockedDomains`

```go
func (s *TransactionalEmailsService) ListBlockedDomains(ctx context.Context) (EmailListBlockedDomainsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(EmailListBlockedDomainsResult, *Response, error)`. Devolve a lista de domínios bloqueados (EmailListBlockedDomainsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Domains` | `[]string` | Endereços de domínio que estão na lista de bloqueio da conta. |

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
res, _, err := client.TransactionalEmails.ListBlockedDomains(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Domains))
```

### TransactionalEmails.ListEvents

Lista eventos individuais (não agregados) de e-mails transacionais, como entregas, aberturas, cliques e falhas.

**Quando usar:** Na investigação detalhada de entregabilidade, acompanhando cada abertura, clique, adiamento ou falha por mensagem.

**Rota da API:** `GET /smtp/statistics/events`

```go
func (s *TransactionalEmailsService) ListEvents(ctx context.Context, opts *EmailListEventsOptions) (EmailListEventsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de eventos retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial da listagem para avançar pelas páginas. |
| `opts.StartDate` | `string` | Não | Data inicial do período para a listagem de eventos. |
| `opts.EndDate` | `string` | Não | Data final do período para a listagem de eventos. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, para buscar eventos. |
| `opts.Email` | `string` | Não | Filtra os eventos ocorridos para um endereço de e-mail específico. |
| `opts.Event` | `string` | Não | Filtra pelo tipo de evento desejado (por exemplo, entregue, aberto, clique ou rejeição). |
| `opts.Tags` | `string` | Não | Filtra os eventos por etiquetas aplicadas no envio dos e-mails. |
| `opts.MessageID` | `string` | Não | Filtra os eventos ligados a um identificador de mensagem específico. |
| `opts.TemplateID` | `*int64` | Não | Filtra os eventos de mensagens enviadas com um modelo específico. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos eventos retornados. |

**Retorno:** `(EmailListEventsResult, *Response, error)`. Devolve a lista de eventos registrados (EmailListEventsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `[]EmailListEventsResultEventItem` | Coleção de eventos registrados para os e-mails transacionais consultados. |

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
limit := int64(50)
res, _, err := client.TransactionalEmails.ListEvents(ctx, &brevo.EmailListEventsOptions{
	Email: "ana@example.com",
	Event: "delivered",
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(len(res.Events))
```

### TransactionalEmails.ListReports

Retorna as estatísticas de e-mails transacionais agrupadas dia a dia dentro de um período.

**Quando usar:** Para acompanhar a evolução diária das taxas de envio, entrega e abertura ao longo de uma semana ou mês.

**Rota da API:** `GET /smtp/statistics/reports`

```go
func (s *TransactionalEmailsService) ListReports(ctx context.Context, opts *EmailListReportsOptions) (EmailListReportsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de dias retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada na paginação dos relatórios diários. |
| `opts.StartDate` | `string` | Não | Data inicial do período coberto pelo relatório. |
| `opts.EndDate` | `string` | Não | Data final do período coberto pelo relatório. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, incluída no relatório diário. |
| `opts.Tag` | `string` | Não | Filtra os dados diários apenas para e-mails com uma etiqueta específica. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos registros diários. |

**Retorno:** `(EmailListReportsResult, *Response, error)`. Devolve a série diária de relatórios (EmailListReportsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Reports` | `[]EmailListReportsResultReportItem` | Lista de relatórios diários contendo as métricas de envio e engajamento de cada data. |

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
res, _, err := client.TransactionalEmails.ListReports(ctx, &brevo.EmailListReportsOptions{
	StartDate: "2026-05-01",
	EndDate:   "2026-05-07",
	Tag:       "fatura",
})
if err != nil {
	return err
}
fmt.Println(len(res.Reports))
```

### TransactionalEmails.ListScheduledStatus

Consulta o andamento de e-mails transacionais agendados usando o identificador do lote ou da mensagem.

**Quando usar:** Para acompanhar se um lote ou e-mail transacional agendado ainda aguarda disparo ou já foi processado.

**Rota da API:** `GET /smtp/emailStatus/{identifier}`

```go
func (s *TransactionalEmailsService) ListScheduledStatus(ctx context.Context, identifier string, opts *EmailListScheduledStatusOptions) (EmailListScheduledStatusResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `identifier` | `string` | Sim | Identificador do lote (batchId) ou da mensagem (messageId) agendada. |
| `opts.StartDate` | `string` | Não | Data inicial do período de agendamento a consultar. |
| `opts.EndDate` | `string` | Não | Data final do período de agendamento a consultar. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos lotes agendados. |
| `opts.Status` | `string` | Não | Filtra os agendamentos por situação específica (como em fila ou processado). |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de lotes retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial da listagem para paginação. |

**Retorno:** `(EmailListScheduledStatusResult, *Response, error)`. Devolve a lista com a situação dos envios agendados (EmailListScheduledStatusResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Batches` | `[]EmailListScheduledStatusResultBatchItem` | Lista de lotes agendados retornados pela consulta. |
| `Count` | `int64` | Quantidade total de lotes agendados encontrados. |
| `CreatedAt` | `string` | Data e hora em que o agendamento do e-mail foi registrado. |
| `ScheduledAt` | `string` | Data e hora programadas para o envio do e-mail. |
| `Status` | `string` | Situação atual do envio agendado. |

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
limit := int64(20)
res, _, err := client.TransactionalEmails.ListScheduledStatus(ctx, "52a3f8e0-1b2c-4d5e-8f9a-000000000002", &brevo.EmailListScheduledStatusOptions{
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Status, res.Count)
```

### TransactionalEmails.ListTemplates

Lista os modelos (templates) de e-mail transacional da conta, com filtros por tipo de editor e situação de ativação.

**Quando usar:** Ao sincronizar os modelos transacionais ativos da conta com a configuração interna da sua aplicação.

**Rota da API:** `GET /smtp/templates`

```go
func (s *TransactionalEmailsService) ListTemplates(ctx context.Context, opts *EmailListTemplatesOptions) (EmailListTemplatesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.TemplateStatus` | `*bool` | Não | Filtra por modelos ativos (true) ou inativos (false). |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de modelos retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para paginar a lista de modelos. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos modelos retornados. |
| `opts.EditorType` | `string` | Não | Filtra os modelos conforme o editor usado na criação. |

**Retorno:** `(EmailListTemplatesResult, *Response, error)`. Devolve a lista de modelos de e-mail encontrados (EmailListTemplatesResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de modelos de e-mail transacional encontrados. |
| `Templates` | `[]SMTPTemplate` | Lista completa dos modelos de e-mail transacional retornados. |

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
active := true
limit := int64(50)
res, _, err := client.TransactionalEmails.ListTemplates(ctx, &brevo.EmailListTemplatesOptions{
	TemplateStatus: &active,
	Limit:          &limit,
})
if err != nil {
	return err
}
fmt.Println(res.Count)
```

### TransactionalEmails.PreviewTemplate

Gera uma prévia renderizada de um modelo de e-mail transacional com variáveis preenchidas, sem enviar nenhum e-mail real ao cliente.

**Quando usar:** Para validar como as variáveis dinâmicas aparecem no layout final antes de disparar e-mails aos clientes.

**Rota da API:** `POST /smtp/template/preview`

```go
func (s *TransactionalEmailsService) PreviewTemplate(ctx context.Context, req PreviewTemplateParams) (EmailPreviewTemplateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Email` | `string` | Não | Endereço de e-mail de referência usado para simular dados do contato na prévia. |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis em chave e valor para substituir os campos dinâmicos do modelo. |
| `req.TemplateID` | `int64` | Sim | Identificador numérico do modelo de e-mail que será pré-visualizado. |

**Retorno:** `(EmailPreviewTemplateResult, *Response, error)`. Devolve o HTML e os dados renderizados da prévia (EmailPreviewTemplateResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FromEmail` | `string` | Endereço de e-mail do remetente renderizado na prévia. |
| `FromName` | `string` | Nome de exibição do remetente renderizado na prévia. |
| `HTML` | `string` | Conteúdo HTML final do modelo já processado para pré-visualização. |
| `PreviewText` | `string` | Texto de pré-visualização (preheader) renderizado para o modelo. |
| `Subject` | `string` | Linha de assunto final renderizada para o modelo. |
| `UsedFeedNames` | `[]string` | Nomes dos feeds externos de dados utilizados durante a renderização do modelo. |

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
preview, _, err := client.TransactionalEmails.PreviewTemplate(ctx, brevo.PreviewTemplateParams{
	TemplateID: 12,
	Email:      "ana@example.com",
	Params:     map[string]any{"nome": "Ana", "pedido": "PED-1042"},
})
if err != nil {
	return err
}
fmt.Println(preview.Subject)
```

### TransactionalEmails.Send

Envia um e-mail transacional real (ou agenda o envio) para um ou mais destinatários, usando conteúdo próprio ou um modelo cadastrado. Esta operação envia mensagens reais aos clientes finais e consome créditos de e-mail; nunca é reenviada automaticamente após falha, a menos que você defina IdempotencyKey.

**Quando usar:** No disparo imediato ou agendado de notificações críticas como redefinição de senha, recibos e alertas de conta.

**Rota da API:** `POST /smtp/email`

```go
func (s *TransactionalEmailsService) Send(ctx context.Context, req SendEmailParams) (SendEmailResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Attachment.Content` | `string` | Não | Conteúdo do arquivo anexo codificado em Base64. |
| `req.Attachment.Name` | `string` | Não | Nome do arquivo anexo exibido ao destinatário (incluindo extensão). |
| `req.Attachment.URL` | `string` | Não | Endereço público (URL) de onde a Brevo baixa o arquivo para anexar ao e-mail. |
| `req.BatchID` | `string` | Não | Identificador UUIDv4 usado para agrupar e controlar um lote de e-mails agendados. |
| `req.Bcc.ContactPixelTrackingConsent` | `*bool` | Não | Informa se o destinatário em cópia oculta (BCC) deu consentimento para rastreamento de abertura e cliques. |
| `req.Bcc.Email` | `string` | Sim | Endereço de e-mail de cada destinatário em cópia oculta (BCC). |
| `req.Bcc.Name` | `string` | Não | Nome de exibição de cada destinatário em cópia oculta (BCC). |
| `req.Bcc.RemoveTrackingPixel` | `*bool` | Não | Quando verdadeiro, remove o pixel de abertura para o destinatário em cópia oculta (BCC), impedindo o registro de abertura. |
| `req.Cc.ContactPixelTrackingConsent` | `*bool` | Não | Informa se o destinatário em cópia (CC) deu consentimento para rastreamento de abertura e cliques. |
| `req.Cc.Email` | `string` | Sim | Endereço de e-mail de cada destinatário em cópia (CC). |
| `req.Cc.Name` | `string` | Não | Nome de exibição de cada destinatário em cópia (CC). |
| `req.Cc.RemoveTrackingPixel` | `*bool` | Não | Quando verdadeiro, remove o pixel de abertura para o destinatário em cópia (CC), impedindo o registro de abertura. |
| `req.Headers` | `map[string]any` | Não | Cabeçalhos HTTP/SMTP personalizados enviados junto com a mensagem. |
| `req.HTMLContent` | `string` | Não | Corpo do e-mail em formato HTML. |
| `req.MessageVersions.Bcc.ContactPixelTrackingConsent` | `*bool` | Não | Informa se o destinatário em cópia oculta (BCC) desta versão personalizada autorizou rastreamento de abertura e cliques. |
| `req.MessageVersions.Bcc.Email` | `string` | Sim | Endereço de e-mail em cópia oculta (BCC) específico desta versão da mensagem. |
| `req.MessageVersions.Bcc.Name` | `string` | Não | Nome de exibição do destinatário em cópia oculta (BCC) desta versão. |
| `req.MessageVersions.Bcc.RemoveTrackingPixel` | `*bool` | Não | Quando verdadeiro, remove o pixel de abertura para o destinatário em BCC desta versão. |
| `req.MessageVersions.Cc.ContactPixelTrackingConsent` | `*bool` | Não | Informa se o destinatário em cópia (CC) desta versão personalizada autorizou rastreamento de abertura e cliques. |
| `req.MessageVersions.Cc.Email` | `string` | Sim | Endereço de e-mail em cópia (CC) específico desta versão da mensagem. |
| `req.MessageVersions.Cc.Name` | `string` | Não | Nome de exibição do destinatário em cópia (CC) desta versão. |
| `req.MessageVersions.Cc.RemoveTrackingPixel` | `*bool` | Não | Quando verdadeiro, remove o pixel de abertura para o destinatário em CC desta versão. |
| `req.MessageVersions.HTMLContent` | `string` | Não | Conteúdo HTML específico para sobrescrever o corpo padrão nesta versão da mensagem. |
| `req.MessageVersions.Params` | `map[string]any` | Não | Variáveis dinâmicas específicas aplicadas apenas a esta versão da mensagem. |
| `req.MessageVersions.ReplyTo.Email` | `string` | Sim | Endereço de resposta (Reply-To) específico para esta versão da mensagem. |
| `req.MessageVersions.ReplyTo.Name` | `string` | Não | Nome de exibição do endereço de resposta desta versão da mensagem. |
| `req.MessageVersions.Subject` | `string` | Não | Assunto personalizado que substitui o assunto padrão nesta versão. |
| `req.MessageVersions.TextContent` | `string` | Não | Corpo em texto puro específico para esta versão da mensagem. |
| `req.MessageVersions.To.ContactPixelTrackingConsent` | `*bool` | Não | Informa se o destinatário principal desta versão autorizou rastreamento de abertura e cliques. |
| `req.MessageVersions.To.Email` | `string` | Sim | Endereço de e-mail do destinatário principal desta versão da mensagem. |
| `req.MessageVersions.To.Name` | `string` | Não | Nome de exibição do destinatário principal desta versão. |
| `req.MessageVersions.To.RemoveTrackingPixel` | `*bool` | Não | Quando verdadeiro, remove o pixel de abertura para o destinatário principal desta versão. |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis em chave e valor usado para preencher os campos dinâmicos do modelo ou conteúdo. |
| `req.ReplyTo.Email` | `string` | Sim | Endereço de e-mail que recebe as respostas quando o destinatário responde à mensagem. |
| `req.ReplyTo.Name` | `string` | Não | Nome de exibição associado ao endereço de resposta (Reply-To). |
| `req.ScheduledAt` | `string` | Não | Data e hora em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) para agendar o envio futuro do e-mail. |
| `req.Sender.Email` | `string` | Não | Endereço de e-mail do remetente da mensagem. |
| `req.Sender.ID` | `*int64` | Não | Identificador numérico de um remetente já cadastrado na Brevo. |
| `req.Sender.Name` | `string` | Não | Nome de exibição do remetente que aparece na caixa de entrada do cliente. |
| `req.Subject` | `string` | Não | Linha de assunto do e-mail. |
| `req.Tags` | `[]string` | Não | Lista de etiquetas para categorizar o envio e facilitar consultas em relatórios. |
| `req.TemplateID` | `*int64` | Não | Identificador numérico do modelo de e-mail cadastrado na Brevo que será usado no envio. |
| `req.TextContent` | `string` | Não | Versão em texto puro do corpo do e-mail. |
| `req.To.ContactPixelTrackingConsent` | `*bool` | Não | Informa se o destinatário principal deu consentimento para rastreamento de abertura e cliques. |
| `req.To.Email` | `string` | Sim | Endereço de e-mail de cada destinatário principal da mensagem. |
| `req.To.Name` | `string` | Não | Nome de exibição de cada destinatário principal. |
| `req.To.RemoveTrackingPixel` | `*bool` | Não | Quando verdadeiro, remove o pixel de abertura para o destinatário principal, impedindo o registro de abertura. |

**Retorno:** `(SendEmailResult, *Response, error)`. Devolve o identificador da mensagem ou do lote enviado (SendEmailResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador único da mensagem de e-mail transacional enviada. |
| `MessageIDs` | `[]string` | Lista de identificadores gerados quando a chamada dispara múltiplas versões de mensagem. |
| `BatchID` | `string` | Identificador do lote quando o envio transacional foi agendado em lote. |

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
res, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
	IdempotencyKey: "pedido-1042-confirmacao",
	Sender: &brevo.EmailSender{
		Email: "suporte@example.com",
		Name:  "Equipe Exemplo",
	},
	To: []brevo.EmailRecipient{
		{Email: "ana@example.com", Name: "Ana"},
	},
	Subject:     "Seu pedido foi confirmado",
	HTMLContent: "<p>Recebemos o pedido PED-1042.</p>",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID)
```

### TransactionalEmails.SendTestTemplate

Envia um modelo de e-mail transacional para endereços de teste para conferência visual antes de colocá-lo em produção. Esta operação dispara e-mails reais para os endereços informados.

**Quando usar:** Para conferir a renderização de um modelo transacional diretamente em caixas de entrada internas antes de ativá-lo.

**Rota da API:** `POST /smtp/templates/{templateId}/sendTest`

```go
func (s *TransactionalEmailsService) SendTestTemplate(ctx context.Context, templateID int64, req SendTestEmailParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `int64` | Sim | Identificador numérico do modelo de e-mail que será testado. |
| `req.EmailTo` | `[]string` | Não | Lista de endereços de e-mail que vão receber o disparo de teste do modelo. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.SendTestTemplate(ctx, 12, brevo.SendTestEmailParams{
	EmailTo: []string{"qa@example.com"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.UnblockContact

Remove um contato da lista de bloqueio ou descadastramento de e-mails transacionais, permitindo que ele volte a receber mensagens.

**Quando usar:** Quando um cliente confirma que deseja voltar a receber notificações após um bloqueio ou descadastro anterior.

**Rota da API:** `DELETE /smtp/blockedContacts/{email}`

```go
func (s *TransactionalEmailsService) UnblockContact(ctx context.Context, email string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `email` | `string` | Sim | Endereço de e-mail do contato que será desbloqueado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.UnblockContact(ctx, "ana@example.com")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.UnblockDomain

Remove um domínio da lista de domínios bloqueados para e-mails transacionais, liberando novamente envios para esse domínio.

**Quando usar:** Para liberar novamente os disparos transacionais para um domínio que havia sido bloqueado por engano ou saneado.

**Rota da API:** `DELETE /smtp/blockedDomains/{domain}`

```go
func (s *TransactionalEmailsService) UnblockDomain(ctx context.Context, domain string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `domain` | `string` | Sim | Nome do domínio que será retirado da lista de bloqueio. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.TransactionalEmails.UnblockDomain(ctx, "parceiro.example.com")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### TransactionalEmails.UpdateTemplate

Atualiza as configurações e o conteúdo de um modelo de e-mail transacional existente.

**Quando usar:** Ao revisar o assunto, o remetente, o HTML ou o status de ativação de um modelo transacional em produção.

**Rota da API:** `PUT /smtp/templates/{templateId}`

```go
func (s *TransactionalEmailsService) UpdateTemplate(ctx context.Context, templateID string, req EmailUpdateTemplateParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo de e-mail que será atualizado. |
| `req.AttachmentURL` | `string` | Não | Novo endereço público (URL) do arquivo anexado ao modelo (não aceita arquivo local). |
| `req.HTMLContent` | `string` | Não | Novo conteúdo HTML do corpo do e-mail. |
| `req.HTMLURL` | `string` | Não | Novo endereço público (URL) de onde o HTML do modelo será carregado. |
| `req.IsActive` | `*bool` | Não | Define se o modelo passa a ficar ativo (true) ou inativo (false). |
| `req.ReplyTo` | `string` | Não | Novo endereço de e-mail para recebimento de respostas. |
| `req.Sender.Email` | `string` | Não | Novo endereço de e-mail do remetente do modelo. |
| `req.Sender.ID` | `*int64` | Não | Novo identificador numérico de um remetente cadastrado na conta. |
| `req.Sender.Name` | `string` | Não | Novo nome de exibição do remetente do modelo. |
| `req.Subject` | `string` | Não | Nova linha de assunto padrão do modelo. |
| `req.Tag` | `string` | Não | Nova etiqueta usada para categorizar os envios do modelo. |
| `req.TemplateName` | `string` | Não | Novo nome interno do modelo no painel da Brevo. |
| `req.ToField` | `string` | Não | Nova expressão para personalizar o campo Para (To) da mensagem. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
active := true
resp, err := client.TransactionalEmails.UpdateTemplate(ctx, "12", brevo.EmailUpdateTemplateParams{
	Subject:  "Atualizacao do seu pedido",
	IsActive: &active,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

