# Customers (Asaas SDK para Go)

Cadastro e consulta de clientes (pessoas físicas e empresas) para quem você emite cobranças no Asaas.

### Customers.All

Percorre automaticamente todas as páginas de clientes que atendem aos filtros informados, sem precisar controlar deslocamento manualmente.

**Quando usar:** Para sincronizar toda a base de clientes com seu CRM ou ERP sem controlar páginas manualmente.

**Rota da API:** `GET /v3/customers`

```go
func (s *CustomersService) All(ctx context.Context, opts CustomerListOptions) iter.Seq2[Customer, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Name` | `string` | Não | Filtra clientes cujo nome contém o texto informado. |
| `opts.Email` | `string` | Não | Filtra clientes pelo endereço de e-mail exato. |
| `opts.CPFCNPJ` | `string` | Não | Filtra clientes pelo CPF ou CNPJ exato, só com números. |
| `opts.GroupName` | `string` | Não | Filtra clientes que pertencem ao grupo informado. |
| `opts.ExternalReference` | `string` | Não | Filtra clientes pelo código cadastrado no seu sistema. |

**Retorno:** `iter.Seq2[Customer, error]`. Retorna um iterador Go (iter.Seq2) que entrega um cliente por vez até acabar a lista ou ocorrer erro.

**Erros para tratar:**

