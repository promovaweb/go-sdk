# Wallet (Brevo SDK para Go)

Gerencia carteiras digitais (Apple Wallet e Google Wallet) associadas ao programa de fidelidade.

### Wallet.GetPassInstallURL

Gera ou obtém o link de instalação de um cartão de carteira digital (Apple Wallet ou Google Wallet) para um contato específico.

**Quando usar:** Para enviar ao cliente o link direto de instalação do cartão fidelidade no celular por e-mail, SMS ou aplicativo.

**Rota da API:** `GET /wallet/passes/{passId}/installUrl/{contactId}`

```go
func (s *WalletService) GetPassInstallURL(ctx context.Context, passID string, contactID string, opts *WalletGetPassInstallURLOptions) (WalletPassInstallURL, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `passID` | `string` | Sim | Identificador do modelo de cartão (pass) configurado na carteira digital. |
| `contactID` | `string` | Sim | Identificador do contato que vai instalar o cartão na carteira digital. |
| `opts.ByExtID` | `*bool` | Não | Quando verdadeiro, indica que o identificador informado do contato é um ID externo (ext_id) em vez do ID interno da Brevo. |

**Retorno:** `(WalletPassInstallURL, *Response, error)`. Devolve o link de instalação do cartão (WalletPassInstallURL), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `URL` | `string` | Endereço web que permite ao contato instalar o passe na carteira digital do celular. |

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
byExt := false
res, _, err := client.Wallet.GetPassInstallURL(ctx, "pass-01", "101", &brevo.WalletGetPassInstallURLOptions{
	ByExtID: &byExt,
})
if err != nil {
	return err
}
fmt.Println(res.URL)
```

### Wallet.RedeemPass

Registra a leitura ou o resgate de um cartão de carteira digital instalado pelo cliente, podendo gravar o valor gasto e dados do atendimento. Esta operação movimenta registros de fidelidade e consumo do cliente.

**Quando usar:** No caixa ou ponto de atendimento, ao validar a leitura do cartão digital e registrar o valor gasto pelo cliente.

**Rota da API:** `POST /wallet/passes/{installationId}/redeem`

```go
func (s *WalletService) RedeemPass(ctx context.Context, installationID string, req WalletPassRedeemParams) (WalletPassRedeemResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `installationID` | `string` | Sim | Identificador único da instalação do cartão na carteira digital do cliente. |
| `req.AmountSpent` | `Decimal` | Não | Valor gasto pelo cliente durante a visita ou compra registrada. |
| `req.CustomData` | `map[string]any` | Não | Pares livres de chave e valor gravados nas propriedades do evento de leitura para uso em automações e segmentação. |
| `req.EventTag` | `string` | Não | Etiqueta livre que identifica o contexto ou tipo de evento da leitura do cartão. |
| `req.Location` | `string` | Não | Local ou loja onde o cartão foi lido ou resgatado. |

**Retorno:** `(WalletPassRedeemResult, *Response, error)`. Devolve a confirmação indicando se a leitura ou o resgate foi gravado (WalletPassRedeemResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem legível confirmando o resultado do registro. |
| `Success` | `bool` | Indica se a leitura ou o resgate do passe foi gravado com sucesso. |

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
amount, err := brevo.ParseDecimal("89.90")
if err != nil {
	return err
}
res, _, err := client.Wallet.RedeemPass(ctx, "inst-01", brevo.WalletPassRedeemParams{
	AmountSpent: amount,
	EventTag:    "compra_loja",
	Location:    "Loja Centro",
})
if err != nil {
	return err
}
fmt.Println(res.Success, res.Message)
```

