# Referência de métodos do Hotmart SDK para Go

SDK da Promovaweb para você integrar a Hotmart no seu sistema desenvolvido em Go.

## Sumário

- [Accounts](#accounts)
  - [`Accounts.Info`](#accountsinfo): Executa uma consulta GraphQL sobre dados da conta autenticada na Hotmart. Como usa POST, não faz novas tentativas automáticas.
- [Club](#club)
  - [`Club.AllUsers`](#cluballusers): Percorre automaticamente todas as páginas de alunos matriculados em um subdomínio do Hotmart Club.
  - [`Club.Modules`](#clubmodules): Lista os módulos cadastrados em uma área de membros do Hotmart Club.
  - [`Club.Pages`](#clubpages): Lista as páginas e aulas de um módulo do Hotmart Club usando o endpoint atual v2.
  - [`Club.PagesV1`](#clubpagesv1): Lista as páginas de um módulo do Hotmart Club usando o endpoint legado v1.
  - [`Club.UserLessons`](#clubuserlessons): Consulta o progresso detalhado de um aluno por aula em uma área de membros do Hotmart Club.
  - [`Club.Users`](#clubusers): Lista uma página de alunos matriculados em um subdomínio do Hotmart Club, com filtro opcional por e-mail.
- [Coupons](#coupons)
  - [`Coupons.All`](#couponsall): Percorre automaticamente todas as páginas de cupons cadastrados em um produto.
  - [`Coupons.Create`](#couponscreate): Cria um novo cupom de desconto para um produto. A Hotmart não aceita criação de cupons para produtos de assinatura. Não repete automaticamente em caso de falha.
  - [`Coupons.Delete`](#couponsdelete): Remove permanentemente um cupom de desconto. Esta ação não pode ser desfeita e nunca é repetida automaticamente pelo SDK.
  - [`Coupons.List`](#couponslist): Lista uma página de cupons cadastrados em um produto, com filtro opcional pelo código do cupom.
- [Negotiate](#negotiate)
  - [`Negotiate.Generate`](#negotiategenerate): Gera um boleto ou Pix para negociar parcelas em atraso de uma assinatura. Atenção: cria um instrumento financeiro de cobrança e nunca é repetida automaticamente pelo SDK.
- [PaymentLinks](#paymentlinks)
  - [`PaymentLinks.All`](#paymentlinksall): Percorre automaticamente todas as páginas de links de pagamento da conta.
  - [`PaymentLinks.ChargeByOffer`](#paymentlinkschargebyoffer): Cobra imediatamente um cliente pelo preço de uma oferta usando um token de pagamento salvo. Atenção: movimenta dinheiro na hora, não pode ser desfeita automaticamente (exige reembolso) e nunca é repetida pelo SDK.
  - [`PaymentLinks.ChargeByValue`](#paymentlinkschargebyvalue): Cobra imediatamente um cliente por valor livre usando um token de pagamento salvo. Atenção: movimenta dinheiro na hora, não pode ser desfeita automaticamente (exige reembolso) e nunca é repetida pelo SDK.
  - [`PaymentLinks.Create`](#paymentlinkscreate): Cria um novo link de pagamento público na Hotmart. Atenção: cria um link de cobrança financeira e nunca é repetida automaticamente pelo SDK.
  - [`PaymentLinks.CreateOffer`](#paymentlinkscreateoffer): Cria uma oferta adicional vinculada a um link de pagamento existente. Atenção: cria uma oferta cobrável e nunca é repetida automaticamente pelo SDK.
  - [`PaymentLinks.CreatePlan`](#paymentlinkscreateplan): Cria um plano de assinatura adicional vinculado a um link de pagamento existente. Atenção: cria um plano de cobrança recorrente e nunca é repetida automaticamente pelo SDK.
  - [`PaymentLinks.List`](#paymentlinkslist): Lista uma página de links de pagamento da conta, com filtros opcionais por produto e status.
- [PhysicalProducts](#physicalproducts)
  - [`PhysicalProducts.CreateBatch`](#physicalproductscreatebatch): Cadastra vários produtos físicos com variações em uma única chamada (restrito a parceiros autorizados). Devolve listas separadas de sucessos e falhas e não repete automaticamente.
  - [`PhysicalProducts.CreateCredential`](#physicalproductscreatecredential): Cadastra uma credencial OAuth de parceiro para integração de produtos físicos. O ClientSecret é protegido por Secret e redigido em erros. Não repete automaticamente.
  - [`PhysicalProducts.CreateV1`](#physicalproductscreatev1): Cadastra um produto físico simples pela API v1 (restrito a parceiros autorizados da Hotmart). Não repete automaticamente em falha.
  - [`PhysicalProducts.CreateV2`](#physicalproductscreatev2): Cadastra um produto físico com lista de variações de SKU pela API v2 (restrito a parceiros autorizados). Não repete automaticamente em falha.
  - [`PhysicalProducts.CreateWebhook`](#physicalproductscreatewebhook): Registra um webhook para eventos de produtos físicos. O Hottok opcional é protegido por Secret e redigido em erros. Não repete automaticamente.
  - [`PhysicalProducts.DeleteCredential`](#physicalproductsdeletecredential): Remove permanentemente uma credencial OAuth de parceiro. Atenção: não pode ser desfeita e interrompe autenticações que dependam desta credencial. Nunca repete automaticamente.
  - [`PhysicalProducts.DeleteWebhook`](#physicalproductsdeletewebhook): Remove permanentemente um webhook de produtos físicos. Atenção: não pode ser desfeita e interrompe o recebimento de eventos nesse endereço. Nunca repete automaticamente.
  - [`PhysicalProducts.SendShipmentTracking`](#physicalproductssendshipmenttracking): Envia código de rastreio, transportadora e eventos de movimentação de um pedido físico. Não repete automaticamente.
  - [`PhysicalProducts.Update`](#physicalproductsupdate): Atualiza dados básicos de um produto físico já cadastrado. Não repete automaticamente em falha.
  - [`PhysicalProducts.UpdateCredential`](#physicalproductsupdatecredential): Atualiza uma credencial OAuth de parceiro existente. Não repete automaticamente.
  - [`PhysicalProducts.UpdateShipmentStatus`](#physicalproductsupdateshipmentstatus): Envia uma atualização de status logístico do envio de um pedido físico. Não repete automaticamente.
  - [`PhysicalProducts.UpdateStatus`](#physicalproductsupdatestatus): Altera o status de venda de um produto físico (por exemplo, ACTIVE ou PAUSED). Não repete automaticamente.
  - [`PhysicalProducts.UpdateVariants`](#physicalproductsupdatevariants): Atualiza as variações de SKU, preço e estoque de um produto físico. Exige slice não-nil (passe slice vazio apenas se quiser limpar explicitamente). Não repete automaticamente.
  - [`PhysicalProducts.UpdateWebhook`](#physicalproductsupdatewebhook): Atualiza a URL, os eventos ou o token de um webhook de produtos físicos existente. Não repete automaticamente.
- [Products](#products)
  - [`Products.All`](#productsall): Percorre automaticamente todas as páginas de produtos da conta.
  - [`Products.List`](#productslist): Lista uma página de produtos cadastrados na conta Hotmart, com filtros por ID, status e formato.
  - [`Products.Offers`](#productsoffers): Lista uma página de ofertas configuradas para um produto específico pelo UCode.
  - [`Products.Plans`](#productsplans): Lista uma página de planos de assinatura configurados para um produto específico pelo UCode.
  - [`Products.UpdateConfiguration`](#productsupdateconfiguration): Bloqueia ou libera o envio de e-mails transacionais da Hotmart para os compradores de um produto. Atenção: afeta diretamente a comunicação enviada ao cliente final e nunca repete automaticamente.
- [Sales](#sales)
  - [`Sales.AllHistory`](#salesallhistory): Percorre automaticamente todas as páginas do histórico de vendas que atendem aos filtros informados.
  - [`Sales.Commissions`](#salescommissions): Lista as divisões de comissão de cada venda entre produtor, coprodutor e afiliados.
  - [`Sales.GenerateBillet`](#salesgeneratebillet): Gera uma nova via de boleto bancário para uma venda, permitindo opcionalmente definir novo vencimento. Atenção: cria um título de pagamento e nunca repete automaticamente.
  - [`Sales.History`](#saleshistory): Consulta uma página do histórico de vendas da conta com filtros por período, produto, comprador, status e meio de pagamento. Consultas amplas sem janela curta de datas podem receber HTTP 502 por limite de 30 segundos do banco da Hotmart.
  - [`Sales.PriceDetails`](#salespricedetails): Detalha a composição financeira de cada venda: preço base, valor total, impostos (VAT), taxa da Hotmart, cupom aplicado e câmbio.
  - [`Sales.Refund`](#salesrefund): Solicita o reembolso total de uma venda. Atenção: movimenta dinheiro, avisa o comprador final e não pode ser desfeita. O SDK nunca repete esta chamada automaticamente.
  - [`Sales.Summary`](#salessummary): Retorna o resumo consolidado de quantidade e valor total das vendas agrupado por moeda.
  - [`Sales.Users`](#salesusers): Lista os participantes (comprador, produtor, afiliado) envolvidos nas vendas, incluindo documentos e endereço quando disponíveis.
- [Subscriptions](#subscriptions)
  - [`Subscriptions.All`](#subscriptionsall): Percorre automaticamente todas as páginas de assinaturas que atendem aos filtros informados.
  - [`Subscriptions.Cancel`](#subscriptionscancel): Cancela uma assinatura individual. Atenção: interrompe cobranças futuras e pode enviar e-mail de aviso ao assinante conforme SendMail. O SDK nunca repete esta chamada automaticamente.
  - [`Subscriptions.CancelBatch`](#subscriptionscancelbatch): Cancela várias assinaturas em lote, separando sucessos e falhas por item. Atenção: interrompe cobranças futuras e pode avisar os assinantes por e-mail. Nunca repete automaticamente.
  - [`Subscriptions.ChangeDueDay`](#subscriptionschangedueday): Altera o dia do mês em que a assinatura é cobrada. Atenção: modifica o calendário financeiro recorrente do cliente e nunca repete automaticamente.
  - [`Subscriptions.List`](#subscriptionslist): Lista uma página de assinaturas com filtros por produto, plano, status, período de adesão, cancelamento ou próxima cobrança.
  - [`Subscriptions.ListSwitchPlans`](#subscriptionslistswitchplans): Lista os planos de destino elegíveis para troca de plano de um assinante específico.
  - [`Subscriptions.Purchases`](#subscriptionspurchases): Lista todas as compras e cobranças históricas de um único assinante.
  - [`Subscriptions.Reactivate`](#subscriptionsreactivate): Solicita a reativação de uma assinatura cancelada ou atrasada. Atenção: pode cobrar o assinante imediatamente (se Charge for true) e envia e-mail ao cliente final com link de pagamento. Nunca repete automaticamente.
  - [`Subscriptions.ReactivateBatch`](#subscriptionsreactivatebatch): Solicita a reativação de várias assinaturas em lote. Atenção: pode cobrar imediatamente (se Charge for true) e envia e-mails aos assinantes. Nunca repete automaticamente.
  - [`Subscriptions.Summary`](#subscriptionssummary): Retorna uma página com o resumo das assinaturas, tempo de permanência e dados da última recorrência.
  - [`Subscriptions.SwitchPlan`](#subscriptionsswitchplan): Migra um assinante para outro plano elegível. Atenção: altera valor e regras da cobrança recorrente do cliente e nunca repete automaticamente.
  - [`Subscriptions.Transactions`](#subscriptionstransactions): Lista as transações de cobrança recorrente das assinaturas, com filtros por data, status da recorrência e meio de pagamento.
- [Tickets](#tickets)
  - [`Tickets.AllParticipants`](#ticketsallparticipants): Percorre automaticamente todas as páginas de participantes de um evento.
  - [`Tickets.EventInfo`](#ticketseventinfo): Consulta os dados gerais de um evento na Hotmart, incluindo datas, local, lotes e tipos de ingresso.
  - [`Tickets.Participants`](#ticketsparticipants): Lista uma página de participantes com ingresso de um evento, com filtros por e-mail, status, tipo, lote ou e-ticket.
- [User](#user)
  - [`User.Me`](#userme): Retorna o perfil básico do usuário autenticado na Hotmart.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAuth`](#withauth): Define o autenticador usado em todas as requisições enviadas pelo cliente.
  - [`WithBaseURL`](#withbaseurl): Sobrescreve a URL base da API Hotmart. Aceita apenas HTTPS, exceto em endereços locais de loopback para testes.
  - [`WithEnvironment`](#withenvironment): Escolhe o ambiente de destino da API Hotmart (Production ou Sandbox). Produção é o padrão.
  - [`WithHTTPClient`](#withhttpclient): Define um *http.Client base para o SDK clonar, preservando Transport e Jar sem alterar o cliente original.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para registrar resumos em nível Debug das requisições, sem vazar cabeçalhos, corpos ou query strings.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos de qualquer resposta HTTP da API antes de falhar com ErrResponseTooLarge.
  - [`WithRetry`](#withretry): Configura a política de novas tentativas automáticas para falhas temporárias em chamadas somente leitura (GET, HEAD e OPTIONS).
  - [`WithSandbox`](#withsandbox): Atalho que configura o cliente para o ambiente Sandbox da Hotmart (equivalente a WithEnvironment(Sandbox)).
  - [`WithSelect`](#withselect): Define uma lista padrão de campos para o parâmetro select (Custom Response) aplicada às requisições que não informarem select próprio.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa HTTP, cobrindo envio da requisição e leitura completa da resposta.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão enviado pelo SDK ('hotmart-go/<versão>').
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Valida o cabeçalho X-HOTMART-HOTTOK em tempo constante, verifica o limite de tamanho e decodifica o JSON do webhook v2.0.0.
  - [`ParseWebhookRequest`](#parsewebhookrequest): Lê uma *http.Request recebida da Hotmart, valida o cabeçalho X-HOTMART-HOTTOK com limite de bytes e decodifica o evento de webhook v2.0.0.
  - [`VerifyWebhook`](#verifywebhook): Verifica apenas se o cabeçalho X-HOTMART-HOTTOK confere com o Hottok esperado em tempo constante, sem decodificar o corpo.
  - [`WithWebhookHeader`](#withwebhookheader): Altera o nome do cabeçalho HTTP lido para validar o token Hottok em VerifyWebhook, ParseWebhook e ParseWebhookRequest.
  - [`WithWebhookMaxBytes`](#withwebhookmaxbytes): Altera o tamanho máximo permitido para o corpo do webhook em ParseWebhook e ParseWebhookRequest.
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador que envia uma chave de API em um cabeçalho HTTP específico.
  - [`APIKeyQuery`](#apikeyquery): Cria um autenticador que envia uma chave de API como parâmetro na query string da URL.
  - [`BasicAuth`](#basicauth): Cria um autenticador HTTP Basic usando usuário e senha.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que envia um token Bearer fixo no cabeçalho Authorization.
  - [`ClientCredentials`](#clientcredentials): Cria uma fonte de tokens OAuth 2.0 no formato client_credentials da Hotmart, com cache em memória e renovação única para chamadas simultâneas.
  - [`DecimalFromCents`](#decimalfromcents): Converte um valor inteiro em centavos para Decimal com duas casas decimais sem erro de ponto flutuante.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas para requisições somente leitura: até 3 tentativas com espera exponencial entre 200ms e 5s.
  - [`EpochMillisFromUnixMilli`](#epochmillisfromunixmilli): Cria um EpochMillis a partir de um número inteiro em milissegundos desde o Unix Epoch em UTC.
  - [`NewClient`](#newclient): Cria um cliente da API Hotmart pronto para uso concorrente, configurado com as opções informadas.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente da API Hotmart lendo credenciais e ajustes das variáveis de ambiente HOTMART_*.
  - [`NewDecimal`](#newdecimal): Valida um texto numérico e o converte em Decimal exato.
  - [`NewEpochMillis`](#newepochmillis): Converte um time.Time do Go em EpochMillis normalizado para UTC com precisão de milissegundos.
  - [`NewSecret`](#newsecret): Protege uma string sensível dentro do tipo Secret, ocultando seu valor em logs, fmt e JSON.
  - [`NoRetry`](#noretry): Devolve uma política de retry que executa apenas uma tentativa, sem repetir em caso de falha.
  - [`ParseEnvironment`](#parseenvironment): Converte uma string (como 'production' ou 'sandbox') em um valor Environment válido.
  - [`TokenAuth`](#tokenauth): Cria um autenticador que pede o token Bearer a uma TokenSource a cada chamada e invalida o cache se receber HTTP 401.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Accounts

Consultas GraphQL sobre dados da conta autenticada na Hotmart.

### Accounts.Info

Executa uma consulta GraphQL sobre dados da conta autenticada na Hotmart. Como usa POST, não faz novas tentativas automáticas.

**Quando usar:** Use quando precisar consultar informações da conta expostas pelo endpoint GraphQL da Hotmart.

**Rota da API:** `POST /accounts/api/v1/info`

```go
func (s *AccountsService) Info(ctx context.Context, req AccountInfoGraphQLRequest) (AccountInfoGraphQLResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Query` | `string` | Sim | Consulta GraphQL em texto (obrigatória). |
| `req.Variables` | `map[string]any` | Não | Mapa opcional de variáveis usadas pela consulta GraphQL. |

**Retorno:** `(AccountInfoGraphQLResponse, *Response, error)`. Resposta GraphQL contendo os campos brutos Data e Errors, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `json.RawMessage` | Objeto JSON bruto com os dados retornados conforme os campos pedidos na consulta. |
| `Errors` | `[]json.RawMessage` | Lista de erros GraphQL devolvidos pela API junto à resposta, quando houver. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
out, _, err := client.Accounts.Info(ctx, hotmart.AccountInfoGraphQLRequest{
	Query: "{ account { id name } }",
})
if err != nil {
	return err
}
_ = out
```

## Club

Consulta de módulos, aulas, alunos e progresso de estudo na área de membros Hotmart Club.

### Club.AllUsers

Percorre automaticamente todas as páginas de alunos matriculados em um subdomínio do Hotmart Club.

**Quando usar:** Use quando precisar ler toda a base de alunos sem controlar o PageToken manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando Club.Users repetidamente.

```go
func (s *ClubService) AllUsers(ctx context.Context, opts ClubUsersOptions) iter.Seq2[ClubUser, error]
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | - | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | - | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | - | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.Subdomain` | `string` | Não | - | Subdomínio da área de membros no Hotmart Club. |
| `opts.Email` | `string` | Não | formato: email | E-mail do aluno para filtrar a busca. |

**Retorno:** `iter.Seq2[ClubUser, error]`. Iterador Go (iter.Seq2) que entrega um aluno por vez até o fim ou até ocorrer erro.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for user, err := range client.Club.AllUsers(ctx, hotmart.ClubUsersOptions{Subdomain: "minhaescola"}) {
	if err != nil {
		return err
	}
	_ = user
}
```

### Club.Modules

Lista os módulos cadastrados em uma área de membros do Hotmart Club.

**Quando usar:** Use para exibir a estrutura de módulos de um curso ou localizar o identificador de um módulo antes de listar suas páginas.

**Rota da API:** `GET /club/api/v1/modules`

```go
func (s *ClubService) Modules(ctx context.Context, opts ClubModulesOptions) ([]ClubModule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Subdomain` | `string` | Não | Subdomínio da área de membros no Hotmart Club. |
| `opts.IsExtra` | `*bool` | Não | Quando informado, filtra apenas módulos extras (true) ou apenas módulos principais (false). |
| `opts.Select` | `string` | Não | Lista opcional de campos separados por vírgula para Custom Response. |

**Retorno:** `([]ClubModule, *Response, error)`. Lista de módulos do Hotmart Club com resumo de suas páginas e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ModuleID` | `string` | Identificador único do módulo. |
| `Name` | `string` | Título do módulo exibido aos alunos. |
| `Sequence` | `int` | Ordem numérica de exibição do módulo no curso. |
| `IsExtra` | `bool` | Indica se é um módulo extra. |
| `IsExtraPaid` | `bool` | Indica se é um módulo extra vendido separadamente. |
| `IsPublic` | `bool` | Indica se o módulo tem visibilidade pública. |
| `Pages` | `[]ClubPageSummary` | Lista resumida das páginas e aulas dentro do módulo. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
mods, _, err := client.Club.Modules(ctx, hotmart.ClubModulesOptions{
	Subdomain: "minhaescola",
})
if err != nil {
	return err
}
_ = mods
```

### Club.Pages

Lista as páginas e aulas de um módulo do Hotmart Club usando o endpoint atual v2.

**Quando usar:** Use preferencialmente no lugar de PagesV1 para consultar aulas, mídia, média de avaliações, comentários e configuração de liberação (drip).

**Rota da API:** `GET /club/api/v2/modules/{module_id}/pages`

```go
func (s *ClubService) Pages(ctx context.Context, moduleID string, opts ClubPagesOptions) ([]ClubPageV2, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `moduleID` | `string` | Sim | Identificador único do módulo no Hotmart Club. |
| `opts.Subdomain` | `string` | Não | Subdomínio da área de membros no Hotmart Club. |
| `opts.ProductID` | `int64` | Não | Identificador numérico do produto associado ao Club (obrigatório na v2). |
| `opts.Select` | `string` | Não | Lista opcional de campos para Custom Response. |

**Retorno:** `([]ClubPageV2, *Response, error)`. Lista de páginas do módulo no formato v2 e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PageID` | `string` | Identificador único da página. |
| `Name` | `string` | Título da página ou aula. |
| `Type` | `string` | Tipo da página. |
| `PageOrder` | `int` | Posição de exibição da página dentro do módulo. |
| `Published` | `bool` | Indica se a página está publicada. |
| `HasMedia` | `bool` | Indica se a página possui arquivos de vídeo, áudio ou anexos. |
| `RatesAverage` | `Decimal` | Nota média atribuída pelos alunos em formato Decimal exato. |
| `TotalComments` | `int` | Quantidade total de comentários registrados na página. |
| `DripConfig` | `json.RawMessage` | Configuração bruta de liberação agendada da aula (formato varia conforme a regra de turma). |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
pages, _, err := client.Club.Pages(ctx, "mod-123", hotmart.ClubPagesOptions{
	Subdomain: "minhaescola",
	ProductID: 1234567,
})
if err != nil {
	return err
}
_ = pages
```

### Club.PagesV1

Lista as páginas de um módulo do Hotmart Club usando o endpoint legado v1.

**Quando usar:** Use apenas para compatibilidade com integrações antigas; a própria Hotmart recomenda migrar para Club.Pages (v2).

**Rota da API:** `GET /club/api/v1/modules/{module_id}/pages`

```go
func (s *ClubService) PagesV1(ctx context.Context, moduleID string, opts ClubPagesV1Options) ([]ClubPageV1, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `moduleID` | `string` | Sim | Identificador único do módulo no Hotmart Club. |
| `opts.Subdomain` | `string` | Não | Subdomínio da área de membros no Hotmart Club. |
| `opts.Select` | `string` | Não | Lista opcional de campos para Custom Response. |

**Retorno:** `([]ClubPageV1, *Response, error)`. Lista de páginas do módulo no formato v1 e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PageID` | `string` | Identificador único da página. |
| `Name` | `string` | Título da página ou aula. |
| `Type` | `string` | Tipo da página. |
| `PageOrder` | `int` | Posição de exibição da página dentro do módulo. |
| `Published` | `bool` | Indica se a página está publicada. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
pages, _, err := client.Club.PagesV1(ctx, "mod-123", hotmart.ClubPagesV1Options{
	Subdomain: "minhaescola",
})
if err != nil {
	return err
}
_ = pages
```

### Club.UserLessons

Consulta o progresso detalhado de um aluno por aula em uma área de membros do Hotmart Club.

**Quando usar:** Use para saber quais aulas o aluno já concluiu e em qual data cada conclusão aconteceu.

**Rota da API:** `GET /club/api/v1/users/{user_id}/lessons`

```go
func (s *ClubService) UserLessons(ctx context.Context, userID string, opts ClubUserLessonsOptions) (ClubUserLessonsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `userID` | `string` | Sim | Identificador único do aluno no Hotmart Club (obtido em Club.Users). |
| `opts.Subdomain` | `string` | Não | Subdomínio da área de membros no Hotmart Club. |
| `opts.Select` | `string` | Não | Lista opcional de campos para Custom Response. |

**Retorno:** `(ClubUserLessonsResponse, *Response, error)`. Lista de aulas com indicador e data de conclusão, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Lessons` | `[]ClubLessonProgress` | Lista de aulas com o status e a data de conclusão do aluno. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Club.UserLessons(ctx, "usr-123", hotmart.ClubUserLessonsOptions{
	Subdomain: "minhaescola",
})
if err != nil {
	return err
}
_ = res
```

### Club.Users

Lista uma página de alunos matriculados em um subdomínio do Hotmart Club, com filtro opcional por e-mail.

**Quando usar:** Use para consultar matrículas, status, engajamento e resumo de progresso página por página.

**Rota da API:** `GET /club/api/v1/users`

```go
func (s *ClubService) Users(ctx context.Context, opts ClubUsersOptions) (Page[ClubUser], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | - | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | - | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | - | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.Subdomain` | `string` | Não | - | Subdomínio da área de membros no Hotmart Club. |
| `opts.Email` | `string` | Não | formato: email | E-mail do aluno para filtrar um cadastro específico. |

**Retorno:** `(Page[ClubUser], *Response, error)`. Página de alunos (Page[ClubUser]) com cursor para a próxima página e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Club.Users(ctx, hotmart.ClubUsersOptions{
	Subdomain: "minhaescola",
	Email:     "aluno@example.com",
})
if err != nil {
	return err
}
_ = page
```

## Coupons

Criação, listagem e remoção de cupons de desconto para produtos que não sejam assinatura.

### Coupons.All

Percorre automaticamente todas as páginas de cupons cadastrados em um produto.

**Quando usar:** Use quando precisar listar todos os cupons de um produto sem controlar paginação manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando Coupons.List repetidamente.

```go
func (s *CouponsService) All(ctx context.Context, productID int64, opts CouponsListOptions) iter.Seq2[Coupon, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productID` | `int64` | Sim | Identificador numérico do produto. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.Code` | `string` | Não | Código do cupom para filtrar a iteração. |

**Retorno:** `iter.Seq2[Coupon, error]`. Iterador Go (iter.Seq2) que entrega um cupom por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for c, err := range client.Coupons.All(ctx, 1234567, hotmart.CouponsListOptions{}) {
	if err != nil {
		return err
	}
	_ = c
}
```

### Coupons.Create

Cria um novo cupom de desconto para um produto. A Hotmart não aceita criação de cupons para produtos de assinatura. Não repete automaticamente em caso de falha.

**Quando usar:** Use para gerar códigos promocionais por campanha, afiliado ou oferta específica.

**Rota da API:** `POST /products/api/v1/product/{product_id}/coupon`

```go
func (s *CouponsService) Create(ctx context.Context, productID int64, req CreateCouponRequest) (Coupon, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productID` | `int64` | Sim | Identificador numérico do produto onde o cupom será criado. |
| `req.Code` | `string` | Sim | Código do cupom que o comprador digitará no checkout (obrigatório). |
| `req.Discount` | `Decimal` | Sim | Percentual de desconto em formato decimal exato (por exemplo, 0.20 para 20%, obrigatório). |
| `req.StartDate` | `*EpochMillis` | Não | Data e hora de início da validade do cupom em milissegundos UTC. |
| `req.EndDate` | `*EpochMillis` | Não | Data e hora de término da validade do cupom em milissegundos UTC. |
| `req.Affiliate` | `string` | Não | Identificador do afiliado para restringir o uso do cupom apenas às vendas dele. |
| `req.OfferIDs` | `[]string` | Não | Lista de códigos de oferta em que o cupom poderá ser aplicado. |

**Retorno:** `(Coupon, *Response, error)`. Cupom recém-criado com seu identificador numérico e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do cupom. |
| `CouponCode` | `string` | Código digitado pelo comprador no checkout. |
| `Active` | `bool` | Indica se o cupom está ativo no momento. |
| `Status` | `string` | Situação atual do cupom (por exemplo, VALID ou EXPIRED). |
| `Discount` | `Decimal` | Taxa de desconto em formato Decimal exato. |
| `StartDate` | `EpochMillis` | Data e hora de início da validade em milissegundos UTC. |
| `EndDate` | `EpochMillis` | Data e hora de expiração em milissegundos UTC. |
| `TimeZone` | `json.RawMessage` | Objeto JSON bruto de fuso horário retornado pela Hotmart. |
| `Affiliate` | `string` | Identificador do afiliado ao qual o cupom está restrito, quando houver. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
coupon, _, err := client.Coupons.Create(ctx, 1234567, hotmart.CreateCouponRequest{
	Code:     "PROMO20",
	Discount: hotmart.Decimal("0.20"),
})
if err != nil {
	return err
}
_ = coupon
```

### Coupons.Delete

Remove permanentemente um cupom de desconto. Esta ação não pode ser desfeita e nunca é repetida automaticamente pelo SDK.

**Quando usar:** Use para encerrar e excluir definitivamente um cupom que não deve mais ser utilizado.

**Rota da API:** `DELETE /products/api/v1/coupon/{coupon_id}`

```go
func (s *CouponsService) Delete(ctx context.Context, couponID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `couponID` | `int64` | Sim | Identificador numérico do cupom a excluir (obtido em Coupons.List). |

**Retorno:** `(*Response, error)`. Metadados da resposta HTTP confirmando a exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
if _, err := client.Coupons.Delete(ctx, 98765); err != nil {
	return err
}
```

### Coupons.List

Lista uma página de cupons cadastrados em um produto, com filtro opcional pelo código do cupom.

**Quando usar:** Use para conferir cupons ativos, expirados ou localizar o ID de um cupom antes de removê-lo.

**Rota da API:** `GET /products/api/v1/coupon/product/{product_id}`

```go
func (s *CouponsService) List(ctx context.Context, productID int64, opts CouponsListOptions) (Page[Coupon], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productID` | `int64` | Sim | Identificador numérico do produto. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.Code` | `string` | Não | Código exato do cupom para filtrar a listagem. |

**Retorno:** `(Page[Coupon], *Response, error)`. Página de cupons (Page[Coupon]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Coupons.List(ctx, 1234567, hotmart.CouponsListOptions{
	Code: "PROMO20",
})
if err != nil {
	return err
}
_ = page
```

## Negotiate

Geração de boleto ou Pix para negociação de parcelas em atraso de assinaturas.

### Negotiate.Generate

Gera um boleto ou Pix para negociar parcelas em atraso de uma assinatura. Atenção: cria um instrumento financeiro de cobrança e nunca é repetida automaticamente pelo SDK.

**Quando usar:** Use em fluxos de recuperação de inadimplência para oferecer pagamento via boleto ou Pix com desconto opcional.

**Rota da API:** `POST /payments/api/v1/installments/negotiate`

```go
func (s *NegotiateService) Generate(ctx context.Context, req NegotiateRequest) (NegotiateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.SubscriptionID` | `int64` | Sim | Identificador numérico da assinatura com parcelas em atraso (obrigatório). |
| `req.Recurrencies` | `[]int` | Sim | Lista com os números das recorrências em atraso que entrarão na negociação (obrigatório). |
| `req.PaymentType` | `PaymentType` | Sim | Meio de pagamento a emitir para o acordo, como BILLET ou PIX (obrigatório). |
| `req.Discount.Type` | `string` | Sim | Tipo de desconto aplicado ao acordo (por exemplo, PERCENTAGE ou FIXED). |
| `req.Discount.Value` | `Decimal` | Sim | Valor exato do desconto em formato Decimal. |

**Retorno:** `(NegotiateResponse, *Response, error)`. Dados do boleto ou Pix gerado (código da transação, linha digitável, QR Code, vencimento e valor negociado) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação gerada na Hotmart. |
| `PaymentType` | `PaymentType` | Meio de pagamento emitido (BILLET ou PIX). |
| `BilletURL` | `string` | URL para visualizar ou imprimir o boleto, quando o meio for BILLET. |
| `BilletBarcode` | `string` | Código de barras do boleto, quando o meio for BILLET. |
| `PixQRCode` | `string` | Conteúdo ou imagem do QR Code Pix, quando o meio for PIX. |
| `PixCode` | `string` | Código Pix Copia e Cola, quando o meio for PIX. |
| `ExpirationDate` | `EpochMillis` | Data e hora de vencimento do boleto ou Pix em milissegundos UTC. |
| `Amount` | `Money` | Valor total final negociado após eventuais descontos. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Negotiate.Generate(ctx, hotmart.NegotiateRequest{
	SubscriptionID: 554433,
	Recurrencies:   []int{3, 4},
	PaymentType:    hotmart.PaymentTypePix,
})
if err != nil {
	return err
}
_ = res
```

## PaymentLinks

Gestão de links de pagamento, ofertas e planos adicionais, além de cobranças diretas usando token de pagamento.

### PaymentLinks.All

Percorre automaticamente todas as páginas de links de pagamento da conta.

**Quando usar:** Use quando quiser listar todos os links sem gerenciar paginação manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando PaymentLinks.List repetidamente.

```go
func (s *PaymentLinksService) All(ctx context.Context, opts PaymentLinksListOptions) iter.Seq2[PaymentLink, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra links vinculados a um produto específico. |
| `opts.Status` | `string` | Não | Status do link de pagamento usado como filtro. |

**Retorno:** `iter.Seq2[PaymentLink, error]`. Iterador Go (iter.Seq2) que entrega um link de pagamento por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for link, err := range client.PaymentLinks.All(ctx, hotmart.PaymentLinksListOptions{}) {
	if err != nil {
		return err
	}
	_ = link
}
```

### PaymentLinks.ChargeByOffer

Cobra imediatamente um cliente pelo preço de uma oferta usando um token de pagamento salvo. Atenção: movimenta dinheiro na hora, não pode ser desfeita automaticamente (exige reembolso) e nunca é repetida pelo SDK.

**Quando usar:** Use para cobrar uma oferta cadastrada de um comprador que já possui token de pagamento autorizado.

**Rota da API:** `POST /payments/api/v1/link/token/charge/offer`

```go
func (s *PaymentLinksService) ChargeByOffer(ctx context.Context, req ChargeByOfferRequest) (TokenChargeResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.OfferCode` | `string` | Sim | - | Código da oferta que define o valor e as condições da cobrança (obrigatório). |
| `req.Installments` | `*int` | Não | - | Quantidade opcional de parcelas da cobrança. |
| `req.BuyerEmail` | `string` | Não | formato: email | E-mail opcional do comprador. |

**Retorno:** `(TokenChargeResponse, *Response, error)`. Resultado da cobrança com código da transação, status e valor cobrado, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação criada na Hotmart. |
| `Status` | `TransactionStatus` | Status resultante da transação. |
| `Price` | `Money` | Valor monetário e moeda cobrados. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.PaymentLinks.ChargeByOffer(ctx, hotmart.ChargeByOfferRequest{
	PaymentToken: hotmart.NewSecret("paytok-ficticio"),
	OfferCode:    "abc123xy",
	BuyerEmail:   "maria@example.com",
})
if err != nil {
	return err
}
_ = res
```

### PaymentLinks.ChargeByValue

Cobra imediatamente um cliente por valor livre usando um token de pagamento salvo. Atenção: movimenta dinheiro na hora, não pode ser desfeita automaticamente (exige reembolso) e nunca é repetida pelo SDK.

**Quando usar:** Use para cobrar um valor específico de um comprador que já autorizou tokenização de pagamento.

**Rota da API:** `POST /payments/api/v1/link/token/charge/value`

```go
func (s *PaymentLinksService) ChargeByValue(ctx context.Context, req ChargeByValueRequest) (TokenChargeResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.ProductID` | `int64` | Sim | - | Identificador numérico do produto associado à cobrança (obrigatório). |
| `req.Price.Value` | `Decimal` | Sim | - | Valor exato a cobrar do cliente em formato Decimal (obrigatório). |
| `req.Price.CurrencyCode` | `string` | Não | - | Código ISO 4217 da moeda. |
| `req.Installments` | `*int` | Não | - | Quantidade opcional de parcelas da cobrança. |
| `req.BuyerEmail` | `string` | Não | formato: email | E-mail opcional do comprador. |

**Retorno:** `(TokenChargeResponse, *Response, error)`. Resultado da cobrança com código da transação, status e valor cobrado, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação criada na Hotmart. |
| `Status` | `TransactionStatus` | Status resultante da transação. |
| `Price` | `Money` | Valor monetário e moeda cobrados. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.PaymentLinks.ChargeByValue(ctx, hotmart.ChargeByValueRequest{
	PaymentToken: hotmart.NewSecret("paytok-ficticio"),
	ProductID:    1234567,
	Price:        hotmart.Money{Value: hotmart.Decimal("99.90"), CurrencyCode: "BRL"},
	BuyerEmail:   "maria@example.com",
})
if err != nil {
	return err
}
_ = res
```

### PaymentLinks.Create

Cria um novo link de pagamento público na Hotmart. Atenção: cria um link de cobrança financeira e nunca é repetida automaticamente pelo SDK.

**Quando usar:** Use para gerar um checkout sob demanda com preço, meios de pagamento e limite de parcelas.

**Rota da API:** `POST /payments/api/v1/link`

```go
func (s *PaymentLinksService) Create(ctx context.Context, req CreatePaymentLinkRequest) (PaymentLink, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Name` | `string` | Sim | Nome exibido para o link de pagamento (obrigatório). |
| `req.Description` | `string` | Não | Descrição opcional apresentada no checkout. |
| `req.Price.Value` | `Decimal` | Sim | Valor exato da cobrança em formato Decimal (obrigatório). |
| `req.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda, como BRL ou USD. |
| `req.PaymentTypes` | `[]PaymentType` | Não | Meios de pagamento habilitados no link (por exemplo, PIX e CREDIT_CARD). |
| `req.MaxInstallments` | `*int` | Não | Número máximo de parcelas permitido no cartão de crédito. |

**Retorno:** `(PaymentLink, *Response, error)`. Link de pagamento criado com UCode e URL pública de checkout, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `UCode` | `string` | Código único identificador do link de pagamento. |
| `Name` | `string` | Nome de exibição do link. |
| `Description` | `string` | Descrição apresentada no checkout. |
| `Status` | `string` | Situação atual do link de pagamento. |
| `URL` | `string` | Endereço público de checkout para compartilhar com o cliente. |
| `ProductID` | `int64` | Identificador numérico do produto associado. |
| `Price` | `Money` | Preço configurado no link de pagamento. |
| `CreationDate` | `EpochMillis` | Data e hora de criação do link em milissegundos UTC. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
link, _, err := client.PaymentLinks.Create(ctx, hotmart.CreatePaymentLinkRequest{
	Name:  "Consultoria",
	Price: hotmart.Money{Value: hotmart.Decimal("297.00"), CurrencyCode: "BRL"},
})
if err != nil {
	return err
}
_ = link
```

### PaymentLinks.CreateOffer

Cria uma oferta adicional vinculada a um link de pagamento existente. Atenção: cria uma oferta cobrável e nunca é repetida automaticamente pelo SDK.

**Quando usar:** Use para disponibilizar condições de preço ou meios de pagamento alternativos sobre o mesmo link.

**Rota da API:** `POST /payments/api/v1/link/{payment_link_ucode}/offer`

```go
func (s *PaymentLinksService) CreateOffer(ctx context.Context, paymentLinkUCode string, req CreatePaymentLinkOfferRequest) (PaymentLinkOfferResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `paymentLinkUCode` | `string` | Sim | Código único (UCode) do link de pagamento de destino. |
| `req.Name` | `string` | Sim | Nome de exibição da nova oferta (obrigatório). |
| `req.Description` | `string` | Não | Descrição opcional da oferta. |
| `req.Price.Value` | `Decimal` | Sim | Valor exato da oferta em formato Decimal (obrigatório). |
| `req.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda, como BRL ou USD. |
| `req.PaymentTypes` | `[]PaymentType` | Não | Meios de pagamento aceitos nesta oferta. |

**Retorno:** `(PaymentLinkOfferResponse, *Response, error)`. Oferta criada com código, URL de checkout e preço, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `OfferCode` | `string` | Código gerado para a oferta. |
| `Name` | `string` | Nome de exibição da oferta. |
| `URL` | `string` | Endereço de checkout da oferta. |
| `Price` | `Money` | Valor configurado na oferta. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
offer, _, err := client.PaymentLinks.CreateOffer(ctx, "pl-abc123", hotmart.CreatePaymentLinkOfferRequest{
	Name:  "Oferta Especial",
	Price: hotmart.Money{Value: hotmart.Decimal("197.00"), CurrencyCode: "BRL"},
})
if err != nil {
	return err
}
_ = offer
```

### PaymentLinks.CreatePlan

Cria um plano de assinatura adicional vinculado a um link de pagamento existente. Atenção: cria um plano de cobrança recorrente e nunca é repetida automaticamente pelo SDK.

**Quando usar:** Use para oferecer cobrança recorrente (mensal, anual etc.) em um link de pagamento.

**Rota da API:** `POST /payments/api/v1/link/{payment_link_ucode}/plan`

```go
func (s *PaymentLinksService) CreatePlan(ctx context.Context, paymentLinkUCode string, req CreatePaymentLinkPlanRequest) (PaymentLinkPlanResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `paymentLinkUCode` | `string` | Sim | Código único (UCode) do link de pagamento. |
| `req.Name` | `string` | Sim | Nome do plano de assinatura (obrigatório). |
| `req.Description` | `string` | Não | Descrição opcional do plano. |
| `req.Periodicity` | `string` | Sim | Periodicidade da cobrança, como MONTHLY ou YEARLY (obrigatório). |
| `req.Price.Value` | `Decimal` | Sim | Valor recorrente exato em formato Decimal (obrigatório). |
| `req.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda. |
| `req.MaxChargeCycles` | `*int` | Não | Quantidade máxima de ciclos de cobrança antes de encerrar o plano. |
| `req.TrialPeriod` | `*int` | Não | Duração opcional do período gratuito de teste em dias. |

**Retorno:** `(PaymentLinkPlanResponse, *Response, error)`. Plano criado com código, URL de checkout, periodicidade e preço, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PlanCode` | `string` | Código gerado para o plano. |
| `Name` | `string` | Nome de exibição do plano. |
| `URL` | `string` | Endereço de checkout do plano. |
| `Periodicity` | `string` | Periodicidade das cobranças recorrentes. |
| `Price` | `Money` | Valor recorrente do plano. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
plan, _, err := client.PaymentLinks.CreatePlan(ctx, "pl-abc123", hotmart.CreatePaymentLinkPlanRequest{
	Name:        "Plano Mensal",
	Periodicity: "MONTHLY",
	Price:       hotmart.Money{Value: hotmart.Decimal("49.90"), CurrencyCode: "BRL"},
})
if err != nil {
	return err
}
_ = plan
```

### PaymentLinks.List

Lista uma página de links de pagamento da conta, com filtros opcionais por produto e status.

**Quando usar:** Use para consultar os links de checkout existentes e obter o payment_link_ucode.

**Rota da API:** `GET /payments/api/v1/link`

```go
func (s *PaymentLinksService) List(ctx context.Context, opts PaymentLinksListOptions) (Page[PaymentLink], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra links vinculados a um produto específico. |
| `opts.Status` | `string` | Não | Status do link de pagamento usado para filtrar os resultados. |

**Retorno:** `(Page[PaymentLink], *Response, error)`. Página de links de pagamento (Page[PaymentLink]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.PaymentLinks.List(ctx, hotmart.PaymentLinksListOptions{
	ProductID: 1234567,
})
if err != nil {
	return err
}
_ = page
```

## PhysicalProducts

Cadastro e atualização de produtos físicos, variações, credenciais de parceiro, webhooks e rastreio logístico para parceiros autorizados.

### PhysicalProducts.CreateBatch

Cadastra vários produtos físicos com variações em uma única chamada (restrito a parceiros autorizados). Devolve listas separadas de sucessos e falhas e não repete automaticamente.

**Quando usar:** Use para sincronizar catálogos de produtos físicos em lote.

**Rota da API:** `POST /physicalproducts/api/v1/batch/product`

```go
func (s *PhysicalProductsService) CreateBatch(ctx context.Context, req PhysicalProductBatchRequest) (PhysicalProductBatchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Products.Name` | `string` | Sim | Nome de cada produto físico do lote. |
| `req.Products.Description` | `string` | Não | Descrição opcional de cada produto. |
| `req.Products.Category` | `string` | Não | Categoria opcional de cada produto. |
| `req.Products.Variants.SKU` | `string` | Sim | Código SKU de cada variação do produto. |
| `req.Products.Variants.Name` | `string` | Sim | Nome de exibição da variação. |
| `req.Products.Variants.Price.Value` | `Decimal` | Sim | Preço exato da variação em Decimal. |
| `req.Products.Variants.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda da variação. |
| `req.Products.Variants.Stock` | `*int` | Não | Quantidade disponível em estoque para a variação. |
| `req.Products.Variants.Attributes` | `json.RawMessage` | Não | Atributos livres da variação em JSON bruto. |

**Retorno:** `(PhysicalProductBatchResponse, *Response, error)`. Resultado do lote com Succeeded e Failed separados por item, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Succeeded` | `[]PhysicalProductBatchItem` | Lista de itens cadastrados com sucesso. |
| `Failed` | `[]PhysicalProductBatchItem` | Lista de itens que falharam com o respectivo motivo de erro. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
batch, _, err := client.PhysicalProducts.CreateBatch(ctx, hotmart.PhysicalProductBatchRequest{
	Products: []hotmart.PhysicalProductV2Request{
		{
			Name: "Camiseta",
			Variants: []hotmart.PhysicalProductVariant{
				{SKU: "CAM-M", Name: "Tamanho M", Price: hotmart.Money{Value: hotmart.Decimal("79.90"), CurrencyCode: "BRL"}},
			},
		},
	},
})
if err != nil {
	return err
}
_ = batch
```

### PhysicalProducts.CreateCredential

Cadastra uma credencial OAuth de parceiro para integração de produtos físicos. O ClientSecret é protegido por Secret e redigido em erros. Não repete automaticamente.

**Quando usar:** Use ao registrar a autenticação de um parceiro logístico autorizado na Hotmart.

**Rota da API:** `POST /physicalproducts/api/v1/credentials`

```go
func (s *PhysicalProductsService) CreateCredential(ctx context.Context, req PartnerCredentialRequest) (PartnerCredentialResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.ClientID` | `string` | Sim | Identificador OAuth do parceiro (obrigatório). |
| `req.TokenURL` | `string` | Não | URL opcional de emissão de token do parceiro. |

**Retorno:** `(PartnerCredentialResponse, *Response, error)`. Credencial registrada com ClientID e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClientID` | `string` | Identificador OAuth do parceiro. |
| `Status` | `string` | Situação atual da credencial registrada. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
cred, _, err := client.PhysicalProducts.CreateCredential(ctx, hotmart.PartnerCredentialRequest{
	ClientID:     "parceiro-01",
	ClientSecret: hotmart.NewSecret("segredo-parceiro-ficticio"),
})
if err != nil {
	return err
}
_ = cred
```

### PhysicalProducts.CreateV1

Cadastra um produto físico simples pela API v1 (restrito a parceiros autorizados da Hotmart). Não repete automaticamente em falha.

**Quando usar:** Use em integrações de parceiros logísticos para cadastrar um produto físico sem grade de variações.

**Rota da API:** `POST /physicalproducts/api/v1/product`

```go
func (s *PhysicalProductsService) CreateV1(ctx context.Context, req PhysicalProductV1Request) (PhysicalProductResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Name` | `string` | Sim | Nome do produto físico (obrigatório). |
| `req.Description` | `string` | Não | Descrição opcional do produto. |
| `req.Category` | `string` | Não | Categoria opcional do produto. |
| `req.SKU` | `string` | Não | Código SKU do produto no estoque. |
| `req.Price.Value` | `Decimal` | Sim | Preço unitário exato em formato Decimal (obrigatório). |
| `req.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda. |
| `req.WeightGrams` | `*int` | Não | Peso opcional da embalagem em gramas. |
| `req.Dimensions.HeightCM` | `Decimal` | Não | Altura da embalagem em centímetros. |
| `req.Dimensions.WidthCM` | `Decimal` | Não | Largura da embalagem em centímetros. |
| `req.Dimensions.LengthCM` | `Decimal` | Não | Comprimento da embalagem em centímetros. |

**Retorno:** `(PhysicalProductResponse, *Response, error)`. Produto físico criado com ProductUCode, ProductID e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProductUCode` | `string` | Código único do produto físico na Hotmart. |
| `ProductID` | `int64` | Identificador numérico do produto físico. |
| `Name` | `string` | Nome do produto físico. |
| `Status` | `string` | Situação atual do produto físico. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
prod, _, err := client.PhysicalProducts.CreateV1(ctx, hotmart.PhysicalProductV1Request{
	Name:  "Livro Impresso",
	SKU:   "LIVRO-001",
	Price: hotmart.Money{Value: hotmart.Decimal("89.90"), CurrencyCode: "BRL"},
})
if err != nil {
	return err
}
_ = prod
```

### PhysicalProducts.CreateV2

Cadastra um produto físico com lista de variações de SKU pela API v2 (restrito a parceiros autorizados). Não repete automaticamente em falha.

**Quando usar:** Use quando o produto físico tiver variações como cor, tamanho ou edição.

**Rota da API:** `POST /physicalproducts/api/v2/product`

```go
func (s *PhysicalProductsService) CreateV2(ctx context.Context, req PhysicalProductV2Request) (PhysicalProductResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Name` | `string` | Sim | Nome do produto físico (obrigatório). |
| `req.Description` | `string` | Não | Descrição opcional do produto. |
| `req.Category` | `string` | Não | Categoria opcional do produto. |
| `req.Variants.SKU` | `string` | Sim | Código SKU único de cada variação. |
| `req.Variants.Name` | `string` | Sim | Nome de exibição da variação. |
| `req.Variants.Price.Value` | `Decimal` | Sim | Preço exato da variação em Decimal. |
| `req.Variants.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda da variação. |
| `req.Variants.Stock` | `*int` | Não | Quantidade disponível em estoque para a variação. |
| `req.Variants.Attributes` | `json.RawMessage` | Não | Objeto JSON livre com atributos personalizados da variação (como cor e tamanho). |

**Retorno:** `(PhysicalProductResponse, *Response, error)`. Produto físico criado com ProductUCode, ProductID e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProductUCode` | `string` | Código único do produto físico na Hotmart. |
| `ProductID` | `int64` | Identificador numérico do produto físico. |
| `Name` | `string` | Nome do produto físico. |
| `Status` | `string` | Situação atual do produto físico. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
prod, _, err := client.PhysicalProducts.CreateV2(ctx, hotmart.PhysicalProductV2Request{
	Name: "Camiseta",
	Variants: []hotmart.PhysicalProductVariant{
		{SKU: "CAM-M", Name: "Tamanho M", Price: hotmart.Money{Value: hotmart.Decimal("79.90"), CurrencyCode: "BRL"}},
	},
})
if err != nil {
	return err
}
_ = prod
```

### PhysicalProducts.CreateWebhook

Registra um webhook para eventos de produtos físicos. O Hottok opcional é protegido por Secret e redigido em erros. Não repete automaticamente.

**Quando usar:** Use para receber notificações automáticas de pedidos e logística no servidor do parceiro.

**Rota da API:** `POST /physicalproducts/api/v1/webhook`

```go
func (s *PhysicalProductsService) CreateWebhook(ctx context.Context, req PhysicalWebhookRequest) (PhysicalWebhookResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.URL` | `string` | Sim | URL HTTPS de destino que receberá os eventos (obrigatório). |
| `req.Events` | `[]string` | Sim | Lista com os nomes dos eventos assinados pelo webhook (obrigatório). |

**Retorno:** `(PhysicalWebhookResponse, *Response, error)`. Webhook cadastrado com WebhookID, URL, eventos e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `WebhookID` | `string` | Identificador único do webhook. |
| `URL` | `string` | Endereço HTTPS configurado para entrega. |
| `Events` | `[]string` | Lista de eventos assinados. |
| `Status` | `string` | Situação atual do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
wh, _, err := client.PhysicalProducts.CreateWebhook(ctx, hotmart.PhysicalWebhookRequest{
	URL:    "https://example.com/webhooks/hotmart",
	Events: []string{"ORDER_FULFILLMENT"},
})
if err != nil {
	return err
}
_ = wh
```

### PhysicalProducts.DeleteCredential

Remove permanentemente uma credencial OAuth de parceiro. Atenção: não pode ser desfeita e interrompe autenticações que dependam desta credencial. Nunca repete automaticamente.

**Quando usar:** Use ao revogar o acesso de uma credencial de parceiro que não será mais utilizada.

**Rota da API:** `DELETE /physicalproducts/api/v1/credentials/{client_id}`

```go
func (s *PhysicalProductsService) DeleteCredential(ctx context.Context, clientID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `clientID` | `string` | Sim | Identificador da credencial de parceiro a remover. |

**Retorno:** `(*Response, error)`. Metadados da resposta HTTP confirmando a remoção.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
if _, err := client.PhysicalProducts.DeleteCredential(ctx, "parceiro-01"); err != nil {
	return err
}
```

### PhysicalProducts.DeleteWebhook

Remove permanentemente um webhook de produtos físicos. Atenção: não pode ser desfeita e interrompe o recebimento de eventos nesse endereço. Nunca repete automaticamente.

**Quando usar:** Use para desativar e apagar uma assinatura de webhook que não deve mais receber chamadas.

**Rota da API:** `DELETE /physicalproducts/api/v1/webhook/{webhook_id}`

```go
func (s *PhysicalProductsService) DeleteWebhook(ctx context.Context, webhookID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `webhookID` | `string` | Sim | Identificador do webhook a excluir. |

**Retorno:** `(*Response, error)`. Metadados da resposta HTTP confirmando a exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
if _, err := client.PhysicalProducts.DeleteWebhook(ctx, "wh-123"); err != nil {
	return err
}
```

### PhysicalProducts.SendShipmentTracking

Envia código de rastreio, transportadora e eventos de movimentação de um pedido físico. Não repete automaticamente.

**Quando usar:** Use para publicar o código de rastreamento e o histórico de checkpoints da transportadora para o pedido.

**Rota da API:** `POST /physicalproducts/api/v1/shipments/tracking`

```go
func (s *PhysicalProductsService) SendShipmentTracking(ctx context.Context, req ShipmentTrackingRequest) (ShipmentTrackingResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Transaction` | `string` | Sim | Código da transação na Hotmart (obrigatório). |
| `req.Carrier` | `string` | Não | Nome opcional da transportadora. |
| `req.TrackingCode` | `string` | Sim | Código de rastreio da encomenda (obrigatório). |
| `req.TrackingURL` | `string` | Não | Link opcional de acompanhamento na transportadora. |
| `req.Events.Status` | `string` | Sim | Status de cada evento de rastreio informado. |
| `req.Events.Description` | `string` | Não | Descrição opcional do evento de rastreio. |
| `req.Events.Location` | `string` | Não | Cidade ou unidade onde o evento ocorreu. |
| `req.Events.OccurredAt` | `*EpochMillis` | Não | Data e hora do evento de rastreio em milissegundos UTC. |

**Retorno:** `(ShipmentTrackingResponse, *Response, error)`. Confirmação com transação, código de rastreio e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação na Hotmart. |
| `TrackingCode` | `string` | Código de rastreio registrado. |
| `Status` | `string` | Situação da atualização de rastreio. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.PhysicalProducts.SendShipmentTracking(ctx, hotmart.ShipmentTrackingRequest{
	Transaction:  "HP17715690036014",
	Carrier:      "Correios",
	TrackingCode: "BR123456789BR",
})
if err != nil {
	return err
}
_ = res
```

### PhysicalProducts.Update

Atualiza dados básicos de um produto físico já cadastrado. Não repete automaticamente em falha.

**Quando usar:** Use para alterar nome, descrição, categoria ou preço de um produto físico existente.

**Rota da API:** `PUT /physicalproducts/api/v1/product/{product_ucode}`

```go
func (s *PhysicalProductsService) Update(ctx context.Context, productUCode string, req PhysicalProductUpdateRequest) (PhysicalProductResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productUCode` | `string` | Sim | Código único (UCode) do produto físico a atualizar. |
| `req.Name` | `*string` | Não | Novo nome do produto físico, quando desejar alterar. |
| `req.Description` | `*string` | Não | Nova descrição do produto físico, quando desejar alterar. |
| `req.Category` | `*string` | Não | Nova categoria do produto físico, quando desejar alterar. |
| `req.Price.Value` | `Decimal` | Sim | Novo preço exato em Decimal, quando desejar alterar. |
| `req.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda do novo preço. |

**Retorno:** `(PhysicalProductResponse, *Response, error)`. Produto físico atualizado e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProductUCode` | `string` | Código único do produto físico na Hotmart. |
| `ProductID` | `int64` | Identificador numérico do produto físico. |
| `Name` | `string` | Nome do produto físico. |
| `Status` | `string` | Situação atual do produto físico. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
nome := "Livro Edicao Revisada"
prod, _, err := client.PhysicalProducts.Update(ctx, "pp-abc123", hotmart.PhysicalProductUpdateRequest{
	Name: &nome,
})
if err != nil {
	return err
}
_ = prod
```

### PhysicalProducts.UpdateCredential

Atualiza uma credencial OAuth de parceiro existente. Não repete automaticamente.

**Quando usar:** Use ao rotacionar segredo ou alterar a URL de token de um parceiro.

**Rota da API:** `PUT /physicalproducts/api/v1/credentials/{client_id}`

```go
func (s *PhysicalProductsService) UpdateCredential(ctx context.Context, clientID string, req PartnerCredentialRequest) (PartnerCredentialResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `clientID` | `string` | Sim | Identificador do parceiro na rota da API. |
| `req.ClientID` | `string` | Sim | Identificador OAuth do parceiro no corpo da requisição (obrigatório). |
| `req.TokenURL` | `string` | Não | URL opcional de emissão de token do parceiro. |

**Retorno:** `(PartnerCredentialResponse, *Response, error)`. Credencial atualizada com ClientID e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClientID` | `string` | Identificador OAuth do parceiro. |
| `Status` | `string` | Situação atual da credencial registrada. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
cred, _, err := client.PhysicalProducts.UpdateCredential(ctx, "parceiro-01", hotmart.PartnerCredentialRequest{
	ClientID:     "parceiro-01",
	ClientSecret: hotmart.NewSecret("novo-segredo-ficticio"),
})
if err != nil {
	return err
}
_ = cred
```

### PhysicalProducts.UpdateShipmentStatus

Envia uma atualização de status logístico do envio de um pedido físico. Não repete automaticamente.

**Quando usar:** Use para informar à Hotmart mudanças de etapa da entrega (como separado, enviado ou entregue).

**Rota da API:** `POST /physicalproducts/api/v1/shipments/status`

```go
func (s *PhysicalProductsService) UpdateShipmentStatus(ctx context.Context, req ShipmentStatusRequest) (ShipmentStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.Transaction` | `string` | Sim | Código da transação na Hotmart vinculada ao pedido (obrigatório). |
| `req.Status` | `string` | Sim | Novo status logístico do envio (obrigatório). |
| `req.OccurredAt` | `*EpochMillis` | Não | Data e hora em que a mudança de status ocorreu, em milissegundos UTC. |
| `req.Description` | `string` | Não | Observação opcional legível sobre a atualização do envio. |

**Retorno:** `(ShipmentStatusResponse, *Response, error)`. Confirmação com transação e status registrado, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação na Hotmart. |
| `Status` | `string` | Status logístico confirmado pela API. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.PhysicalProducts.UpdateShipmentStatus(ctx, hotmart.ShipmentStatusRequest{
	Transaction: "HP17715690036014",
	Status:      "SHIPPED",
})
if err != nil {
	return err
}
_ = res
```

### PhysicalProducts.UpdateStatus

Altera o status de venda de um produto físico (por exemplo, ACTIVE ou PAUSED). Não repete automaticamente.

**Quando usar:** Use para ativar ou pausar a comercialização de um produto físico.

**Rota da API:** `PUT /physicalproducts/api/v1/product/{product_ucode}/status`

```go
func (s *PhysicalProductsService) UpdateStatus(ctx context.Context, productUCode string, req PhysicalProductStatusRequest) (PhysicalProductStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productUCode` | `string` | Sim | Código único (UCode) do produto físico. |
| `req.Status` | `string` | Sim | Novo status de venda do produto físico (obrigatório). |

**Retorno:** `(PhysicalProductStatusResponse, *Response, error)`. Confirmação com ProductUCode e status atualizado, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProductUCode` | `string` | Código único do produto físico. |
| `Status` | `string` | Status de venda gravado na Hotmart. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.PhysicalProducts.UpdateStatus(ctx, "pp-abc123", hotmart.PhysicalProductStatusRequest{
	Status: "PAUSED",
})
if err != nil {
	return err
}
_ = res
```

### PhysicalProducts.UpdateVariants

Atualiza as variações de SKU, preço e estoque de um produto físico. Exige slice não-nil (passe slice vazio apenas se quiser limpar explicitamente). Não repete automaticamente.

**Quando usar:** Use para sincronizar alterações de estoque ou preço das variações de um produto físico.

**Rota da API:** `PATCH /physicalproducts/api/v1/product/{product_ucode}/variants`

```go
func (s *PhysicalProductsService) UpdateVariants(ctx context.Context, productUCode string, req PhysicalProductVariantsRequest) (PhysicalProductResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productUCode` | `string` | Sim | Código único (UCode) do produto físico. |
| `req.Variants.SKU` | `string` | Sim | Código SKU da variação. |
| `req.Variants.Name` | `string` | Sim | Nome de exibição da variação. |
| `req.Variants.Price.Value` | `Decimal` | Sim | Preço exato da variação em Decimal. |
| `req.Variants.Price.CurrencyCode` | `string` | Não | Código ISO 4217 da moeda. |
| `req.Variants.Stock` | `*int` | Não | Quantidade atual em estoque da variação. |
| `req.Variants.Attributes` | `json.RawMessage` | Não | Atributos livres da variação em JSON bruto. |

**Retorno:** `(PhysicalProductResponse, *Response, error)`. Produto físico atualizado e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProductUCode` | `string` | Código único do produto físico na Hotmart. |
| `ProductID` | `int64` | Identificador numérico do produto físico. |
| `Name` | `string` | Nome do produto físico. |
| `Status` | `string` | Situação atual do produto físico. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
prod, _, err := client.PhysicalProducts.UpdateVariants(ctx, "pp-abc123", hotmart.PhysicalProductVariantsRequest{
	Variants: []hotmart.PhysicalProductVariant{
		{SKU: "CAM-G", Name: "Tamanho G", Price: hotmart.Money{Value: hotmart.Decimal("79.90"), CurrencyCode: "BRL"}},
	},
})
if err != nil {
	return err
}
_ = prod
```

### PhysicalProducts.UpdateWebhook

Atualiza a URL, os eventos ou o token de um webhook de produtos físicos existente. Não repete automaticamente.

**Quando usar:** Use ao mudar o endereço receptor ou a lista de eventos de um webhook já criado.

**Rota da API:** `PUT /physicalproducts/api/v1/webhook/{webhook_id}`

```go
func (s *PhysicalProductsService) UpdateWebhook(ctx context.Context, webhookID string, req PhysicalWebhookRequest) (PhysicalWebhookResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `webhookID` | `string` | Sim | Identificador do webhook a atualizar. |
| `req.URL` | `string` | Sim | Nova URL HTTPS de destino (obrigatório). |
| `req.Events` | `[]string` | Sim | Lista atualizada de eventos assinados (não pode ser nil). |

**Retorno:** `(PhysicalWebhookResponse, *Response, error)`. Webhook atualizado e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `WebhookID` | `string` | Identificador único do webhook. |
| `URL` | `string` | Endereço HTTPS configurado para entrega. |
| `Events` | `[]string` | Lista de eventos assinados. |
| `Status` | `string` | Situação atual do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
wh, _, err := client.PhysicalProducts.UpdateWebhook(ctx, "wh-123", hotmart.PhysicalWebhookRequest{
	URL:    "https://example.com/webhooks/hotmart-v2",
	Events: []string{"ORDER_FULFILLMENT"},
})
if err != nil {
	return err
}
_ = wh
```

## Products

Listagem de produtos, consulta de ofertas e planos e controle do envio de e-mails transacionais.

### Products.All

Percorre automaticamente todas as páginas de produtos da conta.

**Quando usar:** Use quando precisar varrer todos os produtos sem controlar PageToken manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando Products.List repetidamente.

```go
func (s *ProductsService) All(ctx context.Context, opts ProductsListOptions) iter.Seq2[Product, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ID` | `int64` | Não | Identificador numérico do produto para filtrar. |
| `opts.Status` | `ProductStatus` | Não | Status do produto usado como filtro. |
| `opts.Format` | `string` | Não | Formato do produto usado como filtro. |

**Retorno:** `iter.Seq2[Product, error]`. Iterador Go (iter.Seq2) que entrega um produto por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for prod, err := range client.Products.All(ctx, hotmart.ProductsListOptions{}) {
	if err != nil {
		return err
	}
	_ = prod
}
```

### Products.List

Lista uma página de produtos cadastrados na conta Hotmart, com filtros por ID, status e formato.

**Quando usar:** Use para descobrir IDs, UCodes, status e formatos dos produtos da conta.

**Rota da API:** `GET /products/api/v1/products`

```go
func (s *ProductsService) List(ctx context.Context, opts ProductsListOptions) (Page[Product], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ID` | `int64` | Não | Identificador numérico do produto para filtrar um item específico. |
| `opts.Status` | `ProductStatus` | Não | Status do produto usado como filtro (por exemplo, ACTIVE, DRAFT ou PAUSED). |
| `opts.Format` | `string` | Não | Formato do produto usado como filtro (por exemplo, ONLINE_COURSE ou EBOOK). |

**Retorno:** `(Page[Product], *Response, error)`. Página de produtos (Page[Product]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Products.List(ctx, hotmart.ProductsListOptions{
	Status: hotmart.ProductStatusActive,
})
if err != nil {
	return err
}
_ = page
```

### Products.Offers

Lista uma página de ofertas configuradas para um produto específico pelo UCode.

**Quando usar:** Use para consultar códigos de oferta, preços, modo de pagamento e oferta principal de um produto.

**Rota da API:** `GET /products/api/v1/products/{ucode}/offers`

```go
func (s *ProductsService) Offers(ctx context.Context, ucode string, opts ListOptions) (Page[ProductOffer], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `ucode` | `string` | Sim | Código único (UCode) do produto na Hotmart. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |

**Retorno:** `(Page[ProductOffer], *Response, error)`. Página de ofertas (Page[ProductOffer]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Products.Offers(ctx, "ucode-produto-01", hotmart.ListOptions{})
if err != nil {
	return err
}
_ = page
```

### Products.Plans

Lista uma página de planos de assinatura configurados para um produto específico pelo UCode.

**Quando usar:** Use para consultar periodicidade, período de teste, ciclos máximos e preço dos planos do produto.

**Rota da API:** `GET /products/api/v1/products/{ucode}/plans`

```go
func (s *ProductsService) Plans(ctx context.Context, ucode string, opts ListOptions) (Page[ProductPlan], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `ucode` | `string` | Sim | Código único (UCode) do produto na Hotmart. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |

**Retorno:** `(Page[ProductPlan], *Response, error)`. Página de planos (Page[ProductPlan]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Products.Plans(ctx, "ucode-produto-01", hotmart.ListOptions{})
if err != nil {
	return err
}
_ = page
```

### Products.UpdateConfiguration

Bloqueia ou libera o envio de e-mails transacionais da Hotmart para os compradores de um produto. Atenção: afeta diretamente a comunicação enviada ao cliente final e nunca repete automaticamente.

**Quando usar:** Use quando sua empresa enviar os próprios e-mails transacionais e quiser desligar (ou religar) os disparos automáticos da Hotmart para o produto.

**Rota da API:** `PUT /products/api/v1/product/configuration/{product_id}`

```go
func (s *ProductsService) UpdateConfiguration(ctx context.Context, productID int64, req ProductConfigurationRequest) (ProductConfigurationResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `productID` | `int64` | Sim | Identificador numérico do produto a configurar. |
| `req.BlockTransactionalEmails` | `*bool` | Não | Quando true, bloqueia o envio de e-mails transacionais da Hotmart; quando false, mantém ou reativa o envio. Campo obrigatório (não pode ser nil). |

**Retorno:** `(ProductConfigurationResponse, *Response, error)`. Configuração aplicada com ProductID e estado do bloqueio, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProductID` | `int64` | Identificador numérico do produto configurado. |
| `BlockTransactionalEmails` | `bool` | Indica se os e-mails transacionais da Hotmart estão bloqueados para o produto. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
bloquear := true
cfg, _, err := client.Products.UpdateConfiguration(ctx, 1234567, hotmart.ProductConfigurationRequest{
	BlockTransactionalEmails: &bloquear,
})
if err != nil {
	return err
}
_ = cfg
```

## Sales

Consulta de histórico, resumo, participantes, comissões e composição de preço das vendas, além de reembolso e emissão de segunda via de boleto.

### Sales.AllHistory

Percorre automaticamente todas as páginas do histórico de vendas que atendem aos filtros informados.

**Quando usar:** Use para exportar ou sincronizar um período completo de vendas sem controlar PageToken manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando Sales.History repetidamente.

```go
func (s *SalesService) AllHistory(ctx context.Context, opts SalesHistoryOptions) iter.Seq2[SalesHistoryItem, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.StartDate` | `EpochMillis` | Não | Início do intervalo de datas em milissegundos UTC. |
| `opts.EndDate` | `EpochMillis` | Não | Fim do intervalo de datas em milissegundos UTC. |
| `opts.SalesSource` | `string` | Não | Filtra pelo parâmetro de rastreamento src. |
| `opts.Transaction` | `string` | Não | Filtra pelo código único da transação. |
| `opts.BuyerName` | `string` | Não | Filtra pelo nome do comprador. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |
| `opts.PaymentType` | `PaymentType` | Não | Filtra pelo meio de pagamento. |
| `opts.OfferCode` | `string` | Não | Filtra pelo código da oferta. |
| `opts.CommissionAs` | `CommissionRole` | Não | Filtra pelo papel na comissão. |

**Retorno:** `iter.Seq2[SalesHistoryItem, error]`. Iterador Go (iter.Seq2) que entrega uma venda por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for item, err := range client.Sales.AllHistory(ctx, hotmart.SalesHistoryOptions{}) {
	if err != nil {
		return err
	}
	_ = item
}
```

### Sales.Commissions

Lista as divisões de comissão de cada venda entre produtor, coprodutor e afiliados.

**Quando usar:** Use para conferência contábil, fechamento de comissões e taxa de câmbio de repasse.

**Rota da API:** `GET /payments/api/v1/sales/commissions`

```go
func (s *SalesService) Commissions(ctx context.Context, opts SalesCommissionsOptions) (Page[SalesCommissionsItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.StartDate` | `EpochMillis` | Não | Início do intervalo de datas em milissegundos UTC. |
| `opts.EndDate` | `EpochMillis` | Não | Fim do intervalo de datas em milissegundos UTC. |
| `opts.Transaction` | `string` | Não | Filtra por código único da transação. |
| `opts.CommissionAs` | `CommissionRole` | Não | Filtra pelo papel da conta na comissão. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |

**Retorno:** `(Page[SalesCommissionsItem], *Response, error)`. Página de comissões por transação (Page[SalesCommissionsItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Sales.Commissions(ctx, hotmart.SalesCommissionsOptions{
	Transaction: "HP17715690036014",
})
if err != nil {
	return err
}
_ = page
```

### Sales.GenerateBillet

Gera uma nova via de boleto bancário para uma venda, permitindo opcionalmente definir novo vencimento. Atenção: cria um título de pagamento e nunca repete automaticamente.

**Quando usar:** Use quando o boleto original venceu ou o comprador pediu uma segunda via.

**Rota da API:** `PUT /payments/api/v1/sales/{transaction}/billet`

```go
func (s *SalesService) GenerateBillet(ctx context.Context, transaction string, req GenerateBilletRequest) (GenerateBilletResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `transaction` | `string` | Sim | Código único da transação na Hotmart. |
| `req.DueDate` | `*EpochMillis` | Não | Nova data de vencimento opcional em milissegundos UTC. |

**Retorno:** `(GenerateBilletResponse, *Response, error)`. Dados do novo boleto (link, código de barras e vencimento) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação na Hotmart. |
| `BilletURL` | `string` | Endereço web para abrir ou imprimir o boleto. |
| `BilletBarcode` | `string` | Linha digitável ou código de barras para pagamento. |
| `DueDate` | `EpochMillis` | Data de vencimento do boleto em milissegundos UTC. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Sales.GenerateBillet(ctx, "HP17715690036014", hotmart.GenerateBilletRequest{})
if err != nil {
	return err
}
_ = res
```

### Sales.History

Consulta uma página do histórico de vendas da conta com filtros por período, produto, comprador, status e meio de pagamento. Consultas amplas sem janela curta de datas podem receber HTTP 502 por limite de 30 segundos do banco da Hotmart.

**Quando usar:** Use para conciliar vendas, consultar status de pagamento ou auditar pedidos em uma janela de datas definida.

**Rota da API:** `GET /payments/api/v1/sales/history`

```go
func (s *SalesService) History(ctx context.Context, opts SalesHistoryOptions) (Page[SalesHistoryItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.StartDate` | `EpochMillis` | Não | Início do intervalo de datas em milissegundos UTC. |
| `opts.EndDate` | `EpochMillis` | Não | Fim do intervalo de datas em milissegundos UTC. |
| `opts.SalesSource` | `string` | Não | Filtra pelo parâmetro de rastreamento src. |
| `opts.Transaction` | `string` | Não | Filtra pelo código único da transação. |
| `opts.BuyerName` | `string` | Não | Filtra pelo nome do comprador. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |
| `opts.PaymentType` | `PaymentType` | Não | Filtra pelo meio de pagamento. |
| `opts.OfferCode` | `string` | Não | Filtra pelo código da oferta. |
| `opts.CommissionAs` | `CommissionRole` | Não | Filtra pelo papel na comissão. |

**Retorno:** `(Page[SalesHistoryItem], *Response, error)`. Página de vendas (Page[SalesHistoryItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Sales.History(ctx, hotmart.SalesHistoryOptions{
	TransactionStatus: hotmart.TransactionStatusApproved,
})
if err != nil {
	return err
}
_ = page
```

### Sales.PriceDetails

Detalha a composição financeira de cada venda: preço base, valor total, impostos (VAT), taxa da Hotmart, cupom aplicado e câmbio.

**Quando usar:** Use para reconciliação financeira detalhada de taxas, descontos e tributos.

**Rota da API:** `GET /payments/api/v1/sales/price/details`

```go
func (s *SalesService) PriceDetails(ctx context.Context, opts SalesPriceDetailsOptions) (Page[SalesPriceDetailsItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.StartDate` | `EpochMillis` | Não | Início do intervalo de datas em milissegundos UTC. |
| `opts.EndDate` | `EpochMillis` | Não | Fim do intervalo de datas em milissegundos UTC. |
| `opts.Transaction` | `string` | Não | Filtra por código da transação. |
| `opts.PaymentType` | `PaymentType` | Não | Filtra pelo meio de pagamento. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |

**Retorno:** `(Page[SalesPriceDetailsItem], *Response, error)`. Página com o detalhamento de preço por transação (Page[SalesPriceDetailsItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Sales.PriceDetails(ctx, hotmart.SalesPriceDetailsOptions{
	Transaction: "HP17715690036014",
})
if err != nil {
	return err
}
_ = page
```

### Sales.Refund

Solicita o reembolso total de uma venda. Atenção: movimenta dinheiro, avisa o comprador final e não pode ser desfeita. O SDK nunca repete esta chamada automaticamente.

**Quando usar:** Use quando o comprador pedir devolução ou quando precisar estornar uma transação aprovada.

**Rota da API:** `PUT /payments/api/v1/sales/{transaction_code}/refund`

```go
func (s *SalesService) Refund(ctx context.Context, transactionCode string) (RefundResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `transactionCode` | `string` | Sim | Código único da transação na Hotmart a ser reembolsada. |

**Retorno:** `(RefundResponse, *Response, error)`. Confirmação com o código da transação e o novo status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação reembolsada. |
| `Status` | `TransactionStatus` | Novo status da transação após o pedido de reembolso. |

**Erros para tratar:**

- `ErrWriteResponseUnreadable`: A Hotmart respondeu 2xx (aceitou o pedido de reembolso), mas não foi possível ler o corpo. Consulte Sales.History antes de tentar novamente para evitar duplicidade.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.

**Exemplo:**

```go
res, _, err := client.Sales.Refund(ctx, "HP17715690036014")
if err != nil {
	return err
}
_ = res
```

### Sales.Summary

Retorna o resumo consolidado de quantidade e valor total das vendas agrupado por moeda.

**Quando usar:** Use em painéis financeiros e relatórios rápidos de faturamento por período ou produto.

**Rota da API:** `GET /payments/api/v1/sales/summary`

```go
func (s *SalesService) Summary(ctx context.Context, opts SalesSummaryOptions) (Page[SalesSummaryItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.StartDate` | `EpochMillis` | Não | Início do intervalo de datas em milissegundos UTC. |
| `opts.EndDate` | `EpochMillis` | Não | Fim do intervalo de datas em milissegundos UTC. |
| `opts.SalesSource` | `string` | Não | Filtra pelo parâmetro de rastreamento src. |
| `opts.Transaction` | `string` | Não | Filtra por código da transação. |
| `opts.AffiliateName` | `string` | Não | Nome do afiliado usado para filtrar o resumo. |
| `opts.PaymentType` | `PaymentType` | Não | Filtra pelo meio de pagamento. |
| `opts.OfferCode` | `string` | Não | Filtra pelo código da oferta. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |

**Retorno:** `(Page[SalesSummaryItem], *Response, error)`. Página de totais agrupados por moeda (Page[SalesSummaryItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Sales.Summary(ctx, hotmart.SalesSummaryOptions{
	ProductID: 1234567,
})
if err != nil {
	return err
}
_ = page
```

### Sales.Users

Lista os participantes (comprador, produtor, afiliado) envolvidos nas vendas, incluindo documentos e endereço quando disponíveis.

**Quando usar:** Use quando precisar de CPF/CNPJ, telefone ou endereço do comprador para emissão de nota fiscal ou envio.

**Rota da API:** `GET /payments/api/v1/sales/users`

```go
func (s *SalesService) Users(ctx context.Context, opts SalesUsersOptions) (Page[SalesUsersItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.StartDate` | `EpochMillis` | Não | Início do intervalo de datas em milissegundos UTC. |
| `opts.EndDate` | `EpochMillis` | Não | Fim do intervalo de datas em milissegundos UTC. |
| `opts.SalesSource` | `string` | Não | Filtra pelo parâmetro de rastreamento src. |
| `opts.Transaction` | `string` | Não | Filtra por código da transação. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador. |
| `opts.BuyerName` | `string` | Não | Filtra pelo nome do comprador. |
| `opts.CommissionAs` | `CommissionRole` | Não | Filtra pelo papel na comissão. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |

**Retorno:** `(Page[SalesUsersItem], *Response, error)`. Página de transações com seus participantes (Page[SalesUsersItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Sales.Users(ctx, hotmart.SalesUsersOptions{
	Transaction: "HP17715690036014",
})
if err != nil {
	return err
}
_ = page
```

## Subscriptions

Consulta de assinaturas, transações e compras, cancelamento, reativação, troca de dia de cobrança e troca de plano.

### Subscriptions.All

Percorre automaticamente todas as páginas de assinaturas que atendem aos filtros informados.

**Quando usar:** Use para sincronizar toda a base de assinaturas sem gerenciar PageToken manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando Subscriptions.List repetidamente.

```go
func (s *SubscriptionsService) All(ctx context.Context, opts SubscriptionsListOptions) iter.Seq2[SubscriptionItem, error]
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | - | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | - | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | - | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | - | Filtra por identificador numérico do produto. |
| `opts.Plan` | `string` | Não | - | Nome do plano usado como filtro. |
| `opts.PlanID` | `int64` | Não | - | Identificador numérico do plano. |
| `opts.AccessionDate` | `EpochMillis` | Não | - | Início do período de adesão em milissegundos UTC. |
| `opts.EndAccessionDate` | `EpochMillis` | Não | - | Fim do período de adesão em milissegundos UTC. |
| `opts.Status` | `SubscriptionStatus` | Não | - | Status da assinatura usado como filtro. |
| `opts.SubscriberCode` | `string` | Não | - | Filtra pelo código do assinante. |
| `opts.SubscriberEmail` | `string` | Não | formato: email | E-mail do assinante usado como filtro. |
| `opts.Transaction` | `string` | Não | - | Filtra pelo código da transação. |
| `opts.Trial` | `*bool` | Não | - | Quando informado, filtra assinaturas em período de teste (true) ou fora dele (false). |
| `opts.CancelationDate` | `EpochMillis` | Não | - | Início do período de cancelamento em milissegundos UTC. |
| `opts.EndCancelationDate` | `EpochMillis` | Não | - | Fim do período de cancelamento em milissegundos UTC. |
| `opts.DateNextCharge` | `EpochMillis` | Não | - | Início do período da próxima cobrança prevista em milissegundos UTC. |
| `opts.EndDateNextCharge` | `EpochMillis` | Não | - | Fim do período da próxima cobrança prevista em milissegundos UTC. |

**Retorno:** `iter.Seq2[SubscriptionItem, error]`. Iterador Go (iter.Seq2) que entrega uma assinatura por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for sub, err := range client.Subscriptions.All(ctx, hotmart.SubscriptionsListOptions{}) {
	if err != nil {
		return err
	}
	_ = sub
}
```

### Subscriptions.Cancel

Cancela uma assinatura individual. Atenção: interrompe cobranças futuras e pode enviar e-mail de aviso ao assinante conforme SendMail. O SDK nunca repete esta chamada automaticamente.

**Quando usar:** Use quando o cliente ou a operação solicitar o encerramento da recorrência.

**Rota da API:** `POST /payments/api/v1/subscriptions/{subscriber_code}/cancel`

```go
func (s *SubscriptionsService) Cancel(ctx context.Context, subscriberCode string, req CancelSubscriptionRequest) (SubscriptionStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `subscriberCode` | `string` | Sim | Código único do assinante cuja assinatura será cancelada. |
| `req.SendMail` | `*bool` | Não | Define se a Hotmart deve enviar e-mail avisando o assinante sobre o cancelamento. Omita para manter o padrão da Hotmart. |

**Retorno:** `(SubscriptionStatusResponse, *Response, error)`. Estado atualizado da assinatura após o cancelamento e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `SubscriptionStatus` | Novo status da assinatura. |
| `SubscriberCode` | `string` | Código único do assinante. |
| `CreationDate` | `EpochMillis` | Data e hora de criação da assinatura em milissegundos UTC. |
| `CurrentRecurrency` | `int` | Número do ciclo de recorrência atual. |
| `DateLastRecurrency` | `EpochMillis` | Data da última recorrência processada em milissegundos UTC. |
| `DateNextCharge` | `EpochMillis` | Data prevista da próxima cobrança em milissegundos UTC. |
| `DueDay` | `int` | Dia do mês configurado para cobrança. |
| `TrialPeriod` | `int` | Duração do período de teste em dias. |
| `IntervalTypeBetweenCharges` | `string` | Unidade do intervalo entre cobranças (como DAY ou MONTH). |
| `IntervalBetweenCharges` | `int` | Quantidade de unidades entre cada cobrança. |
| `MaxChargeCycles` | `int` | Número máximo de ciclos configurados no plano. |
| `ActivationDate` | `EpochMillis` | Data e hora de ativação da assinatura em milissegundos UTC. |
| `Shopper` | `SubscriptionShopper` | E-mail e telefone de contato do assinante. |
| `FailSubscriptions` | `[]SubscriptionBatchFailure` | Eventuais falhas por item devolvidas na resposta. |
| `SuccessSubscriptions` | `[]SubscriptionBatchSuccess` | Eventuais sucessos por item devolvidos na resposta. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
enviarEmail := true
res, _, err := client.Subscriptions.Cancel(ctx, "SUB123456", hotmart.CancelSubscriptionRequest{
	SendMail: &enviarEmail,
})
if err != nil {
	return err
}
_ = res
```

### Subscriptions.CancelBatch

Cancela várias assinaturas em lote, separando sucessos e falhas por item. Atenção: interrompe cobranças futuras e pode avisar os assinantes por e-mail. Nunca repete automaticamente.

**Quando usar:** Use para cancelar múltiplos assinantes em uma única chamada.

**Rota da API:** `POST /payments/api/v1/subscriptions/cancel`

```go
func (s *SubscriptionsService) CancelBatch(ctx context.Context, req CancelSubscriptionsBatchRequest) (SubscriptionBatchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.SubscriberCodes` | `[]string` | Sim | Lista não vazia de códigos de assinantes a cancelar. |
| `req.SendMail` | `*bool` | Não | Define se a Hotmart deve enviar e-mail aos assinantes sobre o cancelamento. |

**Retorno:** `(SubscriptionBatchResponse, *Response, error)`. Resultado do lote com listas separadas de assinaturas canceladas e com falha, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SuccessSubscriptions` | `[]SubscriptionBatchSuccess` | Assinaturas processadas com sucesso. |
| `FailSubscriptions` | `[]SubscriptionBatchFailure` | Assinaturas que falharam com o respectivo erro. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
enviarEmail := false
res, _, err := client.Subscriptions.CancelBatch(ctx, hotmart.CancelSubscriptionsBatchRequest{
	SubscriberCodes: []string{"SUB123456"},
	SendMail:        &enviarEmail,
})
if err != nil {
	return err
}
_ = res
```

### Subscriptions.ChangeDueDay

Altera o dia do mês em que a assinatura é cobrada. Atenção: modifica o calendário financeiro recorrente do cliente e nunca repete automaticamente.

**Quando usar:** Use quando o assinante pedir para mudar o dia de vencimento da mensalidade.

**Rota da API:** `PATCH /payments/api/v1/subscriptions/{subscriber_code}`

```go
func (s *SubscriptionsService) ChangeDueDay(ctx context.Context, subscriberCode string, req ChangeDueDayRequest) (ChangeDueDayResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `subscriberCode` | `string` | Sim | - | Código único do assinante. |
| `req.DueDay` | `int` | Sim | mín.: 1; máx.: 31 | Novo dia do mês para cobrança, entre 1 e 31 (obrigatório). |

**Retorno:** `(ChangeDueDayResponse, *Response, error)`. Novo dia de cobrança e nova data prevista da próxima cobrança, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SubscriberCode` | `string` | Código único do assinante alterado. |
| `DueDay` | `int` | Novo dia do mês configurado para cobrança. |
| `DateNextCharge` | `EpochMillis` | Nova data prevista da próxima cobrança em milissegundos UTC. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Subscriptions.ChangeDueDay(ctx, "SUB123456", hotmart.ChangeDueDayRequest{
	DueDay: 15,
})
if err != nil {
	return err
}
_ = res
```

### Subscriptions.List

Lista uma página de assinaturas com filtros por produto, plano, status, período de adesão, cancelamento ou próxima cobrança.

**Quando usar:** Use para consultar assinantes ativos, atrasados ou cancelados e localizar o subscriber_code.

**Rota da API:** `GET /payments/api/v1/subscriptions`

```go
func (s *SubscriptionsService) List(ctx context.Context, opts SubscriptionsListOptions) (Page[SubscriptionItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | - | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | - | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | - | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | - | Filtra por identificador numérico do produto. |
| `opts.Plan` | `string` | Não | - | Nome do plano usado como filtro. |
| `opts.PlanID` | `int64` | Não | - | Identificador numérico do plano. |
| `opts.AccessionDate` | `EpochMillis` | Não | - | Início do período de adesão em milissegundos UTC. |
| `opts.EndAccessionDate` | `EpochMillis` | Não | - | Fim do período de adesão em milissegundos UTC. |
| `opts.Status` | `SubscriptionStatus` | Não | - | Status da assinatura usado como filtro (por exemplo, ACTIVE ou DELAYED). |
| `opts.SubscriberCode` | `string` | Não | - | Filtra pelo código do assinante. |
| `opts.SubscriberEmail` | `string` | Não | formato: email | E-mail do assinante usado como filtro. |
| `opts.Transaction` | `string` | Não | - | Filtra pelo código da transação. |
| `opts.Trial` | `*bool` | Não | - | Quando informado, filtra assinaturas em período de teste (true) ou fora dele (false). |
| `opts.CancelationDate` | `EpochMillis` | Não | - | Início do período de cancelamento em milissegundos UTC. |
| `opts.EndCancelationDate` | `EpochMillis` | Não | - | Fim do período de cancelamento em milissegundos UTC. |
| `opts.DateNextCharge` | `EpochMillis` | Não | - | Início do período da próxima cobrança prevista em milissegundos UTC. |
| `opts.EndDateNextCharge` | `EpochMillis` | Não | - | Fim do período da próxima cobrança prevista em milissegundos UTC. |

**Retorno:** `(Page[SubscriptionItem], *Response, error)`. Página de assinaturas (Page[SubscriptionItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Subscriptions.List(ctx, hotmart.SubscriptionsListOptions{
	Status: hotmart.SubscriptionStatusActive,
})
if err != nil {
	return err
}
_ = page
```

### Subscriptions.ListSwitchPlans

Lista os planos de destino elegíveis para troca de plano de um assinante específico.

**Quando usar:** Use antes de chamar SwitchPlan para obter o OfferKey válido do plano de destino.

**Rota da API:** `GET /payments/api/v1/subscriptions/switch-plan/plans`

```go
func (s *SubscriptionsService) ListSwitchPlans(ctx context.Context, opts SwitchPlanListOptions) (SwitchPlanListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ProductID` | `int64` | Não | Identificador numérico do produto da assinatura (obrigatório). |
| `opts.SubscriberCode` | `string` | Não | Código único do assinante (obrigatório). |
| `opts.Select` | `string` | Não | Lista opcional de campos para Custom Response. |

**Retorno:** `(SwitchPlanListResponse, *Response, error)`. Lista de planos elegíveis com OfferKey, periodicidade e preço, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Plans` | `[]SwitchPlanOption` | Opções de plano disponíveis para migrar o assinante. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
plans, _, err := client.Subscriptions.ListSwitchPlans(ctx, hotmart.SwitchPlanListOptions{
	ProductID:      1234567,
	SubscriberCode: "SUB123456",
})
if err != nil {
	return err
}
_ = plans
```

### Subscriptions.Purchases

Lista todas as compras e cobranças históricas de um único assinante.

**Quando usar:** Use para ver todo o histórico de pagamentos de um subscriber_code específico.

**Rota da API:** `GET /payments/api/v1/subscriptions/{subscriber_code}/purchases`

```go
func (s *SubscriptionsService) Purchases(ctx context.Context, subscriberCode string) ([]SubscriptionPurchase, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `subscriberCode` | `string` | Sim | Código único do assinante na Hotmart. |

**Retorno:** `([]SubscriptionPurchase, *Response, error)`. Lista completa de cobranças do assinante e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Transaction` | `string` | Código da transação na Hotmart. |
| `ApprovedDate` | `EpochMillis` | Data e hora de aprovação do pagamento em milissegundos UTC. |
| `PaymentEngine` | `string` | Nome do processador de pagamento utilizado. |
| `Status` | `TransactionStatus` | Status da transação. |
| `Price` | `Money` | Valor e moeda da cobrança. |
| `PaymentType` | `PaymentType` | Meio de pagamento utilizado. |
| `PaymentMethod` | `string` | Código detalhado do método de pagamento. |
| `RecurrencyNumber` | `int` | Número sequencial do ciclo de recorrência. |
| `UnderWarranty` | `bool` | Indica se a cobrança ainda está dentro do prazo de garantia. |
| `PurchaseSubscription` | `bool` | Indica se a compra faz parte de uma assinatura. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
items, _, err := client.Subscriptions.Purchases(ctx, "SUB123456")
if err != nil {
	return err
}
_ = items
```

### Subscriptions.Reactivate

Solicita a reativação de uma assinatura cancelada ou atrasada. Atenção: pode cobrar o assinante imediatamente (se Charge for true) e envia e-mail ao cliente final com link de pagamento. Nunca repete automaticamente.

**Quando usar:** Use para retomar uma assinatura existente. O campo Charge é obrigatório (true ou false) para evitar cobrança imediata sem intenção.

**Rota da API:** `POST /payments/api/v1/subscriptions/{subscriber_code}/reactivate`

```go
func (s *SubscriptionsService) Reactivate(ctx context.Context, subscriberCode string, req ReactivateSubscriptionRequest) (SubscriptionStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `subscriberCode` | `string` | Sim | Código único do assinante a reativar. |
| `req.Charge` | `*bool` | Não | Obrigatório (não pode ser nil): true gera cobrança imediata na reativação; false reativa sem cobrar no ato. |

**Retorno:** `(SubscriptionStatusResponse, *Response, error)`. Estado atualizado da assinatura e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `SubscriptionStatus` | Novo status da assinatura. |
| `SubscriberCode` | `string` | Código único do assinante. |
| `CreationDate` | `EpochMillis` | Data e hora de criação da assinatura em milissegundos UTC. |
| `CurrentRecurrency` | `int` | Número do ciclo de recorrência atual. |
| `DateLastRecurrency` | `EpochMillis` | Data da última recorrência processada em milissegundos UTC. |
| `DateNextCharge` | `EpochMillis` | Data prevista da próxima cobrança em milissegundos UTC. |
| `DueDay` | `int` | Dia do mês configurado para cobrança. |
| `TrialPeriod` | `int` | Duração do período de teste em dias. |
| `IntervalTypeBetweenCharges` | `string` | Unidade do intervalo entre cobranças (como DAY ou MONTH). |
| `IntervalBetweenCharges` | `int` | Quantidade de unidades entre cada cobrança. |
| `MaxChargeCycles` | `int` | Número máximo de ciclos configurados no plano. |
| `ActivationDate` | `EpochMillis` | Data e hora de ativação da assinatura em milissegundos UTC. |
| `Shopper` | `SubscriptionShopper` | E-mail e telefone de contato do assinante. |
| `FailSubscriptions` | `[]SubscriptionBatchFailure` | Eventuais falhas por item devolvidas na resposta. |
| `SuccessSubscriptions` | `[]SubscriptionBatchSuccess` | Eventuais sucessos por item devolvidos na resposta. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
cobrar := false
res, _, err := client.Subscriptions.Reactivate(ctx, "SUB123456", hotmart.ReactivateSubscriptionRequest{
	Charge: &cobrar,
})
if err != nil {
	return err
}
_ = res
```

### Subscriptions.ReactivateBatch

Solicita a reativação de várias assinaturas em lote. Atenção: pode cobrar imediatamente (se Charge for true) e envia e-mails aos assinantes. Nunca repete automaticamente.

**Quando usar:** Use para reativar vários assinantes de uma vez, sempre definindo Charge explicitamente.

**Rota da API:** `POST /payments/api/v1/subscriptions/reactivate`

```go
func (s *SubscriptionsService) ReactivateBatch(ctx context.Context, req ReactivateSubscriptionsBatchRequest) (SubscriptionBatchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.SubscriberCodes` | `[]string` | Sim | Lista não vazia de códigos de assinantes a reativar. |
| `req.Charge` | `*bool` | Não | Obrigatório (não pode ser nil): true cobra imediatamente na reativação; false reativa sem cobrar no ato. |

**Retorno:** `(SubscriptionBatchResponse, *Response, error)`. Resultado do lote com sucessos e falhas por assinante, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SuccessSubscriptions` | `[]SubscriptionBatchSuccess` | Assinaturas processadas com sucesso. |
| `FailSubscriptions` | `[]SubscriptionBatchFailure` | Assinaturas que falharam com o respectivo erro. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
cobrar := false
res, _, err := client.Subscriptions.ReactivateBatch(ctx, hotmart.ReactivateSubscriptionsBatchRequest{
	SubscriberCodes: []string{"SUB123456"},
	Charge:          &cobrar,
})
if err != nil {
	return err
}
_ = res
```

### Subscriptions.Summary

Retorna uma página com o resumo das assinaturas, tempo de permanência e dados da última recorrência.

**Quando usar:** Use para acompanhar retenção e saúde das recorrências sem precisar consultar cada assinatura individualmente.

**Rota da API:** `GET /payments/api/v1/subscriptions/summary`

```go
func (s *SubscriptionsService) Summary(ctx context.Context, opts SubscriptionsSummaryOptions) (Page[SubscriptionSummaryItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.SubscriberCode` | `string` | Não | Filtra pelo código do assinante. |
| `opts.AccessionDate` | `EpochMillis` | Não | Início do período de adesão em milissegundos UTC. |
| `opts.EndAccessionDate` | `EpochMillis` | Não | Fim do período de adesão em milissegundos UTC. |
| `opts.DateNextCharge` | `EpochMillis` | Não | Início do período da próxima cobrança em milissegundos UTC. |
| `opts.EndDateNextCharge` | `EpochMillis` | Não | Fim do período da próxima cobrança em milissegundos UTC. |

**Retorno:** `(Page[SubscriptionSummaryItem], *Response, error)`. Página de resumos de assinatura (Page[SubscriptionSummaryItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Subscriptions.Summary(ctx, hotmart.SubscriptionsSummaryOptions{
	ProductID: 1234567,
})
if err != nil {
	return err
}
_ = page
```

### Subscriptions.SwitchPlan

Migra um assinante para outro plano elegível. Atenção: altera valor e regras da cobrança recorrente do cliente e nunca repete automaticamente.

**Quando usar:** Use para realizar upgrade ou downgrade de plano após obter o OfferKey em ListSwitchPlans.

**Rota da API:** `POST /payments/api/v1/subscriptions/switch-plan`

```go
func (s *SubscriptionsService) SwitchPlan(ctx context.Context, req SwitchPlanRequest) (SwitchPlanResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `req.SubscriberCode` | `string` | Sim | Código único do assinante que trocará de plano (obrigatório). |
| `req.OfferKey` | `string` | Sim | Chave da oferta do plano de destino obtida em ListSwitchPlans (obrigatório). |

**Retorno:** `(SwitchPlanResponse, *Response, error)`. Confirmação da troca com assinante, nova OfferKey e status atualizado, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SubscriberCode` | `string` | Código único do assinante. |
| `OfferKey` | `string` | Chave da oferta do novo plano aplicado. |
| `Status` | `SubscriptionStatus` | Status da assinatura após a troca. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Subscriptions.SwitchPlan(ctx, hotmart.SwitchPlanRequest{
	SubscriberCode: "SUB123456",
	OfferKey:       "offer_anual_2027",
})
if err != nil {
	return err
}
_ = res
```

### Subscriptions.Transactions

Lista as transações de cobrança recorrente das assinaturas, com filtros por data, status da recorrência e meio de pagamento.

**Quando usar:** Use para auditar cobranças aprovadas, recusadas ou atrasadas de ciclos recorrentes.

**Rota da API:** `GET /payments/api/v1/subscriptions/transactions`

```go
func (s *SubscriptionsService) Transactions(ctx context.Context, opts SubscriptionTransactionsOptions) (Page[SubscriptionTransactionItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.MaxResults` | `int` | Não | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.ProductID` | `int64` | Não | Filtra por identificador numérico do produto. |
| `opts.SubscriberCode` | `string` | Não | Filtra pelo código do assinante. |
| `opts.TransactionDate` | `EpochMillis` | Não | Início do período da transação em milissegundos UTC. |
| `opts.EndTransactionDate` | `EpochMillis` | Não | Fim do período da transação em milissegundos UTC. |
| `opts.TransactionStatus` | `TransactionStatus` | Não | Filtra pelo status da transação. |
| `opts.BillingType` | `string` | Não | Tipo de cobrança da recorrência usado como filtro. |
| `opts.RecurrencyStatus` | `string` | Não | Status da recorrência usado como filtro. |
| `opts.PurchasePaymentType` | `PaymentType` | Não | Meio de pagamento da cobrança recorrente usado como filtro. |
| `opts.OfferCode` | `string` | Não | Filtra pelo código da oferta. |

**Retorno:** `(Page[SubscriptionTransactionItem], *Response, error)`. Página de transações de assinatura (Page[SubscriptionTransactionItem]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Subscriptions.Transactions(ctx, hotmart.SubscriptionTransactionsOptions{
	SubscriberCode: "SUB123456",
})
if err != nil {
	return err
}
_ = page
```

## Tickets

Consulta de informações de eventos presenciais ou online e listagem de participantes com ingresso.

### Tickets.AllParticipants

Percorre automaticamente todas as páginas de participantes de um evento.

**Quando usar:** Use para carregar toda a lista de inscritos de um evento sem gerenciar PageToken manualmente.

**Rota da API:** Iterador local que percorre todas as páginas chamando Tickets.Participants repetidamente.

```go
func (s *TicketsService) AllParticipants(ctx context.Context, eventID int64, opts EventParticipantsOptions) iter.Seq2[EventParticipant, error]
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `eventID` | `int64` | Sim | - | Identificador numérico do evento. |
| `opts.MaxResults` | `int` | Não | - | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | - | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | - | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.BuyerEmail` | `string` | Não | - | Filtra pelo e-mail de quem comprou o ingresso. |
| `opts.ParticipantEmail` | `string` | Não | formato: email | E-mail do participante usado como filtro. |
| `opts.TicketStatus` | `string` | Não | - | Status do ingresso usado como filtro. |
| `opts.TicketType` | `string` | Não | - | Tipo de ingresso usado como filtro. |
| `opts.LotID` | `string` | Não | - | Identificador do lote usado como filtro. |
| `opts.ETicket` | `string` | Não | - | Código do e-ticket usado como filtro. |

**Retorno:** `iter.Seq2[EventParticipant, error]`. Iterador Go (iter.Seq2) que entrega um participante por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
for p, err := range client.Tickets.AllParticipants(ctx, 456789, hotmart.EventParticipantsOptions{}) {
	if err != nil {
		return err
	}
	_ = p
}
```

### Tickets.EventInfo

Consulta os dados gerais de um evento na Hotmart, incluindo datas, local, lotes e tipos de ingresso.

**Quando usar:** Use para carregar a estrutura do evento antes de listar ou filtrar participantes.

**Rota da API:** `GET /events/api/v1/{event_id}/info`

```go
func (s *TicketsService) EventInfo(ctx context.Context, eventID int64) (EventInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `eventID` | `int64` | Sim | Identificador numérico do evento na Hotmart. |

**Retorno:** `(EventInfo, *Response, error)`. Metadados do evento (EventInfo) com lotes e tipos de ingresso, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do evento. |
| `Name` | `string` | Nome público do evento. |
| `StartDate` | `EpochMillis` | Data e hora de início do evento em milissegundos UTC. |
| `EndDate` | `EpochMillis` | Data e hora de encerramento do evento em milissegundos UTC. |
| `Location` | `string` | Local ou endereço de realização do evento. |
| `Lots` | `[]EventLot` | Lista de lotes de ingressos configurados. |
| `TicketTypes` | `[]EventTicketType` | Lista de categorias de ingressos disponíveis. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
info, _, err := client.Tickets.EventInfo(ctx, 456789)
if err != nil {
	return err
}
_ = info
```

### Tickets.Participants

Lista uma página de participantes com ingresso de um evento, com filtros por e-mail, status, tipo, lote ou e-ticket.

**Quando usar:** Use para credenciamento, conferência de check-in ou exportação paginada de inscritos.

**Rota da API:** `GET /events/api/v1/{event_id}/participants`

```go
func (s *TicketsService) Participants(ctx context.Context, eventID int64, opts EventParticipantsOptions) (Page[EventParticipant], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `eventID` | `int64` | Sim | - | Identificador numérico do evento. |
| `opts.MaxResults` | `int` | Não | - | Quantidade máxima de registros por página. |
| `opts.PageToken` | `string` | Não | - | Cursor opaco retornado pela página anterior para avançar na listagem. |
| `opts.Select` | `string` | Não | - | Lista separada por vírgulas dos campos desejados (Custom Response). |
| `opts.BuyerEmail` | `string` | Não | - | Filtra pelo e-mail de quem comprou o ingresso. |
| `opts.ParticipantEmail` | `string` | Não | formato: email | E-mail do participante (titular do ingresso) usado como filtro. |
| `opts.TicketStatus` | `string` | Não | - | Status do ingresso usado como filtro. |
| `opts.TicketType` | `string` | Não | - | Tipo ou categoria de ingresso usado como filtro. |
| `opts.LotID` | `string` | Não | - | Identificador do lote de ingressos usado como filtro. |
| `opts.ETicket` | `string` | Não | - | Código exato do e-ticket para localizar um participante. |

**Retorno:** `(Page[EventParticipant], *Response, error)`. Página de participantes (Page[EventParticipant]) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `PageInfo` | `PageInfo` | Metadados de paginação, incluindo o cursor da próxima página. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
page, _, err := client.Tickets.Participants(ctx, 456789, hotmart.EventParticipantsOptions{})
if err != nil {
	return err
}
_ = page
```

## User

Consulta ao perfil básico do usuário autenticado na Hotmart.

### User.Me

Retorna o perfil básico do usuário autenticado na Hotmart.

**Quando usar:** Use para validar que o token está ativo e identificar a conta conectada.

**Rota da API:** `GET /user/api/v1/me`

```go
func (s *UserService) Me(ctx context.Context) (UserProfile, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `(UserProfile, *Response, error)`. Perfil do usuário autenticado (UserProfile) e metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico do usuário. |
| `UCode` | `string` | Código único (UCode) do usuário na Hotmart. |
| `Name` | `string` | Nome completo do usuário. |
| `Email` | `string` | Endereço de e-mail principal do usuário. |
| `Locale` | `string` | Idioma e região configurados na conta. |
| `Timezone` | `string` | Fuso horário configurado na conta. |
| `PictureURL` | `string` | Endereço da foto de perfil, quando disponível. |

**Erros para tratar:**

- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
me, _, err := client.User.Me(ctx)
if err != nil {
	return err
}
_ = me
```

## Opções de configuração

### WithAuth

Define o autenticador usado em todas as requisições enviadas pelo cliente.

**Quando usar:** Use ao criar o cliente com NewClient para informar TokenAuth, BearerAuth ou outro autenticador.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator (não pode ser nil). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithAuth(hotmart.BearerAuth(hotmart.NewSecret("token-ficticio")))
_ = opt
```

### WithBaseURL

Sobrescreve a URL base da API Hotmart. Aceita apenas HTTPS, exceto em endereços locais de loopback para testes.

**Quando usar:** Use em testes com servidor local falso ou ao rotear chamadas por um proxy HTTPS próprio.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base sem credenciais, query string ou fragmento. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithBaseURL("https://sandbox.hotmart.com")
_ = opt
```

### WithEnvironment

Escolhe o ambiente de destino da API Hotmart (Production ou Sandbox). Produção é o padrão.

**Quando usar:** Use para apontar o cliente para o ambiente Sandbox da Hotmart com credenciais de Sandbox.

```go
func WithEnvironment(env Environment) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `env` | `Environment` | Sim | Ambiente desejado (Production ou Sandbox). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithEnvironment(hotmart.Sandbox)
_ = opt
```

### WithHTTPClient

Define um *http.Client base para o SDK clonar, preservando Transport e Jar sem alterar o cliente original.

**Quando usar:** Use quando precisar configurar proxy, transporte TLS customizado ou pool de conexões.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP base do Go (não pode ser nil). O timeout e o bloqueio de redirects continuam controlados pelo SDK. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithHTTPClient(&http.Client{})
_ = opt
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente.

**Quando usar:** Use para enviar cabeçalhos extras de rastreamento ou integração. Não aceita Authorization, Host nem Content-Length.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome válido de cabeçalho HTTP. |
| `value` | `string` | Sim | Valor do cabeçalho sem caracteres de controle. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithHeader("X-Correlation-ID", "req-001")
_ = opt
```

### WithLogger

Configura um *slog.Logger para registrar resumos em nível Debug das requisições, sem vazar cabeçalhos, corpos ou query strings.

**Quando usar:** Use para diagnosticar latência, status HTTP e novas tentativas sem expor segredos.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger (não pode ser nil). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithLogger(slog.Default())
_ = opt
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos de qualquer resposta HTTP da API antes de falhar com ErrResponseTooLarge.

**Quando usar:** Use para ajustar o limite padrão de 10 MiB em ambientes com memória restrita ou respostas muito grandes.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `n` | `int64` | Sim | padrão: 10485760 | Limite máximo em bytes (deve ser maior que zero). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithMaxResponseBytes(5 << 20)
_ = opt
```

### WithRetry

Configura a política de novas tentativas automáticas para falhas temporárias em chamadas somente leitura (GET, HEAD e OPTIONS).

**Quando usar:** Use para ajustar quantidade de tentativas ou intervalos de espera. Operações de escrita nunca se repetem sozinhas.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | padrão: 3; mín.: 1 | Número total de tentativas, incluindo a primeira. Valor 1 desliga novas tentativas. |
| `policy.MinDelay` | `time.Duration` | Não | padrão: 200ms | Tempo base de espera usado no backoff exponencial entre tentativas. |
| `policy.MaxDelay` | `time.Duration` | Não | padrão: 5s | Tempo máximo de espera por tentativa, inclusive ao respeitar Retry-After. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithRetry(hotmart.DefaultRetryPolicy())
_ = opt
```

### WithSandbox

Atalho que configura o cliente para o ambiente Sandbox da Hotmart (equivalente a WithEnvironment(Sandbox)).

**Quando usar:** Use durante desenvolvimento e testes com credenciais criadas especificamente para Sandbox.

```go
func WithSandbox() Option
```

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithSandbox()
_ = opt
```

### WithSelect

Define uma lista padrão de campos para o parâmetro select (Custom Response) aplicada às requisições que não informarem select próprio.

**Quando usar:** Use para reduzir o volume de dados trafegados quando sua aplicação sempre usa o mesmo subconjunto de campos.

```go
func WithSelect(fields ...string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `fields` | `...string` | Não | Um ou mais nomes de campos aceitos pelo recurso consultado. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithSelect("product", "buyer")
_ = opt
```

### WithTimeout

Define o tempo limite por tentativa HTTP, cobrindo envio da requisição e leitura completa da resposta.

**Quando usar:** Use para aumentar ou reduzir o limite padrão de 30 segundos conforme a necessidade da operação.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | padrão: 30s | Duração positiva do limite de tempo por tentativa. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithTimeout(20 * time.Second)
_ = opt
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão enviado pelo SDK ('hotmart-go/<versão>').

**Quando usar:** Use para identificar sua aplicação nos registros de acesso.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto válido para o cabeçalho User-Agent. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := hotmart.WithUserAgent("minha-app/1.0")
_ = opt
```

## Webhooks

### ParseWebhook

Valida o cabeçalho X-HOTMART-HOTTOK em tempo constante, verifica o limite de tamanho e decodifica o JSON do webhook v2.0.0.

**Quando usar:** Use quando você já leu os bytes do corpo da requisição HTTP e quer validar e decodificar o evento recebido.

```go
func ParseWebhook(payload []byte, header http.Header, hottok Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes da requisição enviada pela Hotmart. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida (precisa conter X-HOTMART-HOTTOK). |
| `hottok` | `Secret` | Sim | Token Hottok configurado na sua conta Hotmart, encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções para alterar o nome do cabeçalho esperado ou o limite máximo do corpo. |

**Retorno:** `(WebhookEvent, error)`. Envelope WebhookEvent com metadados e Data bruto pronto para decodificação tipada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único UUID v4 da entrega do evento, usado para deduplicação. |
| `CreationDate` | `EpochMillis` | Data e hora de criação do evento pela Hotmart em milissegundos UTC. |
| `Event` | `WebhookEventType` | Tipo do evento notificado pela Hotmart. |
| `Version` | `string` | Versão do esquema do webhook (por exemplo, 2.0.0). |
| `Data` | `json.RawMessage` | Payload JSON bruto específico do evento, decodificável pelos métodos auxiliares do WebhookEvent. |

**Erros para tratar:**

- `ErrInvalidWebhookToken`: O cabeçalho X-HOTMART-HOTTOK está ausente ou não confere com o Hottok configurado. Rejeite a requisição com HTTP 401.
- `ErrWebhookPayloadTooLarge`: O corpo excedeu o limite configurado (padrão 1 MiB). Rejeite a requisição com HTTP 413 ou ajuste WithWebhookMaxBytes se necessário.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
ev, err := hotmart.ParseWebhook([]byte("{}"), r.Header, hotmart.NewSecret("hottok-ficticio"))
if err != nil {
	return err
}
_ = ev
```

### ParseWebhookRequest

Lê uma *http.Request recebida da Hotmart, valida o cabeçalho X-HOTMART-HOTTOK com limite de bytes e decodifica o evento de webhook v2.0.0.

**Quando usar:** Use diretamente dentro do seu handler HTTP que recebe notificações da Hotmart. Atenção: a Hotmart não assina o corpo com HMAC; valide sempre o Hottok e deduplicar por ev.ID.

```go
func ParseWebhookRequest(r *http.Request, hottok Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `r` | `*http.Request` | Não | Requisição HTTP recebida pelo seu servidor. |
| `hottok` | `Secret` | Sim | Token Hottok da conta Hotmart encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções para alterar o nome do cabeçalho esperado ou o limite máximo do corpo. |

**Retorno:** `(WebhookEvent, error)`. Envelope WebhookEvent decodificado e validado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único UUID v4 da entrega do evento, usado para deduplicação. |
| `CreationDate` | `EpochMillis` | Data e hora de criação do evento pela Hotmart em milissegundos UTC. |
| `Event` | `WebhookEventType` | Tipo do evento notificado pela Hotmart. |
| `Version` | `string` | Versão do esquema do webhook (por exemplo, 2.0.0). |
| `Data` | `json.RawMessage` | Payload JSON bruto específico do evento, decodificável pelos métodos auxiliares do WebhookEvent. |

**Erros para tratar:**

- `ErrInvalidWebhookToken`: O cabeçalho X-HOTMART-HOTTOK está ausente ou inválido. Responda HTTP 401 e não processe o evento.
- `ErrWebhookPayloadTooLarge`: O corpo da requisição ultrapassou o limite de tamanho. Responda HTTP 413.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
ev, err := hotmart.ParseWebhookRequest(r, hotmart.NewSecret("hottok-ficticio"))
if err != nil {
	return err
}
_ = ev
```

### VerifyWebhook

Verifica apenas se o cabeçalho X-HOTMART-HOTTOK confere com o Hottok esperado em tempo constante, sem decodificar o corpo.

**Quando usar:** Use em middlewares ou antes de encaminhar o corpo bruto do webhook para uma fila.

```go
func VerifyWebhook(header http.Header, hottok Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos na requisição do webhook. |
| `hottok` | `Secret` | Sim | Token Hottok da conta Hotmart encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções para customizar o nome do cabeçalho verificado. |

**Retorno:** `error`. Nil quando o token é válido, ou ErrInvalidWebhookToken quando ausente ou divergente.

**Erros para tratar:**

- `ErrInvalidWebhookToken`: O token enviado pela requisição não corresponde ao Hottok da conta. Rejeite a chamada.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
if err := hotmart.VerifyWebhook(r.Header, hotmart.NewSecret("hottok-ficticio")); err != nil {
	return err
}
```

### WithWebhookHeader

Altera o nome do cabeçalho HTTP lido para validar o token Hottok em VerifyWebhook, ParseWebhook e ParseWebhookRequest.

**Quando usar:** Use apenas se um proxy interno encaminhar o Hottok em um cabeçalho diferente de X-HOTMART-HOTTOK.

```go
func WithWebhookHeader(name string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `name` | `string` | Sim | padrão: X-HOTMART-HOTTOK | Nome do cabeçalho HTTP que contém o Hottok. |

**Retorno:** `WebhookOption`. WebhookOption para passar às funções de validação de webhook.

**Exemplo:**

```go
opt := hotmart.WithWebhookHeader("X-HOTMART-HOTTOK")
_ = opt
```

### WithWebhookMaxBytes

Altera o tamanho máximo permitido para o corpo do webhook em ParseWebhook e ParseWebhookRequest.

**Quando usar:** Use quando precisar aceitar corpos maiores ou restringir ainda mais o padrão de 1 MiB.

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `n` | `int64` | Sim | padrão: 1048576 | Tamanho máximo em bytes (valores menores ou iguais a zero são ignorados). |

**Retorno:** `WebhookOption`. WebhookOption para passar às funções de leitura de webhook.

**Exemplo:**

```go
opt := hotmart.WithWebhookMaxBytes(2 << 20)
_ = opt
```

## Funções auxiliares

### APIKeyHeader

Cria um autenticador que envia uma chave de API em um cabeçalho HTTP específico.

**Quando usar:** Use ao integrar com endpoints ou proxies que exigem autenticação por cabeçalho de API key.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP onde a chave será enviada. |
| `key` | `Secret` | Sim | Chave secreta encapsulada em Secret para evitar exposição em logs. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := hotmart.APIKeyHeader("X-API-Key", hotmart.NewSecret("chave-ficticia"))
_ = auth
```

### APIKeyQuery

Cria um autenticador que envia uma chave de API como parâmetro na query string da URL.

**Quando usar:** Use apenas quando um endpoint exigir a chave diretamente na URL.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do parâmetro de query que receberá a chave. |
| `key` | `Secret` | Sim | Chave secreta encapsulada em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := hotmart.APIKeyQuery("api_key", hotmart.NewSecret("chave-ficticia"))
_ = auth
```

### BasicAuth

Cria um autenticador HTTP Basic usando usuário e senha.

**Quando usar:** Use quando precisar enviar cabeçalho Authorization no formato Basic.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário ou identificador enviado no cabeçalho Basic. |
| `pass` | `Secret` | Sim | Senha ou segredo encapsulado em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := hotmart.BasicAuth("usuario-teste", hotmart.NewSecret("senha-ficticia"))
_ = auth
```

### BearerAuth

Cria um autenticador que envia um token Bearer fixo no cabeçalho Authorization.

**Quando usar:** Use quando você já obteve o access_token da Hotmart por conta própria e quer reutilizá-lo no cliente.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso OAuth 2.0 encapsulado em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := hotmart.BearerAuth(hotmart.NewSecret("token-ficticio"))
_ = auth
```

### ClientCredentials

Cria uma fonte de tokens OAuth 2.0 no formato client_credentials da Hotmart, com cache em memória e renovação única para chamadas simultâneas.

**Quando usar:** Use na configuração padrão de autenticação servidor para servidor com Client ID e Client Secret da Hotmart.

```go
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | padrão: https://api-sec-vlc.hotmart.com/security/oauth/token | URL do endpoint OAuth de token. Quando vazia, usa DefaultTokenURL. |
| `cfg.ClientID` | `string` | Não | - | Identificador do aplicativo OAuth criado no painel Hotmart Developers (obrigatório). |
| `cfg.ClientSecret` | `Secret` | Não | - | Segredo do aplicativo OAuth encapsulado em Secret (obrigatório). |
| `cfg.Basic` | `Secret` | Não | - | Credencial Basic em Base64 gerada no painel Hotmart. Se omitida, o SDK calcula automaticamente a partir de ClientID e ClientSecret. |
| `cfg.HTTPClient` | `*http.Client` | Não | - | Cliente HTTP opcional usado para chamar o endpoint de token. O SDK clona o cliente e bloqueia redirecionamentos para não vazar credenciais. |
| `cfg.Timeout` | `time.Duration` | Não | padrão: 30s | Tempo máximo de espera pela resposta do endpoint de token. Padrão de 30 segundos. |
| `cfg.ExpirySkew` | `time.Duration` | Não | padrão: 30s | Antecedência com que o token em cache é renovado antes de vencer. Padrão de 30 segundos. |
| `cfg.MaxResponseBytes` | `int64` | Não | padrão: 1048576 | Tamanho máximo em bytes aceito na resposta do endpoint de token. Padrão de 1 MiB. |
| `cfg.Now` | `func() time.Time` | Não | - | Função opcional para fornecer o relógio atual, útil em testes automatizados. |

**Retorno:** `(TokenSource, error)`. Fonte de tokens segura para uso concorrente, pronta para passar em TokenAuth.

**Erros para tratar:**

- `Erro de configuração`: Retornado quando ClientID ou ClientSecret está vazio, TokenURL é inválida ou valores de tempo e tamanho são negativos. Corrija os campos de ClientCredentialsConfig.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
	ClientID:     "client-id-ficticio",
	ClientSecret: hotmart.NewSecret("client-secret-ficticio"),
})
if err != nil {
	return err
}
_ = src
```

### DecimalFromCents

Converte um valor inteiro em centavos para Decimal com duas casas decimais sem erro de ponto flutuante.

**Quando usar:** Use quando seu sistema armazena valores monetários em centavos e precisa enviá-los à Hotmart.

```go
func DecimalFromCents(cents int64) Decimal
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cents` | `int64` | Sim | Valor inteiro em centavos (pode ser negativo). |

**Retorno:** `Decimal`. Valor Decimal formatado com duas casas decimais (por exemplo, 199.90).

**Exemplo:**

```go
valor := hotmart.DecimalFromCents(19990)
_ = valor
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas para requisições somente leitura: até 3 tentativas com espera exponencial entre 200ms e 5s.

**Quando usar:** Use como base para ajustar a política de retry ou restaurar o comportamento padrão em WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. RetryPolicy configurada com 3 tentativas máximas, espera inicial de 200ms e espera máxima de 5s.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Quantidade total de tentativas, contando a chamada inicial. Valor 1 desativa retries. |
| `MinDelay` | `time.Duration` | Intervalo base usado para o cálculo de espera exponencial. |
| `MaxDelay` | `time.Duration` | Intervalo máximo de espera por tentativa, inclusive para Retry-After. |

**Exemplo:**

```go
policy := hotmart.DefaultRetryPolicy()
_ = policy
```

### EpochMillisFromUnixMilli

Cria um EpochMillis a partir de um número inteiro em milissegundos desde o Unix Epoch em UTC.

**Quando usar:** Use quando você já possui um timestamp em milissegundos e precisa preenchê-lo em filtros ou requisições.

```go
func EpochMillisFromUnixMilli(ms int64) EpochMillis
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ms` | `int64` | Sim | Timestamp Unix em milissegundos. |

**Retorno:** `EpochMillis`. Valor EpochMillis normalizado em UTC.

**Exemplo:**

```go
ts := hotmart.EpochMillisFromUnixMilli(1735689600000)
_ = ts
```

### NewClient

Cria um cliente da API Hotmart pronto para uso concorrente, configurado com as opções informadas.

**Quando usar:** Use para instanciar o cliente no início da aplicação com autenticação e opções explícitas.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista opcional de funções Option para configurar ambiente, autenticação, timeout, retry, cabeçalhos e logger. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para uso em goroutines simultâneas, ou erro se alguma opção for inválida.

**Erros para tratar:**

- `Erro de configuração`: Retornado quando alguma Option é nil ou recebe valor inválido (como URL sem HTTPS fora de localhost). Revise as opções passadas a NewClient.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
c, err := hotmart.NewClient(
	hotmart.WithSandbox(),
	hotmart.WithAuth(hotmart.BearerAuth(hotmart.NewSecret("token-ficticio"))),
)
if err != nil {
	return err
}
_ = c
```

### NewClientFromEnv

Cria um cliente da API Hotmart lendo credenciais e ajustes das variáveis de ambiente HOTMART_*.

**Quando usar:** Use em servidores, workers ou CLIs que recebem HOTMART_CLIENT_ID e HOTMART_CLIENT_SECRET (ou HOTMART_ACCESS_TOKEN) pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções extras que sobrescrevem os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client autenticado, ou erro se faltar credencial ou houver variável malformada.

**Erros para tratar:**

- `ErrMissingCredentials`: Nenhuma credencial foi encontrada nas variáveis de ambiente nem via WithAuth. Defina HOTMART_CLIENT_ID e HOTMART_CLIENT_SECRET, ou HOTMART_ACCESS_TOKEN.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
c, err := hotmart.NewClientFromEnv(hotmart.WithTimeout(15 * time.Second))
if err != nil {
	return err
}
_ = c
```

### NewDecimal

Valida um texto numérico e o converte em Decimal exato.

**Quando usar:** Use ao receber valores monetários ou percentuais em texto de formulários ou bancos de dados.

```go
func NewDecimal(s string) (Decimal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `s` | `string` | Sim | Número em formato texto usando ponto como separador decimal. |

**Retorno:** `(Decimal, error)`. Valor Decimal validado, ou erro se o texto não for um número JSON válido.

**Erros para tratar:**

- `Erro de formato`: Retornado quando o texto está vazio ou contém caracteres inválidos. Envie apenas dígitos, sinal opcional e ponto decimal.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
d, err := hotmart.NewDecimal("149.90")
if err != nil {
	return err
}
_ = d
```

### NewEpochMillis

Converte um time.Time do Go em EpochMillis normalizado para UTC com precisão de milissegundos.

**Quando usar:** Use ao preencher filtros de data ou campos de requisição a partir de datas Go.

```go
func NewEpochMillis(t time.Time) EpochMillis
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `t` | `time.Time` | Sim | Instante de data e hora em Go. Um valor zero produz um EpochMillis vazio. |

**Retorno:** `EpochMillis`. Valor EpochMillis em UTC.

**Exemplo:**

```go
ts := hotmart.NewEpochMillis(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
_ = ts
```

### NewSecret

Protege uma string sensível dentro do tipo Secret, ocultando seu valor em logs, fmt e JSON.

**Quando usar:** Use sempre que for passar ClientSecret, Basic, access_token, Hottok ou payment_token ao SDK.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível a proteger contra vazamento acidental. |

**Retorno:** `Secret`. Valor Secret pronto para passar às funções de autenticação e webhooks.

**Exemplo:**

```go
sec := hotmart.NewSecret("segredo-ficticio")
_ = sec
```

### NoRetry

Devolve uma política de retry que executa apenas uma tentativa, sem repetir em caso de falha.

**Quando usar:** Use em WithRetry quando quiser controlar novas tentativas fora do SDK ou falhar imediatamente.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Quantidade total de tentativas, contando a chamada inicial. Valor 1 desativa retries. |
| `MinDelay` | `time.Duration` | Intervalo base usado para o cálculo de espera exponencial. |
| `MaxDelay` | `time.Duration` | Intervalo máximo de espera por tentativa, inclusive para Retry-After. |

**Exemplo:**

```go
policy := hotmart.NoRetry()
_ = policy
```

### ParseEnvironment

Converte uma string (como 'production' ou 'sandbox') em um valor Environment válido.

**Quando usar:** Use ao ler o ambiente desejado de arquivos de configuração ou flags de linha de comando.

```go
func ParseEnvironment(raw string) (Environment, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `raw` | `string` | Sim | Nome do ambiente (maiúsculas, minúsculas e espaços nas pontas são ignorados). |

**Retorno:** `(Environment, error)`. Valor Environment validado, ou erro se o texto não for 'production' nem 'sandbox'.

**Erros para tratar:**

- `Erro de ambiente`: Retornado quando o valor não corresponde a production nem sandbox. Ajuste a configuração para um dos dois valores aceitos.
- `ErrBadRequest`: A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, formatos de data em milissegundos e códigos de produto ou oferta antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente, expirado ou de ambiente incorreto (HTTP 401). Verifique se as credenciais correspondem ao ambiente escolhido (produção ou sandbox) e renove o token.
- `ErrForbidden`: A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers ou confirme se a conta é parceira autorizada.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme se o código de transação, assinante, produto, cupom ou evento existe no ambiente atual.
- `ErrRateLimited`: Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter antes de fazer novas chamadas.
- `ErrServer`: Falha interna ou indisponibilidade temporária da Hotmart (HTTP 5xx). Em leituras, o SDK repete conforme a política de retry; em consultas pesadas com 502, reduza a janela de datas.
- `ErrWriteResponseUnreadable`: A Hotmart aceitou a operação de escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a chamada automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
env, err := hotmart.ParseEnvironment("sandbox")
if err != nil {
	return err
}
_ = env
```

### TokenAuth

Cria um autenticador que pede o token Bearer a uma TokenSource a cada chamada e invalida o cache se receber HTTP 401.

**Quando usar:** Use junto com ClientCredentials para autenticação OAuth 2.0 automática com renovação transparente.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens que implementa TokenSource (normalmente criada com ClientCredentials). |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
src, err := hotmart.ClientCredentials(hotmart.ClientCredentialsConfig{
	ClientID:     "client-id-ficticio",
	ClientSecret: hotmart.NewSecret("client-secret-ficticio"),
})
if err != nil {
	return err
}
auth := hotmart.TokenAuth(src)
_ = auth
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultMaxWebhookBytes` | `-` | Tamanho máximo padrão aceito no corpo de um webhook da Hotmart (1 MiB). |
| `DefaultTokenURL` | `"https://api-sec-vlc.hotmart.com/security/oauth/token"` | Endereço oficial do endpoint OAuth 2.0 da Hotmart para emitir access_token (usado em produção e sandbox). |
| `DefaultWebhookHeader` | `"X-HOTMART-HOTTOK"` | Nome padrão do cabeçalho HTTP onde a Hotmart envia o token compartilhado Hottok (X-HOTMART-HOTTOK). |

### CommissionRole

Papel exercido por um participante na divisão de comissões de uma venda.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `CommissionRoleAffiliate` | `AFFILIATE` | Afiliado que indicou a venda. |
| `CommissionRoleCoproducer` | `COPRODUCER` | Coprodutor com participação configurada no produto. |
| `CommissionRoleProducer` | `PRODUCER` | Produtor principal dono do produto. |

### Environment

Ambiente de execução da API Hotmart. Produção e Sandbox exigem credenciais separadas.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `Production` | `production` | Ambiente oficial de produção (https://developers.hotmart.com). |
| `Sandbox` | `sandbox` | Ambiente de testes Sandbox (https://sandbox.hotmart.com). |

### PaymentType

Meio de pagamento utilizado em vendas, assinaturas ou links de pagamento da Hotmart.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PaymentTypeApplePay` | `APPLE_PAY` | Pagamento via Apple Pay. |
| `PaymentTypeBillet` | `BILLET` | Pagamento por boleto bancário. |
| `PaymentTypeCreditCard` | `CREDIT_CARD` | Pagamento com cartão de crédito. |
| `PaymentTypeGooglePay` | `GOOGLE_PAY` | Pagamento via Google Pay. |
| `PaymentTypePayPal` | `PAYPAL` | Pagamento via conta PayPal. |
| `PaymentTypePix` | `PIX` | Pagamento instantâneo via Pix. |

### ProductStatus

Situação cadastral de um produto na Hotmart.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ProductStatusActive` | `ACTIVE` | Produto ativo e disponível conforme configuração. |
| `ProductStatusChangesPendingOnProduct` | `CHANGES_PENDING_ON_PRODUCT` | Produto com alterações pendentes de aprovação. |
| `ProductStatusDeleted` | `DELETED` | Produto excluído. |
| `ProductStatusDraft` | `DRAFT` | Produto em rascunho, ainda não publicado. |
| `ProductStatusInReview` | `IN_REVIEW` | Produto em análise pela Hotmart. |
| `ProductStatusNotApproved` | `NOT_APPROVED` | Produto reprovado na revisão. |
| `ProductStatusPaused` | `PAUSED` | Produto pausado temporariamente. |

### SubscriptionStatus

Status de uma assinatura na Hotmart. Mantém tanto as grafias da API REST (com dois L e SELLER) quanto as dos Webhooks v2 (com um L e VENDOR).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `SubscriptionStatusActive` | `ACTIVE` | Assinatura ativa com cobranças em dia. |
| `SubscriptionStatusCanceledByAdmin` | `CANCELED_BY_ADMIN` | Assinatura cancelada por administrador (grafia de Webhook v2). |
| `SubscriptionStatusCanceledByCustomer` | `CANCELED_BY_CUSTOMER` | Assinatura cancelada pelo cliente (grafia de Webhook v2). |
| `SubscriptionStatusCanceledByVendor` | `CANCELED_BY_VENDOR` | Assinatura cancelada pelo vendedor (grafia de Webhook v2). |
| `SubscriptionStatusCancelledByAdmin` | `CANCELLED_BY_ADMIN` | Assinatura cancelada por administrador (grafia da API REST). |
| `SubscriptionStatusCancelledByCustomer` | `CANCELLED_BY_CUSTOMER` | Assinatura cancelada pelo cliente (grafia da API REST). |
| `SubscriptionStatusCancelledBySeller` | `CANCELLED_BY_SELLER` | Assinatura cancelada pelo vendedor (grafia da API REST). |
| `SubscriptionStatusDelayed` | `DELAYED` | Assinatura com pagamento em atraso. |
| `SubscriptionStatusInactive` | `INACTIVE` | Assinatura inativa. |
| `SubscriptionStatusOverdue` | `OVERDUE` | Assinatura vencida por falta de pagamento. |
| `SubscriptionStatusStarted` | `STARTED` | Assinatura iniciada, aguardando confirmação do primeiro pagamento. |

### TransactionStatus

Status de uma venda ou transação na Hotmart, preservando inclusive grafias específicas da API REST e dos Webhooks.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `TransactionStatusApproved` | `APPROVED` | Pagamento aprovado. |
| `TransactionStatusBlocked` | `BLOCKED` | Transação bloqueada por segurança ou regra da plataforma. |
| `TransactionStatusCanceled` | `CANCELED` | Transação cancelada (grafia de Webhook v2). |
| `TransactionStatusCancelled` | `CANCELLED` | Transação cancelada (grafia da API REST). |
| `TransactionStatusChargeback` | `CHARGEBACK` | Comprador contestou a cobrança junto à operadora do cartão. |
| `TransactionStatusComplete` | `COMPLETE` | Venda concluída após o prazo de garantia. |
| `TransactionStatusExpired` | `EXPIRED` | Prazo de pagamento expirado sem quitação. |
| `TransactionStatusNoFunds` | `NO_FUNDS` | Transação recusada por saldo ou limite insuficiente. |
| `TransactionStatusOverdue` | `OVERDUE` | Pagamento vencido e ainda não quitado. |
| `TransactionStatusPartiallyRefunded` | `PARTIALLY_REFUNDED` | Venda reembolsada parcialmente. |
| `TransactionStatusPreOrder` | `PRE_ORDER` | Pedido em pré-venda. |
| `TransactionStatusPrintedBillet` | `PRINTED_BILLET` | Boleto emitido e impresso pelo comprador. |
| `TransactionStatusProcessingTransaction` | `PROCESSING_TRANSACTION` | Transação ainda em processamento pela operadora. |
| `TransactionStatusProtest` | `PROTEST` | Pagamento em disputa ou protesto. |
| `TransactionStatusRefunded` | `REFUNDED` | Valor devolvido integralmente ao comprador. |
| `TransactionStatusStarted` | `STARTED` | Checkout iniciado pelo comprador. |
| `TransactionStatusUnderAnalysis` | `UNDER_ANALISYS` | Transação em análise de segurança (grafia oficial retornada pela API REST da Hotmart). |
| `TransactionStatusWaitingPayment` | `WAITING_PAYMENT` | Aguardando confirmação do pagamento. |

### WebhookEventType

Tipos de eventos documentados do Hotmart Webhook v2.0.0.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `EventCartAbandonment` | `PURCHASE_OUT_OF_SHOPPING_CART` | Comprador abandonou o checkout antes de concluir a compra. |
| `EventClubFirstAccess` | `CLUB_FIRST_ACCESS` | Primeiro acesso de um aluno à área de membros Hotmart Club. |
| `EventClubModuleCompleted` | `CLUB_MODULE_COMPLETED` | Conclusão de um módulo por um aluno no Hotmart Club. |
| `EventOrderFulfillment` | `ORDER_FULFILLMENT` | Evento de expedição e logística de pedido de produto físico. |
| `EventPurchaseApproved` | `PURCHASE_APPROVED` | Compra aprovada. |
| `EventPurchaseBilletPrinted` | `PURCHASE_BILLET_PRINTED` | Boleto gerado ou impresso pelo comprador. |
| `EventPurchaseCanceled` | `PURCHASE_CANCELED` | Compra cancelada. |
| `EventPurchaseChargeback` | `PURCHASE_CHARGEBACK` | Contestação de pagamento (chargeback) registrada. |
| `EventPurchaseComplete` | `PURCHASE_COMPLETE` | Compra concluída após o período de garantia. |
| `EventPurchaseDelayed` | `PURCHASE_DELAYED` | Pagamento em atraso. |
| `EventPurchaseExpired` | `PURCHASE_EXPIRED` | Pagamento expirado sem confirmação. |
| `EventPurchaseProtest` | `PURCHASE_PROTEST` | Pagamento entrou em disputa ou protesto. |
| `EventPurchaseRefunded` | `PURCHASE_REFUNDED` | Compra reembolsada ao comprador. |
| `EventSubscriptionCancellation` | `SUBSCRIPTION_CANCELLATION` | Assinatura cancelada. |
| `EventSwitchPlan` | `SWITCH_PLAN` | Assinante concluiu troca de plano. |
| `EventUpdateSubscriptionChargeDate` | `UPDATE_SUBSCRIPTION_CHARGE_DATE` | Dia de cobrança da assinatura foi alterado. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A Hotmart recusou os dados enviados (HTTP 400). Confira campos obrigatórios, datas em milissegundos e códigos enviados. |
| `ErrConflict` | Conflito de estado na Hotmart (HTTP 409). Verifique se o recurso já existe ou mudou antes de tentar de novo. |
| `ErrForbidden` | A credencial autenticada não tem permissão para esta operação (HTTP 403). Revise os escopos no painel Hotmart Developers. |
| `ErrInvalidWebhookToken` | O cabeçalho X-HOTMART-HOTTOK está ausente ou não confere com o Hottok configurado. Rejeite a entrega com HTTP 401. |
| `ErrMissingCredentials` | Nenhuma credencial foi encontrada nas variáveis de ambiente nem em WithAuth. Configure HOTMART_CLIENT_ID e HOTMART_CLIENT_SECRET ou HOTMART_ACCESS_TOKEN. |
| `ErrNotFound` | O recurso informado não foi encontrado na conta (HTTP 404). Confirme os códigos no ambiente atual. |
| `ErrRateLimited` | Limite de requisições da Hotmart atingido (HTTP 429). Aguarde o intervalo indicado em APIError.RetryAfter. |
| `ErrResponseTooLarge` | A resposta HTTP ultrapassou o limite configurado em WithMaxResponseBytes. Reduza os filtros ou aumente o limite. |
| `ErrSecondsTimestamp` | Um filtro de data recebeu timestamp em Unix segundos em vez de milissegundos. Converta o valor para milissegundos UTC. |
| `ErrServer` | Falha temporária ou interna na API da Hotmart (HTTP 5xx). Em consultas pesadas com 502, reduza a janela de datas. |
| `ErrUnauthorized` | Token ausente, expirado ou de ambiente errado (HTTP 401). Confira se as credenciais pertencem ao ambiente selecionado. |
| `ErrWebhookPayloadTooLarge` | O corpo recebido no webhook excedeu o limite configurado em WithWebhookMaxBytes. Responda HTTP 413. |
| `ErrWriteResponseUnreadable` | A Hotmart aceitou a escrita com status 2xx, mas o corpo não pôde ser lido. Consulte o estado do recurso antes de repetir. |

