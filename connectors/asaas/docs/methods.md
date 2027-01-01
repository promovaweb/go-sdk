# Referência de métodos do Asaas SDK para Go

SDK da Promovaweb para você integrar o Asaas no seu sistema desenvolvido em Go.

## Sumário

- [Accounts](methods/accounts.md)
  - [`Accounts.All`](methods/accounts.md#accountsall): Percorre automaticamente todas as páginas de subcontas que atendem aos filtros.
  - [`Accounts.Create`](methods/accounts.md#accountscreate): Cria uma nova subconta no Asaas. A chave da API da subconta é devolvida uma única vez em account.AccessToken.APIKey (tipo Secret): salve com Reveal() imediatamente. Nunca é repetida automaticamente em erro de rede.
  - [`Accounts.CreateAccessToken`](methods/accounts.md#accountscreateaccesstoken): Gera uma nova chave de acesso de API para uma subconta. A chave bruta só é devolvida nesta resposta em token.APIKey (Secret): grave imediatamente. Nunca é repetida automaticamente.
  - [`Accounts.Delete`](methods/accounts.md#accountsdelete): Encerra uma subconta não-BaaS. Atenção: o encerramento da subconta não pode ser desfeito. Nunca é repetida automaticamente.
  - [`Accounts.DeleteAccessToken`](methods/accounts.md#accountsdeleteaccesstoken): Revoga definitivamente uma chave de acesso de subconta. Atenção: integrações que usam esta chave param de funcionar imediatamente e a revogação não pode ser desfeita. Nunca é repetida automaticamente.
  - [`Accounts.FinishEscrow`](methods/accounts.md#accountsfinishescrow): Libera antecipadamente um valor retido em conta garantia (escrow). Atenção: libera dinheiro retido para a conta destino e não pode ser desfeito. Nunca é repetida automaticamente.
  - [`Accounts.Get`](methods/accounts.md#accountsget): Consulta os dados de uma subconta pelo código dela no Asaas.
  - [`Accounts.GetDefaultEscrowConfig`](methods/accounts.md#accountsgetdefaultescrowconfig): Consulta a configuração padrão de conta garantia (escrow) aplicada às subcontas.
  - [`Accounts.GetEscrowConfig`](methods/accounts.md#accountsgetescrowconfig): Consulta a configuração de conta garantia (escrow) de uma subconta específica.
  - [`Accounts.GetPaymentEscrow`](methods/accounts.md#accountsgetpaymentescrow): Consulta o estado da retenção em conta garantia (escrow) de uma cobrança específica.
  - [`Accounts.List`](methods/accounts.md#accountslist): Lista em páginas as subcontas vinculadas à sua conta matriz.
  - [`Accounts.ListAccessTokens`](methods/accounts.md#accountslistaccesstokens): Lista as chaves de acesso (API keys) cadastradas em uma subconta.
  - [`Accounts.ResendActivationLink`](methods/accounts.md#accountsresendactivationlink): Reenvia o link de ativação por e-mail para o responsável de uma subconta não-BaaS. Atenção: envia e-mail ao titular da subconta. Nunca é repetida automaticamente.
  - [`Accounts.SaveDefaultEscrowConfig`](methods/accounts.md#accountssavedefaultescrowconfig): Salva a configuração padrão de conta garantia (escrow) para novas subcontas. Nunca é repetida automaticamente.
  - [`Accounts.SaveEscrowConfig`](methods/accounts.md#accountssaveescrowconfig): Cria ou atualiza a configuração de conta garantia (escrow) de uma subconta específica. Nunca é repetida automaticamente.
  - [`Accounts.UpdateAccessToken`](methods/accounts.md#accountsupdateaccesstoken): Altera nome, validade, status ou lista de IPs de um token de acesso de subconta. Nunca é repetida automaticamente.
- [Anticipations](methods/anticipations.md)
  - [`Anticipations.All`](methods/anticipations.md#anticipationsall): Percorre automaticamente todas as páginas de antecipações que atendem aos filtros.
  - [`Anticipations.Cancel`](methods/anticipations.md#anticipationscancel): Cancela uma solicitação de antecipação ainda pendente ou agendada. Nunca é repetida automaticamente.
  - [`Anticipations.Create`](methods/anticipations.md#anticipationscreate): Solicita a antecipação de uma cobrança ou parcelamento (envio multipart com documentos comprobatórios quando exigidos). Atenção: movimenta dinheiro e gera taxa de antecipação; nunca é repetida automaticamente em erro de rede.
  - [`Anticipations.Get`](methods/anticipations.md#anticipationsget): Consulta os detalhes de uma antecipação pelo código dela.
  - [`Anticipations.GetConfiguration`](methods/anticipations.md#anticipationsgetconfiguration): Consulta se a antecipação automática de cartão de crédito está ligada na conta.
  - [`Anticipations.Limits`](methods/anticipations.md#anticipationslimits): Consulta os limites de crédito disponíveis e utilizados na conta para antecipação de cartão e boleto.
  - [`Anticipations.List`](methods/anticipations.md#anticipationslist): Lista em páginas as antecipações de recebíveis da conta, com filtro por cobrança, parcelamento ou status.
  - [`Anticipations.Simulate`](methods/anticipations.md#anticipationssimulate): Simula quanto você recebe líquido e qual a taxa para antecipar uma cobrança ou parcelamento, sem efetivar a operação.
  - [`Anticipations.UpdateConfiguration`](methods/anticipations.md#anticipationsupdateconfiguration): Liga ou desliga a antecipação automática de cobranças no cartão de crédito. Atenção: quando ligada, futuras vendas no cartão passam a ser antecipadas automaticamente com cobrança de taxa. Nunca é repetida automaticamente.
- [Bills](methods/bills.md)
  - [`Bills.All`](methods/bills.md#billsall): Percorre automaticamente todas as páginas de pagamentos de contas.
  - [`Bills.Cancel`](methods/bills.md#billscancel): Cancela um pagamento de boleto que ainda esteja pendente ou agendado. Nunca é repetida automaticamente.
  - [`Bills.Create`](methods/bills.md#billscreate): Paga ou agenda o pagamento de um boleto ou conta de consumo com o saldo da conta Asaas. Atenção: movimenta dinheiro saindo da sua conta e, após liquidado, não pode ser desfeito. Nunca é repetida automaticamente em erro de rede.
  - [`Bills.Get`](methods/bills.md#billsget): Consulta os detalhes de um pagamento de conta/boleto pelo código dele.
  - [`Bills.List`](methods/bills.md#billslist): Lista em páginas os pagamentos de boletos e contas feitos ou agendados na conta.
  - [`Bills.Simulate`](methods/bills.md#billssimulate): Lê e valida a linha digitável ou código de barras de um boleto mostrando valor, vencimento, banco e tarifa antes de pagar.
- [Chargebacks](methods/chargebacks.md)
  - [`Chargebacks.All`](methods/chargebacks.md#chargebacksall): Percorre automaticamente todas as páginas de contestações que atendem aos filtros.
  - [`Chargebacks.CreateDispute`](methods/chargebacks.md#chargebackscreatedispute): Envia os arquivos comprobatórios (multipart) para abrir defesa de uma contestação de cartão. Nunca é repetida automaticamente.
  - [`Chargebacks.GetByPayment`](methods/chargebacks.md#chargebacksgetbypayment): Consulta a contestação (chargeback) vinculada a uma cobrança específica.
  - [`Chargebacks.List`](methods/chargebacks.md#chargebackslist): Lista em páginas as contestações de cartão recebidas na conta.
- [Checkouts](methods/checkouts.md)
  - [`Checkouts.Cancel`](methods/checkouts.md#checkoutscancel): Cancela uma sessão de checkout ainda ativa para impedir novos pagamentos nela. Nunca é repetida automaticamente.
  - [`Checkouts.Create`](methods/checkouts.md#checkoutscreate): Cria uma nova sessão de checkout hospedado com itens, formas de pagamento aceitas e URLs de retorno. Nunca é repetida automaticamente.
- [CreditBureau](methods/creditbureau.md)
  - [`CreditBureau.All`](methods/creditbureau.md#creditbureauall): Percorre automaticamente todos os relatórios de crédito que atendem aos filtros.
  - [`CreditBureau.Create`](methods/creditbureau.md#creditbureaucreate): Solicita uma nova consulta de crédito no Serasa para um cliente ou CPF/CNPJ. Atenção: esta consulta gera cobrança de tarifa no saldo da conta e não pode ser desfeita. Nunca é repetida automaticamente em erro de rede.
  - [`CreditBureau.Get`](methods/creditbureau.md#creditbureauget): Consulta um relatório de crédito já emitido pelo código dele.
  - [`CreditBureau.List`](methods/creditbureau.md#creditbureaulist): Lista em páginas os relatórios de crédito já consultados na conta.
- [CreditCards](methods/creditcards.md)
  - [`CreditCards.GetPreAuthorizationConfig`](methods/creditcards.md#creditcardsgetpreauthorizationconfig): Consulta o prazo atual em dias até a expiração das pré-autorizações de cartão de crédito na conta.
  - [`CreditCards.Tokenize`](methods/creditcards.md#creditcardstokenize): Converte os dados de um cartão de crédito em um token reutilizável para cobranças futuras sem precisar guardar o número do cartão. Os campos sensíveis são mascarados automaticamente em logs. Nunca é repetida automaticamente.
  - [`CreditCards.UpdatePreAuthorizationConfig`](methods/creditcards.md#creditcardsupdatepreauthorizationconfig): Altera a quantidade de dias até uma pré-autorização de cartão expirar automaticamente na conta. Nunca é repetida automaticamente.
- [Customers](methods/customers.md)
  - [`Customers.All`](methods/customers.md#customersall): Percorre automaticamente todas as páginas de clientes que atendem aos filtros informados, sem precisar controlar deslocamento manualmente.
  - [`Customers.AllNotifications`](methods/customers.md#customersallnotifications): Percorre automaticamente todas as regras de notificação de um cliente, página por página.
  - [`Customers.Create`](methods/customers.md#customerscreate): Cadastra um novo cliente no Asaas. Atenção: o Asaas permite clientes duplicados com o mesmo CPF/CNPJ e não tem chave de idempotência, por isso o SDK nunca repete esta chamada sozinho em erro de rede. Se NotificationDisabled não for marcado como true, o cliente pode receber avisos automáticos do Asaas quando você criar cobranças para ele.
  - [`Customers.Delete`](methods/customers.md#customersdelete): Marca o cliente como removido na conta (exclusão lógica). Se precisar, você pode reativar o cadastro depois com Restore. O SDK nunca repete esta chamada sozinho em erro de rede.
  - [`Customers.Get`](methods/customers.md#customersget): Busca os dados completos de um cliente pelo código dele no Asaas. Use quando precisar consultar CPF/CNPJ, endereço ou configuração de notificações antes de cobrar.
  - [`Customers.List`](methods/customers.md#customerslist): Lista os clientes da conta em páginas, com filtros por nome, e-mail, CPF/CNPJ, grupo ou referência externa. Ideal para telas com paginação ou busca rápida.
  - [`Customers.ListNotifications`](methods/customers.md#customerslistnotifications): Lista em páginas as regras de notificação (e-mail, SMS, WhatsApp e ligação) configuradas para um cliente específico.
  - [`Customers.Restore`](methods/customers.md#customersrestore): Recupera um cliente que havia sido removido anteriormente, devolvendo o cadastro ao estado ativo. O SDK nunca repete esta chamada automaticamente.
  - [`Customers.Update`](methods/customers.md#customersupdate): Atualiza os dados de um cliente já cadastrado. Envie apenas os campos que deseja mudar; campos omitidos continuam como estão. O SDK nunca repete esta chamada automaticamente em erro de rede.
- [Dunnings](methods/dunnings.md)
  - [`Dunnings.All`](methods/dunnings.md#dunningsall): Percorre automaticamente todas as negativações que atendem aos filtros.
  - [`Dunnings.Cancel`](methods/dunnings.md#dunningscancel): Cancela uma solicitação de negativação quando o status atual ainda permite cancelamento. Nunca é repetida automaticamente.
  - [`Dunnings.Create`](methods/dunnings.md#dunningscreate): Solicita a negativação de uma cobrança vencida enviando os documentos comprobatórios em multipart. Atenção: cobra tarifa na conta, notifica o cliente final e registra pendência em birô de crédito. Nunca é repetida automaticamente em erro de rede.
  - [`Dunnings.Get`](methods/dunnings.md#dunningsget): Consulta os detalhes de uma negativação pelo código dela.
  - [`Dunnings.List`](methods/dunnings.md#dunningslist): Lista em páginas as negativações registradas na conta.
  - [`Dunnings.ListAvailablePayments`](methods/dunnings.md#dunningslistavailablepayments): Lista as cobranças vencidas da conta que cumprem os requisitos para serem negativadas.
  - [`Dunnings.ListHistory`](methods/dunnings.md#dunningslisthistory): Lista o histórico cronológico de eventos e mudanças de status de uma negativação.
  - [`Dunnings.ListPartialPayments`](methods/dunnings.md#dunningslistpartialpayments): Lista os pagamentos parciais recebidos durante o processo de recuperação de uma negativação.
  - [`Dunnings.ResendDocuments`](methods/dunnings.md#dunningsresenddocuments): Reenvia documentos comprobatórios para uma negativação que teve documentação recusada ou pendente. Nunca é repetida automaticamente.
  - [`Dunnings.Simulate`](methods/dunnings.md#dunningssimulate): Simula as taxas e o valor líquido estimado de recuperação para negativar uma cobrança vencida, sem abrir o pedido.
- [Finance](methods/finance.md)
  - [`Finance.AllTransactions`](methods/finance.md#financealltransactions): Percorre automaticamente todas as páginas do extrato financeiro no período informado.
  - [`Finance.Balance`](methods/finance.md#financebalance): Consulta o saldo atual disponível na conta Asaas.
  - [`Finance.ListTransactions`](methods/finance.md#financelisttransactions): Lista em páginas os lançamentos do extrato financeiro da conta (entradas, saídas, taxas, estornos e transferências).
  - [`Finance.PaymentStatistics`](methods/finance.md#financepaymentstatistics): Consulta totais agregados de cobranças (quantidade, valor bruto e valor líquido) filtrados por cliente, status, meio de pagamento ou período.
  - [`Finance.SplitStatistics`](methods/finance.md#financesplitstatistics): Consulta os valores totais de splits pendentes a receber e a pagar na conta.
- [FiscalInfo](methods/fiscalinfo.md)
  - [`FiscalInfo.Get`](methods/fiscalinfo.md#fiscalinfoget): Consulta a configuração fiscal atual da conta no Asaas.
  - [`FiscalInfo.GetMunicipalOptions`](methods/fiscalinfo.md#fiscalinfogetmunicipaloptions): Consulta quais campos, formatos e autenticações a prefeitura da sua cidade exige para emitir NFSe.
  - [`FiscalInfo.GetPreferences`](methods/fiscalinfo.md#fiscalinfogetpreferences): Consulta as preferências padrão de impostos e configuração fiscal da conta.
  - [`FiscalInfo.ListFederalServiceCodes`](methods/fiscalinfo.md#fiscalinfolistfederalservicecodes): Lista os códigos federais de serviço (LC 116) disponíveis no catálogo fiscal.
  - [`FiscalInfo.ListNBSCodes`](methods/fiscalinfo.md#fiscalinfolistnbscodes): Lista os códigos da Nomenclatura Brasileira de Serviços (NBS).
  - [`FiscalInfo.ListOperationIndicatorCodes`](methods/fiscalinfo.md#fiscalinfolistoperationindicatorcodes): Lista os códigos de indicador de operação tributária.
  - [`FiscalInfo.ListServices`](methods/fiscalinfo.md#fiscalinfolistservices): Lista os códigos de serviços municipais aceitos pela prefeitura para emissão de NFSe.
  - [`FiscalInfo.ListTaxClassificationCodes`](methods/fiscalinfo.md#fiscalinfolisttaxclassificationcodes): Lista os códigos de classificação tributária.
  - [`FiscalInfo.ListTaxSituationCodes`](methods/fiscalinfo.md#fiscalinfolisttaxsituationcodes): Lista os códigos de situação tributária.
  - [`FiscalInfo.Save`](methods/fiscalinfo.md#fiscalinfosave): Salva ou atualiza a configuração fiscal da conta (envio multipart, podendo incluir certificado digital e senhas da prefeitura). Nunca é repetida automaticamente.
  - [`FiscalInfo.UpdateNationalPortal`](methods/fiscalinfo.md#fiscalinfoupdatenationalportal): Liga ou desliga o uso do Portal Nacional de NFSe na conta. Nunca é repetida automaticamente.
  - [`FiscalInfo.UpdatePreferences`](methods/fiscalinfo.md#fiscalinfoupdatepreferences): Atualiza as preferências padrão de tributação da conta. Nunca é repetida automaticamente.
- [Installments](methods/installments.md)
  - [`Installments.All`](methods/installments.md#installmentsall): Percorre automaticamente todas as páginas de parcelamentos da conta.
  - [`Installments.AllPayments`](methods/installments.md#installmentsallpayments): Percorre automaticamente todas as parcelas de um parcelamento.
  - [`Installments.Create`](methods/installments.md#installmentscreate): Cria um novo parcelamento gerando todas as parcelas no Asaas. Atenção: se o cliente estiver com notificações ligadas, ele recebe os avisos das cobranças. Nunca é repetida automaticamente.
  - [`Installments.CreateWithCreditCard`](methods/installments.md#installmentscreatewithcreditcard): Cria e processa imediatamente um parcelamento no cartão de crédito. Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeito automaticamente. Nunca é repetida automaticamente.
  - [`Installments.Delete`](methods/installments.md#installmentsdelete): Remove um parcelamento e cancela suas parcelas pendentes. Nunca é repetida automaticamente.
  - [`Installments.DeletePayments`](methods/installments.md#installmentsdeletepayments): Cancela todas as parcelas ainda pendentes ou vencidas de um parcelamento, preservando as já pagas. Nunca é repetida automaticamente.
  - [`Installments.Get`](methods/installments.md#installmentsget): Consulta os detalhes de um parcelamento pelo código dele.
  - [`Installments.List`](methods/installments.md#installmentslist): Lista em páginas os parcelamentos cadastrados na conta.
  - [`Installments.ListPayments`](methods/installments.md#installmentslistpayments): Lista em páginas as cobranças individuais (parcelas) que pertencem a um parcelamento.
  - [`Installments.PaymentBook`](methods/installments.md#installmentspaymentbook): Baixa o carnê de boletos do parcelamento em PDF gravando diretamente em um io.Writer, sem carregar o arquivo inteiro na memória.
  - [`Installments.Refund`](methods/installments.md#installmentsrefund): Estorna total ou parcialmente um parcelamento pago. Atenção: movimenta dinheiro devolvendo o valor ao cliente final e não pode ser desfeito após concluído. Nunca é repetida automaticamente.
  - [`Installments.SavePaymentBook`](methods/installments.md#installmentssavepaymentbook): Baixa o carnê de boletos do parcelamento em PDF e salva de forma atômica no caminho de arquivo informado no disco.
  - [`Installments.UpdateSplits`](methods/installments.md#installmentsupdatesplits): Substitui a configuração de divisão (split) das parcelas futuras de um parcelamento. Nunca é repetida automaticamente.
- [Invoices](methods/invoices.md)
  - [`Invoices.All`](methods/invoices.md#invoicesall): Percorre automaticamente todas as notas fiscais que atendem aos filtros.
  - [`Invoices.Authorize`](methods/invoices.md#invoicesauthorize): Emite imediatamente na prefeitura uma nota fiscal que estava agendada. Atenção: envia o documento fiscal oficial à prefeitura, pode notificar o cliente final e o cancelamento posterior depende das regras da prefeitura. Nunca é repetida automaticamente.
  - [`Invoices.Cancel`](methods/invoices.md#invoicescancel): Solicita o cancelamento de uma nota fiscal na prefeitura (ou apenas no Asaas quando CancelOnlyOnAsaas for true). Atenção: o cancelamento na prefeitura não pode ser desfeito. Nunca é repetida automaticamente.
  - [`Invoices.Create`](methods/invoices.md#invoicescreate): Agenda uma nova nota fiscal de serviço vinculada a uma cobrança, parcelamento ou cliente. Atenção: na data programada ela será enviada à prefeitura e pode ser encaminhada ao cliente final. Nunca é repetida automaticamente.
  - [`Invoices.Get`](methods/invoices.md#invoicesget): Consulta os detalhes de uma nota fiscal pelo código dela, incluindo status, número, PDF e XML.
  - [`Invoices.List`](methods/invoices.md#invoiceslist): Lista em páginas as notas fiscais da conta com filtros por período, cobrança, parcelamento, cliente ou status.
  - [`Invoices.Update`](methods/invoices.md#invoicesupdate): Altera os dados de uma nota fiscal ainda agendada (antes da emissão na prefeitura). Nunca é repetida automaticamente.
- [LeanPayments](methods/leanpayments.md)
  - [`LeanPayments.All`](methods/leanpayments.md#leanpaymentsall): Percorre automaticamente todas as páginas de cobranças no formato resumido.
  - [`LeanPayments.CaptureAuthorized`](methods/leanpayments.md#leanpaymentscaptureauthorized): Captura uma cobrança pré-autorizada no cartão usando o endpoint enxuto. Atenção: movimenta dinheiro no cartão do cliente e não pode ser desfeita sem estorno. Nunca é repetida automaticamente.
  - [`LeanPayments.Create`](methods/leanpayments.md#leanpaymentscreate): Cria uma nova cobrança devolvendo a resposta enxuta (/v3/lean/payments). Atenção: pode avisar o cliente final se as notificações dele estiverem ligadas. Nunca é repetida automaticamente.
  - [`LeanPayments.CreateWithCreditCard`](methods/leanpayments.md#leanpaymentscreatewithcreditcard): Cria e processa uma cobrança no cartão de crédito devolvendo a resposta enxuta. Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeita automaticamente. Nunca é repetida automaticamente.
  - [`LeanPayments.Delete`](methods/leanpayments.md#leanpaymentsdelete): Remove uma cobrança usando o endpoint enxuto (exclusão lógica). Nunca é repetida automaticamente.
  - [`LeanPayments.Get`](methods/leanpayments.md#leanpaymentsget): Busca a versão resumida de uma cobrança pelo código dela (/v3/lean/payments/{id}). Use quando não precisar de links de fatura, splits nem chargeback.
  - [`LeanPayments.List`](methods/leanpayments.md#leanpaymentslist): Lista cobranças em formato resumido e paginado (/v3/lean/payments). Ideal para listagens grandes com menor tráfego de rede.
  - [`LeanPayments.ReceiveInCash`](methods/leanpayments.md#leanpaymentsreceiveincash): Marca uma cobrança como recebida em dinheiro usando o endpoint enxuto. Se NotifyCustomer for true, avisa o cliente final. Nunca é repetida automaticamente.
  - [`LeanPayments.Refund`](methods/leanpayments.md#leanpaymentsrefund): Estorna total ou parcialmente uma cobrança usando o endpoint enxuto. Atenção: movimenta dinheiro devolvendo o valor ao cliente e não pode ser desfeito depois de processado. Nunca é repetida automaticamente.
  - [`LeanPayments.Restore`](methods/leanpayments.md#leanpaymentsrestore): Recupera uma cobrança removida usando o endpoint enxuto. Nunca é repetida automaticamente.
  - [`LeanPayments.UndoReceivedInCash`](methods/leanpayments.md#leanpaymentsundoreceivedincash): Desfaz o recebimento em dinheiro de uma cobrança usando o endpoint enxuto. Nunca é repetida automaticamente.
  - [`LeanPayments.Update`](methods/leanpayments.md#leanpaymentsupdate): Altera uma cobrança existente devolvendo a resposta enxuta. Pode avisar o cliente final se as notificações dele estiverem ativas. Nunca é repetida automaticamente.
- [MobileRecharges](methods/mobilerecharges.md)
  - [`MobileRecharges.All`](methods/mobilerecharges.md#mobilerechargesall): Percorre automaticamente todas as recargas de celular da conta.
  - [`MobileRecharges.Cancel`](methods/mobilerecharges.md#mobilerechargescancel): Cancela uma recarga de celular que ainda esteja pendente. Nunca é repetida automaticamente.
  - [`MobileRecharges.Create`](methods/mobilerecharges.md#mobilerechargescreate): Efetua uma recarga de celular usando o saldo da conta Asaas. Atenção: movimenta dinheiro saindo da sua conta e, após confirmada na operadora, não pode ser desfeita. Nunca é repetida automaticamente em erro de rede.
  - [`MobileRecharges.FindProvider`](methods/mobilerecharges.md#mobilerechargesfindprovider): Identifica a operadora de um número de celular e lista os valores de recarga disponíveis para ele.
  - [`MobileRecharges.Get`](methods/mobilerecharges.md#mobilerechargesget): Consulta os detalhes de uma recarga de celular pelo código dela.
  - [`MobileRecharges.List`](methods/mobilerecharges.md#mobilerechargeslist): Lista em páginas as recargas de celular feitas na conta.
- [MyAccount](methods/myaccount.md)
  - [`MyAccount.Delete`](methods/myaccount.md#myaccountdelete): Solicita o encerramento da subconta White Label autenticada. Atenção: o encerramento da conta não pode ser desfeito. Nunca é repetida automaticamente.
  - [`MyAccount.DeleteDocumentFile`](methods/myaccount.md#myaccountdeletedocumentfile): Remove um arquivo de documento enviado na verificação da conta. A remoção não pode ser desfeita. Nunca é repetida automaticamente.
  - [`MyAccount.GetAccountNumber`](methods/myaccount.md#myaccountgetaccountnumber): Consulta agência, conta e dígito da sua conta bancária digital no Asaas.
  - [`MyAccount.GetAccountOpeningPermission`](methods/myaccount.md#myaccountgetaccountopeningpermission): Consulta o status atual do serviço BC Protege+ (proteção contra abertura indevida de conta) para a conta.
  - [`MyAccount.GetCommercialInfo`](methods/myaccount.md#myaccountgetcommercialinfo): Consulta os dados comerciais cadastrados na sua conta Asaas (razão social, CNPJ/CPF, faturamento, endereço e prazo de renovação).
  - [`MyAccount.GetDocumentFile`](methods/myaccount.md#myaccountgetdocumentfile): Consulta os metadados de um arquivo de documento já enviado na verificação da conta.
  - [`MyAccount.GetFees`](methods/myaccount.md#myaccountgetfees): Consulta a tabela atual de taxas cobradas pelo Asaas na sua conta (boleto, cartão, Pix, transferência, nota fiscal, antecipação e negativação).
  - [`MyAccount.GetPaymentCheckoutConfig`](methods/myaccount.md#myaccountgetpaymentcheckoutconfig): Consulta as cores, logotipo e textos personalizados exibidos nas faturas enviadas aos clientes.
  - [`MyAccount.GetStatus`](methods/myaccount.md#myaccountgetstatus): Consulta a situação de aprovação cadastral da conta (dados comerciais, bancários, documentos e aprovação geral).
  - [`MyAccount.ListDocuments`](methods/myaccount.md#myaccountlistdocuments): Lista os documentos de verificação (identidade, contrato social, selfie) pendentes ou enviados no onboarding da conta.
  - [`MyAccount.ListWallets`](methods/myaccount.md#myaccountlistwallets): Lista as carteiras (walletIds) pertencentes à conta autenticada, usadas para receber splits ou transferências internas.
  - [`MyAccount.QueryAccountOpeningPermission`](methods/myaccount.md#myaccountqueryaccountopeningpermission): Solicita uma nova consulta de status no BC Protege+ para a conta. Nunca é repetida automaticamente.
  - [`MyAccount.SavePaymentCheckoutConfig`](methods/myaccount.md#myaccountsavepaymentcheckoutconfig): Salva cores, logotipo (multipart) e textos de personalização da página de fatura. Nunca é repetida automaticamente.
  - [`MyAccount.UpdateCommercialInfo`](methods/myaccount.md#myaccountupdatecommercialinfo): Atualiza os dados comerciais da conta autenticada. Nunca é repetida automaticamente.
  - [`MyAccount.UpdateDocumentFile`](methods/myaccount.md#myaccountupdatedocumentfile): Substitui um arquivo de documento já enviado anteriormente na verificação da conta. Nunca é repetida automaticamente.
  - [`MyAccount.UploadDocument`](methods/myaccount.md#myaccountuploaddocument): Envia um arquivo de documento de verificação para um grupo pendente do onboarding da conta. Nunca é repetida automaticamente.
- [Notifications](methods/notifications.md)
  - [`Notifications.Update`](methods/notifications.md#notificationsupdate): Altera uma regra específica de notificação de um cliente. Atenção: habilitar canais faz o Asaas enviar avisos ao cliente final nos eventos configurados. Nunca é repetida automaticamente.
  - [`Notifications.UpdateBatch`](methods/notifications.md#notificationsupdatebatch): Altera várias regras de notificação de um cliente em uma única chamada. Atenção: habilitar canais faz o Asaas enviar avisos ao cliente final. Nunca é repetida automaticamente.
- [PaymentLinks](methods/paymentlinks.md)
  - [`PaymentLinks.All`](methods/paymentlinks.md#paymentlinksall): Percorre automaticamente todos os links de pagamento que atendem aos filtros.
  - [`PaymentLinks.Create`](methods/paymentlinks.md#paymentlinkscreate): Cria um novo link de pagamento público (avulso, parcelado ou recorrente) pronto para compartilhar com clientes. Nunca é repetida automaticamente.
  - [`PaymentLinks.Delete`](methods/paymentlinks.md#paymentlinksdelete): Remove um link de pagamento (exclusão lógica) para impedir novas vendas por ele. Pode ser recuperado depois com Restore. Nunca é repetida automaticamente.
  - [`PaymentLinks.DeleteImage`](methods/paymentlinks.md#paymentlinksdeleteimage): Remove uma imagem de um link de pagamento. A exclusão da imagem não pode ser desfeita. Nunca é repetida automaticamente.
  - [`PaymentLinks.Get`](methods/paymentlinks.md#paymentlinksget): Consulta os detalhes de um link de pagamento pelo código dele.
  - [`PaymentLinks.GetImage`](methods/paymentlinks.md#paymentlinksgetimage): Consulta uma imagem específica anexada a um link de pagamento.
  - [`PaymentLinks.List`](methods/paymentlinks.md#paymentlinkslist): Lista em páginas os links de pagamento da conta, com filtro por nome, ativo ou incluído como removido.
  - [`PaymentLinks.ListImages`](methods/paymentlinks.md#paymentlinkslistimages): Lista todas as imagens cadastradas em um link de pagamento.
  - [`PaymentLinks.Restore`](methods/paymentlinks.md#paymentlinksrestore): Restaura um link de pagamento removido anteriormente. Nunca é repetida automaticamente.
  - [`PaymentLinks.SetMainImage`](methods/paymentlinks.md#paymentlinkssetmainimage): Define qual imagem já enviada aparece em destaque como capa principal do link de pagamento. Nunca é repetida automaticamente.
  - [`PaymentLinks.Update`](methods/paymentlinks.md#paymentlinksupdate): Altera nome, valor, validade, status ativo ou regras de pagamento de um link existente. Nunca é repetida automaticamente.
  - [`PaymentLinks.UploadImage`](methods/paymentlinks.md#paymentlinksuploadimage): Envia uma imagem (multipart) para ilustrar o produto ou serviço no link de pagamento. Nunca é repetida automaticamente.
- [Payments](methods/payments.md)
  - [`Payments.All`](methods/payments.md#paymentsall): Percorre automaticamente todas as páginas de cobranças que atendem aos filtros, entregando uma cobrança por vez.
  - [`Payments.AllPaidSplits`](methods/payments.md#paymentsallpaidsplits): Percorre automaticamente todas as páginas de splits pagos pela conta.
  - [`Payments.AllReceivedSplits`](methods/payments.md#paymentsallreceivedsplits): Percorre automaticamente todas as páginas de splits recebidos pela conta.
  - [`Payments.BillingInfo`](methods/payments.md#paymentsbillinginfo): Retorna os dados consolidados de pagamento de uma cobrança (Pix, cartão e boleto, conforme aplicável).
  - [`Payments.CaptureAuthorized`](methods/payments.md#paymentscaptureauthorized): Captura (efetiva) uma cobrança de cartão de crédito que estava apenas pré-autorizada. Atenção: efetiva a movimentação de dinheiro no cartão do cliente e não pode ser desfeita sem estorno. Nunca é repetida automaticamente.
  - [`Payments.Create`](methods/payments.md#paymentscreate): Cria uma nova cobrança (Pix, boleto, cartão via link ou indefinida). Atenção: se o cliente estiver com notificações ligadas, o Asaas avisa o cliente final automaticamente com a fatura. O SDK nunca repete esta chamada sozinho em erro de rede para evitar cobrança duplicada.
  - [`Payments.CreateWithCreditCard`](methods/payments.md#paymentscreatewithcreditcard): Cria e processa imediatamente uma cobrança no cartão de crédito (ou pré-autoriza, quando AuthorizeOnly for true). Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeita automaticamente (estorno exige chamada própria). Nunca é repetida automaticamente pelo SDK.
  - [`Payments.Delete`](methods/payments.md#paymentsdelete): Remove uma cobrança (exclusão lógica). Cobranças removidas deixam de poder ser pagas e podem ser recuperadas depois com Restore. Nunca é repetida automaticamente.
  - [`Payments.DeleteDocument`](methods/payments.md#paymentsdeletedocument): Remove um documento anexado a uma cobrança. A remoção do anexo não pode ser desfeita (será preciso enviar o arquivo novamente). Nunca é repetida automaticamente.
  - [`Payments.Get`](methods/payments.md#paymentsget): Busca os dados completos de uma cobrança pelo código dela no Asaas, incluindo valores, vencimento, status, links de fatura e boleto.
  - [`Payments.GetDocument`](methods/payments.md#paymentsgetdocument): Busca os dados de um documento específico anexado a uma cobrança.
  - [`Payments.GetPaidSplit`](methods/payments.md#paymentsgetpaidsplit): Busca os detalhes de um repasse (split) pago específico pelo código dele.
  - [`Payments.GetReceivedSplit`](methods/payments.md#paymentsgetreceivedsplit): Busca os detalhes de um repasse (split) recebido específico pelo código dele.
  - [`Payments.IdentificationField`](methods/payments.md#paymentsidentificationfield): Retorna a linha digitável, o código de barras e o nosso número do boleto bancário de uma cobrança.
  - [`Payments.Limits`](methods/payments.md#paymentslimits): Consulta os limites diários de criação de cobranças da conta e quanto já foi usado no dia.
  - [`Payments.List`](methods/payments.md#paymentslist): Lista cobranças em páginas com filtros por cliente, status, forma de pagamento, vencimento, data de pagamento, assinatura, parcelamento ou referência externa.
  - [`Payments.ListContractualEffectRestrictions`](methods/payments.md#paymentslistcontractualeffectrestrictions): Lista restrições contratuais de registro de recebíveis (como travas bancárias) que impedem a antecipação de uma cobrança.
  - [`Payments.ListDocuments`](methods/payments.md#paymentslistdocuments): Lista os documentos anexados a uma cobrança (como nota fiscal, contrato ou comprovante).
  - [`Payments.ListPaidSplits`](methods/payments.md#paymentslistpaidsplits): Lista em páginas os repasses (splits) pagos pela sua conta para outras carteiras Asaas.
  - [`Payments.ListReceivedSplits`](methods/payments.md#paymentslistreceivedsplits): Lista em páginas os repasses (splits) recebidos pela sua conta a partir de cobranças de terceiros.
  - [`Payments.ListRefunds`](methods/payments.md#paymentslistrefunds): Lista todos os estornos já realizados ou em andamento em uma cobrança.
  - [`Payments.PayWithCard`](methods/payments.md#paymentspaywithcard): Paga uma cobrança já existente usando cartão de crédito ou voucher. Atenção: movimenta dinheiro no cartão do cliente e não pode ser desfeita automaticamente. Nunca é repetida automaticamente.
  - [`Payments.PayWithCreditCard`](methods/payments.md#paymentspaywithcreditcard): Paga uma cobrança já existente usando cartão de crédito (dados do cartão ou token). Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeita automaticamente. Nunca é repetida automaticamente.
  - [`Payments.PixQRCode`](methods/payments.md#paymentspixqrcode): Retorna a imagem do QR Code Pix em base64, o código Pix Copia e Cola e a data de validade para uma cobrança.
  - [`Payments.ReceiveInCash`](methods/payments.md#paymentsreceiveincash): Marca uma cobrança em aberto como recebida em dinheiro (ou por fora do Asaas), baixando a pendência sem movimentar saldo na conta Asaas. Atenção: se NotifyCustomer for true, o Asaas envia confirmação de pagamento ao cliente final. Nunca é repetida automaticamente.
  - [`Payments.Refund`](methods/payments.md#paymentsrefund): Estorna total ou parcialmente uma cobrança já recebida ou confirmada. Atenção: movimenta dinheiro devolvendo o valor ao pagador, pode avisar o cliente final e não pode ser desfeito depois de processado. Nunca é repetida automaticamente.
  - [`Payments.RefundBankSlip`](methods/payments.md#paymentsrefundbankslip): Inicia o estorno de uma cobrança paga via boleto bancário e devolve o link onde o cliente informa a conta bancária para receber a devolução. Atenção: movimenta dinheiro e envolve o cliente final; não pode ser desfeito após concluído. Nunca é repetida automaticamente.
  - [`Payments.Restore`](methods/payments.md#paymentsrestore): Recupera uma cobrança removida anteriormente, reativando o pagamento. Nunca é repetida automaticamente.
  - [`Payments.Simulate`](methods/payments.md#paymentssimulate): Simula as taxas do Asaas e o valor líquido que você recebe para um valor de venda e formas de pagamento, sem criar cobrança real.
  - [`Payments.Status`](methods/payments.md#paymentsstatus): Consulta apenas o status atual de uma cobrança de forma rápida e leve.
  - [`Payments.UndoReceivedInCash`](methods/payments.md#paymentsundoreceivedincash): Desfaz a baixa de recebimento em dinheiro de uma cobrança, fazendo ela voltar a ficar em aberto. Nunca é repetida automaticamente.
  - [`Payments.Update`](methods/payments.md#paymentsupdate): Altera uma cobrança ainda não paga (como valor, vencimento, descrição, desconto, juros ou multa). Atenção: se o cliente estiver com avisos ativos, o Asaas pode notificar o cliente final sobre a alteração. Nunca é repetida automaticamente.
  - [`Payments.UpdateDocument`](methods/payments.md#paymentsupdatedocument): Altera o tipo ou a regra de liberação (antes ou só após o pagamento) de um documento já anexado à cobrança. Nunca é repetida automaticamente.
  - [`Payments.UploadDocument`](methods/payments.md#paymentsuploaddocument): Envia um arquivo (por exemplo, PDF de nota fiscal ou contrato) e anexa à cobrança. Se AvailableAfterPayment for false, o cliente final pode ver o arquivo antes mesmo de pagar. Nunca é repetida automaticamente.
  - [`Payments.ViewingInfo`](methods/payments.md#paymentsviewinginfo): Informa se e quando o cliente final abriu a fatura ou visualizou o boleto bancário.
- [Pix](methods/pix.md)
  - [`Pix.AllTransactions`](methods/pix.md#pixalltransactions): Percorre automaticamente todas as páginas de transações Pix que atendem aos filtros.
  - [`Pix.CancelTransaction`](methods/pix.md#pixcanceltransaction): Cancela uma transação Pix agendada que ainda não foi liquidada. Nunca é repetida automaticamente.
  - [`Pix.CreateKey`](methods/pix.md#pixcreatekey): Cria uma nova chave Pix aleatória (EVP) na sua conta Asaas. Nunca é repetida automaticamente.
  - [`Pix.CreateStaticQRCode`](methods/pix.md#pixcreatestaticqrcode): Cria um QR Code Pix estático (com valor fixo ou aberto) vinculado a uma chave Pix da conta. Nunca é repetida automaticamente.
  - [`Pix.DecodeQRCode`](methods/pix.md#pixdecodeqrcode): Decodifica um código Pix Copia e Cola para mostrar recebedor, valor, banco e vencimento antes de autorizar o pagamento.
  - [`Pix.DeleteKey`](methods/pix.md#pixdeletekey): Remove uma chave Pix da sua conta. Atenção: quem tentar pagar para essa chave depois não conseguirá e a exclusão não pode ser desfeita (uma chave aleatória removida não volta). Nunca é repetida automaticamente.
  - [`Pix.DeleteStaticQRCode`](methods/pix.md#pixdeletestaticqrcode): Remove um QR Code Pix estático criado anteriormente. A remoção não pode ser desfeita. Nunca é repetida automaticamente.
  - [`Pix.GetKey`](methods/pix.md#pixgetkey): Consulta os detalhes de uma chave Pix da conta pelo código dela.
  - [`Pix.GetTransaction`](methods/pix.md#pixgettransaction): Consulta os detalhes completos de uma transação Pix pelo código dela.
  - [`Pix.ListKeys`](methods/pix.md#pixlistkeys): Lista em páginas as chaves Pix cadastradas na sua conta Asaas.
  - [`Pix.ListTransactions`](methods/pix.md#pixlisttransactions): Lista em páginas as transações Pix da conta (entradas, saídas e devoluções).
  - [`Pix.LookupExternalKey`](methods/pix.md#pixlookupexternalkey): Consulta os dados públicos do recebedor de uma chave Pix externa no DICT do Banco Central (nome, banco e documento mascarado) antes de transferir.
  - [`Pix.PayQRCode`](methods/pix.md#pixpayqrcode): Paga um QR Code Pix usando o saldo da conta Asaas. Atenção: movimenta dinheiro instantaneamente saindo da sua conta e não pode ser desfeito. Nunca é repetida automaticamente em erro de rede.
  - [`Pix.TokenBucket`](methods/pix.md#pixtokenbucket): Consulta quantas consultas ao DICT ainda estão disponíveis na cota de proteção contra abuso da conta.
- [PixAutomatic](methods/pixautomatic.md)
  - [`PixAutomatic.AllAuthorizations`](methods/pixautomatic.md#pixautomaticallauthorizations): Percorre automaticamente todas as autorizações de Pix Automático que atendem aos filtros.
  - [`PixAutomatic.AllPaymentInstructions`](methods/pixautomatic.md#pixautomaticallpaymentinstructions): Percorre automaticamente todas as instruções de pagamento do Pix Automático.
  - [`PixAutomatic.CancelAuthorization`](methods/pixautomatic.md#pixautomaticcancelauthorization): Cancela uma autorização de Pix Automático para encerrar futuras cobranças automáticas. A exclusão não pode ser desfeita (exige nova autorização do cliente). Nunca é repetida automaticamente.
  - [`PixAutomatic.CreateAuthorization`](methods/pixautomatic.md#pixautomaticcreateauthorization): Cria uma nova solicitação de autorização de Pix Automático para o cliente aprovar no banco dele. Nunca é repetida automaticamente.
  - [`PixAutomatic.GetAuthorization`](methods/pixautomatic.md#pixautomaticgetauthorization): Consulta os detalhes de uma autorização de Pix Automático pelo código dela.
  - [`PixAutomatic.GetPaymentInstruction`](methods/pixautomatic.md#pixautomaticgetpaymentinstruction): Consulta os detalhes de uma instrução de pagamento do Pix Automático.
  - [`PixAutomatic.ListAuthorizations`](methods/pixautomatic.md#pixautomaticlistauthorizations): Lista em páginas as autorizações de Pix Automático da conta.
  - [`PixAutomatic.ListPaymentInstructions`](methods/pixautomatic.md#pixautomaticlistpaymentinstructions): Lista em páginas as instruções de cobrança agendadas ou executadas via Pix Automático.
  - [`PixAutomatic.RetryPaymentInstruction`](methods/pixautomatic.md#pixautomaticretrypaymentinstruction): Agenda uma nova tentativa de débito para uma instrução de Pix Automático que falhou ou foi recusada. Nunca é repetida automaticamente.
- [PixRecurring](methods/pixrecurring.md)
  - [`PixRecurring.All`](methods/pixrecurring.md#pixrecurringall): Percorre automaticamente todos os agendamentos de Pix Recorrente.
  - [`PixRecurring.Cancel`](methods/pixrecurring.md#pixrecurringcancel): Cancela toda a recorrência de um Pix Recorrente, interrompendo as próximas parcelas agendadas. Não pode ser desfeito. Nunca é repetida automaticamente.
  - [`PixRecurring.CancelItem`](methods/pixrecurring.md#pixrecurringcancelitem): Cancela apenas uma parcela agendada específica de um Pix Recorrente, mantendo as demais. Não pode ser desfeito. Nunca é repetida automaticamente.
  - [`PixRecurring.Get`](methods/pixrecurring.md#pixrecurringget): Consulta os detalhes de um agendamento de Pix Recorrente.
  - [`PixRecurring.List`](methods/pixrecurring.md#pixrecurringlist): Lista em páginas os agendamentos de Pix Recorrente da conta.
  - [`PixRecurring.ListItems`](methods/pixrecurring.md#pixrecurringlistitems): Lista em páginas cada parcela/ocorrência individual de um Pix Recorrente.
- [Sandbox](methods/sandbox.md)
  - [`Sandbox.ApproveAccount`](methods/sandbox.md#sandboxapproveaccount): Aprova imediatamente a conta de testes no Sandbox para liberar todos os recursos durante o desenvolvimento.
  - [`Sandbox.ConfirmPayment`](methods/sandbox.md#sandboxconfirmpayment): Simula o pagamento e a confirmação imediata de uma cobrança em aberto no Sandbox, disparando os webhooks de teste correspondentes.
  - [`Sandbox.ConfirmRefund`](methods/sandbox.md#sandboxconfirmrefund): Simula a confirmação de um estorno pendente no Sandbox.
  - [`Sandbox.FailRefund`](methods/sandbox.md#sandboxfailrefund): Simula a falha de um estorno pendente no Sandbox para testar tratamento de erro.
  - [`Sandbox.ForceOverdue`](methods/sandbox.md#sandboxforceoverdue): Força uma cobrança pendente no Sandbox a ficar vencida (OVERDUE) imediatamente para testar fluxos de atraso e cobrança.
  - [`Sandbox.SimulateChargeback`](methods/sandbox.md#sandboxsimulatechargeback): Abre uma contestação de cartão (chargeback) simulada em uma cobrança paga no Sandbox.
  - [`Sandbox.SimulateChargebackDispute`](methods/sandbox.md#sandboxsimulatechargebackdispute): Avança um chargeback simulado no Sandbox para a fase de disputa.
  - [`Sandbox.SimulateChargebackDisputeLose`](methods/sandbox.md#sandboxsimulatechargebackdisputelose): Simula perda na disputa de um chargeback no Sandbox.
  - [`Sandbox.SimulateChargebackDisputeWin`](methods/sandbox.md#sandboxsimulatechargebackdisputewin): Simula vitória na disputa de um chargeback no Sandbox.
  - [`Sandbox.UpdateAccountOpeningPermissionStatus`](methods/sandbox.md#sandboxupdateaccountopeningpermissionstatus): Simula mudança de status do BC Protege+ no ambiente Sandbox.
- [Subscriptions](methods/subscriptions.md)
  - [`Subscriptions.All`](methods/subscriptions.md#subscriptionsall): Percorre automaticamente todas as assinaturas que atendem aos filtros.
  - [`Subscriptions.AllInvoices`](methods/subscriptions.md#subscriptionsallinvoices): Percorre automaticamente todas as notas fiscais de uma assinatura.
  - [`Subscriptions.AllPayments`](methods/subscriptions.md#subscriptionsallpayments): Percorre automaticamente todas as cobranças geradas por uma assinatura.
  - [`Subscriptions.Create`](methods/subscriptions.md#subscriptionscreate): Cria uma nova assinatura recorrente que passa a gerar cobranças automaticamente conforme o ciclo escolhido. Atenção: se o cliente estiver com notificações ligadas, ele recebe avisos das faturas geradas. Nunca é repetida automaticamente.
  - [`Subscriptions.CreateInvoiceSettings`](methods/subscriptions.md#subscriptionscreateinvoicesettings): Configura a emissão automática de notas fiscais para as cobranças de uma assinatura. Nunca é repetida automaticamente.
  - [`Subscriptions.CreateWithCreditCard`](methods/subscriptions.md#subscriptionscreatewithcreditcard): Cria uma assinatura recorrente já cobrando no cartão de crédito informado. Atenção: movimenta dinheiro no cartão do cliente e pode avisar o cliente final. Nunca é repetida automaticamente.
  - [`Subscriptions.Delete`](methods/subscriptions.md#subscriptionsdelete): Remove uma assinatura recorrente, interrompendo a geração de novas cobranças futuras. Não pode ser desfeito. Nunca é repetida automaticamente.
  - [`Subscriptions.DeleteInvoiceSettings`](methods/subscriptions.md#subscriptionsdeleteinvoicesettings): Remove a emissão automática de notas fiscais de uma assinatura. Não pode ser desfeito (exige recriar a configuração). Nunca é repetida automaticamente.
  - [`Subscriptions.Get`](methods/subscriptions.md#subscriptionsget): Consulta os detalhes de uma assinatura recorrente pelo código dela.
  - [`Subscriptions.GetInvoiceSettings`](methods/subscriptions.md#subscriptionsgetinvoicesettings): Consulta a regra de emissão automática de nota fiscal configurada em uma assinatura.
  - [`Subscriptions.List`](methods/subscriptions.md#subscriptionslist): Lista em páginas as assinaturas da conta com filtros por cliente, status, ciclo, meio de pagamento ou referência externa.
  - [`Subscriptions.ListInvoices`](methods/subscriptions.md#subscriptionslistinvoices): Lista em páginas as notas fiscais emitidas ou agendadas para uma assinatura.
  - [`Subscriptions.ListPayments`](methods/subscriptions.md#subscriptionslistpayments): Lista em páginas as cobranças já geradas por uma assinatura.
  - [`Subscriptions.PaymentBook`](methods/subscriptions.md#subscriptionspaymentbook): Baixa o carnê em PDF de uma assinatura gravando diretamente em um io.Writer, sem carregar o arquivo inteiro na memória.
  - [`Subscriptions.SavePaymentBook`](methods/subscriptions.md#subscriptionssavepaymentbook): Baixa o carnê em PDF de uma assinatura e salva de forma atômica em um arquivo local no disco.
  - [`Subscriptions.Update`](methods/subscriptions.md#subscriptionsupdate): Altera valor, ciclo, vencimento, status, forma de pagamento ou descontos de uma assinatura. Pode atualizar também cobranças pendentes quando UpdatePendingPayments for true. Nunca é repetida automaticamente.
  - [`Subscriptions.UpdateCreditCard`](methods/subscriptions.md#subscriptionsupdatecreditcard): Substitui o cartão de crédito cadastrado em uma assinatura recorrente. Nunca é repetida automaticamente.
  - [`Subscriptions.UpdateInvoiceSettings`](methods/subscriptions.md#subscriptionsupdateinvoicesettings): Altera a configuração de emissão automática de notas fiscais de uma assinatura. Nunca é repetida automaticamente.
- [Transfers](methods/transfers.md)
  - [`Transfers.All`](methods/transfers.md#transfersall): Percorre automaticamente todas as páginas de transferências que atendem aos filtros.
  - [`Transfers.Cancel`](methods/transfers.md#transferscancel): Cancela uma transferência pendente ou agendada antes de ser enviada ao banco. Nunca é repetida automaticamente.
  - [`Transfers.Create`](methods/transfers.md#transferscreate): Inicia uma transferência via Pix (para chave Pix) ou TED (para conta bancária externa) usando o saldo da conta Asaas. Atenção: movimenta dinheiro saindo da sua conta e, após concluída, não pode ser desfeita. Nunca é repetida automaticamente em erro de rede.
  - [`Transfers.CreateInternal`](methods/transfers.md#transferscreateinternal): Transfere saldo da sua conta para outra conta Asaas informando o walletId de destino. Atenção: movimenta dinheiro instantaneamente e não pode ser desfeito. Nunca é repetida automaticamente em erro de rede.
  - [`Transfers.Get`](methods/transfers.md#transfersget): Consulta os detalhes de uma transferência pelo código dela.
  - [`Transfers.List`](methods/transfers.md#transferslist): Lista em páginas as transferências feitas ou agendadas na conta.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.All`](methods/webhooks.md#webhooksall): Percorre automaticamente todos os webhooks cadastrados na conta.
  - [`Webhooks.Create`](methods/webhooks.md#webhookscreate): Cadastra um novo webhook para o Asaas enviar avisos HTTP ao seu servidor quando ocorrerem eventos na conta. Nunca é repetida automaticamente.
  - [`Webhooks.Delete`](methods/webhooks.md#webhooksdelete): Remove definitivamente uma configuração de webhook. O seu servidor deixará de receber eventos dele e a remoção não pode ser desfeita. Nunca é repetida automaticamente.
  - [`Webhooks.Get`](methods/webhooks.md#webhooksget): Consulta os detalhes de um webhook cadastrado pelo código dele.
  - [`Webhooks.List`](methods/webhooks.md#webhookslist): Lista em páginas os webhooks configurados na conta.
  - [`Webhooks.RemoveBackoff`](methods/webhooks.md#webhooksremovebackoff): Limpa a penalidade de atraso (backoff) de um webhook cuja fila foi pausada ou desacelerada após falhas no servidor destino, retomando as entregas. Nunca é repetida automaticamente.
  - [`Webhooks.Update`](methods/webhooks.md#webhooksupdate): Altera URL, status ativo, token, modo de envio ou eventos assinados de um webhook existente. Nunca é repetida automaticamente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithApplicationName`](#withapplicationname): Define o User-Agent como "<nome> asaas-go/<Versão>", identificando a sua aplicação conforme exigido pelo Asaas e mantendo a versão do SDK.
  - [`WithAuth`](#withauth): Define o autenticador que adiciona a chave da API em cada requisição enviada ao Asaas.
  - [`WithBaseURL`](#withbaseurl): Substitui o endereço base da API do Asaas. Aceita apenas HTTPS, exceto em endereços locais de teste (localhost, 127.0.0.0/8 ou ::1), onde HTTP é permitido.
  - [`WithEnvironment`](#withenvironment): Escolhe se o cliente conversa com o ambiente de produção (Production, padrão) ou de testes (Sandbox). Se WithBaseURL também for informado, o endereço manual prevalece.
  - [`WithHTTPClient`](#withhttpclient): Define um http.Client próprio como base para as chamadas. O SDK faz uma cópia interna e nunca altera o cliente original passado por você; para prazo limite, use WithTimeout.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP fixo enviado em todas as requisições. Recusa cabeçalhos reservados (access_token, Authorization, Host e Content-Length).
  - [`WithLogger`](#withlogger): Configura um slog.Logger que recebe resumos em nível Debug das requisições, sem gravar cabeçalhos, corpos nem parâmetros de consulta sensíveis.
  - [`WithMaxConcurrentGETs`](#withmaxconcurrentgets): Limita quantas requisições GET podem rodar ao mesmo tempo neste cliente. O Asaas limita cada conta a 50 GETs simultâneos (DefaultMaxConcurrentGETs); passe um número positivo para controlar no lado do cliente.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Limita a quantidade máxima de bytes lidos do corpo de cada resposta HTTP antes de interromper com ErrResponseTooLarge.
  - [`WithRetry`](#withretry): Configura a política de retentativas automáticas para falhas temporárias apenas em leituras seguras (GET, HEAD e OPTIONS). Operações de escrita nunca são repetidas automaticamente.
  - [`WithTimeout`](#withtimeout): Define o tempo máximo de espera por tentativa HTTP, cobrindo o envio da requisição e a leitura da resposta.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão ("asaas-go/<Versão>"). Contas Asaas criadas a partir de 13/06/2024 exigem um User-Agent identificado.
- [Webhooks](#webhooks)
  - [`NewWebhookVerifier`](#newwebhookverifier): Cria um verificador de webhooks do Asaas que confere o cabeçalho asaas-access-token em tempo constante e decodifica o JSON respeitando o limite de tamanho.
  - [`WithPreviousWebhookToken`](#withpreviouswebhooktoken): Adiciona um token anterior aceito junto com o token atual no WebhookVerifier, permitindo trocar a senha do webhook no Asaas sem perder eventos durante a transição.
  - [`WithWebhookMaxBodyBytes`](#withwebhookmaxbodybytes): Altera o tamanho máximo aceito para o corpo JSON de um webhook recebido (o padrão é 1 MiB em DefaultMaxWebhookBodyBytes).
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyAuth`](#apikeyauth): Cria um autenticador que envia a chave da conta no cabeçalho access_token exigido pelo Asaas.
  - [`DateFromTime`](#datefromtime): Extrai apenas ano, mês e dia de um time.Time mantendo o fuso horário que o próprio time.Time já carrega.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Retorna a política padrão de retentativas do SDK: até 3 tentativas no total para leituras (GET), com espera exponencial entre 200 ms e 5 s.
  - [`FilenameFromHeader`](#filenamefromheader): Extrai o nome de arquivo do cabeçalho HTTP Content-Disposition (inclusive filename* RFC 5987) e valida segurança com ValidateFilename.
  - [`NewClient`](#newclient): Cria um novo cliente HTTP pronto para chamar a API do Asaas, pronto para uso concorrente entre goroutines.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente lendo automaticamente as variáveis de ambiente ASAAS_API_KEY, ASAAS_ENVIRONMENT, ASAAS_BASE_URL, ASAAS_TIMEOUT e ASAAS_USER_AGENT. Opções passadas em opts têm prioridade sobre o ambiente.
  - [`NewDate`](#newdate): Cria uma data de calendário (sem hora nem fuso) validando se o dia existe de verdade no calendário (rejeita 30 de fevereiro, por exemplo).
  - [`NewMoney`](#newmoney): Cria um valor monetário exato a partir da quantidade de centavos (ou menor unidade da moeda), sem usar ponto flutuante.
  - [`NewSecret`](#newsecret): Envolve uma credencial sensível (como chave da API ou token de webhook) em um tipo que sempre aparece mascarado em logs, fmt e JSON.
  - [`NoRetry`](#noretry): Retorna uma política que executa apenas 1 tentativa e desliga qualquer retentativa automática.
  - [`ParseDate`](#parsedate): Lê uma data no formato estrito AAAA-MM-DD. Texto vazio retorna ErrEmptyDate; qualquer outro formato ou dia inexistente retorna ErrInvalidDate.
  - [`ParseDateQuery`](#parsedatequery): Lê uma data recebida em parâmetro de URL. Texto vazio devolve a data zero sem erro (parâmetro ausente); texto preenchido exige formato AAAA-MM-DD.
  - [`ParseDecimal`](#parsedecimal): Converte texto decimal exato (para percentuais e taxas com mais de duas casas) sem usar ponto flutuante, preservando o texto exato.
  - [`ParseEnvironment`](#parseenvironment): Converte o texto "production" ou "sandbox" (sem diferenciar maiúsculas e minúsculas) em um valor Environment válido.
  - [`ParseMoney`](#parsemoney): Converte texto decimal exato (como "129.90") em Money sem usar float. Se houver mais casas decimais que a moeda permite com dígitos diferentes de zero, retorna ErrTooManyDecimals em vez de arredondar silenciosamente.
  - [`Today`](#today): Retorna a data de hoje no fuso horário informado. Se loc for nil, usa UTC em vez de depender do fuso da máquina.
  - [`UploadFileFromBytes`](#uploadfilefrombytes): Prepara um arquivo em memória a partir de um slice de bytes para envio multipart.
  - [`UploadFileFromPath`](#uploadfilefrompath): Prepara um arquivo local do disco para envio multipart, conferindo se existe, não é diretório e medindo o tamanho exato.
  - [`UploadFileFromReader`](#uploadfilefromreader): Prepara um arquivo de uso único a partir de qualquer io.Reader. Passe size menor que 0 quando o tamanho total não for conhecido.
  - [`ValidateFilename`](#validatefilename): Confere se um nome de arquivo é seguro para salvar em disco: sem ponto inicial, sem "../", sem separadores de pasta, sem caracteres de controle e sem nomes reservados do Windows.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithApplicationName

Define o User-Agent como "<nome> asaas-go/<Versão>", identificando a sua aplicação conforme exigido pelo Asaas e mantendo a versão do SDK.

**Quando usar:** Em toda conta criada a partir de 13/06/2024, para identificar sua aplicação no User-Agent mantendo a versão do SDK.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithApplicationName(name string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome da sua aplicação ou sistema (por exemplo, "MinhaLoja/1.0"). |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithApplicationName("MinhaLoja/1.0")
fmt.Println(opt != nil)
```

### WithAuth

Define o autenticador que adiciona a chave da API em cada requisição enviada ao Asaas.

**Quando usar:** Ao criar o cliente com NewClient, para informar como as requisições são autenticadas.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Autenticador criado com APIKeyAuth ou implementação própria da interface Authenticator. |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_exemplo")))
fmt.Println(opt != nil)
```

### WithBaseURL

Substitui o endereço base da API do Asaas. Aceita apenas HTTPS, exceto em endereços locais de teste (localhost, 127.0.0.0/8 ou ::1), onde HTTP é permitido.

**Quando usar:** Em testes com servidor local (httptest) ou proxy interno, para sobrescrever o endereço padrão do Asaas.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | Endereço base completo da API (por exemplo, "https://api-sandbox.asaas.com"). |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithBaseURL("http://127.0.0.1:8080")
fmt.Println(opt != nil)
```

### WithEnvironment

Escolhe se o cliente conversa com o ambiente de produção (Production, padrão) ou de testes (Sandbox). Se WithBaseURL também for informado, o endereço manual prevalece.

**Quando usar:** Para apontar o cliente para Sandbox durante testes ou Production na operação real.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithEnvironment(env Environment) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `env` | `Environment` | Sim | Ambiente desejado: Production (conta real) ou Sandbox (ambiente de testes). |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithEnvironment(asaas.Sandbox)
fmt.Println(opt != nil)
```

### WithHTTPClient

Define um http.Client próprio como base para as chamadas. O SDK faz uma cópia interna e nunca altera o cliente original passado por você; para prazo limite, use WithTimeout.

**Quando usar:** Quando sua aplicação já usa um http.Transport customizado (proxy, TLS próprio ou telemetria).

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP base que fornece Transport e Jar de cookies. |

**Retorno:** `Option`. Retorna uma Option que copia o http.Client sem alterar o original.

**Exemplo:**

```go
opt := asaas.WithHTTPClient(&http.Client{Transport: http.DefaultTransport})
fmt.Println(opt != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP fixo enviado em todas as requisições. Recusa cabeçalhos reservados (access_token, Authorization, Host e Content-Length).

**Quando usar:** Quando precisar incluir um cabeçalho HTTP estático extra (como identificador de rastreio) em todas as chamadas.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP. |
| `value` | `string` | Sim | Valor do cabeçalho HTTP. |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithHeader("X-Trace-Source", "faturamento")
fmt.Println(opt != nil)
```

### WithLogger

Configura um slog.Logger que recebe resumos em nível Debug das requisições, sem gravar cabeçalhos, corpos nem parâmetros de consulta sensíveis.

**Quando usar:** Quando quiser registrar logs estruturados em nível Debug das chamadas HTTP sem vazar cabeçalhos nem corpos.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Logger estruturado da biblioteca padrão Go (log/slog). |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithLogger(slog.Default())
fmt.Println(opt != nil)
```

### WithMaxConcurrentGETs

Limita quantas requisições GET podem rodar ao mesmo tempo neste cliente. O Asaas limita cada conta a 50 GETs simultâneos (DefaultMaxConcurrentGETs); passe um número positivo para controlar no lado do cliente.

**Quando usar:** Quando sua aplicação dispara muitas consultas GET em paralelo e você quer respeitar o teto de 50 GETs simultâneos do Asaas.

**Rota da API:** Opção local de controle de concorrência; não faz chamada HTTP.

```go
func WithMaxConcurrentGETs(limit int) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `limit` | `int` | Sim | Quantidade máxima de requisições GET simultâneas. |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs)
fmt.Println(opt != nil)
```

### WithMaxResponseBytes

Limita a quantidade máxima de bytes lidos do corpo de cada resposta HTTP antes de interromper com ErrResponseTooLarge.

**Quando usar:** Para proteger a memória da aplicação limitando o tamanho máximo aceito por resposta JSON da API.

**Rota da API:** Opção local de limite de leitura; não faz chamada HTTP.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite positivo de bytes aceitos por resposta. |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithMaxResponseBytes(4 << 20)
fmt.Println(opt != nil)
```

### WithRetry

Configura a política de retentativas automáticas para falhas temporárias apenas em leituras seguras (GET, HEAD e OPTIONS). Operações de escrita nunca são repetidas automaticamente.

**Quando usar:** Para personalizar quantas tentativas ou quanto tempo esperar em falhas temporárias de leituras GET.

**Rota da API:** Opção local de configuração de retentativa; não faz chamada HTTP.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total máximo de tentativas (1 desliga retentativas). |
| `policy.MinDelay` | `time.Duration` | Não | Espera mínima antes da primeira retentativa. |
| `policy.MaxDelay` | `time.Duration` | Não | Espera máxima entre tentativas. |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithRetry(asaas.NoRetry())
fmt.Println(opt != nil)
```

### WithTimeout

Define o tempo máximo de espera por tentativa HTTP, cobrindo o envio da requisição e a leitura da resposta.

**Quando usar:** Para definir o prazo máximo de cada tentativa HTTP conforme o SLA da sua aplicação.

**Rota da API:** Opção local de timeout; não faz chamada HTTP.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva de espera por tentativa (por exemplo, 15 * time.Second). |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithTimeout(15 * time.Second)
fmt.Println(opt != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão ("asaas-go/<Versão>"). Contas Asaas criadas a partir de 13/06/2024 exigem um User-Agent identificado.

**Quando usar:** Quando precisar definir o texto exato do cabeçalho User-Agent sem acrescentar o sufixo do SDK.

**Rota da API:** Opção local de configuração do cliente; não faz chamada HTTP.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto do cabeçalho User-Agent a enviar em todas as requisições. |

**Retorno:** `Option`. Retorna uma Option para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := asaas.WithUserAgent("MinhaIntegracao/2.0")
fmt.Println(opt != nil)
```

## Webhooks

### NewWebhookVerifier

Cria um verificador de webhooks do Asaas que confere o cabeçalho asaas-access-token em tempo constante e decodifica o JSON respeitando o limite de tamanho.

**Quando usar:** Ao montar o endpoint HTTP que recebe webhooks do Asaas, para validar o cabeçalho asaas-access-token com segurança.

**Rota da API:** Construtor local de verificador de webhooks; não faz chamada HTTP.

```go
func NewWebhookVerifier(current Secret, opts ...WebhookOption) (*WebhookVerifier, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `current` | `Secret` | Sim | Token atual configurado no painel ou API de webhooks do Asaas, protegido em um Secret. |
| `opts` | `...WebhookOption` | Não | Opções como WithPreviousWebhookToken (para rotação sem parada) e WithWebhookMaxBodyBytes. |

**Retorno:** `(*WebhookVerifier, error)`. Retorna o WebhookVerifier pronto para uso concorrente ou erro se o token estiver vazio.

**Erros para tratar:**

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
verificador, err := asaas.NewWebhookVerifier(asaas.NewSecret("whsec_exemplo"))
if err != nil {
	return err
}
fmt.Println(verificador != nil)
```

### WithPreviousWebhookToken

Adiciona um token anterior aceito junto com o token atual no WebhookVerifier, permitindo trocar a senha do webhook no Asaas sem perder eventos durante a transição.

**Quando usar:** Durante a troca (rotação) do token de webhook no painel do Asaas, para aceitar o token antigo e o novo sem downtime.

**Rota da API:** Opção local do verificador de webhooks; não faz chamada HTTP.

```go
func WithPreviousWebhookToken(previous Secret) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `previous` | `Secret` | Sim | Token antigo protegido em um Secret. |

**Retorno:** `WebhookOption`. Retorna uma WebhookOption para passar em NewWebhookVerifier.

**Exemplo:**

```go
opt := asaas.WithPreviousWebhookToken(asaas.NewSecret("whsec_antigo"))
fmt.Println(opt != nil)
```

### WithWebhookMaxBodyBytes

Altera o tamanho máximo aceito para o corpo JSON de um webhook recebido (o padrão é 1 MiB em DefaultMaxWebhookBodyBytes).

**Quando usar:** Para aumentar ou reduzir o limite padrão de 1 MiB aceito no corpo JSON dos webhooks recebidos.

**Rota da API:** Opção local do verificador de webhooks; não faz chamada HTTP.

```go
func WithWebhookMaxBodyBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite positivo de bytes para o payload do webhook. |

**Retorno:** `WebhookOption`. Retorna uma WebhookOption para passar em NewWebhookVerifier.

**Exemplo:**

```go
opt := asaas.WithWebhookMaxBodyBytes(2 << 20)
fmt.Println(opt != nil)
```

## Funções auxiliares

### APIKeyAuth

Cria um autenticador que envia a chave da conta no cabeçalho access_token exigido pelo Asaas.

**Quando usar:** Ao criar o cliente com NewClient, para enviar sua chave da API no cabeçalho access_token.

**Rota da API:** Construtor local de autenticação; não faz chamada HTTP.

```go
func APIKeyAuth(key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave da API protegida em um Secret (criado com NewSecret). |

**Retorno:** `Authenticator`. Retorna um autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_exemplo"))
client, err := asaas.NewClient(asaas.WithEnvironment(asaas.Sandbox), asaas.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### DateFromTime

Extrai apenas ano, mês e dia de um time.Time mantendo o fuso horário que o próprio time.Time já carrega.

**Quando usar:** Quando você já tem um time.Time no fuso desejado e precisa converter para asaas.Date sem hora.

**Rota da API:** Conversão local de data; não faz chamada HTTP.

```go
func DateFromTime(t time.Time) Date
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `t` | `time.Time` | Sim | Instante de tempo de onde a data será extraída. |

**Retorno:** `Date`. Retorna a data de calendário (AAAA-MM-DD) correspondente ao instante informado.

**Exemplo:**

```go
loc, _ := time.LoadLocation("America/Sao_Paulo")
d := asaas.DateFromTime(time.Date(2027, 2, 10, 15, 0, 0, 0, loc))
fmt.Println(d.String())
```

### DefaultRetryPolicy

Retorna a política padrão de retentativas do SDK: até 3 tentativas no total para leituras (GET), com espera exponencial entre 200 ms e 5 s.

**Quando usar:** Quando quiser partir da política padrão do SDK (até 3 tentativas em GET) ou ajustá-la antes de passar em WithRetry.

**Rota da API:** Configuração local de retentativa; não faz chamada HTTP.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Retorna uma RetryPolicy com até 3 tentativas e espera exponencial entre 200 ms e 5 s.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total máximo de tentativas (1 desliga retentativas). |
| `MinDelay` | `time.Duration` | Espera mínima antes da primeira retentativa. |
| `MaxDelay` | `time.Duration` | Espera máxima entre tentativas. |

**Exemplo:**

```go
policy := asaas.DefaultRetryPolicy()
fmt.Println(policy.MaxAttempts, policy.MinDelay)
```

### FilenameFromHeader

Extrai o nome de arquivo do cabeçalho HTTP Content-Disposition (inclusive filename* RFC 5987) e valida segurança com ValidateFilename.

**Quando usar:** Ao processar uma resposta HTTP de download para extrair e validar o nome de arquivo de Content-Disposition.

**Rota da API:** Utilitário local de cabeçalho HTTP; não faz chamada HTTP.

```go
func FilenameFromHeader(h http.Header) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `h` | `http.Header` | Sim | Cabeçalhos HTTP da resposta de download. |

**Retorno:** `(string, error)`. Retorna o nome de arquivo validado ou ErrUnsafeFilename se o nome for inseguro.

**Erros para tratar:**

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
h := http.Header{"Content-Disposition": []string{"attachment; filename=carne.pdf"}}
nome, err := asaas.FilenameFromHeader(h)
if err != nil {
	return err
}
fmt.Println(nome)
```

### NewClient

Cria um novo cliente HTTP pronto para chamar a API do Asaas, pronto para uso concorrente entre goroutines.

**Quando usar:** Na inicialização da sua aplicação Go, para montar um único cliente Asaas reutilizado por todas as goroutines.

**Rota da API:** Construtor local do cliente HTTP; não faz chamada HTTP.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista de opções de configuração (como WithAuth, WithEnvironment e WithTimeout). |

**Retorno:** `(*Client, error)`. Retorna o cliente configurado ou erro de validação (como ErrEnvironmentMismatch).

**Erros para tratar:**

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
client, err := asaas.NewClient(
	asaas.WithEnvironment(asaas.Sandbox),
	asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_exemplo"))),
	asaas.WithApplicationName("MinhaLoja/1.0"),
)
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### NewClientFromEnv

Cria um cliente lendo automaticamente as variáveis de ambiente ASAAS_API_KEY, ASAAS_ENVIRONMENT, ASAAS_BASE_URL, ASAAS_TIMEOUT e ASAAS_USER_AGENT. Opções passadas em opts têm prioridade sobre o ambiente.

**Quando usar:** Quando a aplicação recebe credenciais e ambiente por variáveis de ambiente (ASAAS_API_KEY, ASAAS_ENVIRONMENT).

**Rota da API:** Construtor local a partir do ambiente; não faz chamada HTTP.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções adicionais que sobrescrevem as variáveis de ambiente quando informadas. |

**Retorno:** `(*Client, error)`. Retorna o cliente configurado ou ErrMissingCredentials se nenhuma chave foi fornecida.

**Erros para tratar:**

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
client, err := asaas.NewClientFromEnv(asaas.WithApplicationName("MinhaLoja/1.0"))
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### NewDate

Cria uma data de calendário (sem hora nem fuso) validando se o dia existe de verdade no calendário (rejeita 30 de fevereiro, por exemplo).

**Quando usar:** Quando você tem ano, mês e dia separados e quer garantir que a data existe no calendário antes de enviar à API.

**Rota da API:** Construtor local de data; não faz chamada HTTP.

```go
func NewDate(year int, month time.Month, day int) (Date, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `year` | `int` | Sim | Ano com quatro dígitos (por exemplo, 2027). |
| `month` | `time.Month` | Sim | Mês do ano (time.January a time.December). |
| `day` | `int` | Sim | Dia do mês (1 a 31, conforme o mês e ano). |

**Retorno:** `(Date, error)`. Retorna a Date válida ou ErrInvalidDate para datas impossíveis como 30 de fevereiro.

**Erros para tratar:**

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
venc, err := asaas.NewDate(2027, time.February, 10)
if err != nil {
	return err
}
fmt.Println(venc.String())
```

### NewMoney

Cria um valor monetário exato a partir da quantidade de centavos (ou menor unidade da moeda), sem usar ponto flutuante.

**Quando usar:** Quando seu sistema já trabalha em centavos inteiros (int64) e precisa criar um valor monetário exato.

**Rota da API:** Construtor local de valor monetário; não faz chamada HTTP.

```go
func NewMoney(minor int64, currency Currency) (Money, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `minor` | `int64` | Sim | Quantidade inteira na menor unidade da moeda (por exemplo, 12990 para R$ 129,90). |
| `currency` | `Currency` | Sim | Código da moeda suportada (por exemplo, BRL). |

**Retorno:** `(Money, error)`. Retorna o valor Money ou ErrUnknownCurrency se a moeda não for suportada.

**Erros para tratar:**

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
valor, err := asaas.NewMoney(12990, asaas.BRL)
if err != nil {
	return err
}
fmt.Println(valor.String())
```

### NewSecret

Envolve uma credencial sensível (como chave da API ou token de webhook) em um tipo que sempre aparece mascarado em logs, fmt e JSON.

**Quando usar:** Ao carregar uma chave da API ou token de webhook em memória, para evitar vazamento acidental em logs.

**Rota da API:** Construtor local de segredo; não faz chamada HTTP.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto secreto original. |

**Retorno:** `Secret`. Retorna o valor envolvido no tipo protegido Secret.

**Exemplo:**

```go
chave := asaas.NewSecret("$aact_hmlg_exemplo")
fmt.Println(chave.String())
```

### NoRetry

Retorna uma política que executa apenas 1 tentativa e desliga qualquer retentativa automática.

**Quando usar:** Quando quiser desligar qualquer retentativa automática, inclusive em leituras GET, como em testes ou prazos curtos.

**Rota da API:** Configuração local de retentativa; não faz chamada HTTP.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Retorna uma RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total máximo de tentativas (1 desliga retentativas). |
| `MinDelay` | `time.Duration` | Espera mínima antes da primeira retentativa. |
| `MaxDelay` | `time.Duration` | Espera máxima entre tentativas. |

**Exemplo:**

```go
policy := asaas.NoRetry()
fmt.Println(policy.MaxAttempts)
```

### ParseDate

Lê uma data no formato estrito AAAA-MM-DD. Texto vazio retorna ErrEmptyDate; qualquer outro formato ou dia inexistente retorna ErrInvalidDate.

**Quando usar:** Ao ler uma data de vencimento ou pagamento vinda de formulário, banco ou JSON no formato AAAA-MM-DD.

**Rota da API:** Conversão local de texto para data; não faz chamada HTTP.

```go
func ParseDate(text string) (Date, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `text` | `string` | Sim | Data em texto no formato AAAA-MM-DD (por exemplo, "2027-02-10"). |

**Retorno:** `(Date, error)`. Retorna a Date válida, ErrEmptyDate se vazia ou ErrInvalidDate se malformada.

**Erros para tratar:**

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
d, err := asaas.ParseDate("2027-02-10")
if err != nil {
	return err
}
fmt.Println(d.Year(), d.Month(), d.Day())
```

### ParseDateQuery

Lê uma data recebida em parâmetro de URL. Texto vazio devolve a data zero sem erro (parâmetro ausente); texto preenchido exige formato AAAA-MM-DD.

**Quando usar:** Ao interpretar um filtro de data opcional vindo de query string HTTP, onde vazio significa filtro ausente.

**Rota da API:** Conversão local de parâmetro de consulta; não faz chamada HTTP.

```go
func ParseDateQuery(text string) (Date, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `text` | `string` | Sim | Texto do parâmetro de consulta HTTP. |

**Retorno:** `(Date, error)`. Retorna a Date zero sem erro quando vazia, a Date válida ou ErrInvalidDate.

**Erros para tratar:**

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
d, err := asaas.ParseDateQuery("2027-02-10")
if err != nil {
	return err
}
fmt.Println(d.IsValid())
```

### ParseDecimal

Converte texto decimal exato (para percentuais e taxas com mais de duas casas) sem usar ponto flutuante, preservando o texto exato.

**Quando usar:** Ao configurar taxas, juros ou alíquotas de imposto com mais de duas casas decimais sem perder precisão.

**Rota da API:** Conversão local de texto decimal; não faz chamada HTTP.

```go
func ParseDecimal(text string) (Decimal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `text` | `string` | Sim | Número decimal em texto (por exemplo, "2.500" ou "0.99"). |

**Retorno:** `(Decimal, error)`. Retorna o Decimal exato ou ErrInvalidDecimal se o texto não for numérico.

**Erros para tratar:**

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
taxa, err := asaas.ParseDecimal("2.500")
if err != nil {
	return err
}
fmt.Println(taxa.String())
```

### ParseEnvironment

Converte o texto "production" ou "sandbox" (sem diferenciar maiúsculas e minúsculas) em um valor Environment válido.

**Quando usar:** Ao converter uma configuração textual ("production" ou "sandbox") vinda de arquivo ou CLI em Environment.

**Rota da API:** Conversão local de ambiente; não faz chamada HTTP.

```go
func ParseEnvironment(raw string) (Environment, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `raw` | `string` | Sim | Texto do ambiente desejado ("production" ou "sandbox"). |

**Retorno:** `(Environment, error)`. Retorna Production ou Sandbox, ou erro listando os valores aceitos.

**Erros para tratar:**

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
env, err := asaas.ParseEnvironment("sandbox")
if err != nil {
	return err
}
fmt.Println(env.BaseURL())
```

### ParseMoney

Converte texto decimal exato (como "129.90") em Money sem usar float. Se houver mais casas decimais que a moeda permite com dígitos diferentes de zero, retorna ErrTooManyDecimals em vez de arredondar silenciosamente.

**Quando usar:** Ao converter um valor em texto ("150.00") digitado pelo usuário ou lido de arquivo para Money exato.

**Rota da API:** Conversão local de valor monetário; não faz chamada HTTP.

```go
func ParseMoney(text string, currency Currency) (Money, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `text` | `string` | Sim | Valor decimal em texto usando ponto (por exemplo, "129.90" ou "-0.01"). |
| `currency` | `Currency` | Sim | Moeda do valor (por exemplo, BRL). |

**Retorno:** `(Money, error)`. Retorna o Money correspondente ou erro (ErrInvalidAmount, ErrTooManyDecimals, ErrOverflow ou ErrUnknownCurrency).

**Erros para tratar:**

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
valor, err := asaas.ParseMoney("150.00", asaas.BRL)
if err != nil {
	return err
}
fmt.Println(valor.Minor(), valor.Currency())
```

### Today

Retorna a data de hoje no fuso horário informado. Se loc for nil, usa UTC em vez de depender do fuso da máquina.

**Quando usar:** Quando precisar da data de hoje em um fuso explícito (como America/Sao_Paulo) sem depender do relógio do servidor.

**Rota da API:** Leitura local de calendário; não faz chamada HTTP.

```go
func Today(loc *time.Location) Date
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `loc` | `*time.Location` | Não | Fuso horário desejado (por exemplo, America/Sao_Paulo). |

**Retorno:** `Date`. Retorna a Date atual no fuso informado (ou UTC se loc for nil).

**Exemplo:**

```go
loc, _ := time.LoadLocation("America/Sao_Paulo")
hoje := asaas.Today(loc)
fmt.Println(hoje.String())
```

### UploadFileFromBytes

Prepara um arquivo em memória a partir de um slice de bytes para envio multipart.

**Quando usar:** Quando o documento ou imagem a enviar já está carregado em memória como []byte.

**Rota da API:** Preparação local de arquivo em memória; não faz chamada HTTP.

```go
func UploadFileFromBytes(fileName string, data []byte) UploadFile
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `fileName` | `string` | Sim | Nome do arquivo enviado ao servidor (por exemplo, "contrato.pdf"). |
| `data` | `[]byte` | Sim | Conteúdo binário do arquivo (uma cópia interna é guardada). |

**Retorno:** `UploadFile`. Retorna um UploadFile pronto para envio multipart.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FieldName` | `string` | Nome do campo de formulário multipart. |
| `FileName` | `string` | Nome do arquivo enviado ao servidor. |
| `ContentType` | `string` | Tipo MIME do arquivo (detectado automaticamente quando vazio). |
| `Size` | `int64` | Tamanho exato em bytes (-1 quando desconhecido). |
| `Open` | `func() (io.ReadCloser, error)` | Função que abre o arquivo sob demanda para leitura. |
| `Reader` | `io.Reader` | Leitor direto de uso único com o conteúdo do arquivo. |

**Exemplo:**

```go
arq := asaas.UploadFileFromBytes("contrato.pdf", []byte("%PDF-1.4"))
fmt.Println(arq.FileName, arq.Size)
```

### UploadFileFromPath

Prepara um arquivo local do disco para envio multipart, conferindo se existe, não é diretório e medindo o tamanho exato.

**Quando usar:** Quando o arquivo a anexar (contrato, nota, imagem ou certificado) está salvo no disco local.

**Rota da API:** Leitura local de metadados de arquivo; não faz chamada HTTP.

```go
func UploadFileFromPath(path string) (UploadFile, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Caminho do arquivo no disco local. |

**Retorno:** `(UploadFile, error)`. Retorna um UploadFile com o tamanho medido ou erro se o arquivo não existir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FieldName` | `string` | Nome do campo de formulário multipart. |
| `FileName` | `string` | Nome do arquivo enviado ao servidor. |
| `ContentType` | `string` | Tipo MIME do arquivo (detectado automaticamente quando vazio). |
| `Size` | `int64` | Tamanho exato em bytes (-1 quando desconhecido). |
| `Open` | `func() (io.ReadCloser, error)` | Função que abre o arquivo sob demanda para leitura. |
| `Reader` | `io.Reader` | Leitor direto de uso único com o conteúdo do arquivo. |

**Erros para tratar:**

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
arq, err := asaas.UploadFileFromPath("comprovante.pdf")
if err != nil {
	return err
}
fmt.Println(arq.FileName, arq.Size)
```

### UploadFileFromReader

Prepara um arquivo de uso único a partir de qualquer io.Reader. Passe size menor que 0 quando o tamanho total não for conhecido.

**Quando usar:** Quando o arquivo vem de um fluxo io.Reader (como S3, R2 ou upload HTTP) e você quer enviar em streaming.

**Rota da API:** Preparação local de stream para upload; não faz chamada HTTP.

```go
func UploadFileFromReader(fileName string, r io.Reader, size int64) UploadFile
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `fileName` | `string` | Sim | Nome do arquivo enviado ao servidor. |
| `r` | `io.Reader` | Sim | Fluxo de leitura (io.Reader) com os bytes do arquivo. |
| `size` | `int64` | Sim | Tamanho exato em bytes, ou -1 se desconhecido. |

**Retorno:** `UploadFile`. Retorna um UploadFile de uso único pronto para envio multipart.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FieldName` | `string` | Nome do campo de formulário multipart. |
| `FileName` | `string` | Nome do arquivo enviado ao servidor. |
| `ContentType` | `string` | Tipo MIME do arquivo (detectado automaticamente quando vazio). |
| `Size` | `int64` | Tamanho exato em bytes (-1 quando desconhecido). |
| `Open` | `func() (io.ReadCloser, error)` | Função que abre o arquivo sob demanda para leitura. |
| `Reader` | `io.Reader` | Leitor direto de uso único com o conteúdo do arquivo. |

**Exemplo:**

```go
leitor := bytes.NewReader([]byte("conteudo"))
arq := asaas.UploadFileFromReader("recibo.pdf", leitor, int64(leitor.Len()))
fmt.Println(arq.FileName)
```

### ValidateFilename

Confere se um nome de arquivo é seguro para salvar em disco: sem ponto inicial, sem "../", sem separadores de pasta, sem caracteres de controle e sem nomes reservados do Windows.

**Quando usar:** Antes de gravar em disco um nome de arquivo recebido de fora, para bloquear path traversal e nomes reservados.

**Rota da API:** Validação local de nome de arquivo; não faz chamada HTTP.

```go
func ValidateFilename(name string) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome de arquivo a validar. |

**Retorno:** `(string, error)`. Retorna o nome seguro validado ou ErrUnsafeFilename.

**Erros para tratar:**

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
nome, err := asaas.ValidateFilename("carne-2027.pdf")
if err != nil {
	return err
}
fmt.Println(nome)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `AccessTokenHeader` | `"access_token"` | Nome do cabeçalho HTTP ("access_token") usado pelo Asaas para receber a chave da API. |
| `DefaultDownloadMaxBytes` | `-` | Tamanho máximo padrão (50 MiB) aceito ao baixar arquivos quando DownloadOptions.MaxBytes não é definido. |
| `DefaultMaxConcurrentGETs` | `50` | Limite documentado pelo Asaas de 50 requisições GET simultâneas por conta. |
| `DefaultMaxPages` | `10000` | Teto padrão de segurança (10.000 páginas) para iteradores automáticos quando ListOptions.MaxPages é zero. |
| `DefaultMaxWebhookBodyBytes` | `-` | Tamanho máximo padrão (1 MiB) aceito pelo WebhookVerifier ao ler um payload de webhook. |
| `MaxListLimit` | `100` | Quantidade máxima de itens por página (100) aceita nos endpoints de listagem do Asaas. |
| `WebhookTokenHeader` | `"asaas-access-token"` | Nome do cabeçalho HTTP ("asaas-access-token") enviado pelo Asaas para autenticar webhooks. |

### AnticipationStatus

Situação do ciclo de vida de uma antecipação de recebíveis.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `AnticipationStatusCancelled` | `CANCELLED` | Antecipação cancelada. |
| `AnticipationStatusCredited` | `CREDITED` | Valor antecipado creditado na conta. |
| `AnticipationStatusDebited` | `DEBITED` | Antecipação liquidada e debitada quando a cobrança original venceu. |
| `AnticipationStatusDenied` | `DENIED` | Pedido de antecipação negado. |
| `AnticipationStatusOverdue` | `OVERDUE` | Cobrança antecipada venceu sem pagamento. |
| `AnticipationStatusPending` | `PENDING` | Pedido de antecipação em análise. |
| `AnticipationStatusScheduled` | `SCHEDULED` | Antecipação agendada. |

### BankAccountType

Tipo de conta bancária para transferências via TED ou dados bancários.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `BankAccountTypeChecking` | `CONTA_CORRENTE` | Conta corrente. |
| `BankAccountTypeSavings` | `CONTA_POUPANCA` | Conta poupança. |

### BillStatus

Situação do pagamento de um boleto ou conta de consumo.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `BillStatusAwaitingCheckoutRiskAnalysisRequest` | `AWAITING_CHECKOUT_RISK_ANALYSIS_REQUEST` | Aguardando análise de risco antes da liberação. |
| `BillStatusBankProcessing` | `BANK_PROCESSING` | Pagamento enviado ao banco para compensação. |
| `BillStatusCancelled` | `CANCELLED` | Pagamento cancelado antes da liquidação. |
| `BillStatusFailed` | `FAILED` | Falha ao pagar a conta. |
| `BillStatusPaid` | `PAID` | Boleto ou conta quitado com sucesso. |
| `BillStatusPending` | `PENDING` | Pagamento criado e aguardando processamento. |
| `BillStatusRefunded` | `REFUNDED` | Valor do pagamento estornado de volta à conta. |

### BillingType

Meio de pagamento aceito em uma cobrança, assinatura ou parcelamento.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `BillingTypeAsaasMoney` | `ASAAS_MONEY` | Pagamento usando saldo da conta Asaas Money. |
| `BillingTypeBoleto` | `BOLETO` | Pagamento por boleto bancário (também pode exibir Pix no boleto, conforme a conta). |
| `BillingTypeCreditCard` | `CREDIT_CARD` | Pagamento com cartão de crédito. |
| `BillingTypeDebitCard` | `DEBIT_CARD` | Pagamento com cartão de débito. |
| `BillingTypeDeposit` | `DEPOSIT` | Depósito bancário. |
| `BillingTypePix` | `PIX` | Pagamento instantâneo via Pix. |
| `BillingTypeTransfer` | `TRANSFER` | Transferência bancária. |
| `BillingTypeUndefined` | `UNDEFINED` | Deixa o cliente escolher como pagar (boleto, Pix ou cartão) na fatura. |
| `BillingTypeVoucherCard` | `VOUCHER_CARD` | Pagamento com cartão de benefícios ou voucher. |

### CardTransactionType

Tipo de transação de cartão ao pagar uma cobrança via PayWithCard.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `CardTransactionTypeCredit` | `CREDIT` | Pagamento no cartão de crédito. |
| `CardTransactionTypeVoucher` | `VOUCHER` | Pagamento no cartão de benefícios ou voucher. |

### ChargeType

Tipo de cobrança gerado por um link de pagamento ou checkout.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ChargeTypeDetached` | `DETACHED` | Gera uma cobrança avulsa de valor único. |
| `ChargeTypeInstallment` | `INSTALLMENT` | Gera um parcelamento em múltiplas parcelas. |
| `ChargeTypeRecurrent` | `RECURRENT` | Gera uma assinatura recorrente periódica. |

### ChargebackDisputeStatus

Situação dos documentos enviados na disputa de chargeback.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ChargebackDisputeStatusAccepted` | `ACCEPTED` | Defesa aceita na análise da disputa. |
| `ChargebackDisputeStatusRejected` | `REJECTED` | Defesa recusada na análise da disputa. |
| `ChargebackDisputeStatusRequested` | `REQUESTED` | Documentos de defesa enviados e aguardando análise. |

### ChargebackStatus

Situação geral de uma contestação (chargeback).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ChargebackStatusDisputeLost` | `DISPUTE_LOST` | Disputa encerrada com perda do valor. |
| `ChargebackStatusDone` | `DONE` | Processo de contestação finalizado. |
| `ChargebackStatusInDispute` | `IN_DISPUTE` | Disputa em andamento com defesa enviada. |
| `ChargebackStatusRequested` | `REQUESTED` | Contestação aberta recentemente pelo banco do cartão. |
| `ChargebackStatusReversed` | `REVERSED` | Contestação revertida a favor do vendedor. |

### CheckoutStatus

Situação atual de uma sessão de checkout hospedado.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `CheckoutStatusActive` | `ACTIVE` | Sessão aberta e disponível para o cliente pagar. |
| `CheckoutStatusCanceled` | `CANCELED` | Sessão cancelada antes do pagamento. |
| `CheckoutStatusExpired` | `EXPIRED` | Sessão expirou sem conclusão do pagamento. |
| `CheckoutStatusPaid` | `PAID` | Sessão concluída e paga pelo cliente. |

### CreditCardBrand

Bandeira do cartão de crédito identificada pelo Asaas.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `CreditCardBrandAmex` | `AMEX` | Cartão de bandeira American Express. |
| `CreditCardBrandBanescard` | `BANESCARD` | Cartão de bandeira Banescard. |
| `CreditCardBrandCabal` | `CABAL` | Cartão de bandeira Cabal. |
| `CreditCardBrandCredsystem` | `CREDSYSTEM` | Cartão de bandeira Credsystem. |
| `CreditCardBrandCredz` | `CREDZ` | Cartão de bandeira Credz. |
| `CreditCardBrandDiners` | `DINERS` | Cartão de bandeira Diners Club. |
| `CreditCardBrandDiscover` | `DISCOVER` | Cartão de bandeira Discover. |
| `CreditCardBrandElo` | `ELO` | Cartão de bandeira Elo. |
| `CreditCardBrandJCB` | `JCB` | Cartão de bandeira JCB. |
| `CreditCardBrandMastercard` | `MASTERCARD` | Cartão de bandeira Mastercard. |
| `CreditCardBrandSorocred` | `SOROCRED` | Cartão de bandeira Sorocred. |
| `CreditCardBrandUnknown` | `UNKNOWN` | Bandeira não identificada. |
| `CreditCardBrandVisa` | `VISA` | Cartão de bandeira Visa. |

### Currency

Código ISO 4217 da moeda usada pelo tipo Money.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `BHD` | `BHD` | Dinar do Bahrein, com 3 casas decimais. |
| `BRL` | `BRL` | Moeda padrão adotada ao decodificar valores numéricos sem moeda explícita (BRL). |
| `CHF` | `CHF` | Franco suíço, com 2 casas decimais. |
| `DefaultCurrency` | `DefaultCurrency` | Moeda padrão adotada ao decodificar valores numéricos sem moeda explícita (BRL). |
| `EUR` | `EUR` | Euro, com 2 casas decimais. |
| `GBP` | `GBP` | Libra esterlina, com 2 casas decimais. |
| `JPY` | `JPY` | Iene japonês, sem casas decimais (0 casas). |
| `KRW` | `KRW` | Won sul-coreano, sem casas decimais (0 casas). |
| `KWD` | `KWD` | Dinar kuwaitiano, com 3 casas decimais. |
| `OMR` | `OMR` | Rial omanense, com 3 casas decimais. |
| `USD` | `USD` | Dólar americano, com 2 casas decimais. |

### DiscountType

Forma de cálculo do desconto na cobrança.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DiscountTypeFixed` | `FIXED` | Desconto em valor fixo em reais. |
| `DiscountTypePercentage` | `PERCENTAGE` | Desconto em percentual sobre o valor da cobrança. |

### Environment

Tipo de texto que identifica o ambiente do Asaas (Production ou Sandbox).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `Production` | `production` | Ambiente oficial de produção, com dinheiro e clientes reais. |
| `Sandbox` | `sandbox` | Ambiente de testes (homologação) do Asaas, sem movimentação financeira real. |

### EscrowFinishReason

Motivo do encerramento de uma retenção em conta garantia.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `EscrowFinishReasonChargeback` | `CHARGEBACK` | Encerrada por causa de uma contestação (chargeback). |
| `EscrowFinishReasonCustomerConfigDisabled` | `CUSTOMER_CONFIG_DISABLED` | Encerrada porque a configuração de garantia do cliente foi desativada. |
| `EscrowFinishReasonExpired` | `EXPIRED` | Encerrada pelo vencimento natural do prazo de retenção. |
| `EscrowFinishReasonInsufficientBalance` | `INSUFFICIENT_BALANCE` | Encerrada por saldo insuficiente. |
| `EscrowFinishReasonPaymentRefunded` | `PAYMENT_REFUNDED` | Encerrada porque a cobrança foi estornada. |
| `EscrowFinishReasonRequestedByCustomer` | `REQUESTED_BY_CUSTOMER` | Encerrada a pedido do cliente. |

### EscrowStatus

Situação da retenção de valores em conta garantia (escrow).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `EscrowStatusActive` | `ACTIVE` | Valores atualmente retidos em garantia. |
| `EscrowStatusDone` | `DONE` | Retenção em garantia encerrada. |

### FineType

Forma de cálculo da multa por atraso.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `FineTypeFixed` | `FIXED` | Multa em valor fixo em reais. |
| `FineTypePercentage` | `PERCENTAGE` | Multa em percentual sobre o valor da cobrança. |

### InvoiceStatus

Situação da nota fiscal de serviço vinculada a uma cobrança.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `InvoiceStatusAuthorized` | `AUTHORIZED` | Nota fiscal emitida e autorizada pela prefeitura. |
| `InvoiceStatusCanceled` | `CANCELED` | Nota fiscal cancelada. |
| `InvoiceStatusCancellationDenied` | `CANCELLATION_DENIED` | Pedido de cancelamento recusado pela prefeitura. |
| `InvoiceStatusError` | `ERROR` | Erro na emissão da nota fiscal. |
| `InvoiceStatusProcessingCancellation` | `PROCESSING_CANCELLATION` | Cancelamento da nota fiscal em processamento na prefeitura. |
| `InvoiceStatusScheduled` | `SCHEDULED` | Nota fiscal agendada para emissão futura. |

### NotificationEvent

Evento do ciclo de vida de uma cobrança que dispara o envio de notificação.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `NotificationEventPaymentCreated` | `PAYMENT_CREATED` | Disparado quando uma nova cobrança é criada. |
| `NotificationEventPaymentDueDateWarning` | `PAYMENT_DUEDATE_WARNING` | Lembrete enviado antes ou no dia do vencimento da cobrança. |
| `NotificationEventPaymentOverdue` | `PAYMENT_OVERDUE` | Aviso enviado quando a cobrança vence sem pagamento. |
| `NotificationEventPaymentReceived` | `PAYMENT_RECEIVED` | Confirmação enviada quando o pagamento é recebido. |
| `NotificationEventPaymentUpdated` | `PAYMENT_UPDATED` | Disparado quando valor ou vencimento da cobrança é alterado. |
| `NotificationEventSendLinhaDigitavel` | `SEND_LINHA_DIGITAVEL` | Envia a linha digitável do boleto ou o código Pix Copia e Cola ao cliente. |

### PaymentDocumentType

Categoria de um documento anexado a uma cobrança.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PaymentDocumentTypeContract` | `CONTRACT` | Contrato ou termo comercial. |
| `PaymentDocumentTypeDocument` | `DOCUMENT` | Documento geral (PDF, recibo, relatório). |
| `PaymentDocumentTypeInvoice` | `INVOICE` | Nota fiscal vinculada à cobrança. |
| `PaymentDocumentTypeMedia` | `MEDIA` | Arquivo de imagem, áudio ou vídeo. |
| `PaymentDocumentTypeOther` | `OTHER` | Outro tipo de anexo. |
| `PaymentDocumentTypeProgram` | `PROGRAM` | Arquivo executável ou pacote de software. |
| `PaymentDocumentTypeSpreadsheet` | `SPREADSHEET` | Planilha financeira ou de medição. |

### PaymentStatus

Situação atual do ciclo de vida de uma cobrança.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PaymentStatusAwaitingChargebackReversal` | `AWAITING_CHARGEBACK_REVERSAL` | Aguardando reversão da contestação após disputa. |
| `PaymentStatusAwaitingRiskAnalysis` | `AWAITING_RISK_ANALYSIS` | Transação em análise antifraude pelo Asaas. |
| `PaymentStatusChargebackDispute` | `CHARGEBACK_DISPUTE` | Contestação de cartão em fase de disputa com documentos enviados. |
| `PaymentStatusChargebackRequested` | `CHARGEBACK_REQUESTED` | Contestação de cartão (chargeback) aberta pelo titular. |
| `PaymentStatusConfirmed` | `CONFIRMED` | Pagamento confirmado (por exemplo, cartão aprovado aguardando data de liberação do saldo). |
| `PaymentStatusDunningReceived` | `DUNNING_RECEIVED` | Cobrança quitada durante o processo de negativação. |
| `PaymentStatusDunningRequested` | `DUNNING_REQUESTED` | Negativação solicitada para esta cobrança vencida. |
| `PaymentStatusOverdue` | `OVERDUE` | Cobrança vencida e ainda não paga. |
| `PaymentStatusPending` | `PENDING` | Cobrança criada e aguardando pagamento dentro do prazo. |
| `PaymentStatusReceived` | `RECEIVED` | Pagamento recebido e valor disponível na conta. |
| `PaymentStatusReceivedInCash` | `RECEIVED_IN_CASH` | Cobrança baixada manualmente como recebida fora do Asaas. |
| `PaymentStatusRefundInProgress` | `REFUND_IN_PROGRESS` | Estorno em andamento na operadora ou banco. |
| `PaymentStatusRefundRequested` | `REFUND_REQUESTED` | Estorno solicitado e em processamento. |
| `PaymentStatusRefunded` | `REFUNDED` | Cobrança estornada integralmente. |

### PersonType

Tipo de pessoa cadastrada no cliente (física ou jurídica).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PersonTypeCompany` | `JURIDICA` | Pessoa jurídica (empresa), identificada por CNPJ. |
| `PersonTypeIndividual` | `FISICA` | Pessoa física, identificada por CPF. |

### PixKeyStatus

Situação de registro de uma chave Pix na conta.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PixKeyStatusActive` | `ACTIVE` | Chave ativa e pronta para receber Pix. |
| `PixKeyStatusAwaitingAccountDeletion` | `AWAITING_ACCOUNT_DELETION` | Aguardando encerramento da conta para remover a chave. |
| `PixKeyStatusAwaitingActivation` | `AWAITING_ACTIVATION` | Chave solicitada e aguardando ativação no DICT. |
| `PixKeyStatusAwaitingDeletion` | `AWAITING_DELETION` | Remoção da chave solicitada e em andamento. |
| `PixKeyStatusDeleted` | `DELETED` | Chave removida e inativa. |
| `PixKeyStatusError` | `ERROR` | Erro no registro ou manutenção da chave Pix. |

### PixKeyType

Tipo de chave de endereçamento Pix.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PixKeyTypeCNPJ` | `CNPJ` | Chave Pix baseada em CNPJ. |
| `PixKeyTypeCPF` | `CPF` | Chave Pix baseada em CPF. |
| `PixKeyTypeEVP` | `EVP` | Chave aleatória (UUID) gerada pelo Banco Central. |
| `PixKeyTypeEmail` | `EMAIL` | Chave Pix baseada em endereço de e-mail. |
| `PixKeyTypePhone` | `PHONE` | Chave Pix baseada em número de celular. |

### PixTransactionStatus

Situação de processamento de uma transação Pix.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PixTransactionStatusAwaitingBalanceValidation` | `AWAITING_BALANCE_VALIDATION` | Aguardando validação de saldo disponível na conta. |
| `PixTransactionStatusAwaitingCashInRiskAnalysis` | `AWAITING_CASH_IN_RISK_ANALYSIS` | Aguardando análise de risco de entrada. |
| `PixTransactionStatusAwaitingCheckoutRiskAnalysisRequest` | `AWAITING_CHECKOUT_RISK_ANALYSIS_REQUEST` | Aguardando análise de risco de saída. |
| `PixTransactionStatusAwaitingCriticalActionAuthorization` | `AWAITING_CRITICAL_ACTION_AUTHORIZATION` | Aguardando aprovação de ação crítica (MFA) pelo titular. |
| `PixTransactionStatusAwaitingInstantPaymentAccountBalance` | `AWAITING_INSTANT_PAYMENT_ACCOUNT_BALANCE` | Aguardando saldo na conta de liquidação instantânea (SPI). |
| `PixTransactionStatusAwaitingRequest` | `AWAITING_REQUEST` | Na fila aguardando envio ao sistema Pix. |
| `PixTransactionStatusCancelled` | `CANCELLED` | Transação Pix cancelada. |
| `PixTransactionStatusDone` | `DONE` | Transação Pix concluída. |
| `PixTransactionStatusRefused` | `REFUSED` | Transação Pix recusada. |
| `PixTransactionStatusRequested` | `REQUESTED` | Enviado ao Banco Central (SPI) aguardando confirmação. |
| `PixTransactionStatusScheduled` | `SCHEDULED` | Pix agendado para data futura. |

### PixTransactionType

Natureza ou direção de uma transação Pix.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PixTransactionTypeCredit` | `CREDIT` | Entrada de dinheiro na conta via Pix. |
| `PixTransactionTypeCreditRefund` | `CREDIT_REFUND` | Devolução de um Pix recebido. |
| `PixTransactionTypeDebit` | `DEBIT` | Saída de dinheiro da conta via Pix. |
| `PixTransactionTypeDebitRefund` | `DEBIT_REFUND` | Devolução de um Pix enviado. |
| `PixTransactionTypeDebitRefundCancellation` | `DEBIT_REFUND_CANCELLATION` | Cancelamento de devolução de Pix enviado. |

### RefundStatus

Situação de um estorno de cobrança.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `RefundStatusAwaitingCriticalActionAuthorization` | `AWAITING_CRITICAL_ACTION_AUTHORIZATION` | Aguardando autorização de ação crítica pelo titular da conta. |
| `RefundStatusAwaitingCustomerExternalAuthorization` | `AWAITING_CUSTOMER_EXTERNAL_AUTHORIZATION` | Aguardando ação externa do cliente (por exemplo, informar dados bancários). |
| `RefundStatusCancelled` | `CANCELLED` | Estorno cancelado. |
| `RefundStatusDone` | `DONE` | Estorno concluído com sucesso. |
| `RefundStatusPending` | `PENDING` | Estorno na fila para processamento. |

### SplitStatus

Situação de um repasse (split) entre carteiras Asaas.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `SplitStatusAwaitingCredit` | `AWAITING_CREDIT` | Aguardando data de liberação do crédito. |
| `SplitStatusBlockedByValueDivergence` | `BLOCKED_BY_VALUE_DIVERGENCE` | Repasse bloqueado por divergência entre o valor configurado e o disponível. |
| `SplitStatusCancelled` | `CANCELLED` | Repasse cancelado. |
| `SplitStatusDone` | `DONE` | Repasse creditado na carteira de destino. |
| `SplitStatusPending` | `PENDING` | Aguardando confirmação do pagamento da cobrança. |
| `SplitStatusProcessing` | `PROCESSING` | Repasse em processamento. |
| `SplitStatusProcessingRefund` | `PROCESSING_REFUND` | Estorno do repasse em processamento. |
| `SplitStatusRefunded` | `REFUNDED` | Repasse estornado. |

### SubscriptionCycle

Frequência de cobrança de uma assinatura recorrente ou link de pagamento.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `SubscriptionCycleBimonthly` | `BIMONTHLY` | Cobra a cada dois meses. |
| `SubscriptionCycleBiweekly` | `BIWEEKLY` | Cobra a cada duas semanas. |
| `SubscriptionCycleMonthly` | `MONTHLY` | Cobra uma vez por mês. |
| `SubscriptionCycleQuarterly` | `QUARTERLY` | Cobra a cada três meses. |
| `SubscriptionCycleSemiannually` | `SEMIANNUALLY` | Cobra a cada seis meses. |
| `SubscriptionCycleWeekly` | `WEEKLY` | Cobra toda semana. |
| `SubscriptionCycleYearly` | `YEARLY` | Cobra uma vez por ano. |

### SubscriptionStatus

Situação atual de uma assinatura recorrente.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `SubscriptionStatusActive` | `ACTIVE` | Assinatura ativa gerando cobranças conforme o ciclo. |
| `SubscriptionStatusExpired` | `EXPIRED` | Assinatura encerrada por atingir a data final ou limite de cobranças. |
| `SubscriptionStatusInactive` | `INACTIVE` | Assinatura pausada ou inativada. |

### TransferStatus

Situação atual de uma transferência.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `TransferStatusBankProcessing` | `BANK_PROCESSING` | Transferência enviada ao banco para efetivação. |
| `TransferStatusCancelled` | `CANCELLED` | Transferência cancelada antes da execução. |
| `TransferStatusDone` | `DONE` | Transferência concluída e creditada no destino. |
| `TransferStatusFailed` | `FAILED` | Transferência falhou. |
| `TransferStatusPending` | `PENDING` | Transferência aguardando processamento. |

### TransferType

Meio utilizado para executar uma transferência.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `TransferTypeInternal` | `INTERNAL` | Transferência interna entre contas Asaas. |
| `TransferTypePix` | `PIX` | Transferência instantânea via Pix. |
| `TransferTypeTED` | `TED` | Transferência bancária via TED. |

### WebhookEventType

Nome do evento disparado pelo Asaas via webhook.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookEventAccessTokenCreated` | `ACCESS_TOKEN_CREATED` | Nova chave de acesso criada na subconta. |
| `WebhookEventAccessTokenDeleted` | `ACCESS_TOKEN_DELETED` | Chave de acesso removida. |
| `WebhookEventAccessTokenDisabled` | `ACCESS_TOKEN_DISABLED` | Chave de acesso desativada. |
| `WebhookEventAccessTokenEnabled` | `ACCESS_TOKEN_ENABLED` | Chave de acesso reativada. |
| `WebhookEventAccessTokenExpired` | `ACCESS_TOKEN_EXPIRED` | Chave de acesso expirou. |
| `WebhookEventAccessTokenExpiringSoon` | `ACCESS_TOKEN_EXPIRING_SOON` | Chave de acesso próxima da data de expiração. |
| `WebhookEventAccountStatusBankAccountInfoApproved` | `ACCOUNT_STATUS_BANK_ACCOUNT_INFO_APPROVED` | Dados bancários da conta aprovados. |
| `WebhookEventAccountStatusBankAccountInfoAwaitingApproval` | `ACCOUNT_STATUS_BANK_ACCOUNT_INFO_AWAITING_APPROVAL` | Dados bancários enviados e aguardando aprovação. |
| `WebhookEventAccountStatusBankAccountInfoPending` | `ACCOUNT_STATUS_BANK_ACCOUNT_INFO_PENDING` | Dados bancários pendentes de envio. |
| `WebhookEventAccountStatusBankAccountInfoRejected` | `ACCOUNT_STATUS_BANK_ACCOUNT_INFO_REJECTED` | Dados bancários recusados na análise. |
| `WebhookEventAccountStatusCommercialInfoApproved` | `ACCOUNT_STATUS_COMMERCIAL_INFO_APPROVED` | Dados comerciais da conta aprovados. |
| `WebhookEventAccountStatusCommercialInfoAwaitingApproval` | `ACCOUNT_STATUS_COMMERCIAL_INFO_AWAITING_APPROVAL` | Dados comerciais aguardando aprovação. |
| `WebhookEventAccountStatusCommercialInfoExpired` | `ACCOUNT_STATUS_COMMERCIAL_INFO_EXPIRED` | Validade anual dos dados comerciais expirou. |
| `WebhookEventAccountStatusCommercialInfoExpiringSoon` | `ACCOUNT_STATUS_COMMERCIAL_INFO_EXPIRING_SOON` | Dados comerciais próximos do vencimento para renovação. |
| `WebhookEventAccountStatusCommercialInfoPending` | `ACCOUNT_STATUS_COMMERCIAL_INFO_PENDING` | Dados comerciais pendentes de preenchimento. |
| `WebhookEventAccountStatusCommercialInfoRejected` | `ACCOUNT_STATUS_COMMERCIAL_INFO_REJECTED` | Dados comerciais recusados. |
| `WebhookEventAccountStatusDisableScheduleCancelled` | `ACCOUNT_STATUS_DISABLE_SCHEDULE_CANCELLED` | Agendamento de encerramento da conta cancelado. |
| `WebhookEventAccountStatusDisableScheduled` | `ACCOUNT_STATUS_DISABLE_SCHEDULED` | Encerramento da conta agendado. |
| `WebhookEventAccountStatusDisabled` | `ACCOUNT_STATUS_DISABLED` | Conta desativada. |
| `WebhookEventAccountStatusDocumentApproved` | `ACCOUNT_STATUS_DOCUMENT_APPROVED` | Documentos de verificação da conta aprovados. |
| `WebhookEventAccountStatusDocumentAwaitingApproval` | `ACCOUNT_STATUS_DOCUMENT_AWAITING_APPROVAL` | Documentos da conta aguardando análise. |
| `WebhookEventAccountStatusDocumentPending` | `ACCOUNT_STATUS_DOCUMENT_PENDING` | Documentos da conta pendentes de envio. |
| `WebhookEventAccountStatusDocumentRejected` | `ACCOUNT_STATUS_DOCUMENT_REJECTED` | Documentos da conta recusados. |
| `WebhookEventAccountStatusGeneralApprovalApproved` | `ACCOUNT_STATUS_GENERAL_APPROVAL_APPROVED` | Aprovação geral da conta concluída. |
| `WebhookEventAccountStatusGeneralApprovalAwaitingApproval` | `ACCOUNT_STATUS_GENERAL_APPROVAL_AWAITING_APPROVAL` | Aprovação geral da conta em análise. |
| `WebhookEventAccountStatusGeneralApprovalPending` | `ACCOUNT_STATUS_GENERAL_APPROVAL_PENDING` | Aprovação geral da conta pendente. |
| `WebhookEventAccountStatusGeneralApprovalRejected` | `ACCOUNT_STATUS_GENERAL_APPROVAL_REJECTED` | Aprovação geral da conta recusada. |
| `WebhookEventBalanceValueBlocked` | `BALANCE_VALUE_BLOCKED` | Parte do saldo da conta foi bloqueada. |
| `WebhookEventBalanceValueUnblocked` | `BALANCE_VALUE_UNBLOCKED` | Valor bloqueado no saldo foi liberado. |
| `WebhookEventBillBankProcessing` | `BILL_BANK_PROCESSING` | Pagamento de conta em processamento bancário. |
| `WebhookEventBillCancelled` | `BILL_CANCELLED` | Pagamento de conta cancelado. |
| `WebhookEventBillCreated` | `BILL_CREATED` | Pagamento de conta/boleto criado. |
| `WebhookEventBillFailed` | `BILL_FAILED` | Falha no pagamento de conta. |
| `WebhookEventBillPaid` | `BILL_PAID` | Pagamento de conta concluído. |
| `WebhookEventBillPending` | `BILL_PENDING` | Pagamento de conta aguardando processamento. |
| `WebhookEventBillRefunded` | `BILL_REFUNDED` | Pagamento de conta estornado. |
| `WebhookEventCheckoutCanceled` | `CHECKOUT_CANCELED` | Sessão de checkout cancelada. |
| `WebhookEventCheckoutCreated` | `CHECKOUT_CREATED` | Sessão de checkout criada. |
| `WebhookEventCheckoutExpired` | `CHECKOUT_EXPIRED` | Sessão de checkout expirou sem pagamento. |
| `WebhookEventCheckoutPaid` | `CHECKOUT_PAID` | Sessão de checkout paga. |
| `WebhookEventInternalTransferCredit` | `INTERNAL_TRANSFER_CREDIT` | Transferência interna creditada na conta. |
| `WebhookEventInternalTransferDebit` | `INTERNAL_TRANSFER_DEBIT` | Transferência interna debitada da conta. |
| `WebhookEventInvoiceAuthorized` | `INVOICE_AUTHORIZED` | Nota fiscal autorizada pela prefeitura. |
| `WebhookEventInvoiceCanceled` | `INVOICE_CANCELED` | Nota fiscal cancelada. |
| `WebhookEventInvoiceCancellationDenied` | `INVOICE_CANCELLATION_DENIED` | Cancelamento da nota fiscal recusado pela prefeitura. |
| `WebhookEventInvoiceCreated` | `INVOICE_CREATED` | Nota fiscal criada. |
| `WebhookEventInvoiceError` | `INVOICE_ERROR` | Erro ao emitir a nota fiscal. |
| `WebhookEventInvoiceProcessingCancellation` | `INVOICE_PROCESSING_CANCELLATION` | Cancelamento da nota fiscal em processamento. |
| `WebhookEventInvoiceSynchronized` | `INVOICE_SYNCHRONIZED` | Nota fiscal enviada e sincronizada com a prefeitura. |
| `WebhookEventInvoiceUpdated` | `INVOICE_UPDATED` | Nota fiscal atualizada. |
| `WebhookEventMobilePhoneRechargeCancelled` | `MOBILE_PHONE_RECHARGE_CANCELLED` | Recarga de celular cancelada. |
| `WebhookEventMobilePhoneRechargeConfirmed` | `MOBILE_PHONE_RECHARGE_CONFIRMED` | Recarga de celular confirmada na operadora. |
| `WebhookEventMobilePhoneRechargePending` | `MOBILE_PHONE_RECHARGE_PENDING` | Recarga de celular aguardando confirmação. |
| `WebhookEventMobilePhoneRechargeRefunded` | `MOBILE_PHONE_RECHARGE_REFUNDED` | Recarga de celular estornada. |
| `WebhookEventPaymentAnticipated` | `PAYMENT_ANTICIPATED` | Cobrança antecipada. |
| `WebhookEventPaymentApprovedByRiskAnalysis` | `PAYMENT_APPROVED_BY_RISK_ANALYSIS` | Cobrança aprovada na análise antifraude. |
| `WebhookEventPaymentAuthorized` | `PAYMENT_AUTHORIZED` | Cobrança de cartão de crédito pré-autorizada. |
| `WebhookEventPaymentAwaitingChargebackReversal` | `PAYMENT_AWAITING_CHARGEBACK_REVERSAL` | Aguardando reversão da contestação após disputa. |
| `WebhookEventPaymentAwaitingRiskAnalysis` | `PAYMENT_AWAITING_RISK_ANALYSIS` | Cobrança entrou em análise antifraude. |
| `WebhookEventPaymentBankSlipCancelled` | `PAYMENT_BANK_SLIP_CANCELLED` | Registro do boleto cancelado. |
| `WebhookEventPaymentBankSlipViewed` | `PAYMENT_BANK_SLIP_VIEWED` | Cliente visualizou o boleto bancário. |
| `WebhookEventPaymentChargebackDispute` | `PAYMENT_CHARGEBACK_DISPUTE` | Contestação entrou em fase de disputa. |
| `WebhookEventPaymentChargebackRequested` | `PAYMENT_CHARGEBACK_REQUESTED` | Contestação (chargeback) aberta pelo titular do cartão. |
| `WebhookEventPaymentCheckoutViewed` | `PAYMENT_CHECKOUT_VIEWED` | Cliente abriu a página da fatura. |
| `WebhookEventPaymentConfirmed` | `PAYMENT_CONFIRMED` | Pagamento confirmado (aguardando liquidação na conta). |
| `WebhookEventPaymentCreated` | `PAYMENT_CREATED` | Nova cobrança criada. |
| `WebhookEventPaymentCreditCardCaptureRefused` | `PAYMENT_CREDIT_CARD_CAPTURE_REFUSED` | Captura do pagamento no cartão foi recusada. |
| `WebhookEventPaymentCreditCardInvalid` | `PAYMENT_CREDIT_CARD_INVALID` | Dados de cartão inválidos na cobrança. |
| `WebhookEventPaymentDeleted` | `PAYMENT_DELETED` | Cobrança removida. |
| `WebhookEventPaymentDunningReceived` | `PAYMENT_DUNNING_RECEIVED` | Cobrança quitada durante a negativação. |
| `WebhookEventPaymentDunningRequested` | `PAYMENT_DUNNING_REQUESTED` | Negativação solicitada para a cobrança. |
| `WebhookEventPaymentOverdue` | `PAYMENT_OVERDUE` | Cobrança venceu sem pagamento. |
| `WebhookEventPaymentPartiallyRefunded` | `PAYMENT_PARTIALLY_REFUNDED` | Cobrança estornada parcialmente. |
| `WebhookEventPaymentReceived` | `PAYMENT_RECEIVED` | Pagamento recebido e creditado. |
| `WebhookEventPaymentReceivedInCashUndone` | `PAYMENT_RECEIVED_IN_CASH_UNDONE` | Baixa de recebimento em dinheiro foi desfeita. |
| `WebhookEventPaymentRefundDenied` | `PAYMENT_REFUND_DENIED` | Pedido de estorno recusado. |
| `WebhookEventPaymentRefundInProgress` | `PAYMENT_REFUND_IN_PROGRESS` | Estorno da cobrança em processamento. |
| `WebhookEventPaymentRefunded` | `PAYMENT_REFUNDED` | Cobrança estornada integralmente. |
| `WebhookEventPaymentReprovedByRiskAnalysis` | `PAYMENT_REPROVED_BY_RISK_ANALYSIS` | Cobrança reprovada na análise antifraude. |
| `WebhookEventPaymentRestored` | `PAYMENT_RESTORED` | Cobrança removida foi restaurada. |
| `WebhookEventPaymentSplitCancelled` | `PAYMENT_SPLIT_CANCELLED` | Repasse (split) da cobrança cancelado. |
| `WebhookEventPaymentSplitDivergenceBlock` | `PAYMENT_SPLIT_DIVERGENCE_BLOCK` | Cobrança bloqueada por divergência nos valores de split. |
| `WebhookEventPaymentSplitDivergenceBlockFinished` | `PAYMENT_SPLIT_DIVERGENCE_BLOCK_FINISHED` | Bloqueio por divergência de split encerrado. |
| `WebhookEventPaymentSplitDone` | `PAYMENT_SPLIT_DONE` | Repasse (split) concluído. |
| `WebhookEventPaymentUpdated` | `PAYMENT_UPDATED` | Cobrança existente atualizada. |
| `WebhookEventPixAutomaticRecurringAuthorizationActivated` | `PIX_AUTOMATIC_RECURRING_AUTHORIZATION_ACTIVATED` | Autorização de Pix Automático ativada pelo pagador. |
| `WebhookEventPixAutomaticRecurringAuthorizationCancelled` | `PIX_AUTOMATIC_RECURRING_AUTHORIZATION_CANCELLED` | Autorização de Pix Automático cancelada. |
| `WebhookEventPixAutomaticRecurringAuthorizationCreated` | `PIX_AUTOMATIC_RECURRING_AUTHORIZATION_CREATED` | Autorização de Pix Automático criada. |
| `WebhookEventPixAutomaticRecurringAuthorizationExpired` | `PIX_AUTOMATIC_RECURRING_AUTHORIZATION_EXPIRED` | Autorização de Pix Automático expirou. |
| `WebhookEventPixAutomaticRecurringAuthorizationRefused` | `PIX_AUTOMATIC_RECURRING_AUTHORIZATION_REFUSED` | Autorização de Pix Automático recusada. |
| `WebhookEventPixAutomaticRecurringEligibilityUpdated` | `PIX_AUTOMATIC_RECURRING_ELIGIBILITY_UPDATED` | Elegibilidade do Pix Automático atualizada na conta. |
| `WebhookEventPixAutomaticRecurringPaymentInstructionCancelled` | `PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_CANCELLED` | Cobrança do Pix Automático cancelada. |
| `WebhookEventPixAutomaticRecurringPaymentInstructionCreated` | `PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_CREATED` | Instrução de cobrança do Pix Automático criada. |
| `WebhookEventPixAutomaticRecurringPaymentInstructionRefused` | `PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_REFUSED` | Cobrança do Pix Automático recusada. |
| `WebhookEventPixAutomaticRecurringPaymentInstructionScheduled` | `PIX_AUTOMATIC_RECURRING_PAYMENT_INSTRUCTION_SCHEDULED` | Cobrança do Pix Automático agendada no banco. |
| `WebhookEventReceivableAnticipationCancelled` | `RECEIVABLE_ANTICIPATION_CANCELLED` | Antecipação de recebíveis cancelada. |
| `WebhookEventReceivableAnticipationCredited` | `RECEIVABLE_ANTICIPATION_CREDITED` | Valor da antecipação creditado na conta. |
| `WebhookEventReceivableAnticipationDebited` | `RECEIVABLE_ANTICIPATION_DEBITED` | Valor da antecipação debitado na liquidação. |
| `WebhookEventReceivableAnticipationDenied` | `RECEIVABLE_ANTICIPATION_DENIED` | Pedido de antecipação negado. |
| `WebhookEventReceivableAnticipationOverdue` | `RECEIVABLE_ANTICIPATION_OVERDUE` | Antecipação vencida sem liquidação. |
| `WebhookEventReceivableAnticipationPending` | `RECEIVABLE_ANTICIPATION_PENDING` | Antecipação de recebíveis aguardando análise. |
| `WebhookEventReceivableAnticipationScheduled` | `RECEIVABLE_ANTICIPATION_SCHEDULED` | Antecipação de recebíveis agendada. |
| `WebhookEventSubscriptionCreated` | `SUBSCRIPTION_CREATED` | Nova assinatura recorrente criada. |
| `WebhookEventSubscriptionDeleted` | `SUBSCRIPTION_DELETED` | Assinatura recorrente removida. |
| `WebhookEventSubscriptionInactivated` | `SUBSCRIPTION_INACTIVATED` | Assinatura recorrente inativada. |
| `WebhookEventSubscriptionSplitDisabled` | `SUBSCRIPTION_SPLIT_DISABLED` | Regra de split da assinatura desativada. |
| `WebhookEventSubscriptionSplitDivergenceBlock` | `SUBSCRIPTION_SPLIT_DIVERGENCE_BLOCK` | Assinatura bloqueada por divergência de split. |
| `WebhookEventSubscriptionSplitDivergenceBlockFinished` | `SUBSCRIPTION_SPLIT_DIVERGENCE_BLOCK_FINISHED` | Bloqueio por divergência de split da assinatura encerrado. |
| `WebhookEventSubscriptionUpdated` | `SUBSCRIPTION_UPDATED` | Assinatura recorrente atualizada. |
| `WebhookEventTransferBlocked` | `TRANSFER_BLOCKED` | Transferência bloqueada por segurança ou análise. |
| `WebhookEventTransferCancelled` | `TRANSFER_CANCELLED` | Transferência cancelada. |
| `WebhookEventTransferCreated` | `TRANSFER_CREATED` | Transferência criada. |
| `WebhookEventTransferDone` | `TRANSFER_DONE` | Transferência concluída. |
| `WebhookEventTransferFailed` | `TRANSFER_FAILED` | Falha ao executar a transferência. |
| `WebhookEventTransferInBankProcessing` | `TRANSFER_IN_BANK_PROCESSING` | Transferência em processamento no banco. |
| `WebhookEventTransferPending` | `TRANSFER_PENDING` | Transferência aguardando processamento. |

### WebhookSendType

Modo de entrega das requisições de um webhook.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookSendTypeNonSequentially` | `NON_SEQUENTIALLY` | Entrega vários eventos em paralelo sem aguardar a ordem estrita. |
| `WebhookSendTypeSequentially` | `SEQUENTIALLY` | Entrega um evento por vez na ordem, aguardando resposta antes do próximo. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAmbiguousFileSource` | Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um. |
| `ErrBadRequest` | Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir. |
| `ErrConflict` | Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas. |
| `ErrCurrencyMismatch` | Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes. |
| `ErrEmptyDate` | Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado". |
| `ErrEnvironmentMismatch` | Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment. |
| `ErrFileExists` | Indica que o arquivo de destino já existe e Overwrite está desativado. |
| `ErrFileTooLarge` | Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes. |
| `ErrForbidden` | Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação. |
| `ErrInvalidAmount` | Indica texto monetário inválido ao chamar ParseMoney. |
| `ErrInvalidContentType` | Indica cabeçalho Content-Type malformado no envio multipart. |
| `ErrInvalidDate` | Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar. |
| `ErrInvalidDecimal` | Indica que o texto não representa um número decimal válido. |
| `ErrInvalidFieldName` | Indica nome de campo multipart vazio ou com caracteres de controle. |
| `ErrInvalidFileName` | Indica nome de arquivo vazio ou inválido no envio multipart. |
| `ErrInvalidSplit` | Indica tentativa de dividir um valor Money em zero ou número negativo de partes. |
| `ErrInvalidWebhookToken` | Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado. |
| `ErrMissingCredentials` | Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar. |
| `ErrMissingFileSource` | Indica UploadFile criado sem Open nem Reader definidos. |
| `ErrNilLocation` | Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil. |
| `ErrNoContent` | Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar. |
| `ErrNoProgress` | Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito. |
| `ErrNotFound` | Corresponde a HTTP 404. O código consultado não existe na conta selecionada. |
| `ErrOverflow` | Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits. |
| `ErrRateLimited` | Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente. |
| `ErrResponseTooLarge` | Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes. |
| `ErrSandboxOnly` | Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production). |
| `ErrServer` | Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade. |
| `ErrSizeMismatch` | Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size. |
| `ErrTooManyDecimals` | Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio. |
| `ErrTooManyPages` | Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista. |
| `ErrTruncatedResponse` | Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length. |
| `ErrUnauthorized` | Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado. |
| `ErrUnexpectedPartialContent` | Indica resposta HTTP 206 parcial inesperada em um download completo. |
| `ErrUnknownCurrency` | Indica código de moeda não suportado pelo tipo Money. |
| `ErrUnsafeFilename` | Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco. |
| `ErrWebhookBodyTooLarge` | Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier. |
| `ErrWebhookPayloadMissing` | Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência). |