- `APIError`: Se receber ErrNoProgress ou ErrTooManyPages, interrompa a leitura e ajuste os filtros ou MaxPages. Em erros de rede ou autenticação, confira conexão e chave da API.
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
for item, err := range client.Customers.All(ctx, asaas.CustomerListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Customers.AllNotifications

Percorre automaticamente todas as regras de notificação de um cliente, página por página.

**Quando usar:** Para percorrer todas as regras de aviso configuradas em um cliente sem paginar manualmente.

**Rota da API:** `GET /v3/customers/{id}/notifications`

```go
func (s *CustomersService) AllNotifications(ctx context.Context, id string, opts ListOptions) iter.Seq2[CustomerNotification, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do cliente no Asaas (por exemplo, cus_000005401844). |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |

**Retorno:** `iter.Seq2[CustomerNotification, error]`. Retorna um iterador Go (iter.Seq2) que entrega uma regra de notificação por vez.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do cliente. Em erro de rede ou paginação, ajuste os filtros ou tente novamente.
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
for item, err := range client.Customers.AllNotifications(ctx, "cus_000005401844", asaas.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Customers.Create

Cadastra um novo cliente no Asaas. Atenção: o Asaas permite clientes duplicados com o mesmo CPF/CNPJ e não tem chave de idempotência, por isso o SDK nunca repete esta chamada sozinho em erro de rede. Se NotificationDisabled não for marcado como true, o cliente pode receber avisos automáticos do Asaas quando você criar cobranças para ele.

**Quando usar:** Antes de emitir a primeira cobrança para um comprador que ainda não existe no Asaas.

**Rota da API:** `POST /v3/customers`

```go
func (s *CustomersService) Create(ctx context.Context, in CustomerCreate) (Customer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Name` | `string` | Sim | Nome completo da pessoa ou razão social da empresa (obrigatório). |
| `in.CPFCNPJ` | `string` | Sim | CPF ou CNPJ do cliente, só com números (obrigatório). |
| `in.Email` | `*string` | Não | E-mail principal do cliente para recebimento de faturas e avisos. |
| `in.Phone` | `*string` | Não | Telefone fixo com DDD, só com números. |
| `in.MobilePhone` | `*string` | Não | Celular com DDD, só com números, usado em avisos por SMS e WhatsApp. |
| `in.Address` | `*string` | Não | Rua, avenida ou logradouro do cliente. |
| `in.AddressNumber` | `*string` | Não | Número do imóvel no endereço. |
| `in.Complement` | `*string` | Não | Complemento do endereço (até 255 caracteres). |
| `in.Province` | `*string` | Não | Bairro do endereço. |
| `in.PostalCode` | `*string` | Não | CEP do endereço, só com números. |
| `in.ExternalReference` | `*string` | Não | Identificador do cliente no seu sistema para facilitar a conciliação. |
| `in.NotificationDisabled` | `*bool` | Não | Marque como true para impedir que o Asaas envie avisos automáticos de cobrança ao cliente. |
| `in.AdditionalEmails` | `*string` | Não | E-mails adicionais para cópia de avisos, separados por vírgula. |
| `in.MunicipalInscription` | `*string` | Não | Inscrição municipal da empresa, usada na emissão de nota fiscal de serviço. |
| `in.StateInscription` | `*string` | Não | Inscrição estadual da empresa, quando aplicável. |
| `in.Observations` | `*string` | Não | Observações livres sobre o cliente para controle interno. |
| `in.GroupName` | `*string` | Não | Nome de um grupo para organizar o cliente na conta. |
| `in.GroupNames` | `[]string` | Não | Lista com até 20 nomes de grupos para associar ao cliente. |
| `in.Company` | `*string` | Não | Nome da empresa vinculada ao cliente. |
| `in.ForeignCustomer` | `*bool` | Não | Marque como true quando o pagador está fora do Brasil. |

**Retorno:** `(Customer, *Response, error)`. Retorna o cliente recém-criado com o código gerado pelo Asaas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas (sempre "customer"). |
| `ID` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `DateCreated` | `Date` | Data em que o cliente foi cadastrado, no formato AAAA-MM-DD. |
| `Name` | `string` | Nome completo da pessoa física ou razão social da empresa. |
| `Email` | `string` | Endereço de e-mail principal usado para enviar cobranças e avisos. |
| `Phone` | `string` | Telefone fixo com DDD, só com números (por exemplo, 1130000000). |
| `MobilePhone` | `string` | Celular com DDD, usado também para avisos por SMS e WhatsApp (por exemplo, 11999990000). |
| `Address` | `string` | Nome da rua, avenida ou logradouro do endereço do cliente. |
| `AddressNumber` | `string` | Número do imóvel no endereço do cliente. |
| `Complement` | `string` | Complemento do endereço, como apartamento, sala ou bloco. |
| `Province` | `string` | Bairro ou distrito do endereço do cliente. |
| `PostalCode` | `string` | CEP do endereço, só com números (por exemplo, 01310100). |
| `CPFCNPJ` | `string` | CPF ou CNPJ do cliente, só com números. |
| `PersonType` | `PersonType` | Indica se o cliente é pessoa física (FISICA) ou pessoa jurídica (JURIDICA). |
| `Deleted` | `bool` | Indica se o cadastro do cliente está marcado como removido. |
| `AdditionalEmails` | `string` | E-mails extras que também recebem avisos de cobrança, separados por vírgula. |
| `ExternalReference` | `string` | Código do cliente no seu próprio sistema (ERP, CRM ou banco de dados) para cruzar informações. |
| `NotificationDisabled` | `bool` | Quando verdadeiro, o Asaas não envia e-mails, SMS nem WhatsApp de cobrança para este cliente. |
| `Observations` | `string` | Anotações internas sobre o cliente, visíveis apenas para a sua gestão. |
| `ForeignCustomer` | `bool` | Indica se o pagador mora ou tem sede fora do Brasil. |
| `City` | `int` | Código numérico interno da cidade no cadastro do Asaas. |
| `CityName` | `string` | Nome da cidade do endereço do cliente. |
| `State` | `string` | Sigla do estado com duas letras (por exemplo, SP ou MG). |
| `Country` | `string` | Nome do país do endereço do cliente. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, corrija CPF/CNPJ, e-mail ou campos obrigatórios conforme a mensagem retornada. Em erro de rede ou 5xx, consulte os clientes por CPF/CNPJ antes de tentar de novo para evitar cadastro duplicado.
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
email := "maria@example.com"
cliente, _, err := client.Customers.Create(ctx, asaas.CustomerCreate{
	Name:    "Maria Silva",
	CPFCNPJ: "12345678909",
	Email:   &email,
})
if err != nil {
	return err
}
fmt.Println(cliente.ID, cliente.Name)
```

### Customers.Delete

Marca o cliente como removido na conta (exclusão lógica). Se precisar, você pode reativar o cadastro depois com Restore. O SDK nunca repete esta chamada sozinho em erro de rede.

**Quando usar:** Para remover da base ativa um cliente de teste ou cadastro encerrado.

**Rota da API:** `DELETE /v3/customers/{id}`

```go
func (s *CustomersService) Delete(ctx context.Context, id string) (CustomerDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do cliente no Asaas que será removido (por exemplo, cus_000005401844). |

**Retorno:** `(CustomerDeleteResult, *Response, error)`. Retorna a confirmação da remoção com o código do cliente e o indicador de excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código do cliente que foi removido. |
| `Deleted` | `bool` | Confirma se a remoção foi concluída (true). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se o código existe ou se o cliente já foi removido antes.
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
res, _, err := client.Customers.Delete(ctx, "cus_000005401844")
if err != nil {
	return err
}
fmt.Println(res)
```

### Customers.Get

Busca os dados completos de um cliente pelo código dele no Asaas. Use quando precisar consultar CPF/CNPJ, endereço ou configuração de notificações antes de cobrar.

**Quando usar:** Quando já tiver o código do cliente e quiser ler CPF/CNPJ, endereço ou estado das notificações.

**Rota da API:** `GET /v3/customers/{id}`

```go
func (s *CustomersService) Get(ctx context.Context, id string) (Customer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do cliente no Asaas (por exemplo, cus_000005401844). |

**Retorno:** `(Customer, *Response, error)`. Retorna os dados completos do cliente encontrado, junto com os metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas (sempre "customer"). |
| `ID` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `DateCreated` | `Date` | Data em que o cliente foi cadastrado, no formato AAAA-MM-DD. |
| `Name` | `string` | Nome completo da pessoa física ou razão social da empresa. |
| `Email` | `string` | Endereço de e-mail principal usado para enviar cobranças e avisos. |
| `Phone` | `string` | Telefone fixo com DDD, só com números (por exemplo, 1130000000). |
| `MobilePhone` | `string` | Celular com DDD, usado também para avisos por SMS e WhatsApp (por exemplo, 11999990000). |
| `Address` | `string` | Nome da rua, avenida ou logradouro do endereço do cliente. |
| `AddressNumber` | `string` | Número do imóvel no endereço do cliente. |
| `Complement` | `string` | Complemento do endereço, como apartamento, sala ou bloco. |
| `Province` | `string` | Bairro ou distrito do endereço do cliente. |
| `PostalCode` | `string` | CEP do endereço, só com números (por exemplo, 01310100). |
| `CPFCNPJ` | `string` | CPF ou CNPJ do cliente, só com números. |
| `PersonType` | `PersonType` | Indica se o cliente é pessoa física (FISICA) ou pessoa jurídica (JURIDICA). |
| `Deleted` | `bool` | Indica se o cadastro do cliente está marcado como removido. |
| `AdditionalEmails` | `string` | E-mails extras que também recebem avisos de cobrança, separados por vírgula. |
| `ExternalReference` | `string` | Código do cliente no seu próprio sistema (ERP, CRM ou banco de dados) para cruzar informações. |
| `NotificationDisabled` | `bool` | Quando verdadeiro, o Asaas não envia e-mails, SMS nem WhatsApp de cobrança para este cliente. |
| `Observations` | `string` | Anotações internas sobre o cliente, visíveis apenas para a sua gestão. |
| `ForeignCustomer` | `bool` | Indica se o pagador mora ou tem sede fora do Brasil. |
| `City` | `int` | Código numérico interno da cidade no cadastro do Asaas. |
| `CityName` | `string` | Nome da cidade do endereço do cliente. |
| `State` | `string` | Sigla do estado com duas letras (por exemplo, SP ou MG). |
| `Country` | `string` | Nome do país do endereço do cliente. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se o código do cliente existe na conta selecionada (produção ou sandbox). Se receber ErrUnauthorized, verifique a chave da API configurada.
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
res, _, err := client.Customers.Get(ctx, "cus_000005401844")
if err != nil {
	return err
}
fmt.Println(res)
```

### Customers.List

Lista os clientes da conta em páginas, com filtros por nome, e-mail, CPF/CNPJ, grupo ou referência externa. Ideal para telas com paginação ou busca rápida.

**Quando usar:** Para buscar clientes por nome, e-mail, CPF/CNPJ, grupo ou referência externa em telas paginadas.

**Rota da API:** `GET /v3/customers`

```go
func (s *CustomersService) List(ctx context.Context, opts CustomerListOptions) (Page[Customer], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Name` | `string` | Não | Filtra clientes cujo nome contém o texto informado. |
| `opts.Email` | `string` | Não | Filtra clientes pelo endereço de e-mail exato. |
| `opts.CPFCNPJ` | `string` | Não | Filtra clientes pelo CPF ou CNPJ exato, só com números. |
| `opts.GroupName` | `string` | Não | Filtra clientes que pertencem ao grupo informado. |
| `opts.ExternalReference` | `string` | Não | Filtra clientes pelo código cadastrado no seu sistema. |

**Retorno:** `(Page[Customer], *Response, error)`. Retorna uma página com a lista de clientes, total de registros e indicador se existem mais páginas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise os filtros enviados. Se receber ErrUnauthorized, confira a chave da API. Em ErrRateLimited, aguarde o tempo indicado em RetryAfter antes de tentar novamente.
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
page, _, err := client.Customers.List(ctx, asaas.CustomerListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Customers.ListNotifications

Lista em páginas as regras de notificação (e-mail, SMS, WhatsApp e ligação) configuradas para um cliente específico.

**Quando usar:** Para inspecionar quais canais (e-mail, SMS, WhatsApp, ligação) estão ativos para um cliente.

**Rota da API:** `GET /v3/customers/{id}/notifications`

```go
func (s *CustomersService) ListNotifications(ctx context.Context, id string, opts ListOptions) (Page[CustomerNotification], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do cliente no Asaas (por exemplo, cus_000005401844). |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |

**Retorno:** `(Page[CustomerNotification], *Response, error)`. Retorna uma página com as regras de notificação do cliente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se o código do cliente existe na conta.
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
page, _, err := client.Customers.ListNotifications(ctx, "cus_000005401844", asaas.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Customers.Restore

Recupera um cliente que havia sido removido anteriormente, devolvendo o cadastro ao estado ativo. O SDK nunca repete esta chamada automaticamente.

**Quando usar:** Quando um cliente removido anteriormente volta a comprar e precisa ser reativado.

**Rota da API:** `POST /v3/customers/{id}/restore`

```go
func (s *CustomersService) Restore(ctx context.Context, id string) (Customer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do cliente removido que será restaurado (por exemplo, cus_000005401844). |

**Retorno:** `(Customer, *Response, error)`. Retorna o cadastro restaurado do cliente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas (sempre "customer"). |
| `ID` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `DateCreated` | `Date` | Data em que o cliente foi cadastrado, no formato AAAA-MM-DD. |
| `Name` | `string` | Nome completo da pessoa física ou razão social da empresa. |
| `Email` | `string` | Endereço de e-mail principal usado para enviar cobranças e avisos. |
| `Phone` | `string` | Telefone fixo com DDD, só com números (por exemplo, 1130000000). |
| `MobilePhone` | `string` | Celular com DDD, usado também para avisos por SMS e WhatsApp (por exemplo, 11999990000). |
| `Address` | `string` | Nome da rua, avenida ou logradouro do endereço do cliente. |
| `AddressNumber` | `string` | Número do imóvel no endereço do cliente. |
| `Complement` | `string` | Complemento do endereço, como apartamento, sala ou bloco. |
| `Province` | `string` | Bairro ou distrito do endereço do cliente. |
| `PostalCode` | `string` | CEP do endereço, só com números (por exemplo, 01310100). |
| `CPFCNPJ` | `string` | CPF ou CNPJ do cliente, só com números. |
| `PersonType` | `PersonType` | Indica se o cliente é pessoa física (FISICA) ou pessoa jurídica (JURIDICA). |
| `Deleted` | `bool` | Indica se o cadastro do cliente está marcado como removido. |
| `AdditionalEmails` | `string` | E-mails extras que também recebem avisos de cobrança, separados por vírgula. |
| `ExternalReference` | `string` | Código do cliente no seu próprio sistema (ERP, CRM ou banco de dados) para cruzar informações. |
| `NotificationDisabled` | `bool` | Quando verdadeiro, o Asaas não envia e-mails, SMS nem WhatsApp de cobrança para este cliente. |
| `Observations` | `string` | Anotações internas sobre o cliente, visíveis apenas para a sua gestão. |
| `ForeignCustomer` | `bool` | Indica se o pagador mora ou tem sede fora do Brasil. |
| `City` | `int` | Código numérico interno da cidade no cadastro do Asaas. |
| `CityName` | `string` | Nome da cidade do endereço do cliente. |
| `State` | `string` | Sigla do estado com duas letras (por exemplo, SP ou MG). |
| `Country` | `string` | Nome do país do endereço do cliente. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do cliente. Se receber ErrBadRequest, verifique com Get se o cadastro já está ativo.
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
res, _, err := client.Customers.Restore(ctx, "cus_000005401844")
if err != nil {
	return err
}
fmt.Println(res)
```

### Customers.Update

Atualiza os dados de um cliente já cadastrado. Envie apenas os campos que deseja mudar; campos omitidos continuam como estão. O SDK nunca repete esta chamada automaticamente em erro de rede.

**Quando usar:** Quando o cliente mudar de endereço, telefone, e-mail ou você quiser desligar avisos automáticos dele.

**Rota da API:** `PUT /v3/customers/{id}`

```go
func (s *CustomersService) Update(ctx context.Context, id string, in CustomerUpdate) (Customer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do cliente no Asaas que será alterado (por exemplo, cus_000005401844). |
| `in.Name` | `*string` | Não | Novo nome completo ou razão social do cliente. |
| `in.CPFCNPJ` | `*string` | Não | Novo CPF ou CNPJ do cliente, só com números. |
| `in.Email` | `*string` | Não | Novo e-mail principal do cliente. |
| `in.Phone` | `*string` | Não | Novo telefone fixo com DDD. |
| `in.MobilePhone` | `*string` | Não | Novo celular com DDD. |
| `in.Address` | `*string` | Não | Novo logradouro do endereço. |
| `in.AddressNumber` | `*string` | Não | Novo número do endereço. |
| `in.Complement` | `*string` | Não | Novo complemento do endereço. |
| `in.Province` | `*string` | Não | Novo bairro do endereço. |
| `in.PostalCode` | `*string` | Não | Novo CEP do endereço. |
| `in.ExternalReference` | `*string` | Não | Nova referência do cliente no seu sistema. |
| `in.NotificationDisabled` | `*bool` | Não | Liga (false) ou desliga (true) os avisos automáticos do Asaas para o cliente. |
| `in.AdditionalEmails` | `*string` | Não | Nova lista de e-mails adicionais separados por vírgula. |
| `in.MunicipalInscription` | `*string` | Não | Nova inscrição municipal do cliente. |
| `in.StateInscription` | `*string` | Não | Nova inscrição estadual do cliente. |
| `in.Observations` | `*string` | Não | Novas anotações internas sobre o cliente. |
| `in.GroupName` | `*string` | Não | Novo nome de grupo único para o cliente. |
| `in.GroupNames` | `[]string` | Não | Nova lista de grupos associados ao cliente. |
| `in.Company` | `*string` | Não | Novo nome da empresa associada ao cliente. |
| `in.ForeignCustomer` | `*bool` | Não | Atualiza se o cliente é estrangeiro (true) ou brasileiro (false). |

**Retorno:** `(Customer, *Response, error)`. Retorna o cadastro atualizado do cliente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas (sempre "customer"). |
| `ID` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `DateCreated` | `Date` | Data em que o cliente foi cadastrado, no formato AAAA-MM-DD. |
| `Name` | `string` | Nome completo da pessoa física ou razão social da empresa. |
| `Email` | `string` | Endereço de e-mail principal usado para enviar cobranças e avisos. |
| `Phone` | `string` | Telefone fixo com DDD, só com números (por exemplo, 1130000000). |
| `MobilePhone` | `string` | Celular com DDD, usado também para avisos por SMS e WhatsApp (por exemplo, 11999990000). |
| `Address` | `string` | Nome da rua, avenida ou logradouro do endereço do cliente. |
| `AddressNumber` | `string` | Número do imóvel no endereço do cliente. |
| `Complement` | `string` | Complemento do endereço, como apartamento, sala ou bloco. |
| `Province` | `string` | Bairro ou distrito do endereço do cliente. |
| `PostalCode` | `string` | CEP do endereço, só com números (por exemplo, 01310100). |
| `CPFCNPJ` | `string` | CPF ou CNPJ do cliente, só com números. |
| `PersonType` | `PersonType` | Indica se o cliente é pessoa física (FISICA) ou pessoa jurídica (JURIDICA). |
| `Deleted` | `bool` | Indica se o cadastro do cliente está marcado como removido. |
| `AdditionalEmails` | `string` | E-mails extras que também recebem avisos de cobrança, separados por vírgula. |
| `ExternalReference` | `string` | Código do cliente no seu próprio sistema (ERP, CRM ou banco de dados) para cruzar informações. |
| `NotificationDisabled` | `bool` | Quando verdadeiro, o Asaas não envia e-mails, SMS nem WhatsApp de cobrança para este cliente. |
| `Observations` | `string` | Anotações internas sobre o cliente, visíveis apenas para a sua gestão. |
| `ForeignCustomer` | `bool` | Indica se o pagador mora ou tem sede fora do Brasil. |
| `City` | `int` | Código numérico interno da cidade no cadastro do Asaas. |
| `CityName` | `string` | Nome da cidade do endereço do cliente. |
| `State` | `string` | Sigla do estado com duas letras (por exemplo, SP ou MG). |
| `Country` | `string` | Nome do país do endereço do cliente. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se o código do cliente existe na conta. Se receber ErrBadRequest, corrija os campos apontados na mensagem.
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
celular := "11988887777"
cliente, _, err := client.Customers.Update(ctx, "cus_000005401844", asaas.CustomerUpdate{
	MobilePhone: &celular,
})
if err != nil {
	return err
}
fmt.Println(cliente.ID, cliente.MobilePhone)
```

