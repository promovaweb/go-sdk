# Senders (Brevo SDK para Go)

Cadastra, valida, atualiza e remove remetentes autorizados de e-mail e IPs dedicados.

### Senders.Create

Cadastra um novo remetente de e-mail na conta, definindo nome, endereço de envio e IPs dedicados quando aplicável.

**Quando usar:** Ao configurar um novo endereço de disparo de e-mail para campanhas ou mensagens transacionais da empresa.

**Rota da API:** `POST /senders`

```go
func (s *SendersService) Create(ctx context.Context, req CreateSenderParams) (SendersCreateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Email` | `string` | Sim | Endereço de e-mail que aparecerá no campo De (From) das mensagens enviadas. |
| `req.IPs.Domain` | `string` | Sim | Domínio associado a cada IP dedicado vinculado ao remetente. |
| `req.IPs.IP` | `string` | Sim | Endereço de IP dedicado usado para os envios desse remetente. |
| `req.IPs.Weight` | `*int64` | Não | Peso percentual de distribuição de tráfego atribuído a cada IP dedicado. |
| `req.Name` | `string` | Sim | Nome de exibição que os destinatários verão como remetente do e-mail. |

**Retorno:** `(SendersCreateResult, *Response, error)`. Devolve os dados do remetente criado, incluindo o identificador e status de verificação (SendersCreateResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DKIMError` | `bool` | Indica se há erro na configuração de DKIM do remetente (verdadeiro significa configuração pendente ou incorreta). |
| `ID` | `int64` | Identificador numérico único do remetente criado na Brevo. |
| `SPFError` | `bool` | Indica se há erro na configuração de SPF do remetente (verdadeiro significa configuração pendente ou incorreta). |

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
weight := int64(100)
out, _, err := client.Senders.Create(ctx, brevo.CreateSenderParams{
	Name:  "Equipe Exemplo",
	Email: "contato@example.com",
	IPs: []brevo.CreateSenderParamsIPsItem{
		{IP: "203.0.113.10", Domain: "example.com", Weight: &weight},
	},
})
if err != nil {
	return err
}
fmt.Println(out)
```

### Senders.Delete

Remove permanentemente um remetente de e-mail da conta. Esta exclusão não pode ser desfeita.

**Quando usar:** Quando um endereço de envio deixa de ser usado ou pertence a um domínio desativado e deve sair da lista de remetentes.

**Rota da API:** `DELETE /senders/{senderId}`

```go
func (s *SendersService) Delete(ctx context.Context, senderID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `senderID` | `int64` | Sim | Identificador numérico do remetente de e-mail que será excluído. |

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
resp, err := client.Senders.Delete(ctx, 12)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Senders.List

Lista os remetentes de e-mail cadastrados na conta, com filtros opcionais por domínio ou IP dedicado.

**Quando usar:** Para conferir os remetentes autorizados em um domínio ou IP antes de selecionar o endereço de saída de uma campanha.

**Rota da API:** `GET /senders`

```go
func (s *SendersService) List(ctx context.Context, opts *SendersListOptions) (SendersListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.IP` | `string` | Não | Filtra os remetentes vinculados a um endereço de IP dedicado específico. |
| `opts.Domain` | `string` | Não | Filtra os remetentes que utilizam um domínio específico. |

**Retorno:** `(SendersListResult, *Response, error)`. Devolve a lista de remetentes encontrados (SendersListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Senders` | `[]SendersListResultSenderItem` | Lista com os remetentes configurados e seus IPs vinculados. |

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
out, _, err := client.Senders.List(ctx, &brevo.SendersListOptions{
	Domain: "example.com",
})
if err != nil {
	return err
}
fmt.Println(out)
```

### Senders.ListAllIPs

Lista todos os endereços de IP dedicados disponíveis na conta da Brevo.

**Quando usar:** Para consultar todos os endereços IP dedicados contratados na conta antes de vinculá-los a remetentes de e-mail.

**Rota da API:** `GET /senders/ips`

```go
func (s *SendersService) ListAllIPs(ctx context.Context) (SendersListAllIPsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(SendersListAllIPsResult, *Response, error)`. Devolve a lista de IPs dedicados da conta (SendersListAllIPsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `IPs` | `[]SendersListAllIPsResultIPsItem` | Lista de IPs dedicados cadastrados na conta. |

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
out, _, err := client.Senders.ListAllIPs(ctx)
if err != nil {
	return err
}
fmt.Println(out)
```

### Senders.ListIPs

Lista todos os endereços de IP dedicados vinculados a um remetente de e-mail específico.

**Quando usar:** Para verificar quais IPs dedicados estão roteando os envios de um remetente específico durante uma análise de entregabilidade.

**Rota da API:** `GET /senders/{senderId}/ips`

```go
func (s *SendersService) ListIPs(ctx context.Context, senderID int64) (SendersListIPsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `senderID` | `int64` | Sim | Identificador numérico do remetente cujos IPs dedicados serão consultados. |

**Retorno:** `(SendersListIPsResult, *Response, error)`. Devolve a lista de IPs dedicados associados ao remetente (SendersListIPsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `IPs` | `[]SendersListIPsResultIPsItem` | Lista de IPs dedicados associados ao remetente consultado. |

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
out, _, err := client.Senders.ListIPs(ctx, 12)
if err != nil {
	return err
}
fmt.Println(out)
```

### Senders.Update

Atualiza os dados de um remetente de e-mail existente, incluindo nome, endereço e IPs dedicados vinculados.

**Quando usar:** Para alterar o nome de exibição, trocar o endereço ou redistribuir o peso dos IPs dedicados de um remetente já cadastrado.

**Rota da API:** `PUT /senders/{senderId}`

```go
func (s *SendersService) Update(ctx context.Context, senderID int64, req UpdateSenderParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `senderID` | `int64` | Sim | Identificador numérico do remetente que será atualizado. |
| `req.Email` | `string` | Não | Novo endereço de e-mail usado como remetente. |
| `req.IPs.Domain` | `string` | Sim | Domínio associado a cada IP dedicado na nova configuração do remetente. |
| `req.IPs.IP` | `string` | Sim | Endereço de IP dedicado vinculado ao remetente. |
| `req.IPs.Weight` | `*int64` | Não | Peso percentual de distribuição de envios de cada IP dedicado. |
| `req.Name` | `string` | Não | Novo nome de exibição do remetente para os destinatários. |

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
weight := int64(100)
resp, err := client.Senders.Update(ctx, 12, brevo.UpdateSenderParams{
	Name:  "Atendimento Exemplo",
	Email: "suporte@example.com",
	IPs: []brevo.UpdateSenderParamsIPsItem{
		{IP: "203.0.113.10", Domain: "example.com", Weight: &weight},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Senders.ValidateOTP

Confirma e ativa um remetente de e-mail usando o código numérico temporário (OTP) enviado pela Brevo para verificar a posse do endereço.

**Quando usar:** Logo após cadastrar um remetente e receber o código numérico por e-mail, para concluir a verificação e liberar o uso dele.

**Rota da API:** `PUT /senders/{senderId}/validate`

```go
func (s *SendersService) ValidateOTP(ctx context.Context, senderID int64, req SendersValidateOTPParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `senderID` | `int64` | Sim | Identificador numérico do remetente que está sendo validado. |
| `req.OTP` | `int64` | Sim | Código de uso único (OTP) recebido no e-mail do remetente para concluir a validação. |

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
resp, err := client.Senders.ValidateOTP(ctx, 12, brevo.SendersValidateOTPParams{
	OTP: 123456,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

