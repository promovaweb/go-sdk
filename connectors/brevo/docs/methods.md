# Referência de métodos do Brevo SDK para Go

SDK da Promovaweb para você integrar a Brevo no seu sistema desenvolvido em Go.

## Sumário

- [Account](methods/account.md)
  - [`Account.Get`](methods/account.md#accountget): Consulta os dados principais da sua conta Brevo, como informações da empresa, plano contratado e créditos disponíveis.
  - [`Account.ListActivities`](methods/account.md#accountlistactivities): Lista os registros de atividades dos usuários da sua organização na Brevo para acompanhamento de segurança e auditoria.
- [Automation](methods/automation.md)
  - [`Automation.CreateWorkflow`](methods/automation.md#automationcreateworkflow): Cria um fluxo de automação completo com gatilhos e etapas em uma única chamada. O fluxo nasce sempre como rascunho e não é ativado nem dispara mensagens para contatos automaticamente.
  - [`Automation.GetCatalog`](methods/automation.md#automationgetcatalog): Lista todos os tipos de gatilhos e etapas de automação que sua conta Brevo pode usar para montar fluxos.
  - [`Automation.GetStepSchema`](methods/automation.md#automationgetstepschema): Consulta o esquema JSON com todos os campos obrigatórios e opcionais de um tipo específico de gatilho ou etapa do catálogo de automação.
  - [`Automation.GetWorkflow`](methods/automation.md#automationgetworkflow): Obtém a estrutura completa de um fluxo de automação existente, incluindo nome, status, link do editor, gatilhos e etapas.
  - [`Automation.GetWorkflowMetrics`](methods/automation.md#automationgetworkflowmetrics): Consulta as métricas de desempenho de um fluxo de automação em um período, mostrando quantos contatos iniciaram, concluíram ou foram suspensos.
  - [`Automation.ListWorkflows`](methods/automation.md#automationlistworkflows): Lista os fluxos de automação da conta Brevo, ordenados do mais recente para o mais antigo, com filtros opcionais por nome, status e tipo de gatilho.
  - [`Automation.UpdateWorkflow`](methods/automation.md#automationupdateworkflow): Substitui por completo a definição de um fluxo de automação existente (rascunho, ativo ou pausado). Quando o fluxo está ativo, as novas etapas passam a valer para os contatos e podem disparar mensagens ou remover contatos que aguardavam em etapas excluídas.
  - [`Automation.UpdateWorkflowStatus`](methods/automation.md#automationupdateworkflowstatus): Ativa, pausa ou desativa um fluxo de automação. Ao colocar o fluxo em active, contatos reais passam a entrar e podem receber e-mails, SMS ou outras ações configuradas. Esta operação nunca é repetida automaticamente em caso de falha.
  - [`Automation.ValidateWorkflow`](methods/automation.md#automationvalidateworkflow): Valida a estrutura completa de um fluxo de automação na sua conta Brevo sem criar nem alterar nada, útil para checar erros e impacto antes de salvar.
- [Balance](methods/balance.md)
  - [`Balance.BeginTransaction`](methods/balance.md#balancebegintransaction): Cria uma nova transação de crédito ou débito no saldo de fidelidade de um cliente (pontos ou moeda). Esta operação movimenta saldo e nunca é repetida automaticamente em caso de falha.
  - [`Balance.CancelTransaction`](methods/balance.md#balancecanceltransaction): Cancela uma transação pendente no saldo de fidelidade de um cliente, impedindo que o crédito ou débito seja efetivado. Esta operação altera estado financeiro de fidelidade e nunca é repetida automaticamente.
  - [`Balance.CompleteTransaction`](methods/balance.md#balancecompletetransaction): Conclui e efetiva uma transação pendente no saldo de fidelidade de um cliente, consolidando o crédito ou débito de pontos ou moeda. Esta operação movimenta saldo e nunca é repetida automaticamente.
  - [`Balance.CreateDefinition`](methods/balance.md#balancecreatedefinition): Cria uma nova definição de saldo (como pontos ou cashback em moeda) dentro de um programa de fidelidade, configurando validade, arredondamento e limites. Esta operação nunca é repetida automaticamente.
  - [`Balance.CreateLimit`](methods/balance.md#balancecreatelimit): Cria uma regra de limite de crédito ou débito para uma definição de saldo em um programa de fidelidade. Esta operação altera regras de movimentação de saldo e nunca é repetida automaticamente.
  - [`Balance.CreateOrder`](methods/balance.md#balancecreateorder): Cria uma ordem de movimentação de saldo de fidelidade vinculada a um contato e a uma definição de saldo, com data de vencimento e expiração opcional. Esta operação movimenta saldo e nunca é repetida automaticamente.
  - [`Balance.CreateSubscription`](methods/balance.md#balancecreatesubscription): Inicializa um saldo específico para a assinatura de um contato em um programa de fidelidade. Esta operação altera o estado da conta e nunca é repetida automaticamente.
  - [`Balance.DeleteDefinition`](methods/balance.md#balancedeletedefinition): Exclui permanentemente uma definição de saldo de um programa de fidelidade. Esta ação não pode ser desfeita e nunca é repetida automaticamente.
  - [`Balance.DeleteLimit`](methods/balance.md#balancedeletelimit): Exclui permanentemente uma regra de limite associada a uma definição de saldo. Esta ação não pode ser desfeita e nunca é repetida automaticamente.
  - [`Balance.GetActive`](methods/balance.md#balancegetactive): Consulta os saldos ativos de um programa de fidelidade, com opções de filtro por contato, definição de saldo e saldos internos.
  - [`Balance.GetDefinition`](methods/balance.md#balancegetdefinition): Obtém os detalhes completos de uma definição de saldo específica dentro de um programa de fidelidade.
  - [`Balance.GetLimit`](methods/balance.md#balancegetlimit): Consulta os detalhes de uma regra de limite específica vinculada a uma definição de saldo.
  - [`Balance.ListContactBalances`](methods/balance.md#balancelistcontactbalances): Lista os saldos dos contatos de um programa de fidelidade em todas as assinaturas, podendo filtrar por definição de saldo.
  - [`Balance.ListDefinitions`](methods/balance.md#balancelistdefinitions): Lista as definições de saldo configuradas em um programa de fidelidade.
  - [`Balance.ListSubscriptionBalances`](methods/balance.md#balancelistsubscriptionbalances): Lista todos os saldos associados à assinatura de um contato específico em um programa de fidelidade.
  - [`Balance.ListTransactionHistory`](methods/balance.md#balancelisttransactionhistory): Lista o histórico de transações de crédito e débito de saldo em um programa de fidelidade, com filtros por contato, assinatura, definição, status e tipo.
  - [`Balance.UpdateDefinition`](methods/balance.md#balanceupdatedefinition): Atualiza as configurações de uma definição de saldo existente em um programa de fidelidade, como validade, limites por operação e regras de arredondamento. Esta operação nunca é repetida automaticamente.
  - [`Balance.UpdateLimit`](methods/balance.md#balanceupdatelimit): Atualiza uma regra de limite de crédito ou débito já existente em uma definição de saldo. Esta operação altera regras de movimentação de saldo e nunca é repetida automaticamente.
- [Branding](methods/branding.md)
  - [`Branding.FetchFromWebsite`](methods/branding.md#brandingfetchfromwebsite): Analisa um site informado e sugere um kit de marca (logotipo, cores, fontes e links sociais) sem salvar nenhuma alteração na conta.
  - [`Branding.Get`](methods/branding.md#brandingget): Consulta o kit de marca atual da conta Brevo, incluindo logotipo, paleta de cores, fontes, links sociais e site vinculado.
  - [`Branding.ListSocialIcons`](methods/branding.md#brandinglistsocialicons): Lista os ícones sociais personalizados cadastrados na conta Brevo para uso nos links do kit de marca e em e-mails.
  - [`Branding.Update`](methods/branding.md#brandingupdate): Salva o kit de marca da conta Brevo (logotipo, cores, fontes e links sociais), sobrescrevendo o que está gravado ou atualizando apenas um bloco quando PartialUpdateField for informado, e atualiza as miniaturas dos modelos com marca.
  - [`Branding.UpdateWebsite`](methods/branding.md#brandingupdatewebsite): Define o endereço do site associado ao kit de marca da conta Brevo, sem alterar logotipo, cores, fontes ou links sociais já salvos.
  - [`Branding.UpsertSocialIcon`](methods/branding.md#brandingupsertsocialicon): Adiciona um novo ícone social personalizado à conta Brevo ou atualiza um ícone existente quando o identificador for informado.
- [Companies](methods/companies.md)
  - [`Companies.Create`](methods/companies.md#companiescreate): Cadastra uma nova empresa no CRM da Brevo com nome, atributos personalizados e vínculos opcionais com contatos e negócios.
  - [`Companies.CreateAttribute`](methods/companies.md#companiescreateattribute): Cria um novo atributo personalizado no CRM para empresas ou negócios (deals), definindo tipo de dado, rótulo e opções quando aplicável.
  - [`Companies.Delete`](methods/companies.md#companiesdelete): Exclui permanentemente uma empresa do CRM pelo identificador. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`Companies.DeleteAttribute`](methods/companies.md#companiesdeleteattribute): Exclui permanentemente um atributo personalizado de empresas ou negócios no CRM e remove seus dados associados. Esta ação não pode ser desfeita e nunca é repetida automaticamente.
  - [`Companies.Get`](methods/companies.md#companiesget): Consulta todos os detalhes de uma empresa específica no CRM, incluindo atributos, contatos vinculados e negócios vinculados.
  - [`Companies.Import`](methods/companies.md#companiesimport): Envia um arquivo CSV para importar empresas em lote no CRM (criando novas e atualizando existentes) de forma assíncrona.
  - [`Companies.LinkUnlink`](methods/companies.md#companieslinkunlink): Vincula e desvincula contatos e negócios (deals) de uma empresa específica no CRM em uma única chamada.
  - [`Companies.List`](methods/companies.md#companieslist): Lista as empresas cadastradas no CRM de forma paginada, com opções de filtro por nome, vínculos, data de criação e ordenação.
  - [`Companies.ListAttributes`](methods/companies.md#companieslistattributes): Lista todos os atributos disponíveis para empresas no CRM da Brevo, incluindo campos padrão do sistema e campos personalizados.
  - [`Companies.Update`](methods/companies.md#companiesupdate): Atualiza o nome, os atributos ou os vínculos de contatos e negócios de uma empresa existente no CRM.
  - [`Companies.UpdateAttribute`](methods/companies.md#companiesupdateattribute): Atualiza o rótulo ou as opções selecionáveis de um atributo personalizado existente no CRM.
- [ConsentGroups](methods/consentgroups.md)
  - [`ConsentGroups.Create`](methods/consentgroups.md#consentgroupscreate): Cria um novo grupo de consentimento na conta da Brevo para organizar permissões de comunicação dos contatos. Disponível apenas quando o recurso de grupos de consentimento está habilitado na conta.
  - [`ConsentGroups.Delete`](methods/consentgroups.md#consentgroupsdelete): Exclui permanentemente um grupo de consentimento da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`ConsentGroups.Get`](methods/consentgroups.md#consentgroupsget): Consulta os detalhes de um grupo de consentimento específico pelo seu identificador.
  - [`ConsentGroups.List`](methods/consentgroups.md#consentgroupslist): Lista os grupos de consentimento cadastrados na conta da Brevo, com suporte a filtros opcionais.
  - [`ConsentGroups.Update`](methods/consentgroups.md#consentgroupsupdate): Atualiza os dados de um grupo de consentimento já existente na conta.
- [Contacts](methods/contacts.md)
  - [`Contacts.AddContactsToList`](methods/contacts.md#contactsaddcontactstolist): Adiciona contatos já cadastrados na Brevo a uma lista específica usando e-mails, identificadores numéricos ou identificadores externos.
  - [`Contacts.All`](methods/contacts.md#contactsall): Percorre automaticamente todos os contatos da conta que atendem aos filtros informados, cuidando da paginação por deslocamento sem precisar chamar página por página.
  - [`Contacts.Create`](methods/contacts.md#contactscreate): Cria um novo contato na base da Brevo e, opcionalmente, atualiza ou mescla com um contato já existente caso compartilhe o mesmo identificador.
  - [`Contacts.CreateAttribute`](methods/contacts.md#contactscreateattribute): Cria um novo atributo personalizado para armazenar informações extras nos contatos da conta (como campos normais, categorias, múltipla escolha, calculados, globais ou transacionais).
  - [`Contacts.CreateDOI`](methods/contacts.md#contactscreatedoi): Inicia o cadastro de um contato por dupla confirmação (Double Opt-In) e envia um e-mail de confirmação ao cliente final. Esta operação envia mensagem externa ao destinatário e não é repetida automaticamente em caso de falha.
  - [`Contacts.CreateFolder`](methods/contacts.md#contactscreatefolder): Cria uma nova pasta na Brevo para organizar listas de contatos por projeto, campanha ou área da empresa.
  - [`Contacts.CreateList`](methods/contacts.md#contactscreatelist): Cria uma nova lista de contatos dentro de uma pasta já existente na Brevo.
  - [`Contacts.Delete`](methods/contacts.md#contactsdelete): Exclui permanentemente um contato da conta da Brevo. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.DeleteAttribute`](methods/contacts.md#contactsdeleteattribute): Exclui permanentemente um atributo de contato da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.DeleteFolder`](methods/contacts.md#contactsdeletefolder): Exclui permanentemente uma pasta e todas as listas de contatos contidas nela. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.DeleteList`](methods/contacts.md#contactsdeletelist): Exclui permanentemente uma lista de contatos da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.DeleteMultiAttributeOption`](methods/contacts.md#contactsdeletemultiattributeoption): Remove permanentemente uma opção de um atributo de múltipla escolha dos contatos. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.Export`](methods/contacts.md#contactsexport): Inicia uma exportação assíncrona de contatos em formato CSV segundo os filtros informados e avisa o endereço de retorno quando o arquivo ficar pronto.
  - [`Contacts.Get`](methods/contacts.md#contactsget): Busca os dados completos de um contato específico na Brevo, incluindo atributos, listas e status de envio.
  - [`Contacts.GetCampaignStats`](methods/contacts.md#contactsgetcampaignstats): Consulta as estatísticas de campanhas de e-mail de um contato específico, como mensagens enviadas, abertas, clicadas e rejeitadas.
  - [`Contacts.GetFolder`](methods/contacts.md#contactsgetfolder): Consulta os detalhes de uma pasta de contatos pelo seu identificador, como nome e total de listas vinculadas.
  - [`Contacts.GetList`](methods/contacts.md#contactsgetlist): Consulta os detalhes de uma lista de contatos específica, como nome, pasta de origem e quantidade de assinantes.
  - [`Contacts.Import`](methods/contacts.md#contactsimport): Inicia uma importação assíncrona de contatos em lote a partir de um arquivo remoto, conteúdo textual ou lista JSON, podendo adicioná-los a listas e grupos de consentimento.
  - [`Contacts.List`](methods/contacts.md#contactslist): Lista os contatos cadastrados na conta da Brevo, com opções de filtro por data, lista, segmento ou identificadores.
  - [`Contacts.ListAttributes`](methods/contacts.md#contactslistattributes): Lista todos os atributos de contato configurados na conta da Brevo, com suas categorias e tipos.
  - [`Contacts.ListContactsInList`](methods/contacts.md#contactslistcontactsinlist): Lista os contatos que pertencem a uma lista específica da Brevo.
  - [`Contacts.ListFolderLists`](methods/contacts.md#contactslistfolderlists): Lista todas as listas de contatos armazenadas dentro de uma pasta específica.
  - [`Contacts.ListFolders`](methods/contacts.md#contactslistfolders): Lista todas as pastas de contatos criadas na conta da Brevo.
  - [`Contacts.ListLists`](methods/contacts.md#contactslistlists): Lista todas as listas de contatos existentes na conta da Brevo.
  - [`Contacts.ListSegments`](methods/contacts.md#contactslistsegments): Lista todos os segmentos de contatos salvos na conta da Brevo.
  - [`Contacts.RemoveContactsFromList`](methods/contacts.md#contactsremovecontactsfromlist): Remove contatos específicos, ou todos os contatos, de uma lista sem apagar o cadastro principal deles da conta.
  - [`Contacts.Update`](methods/contacts.md#contactsupdate): Atualiza atributos, listas, preferências de descadastro ou mesclagem de um contato já existente na Brevo.
  - [`Contacts.UpdateAttribute`](methods/contacts.md#contactsupdateattribute): Atualiza a definição de um atributo de contato existente, como fórmula, opções de categoria ou opções de múltipla escolha.
  - [`Contacts.UpdateBatch`](methods/contacts.md#contactsupdatebatch): Atualiza vários contatos de uma só vez em uma única requisição em lote, alterando atributos, listas e preferências de envio.
  - [`Contacts.UpdateFolder`](methods/contacts.md#contactsupdatefolder): Renomeia uma pasta de contatos existente na Brevo.
  - [`Contacts.UpdateList`](methods/contacts.md#contactsupdatelist): Atualiza o nome de uma lista de contatos ou a move para outra pasta.
- [Conversations](methods/conversations.md)
  - [`Conversations.AgentOnlinePing`](methods/conversations.md#conversationsagentonlineping): Mantém o status de um atendente como online no chat da Brevo por 2 a 3 minutos. A documentação da Brevo recomenda repetir o sinal a cada minuto enquanto o atendente estiver disponível.
  - [`Conversations.AssignVisitorGroup`](methods/conversations.md#conversationsassignvisitorgroup): Define qual grupo de atendimento fica responsável por um visitante no chat ou remove a atribuição atual.
  - [`Conversations.CreateMessage`](methods/conversations.md#conversationscreatemessage): Envia uma mensagem real ao visitante ou cliente final em uma conversa de chat, em nome de um atendente. Esta operação envia mensagem externa ao cliente e não é repetida automaticamente em caso de falha.
  - [`Conversations.CreatePushedMessage`](methods/conversations.md#conversationscreatepushedmessage): Envia uma mensagem automática (proativa) para um visitante no chat, como avisos de pedido ou novidades do aplicativo. Esta operação envia mensagem externa ao cliente final e não é repetida automaticamente em caso de falha.
  - [`Conversations.DeleteMessage`](methods/conversations.md#conversationsdeletemessage): Exclui permanentemente uma mensagem enviada por um atendente em uma conversa. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Conversations.DeletePushedMessage`](methods/conversations.md#conversationsdeletepushedmessage): Exclui permanentemente uma mensagem automática enviada anteriormente a um visitante. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Conversations.GetMessage`](methods/conversations.md#conversationsgetmessage): Consulta o conteúdo e os metadados de uma mensagem específica enviada em uma conversa.
  - [`Conversations.GetPushedMessage`](methods/conversations.md#conversationsgetpushedmessage): Consulta os detalhes de uma mensagem automática específica enviada pelo Conversations.
  - [`Conversations.UpdateMessage`](methods/conversations.md#conversationsupdatemessage): Altera o texto de uma mensagem já enviada por um atendente na conversa, atualizando o que o cliente vê no chat. Esta operação não é repetida automaticamente em caso de falha.
  - [`Conversations.UpdatePushedMessage`](methods/conversations.md#conversationsupdatepushedmessage): Altera o texto de uma mensagem automática já enviada a um visitante no chat. Esta operação não é repetida automaticamente em caso de falha.
- [Coupons](methods/coupons.md)
  - [`Coupons.Create`](methods/coupons.md#couponscreate): Adiciona uma lista de códigos de cupom a uma coleção de cupons já existente na conta da Brevo.
  - [`Coupons.CreateCollection`](methods/coupons.md#couponscreatecollection): Cria uma nova coleção de cupons com cupom padrão de reserva, data opcional de validade e alertas de estoque baixo ou vencimento.
  - [`Coupons.GetCollection`](methods/coupons.md#couponsgetcollection): Consulta os detalhes de uma coleção de cupons pelo seu identificador, incluindo validade, alertas e saldo restante.
  - [`Coupons.ListCollections`](methods/coupons.md#couponslistcollections): Lista as coleções de cupons cadastradas na conta da Brevo, com opção de ordenação.
  - [`Coupons.UpdateCollection`](methods/coupons.md#couponsupdatecollection): Atualiza as configurações de uma coleção de cupons existente, como o cupom reserva, a data de validade e os limites de alerta.
- [CustomObjects](methods/customobjects.md)
  - [`CustomObjects.DeleteBatch`](methods/customobjects.md#customobjectsdeletebatch): Exclui permanentemente até 1000 registros de um objeto personalizado em lote, de forma assíncrona. Esta ação não pode ser desfeita e exige o recurso de objetos personalizados habilitado na conta.
  - [`CustomObjects.ListAssociatedRecords`](methods/customobjects.md#customobjectslistassociatedrecords): Lista os registros de outros objetos associados a um ou mais registros de origem de um objeto personalizado.
  - [`CustomObjects.ListRecords`](methods/customobjects.md#customobjectslistrecords): Lista os registros existentes de um objeto personalizado e o total de registros cadastrados para esse tipo.
  - [`CustomObjects.UpsertBatch`](methods/customobjects.md#customobjectsupsertbatch): Cria ou atualiza registros de um objeto personalizado em lote, incluindo seus atributos e associações com outros objetos.
- [Deals](methods/deals.md)
  - [`Deals.Create`](methods/deals.md#dealscreate): Cria um novo negócio (oportunidade de venda) no CRM da Brevo, podendo já vinculá-lo a empresas e contatos.
  - [`Deals.Delete`](methods/deals.md#dealsdelete): Exclui permanentemente um negócio do CRM da Brevo. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Deals.Get`](methods/deals.md#dealsget): Consulta os detalhes completos de um negócio específico do CRM, incluindo atributos e vínculos.
  - [`Deals.GetPipeline`](methods/deals.md#dealsgetpipeline): Consulta as etapas do funil de vendas padrão configurado no CRM da Brevo.
  - [`Deals.GetPipelineByID`](methods/deals.md#dealsgetpipelinebyid): Consulta os detalhes e as etapas de um funil de vendas específico pelo seu identificador.
  - [`Deals.Import`](methods/deals.md#dealsimport): Envia um arquivo para importar negócios no CRM em segundo plano, criando novos registros ou atualizando existentes conforme o mapeamento de colunas.
  - [`Deals.LinkUnlink`](methods/deals.md#dealslinkunlink): Vincula ou desvincula contatos e empresas a um negócio existente no CRM.
  - [`Deals.List`](methods/deals.md#dealslist): Lista os negócios cadastrados no CRM da Brevo, com filtros por nome, responsável, etapa, funil, data e vínculos.
  - [`Deals.ListAttributes`](methods/deals.md#dealslistattributes): Lista todos os atributos configurados para negócios no CRM da Brevo.
  - [`Deals.ListPipelines`](methods/deals.md#dealslistpipelines): Lista todos os funis de vendas cadastrados no CRM da Brevo, com suas respectivas etapas.
  - [`Deals.Update`](methods/deals.md#dealsupdate): Atualiza o nome, os atributos ou os vínculos de empresas e contatos de um negócio existente no CRM.
- [Domains](methods/domains.md)
  - [`Domains.Authenticate`](methods/domains.md#domainsauthenticate): Solicita à Brevo a verificação e autenticação dos registros DNS (como DKIM e DMARC) de um domínio remetente para liberar envios autenticados.
  - [`Domains.Create`](methods/domains.md#domainscreate): Cadastra um novo domínio remetente na conta da Brevo e obtém os registros DNS necessários para autenticá-lo.
  - [`Domains.Delete`](methods/domains.md#domainsdelete): Exclui permanentemente um domínio remetente da conta da Brevo. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Domains.Get`](methods/domains.md#domainsget): Consulta a configuração atual de um domínio remetente e o status de verificação dos seus registros DNS.
  - [`Domains.List`](methods/domains.md#domainslist): Lista todos os domínios remetentes cadastrados na conta da Brevo e seus respectivos estados de verificação.
- [Ecommerce](methods/ecommerce.md)
  - [`Ecommerce.Activate`](methods/ecommerce.md#ecommerceactivate): Ativa o módulo de e-commerce na conta da Brevo para habilitar pedidos, produtos, categorias e atribuição de receita.
  - [`Ecommerce.AddWishlistItem`](methods/ecommerce.md#ecommerceaddwishlistitem): Adiciona um produto à lista de desejos de um contato na loja configurada.
  - [`Ecommerce.CreateOrder`](methods/ecommerce.md#ecommercecreateorder): Registra um pedido ou atualiza o status transacional de um pedido com valores financeiros, itens comprados e dados de cobrança. Esta operação movimenta registros de pedidos/receita, pode disparar automações ao cliente e não é repetida automaticamente em caso de falha.
  - [`Ecommerce.CreateOrdersBatch`](methods/ecommerce.md#ecommercecreateordersbatch): Registra ou atualiza vários pedidos com valores financeiros e produtos de uma só vez em lote. Esta operação movimenta registros de pedidos/receita, pode disparar automações quando não marcada como histórica e não é repetida automaticamente em caso de falha.
  - [`Ecommerce.CreateProductAlert`](methods/ecommerce.md#ecommercecreateproductalert): Inscreve um contato para receber alertas de um evento específico de produto, como aviso de volta ao estoque. O contato passará a receber notificações configuradas para esse evento.
  - [`Ecommerce.DeleteWishlist`](methods/ecommerce.md#ecommercedeletewishlist): Exclui permanentemente uma lista de desejos e todos os seus produtos, de forma assíncrona. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Ecommerce.GetAttributionMetrics`](methods/ecommerce.md#ecommercegetattributionmetrics): Consulta métricas agregadas de atribuição de vendas (como receita e pedidos convertidos) para uma ou mais campanhas ou automações da Brevo.
  - [`Ecommerce.GetCategory`](methods/ecommerce.md#ecommercegetcategory): Consulta os detalhes de uma categoria de produtos do catálogo de e-commerce pelo seu identificador.
  - [`Ecommerce.GetDisplayCurrency`](methods/ecommerce.md#ecommercegetdisplaycurrency): Consulta o código de moeda no padrão ISO 4217 configurado para exibição de valores de e-commerce na conta da Brevo.
  - [`Ecommerce.GetProduct`](methods/ecommerce.md#ecommercegetproduct): Consulta os detalhes completos de um produto do catálogo de e-commerce pelo seu identificador.
  - [`Ecommerce.GetSourceMetrics`](methods/ecommerce.md#ecommercegetsourcemetrics): Consulta as métricas detalhadas de atribuição de receita e conversões de uma única campanha ou automação da Brevo.
  - [`Ecommerce.GetSourceProducts`](methods/ecommerce.md#ecommercegetsourceproducts): Lista os produtos vendidos com atribuição ligada a uma única campanha ou automação da Brevo.
  - [`Ecommerce.ListCategories`](methods/ecommerce.md#ecommercelistcategories): Lista todas as categorias de produtos cadastradas no catálogo de e-commerce da conta, com opções de filtro.
  - [`Ecommerce.ListOrders`](methods/ecommerce.md#ecommercelistorders): Lista os pedidos registrados na conta de e-commerce da Brevo, com filtro de data e opção de ordenação secundária estável.
  - [`Ecommerce.ListProducts`](methods/ecommerce.md#ecommercelistproducts): Lista os produtos do catálogo de e-commerce da conta, com filtros por preço, preço alternativo, categorias, busca textual e ordenação.
  - [`Ecommerce.ListWishlists`](methods/ecommerce.md#ecommercelistwishlists): Lista as listas de desejos associadas a um contato em uma loja de e-commerce.
  - [`Ecommerce.RemoveWishlistItem`](methods/ecommerce.md#ecommerceremovewishlistitem): Remove definitivamente um produto de uma lista de desejos específica. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Ecommerce.SetDisplayCurrency`](methods/ecommerce.md#ecommercesetdisplaycurrency): Define o código de moeda no padrão ISO 4217 usado para exibir valores de vendas e produtos na conta da Brevo.
  - [`Ecommerce.UpsertCategoriesBatch`](methods/ecommerce.md#ecommerceupsertcategoriesbatch): Cria ou atualiza várias categorias de produtos no catálogo de e-commerce em uma única requisição em lote.
  - [`Ecommerce.UpsertCategory`](methods/ecommerce.md#ecommerceupsertcategory): Cria uma nova categoria de produtos no catálogo de e-commerce ou atualiza uma categoria já existente.
  - [`Ecommerce.UpsertProduct`](methods/ecommerce.md#ecommerceupsertproduct): Cria um novo produto no catálogo de e-commerce da Brevo ou atualiza os dados de um produto já cadastrado.
  - [`Ecommerce.UpsertProductsBatch`](methods/ecommerce.md#ecommerceupsertproductsbatch): Cria ou atualiza vários produtos do catálogo de e-commerce em uma única chamada em lote.
  - [`Ecommerce.UpsertWishlist`](methods/ecommerce.md#ecommerceupsertwishlist): Cria uma nova lista de desejos para um contato ou substitui integralmente o estado da lista existente, removendo produtos ausentes na lista enviada. O processamento ocorre de forma assíncrona.
  - [`Ecommerce.UpsertWishlistsBatch`](methods/ecommerce.md#ecommerceupsertwishlistsbatch): Cria ou substitui várias listas de desejos em lote de forma assíncrona, sincronizando os itens salvos pelos contatos.
- [EmailCampaigns](methods/emailcampaigns.md)
  - [`EmailCampaigns.Create`](methods/emailcampaigns.md#emailcampaignscreate): Cria uma nova campanha de e-mail na Brevo com remetente, conteúdo, destinatários e configurações opcionais de agendamento ou teste A/B. Quando a data de agendamento é informada, a campanha fica programada para envio aos clientes finais.
  - [`EmailCampaigns.Delete`](methods/emailcampaigns.md#emailcampaignsdelete): Exclui permanentemente uma campanha de e-mail da conta na Brevo. Esta ação não pode ser desfeita e não tem nova tentativa automática em caso de falha.
  - [`EmailCampaigns.ExportRecipients`](methods/emailcampaigns.md#emailcampaignsexportrecipients): Inicia um processo em segundo plano para exportar a lista de destinatários de uma campanha de e-mail conforme o tipo de interação escolhido.
  - [`EmailCampaigns.Get`](methods/emailcampaigns.md#emailcampaignsget): Consulta os detalhes e o relatório completo de uma campanha de e-mail específica.
  - [`EmailCampaigns.GetABTestResult`](methods/emailcampaigns.md#emailcampaignsgetabtestresult): Consulta os resultados comparativos das versões A e B de uma campanha de e-mail com teste A/B.
  - [`EmailCampaigns.GetSharedURL`](methods/emailcampaigns.md#emailcampaignsgetsharedurl): Obtém o endereço compartilhável do modelo visual de uma campanha de e-mail para reutilização ou visualização.
  - [`EmailCampaigns.List`](methods/emailcampaigns.md#emailcampaignslist): Lista as campanhas de e-mail criadas na conta, permitindo filtrar por tipo, situação e nível de detalhamento.
  - [`EmailCampaigns.SendNow`](methods/emailcampaigns.md#emailcampaignssendnow): Dispara imediatamente uma campanha de e-mail para os destinatários configurados. Esta ação envia e-mails reais aos clientes finais, consome créditos da conta, não pode ser desfeita depois de iniciada e não tem nova tentativa automática.
  - [`EmailCampaigns.SendReport`](methods/emailcampaigns.md#emailcampaignssendreport): Envia por e-mail o relatório em PDF com os resultados de uma campanha para os endereços informados. Esta ação dispara mensagens reais para os destinatários escolhidos.
  - [`EmailCampaigns.SendTest`](methods/emailcampaigns.md#emailcampaignssendtest): Envia uma prévia da campanha de e-mail para uma lista de endereços de teste antes do disparo oficial. Esta ação dispara e-mails reais para os endereços informados e não tem nova tentativa automática.
  - [`EmailCampaigns.Update`](methods/emailcampaigns.md#emailcampaignsupdate): Atualiza as configurações, o conteúdo, os destinatários ou o agendamento de uma campanha de e-mail existente.
  - [`EmailCampaigns.UpdateStatus`](methods/emailcampaigns.md#emailcampaignsupdatestatus): Altera a situação operacional de uma campanha de e-mail (por exemplo, suspender, retomar ou arquivar). Esta ação modifica o estado da campanha na conta e não tem nova tentativa automática.
  - [`EmailCampaigns.UploadImage`](methods/emailcampaigns.md#emailcampaignsuploadimage): Importa uma imagem a partir de uma URL pública para a galeria de imagens da conta na Brevo, deixando o arquivo pronto para uso em campanhas.
- [EmailEditor](methods/emaileditor.md)
  - [`EmailEditor.ConvertHTML`](methods/emaileditor.md#emaileditorconverthtml): Converte um código HTML de e-mail em uma estrutura compatível com o editor visual de arrastar e soltar da Brevo.
  - [`EmailEditor.CreateTemplate`](methods/emaileditor.md#emaileditorcreatetemplate): Cria um novo modelo de e-mail no editor visual de arrastar e soltar da Brevo, a partir de HTML ou de um desenho já convertido.
  - [`EmailEditor.UpdateTemplate`](methods/emaileditor.md#emaileditorupdatetemplate): Atualiza o conteúdo, o assunto, o remetente ou o desenho de um modelo de e-mail existente no editor visual de arrastar e soltar.
- [Events](methods/events.md)
  - [`Events.List`](methods/events.md#eventslist): Lista os eventos comportamentais registrados na conta, com filtros opcionais por contato, nome do evento ou tipo de objeto.
  - [`Events.Track`](methods/events.md#eventstrack): Registra um evento personalizado ligado a um contato ou objeto na Brevo, útil para disparar automações e acompanhar ações dos clientes no seu sistema.
  - [`Events.TrackBatch`](methods/events.md#eventstrackbatch): Registra vários eventos personalizados em uma única chamada na Brevo, reduzindo o número de requisições quando há alto volume de ações.
- [ExternalFeeds](methods/externalfeeds.md)
  - [`ExternalFeeds.Create`](methods/externalfeeds.md#externalfeedscreate): Cadastra um novo feed externo na Brevo para puxar dados dinâmicos (como produtos ou notícias) de um servidor externo durante o envio de mensagens.
  - [`ExternalFeeds.Delete`](methods/externalfeeds.md#externalfeedsdelete): Remove permanentemente um feed externo cadastrado na conta. Esta exclusão não pode ser desfeita e não tem nova tentativa automática.
  - [`ExternalFeeds.Get`](methods/externalfeeds.md#externalfeedsget): Consulta as configurações completas de um feed externo específico cadastrado na conta.
  - [`ExternalFeeds.List`](methods/externalfeeds.md#externalfeedslist): Lista todos os feeds externos cadastrados na conta, com filtros opcionais por busca de texto e tipo de autenticação.
  - [`ExternalFeeds.Update`](methods/externalfeeds.md#externalfeedsupdate): Atualiza o endereço, a autenticação, o cache ou os cabeçalhos de um feed externo já cadastrado.
- [Files](methods/files.md)
  - [`Files.Delete`](methods/files.md#filesdelete): Exclui permanentemente um arquivo armazenado no CRM da Brevo. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`Files.DownloadLink`](methods/files.md#filesdownloadlink): Gera e retorna um link temporário para baixar um arquivo armazenado no CRM da Brevo.
  - [`Files.Get`](methods/files.md#filesget): Consulta os metadados de um arquivo no CRM (como nome, tamanho, autor e vínculos com contatos, empresas ou negócios).
  - [`Files.List`](methods/files.md#fileslist): Lista os arquivos armazenados no CRM da Brevo, permitindo filtrar por período de criação e por entidade vinculada.
  - [`Files.Upload`](methods/files.md#filesupload): Envia um novo arquivo para o CRM da Brevo e, opcionalmente, o vincula a uma empresa, a um contato ou a um negócio.
- [InboundParsing](methods/inboundparsing.md)
  - [`InboundParsing.DownloadAttachment`](methods/inboundparsing.md#inboundparsingdownloadattachment): Baixa um anexo de um e-mail recebido pelo serviço de leitura de entrada (Inbound Parsing) e grava os bytes diretamente no destino informado.
  - [`InboundParsing.GetEvent`](methods/inboundparsing.md#inboundparsinggetevent): Consulta o histórico detalhado de eventos de processamento de um e-mail recebido específico.
  - [`InboundParsing.ListEvents`](methods/inboundparsing.md#inboundparsinglistevents): Lista os eventos registrados para todos os e-mails recebidos pelo recurso de leitura de entrada da conta.
- [MasterAccount](methods/masteraccount.md)
  - [`MasterAccount.AssociateSubAccountIP`](methods/masteraccount.md#masteraccountassociatesubaccountip): Associa um endereço IP dedicado da conta mestre a uma ou mais subcontas corporativas. Envia automaticamente o cabeçalho de chave de parceiro quando configurado no cliente.
  - [`MasterAccount.CreateGroup`](methods/masteraccount.md#masteraccountcreategroup): Cria um novo grupo na conta mestre para organizar e administrar subcontas em conjunto.
  - [`MasterAccount.CreateSSOToken`](methods/masteraccount.md#masteraccountcreatessotoken): Gera um token de acesso único (SSO) para autenticar um usuário administrador diretamente no painel da conta mestre.
  - [`MasterAccount.CreateSubAccount`](methods/masteraccount.md#masteraccountcreatesubaccount): Cria uma nova subconta vinculada à conta mestre corporativa, definindo empresa, e-mail, idioma, fuso horário e grupos opcionais.
  - [`MasterAccount.CreateSubAccountAPIKey`](methods/masteraccount.md#masteraccountcreatesubaccountapikey): Cria uma nova chave de API com controle de modo de acesso, validade e permissões granulares para uma subconta específica.
  - [`MasterAccount.CreateSubAccountKey`](methods/masteraccount.md#masteraccountcreatesubaccountkey): Cria uma chave de API simples para uma subconta usando o identificador dela no corpo da requisição.
  - [`MasterAccount.CreateSubAccountSSOToken`](methods/masteraccount.md#masteraccountcreatesubaccountssotoken): Gera um token de acesso único (SSO) para abrir o painel de uma subconta específica sem digitar senha novamente.
  - [`MasterAccount.DeleteGroup`](methods/masteraccount.md#masteraccountdeletegroup): Exclui permanentemente um grupo de subcontas da conta mestre. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`MasterAccount.DeleteSubAccount`](methods/masteraccount.md#masteraccountdeletesubaccount): Exclui permanentemente uma subconta da conta mestre corporativa. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`MasterAccount.DeleteSubAccountKey`](methods/masteraccount.md#masteraccountdeletesubaccountkey): Revoga e exclui permanentemente uma chave de API de uma subconta. Integrações que usam essa chave param de funcionar imediatamente; a ação não pode ser desfeita e não tem nova tentativa automática.
  - [`MasterAccount.DissociateSubAccountIP`](methods/masteraccount.md#masteraccountdissociatesubaccountip): Remove a associação de um endereço IP dedicado de uma ou mais subcontas corporativas.
  - [`MasterAccount.Get`](methods/masteraccount.md#masteraccountget): Consulta os dados gerais da conta mestre corporativa, incluindo saldo de créditos e informações de plano.
  - [`MasterAccount.GetGroup`](methods/masteraccount.md#masteraccountgetgroup): Consulta os detalhes de um grupo específico da conta mestre, incluindo nome e subcontas vinculadas.
  - [`MasterAccount.GetSubAccount`](methods/masteraccount.md#masteraccountgetsubaccount): Consulta as informações completas de uma subconta, incluindo plano, créditos alocados e recursos ativos.
  - [`MasterAccount.GetSubAccountKey`](methods/masteraccount.md#masteraccountgetsubaccountkey): Consulta os metadados, o status e as permissões de uma chave de API específica de uma subconta.
  - [`MasterAccount.GetUserPermissions`](methods/masteraccount.md#masteraccountgetuserpermissions): Verifica quais permissões e recursos um usuário administrador possui na conta mestre.
  - [`MasterAccount.InviteUser`](methods/masteraccount.md#masteraccountinviteuser): Envia um convite por e-mail para adicionar um novo usuário administrador à conta mestre com as permissões definidas. Esta ação envia um e-mail real ao convidado e não tem nova tentativa automática.
  - [`MasterAccount.ListGroups`](methods/masteraccount.md#masteraccountlistgroups): Lista todos os grupos de subcontas criados na conta mestre.
  - [`MasterAccount.ListIPs`](methods/masteraccount.md#masteraccountlistips): Lista todos os endereços IP dedicados disponíveis na conta mestre corporativa.
  - [`MasterAccount.ListInvitedUsers`](methods/masteraccount.md#masteraccountlistinvitedusers): Lista os usuários administradores da conta mestre, podendo filtrar por tipo ou situação do convite.
  - [`MasterAccount.ListSubAccountKeys`](methods/masteraccount.md#masteraccountlistsubaccountkeys): Lista todas as chaves de API cadastradas em uma subconta específica.
  - [`MasterAccount.ListSubAccounts`](methods/masteraccount.md#masteraccountlistsubaccounts): Lista todas as subcontas vinculadas à conta mestre corporativa.
  - [`MasterAccount.ManageUserInvitation`](methods/masteraccount.md#masteraccountmanageuserinvitation): Reenvia ou cancela um convite pendente de usuário administrador na conta mestre. Dependendo da ação escolhida, pode enviar um novo e-mail ao convidado ou revogar o convite; não tem nova tentativa automática.
  - [`MasterAccount.RevokeUser`](methods/masteraccount.md#masteraccountrevokeuser): Revoga permanentemente o acesso de um usuário administrador à conta mestre. Esta ação não pode ser desfeita sem um novo convite e não tem nova tentativa automática.
  - [`MasterAccount.ToggleSubAccountApps`](methods/masteraccount.md#masteraccounttogglesubaccountapps): Ativa ou desativa aplicativos e módulos específicos dentro de uma subconta corporativa.
  - [`MasterAccount.UnlinkGroupSubAccounts`](methods/masteraccount.md#masteraccountunlinkgroupsubaccounts): Remove o vínculo de uma ou mais subcontas com um grupo da conta mestre, sem excluir as subcontas em si.
  - [`MasterAccount.UpdateGroup`](methods/masteraccount.md#masteraccountupdategroup): Atualiza o nome e a lista de subcontas vinculadas a um grupo existente na conta mestre.
  - [`MasterAccount.UpdateSubAccountKey`](methods/masteraccount.md#masteraccountupdatesubaccountkey): Atualiza nome, validade, status, modo de acesso ou permissões de uma chave de API existente de uma subconta.
  - [`MasterAccount.UpdateSubAccountPlan`](methods/masteraccount.md#masteraccountupdatesubaccountplan): Altera os créditos e limites de recursos alocados no plano de uma subconta. Esta ação movimenta créditos da conta mestre e altera diretamente a capacidade contratada da subconta.
  - [`MasterAccount.UpdateSubAccountsPlan`](methods/masteraccount.md#masteraccountupdatesubaccountsplan): Altera em lote os créditos e limites de recursos de várias subcontas de uma só vez. Esta ação movimenta créditos da conta mestre e altera a capacidade contratada de todas as subcontas informadas.
  - [`MasterAccount.UpdateUserPermissions`](methods/masteraccount.md#masteraccountupdateuserpermissions): Altera as permissões de acesso de um usuário administrador existente na conta mestre.
- [Notes](methods/notes.md)
  - [`Notes.Create`](methods/notes.md#notescreate): Cria uma nova anotação de texto no CRM da Brevo e a vincula a contatos, empresas ou negócios.
  - [`Notes.Delete`](methods/notes.md#notesdelete): Exclui permanentemente uma anotação do CRM da Brevo. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`Notes.Get`](methods/notes.md#notesget): Consulta o texto e os vínculos de uma anotação específica do CRM da Brevo.
  - [`Notes.List`](methods/notes.md#noteslist): Lista as anotações registradas no CRM da Brevo, com filtros opcionais por período e por entidade vinculada.
  - [`Notes.Update`](methods/notes.md#notesupdate): Atualiza o texto ou os vínculos com contatos, empresas e negócios de uma anotação existente no CRM.
- [Payments](methods/payments.md)
  - [`Payments.Create`](methods/payments.md#paymentscreate): Cria uma cobrança (solicitação de pagamento) para um contato na Brevo e gera o link de pagamento correspondente. Esta ação movimenta cobrança financeira, pode enviar notificação ao cliente final conforme o canal configurado e não tem nova tentativa automática.
  - [`Payments.Delete`](methods/payments.md#paymentsdelete): Exclui permanentemente uma solicitação de pagamento na Brevo. Esta ação altera um registro financeiro de cobrança, não pode ser desfeita e não tem nova tentativa automática.
  - [`Payments.Get`](methods/payments.md#paymentsget): Consulta os detalhes e a situação financeira de uma solicitação de pagamento específica na Brevo. Não executa nova tentativa automática em caso de falha.
- [Processes](methods/processes.md)
  - [`Processes.All`](methods/processes.md#processesall): Cria um iterador em Go (iter.Seq2) que percorre automaticamente todas as páginas de processos em segundo plano da conta usando paginação por deslocamento.
  - [`Processes.Get`](methods/processes.md#processesget): Consulta a situação atual e os detalhes de um processo assíncrono em segundo plano (como importações ou exportações).
  - [`Processes.List`](methods/processes.md#processeslist): Lista os processos assíncronos em segundo plano registrados na conta da Brevo.
  - [`Processes.Wait`](methods/processes.md#processeswait): Consulta periodicamente o andamento de um processo em segundo plano até ele terminar (concluído, falhou ou cancelado) ou o contexto ser cancelado. Por padrão, aguarda 2 segundos entre cada consulta.
- [Program](methods/program.md)
  - [`Program.AddSubscriptionMember`](methods/program.md#programaddsubscriptionmember): Adiciona contatos como membros adicionais de uma assinatura existente em um programa de fidelidade.
  - [`Program.Create`](methods/program.md#programcreate): Cria um novo programa de fidelidade na conta da Brevo, pronto para receber regras, assinaturas e publicação.
  - [`Program.CreateSubscription`](methods/program.md#programcreatesubscription): Inscreve um contato em um programa de fidelidade criando uma nova assinatura para ele.
  - [`Program.Delete`](methods/program.md#programdelete): Exclui permanentemente um programa de fidelidade da conta. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`Program.DeleteContactSubscription`](methods/program.md#programdeletecontactsubscription): Remove permanentemente a assinatura de um contato em um programa de fidelidade. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`Program.Get`](methods/program.md#programget): Consulta as informações e configurações completas de um programa de fidelidade específico.
  - [`Program.GetAccountInfo`](methods/program.md#programgetaccountinfo): Consulta os dados da conta e da assinatura de um participante dentro de um programa de fidelidade.
  - [`Program.List`](methods/program.md#programlist): Lista os programas de fidelidade cadastrados na conta da Brevo, com opção de ordenação.
  - [`Program.Publish`](methods/program.md#programpublish): Publica um programa de fidelidade em rascunho para torná-lo ativo e disponível para uso.
  - [`Program.RemoveSubscriptionMembers`](methods/program.md#programremovesubscriptionmembers): Remove permanentemente contatos da lista de membros de uma assinatura em um programa de fidelidade. Esta ação não pode ser desfeita e não tem nova tentativa automática.
  - [`Program.Update`](methods/program.md#programupdate): Substitui completamente o nome, a descrição e os metadados de um programa de fidelidade existente.
  - [`Program.UpdatePartial`](methods/program.md#programupdatepartial): Atualiza parcialmente um programa de fidelidade, alterando apenas os campos enviados (nome, descrição ou metadados).
- [Reward](methods/reward.md)
  - [`Reward.CompleteRedeemTransaction`](methods/reward.md#rewardcompleteredeemtransaction): Conclui uma solicitação de resgate de voucher que ainda estava pendente em um programa de fidelidade. Esta operação efetiva o uso da recompensa do cliente e altera o saldo ou o estado do voucher.
  - [`Reward.CreateOffer`](methods/reward.md#rewardcreateoffer): Cria uma nova oferta de recompensa dentro de um programa de fidelidade, definindo como ela aparece internamente e para os clientes.
  - [`Reward.CreateVoucher`](methods/reward.md#rewardcreatevoucher): Emite e atribui um voucher de recompensa a um contato ou assinatura de fidelidade. Esta operação movimenta benefícios de fidelidade da conta e entrega um voucher utilizável ao cliente.
  - [`Reward.Get`](methods/reward.md#rewardget): Consulta os detalhes de uma recompensa específica de um programa de fidelidade.
  - [`Reward.GetCodeCount`](methods/reward.md#rewardgetcodecount): Consulta a quantidade de códigos disponíveis ou cadastrados em um lote (pool) de códigos de um programa de fidelidade.
  - [`Reward.ListOffers`](methods/reward.md#rewardlistoffers): Lista as ofertas de recompensa cadastradas em um programa de fidelidade, com possibilidade de filtrar por estado e versão.
  - [`Reward.ListVouchers`](methods/reward.md#rewardlistvouchers): Lista os vouchers atribuídos em um programa de fidelidade, permitindo filtrar por contato, recompensa ou metadados.
  - [`Reward.RedeemVoucher`](methods/reward.md#rewardredeemvoucher): Cria uma solicitação de resgate de voucher para um cliente em um programa de fidelidade, podendo vinculá-la a um pedido e concluí-la na hora. Esta operação movimenta recompensas do cliente e pode consumir o voucher imediatamente quando o fechamento automático estiver ligado.
  - [`Reward.RevokeVouchers`](methods/reward.md#rewardrevokevouchers): Revoga vouchers já atribuídos aos clientes em um programa de fidelidade. Esta operação remove benefícios ativos de clientes e não pode ser desfeita.
  - [`Reward.Validate`](methods/reward.md#rewardvalidate): Verifica se um voucher ou recompensa é válido e está apto para uso antes de efetivar o resgate no caixa ou na loja.
- [SMSCampaigns](methods/smscampaigns.md)
  - [`SMSCampaigns.Create`](methods/smscampaigns.md#smscampaignscreate): Cria uma nova campanha de SMS com texto, remetente, listas de destinatários e agendamento opcional. Se você informar uma data de agendamento, a campanha será enviada aos clientes naquele horário e consumirá créditos de SMS.
  - [`SMSCampaigns.Delete`](methods/smscampaigns.md#smscampaignsdelete): Exclui permanentemente uma campanha de SMS da conta. Esta ação não pode ser desfeita.
  - [`SMSCampaigns.ExportRecipients`](methods/smscampaigns.md#smscampaignsexportrecipients): Solicita a exportação em segundo plano dos destinatários de uma campanha de SMS, filtrados conforme a interação com a mensagem.
  - [`SMSCampaigns.Get`](methods/smscampaigns.md#smscampaignsget): Consulta os detalhes e estatísticas de uma campanha de SMS específica.
  - [`SMSCampaigns.List`](methods/smscampaigns.md#smscampaignslist): Lista as campanhas de SMS criadas na conta, podendo filtrar pelo estado atual da campanha.
  - [`SMSCampaigns.SendNow`](methods/smscampaigns.md#smscampaignssendnow): Dispara imediatamente uma campanha de SMS para todos os destinatários configurados. Esta operação envia mensagens reais aos clientes finais, consome créditos de SMS e não pode ser desfeita após o início do envio.
  - [`SMSCampaigns.SendReport`](methods/smscampaigns.md#smscampaignssendreport): Envia por e-mail o relatório de desempenho de uma campanha de SMS para os destinatários informados. Esta operação dispara um e-mail real com o resumo da campanha.
  - [`SMSCampaigns.SendTest`](methods/smscampaigns.md#smscampaignssendtest): Envia uma mensagem de teste de uma campanha de SMS para um número de celular específico para conferência antes do disparo oficial. Esta operação envia um SMS real ao número informado e consome créditos de SMS.
  - [`SMSCampaigns.Update`](methods/smscampaigns.md#smscampaignsupdate): Atualiza as configurações de uma campanha de SMS existente, como texto, remetente, listas de destinatários e agendamento.
  - [`SMSCampaigns.UpdateStatus`](methods/smscampaigns.md#smscampaignsupdatestatus): Altera o estado de uma campanha de SMS, como pausar, retomar ou arquivar o envio.
- [SMSTemplates](methods/smstemplates.md)
  - [`SMSTemplates.List`](methods/smstemplates.md#smstemplateslist): Lista todos os modelos (templates) de SMS transacional cadastrados na conta.
- [Senders](methods/senders.md)
  - [`Senders.Create`](methods/senders.md#senderscreate): Cadastra um novo remetente de e-mail na conta, definindo nome, endereço de envio e IPs dedicados quando aplicável.
  - [`Senders.Delete`](methods/senders.md#sendersdelete): Remove permanentemente um remetente de e-mail da conta. Esta exclusão não pode ser desfeita.
  - [`Senders.List`](methods/senders.md#senderslist): Lista os remetentes de e-mail cadastrados na conta, com filtros opcionais por domínio ou IP dedicado.
  - [`Senders.ListAllIPs`](methods/senders.md#senderslistallips): Lista todos os endereços de IP dedicados disponíveis na conta da Brevo.
  - [`Senders.ListIPs`](methods/senders.md#senderslistips): Lista todos os endereços de IP dedicados vinculados a um remetente de e-mail específico.
  - [`Senders.Update`](methods/senders.md#sendersupdate): Atualiza os dados de um remetente de e-mail existente, incluindo nome, endereço e IPs dedicados vinculados.
  - [`Senders.ValidateOTP`](methods/senders.md#sendersvalidateotp): Confirma e ativa um remetente de e-mail usando o código numérico temporário (OTP) enviado pela Brevo para verificar a posse do endereço.
- [Tasks](methods/tasks.md)
  - [`Tasks.Create`](methods/tasks.md#taskscreate): Cria uma nova tarefa no CRM da Brevo, podendo vinculá-la a contatos, empresas, negócios, responsável e lembrete.
  - [`Tasks.Delete`](methods/tasks.md#tasksdelete): Exclui permanentemente uma tarefa do CRM. Esta ação não pode ser desfeita.
  - [`Tasks.Get`](methods/tasks.md#tasksget): Consulta os detalhes completos de uma tarefa específica do CRM.
  - [`Tasks.List`](methods/tasks.md#taskslist): Lista as tarefas do CRM com filtros por período, responsável, tipo, situação e vínculos com contatos, empresas ou negócios.
  - [`Tasks.ListTypes`](methods/tasks.md#taskslisttypes): Lista todos os tipos de tarefa configurados no CRM (como ligação, reunião ou e-mail) para uso na criação e filtragem de tarefas.
  - [`Tasks.Update`](methods/tasks.md#tasksupdate): Atualiza os campos de uma tarefa existente no CRM, como prazo, responsável, notas, lembrete ou status de conclusão.
- [Tier](methods/tier.md)
  - [`Tier.AssignSubscription`](methods/tier.md#tierassignsubscription): Atribui diretamente um nível (tier) de fidelidade a um contato dentro de um programa de fidelidade.
  - [`Tier.Create`](methods/tier.md#tiercreate): Cria um novo nível (tier) dentro de um grupo de níveis de um programa de fidelidade, definindo regras de entrada e recompensas associadas.
  - [`Tier.CreateGroup`](methods/tier.md#tiercreategroup): Cria um grupo de níveis (tier group) em um programa de fidelidade, definindo a ordem dos níveis e as regras de subida e descida dos clientes.
  - [`Tier.Delete`](methods/tier.md#tierdelete): Exclui permanentemente um nível (tier) de um programa de fidelidade. Esta ação não pode ser desfeita.
  - [`Tier.DeleteGroup`](methods/tier.md#tierdeletegroup): Exclui permanentemente um grupo de níveis (tier group) de um programa de fidelidade. Esta ação não pode ser desfeita.
  - [`Tier.GetGroup`](methods/tier.md#tiergetgroup): Consulta os detalhes de um grupo de níveis específico dentro de um programa de fidelidade.
  - [`Tier.List`](methods/tier.md#tierlist): Lista todos os níveis (tiers) cadastrados em um programa de fidelidade.
  - [`Tier.ListGroups`](methods/tier.md#tierlistgroups): Lista todos os grupos de níveis cadastrados em um programa de fidelidade.
  - [`Tier.Update`](methods/tier.md#tierupdate): Atualiza as configurações de um nível (tier) existente em um programa de fidelidade, incluindo condições de acesso, imagem e recompensas.
  - [`Tier.UpdateGroup`](methods/tier.md#tierupdategroup): Atualiza as configurações de um grupo de níveis existente, como nome, ordem dos níveis e estratégias de promoção ou rebaixamento.
- [TransactionalEmails](methods/transactionalemails.md)
  - [`TransactionalEmails.BlockDomain`](methods/transactionalemails.md#transactionalemailsblockdomain): Adiciona um domínio à lista de bloqueio de e-mails transacionais, impedindo envios futuros para qualquer endereço desse domínio.
  - [`TransactionalEmails.CreateTemplate`](methods/transactionalemails.md#transactionalemailscreatetemplate): Cria um novo modelo (template) de e-mail transacional na conta, com assunto, remetente, conteúdo HTML e opção de ativação.
  - [`TransactionalEmails.DeleteHardBounces`](methods/transactionalemails.md#transactionalemailsdeletehardbounces): Remove registros de rejeição permanente (hard bounces) da conta para um e-mail ou período. Esta exclusão não pode ser desfeita.
  - [`TransactionalEmails.DeleteLog`](methods/transactionalemails.md#transactionalemailsdeletelog): Apaga permanentemente um registro (log) de e-mail transacional SMTP pelo identificador informado. Esta exclusão não pode ser desfeita.
  - [`TransactionalEmails.DeleteScheduled`](methods/transactionalemails.md#transactionalemailsdeletescheduled): Cancela e exclui permanentemente e-mails transacionais agendados antes do envio, usando o identificador do lote ou da mensagem. Esta ação não pode ser desfeita.
  - [`TransactionalEmails.DeleteTemplate`](methods/transactionalemails.md#transactionalemailsdeletetemplate): Exclui permanentemente um modelo de e-mail transacional que esteja inativo. Esta ação não pode ser desfeita.
  - [`TransactionalEmails.Get`](methods/transactionalemails.md#transactionalemailsget): Consulta o conteúdo personalizado real de um e-mail transacional já enviado pelo seu UUID.
  - [`TransactionalEmails.GetAggregatedReport`](methods/transactionalemails.md#transactionalemailsgetaggregatedreport): Retorna o resumo consolidado das métricas de e-mail transacional em um período (envios, entregas, aberturas, cliques e rejeições).
  - [`TransactionalEmails.GetTemplate`](methods/transactionalemails.md#transactionalemailsgettemplate): Consulta os detalhes completos de um modelo de e-mail transacional específico.
  - [`TransactionalEmails.List`](methods/transactionalemails.md#transactionalemailslist): Lista e-mails transacionais enviados usando filtros como destinatário, identificador da mensagem ou modelo utilizado.
  - [`TransactionalEmails.ListBlockedContacts`](methods/transactionalemails.md#transactionalemailslistblockedcontacts): Lista os contatos bloqueados ou descadastrados para recebimento de e-mails transacionais.
  - [`TransactionalEmails.ListBlockedDomains`](methods/transactionalemails.md#transactionalemailslistblockeddomains): Lista todos os domínios bloqueados para envio de e-mails transacionais na conta.
  - [`TransactionalEmails.ListEvents`](methods/transactionalemails.md#transactionalemailslistevents): Lista eventos individuais (não agregados) de e-mails transacionais, como entregas, aberturas, cliques e falhas.
  - [`TransactionalEmails.ListReports`](methods/transactionalemails.md#transactionalemailslistreports): Retorna as estatísticas de e-mails transacionais agrupadas dia a dia dentro de um período.
  - [`TransactionalEmails.ListScheduledStatus`](methods/transactionalemails.md#transactionalemailslistscheduledstatus): Consulta o andamento de e-mails transacionais agendados usando o identificador do lote ou da mensagem.
  - [`TransactionalEmails.ListTemplates`](methods/transactionalemails.md#transactionalemailslisttemplates): Lista os modelos (templates) de e-mail transacional da conta, com filtros por tipo de editor e situação de ativação.
  - [`TransactionalEmails.PreviewTemplate`](methods/transactionalemails.md#transactionalemailspreviewtemplate): Gera uma prévia renderizada de um modelo de e-mail transacional com variáveis preenchidas, sem enviar nenhum e-mail real ao cliente.
  - [`TransactionalEmails.Send`](methods/transactionalemails.md#transactionalemailssend): Envia um e-mail transacional real (ou agenda o envio) para um ou mais destinatários, usando conteúdo próprio ou um modelo cadastrado. Esta operação envia mensagens reais aos clientes finais e consome créditos de e-mail; nunca é reenviada automaticamente após falha, a menos que você defina IdempotencyKey.
  - [`TransactionalEmails.SendTestTemplate`](methods/transactionalemails.md#transactionalemailssendtesttemplate): Envia um modelo de e-mail transacional para endereços de teste para conferência visual antes de colocá-lo em produção. Esta operação dispara e-mails reais para os endereços informados.
  - [`TransactionalEmails.UnblockContact`](methods/transactionalemails.md#transactionalemailsunblockcontact): Remove um contato da lista de bloqueio ou descadastramento de e-mails transacionais, permitindo que ele volte a receber mensagens.
  - [`TransactionalEmails.UnblockDomain`](methods/transactionalemails.md#transactionalemailsunblockdomain): Remove um domínio da lista de domínios bloqueados para e-mails transacionais, liberando novamente envios para esse domínio.
  - [`TransactionalEmails.UpdateTemplate`](methods/transactionalemails.md#transactionalemailsupdatetemplate): Atualiza as configurações e o conteúdo de um modelo de e-mail transacional existente.
- [TransactionalSMS](methods/transactionalsms.md)
  - [`TransactionalSMS.GetAggregatedReport`](methods/transactionalsms.md#transactionalsmsgetaggregatedreport): Retorna o resumo consolidado das métricas de SMS transacional em um período (envios, entregas e falhas).
  - [`TransactionalSMS.ListEvents`](methods/transactionalsms.md#transactionalsmslistevents): Lista eventos individuais (não agregados) de SMS transacionais, como envios, entregas e rejeições.
  - [`TransactionalSMS.ListReports`](methods/transactionalsms.md#transactionalsmslistreports): Retorna as estatísticas de SMS transacional agrupadas dia a dia dentro de um período.
  - [`TransactionalSMS.Send`](methods/transactionalsms.md#transactionalsmssend): Envia uma mensagem de SMS transacional de forma assíncrona para um número de celular. Esta operação envia um SMS real ao cliente final, consome créditos de SMS e nunca é reenviada automaticamente após falha.
  - [`TransactionalSMS.SendAsync`](methods/transactionalsms.md#transactionalsmssendasync): Envia uma mensagem de SMS transacional para um número de celular pelo endpoint tradicional, retornando contagem de SMS e saldo de créditos. Esta operação envia um SMS real ao cliente final e consome créditos de SMS.
- [TransactionalWhatsApp](methods/transactionalwhatsapp.md)
  - [`TransactionalWhatsApp.ListEvents`](methods/transactionalwhatsapp.md#transactionalwhatsapplistevents): Lista eventos individuais (não agregados) de mensagens transacionais de WhatsApp, como envios, entregas, leituras e falhas.
  - [`TransactionalWhatsApp.Send`](methods/transactionalwhatsapp.md#transactionalwhatsappsend): Envia uma mensagem transacional de WhatsApp para um ou mais números usando texto livre ou um modelo aprovado. Esta operação envia mensagens reais aos clientes finais, consome créditos de WhatsApp e nunca é reenviada automaticamente após falha.
- [Users](methods/users.md)
  - [`Users.CreateCustomRole`](methods/users.md#userscreatecustomrole): Cria um perfil (papel) personalizado de permissões na organização para padronizar o acesso de membros da equipe.
  - [`Users.DeleteCustomRole`](methods/users.md#usersdeletecustomrole): Exclui permanentemente um perfil personalizado de permissões da organização. Esta ação não pode ser desfeita.
  - [`Users.GetCustomRole`](methods/users.md#usersgetcustomrole): Consulta os detalhes e as permissões de um perfil personalizado específico da organização.
  - [`Users.GetPermissions`](methods/users.md#usersgetpermissions): Consulta as permissões atualmente atribuídas a um usuário da organização pelo seu endereço de e-mail.
  - [`Users.ListCustomRoles`](methods/users.md#userslistcustomroles): Lista os perfis personalizados de permissões cadastrados na organização, com suporte a busca e paginação.
  - [`Users.ListInvited`](methods/users.md#userslistinvited): Lista todos os usuários convidados e ativos vinculados à organização.
  - [`Users.ResendOrCancelInvitation`](methods/users.md#usersresendorcancelinvitation): Reenvia o e-mail de convite ou cancela um convite pendente de acesso à organização. Quando usada para reenviar, esta operação dispara um novo e-mail real ao usuário convidado.
  - [`Users.RevokePermission`](methods/users.md#usersrevokepermission): Revoga imediatamente o acesso e as permissões de um usuário na organização, retirando-o da conta.
  - [`Users.SendInvitation`](methods/users.md#userssendinvitation): Envia um convite por e-mail para um novo usuário entrar na organização com as permissões ou perfil escolhidos. Esta operação dispara um e-mail real de convite ao destinatário.
  - [`Users.UpdateCustomRole`](methods/users.md#usersupdatecustomrole): Atualiza o nome e o conjunto de permissões de um perfil personalizado existente na organização.
  - [`Users.UpdatePermission`](methods/users.md#usersupdatepermission): Atualiza as permissões ou o perfil personalizado de um usuário que já faz parte da organização.
- [Wallet](methods/wallet.md)
  - [`Wallet.GetPassInstallURL`](methods/wallet.md#walletgetpassinstallurl): Gera ou obtém o link de instalação de um cartão de carteira digital (Apple Wallet ou Google Wallet) para um contato específico.
  - [`Wallet.RedeemPass`](methods/wallet.md#walletredeempass): Registra a leitura ou o resgate de um cartão de carteira digital instalado pelo cliente, podendo gravar o valor gasto e dados do atendimento. Esta operação movimenta registros de fidelidade e consumo do cliente.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.Create`](methods/webhooks.md#webhookscreate): Cria um novo webhook na conta para que a Brevo envie notificações automáticas ao seu servidor sempre que os eventos escolhidos acontecerem.
  - [`Webhooks.Delete`](methods/webhooks.md#webhooksdelete): Exclui permanentemente um webhook da conta, interrompendo o envio de notificações para esse endereço. Esta ação não pode ser desfeita.
  - [`Webhooks.Export`](methods/webhooks.md#webhooksexport): Solicita a exportação em segundo plano do histórico de eventos de webhooks em formato CSV, enviando o link do arquivo quando ficar pronto.
  - [`Webhooks.Get`](methods/webhooks.md#webhooksget): Consulta os detalhes e a configuração atual de um webhook específico.
  - [`Webhooks.List`](methods/webhooks.md#webhookslist): Lista todos os webhooks cadastrados na conta, com opção de filtrar por tipo.
  - [`Webhooks.Update`](methods/webhooks.md#webhooksupdate): Atualiza a configuração de um webhook existente, como URL de destino, eventos escutados, autenticação e cabeçalhos.
- [WhatsAppCampaigns](methods/whatsappcampaigns.md)
  - [`WhatsAppCampaigns.Create`](methods/whatsappcampaigns.md#whatsappcampaignscreate): Cria e agenda (ou dispara) uma campanha de WhatsApp usando um modelo aprovado para os segmentos e listas selecionados. Esta operação envia mensagens reais aos clientes finais e consome créditos de WhatsApp.
  - [`WhatsAppCampaigns.CreateTemplate`](methods/whatsappcampaigns.md#whatsappcampaignscreatetemplate): Cria um novo modelo (template) de mensagem para campanhas de WhatsApp, com texto, idioma, categoria e mídia opcional no cabeçalho.
  - [`WhatsAppCampaigns.Delete`](methods/whatsappcampaigns.md#whatsappcampaignsdelete): Exclui permanentemente uma campanha de WhatsApp da conta. Esta ação não pode ser desfeita.
  - [`WhatsAppCampaigns.Get`](methods/whatsappcampaigns.md#whatsappcampaignsget): Consulta os detalhes e resultados de uma campanha de WhatsApp específica.
  - [`WhatsAppCampaigns.GetConfig`](methods/whatsappcampaigns.md#whatsappcampaignsgetconfig): Consulta as informações de configuração da sua conta de WhatsApp Business integrada à Brevo.
  - [`WhatsAppCampaigns.List`](methods/whatsappcampaigns.md#whatsappcampaignslist): Lista todas as campanhas de WhatsApp criadas na conta.
  - [`WhatsAppCampaigns.ListTemplates`](methods/whatsappcampaigns.md#whatsappcampaignslisttemplates): Lista os modelos (templates) de WhatsApp cadastrados na conta, podendo filtrar pela origem do modelo.
  - [`WhatsAppCampaigns.SubmitTemplateApproval`](methods/whatsappcampaigns.md#whatsappcampaignssubmittemplateapproval): Envia um modelo de WhatsApp já criado para revisão e aprovação antes que ele possa ser usado em campanhas reais.
  - [`WhatsAppCampaigns.Update`](methods/whatsappcampaigns.md#whatsappcampaignsupdate): Atualiza uma campanha de WhatsApp existente, permitindo alterar nome, status, público-alvo ou reagendar o horário de envio.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAPIKey`](#withapikey): Configura a chave de API v3 da Brevo enviada no cabeçalho HTTP api-key; o SDK nunca envia essa chave para outros domínios em redirecionamentos.
  - [`WithAuth`](#withauth): Define um autenticador personalizado aplicado em todas as tentativas de requisição do cliente.
  - [`WithBaseURL`](#withbaseurl): Substitui a URL base da API Brevo usada pelo cliente. Aceita apenas HTTPS, com exceção de endereços locais (localhost, 127.0.0.0/8 e ::1), e recusa credenciais, query string ou fragmentos na URL.
  - [`WithHTTPClient`](#withhttpclient): Define o http.Client base usado nas requisições da API. O SDK faz uma cópia interna para nunca alterar o cliente original, preservando Transport e Jar, mas controlando Timeout (via WithTimeout) e redirecionamentos.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente, recusando nomes ou valores inválidos e cabeçalhos reservados (Authorization, api-key, partner-key, Host e Content-Length).
  - [`WithLogger`](#withlogger): Configura um logger estruturado (*slog.Logger) que registra resumos das requisições em nível Debug sem expor cabeçalhos, corpos nem parâmetros de consulta.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes que o cliente aceita ler do corpo de uma resposta HTTP antes de interromper com ErrResponseTooLarge.
  - [`WithPartnerKey`](#withpartnerkey): Configura a chave de parceiro (Conta Master) da Brevo enviada no cabeçalho partner-key exclusivamente nos endpoints /corporate/*.
  - [`WithRetry`](#withretry): Configura a política de novas tentativas usada pelo cliente em falhas temporárias de requisições de leitura idempotentes e envios de e-mail transacional com idempotência explícita.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa cobrindo o envio da requisição e a leitura da resposta; em uploads e downloads em fluxo contínuo, funciona como tempo máximo de inatividade reiniciado a cada bloco transferido.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão enviado pelo SDK (brevo-go/<versão>).
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Autentica uma requisição de webhook recebida da Brevo com VerifyWebhook e decodifica o corpo JSON em um WebhookEvent tipado, preservando campos e eventos desconhecidos em Extra e Raw.
  - [`VerifyWebhook`](#verifywebhook): Autentica uma requisição de webhook da Brevo aplicando todos os verificadores configurados em opts. Como a Brevo não assina webhooks com HMAC, exige pelo menos um mecanismo de proteção ativo.
  - [`WithWebhookAllowedCIDRs`](#withwebhookallowedcidrs): Restringe a aceitação de webhooks a requisições vindas de endereços IP contidos em pelo menos uma faixa CIDR informada; deve ser combinada com WithWebhookRemoteAddr.
  - [`WithWebhookBasicAuth`](#withwebhookbasicauth): Exige que o webhook chegue com cabeçalho Authorization Basic correspondente ao usuário e senha configurados, comparados em tempo constante.
  - [`WithWebhookBearerToken`](#withwebhookbearertoken): Exige que o webhook chegue com cabeçalho Authorization Bearer idêntico ao token configurado, comparado em tempo constante.
  - [`WithWebhookRemoteAddr`](#withwebhookremoteaddr): Informa o endereço IP de origem da requisição (ou texto host:porta como http.Request.RemoteAddr) que será verificado contra as faixas configuradas em WithWebhookAllowedCIDRs.
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador que envia a chave de API em um cabeçalho HTTP escolhido por você em cada requisição.
  - [`APIKeyQuery`](#apikeyquery): Cria um autenticador que envia a chave de API como parâmetro de consulta na URL de cada requisição.
  - [`BasicAuth`](#basicauth): Cria um autenticador que adiciona credenciais HTTP Basic (usuário e senha) no cabeçalho Authorization de cada requisição.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que envia um token fixo no cabeçalho Authorization no formato Bearer.
  - [`ClientCredentials`](#clientcredentials): Cria uma fonte de tokens OAuth 2.0 (fluxo client_credentials) segura para uso simultâneo, com cache em memória e renovação única compartilhada entre chamadas concorrentes.
  - [`ContactEmail`](#contactemail): Cria um identificador de contato baseado no endereço de e-mail, já escapado corretamente para uso nas rotas de contatos.
  - [`ContactExternalID`](#contactexternalid): Cria um identificador de contato baseado no identificador externo (ext_id) usado para integrar a Brevo ao seu sistema.
  - [`ContactID`](#contactid): Cria um identificador de contato baseado no número inteiro interno atribuído pela Brevo.
  - [`ContactLandline`](#contactlandline): Cria um identificador de contato baseado no número de telefone fixo cadastrado na Brevo.
  - [`ContactPhone`](#contactphone): Cria um identificador de contato baseado no número de celular ou SMS cadastrado na Brevo.
  - [`ContactWhatsApp`](#contactwhatsapp): Cria um identificador de contato baseado no número de WhatsApp cadastrado na Brevo.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas usada por NewClient: até 3 tentativas no total com espera exponencial entre 200 ms e 5 segundos.
  - [`NewClient`](#newclient): Cria um novo cliente da API Brevo configurado com as opções informadas, sem modificar o http.Client fornecido pelo chamador e sem usar http.DefaultClient.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente da API Brevo lendo as variáveis de ambiente BREVO_API_KEY, BREVO_PARTNER_KEY, BREVO_BASE_URL e BREVO_TIMEOUT, permitindo sobrescrever qualquer valor com opções explícitas.
  - [`NewSecret`](#newsecret): Encapsula uma credencial em texto no tipo Secret para reduzir o risco de exposição acidental em logs, fmt ou serialização JSON.
  - [`NoRetry`](#noretry): Devolve uma política de novas tentativas que executa cada requisição apenas uma vez, desativando qualquer repetição automática.
  - [`Null`](#null): Cria um valor Nullable que representa explicitamente null no JSON, útil quando você precisa limpar um campo na API em vez de omiti-lo.
  - [`ParseDecimal`](#parsedecimal): Valida e normaliza um texto numérico em base 10 como Decimal, evitando imprecisões de ponto flutuante em preços, descontos e saldos.
  - [`Some`](#some): Cria um valor Nullable preenchido com um dado concreto, indicando que o campo deve ser enviado com esse valor no JSON.
  - [`TokenAuth`](#tokenauth): Cria um autenticador que obtém um token Bearer de uma TokenSource a cada tentativa. Se a API responder HTTP 401, descarta o token em cache e repete uma vez apenas operações de leitura idempotentes.
  - [`WithPollInterval`](#withpollinterval): Define o intervalo de espera entre consultas de status ao aguardar um processo assíncrono terminar; valores menores ou iguais a zero mantêm o intervalo padrão.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAPIKey

Configura a chave de API v3 da Brevo enviada no cabeçalho HTTP api-key; o SDK nunca envia essa chave para outros domínios em redirecionamentos.

**Quando usar:** Na inicialização padrão do cliente quando a aplicação já tem a chave da conta em memória ou vinda de um cofre de segredos.

```go
func WithAPIKey(key Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de API v3 da conta Brevo encapsulada em Secret. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(brevo.WithAPIKey(brevo.NewSecret("demo-api-key")))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithAuth

Define um autenticador personalizado aplicado em todas as tentativas de requisição do cliente.

**Quando usar:** Quando a integração usa uma estratégia de autenticação própria ou diferente da chave padrão de API.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator (como BearerAuth, BasicAuth, APIKeyHeader ou TokenAuth) usada pelo cliente. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
auth := brevo.BearerAuth(brevo.NewSecret("demo-bearer-token"))
c, err := brevo.NewClient(brevo.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithBaseURL

Substitui a URL base da API Brevo usada pelo cliente. Aceita apenas HTTPS, com exceção de endereços locais (localhost, 127.0.0.0/8 e ::1), e recusa credenciais, query string ou fragmentos na URL.

**Quando usar:** Em testes automatizados contra um servidor simulado local ou ao apontar para um proxy interno controlado.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | Endereço base alternativo da API (útil para testes com servidor falso ou proxy controlado). |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithBaseURL("http://127.0.0.1:8080/v3"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHTTPClient

Define o http.Client base usado nas requisições da API. O SDK faz uma cópia interna para nunca alterar o cliente original, preservando Transport e Jar, mas controlando Timeout (via WithTimeout) e redirecionamentos.

**Quando usar:** Para reaproveitar transporte HTTP personalizado, certificados próprios ou proxy corporativo nas chamadas à API.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Ponteiro para o http.Client cujos Transport e Jar servirão de base para as chamadas do SDK. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
hc := &http.Client{Transport: http.DefaultTransport}
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithHTTPClient(hc),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente, recusando nomes ou valores inválidos e cabeçalhos reservados (Authorization, api-key, partner-key, Host e Content-Length).

**Quando usar:** Quando todas as chamadas do cliente precisam levar um cabeçalho extra de rastreamento ou identificação interna.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP adicional enviado em toda requisição. |
| `value` | `string` | Sim | Conteúdo do cabeçalho HTTP adicional enviado em toda requisição. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithHeader("X-App-Source", "billing-worker"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithLogger

Configura um logger estruturado (*slog.Logger) que registra resumos das requisições em nível Debug sem expor cabeçalhos, corpos nem parâmetros de consulta.

**Quando usar:** Para habilitar registros estruturados de depuração das chamadas HTTP sem vazar credenciais nem dados sensíveis.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger que receberá os logs de depuração das chamadas HTTP. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithLogger(logger),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithMaxResponseBytes

Define o limite máximo de bytes que o cliente aceita ler do corpo de uma resposta HTTP antes de interromper com ErrResponseTooLarge.

**Quando usar:** Para limitar o consumo de memória ao receber respostas grandes ou proteger serviços com restrição rígida de recursos.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Número máximo de bytes permitidos na leitura do corpo de cada resposta da API. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithMaxResponseBytes(2<<20),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithPartnerKey

Configura a chave de parceiro (Conta Master) da Brevo enviada no cabeçalho partner-key exclusivamente nos endpoints /corporate/*.

**Quando usar:** Em contas corporativas com subcontas, para autenticar operações administrativas exclusivas de Conta Master.

```go
func WithPartnerKey(key Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de parceiro da Conta Master Brevo encapsulada em Secret. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithPartnerKey(brevo.NewSecret("demo-partner-key")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithRetry

Configura a política de novas tentativas usada pelo cliente em falhas temporárias de requisições de leitura idempotentes e envios de e-mail transacional com idempotência explícita.

**Quando usar:** Para ajustar a quantidade de novas tentativas e os intervalos de espera diante de instabilidades temporárias de rede.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total de tentativas permitidas, incluindo a primeira chamada (1 desativa novas tentativas). |
| `policy.MinDelay` | `time.Duration` | Não | Tempo base inicial usado no cálculo de espera exponencial entre tentativas. |
| `policy.MaxDelay` | `time.Duration` | Não | Tempo máximo de espera entre tentativas, inclusive ao respeitar o cabeçalho Retry-After. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
policy := brevo.RetryPolicy{
	MaxAttempts: 4,
	MinDelay:    250 * time.Millisecond,
	MaxDelay:    4 * time.Second,
}
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithRetry(policy),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithTimeout

Define o tempo limite por tentativa cobrindo o envio da requisição e a leitura da resposta; em uploads e downloads em fluxo contínuo, funciona como tempo máximo de inatividade reiniciado a cada bloco transferido.

**Quando usar:** Para definir um prazo máximo por tentativa alinhado ao SLA da sua aplicação.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima permitida para cada tentativa de requisição ou para inatividade durante transferências. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão enviado pelo SDK (brevo-go/<versão>).

**Quando usar:** Para identificar o nome e a versão da sua aplicação nos registros de acesso e suporte técnico.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto de identificação da sua aplicação enviado no cabeçalho HTTP User-Agent. |

**Retorno:** `Option`. Retorna uma Option para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("demo-api-key")),
	brevo.WithUserAgent("minha-app/1.0"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

## Webhooks

### ParseWebhook

Autentica uma requisição de webhook recebida da Brevo com VerifyWebhook e decodifica o corpo JSON em um WebhookEvent tipado, preservando campos e eventos desconhecidos em Extra e Raw.

**Quando usar:** No handler HTTP que recebe notificações da Brevo, para validar a autenticidade da chamada e ler os dados do evento em um único passo.

```go
func ParseWebhook(payload []byte, header http.Header, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes enviado no POST do webhook pela Brevo. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos na requisição do webhook para conferência da autenticação. |
| `opts` | `...WebhookOption` | Não | Opções de verificação do webhook (pelo menos um verificador entre Bearer, Basic ou faixas CIDR precisa ser informado). |

**Retorno:** `(WebhookEvent, error)`. Retorna o evento decodificado em WebhookEvent e um eventual erro de autenticação ou leitura do JSON.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Event` | `WebhookEventType` | Tipo do evento notificado pela Brevo, como delivered ou click. |
| `Email` | `string` | Endereço de e-mail do destinatário ou contato envolvido no evento, quando presente. |
| `ID` | `int64` | Identificador numérico do evento ou do contato informado no payload, quando presente. |
| `Date` | `string` | Texto de data formatada enviado pela Brevo no evento, quando presente. |
| `Timestamp` | `int64` | Carimbo de data Unix (campo ts_event) em segundos indicando o instante do evento, quando presente. |
| `TS` | `int64` | Carimbo de data Unix legado (campo ts) em segundos, quando presente. |
| `MessageID` | `string` | Identificador SMTP da mensagem (message-id) relacionada ao evento, quando presente. |
| `Tag` | `string` | Etiqueta única associada ao e-mail que gerou o evento, quando presente. |
| `Tags` | `[]string` | Lista de múltiplas etiquetas associadas ao e-mail, quando presentes. |
| `TemplateID` | `int64` | Identificador numérico do modelo da Brevo usado no envio, quando presente. |
| `Subject` | `string` | Assunto do e-mail relacionado ao evento, quando presente. |
| `Link` | `string` | Endereço web clicado pelo destinatário em eventos de clique, quando presente. |
| `Reason` | `string` | Motivo detalhado de rejeição, bloqueio, bounce ou erro, quando presente. |
| `SendingIP` | `string` | Endereço IP utilizado para enviar a mensagem que gerou o evento, quando presente. |
| `SMS` | `string` | Número de telefone do destinatário em eventos de SMS, quando presente. |
| `CampaignID` | `int64` | Identificador numérico da campanha associado a eventos de marketing, quando presente. |
| `CampaignName` | `string` | Nome da campanha associado a eventos de marketing, quando presente. |
| `ListID` | `[]int64` | Identificadores das listas de contatos associadas ao evento, quando presentes. |

**Erros para tratar:**

- `ErrWebhookNoVerifier`: Retornado quando nenhum verificador (WithWebhookBearerToken, WithWebhookBasicAuth ou WithWebhookAllowedCIDRs) foi configurado.
- `ErrWebhookUnauthorized`: Retornado quando a requisição falha na conferência de token Bearer, autenticação Basic ou faixa de IP permitida.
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
payload, err := io.ReadAll(r.Body)
if err != nil {
	return err
}
event, err := brevo.ParseWebhook(
	payload,
	r.Header,
	brevo.WithWebhookBearerToken(brevo.NewSecret("segredo-webhook-exemplo")),
)
if err != nil {
	return err
}
fmt.Println(event.Event, event.Email)
```

### VerifyWebhook

Autentica uma requisição de webhook da Brevo aplicando todos os verificadores configurados em opts. Como a Brevo não assina webhooks com HMAC, exige pelo menos um mecanismo de proteção ativo.

**Quando usar:** Logo na entrada do endpoint HTTP que recebe eventos da Brevo, para recusar chamadas não autorizadas antes de processar o corpo.

```go
func VerifyWebhook(header http.Header, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos na requisição do webhook. |
| `opts` | `...WebhookOption` | Não | Opções de verificação do webhook; quando vários verificadores são informados, todos precisam passar. |

**Retorno:** `error`. Retorna nil se todos os verificadores configurados passarem, ou um erro caso falte verificador ou a autenticação falhe.

**Erros para tratar:**

- `ErrWebhookNoVerifier`: Retornado quando nenhum verificador (WithWebhookBearerToken, WithWebhookBasicAuth ou WithWebhookAllowedCIDRs) foi configurado.
- `ErrWebhookUnauthorized`: Retornado quando a requisição não atende ao token Bearer, às credenciais Basic ou às faixas CIDR configuradas.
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
err := brevo.VerifyWebhook(r.Header, brevo.WithWebhookBearerToken(brevo.NewSecret("webhook-token")))
if err != nil {
	return err
}
fmt.Println("webhook autenticado")
```

### WithWebhookAllowedCIDRs

Restringe a aceitação de webhooks a requisições vindas de endereços IP contidos em pelo menos uma faixa CIDR informada; deve ser combinada com WithWebhookRemoteAddr.

**Quando usar:** Quando o servidor de webhooks só deve aceitar entregas originadas de faixas de IP autorizadas.

```go
func WithWebhookAllowedCIDRs(prefixes ...netip.Prefix) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `prefixes` | `...netip.Prefix` | Não | Lista de faixas de IP em notação CIDR (netip.Prefix) autorizadas a entregar webhooks ao seu servidor. |

**Retorno:** `WebhookOption`. Retorna uma WebhookOption para ser passada a VerifyWebhook ou ParseWebhook.

**Exemplo:**

```go
prefix, err := netip.ParsePrefix("198.51.100.0/24")
if err != nil {
	return err
}
err = brevo.VerifyWebhook(
	r.Header,
	brevo.WithWebhookAllowedCIDRs(prefix),
	brevo.WithWebhookRemoteAddr(r.RemoteAddr),
)
if err != nil {
	return err
}
fmt.Println("origem autorizada")
```

### WithWebhookBasicAuth

Exige que o webhook chegue com cabeçalho Authorization Basic correspondente ao usuário e senha configurados, comparados em tempo constante.

**Quando usar:** Se o webhook foi configurado na Brevo para enviar usuário e senha via autenticação básica HTTP.

```go
func WithWebhookBasicAuth(username string, password Secret) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `username` | `string` | Sim | Nome de usuário esperado na autenticação HTTP Basic do webhook. |
| `password` | `Secret` | Sim | Senha esperada na autenticação HTTP Basic do webhook, encapsulada em Secret. |

**Retorno:** `WebhookOption`. Retorna uma WebhookOption para ser passada a VerifyWebhook ou ParseWebhook.

**Exemplo:**

```go
err := brevo.VerifyWebhook(
	r.Header,
	brevo.WithWebhookBasicAuth("webhook-user", brevo.NewSecret("webhook-pass")),
)
if err != nil {
	return err
}
fmt.Println("webhook autenticado")
```

### WithWebhookBearerToken

Exige que o webhook chegue com cabeçalho Authorization Bearer idêntico ao token configurado, comparado em tempo constante.

**Quando usar:** Se o webhook foi configurado na Brevo para enviar um token fixo no cabeçalho de autorização.

```go
func WithWebhookBearerToken(token Secret) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token Bearer secreto esperado no cabeçalho Authorization do webhook, encapsulado em Secret. |

**Retorno:** `WebhookOption`. Retorna uma WebhookOption para ser passada a VerifyWebhook ou ParseWebhook.

**Exemplo:**

```go
err := brevo.VerifyWebhook(
	r.Header,
	brevo.WithWebhookBearerToken(brevo.NewSecret("webhook-token")),
)
if err != nil {
	return err
}
fmt.Println("webhook autenticado")
```

### WithWebhookRemoteAddr

Informa o endereço IP de origem da requisição (ou texto host:porta como http.Request.RemoteAddr) que será verificado contra as faixas configuradas em WithWebhookAllowedCIDRs.

**Quando usar:** Ao validar webhooks por faixa de IP, informando o endereço de origem da requisição recebida pelo servidor.

```go
func WithWebhookRemoteAddr(addr string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `addr` | `string` | Sim | Endereço IP ou par host:porta do cliente que enviou o webhook (use cabeçalhos de proxy apenas se o proxy descartar valores não confiáveis). |

**Retorno:** `WebhookOption`. Retorna uma WebhookOption para ser passada a VerifyWebhook ou ParseWebhook.

**Exemplo:**

```go
prefix, err := netip.ParsePrefix("198.51.100.0/24")
if err != nil {
	return err
}
err = brevo.VerifyWebhook(
	r.Header,
	brevo.WithWebhookRemoteAddr(r.RemoteAddr),
	brevo.WithWebhookAllowedCIDRs(prefix),
)
if err != nil {
	return err
}
fmt.Println("ip verificado")
```

## Funções auxiliares

### APIKeyHeader

Cria um autenticador que envia a chave de API em um cabeçalho HTTP escolhido por você em cada requisição.

**Quando usar:** Indicado ao integrar com um proxy ou ambiente intermediário que espera a credencial em um cabeçalho HTTP diferente do padrão.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP que levará a chave em cada requisição enviada à API. |
| `key` | `Secret` | Sim | Chave secreta de autenticação encapsulada em Secret para evitar vazamento em logs. |

**Retorno:** `Authenticator`. Retorna um autenticador pronto para ser passado ao cliente com WithAuth.

**Exemplo:**

```go
auth := brevo.APIKeyHeader("X-Custom-Key", brevo.NewSecret("chave-exemplo"))
customClient, err := brevo.NewClient(brevo.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### APIKeyQuery

Cria um autenticador que envia a chave de API como parâmetro de consulta na URL de cada requisição.

**Quando usar:** Útil quando um gateway corporativo exige que a chave de acesso seja repassada na string de consulta da URL.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do parâmetro de consulta adicionado ao endereço da requisição HTTP. |
| `key` | `Secret` | Sim | Chave secreta de autenticação encapsulada em Secret para proteger o valor em memória e logs. |

**Retorno:** `Authenticator`. Retorna um autenticador pronto para ser passado ao cliente com WithAuth.

**Exemplo:**

```go
auth := brevo.APIKeyQuery("api_key", brevo.NewSecret("chave-exemplo"))
customClient, err := brevo.NewClient(brevo.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### BasicAuth

Cria um autenticador que adiciona credenciais HTTP Basic (usuário e senha) no cabeçalho Authorization de cada requisição.

**Quando usar:** Recomendado quando o cliente conversa com um servidor intermediário ou ambiente de testes protegido por usuário e senha HTTP.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário enviado na autenticação HTTP Basic. |
| `pass` | `Secret` | Sim | Senha secreta usada na autenticação HTTP Basic, encapsulada em Secret. |

**Retorno:** `Authenticator`. Retorna um autenticador pronto para ser passado ao cliente com WithAuth.

**Exemplo:**

```go
auth := brevo.BasicAuth("usuario-exemplo", brevo.NewSecret("senha-exemplo"))
customClient, err := brevo.NewClient(brevo.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### BearerAuth

Cria um autenticador que envia um token fixo no cabeçalho Authorization no formato Bearer.

**Quando usar:** Útil ao autenticar requisições com um token portador fixo emitido por um provedor externo ou gateway interno.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token secreto enviado no cabeçalho Authorization com o prefixo Bearer, encapsulado em Secret. |

**Retorno:** `Authenticator`. Retorna um autenticador pronto para ser passado ao cliente com WithAuth.

**Exemplo:**

```go
auth := brevo.BearerAuth(brevo.NewSecret("token-exemplo"))
customClient, err := brevo.NewClient(brevo.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### ClientCredentials

Cria uma fonte de tokens OAuth 2.0 (fluxo client_credentials) segura para uso simultâneo, com cache em memória e renovação única compartilhada entre chamadas concorrentes.

**Quando usar:** Apropriado em serviços de retaguarda que precisam obter e renovar tokens OAuth automaticamente sem intervenção humana.

```go
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | Endereço do endpoint de emissão de tokens OAuth 2.0 (exige HTTPS, exceto em localhost ou loopback, sem credenciais, query ou fragmento). |
| `cfg.ClientID` | `string` | Não | Identificador do cliente OAuth 2.0 emitido pelo provedor de autenticação. |
| `cfg.ClientSecret` | `Secret` | Não | Segredo do cliente OAuth 2.0 encapsulado em Secret para proteção contra vazamento em logs. |
| `cfg.Scopes` | `[]string` | Não | Lista opcional de escopos de permissão OAuth 2.0 solicitados na emissão do token. |
| `cfg.AuthInBody` | `bool` | Não | Quando verdadeiro, envia client_id e client_secret no corpo do formulário em vez de usar o cabeçalho HTTP Basic. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional usado nas requisições ao servidor de tokens; ele é copiado internamente e nunca modificado. |
| `cfg.Timeout` | `time.Duration` | Não | Tempo máximo de espera por cada requisição ao servidor de tokens; quando zero, usa 30 segundos. |
| `cfg.ExpirySkew` | `time.Duration` | Não | Antecedência com que o token em cache é renovado antes de vencer; quando zero, usa o padrão de 30 segundos. |
| `cfg.MaxResponseBytes` | `int64` | Não | Tamanho máximo em bytes aceito no corpo da resposta do servidor de tokens; quando zero, usa 1 MiB. |
| `cfg.Now` | `func() time.Time` | Não | Função opcional que devolve a hora atual, útil principalmente em testes automatizados; quando nula, usa time.Now. |

**Retorno:** `(TokenSource, error)`. Retorna uma fonte de tokens TokenSource pronta para uso com TokenAuth e um eventual erro de validação da configuração.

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
src, err := brevo.ClientCredentials(brevo.ClientCredentialsConfig{
	TokenURL:     "https://auth.example.com/oauth/token",
	ClientID:     "cliente-exemplo",
	ClientSecret: brevo.NewSecret("segredo-exemplo"),
	Scopes:       []string{"read", "write"},
})
if err != nil {
	return err
}
fmt.Println(src != nil)
```

### ContactEmail

Cria um identificador de contato baseado no endereço de e-mail, já escapado corretamente para uso nas rotas de contatos.

**Quando usar:** Usado sempre que a aplicação identifica o contato pelo endereço de e-mail ao consultar, atualizar ou remover cadastros.

```go
func ContactEmail(email string) ContactIdentifier
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `email` | `string` | Sim | Endereço de e-mail do contato cadastrado na Brevo. |

**Retorno:** `ContactIdentifier`. Retorna um ContactIdentifier configurado para buscar ou alterar o contato pelo e-mail.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Texto bruto do identificador enviado no segmento da URL da requisição. |
| `Type` | `ContactIdentifierType` | Tipo opcional do identificador enviado no parâmetro identifierType, correspondente a Value. |

**Exemplo:**

```go
id := brevo.ContactEmail("ana@example.com")
contact, _, err := client.Contacts.Get(ctx, id, nil)
if err != nil {
	return err
}
fmt.Println(contact.ID, contact.Email)
```

### ContactExternalID

Cria um identificador de contato baseado no identificador externo (ext_id) usado para integrar a Brevo ao seu sistema.

**Quando usar:** Ideal quando a base interna sincroniza contatos usando a chave primária do próprio sistema em vez do e-mail.

```go
func ContactExternalID(extID string) ContactIdentifier
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `extID` | `string` | Sim | Identificador externo do contato vindo do seu banco de dados ou ERP. |

**Retorno:** `ContactIdentifier`. Retorna um ContactIdentifier configurado para localizar o contato pelo identificador externo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Texto bruto do identificador enviado no segmento da URL da requisição. |
| `Type` | `ContactIdentifierType` | Tipo opcional do identificador enviado no parâmetro identifierType, correspondente a Value. |

**Exemplo:**

```go
id := brevo.ContactExternalID("usr-4092")
contact, _, err := client.Contacts.Get(ctx, id, nil)
if err != nil {
	return err
}
fmt.Println(contact.ID, contact.Email)
```

### ContactID

Cria um identificador de contato baseado no número inteiro interno atribuído pela Brevo.

**Quando usar:** Apropriado quando o fluxo já recebeu o código numérico interno retornado pela Brevo em uma operação anterior.

```go
func ContactID(id int64) ContactIdentifier
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `int64` | Sim | Número identificador positivo do contato na Brevo. |

**Retorno:** `ContactIdentifier`. Retorna um ContactIdentifier configurado para localizar o contato pelo identificador numérico da Brevo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Texto bruto do identificador enviado no segmento da URL da requisição. |
| `Type` | `ContactIdentifierType` | Tipo opcional do identificador enviado no parâmetro identifierType, correspondente a Value. |

**Exemplo:**

```go
id := brevo.ContactID(101)
contact, _, err := client.Contacts.Get(ctx, id, nil)
if err != nil {
	return err
}
fmt.Println(contact.ID, contact.Email)
```

### ContactLandline

Cria um identificador de contato baseado no número de telefone fixo cadastrado na Brevo.

**Quando usar:** Serve para localizar ou atualizar cadastros identificados por telefone fixo em operações que usam esse canal.

```go
func ContactLandline(landline string) ContactIdentifier
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `landline` | `string` | Sim | Número de telefone fixo do contato. |

**Retorno:** `ContactIdentifier`. Retorna um ContactIdentifier configurado para localizar o contato pelo telefone fixo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Texto bruto do identificador enviado no segmento da URL da requisição. |
| `Type` | `ContactIdentifierType` | Tipo opcional do identificador enviado no parâmetro identifierType, correspondente a Value. |

**Exemplo:**

```go
id := brevo.ContactLandline("+15550101")
contact, _, err := client.Contacts.Get(ctx, id, nil)
if err != nil {
	return err
}
fmt.Println(contact.ID)
```

### ContactPhone

Cria um identificador de contato baseado no número de celular ou SMS cadastrado na Brevo.

**Quando usar:** Indicado em fluxos centrados em SMS nos quais o cliente é localizado pelo número de celular cadastrado.

```go
func ContactPhone(phone string) ContactIdentifier
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `phone` | `string` | Sim | Número de celular ou SMS do contato. |

**Retorno:** `ContactIdentifier`. Retorna um ContactIdentifier configurado para localizar o contato pelo número de telefone ou SMS.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Texto bruto do identificador enviado no segmento da URL da requisição. |
| `Type` | `ContactIdentifierType` | Tipo opcional do identificador enviado no parâmetro identifierType, correspondente a Value. |

**Exemplo:**

```go
id := brevo.ContactPhone("+15550100")
contact, _, err := client.Contacts.Get(ctx, id, nil)
if err != nil {
	return err
}
fmt.Println(contact.ID)
```

### ContactWhatsApp

Cria um identificador de contato baseado no número de WhatsApp cadastrado na Brevo.

**Quando usar:** Útil ao buscar ou alterar dados de um cliente atendido pelo número de WhatsApp sem depender do e-mail.

```go
func ContactWhatsApp(whatsapp string) ContactIdentifier
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `whatsapp` | `string` | Sim | Número de WhatsApp do contato. |

**Retorno:** `ContactIdentifier`. Retorna um ContactIdentifier configurado para localizar o contato pelo número de WhatsApp.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Texto bruto do identificador enviado no segmento da URL da requisição. |
| `Type` | `ContactIdentifierType` | Tipo opcional do identificador enviado no parâmetro identifierType, correspondente a Value. |

**Exemplo:**

```go
id := brevo.ContactWhatsApp("+15550102")
contact, _, err := client.Contacts.Get(ctx, id, nil)
if err != nil {
	return err
}
fmt.Println(contact.ID)
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas usada por NewClient: até 3 tentativas no total com espera exponencial entre 200 ms e 5 segundos.

**Quando usar:** Partir da configuração padrão de novas tentativas da biblioteca e ajustar apenas o limite ou o intervalo ao criar o cliente.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Retorna a estrutura RetryPolicy com os valores padrão do SDK.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas permitidas, incluindo a primeira chamada (usar 1 desativa novas tentativas). |
| `MinDelay` | `time.Duration` | Tempo base de espera usado no cálculo de backoff exponencial entre tentativas. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera permitido entre tentativas, inclusive ao respeitar o cabeçalho Retry-After. |

**Exemplo:**

```go
policy := brevo.DefaultRetryPolicy()
fmt.Println(policy.MaxAttempts, policy.MinDelay, policy.MaxDelay)
```

### NewClient

Cria um novo cliente da API Brevo configurado com as opções informadas, sem modificar o http.Client fornecido pelo chamador e sem usar http.DefaultClient.

**Quando usar:** Na inicialização da sua aplicação, quando você quer montar o cliente com credenciais vindas de um cofre, configurações explícitas de tempo limite ou transporte próprio.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista variável de funções Option (como WithAPIKey, WithTimeout ou WithRetry) que configuram o comportamento do cliente. |

**Retorno:** `(*Client, error)`. Retorna o ponteiro para o Client pronto para uso e um eventual erro de validação das opções.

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
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("xkeysib-exemplo-ficticio")),
	brevo.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente da API Brevo lendo as variáveis de ambiente BREVO_API_KEY, BREVO_PARTNER_KEY, BREVO_BASE_URL e BREVO_TIMEOUT, permitindo sobrescrever qualquer valor com opções explícitas.

**Quando usar:** Em serviços implantados em contêineres ou ambientes serverless que já recebem chave de API e parâmetros de conexão por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas opcionais que têm prioridade sobre as variáveis de ambiente lidas. |

**Retorno:** `(*Client, error)`. Retorna o ponteiro para o Client configurado e um eventual erro caso falte credencial ou alguma variável seja inválida.

**Erros para tratar:**

- `ErrMissingCredentials`: Retornado quando nem BREVO_API_KEY, nem BREVO_PARTNER_KEY, nem uma opção explícita de autenticação foi fornecida.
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
c, err := brevo.NewClientFromEnv(
	brevo.WithTimeout(20 * time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewSecret

Encapsula uma credencial em texto no tipo Secret para reduzir o risco de exposição acidental em logs, fmt ou serialização JSON.

**Quando usar:** Sempre que precisar carregar uma chave de API, chave de parceiro ou senha de webhook no código sem expor o valor real em logs ou mensagens de depuração.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível da credencial (como chave de API, senha ou token) que será protegido. |

**Retorno:** `Secret`. Retorna um valor Secret contendo a credencial protegida.

**Exemplo:**

```go
secret := brevo.NewSecret("xkeysib-exemplo-ficticio")
fmt.Println(secret.String())
```

### NoRetry

Devolve uma política de novas tentativas que executa cada requisição apenas uma vez, desativando qualquer repetição automática.

**Quando usar:** Em rotinas sensíveis à latência ou testes determinísticos onde qualquer falha de rede deve retornar imediatamente sem repetições.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Retorna uma RetryPolicy configurada com apenas uma tentativa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas permitidas, incluindo a primeira chamada (usar 1 desativa novas tentativas). |
| `MinDelay` | `time.Duration` | Tempo base de espera usado no cálculo de backoff exponencial entre tentativas. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera permitido entre tentativas, inclusive ao respeitar o cabeçalho Retry-After. |

**Exemplo:**

```go
c, err := brevo.NewClient(
	brevo.WithAPIKey(brevo.NewSecret("xkeysib-exemplo-ficticio")),
	brevo.WithRetry(brevo.NoRetry()),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### Null

Cria um valor Nullable que representa explicitamente null no JSON, útil quando você precisa limpar um campo na API em vez de omiti-lo.

**Quando usar:** Ao atualizar um recurso e precisar apagar um campo opcional na API enviando valor nulo explícito, em vez de deixar o valor antigo intacto.

```go
func Null[T any]() Nullable[T]
```

**Retorno:** `Nullable[T]`. Retorna um Nullable[T] marcado como explicitamente nulo para serialização JSON.

**Exemplo:**

```go
cleared := brevo.Null[string]()
fmt.Println(cleared.IsNull())
```

### ParseDecimal

Valida e normaliza um texto numérico em base 10 como Decimal, evitando imprecisões de ponto flutuante em preços, descontos e saldos.

**Quando usar:** Ao receber valores monetários, descontos ou pontos em texto de formulários ou arquivos e precisar validá-los sem perda de precisão numérica.

```go
func ParseDecimal(raw string) (Decimal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `raw` | `string` | Sim | Texto contendo o número decimal a validar (espaços nas extremidades são removidos antes da checagem). |

**Retorno:** `(Decimal, error)`. Retorna o valor Decimal normalizado e um eventual erro se o texto não for um número decimal válido.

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
amount, err := brevo.ParseDecimal("149.90")
if err != nil {
	return err
}
fmt.Println(amount.String())
```

### Some

Cria um valor Nullable preenchido com um dado concreto, indicando que o campo deve ser enviado com esse valor no JSON.

**Quando usar:** Ao enviar uma atualização parcial que precisa preencher um campo anulável com um valor explícito, diferenciando-o de um campo omitido.

```go
func Some[T any](v T) Nullable[T]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `T` | Sim | Valor concreto que será armazenado dentro do campo opcional anulável. |

**Retorno:** `Nullable[T]`. Retorna um Nullable[T] definido e não nulo contendo o valor informado.

**Exemplo:**

```go
label := brevo.Some("vip")
val, ok := label.Get()
fmt.Println(val, ok)
```

### TokenAuth

Cria um autenticador que obtém um token Bearer de uma TokenSource a cada tentativa. Se a API responder HTTP 401, descarta o token em cache e repete uma vez apenas operações de leitura idempotentes.

**Quando usar:** Em integrações autenticadas por token temporário obtido dinamicamente, com renovação automática quando expira.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens segura para concorrência (como ClientCredentials) que fornece e renova o token de acesso. |

**Retorno:** `Authenticator`. Retorna um autenticador dinâmico pronto para ser passado ao cliente com WithAuth.

**Exemplo:**

```go
ts, err := brevo.ClientCredentials(brevo.ClientCredentialsConfig{
	TokenURL:     "https://auth.example.com/oauth/token",
	ClientID:     "app-client",
	ClientSecret: brevo.NewSecret("demo-client-secret"),
})
if err != nil {
	return err
}
c, err := brevo.NewClient(brevo.WithAuth(brevo.TokenAuth(ts)))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithPollInterval

Define o intervalo de espera entre consultas de status ao aguardar um processo assíncrono terminar; valores menores ou iguais a zero mantêm o intervalo padrão.

**Quando usar:** Ao aguardar a conclusão de uma exportação ou importação em segundo plano com cadência ajustada de consulta.

```go
func WithPollInterval(d time.Duration) WaitOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Tempo de espera entre uma verificação de status e a próxima. |

**Retorno:** `WaitOption`. Retorna uma WaitOption usada nas funções de espera de processos assíncronos.

**Exemplo:**

```go
proc, err := client.Processes.Wait(ctx, 42, brevo.WithPollInterval(2*time.Second))
if err != nil {
	return err
}
fmt.Println(proc.Status)
```

## Constantes e enums

### ContactIdentifierType

Enumera os tipos de chave aceitos para identificar um contato nas rotas de /contacts/{identifier}.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ContactIdentifierEmail` | `email_id` | Identifica o contato pelo endereço de e-mail cadastrado. |
| `ContactIdentifierExtID` | `ext_id` | Identifica o contato pelo identificador externo definido pelo seu sistema. |
| `ContactIdentifierID` | `contact_id` | Identifica o contato pelo identificador numérico interno da Brevo. |
| `ContactIdentifierLandline` | `landline_number_id` | Identifica o contato pelo número de telefone fixo cadastrado. |
| `ContactIdentifierPhone` | `phone_id` | Identifica o contato pelo número de telefone celular (SMS) cadastrado. |
| `ContactIdentifierWhatsApp` | `whatsapp_id` | Identifica o contato pelo número de WhatsApp cadastrado. |

### WebhookEventType

Identifica o nome de um evento conhecido de webhook da Brevo; nomes futuros ou desconhecidos também são preservados sem erro na decodificação.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookEventBlocked` | `blocked` | O envio foi bloqueado pela Brevo antes da entrega. |
| `WebhookEventClick` | `click` | O destinatário clicou em um link dentro da mensagem. |
| `WebhookEventContactDeleted` | `contact_deleted` | Um contato foi excluído da conta. |
| `WebhookEventContactUpdated` | `contact_updated` | Os dados de um contato foram atualizados na conta. |
| `WebhookEventDeferred` | `deferred` | A entrega foi temporariamente adiada pelo servidor de destino. |
| `WebhookEventDelivered` | `delivered` | A mensagem foi entregue com sucesso ao destinatário. |
| `WebhookEventError` | `error` | Ocorreu um erro durante o processamento ou envio da mensagem. |
| `WebhookEventHardBounce` | `hard_bounce` | Falha permanente de entrega, como endereço inexistente ou domínio inválido. |
| `WebhookEventInvalidEmail` | `invalid_email` | O endereço de e-mail informado foi considerado inválido. |
| `WebhookEventListAddition` | `list_addition` | Um contato foi adicionado a uma lista de contatos. |
| `WebhookEventOpened` | `opened` | A mensagem foi aberta pelo destinatário. |
| `WebhookEventProxyOpen` | `proxy_open` | A abertura foi carregada por um servidor proxy de privacidade, como proteção de e-mail. |
| `WebhookEventRequest` | `request` | A solicitação de envio foi recebida e aceita pela Brevo. |
| `WebhookEventSoftBounce` | `soft_bounce` | Falha temporária de entrega, como caixa postal cheia ou indisponibilidade momentânea. |
| `WebhookEventSpam` | `spam` | O destinatário marcou a mensagem como spam. |
| `WebhookEventUniqueOpened` | `unique_opened` | Primeira abertura única registrada para o destinatário na mensagem. |
| `WebhookEventUnsubscribed` | `unsubscribed` | O destinatário solicitou cancelamento de inscrição. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada. |
| `ErrConflict` | Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar. |
| `ErrForbidden` | A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas. |
| `ErrMissingCredentials` | Devolvido por NewClientFromEnv quando nenhuma chave de autenticação da Brevo está definida no ambiente. Configure BREVO_API_KEY ou BREVO_PARTNER_KEY antes de iniciar. |
| `ErrNotFound` | O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir. |
| `ErrPaymentRequired` | Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir. |
| `ErrProcessFailed` | Devolvido por Processes.Wait quando o processo assíncrono consultado termina em falha ou cancelamento na Brevo. Inspecione o processo retornado para entender o motivo antes de reprocessar. |
| `ErrRateLimited` | Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa. |
| `ErrResponseTooLarge` | A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado. |
| `ErrServer` | Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir. |
| `ErrUnauthorized` | Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente. |
| `ErrUnprocessableEntity` | A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado. |
| `ErrWebhookNoVerifier` | Devolvido por VerifyWebhook ou ParseWebhook quando nenhum verificador (Bearer, HTTP Basic ou faixas CIDR) foi informado. Passe ao menos uma opção de verificação para não expor o endpoint. |
| `ErrWebhookUnauthorized` | Devolvido quando o token Bearer, as credenciais Basic ou o IP de origem do webhook não conferem com a configuração. Rejeite a requisição com HTTP 401. |
| `ErrWriteResponseUnreadable` | A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade. |

