# Accounts (Asaas SDK para Go)

Criação e administração de subcontas (White Label), chaves de acesso e regras de conta garantia (escrow).

### Accounts.All

Percorre automaticamente todas as páginas de subcontas que atendem aos filtros.

**Quando usar:** Quando precisar sincronizar ou auditar todas as subcontas da conta matriz sem controlar páginas na mão.

**Rota da API:** `GET /v3/accounts`

```go
func (s *AccountsService) All(ctx context.Context, opts AccountListOptions) iter.Seq2[Account, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.CPFCNPJ` | `string` | Não | CPF ou CNPJ, só com números. |
| `opts.Email` | `string` | Não | Endereço de e-mail principal. |
| `opts.Name` | `string` | Não | Nome identificador do item, produto, link, webhook ou titular. |
| `opts.WalletID` | `string` | Não | Código único da carteira Asaas usada em splits e transferências internas. |

**Retorno:** `iter.Seq2[Account, error]`. Retorna um iterador Go (iter.Seq2) sobre as subcontas.

**Erros para tratar:**

- `APIError`: Se receber ErrNoProgress ou ErrTooManyPages, ajuste os filtros ou MaxPages.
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
for item, err := range client.Accounts.All(ctx, asaas.AccountListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Accounts.Create

Cria uma nova subconta no Asaas. A chave da API da subconta é devolvida uma única vez em account.AccessToken.APIKey (tipo Secret): salve com Reveal() imediatamente. Nunca é repetida automaticamente em erro de rede.

**Quando usar:** Ao cadastrar um novo vendedor ou parceiro como subconta White Label na sua plataforma.

**Rota da API:** `POST /v3/accounts`

```go
func (s *AccountsService) Create(ctx context.Context, in AccountCreate) (Account, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Email` | `string` | Sim | Endereço de e-mail principal. |
| `in.LoginEmail` | `*string` | Não | E-mail usado para acessar o painel da subconta, quando diferente do e-mail principal. |
| `in.CPFCNPJ` | `string` | Sim | CPF ou CNPJ, só com números. |
| `in.BirthDate` | `*Date` | Não | Data de nascimento do titular no formato AAAA-MM-DD. |
| `in.CompanyType` | `*string` | Não | Natureza jurídica da empresa (por exemplo, MEI, LIMITED, INDIVIDUAL ou ASSOCIATION). |
| `in.Phone` | `*string` | Não | Telefone fixo com DDD, só com números. |
| `in.MobilePhone` | `string` | Sim | Telefone celular com DDD, só com números. |
| `in.Site` | `*string` | Não | Endereço do site comercial da empresa. |
| `in.IncomeValue` | `Money` | Sim | Faturamento ou renda mensal média informada em reais (obrigatório na abertura de conta). |
| `in.Address` | `string` | Sim | Nome da rua, avenida ou logradouro do endereço. |
| `in.AddressNumber` | `string` | Sim | Número do imóvel no endereço. |
| `in.Complement` | `*string` | Não | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `in.Province` | `string` | Sim | Bairro ou distrito do endereço. |
| `in.PostalCode` | `string` | Sim | CEP do endereço, só com números. |
| `in.TaxRegime` | `*string` | Não | Código do regime tributário da empresa. |
| `in.AccessTokenConfig.Name` | `*string` | Não | Nome identificador do item, produto, link, webhook ou titular. |
| `in.AccessTokenConfig.ExpirationDate` | `*string` | Não | Data e hora de expiração ou validade. |
| `in.AccessTokenConfig.Permissions.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.AccessTokenConfig.Permissions.Scope` | `string` | Sim | Escopo de acesso concedido na permissão do token (obrigatório). |
| `in.Webhooks.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Webhooks.URL` | `string` | Sim | Endereço HTTPS público do seu servidor que vai receber os webhooks (obrigatório). |
| `in.Webhooks.Email` | `string` | Sim | Endereço de e-mail principal. |
| `in.Webhooks.Enabled` | `bool` | Sim | Indica se o recurso, regra ou webhook está ativo. |
| `in.Webhooks.Interrupted` | `bool` | Sim | Indica se a fila de entrega do webhook está pausada por falhas consecutivas. |
| `in.Webhooks.APIVersion` | `*int` | Não | Versão da API usada no formato dos eventos enviados pelo webhook (por exemplo, 3). |
| `in.Webhooks.AuthToken` | `Secret` | Não | Token secreto enviado pelo Asaas no cabeçalho asaas-access-token das entregas de webhook (protegido em Secret). |
| `in.Webhooks.SendType` | `WebhookSendType` | Sim | Modo de envio dos eventos do webhook: SEQUENTIALLY (em ordem) ou NON_SEQUENTIALLY (em paralelo). |
| `in.Webhooks.Events` | `[]WebhookEventType` | Sim | Lista de tipos de eventos assinados pelo webhook. |

**Retorno:** `(Account, *Response, error)`. Retorna a subconta criada com walletId e chave de acesso inicial.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Name` | `string` | Nome identificador do item, produto, link, webhook ou titular. |
| `Email` | `string` | Endereço de e-mail principal. |
| `LoginEmail` | `string` | E-mail usado para acessar o painel da subconta, quando diferente do e-mail principal. |
| `Phone` | `string` | Telefone fixo com DDD, só com números. |
| `MobilePhone` | `string` | Telefone celular com DDD, só com números. |
| `Address` | `string` | Nome da rua, avenida ou logradouro do endereço. |
| `AddressNumber` | `string` | Número do imóvel no endereço. |
| `Complement` | `string` | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `Province` | `string` | Bairro ou distrito do endereço. |
| `PostalCode` | `string` | CEP do endereço, só com números. |
| `CPFCNPJ` | `string` | CPF ou CNPJ, só com números. |
| `BirthDate` | `Date` | Data de nascimento do titular no formato AAAA-MM-DD. |
| `PersonType` | `PersonType` | Tipo de pessoa: FISICA (CPF) ou JURIDICA (CNPJ). |
| `CompanyType` | `string` | Natureza jurídica da empresa (por exemplo, MEI, LIMITED, INDIVIDUAL ou ASSOCIATION). |
| `City` | `int` | Código numérico interno da cidade no Asaas (ou objeto completo da cidade). |
| `State` | `string` | Sigla do estado brasileiro com duas letras (por exemplo, SP ou RJ). |
| `Country` | `string` | Nome do país do endereço. |
| `TradingName` | `string` | Nome fantasia da empresa. |
| `Site` | `string` | Endereço do site comercial da empresa. |
| `TaxRegime` | `string` | Código do regime tributário da empresa. |
| `WalletID` | `string` | Código único da carteira Asaas usada em splits e transferências internas. |
| `AccountNumber` | `*AccountNumber` | Número de agência, conta e dígito da conta digital Asaas. |
| `CommercialInfoExpiration` | `*CommercialInfoExpiration` | Datas de validade e renovação dos dados comerciais. |
| `AccessToken` | `*AccountAccessToken` | Chave de acesso inicial gerada apenas na criação da subconta, protegida em Secret. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise CPF/CNPJ, e-mail, faturamento e tipo de empresa. Em erro de rede ou 5xx, consulte List por CPF/CNPJ antes de tentar novamente.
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
renda, _ := asaas.ParseMoney("25000.00", asaas.BRL)
sub, _, err := client.Accounts.Create(ctx, asaas.AccountCreate{
	Name:        "Loja Exemplo Ltda",
	Email:       "subconta@example.com",
	CPFCNPJ:     "11222333000181",
	MobilePhone: "11999990000",
	IncomeValue: renda,
})
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.WalletID)
```

### Accounts.CreateAccessToken

Gera uma nova chave de acesso de API para uma subconta. A chave bruta só é devolvida nesta resposta em token.APIKey (Secret): grave imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Quando precisar emitir uma nova chave de API dedicada para integrar uma subconta.

**Rota da API:** `POST /v3/accounts/{id}/accessTokens`

```go
func (s *AccountsService) CreateAccessToken(ctx context.Context, id string, in AccountAccessTokenCreate) (AccountAccessToken, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |
| `in.Name` | `*string` | Não | Nome identificador do item, produto, link, webhook ou titular. |
| `in.ExpirationDate` | `*string` | Não | Data e hora de expiração ou validade. |
| `in.Permissions.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Permissions.Scope` | `string` | Sim | Escopo de acesso concedido na permissão do token (obrigatório). |

**Retorno:** `(AccountAccessToken, *Response, error)`. Retorna os metadados do token e a chave bruta em Secret.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Name` | `string` | Nome identificador do item, produto, link, webhook ou titular. |
| `APIKey` | `Secret` | Chave de API bruta devolvida uma única vez, protegida em Secret. Salve imediatamente com Reveal(). |
| `Enabled` | `bool` | Indica se o recurso, regra ou webhook está ativo. |
| `DateCreated` | `string` | Data (ou data e hora) de criação do registro no Asaas. |
| `ExpirationDate` | `string` | Data e hora de expiração ou validade. |
| `ProjectedExpirationDateByLackOfUse` | `Date` | Data prevista para o token expirar caso fique sem uso (AAAA-MM-DD). |
| `DisabledReason` | `string` | Motivo pelo qual o recurso ou token foi desativado. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira o nome, a data de expiração e o formato dos IPs.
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
nome := "Integracao ERP"
tok, _, err := client.Accounts.CreateAccessToken(ctx, "acc_000001234567", asaas.AccountAccessTokenCreate{
	Name: &nome,
})
if err != nil {
	return err
}
fmt.Println(tok.ID)
```

### Accounts.Delete

Encerra uma subconta não-BaaS. Atenção: o encerramento da subconta não pode ser desfeito. Nunca é repetida automaticamente.

**Quando usar:** Ao encerrar definitivamente uma subconta não-BaaS que não será mais utilizada.

**Rota da API:** `DELETE /v3/accounts/{id}`

```go
func (s *AccountsService) Delete(ctx context.Context, id string) (AccountDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta a encerrar. |

**Retorno:** `(AccountDeleteResult, *Response, error)`. Retorna confirmação do encerramento da subconta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique se há pendências ou saldo bloqueando o encerramento.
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
res, _, err := client.Accounts.Delete(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.DeleteAccessToken

Revoga definitivamente uma chave de acesso de subconta. Atenção: integrações que usam esta chave param de funcionar imediatamente e a revogação não pode ser desfeita. Nunca é repetida automaticamente.

**Quando usar:** Em caso de vazamento, troca de integração ou desligamento definitivo de uma chave de acesso.

**Rota da API:** `DELETE /v3/accounts/{id}/accessTokens/{accessTokenId}`

```go
func (s *AccountsService) DeleteAccessToken(ctx context.Context, id, accessTokenID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |
| `accessTokenID` | `string` | Sim | Código do token a revogar. |

**Retorno:** `(*Response, error)`. Retorna os metadados HTTP confirmando a revogação.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se o token já foi revogado.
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
resp, err := client.Accounts.DeleteAccessToken(ctx, "acc_000001234567", "tok_000001234567")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Accounts.FinishEscrow

Libera antecipadamente um valor retido em conta garantia (escrow). Atenção: libera dinheiro retido para a conta destino e não pode ser desfeito. Nunca é repetida automaticamente.

**Quando usar:** Quando a entrega foi confirmada e você quer liberar o valor retido em garantia antes do prazo.

**Rota da API:** `POST /v3/escrow/{id}/finish`

```go
func (s *AccountsService) FinishEscrow(ctx context.Context, escrowID string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `escrowID` | `string` | Sim | Código da retenção em garantia a liberar. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada após a liberação da garantia.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API (sempre "payment"). |
| `ID` | `string` | Código único da cobrança no Asaas (por exemplo, pay_080225913252). |
| `DateCreated` | `Date` | Data em que a cobrança foi criada (AAAA-MM-DD). |
| `Customer` | `string` | Código do cliente vinculado à cobrança. |
| `Subscription` | `string` | Código da assinatura que gerou esta cobrança, quando recorrente. |
| `Installment` | `string` | Código do parcelamento ao qual esta parcela pertence, quando parcelada. |
| `CheckoutSession` | `string` | Código da sessão de checkout que originou a cobrança, quando houver. |
| `PaymentLink` | `string` | Código do link de pagamento que gerou esta cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido que entra na sua conta após descontar taxas do Asaas. |
| `OriginalValue` | `*Money` | Valor original antes de acréscimos de juros, multa ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso no pagamento. |
| `Description` | `string` | Descrição da cobrança exibida na fatura do cliente. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança (boleto, cartão, Pix ou escolha do cliente). |
| `CreditCard` | `*CreditCardInfo` | Dados resumidos do cartão usado (últimos dígitos, bandeira e token), quando paga no cartão. |
| `CanBePaidAfterDueDate` | `bool` | Indica se a cobrança ainda aceita pagamento após a data de vencimento. |
| `PixTransaction` | `string` | Código da transação Pix vinculada ao pagamento, quando paga via Pix. |
| `PixQrCodeID` | `string` | Código do QR Code Pix estático que originou a cobrança, quando houver. |
| `Status` | `PaymentStatus` | Situação atual da cobrança (pendente, recebida, vencida, estornada, etc.). |
| `DueDate` | `Date` | Data de vencimento atual da cobrança (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original definida quando a cobrança foi criada. |
| `PaymentDate` | `Date` | Data em que o pagamento foi compensado no Asaas. |
| `ClientPaymentDate` | `Date` | Data em que o cliente final efetivamente realizou o pagamento. |
| `InstallmentNumber` | `*int` | Número desta parcela dentro de um parcelamento (por exemplo, 2 de 6). |
| `InvoiceURL` | `string` | Link público da fatura hospedada no Asaas para enviar ao cliente. |
| `InvoiceNumber` | `string` | Número sequencial da fatura gerado pelo Asaas. |
| `ExternalReference` | `string` | Código da cobrança ou do pedido no seu sistema interno. |
| `Deleted` | `bool` | Indica se a cobrança foi removida (exclusão lógica). |
| `Anticipated` | `bool` | Indica se o recebimento desta cobrança já foi antecipado. |
| `Anticipable` | `bool` | Indica se esta cobrança está elegível para antecipação. |
| `CreditDate` | `Date` | Data em que o valor líquido foi creditado no saldo disponível da conta. |
| `EstimatedCreditDate` | `Date` | Data prevista para o valor líquido cair no saldo disponível. |
| `TransactionReceiptURL` | `string` | Link para o comprovante de pagamento após a confirmação. |
| `NossoNumero` | `string` | Número de identificação do boleto no banco emissor. |
| `BankSlipURL` | `string` | Link direto para baixar ou imprimir o PDF do boleto bancário. |
| `Discount` | `*PaymentDiscount` | Configuração de desconto aplicado a esta cobrança. |
| `Fine` | `*PaymentFine` | Configuração de multa por atraso aplicada a esta cobrança. |
| `Interest` | `*PaymentInterest` | Configuração de juros mensais por atraso aplicada a esta cobrança. |
| `Split` | `[]PaymentSplit` | Lista de regras de divisão (split) configuradas nesta cobrança. |
| `PostalService` | `bool` | Indica se o boleto é enviado pelos Correios ao endereço do cliente. |
| `DaysAfterDueDateToRegistrationCancellation` | `*int` | Quantidade de dias após o vencimento para cancelar automaticamente o registro do boleto. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação no cartão, quando a cobrança sofreu chargeback. |
| `Escrow` | `*PaymentEscrow` | Detalhes da retenção em conta garantia, quando aplicável. |
| `Refunds` | `[]PaymentRefund` | Lista de estornos registrados nesta cobrança. |
| `ThreeDSecureChallengeURL` | `string` | URL de autenticação 3D Secure que o cliente precisa concluir no banco emissor do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound ou ErrBadRequest, confirme se a garantia ainda está ativa.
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
res, _, err := client.Accounts.FinishEscrow(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.Get

Consulta os dados de uma subconta pelo código dela no Asaas.

**Quando usar:** Quando você já tem o código da subconta e precisa consultar status, carteira ou dados cadastrais dela.

**Rota da API:** `GET /v3/accounts/{id}`

```go
func (s *AccountsService) Get(ctx context.Context, id string) (Account, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da subconta no Asaas. |

**Retorno:** `(Account, *Response, error)`. Retorna os dados cadastrais e walletId da subconta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Name` | `string` | Nome identificador do item, produto, link, webhook ou titular. |
| `Email` | `string` | Endereço de e-mail principal. |
| `LoginEmail` | `string` | E-mail usado para acessar o painel da subconta, quando diferente do e-mail principal. |
| `Phone` | `string` | Telefone fixo com DDD, só com números. |
| `MobilePhone` | `string` | Telefone celular com DDD, só com números. |
| `Address` | `string` | Nome da rua, avenida ou logradouro do endereço. |
| `AddressNumber` | `string` | Número do imóvel no endereço. |
| `Complement` | `string` | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `Province` | `string` | Bairro ou distrito do endereço. |
| `PostalCode` | `string` | CEP do endereço, só com números. |
| `CPFCNPJ` | `string` | CPF ou CNPJ, só com números. |
| `BirthDate` | `Date` | Data de nascimento do titular no formato AAAA-MM-DD. |
| `PersonType` | `PersonType` | Tipo de pessoa: FISICA (CPF) ou JURIDICA (CNPJ). |
| `CompanyType` | `string` | Natureza jurídica da empresa (por exemplo, MEI, LIMITED, INDIVIDUAL ou ASSOCIATION). |
| `City` | `int` | Código numérico interno da cidade no Asaas (ou objeto completo da cidade). |
| `State` | `string` | Sigla do estado brasileiro com duas letras (por exemplo, SP ou RJ). |
| `Country` | `string` | Nome do país do endereço. |
| `TradingName` | `string` | Nome fantasia da empresa. |
| `Site` | `string` | Endereço do site comercial da empresa. |
| `TaxRegime` | `string` | Código do regime tributário da empresa. |
| `WalletID` | `string` | Código único da carteira Asaas usada em splits e transferências internas. |
| `AccountNumber` | `*AccountNumber` | Número de agência, conta e dígito da conta digital Asaas. |
| `CommercialInfoExpiration` | `*CommercialInfoExpiration` | Datas de validade e renovação dos dados comerciais. |
| `AccessToken` | `*AccountAccessToken` | Chave de acesso inicial gerada apenas na criação da subconta, protegida em Secret. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da subconta. Se receber ErrForbidden, verifique se a chave pertence à conta matriz.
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
res, _, err := client.Accounts.Get(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.GetDefaultEscrowConfig

Consulta a configuração padrão de conta garantia (escrow) aplicada às subcontas.

**Quando usar:** Para conferir quantos dias os valores ficam retidos por padrão nas novas subcontas.

**Rota da API:** `GET /v3/accounts/escrow`

```go
func (s *AccountsService) GetDefaultEscrowConfig(ctx context.Context) (AccountEscrowConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |

**Retorno:** `(AccountEscrowConfig, *Response, error)`. Retorna os dias de retenção e status padrão da conta garantia.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DaysToExpire` | `int` | Prazo em dias até expirar (pré-autorização de cartão ou retenção em conta garantia). |
| `Enabled` | `*bool` | Indica se o recurso, regra ou webhook está ativo. |
| `IsFeePayer` | `*bool` | Define se a subconta arca com a tarifa de conta garantia (escrow). |

**Erros para tratar:**

- `APIError`: Se receber ErrForbidden, confirme se o recurso de conta garantia está habilitado na conta matriz.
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
res, _, err := client.Accounts.GetDefaultEscrowConfig(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.GetEscrowConfig

Consulta a configuração de conta garantia (escrow) de uma subconta específica.

**Quando usar:** Para verificar a regra específica de conta garantia configurada em uma subconta.

**Rota da API:** `GET /v3/accounts/{id}/escrow`

```go
func (s *AccountsService) GetEscrowConfig(ctx context.Context, id string) (AccountEscrowConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |

**Retorno:** `(AccountEscrowConfig, *Response, error)`. Retorna as regras de retenção em garantia da subconta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DaysToExpire` | `int` | Prazo em dias até expirar (pré-autorização de cartão ou retenção em conta garantia). |
| `Enabled` | `*bool` | Indica se o recurso, regra ou webhook está ativo. |
| `IsFeePayer` | `*bool` | Define se a subconta arca com a tarifa de conta garantia (escrow). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da subconta.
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
res, _, err := client.Accounts.GetEscrowConfig(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.GetPaymentEscrow

Consulta o estado da retenção em conta garantia (escrow) de uma cobrança específica.

**Quando usar:** Para checar se o valor de uma venda ainda está retido em garantia ou quando será liberado.

**Rota da API:** `GET /v3/payments/{id}/escrow`

```go
func (s *AccountsService) GetPaymentEscrow(ctx context.Context, paymentID string) (PaymentEscrow, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(PaymentEscrow, *Response, error)`. Retorna status, validade e motivo de encerramento da garantia da cobrança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro de retenção em garantia. |
| `Status` | `EscrowStatus` | Situação da retenção (ACTIVE enquanto o valor está retido ou DONE quando encerrada). |
| `ExpirationDate` | `Date` | Data prevista para liberação automática do valor retido. |
| `FinishDate` | `Date` | Data em que a retenção foi efetivamente encerrada. |
| `FinishReason` | `EscrowFinishReason` | Motivo pelo qual a retenção em garantia foi encerrada. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, verifique se a cobrança possui retenção em garantia.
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
res, _, err := client.Accounts.GetPaymentEscrow(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.List

Lista em páginas as subcontas vinculadas à sua conta matriz.

**Quando usar:** Quando quiser exibir uma página de subcontas filtrando por CPF/CNPJ, e-mail, nome ou carteira.

**Rota da API:** `GET /v3/accounts`

```go
func (s *AccountsService) List(ctx context.Context, opts AccountListOptions) (Page[Account], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.CPFCNPJ` | `string` | Não | CPF ou CNPJ, só com números. |
| `opts.Email` | `string` | Não | Endereço de e-mail principal. |
| `opts.Name` | `string` | Não | Nome identificador do item, produto, link, webhook ou titular. |
| `opts.WalletID` | `string` | Não | Código único da carteira Asaas usada em splits e transferências internas. |

**Retorno:** `(Page[Account], *Response, error)`. Retorna uma página com as subcontas encontradas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrForbidden, confirme se a conta autenticada possui subcontas habilitadas.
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
page, _, err := client.Accounts.List(ctx, asaas.AccountListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Accounts.ListAccessTokens

Lista as chaves de acesso (API keys) cadastradas em uma subconta.

**Quando usar:** Para auditar quais chaves de API existem atualmente em uma subconta.

**Rota da API:** `GET /v3/accounts/{id}/accessTokens`

```go
func (s *AccountsService) ListAccessTokens(ctx context.Context, id string) (AccountAccessTokenList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |

**Retorno:** `(AccountAccessTokenList, *Response, error)`. Retorna a lista de tokens da subconta (sem expor a chave secreta original).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessTokens` | `[]AccountAccessToken` | Lista de tokens de acesso cadastrados na subconta. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da subconta.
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
res, _, err := client.Accounts.ListAccessTokens(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Accounts.ResendActivationLink

Reenvia o link de ativação por e-mail para o responsável de uma subconta não-BaaS. Atenção: envia e-mail ao titular da subconta. Nunca é repetida automaticamente.

**Quando usar:** Quando o titular da subconta não recebeu ou deixou expirar o e-mail de ativação.

**Rota da API:** `POST /v3/accounts/{id}/resendActivationLink`

```go
func (s *AccountsService) ResendActivationLink(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |

**Retorno:** `(*Response, error)`. Retorna os metadados HTTP confirmando o reenvio.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da subconta.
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
resp, err := client.Accounts.ResendActivationLink(ctx, "acc_000001234567")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Accounts.SaveDefaultEscrowConfig

Salva a configuração padrão de conta garantia (escrow) para novas subcontas. Nunca é repetida automaticamente.

**Quando usar:** Ao definir ou ajustar a política padrão de conta garantia aplicada a todas as subcontas.

**Rota da API:** `POST /v3/accounts/escrow`

```go
func (s *AccountsService) SaveDefaultEscrowConfig(ctx context.Context, in AccountEscrowConfig) (AccountEscrowConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.DaysToExpire` | `int` | Sim | Prazo em dias até expirar (pré-autorização de cartão ou retenção em conta garantia). |
| `in.Enabled` | `*bool` | Não | Indica se o recurso, regra ou webhook está ativo. |
| `in.IsFeePayer` | `*bool` | Não | Define se a subconta arca com a tarifa de conta garantia (escrow). |

**Retorno:** `(AccountEscrowConfig, *Response, error)`. Retorna a configuração padrão salva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DaysToExpire` | `int` | Prazo em dias até expirar (pré-autorização de cartão ou retenção em conta garantia). |
| `Enabled` | `*bool` | Indica se o recurso, regra ou webhook está ativo. |
| `IsFeePayer` | `*bool` | Define se a subconta arca com a tarifa de conta garantia (escrow). |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise os dias de expiração e parâmetros enviados.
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
ativo := true
cfg, _, err := client.Accounts.SaveDefaultEscrowConfig(ctx, asaas.AccountEscrowConfig{
	DaysToExpire: 15,
	Enabled:      &ativo,
})
if err != nil {
	return err
}
fmt.Println(cfg.DaysToExpire)
```

### Accounts.SaveEscrowConfig

Cria ou atualiza a configuração de conta garantia (escrow) de uma subconta específica. Nunca é repetida automaticamente.

**Quando usar:** Quando uma subconta precisa de prazo de retenção ou cobrança de tarifa de garantia diferente do padrão.

**Rota da API:** `POST /v3/accounts/{id}/escrow`

```go
func (s *AccountsService) SaveEscrowConfig(ctx context.Context, id string, in AccountEscrowConfig) (AccountEscrowConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |
| `in.DaysToExpire` | `int` | Sim | Prazo em dias até expirar (pré-autorização de cartão ou retenção em conta garantia). |
| `in.Enabled` | `*bool` | Não | Indica se o recurso, regra ou webhook está ativo. |
| `in.IsFeePayer` | `*bool` | Não | Define se a subconta arca com a tarifa de conta garantia (escrow). |

**Retorno:** `(AccountEscrowConfig, *Response, error)`. Retorna a configuração salva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DaysToExpire` | `int` | Prazo em dias até expirar (pré-autorização de cartão ou retenção em conta garantia). |
| `Enabled` | `*bool` | Indica se o recurso, regra ou webhook está ativo. |
| `IsFeePayer` | `*bool` | Define se a subconta arca com a tarifa de conta garantia (escrow). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound ou ErrBadRequest, confira o código da subconta e os parâmetros.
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
ativo := true
cfg, _, err := client.Accounts.SaveEscrowConfig(ctx, "acc_000001234567", asaas.AccountEscrowConfig{
	DaysToExpire: 10,
	Enabled:      &ativo,
})
if err != nil {
	return err
}
fmt.Println(cfg.DaysToExpire)
```

### Accounts.UpdateAccessToken

Altera nome, validade, status ou lista de IPs de um token de acesso de subconta. Nunca é repetida automaticamente.

**Quando usar:** Para renomear, alterar permissões, estender validade ou desativar uma chave de acesso existente.

**Rota da API:** `PUT /v3/accounts/{id}/accessTokens/{accessTokenId}`

```go
func (s *AccountsService) UpdateAccessToken(ctx context.Context, id, accessTokenID string, in AccountAccessTokenUpdate) (AccountAccessToken, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da subconta. |
| `accessTokenID` | `string` | Sim | Código do token de acesso a alterar. |
| `in.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Enabled` | `bool` | Sim | Indica se o recurso, regra ou webhook está ativo. |
| `in.ExpirationDate` | `string` | Sim | Data e hora de expiração ou validade. |
| `in.Permissions.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Permissions.Scope` | `string` | Sim | Escopo de acesso concedido na permissão do token (obrigatório). |

**Retorno:** `(AccountAccessToken, *Response, error)`. Retorna os metadados atualizados do token.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Name` | `string` | Nome identificador do item, produto, link, webhook ou titular. |
| `APIKey` | `Secret` | Chave de API bruta devolvida uma única vez, protegida em Secret. Salve imediatamente com Reveal(). |
| `Enabled` | `bool` | Indica se o recurso, regra ou webhook está ativo. |
| `DateCreated` | `string` | Data (ou data e hora) de criação do registro no Asaas. |
| `ExpirationDate` | `string` | Data e hora de expiração ou validade. |
| `ProjectedExpirationDateByLackOfUse` | `Date` | Data prevista para o token expirar caso fique sem uso (AAAA-MM-DD). |
| `DisabledReason` | `string` | Motivo pelo qual o recurso ou token foi desativado. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira os códigos da subconta e do token.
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
tok, _, err := client.Accounts.UpdateAccessToken(ctx, "acc_000001234567", "tok_000001234567", asaas.AccountAccessTokenUpdate{
	Name:    "Integracao ERP Principal",
	Enabled: true,
})
if err != nil {
	return err
}
fmt.Println(tok.Name, tok.Enabled)
```

