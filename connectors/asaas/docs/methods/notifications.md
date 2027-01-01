# Notifications (Asaas SDK para Go)

Atualização individual ou em lote das regras de notificação (e-mail, SMS, WhatsApp e telefone) enviadas aos clientes.

### Notifications.Update

Altera uma regra específica de notificação de um cliente. Atenção: habilitar canais faz o Asaas enviar avisos ao cliente final nos eventos configurados. Nunca é repetida automaticamente.

**Quando usar:** Para ligar, desligar ou mudar a antecedência de uma regra específica de aviso ao cliente.

**Rota da API:** `PUT /v3/notifications/{id}`

```go
func (s *NotificationsService) Update(ctx context.Context, id string, in NotificationUpdate) (CustomerNotification, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da regra de notificação (obtido em Customers.ListNotifications). |
| `in.Enabled` | `*bool` | Não | Indica se o recurso, regra ou webhook está ativo. |
| `in.EmailEnabledForProvider` | `*bool` | Não | Liga (true) ou desliga (false) o envio de e-mail para você (emissor). |
| `in.SMSEnabledForProvider` | `*bool` | Não | Liga (true) ou desliga (false) o envio de SMS para você (emissor). |
| `in.EmailEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) o envio de e-mail para o cliente final. |
| `in.SMSEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) o envio de SMS ao cliente final. |
| `in.PhoneCallEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) ligação telefônica automática ao cliente final. |
| `in.WhatsAppEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) o envio de mensagens de WhatsApp ao cliente final. |
| `in.ScheduleOffset` | `*int` | Não | Dias de antecedência ou atraso em relação ao vencimento para disparar o aviso. |

**Retorno:** `(CustomerNotification, *Response, error)`. Retorna a regra de notificação atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API (sempre "notification"). |
| `ID` | `string` | Código único da regra de notificação no Asaas. |
| `Customer` | `string` | Código do cliente dono desta regra de notificação. |
| `Enabled` | `bool` | Indica se esta regra de notificação está ativa. |
| `EmailEnabledForProvider` | `bool` | Indica se você (emissor da cobrança) recebe e-mail neste evento. |
| `SMSEnabledForProvider` | `bool` | Indica se você (emissor da cobrança) recebe SMS neste evento. |
| `EmailEnabledForCustomer` | `bool` | Indica se o cliente final recebe e-mail neste evento. |
| `SMSEnabledForCustomer` | `bool` | Indica se o cliente final recebe SMS neste evento. |
| `PhoneCallEnabledForCustomer` | `bool` | Indica se o cliente final recebe ligação telefônica automática neste evento. |
| `WhatsAppEnabledForCustomer` | `bool` | Indica se o cliente final recebe mensagem no WhatsApp neste evento. |
| `Event` | `NotificationEvent` | Momento da cobrança que dispara este aviso (por exemplo, criação, vencimento ou atraso). |
| `ScheduleOffset` | `int` | Quantidade de dias antes ou depois do vencimento para disparar o aviso. |
| `Deleted` | `bool` | Indica se a regra de notificação foi removida. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, liste as notificações do cliente com Customers.ListNotifications para confirmar o código.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
desligado := false
notif, _, err := client.Notifications.Update(ctx, "not_000001234567", asaas.NotificationUpdate{
	SMSEnabledForCustomer: &desligado,
})
if err != nil {
	return err
}
fmt.Println(notif.ID, notif.SMSEnabledForCustomer)
```

### Notifications.UpdateBatch

Altera várias regras de notificação de um cliente em uma única chamada. Atenção: habilitar canais faz o Asaas enviar avisos ao cliente final. Nunca é repetida automaticamente.

**Quando usar:** Para ajustar de uma só vez vários eventos de notificação (e-mail, SMS, WhatsApp) de um cliente.

**Rota da API:** `PUT /v3/notifications/batch`

```go
func (s *NotificationsService) UpdateBatch(ctx context.Context, in NotificationBatchUpdate) (NotificationBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Customer` | `string` | Sim | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `in.Notifications.ID` | `string` | Sim | Código único do registro no Asaas. |
| `in.Notifications.Enabled` | `*bool` | Não | Indica se o recurso, regra ou webhook está ativo. |
| `in.Notifications.EmailEnabledForProvider` | `*bool` | Não | Liga (true) ou desliga (false) o envio de e-mail para você (emissor). |
| `in.Notifications.SMSEnabledForProvider` | `*bool` | Não | Liga (true) ou desliga (false) o envio de SMS para você (emissor). |
| `in.Notifications.EmailEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) o envio de e-mail para o cliente final. |
| `in.Notifications.SMSEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) o envio de SMS ao cliente final. |
| `in.Notifications.PhoneCallEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) ligação telefônica automática ao cliente final. |
| `in.Notifications.WhatsAppEnabledForCustomer` | `*bool` | Não | Liga (true) ou desliga (false) o envio de mensagens de WhatsApp ao cliente final. |
| `in.Notifications.ScheduleOffset` | `*int` | Não | Dias de antecedência ou atraso em relação ao vencimento para disparar o aviso. |

**Retorno:** `(NotificationBatchResult, *Response, error)`. Retorna a lista de regras atualizadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Notifications` | `[]CustomerNotification` | Lista de regras de notificação incluídas na atualização em lote. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confirme se todos os IDs pertencem ao cliente informado.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
desligado := false
res, _, err := client.Notifications.UpdateBatch(ctx, asaas.NotificationBatchUpdate{
	Customer: "cus_000005401844",
	Notifications: []asaas.NotificationBatchItem{{
		ID:                    "not_000001234567",
		SMSEnabledForCustomer: &desligado,
	}},
})
if err != nil {
	return err
}
fmt.Println(len(res.Notifications))
```

