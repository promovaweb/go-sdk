# Referência de métodos do Chatwoot SDK para Go

SDK da Promovaweb para você integrar o Chatwoot no seu sistema desenvolvido em Go.

## Sumário

- [Account](methods/account.md)
  - [`Account.Get`](methods/account.md#accountget): Consulta os dados e configurações da conta no Chatwoot, como nome, idioma, fuso horário e regras de encerramento automático.
  - [`Account.Update`](methods/account.md#accountupdate): Atualiza dados cadastrais e configurações de encerramento automático da conta no Chatwoot. Por alterar dados no servidor, esta chamada não é repetida automaticamente em caso de falha.
- [AgentBots](methods/agentbots.md)
  - [`AgentBots.Create`](methods/agentbots.md#agentbotscreate): Cria um bot de atendimento vinculado à conta para receber eventos de conversas em uma URL externa. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`AgentBots.Delete`](methods/agentbots.md#agentbotsdelete): Remove permanentemente um bot de atendimento da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`AgentBots.Get`](methods/agentbots.md#agentbotsget): Busca os detalhes de um bot de atendimento específico cadastrado na conta.
  - [`AgentBots.List`](methods/agentbots.md#agentbotslist): Lista todos os bots de atendimento cadastrados na conta.
  - [`AgentBots.Update`](methods/agentbots.md#agentbotsupdate): Atualiza os dados ou a URL de webhook de um bot de atendimento da conta. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [Agents](methods/agents.md)
  - [`Agents.Create`](methods/agents.md#agentscreate): Adiciona um novo agente ou administrador à conta do Chatwoot. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Agents.Delete`](methods/agents.md#agentsdelete): Remove um agente da conta e revoga o acesso dele de forma permanente. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Agents.List`](methods/agents.md#agentslist): Lista todos os agentes e administradores vinculados à conta.
  - [`Agents.Update`](methods/agents.md#agentsupdate): Altera o papel, a disponibilidade ou o modo offline automático de um agente da conta. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [AuditLogs](methods/auditlogs.md)
  - [`AuditLogs.All`](methods/auditlogs.md#auditlogsall): Percorre automaticamente todas as páginas de registros de auditoria da conta que correspondem aos filtros informados.
  - [`AuditLogs.List`](methods/auditlogs.md#auditlogslist): Consulta uma página de registros de auditoria da conta para acompanhar quem criou, alterou ou excluiu recursos.
- [AutomationRules](methods/automationrules.md)
  - [`AutomationRules.Create`](methods/automationrules.md#automationrulescreate): Cria uma regra de automação na conta para executar ações automáticas quando eventos e condições definidos acontecem. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`AutomationRules.Delete`](methods/automationrules.md#automationrulesdelete): Exclui permanentemente uma regra de automação da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`AutomationRules.Get`](methods/automationrules.md#automationrulesget): Consulta os detalhes, condições e ações de uma regra de automação específica da conta.
  - [`AutomationRules.List`](methods/automationrules.md#automationruleslist): Lista todas as regras de automação configuradas na conta.
  - [`AutomationRules.Update`](methods/automationrules.md#automationrulesupdate): Atualiza nome, evento, condições, ações ou ativação de uma regra de automação existente. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [Campaigns](methods/campaigns.md)
  - [`Campaigns.Create`](methods/campaigns.md#campaignscreate): Cria uma campanha de mensagens na conta. Atenção: campanhas ativas enviam mensagens diretamente a clientes finais externos. Por isso, esta operação não é repetida automaticamente em caso de falha.
  - [`Campaigns.Delete`](methods/campaigns.md#campaignsdelete): Exclui permanentemente uma campanha da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Campaigns.Get`](methods/campaigns.md#campaignsget): Consulta os detalhes, audiência, regras de disparo e agendamento de uma campanha específica da conta.
  - [`Campaigns.List`](methods/campaigns.md#campaignslist): Lista todas as campanhas cadastradas na conta.
  - [`Campaigns.Update`](methods/campaigns.md#campaignsupdate): Atualiza dados, ativação ou agendamento de uma campanha existente. Atenção: ativar ou editar uma campanha pode disparar mensagens para clientes finais externos. Esta operação não é repetida automaticamente em caso de falha.
- [CannedResponses](methods/cannedresponses.md)
  - [`CannedResponses.Create`](methods/cannedresponses.md#cannedresponsescreate): Cria um atalho de resposta pronta para a equipe reaproveitar mensagens frequentes no atendimento. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`CannedResponses.Delete`](methods/cannedresponses.md#cannedresponsesdelete): Exclui permanentemente uma resposta pronta da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`CannedResponses.List`](methods/cannedresponses.md#cannedresponseslist): Lista todas as respostas prontas cadastradas na conta.
  - [`CannedResponses.Update`](methods/cannedresponses.md#cannedresponsesupdate): Atualiza o atalho, o texto, a visibilidade ou os anexos de uma resposta pronta existente. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [Contacts](methods/contacts.md)
  - [`Contacts.All`](methods/contacts.md#contactsall): Percorre automaticamente todas as páginas de contatos da conta sem precisar controlar o número da página manualmente.
  - [`Contacts.ContactableInboxes`](methods/contacts.md#contactscontactableinboxes): Lista as caixas de entrada pelas quais é possível iniciar contato ou enviar mensagens para um contato específico.
  - [`Contacts.Conversations`](methods/contacts.md#contactsconversations): Lista todas as conversas pertencentes a um contato específico na conta.
  - [`Contacts.Create`](methods/contacts.md#contactscreate): Cadastra um novo contato na conta vinculado a uma caixa de entrada. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Contacts.CreateInbox`](methods/contacts.md#contactscreateinbox): Vincula um contato existente a uma caixa de entrada para que ele possa conversar por aquele canal. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Contacts.Delete`](methods/contacts.md#contactsdelete): Remove permanentemente um contato da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.Export`](methods/contacts.md#contactsexport): Coloca na fila do Chatwoot uma exportação assíncrona de contatos em CSV, com filtros e colunas opcionais. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Contacts.Filter`](methods/contacts.md#contactsfilter): Busca uma página de contatos usando condições estruturadas de filtro, como atributos padrão, campos personalizados e operadores lógicos.
  - [`Contacts.FilterAll`](methods/contacts.md#contactsfilterall): Percorre automaticamente todas as páginas de contatos que atendem às condições estruturadas de filtro.
  - [`Contacts.Get`](methods/contacts.md#contactsget): Busca os dados completos de um único contato da conta pelo identificador numérico.
  - [`Contacts.List`](methods/contacts.md#contactslist): Lista uma página de contatos da conta, com opção de ordenação.
  - [`Contacts.ListLabels`](methods/contacts.md#contactslistlabels): Lista os nomes das etiquetas aplicadas a um contato específico.
  - [`Contacts.Merge`](methods/contacts.md#contactsmerge): Une um contato duplicado dentro de um contato principal, transferindo os dados e removendo o contato duplicado permanentemente. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Contacts.RerunExport`](methods/contacts.md#contactsrerunexport): Coloca novamente na fila uma exportação de contatos executada anteriormente. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Contacts.Search`](methods/contacts.md#contactssearch): Pesquisa contatos da conta por texto livre, comparando com nome, e-mail, telefone e identificador externo.
  - [`Contacts.SetLabels`](methods/contacts.md#contactssetlabels): Substitui completamente a lista de etiquetas atribuídas a um contato. Enviar uma lista vazia remove todas as etiquetas atuais. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Contacts.Update`](methods/contacts.md#contactsupdate): Atualiza os dados cadastrais, status de bloqueio ou atributos personalizados de um contato. Aceita tanto HTTP 200 com o contato atualizado quanto HTTP 204 sem corpo. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [Conversations](methods/conversations.md)
  - [`Conversations.All`](methods/conversations.md#conversationsall): Percorre automaticamente todas as páginas de conversas da conta que correspondem aos filtros informados.
  - [`Conversations.Assign`](methods/conversations.md#conversationsassign): Atribui ou remove o agente responsável e o time de uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.Create`](methods/conversations.md#conversationscreate): Cria uma nova conversa na conta. Atenção: quando in.Message é preenchido, o Chatwoot envia imediatamente uma mensagem externa ao cliente final. Esta operação não é repetida automaticamente em caso de falha.
  - [`Conversations.DestroyCustomAttributes`](methods/conversations.md#conversationsdestroycustomattributes): Apaga permanentemente as chaves de atributos personalizados informadas de uma conversa. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Conversations.Filter`](methods/conversations.md#conversationsfilter): Consulta uma página de conversas aplicando condições estruturadas de filtro e ordenação.
  - [`Conversations.FilterAll`](methods/conversations.md#conversationsfilterall): Percorre automaticamente todas as páginas de conversas que atendem às condições estruturadas de filtro.
  - [`Conversations.Get`](methods/conversations.md#conversationsget): Busca os detalhes completos de uma conversa específica da conta, incluindo status, prioridade, etiquetas e metadados.
  - [`Conversations.List`](methods/conversations.md#conversationslist): Lista uma página de conversas da conta com filtros por responsável, status, caixa de entrada, time, etiquetas e busca.
  - [`Conversations.ListLabels`](methods/conversations.md#conversationslistlabels): Lista os nomes das etiquetas aplicadas a uma conversa específica.
  - [`Conversations.Meta`](methods/conversations.md#conversationsmeta): Retorna os contadores de conversas (minhas, atribuídas, sem responsável e total) conforme os filtros informados.
  - [`Conversations.ReportingEvents`](methods/conversations.md#conversationsreportingevents): Lista os eventos de relatório registrados para uma conversa, como tempo da primeira resposta e resolução.
  - [`Conversations.SetCustomAttributes`](methods/conversations.md#conversationssetcustomattributes): Grava ou mescla atributos personalizados em uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.SetLabels`](methods/conversations.md#conversationssetlabels): Substitui completamente as etiquetas aplicadas a uma conversa. Enviar uma lista vazia remove todas as etiquetas atuais. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.TogglePriority`](methods/conversations.md#conversationstogglepriority): Define ou remove o nível de prioridade de uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.ToggleStatus`](methods/conversations.md#conversationstogglestatus): Altera o status de uma conversa (por exemplo, para aberta, resolvida, pendente ou adiada). Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.ToggleTyping`](methods/conversations.md#conversationstoggletyping): Liga ou desliga o indicador de digitação em uma conversa. Quando IsPrivate é falso, o indicador aparece para o cliente no canal; quando verdadeiro, indica nota interna. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.Update`](methods/conversations.md#conversationsupdate): Atualiza a prioridade ou a política de SLA de uma conversa. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`Conversations.UpdateLastSeen`](methods/conversations.md#conversationsupdatelastseen): Marca a conversa como visualizada pelo agente autenticado, atualizando o horário de última leitura. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [CustomAttributes](methods/customattributes.md)
  - [`CustomAttributes.Create`](methods/customattributes.md#customattributescreate): Cria uma definição de atributo personalizado na conta para guardar campos extras em contatos ou conversas. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`CustomAttributes.Delete`](methods/customattributes.md#customattributesdelete): Exclui permanentemente uma definição de atributo personalizado da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`CustomAttributes.Get`](methods/customattributes.md#customattributesget): Consulta os detalhes de uma definição de atributo personalizado cadastrada na conta.
  - [`CustomAttributes.List`](methods/customattributes.md#customattributeslist): Lista as definições de atributos personalizados da conta, podendo filtrar entre atributos de conversa ou de contato.
  - [`CustomAttributes.Update`](methods/customattributes.md#customattributesupdate): Atualiza rótulo, tipo, opções permitidas ou validação por regex de uma definição de atributo personalizado. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [CustomFilters](methods/customfilters.md)
  - [`CustomFilters.Create`](methods/customfilters.md#customfilterscreate): Salva um filtro personalizado na conta para reutilizar buscas frequentes de conversas ou contatos no painel. Esta operação de escrita não é repetida automaticamente em caso de falha.
  - [`CustomFilters.Delete`](methods/customfilters.md#customfiltersdelete): Exclui permanentemente um filtro personalizado salvo na conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`CustomFilters.Get`](methods/customfilters.md#customfiltersget): Consulta os detalhes e as condições de um filtro personalizado salvo na conta.
  - [`CustomFilters.List`](methods/customfilters.md#customfilterslist): Lista os filtros personalizados salvos na conta, podendo restringir a filtros de conversas ou de contatos.
  - [`CustomFilters.Update`](methods/customfilters.md#customfiltersupdate): Atualiza o nome, o tipo ou as condições de um filtro personalizado salvo. Esta operação de escrita não é repetida automaticamente em caso de falha.
- [DataExports](methods/dataexports.md)
  - [`DataExports.Create`](methods/dataexports.md#dataexportscreate): Coloca na fila uma nova exportação assíncrona de contatos ou conversas da conta. Como é uma operação de escrita, o SDK nunca repete a chamada automaticamente em caso de falha.
  - [`DataExports.Download`](methods/dataexports.md#dataexportsdownload): Obtém o endereço temporário assinado para baixar o arquivo de uma exportação de dados já concluída.
  - [`DataExports.Get`](methods/dataexports.md#dataexportsget): Consulta o andamento e os detalhes de uma tarefa específica de exportação de dados, incluindo estado, quantidade processada e eventual mensagem de erro.
  - [`DataExports.List`](methods/dataexports.md#dataexportslist): Lista as tarefas de exportação de dados da conta junto com os contadores de capacidade e limite de exportações simultâneas.
  - [`DataExports.Preview`](methods/dataexports.md#dataexportspreview): Gera uma prévia da exportação de dados com linhas de amostra e o formato final esperado do arquivo (csv ou zip), sem enfileirar a exportação completa.
  - [`DataExports.Retry`](methods/dataexports.md#dataexportsretry): Solicita uma nova tentativa para uma tarefa de exportação que falhou ou ficou travada. O SDK nunca repete esta operação automaticamente em caso de falha.
- [HelpCenter](methods/helpcenter.md)
  - [`HelpCenter.CreateArticle`](methods/helpcenter.md#helpcentercreatearticle): Cria um novo artigo em um portal da Central de Ajuda da conta. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`HelpCenter.CreateCategory`](methods/helpcenter.md#helpcentercreatecategory): Cria uma nova categoria para organizar artigos em um portal da Central de Ajuda. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`HelpCenter.CreatePortal`](methods/helpcenter.md#helpcentercreateportal): Cria um novo portal da Central de Ajuda na conta para publicar artigos e categorias de suporte. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`HelpCenter.GetPortal`](methods/helpcenter.md#helpcentergetportal): Busca os detalhes, configurações de idioma e contadores de um portal específico da Central de Ajuda pelo seu identificador de URL.
  - [`HelpCenter.ListPortals`](methods/helpcenter.md#helpcenterlistportals): Lista todos os portais da Central de Ajuda cadastrados na conta.
  - [`HelpCenter.UpdatePortal`](methods/helpcenter.md#helpcenterupdateportal): Atualiza parcialmente os dados visuais, domínio, idiomas ou estado de arquivamento de um portal da Central de Ajuda. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Inboxes](methods/inboxes.md)
  - [`Inboxes.AddMembers`](methods/inboxes.md#inboxesaddmembers): Adiciona agentes a uma caixa de entrada para que passem a visualizar e atender as conversas dela. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Inboxes.Create`](methods/inboxes.md#inboxescreate): Cria uma nova caixa de entrada na conta, podendo configurar canais como chat no site, API, email, WhatsApp, SMS, Telegram ou LINE. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Inboxes.Get`](methods/inboxes.md#inboxesget): Consulta as configurações detalhadas de uma caixa de entrada específica da conta.
  - [`Inboxes.GetAgentBot`](methods/inboxes.md#inboxesgetagentbot): Consulta qual bot de atendimento está vinculado atualmente a uma caixa de entrada, caso exista algum.
  - [`Inboxes.GetBrandedEmailLayout`](methods/inboxes.md#inboxesgetbrandedemaillayout): Obtém a configuração atual de layout de email personalizado com a marca da conta.
  - [`Inboxes.List`](methods/inboxes.md#inboxeslist): Lista todas as caixas de entrada configuradas na conta.
  - [`Inboxes.ListMembers`](methods/inboxes.md#inboxeslistmembers): Lista os agentes que têm permissão para atender em uma caixa de entrada específica.
  - [`Inboxes.ListMessageTemplates`](methods/inboxes.md#inboxeslistmessagetemplates): Lista os modelos de mensagem do WhatsApp configurados em uma caixa de entrada e a data da última tentativa de sincronização.
  - [`Inboxes.RemoveMembers`](methods/inboxes.md#inboxesremovemembers): Remove agentes de uma caixa de entrada, revogando o acesso deles às conversas desse canal. Esta é uma operação destrutiva de vínculo e nunca é repetida automaticamente em caso de falha.
  - [`Inboxes.SetAgentBot`](methods/inboxes.md#inboxessetagentbot): Vincula um bot de atendimento a uma caixa de entrada ou remove o vínculo atual quando nenhum bot é informado. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Inboxes.Update`](methods/inboxes.md#inboxesupdate): Atualiza parcialmente as configurações gerais, regras de pesquisa de satisfação ou dados do canal de uma caixa de entrada existente. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Inboxes.UpdateBrandedEmailLayout`](methods/inboxes.md#inboxesupdatebrandedemaillayout): Atualiza a configuração do layout de email personalizado com a marca da conta. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Inboxes.UpdateMembers`](methods/inboxes.md#inboxesupdatemembers): Substitui completamente a lista de agentes vinculados a uma caixa de entrada pelos usuários informados. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Integrations](methods/integrations.md)
  - [`Integrations.CreateHook`](methods/integrations.md#integrationscreatehook): Cria uma nova conexão (hook) de integração para um aplicativo suportado na conta ou em uma caixa de entrada específica. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Integrations.DeleteHook`](methods/integrations.md#integrationsdeletehook): Exclui permanentemente um hook de integração configurado na conta. Esta operação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`Integrations.ListApps`](methods/integrations.md#integrationslistapps): Lista todos os aplicativos de integração disponíveis na conta junto com os hooks já configurados para cada um.
  - [`Integrations.UpdateHook`](methods/integrations.md#integrationsupdatehook): Atualiza as configurações ou o estado de ativação de um hook de integração existente. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Labels](methods/labels.md)
  - [`Labels.Create`](methods/labels.md#labelscreate): Cria uma nova etiqueta na conta para classificar conversas e contatos. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Labels.Delete`](methods/labels.md#labelsdelete): Exclui permanentemente uma etiqueta da conta. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`Labels.Get`](methods/labels.md#labelsget): Busca os detalhes de uma etiqueta específica da conta pelo identificador.
  - [`Labels.List`](methods/labels.md#labelslist): Lista todas as etiquetas cadastradas na conta.
  - [`Labels.Update`](methods/labels.md#labelsupdate): Atualiza parcialmente nome, descrição, cor ou exibição na barra lateral de uma etiqueta existente. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Messages](methods/messages.md)
  - [`Messages.Create`](methods/messages.md#messagescreate): Envia uma nova mensagem em formato JSON dentro de uma conversa. Atenção: quando Private é falso, esta chamada envia a mensagem diretamente ao cliente final no canal externo; quando Private é verdadeiro, cria apenas uma nota interna. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Messages.CreateWithAttachments`](methods/messages.md#messagescreatewithattachments): Envia uma mensagem com um ou mais arquivos anexados em streaming (multipart/form-data) dentro de uma conversa. Atenção: quando Private é falso, esta chamada envia a mensagem e os arquivos diretamente ao cliente final no canal externo; quando Private é verdadeiro, grava apenas como nota interna. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Messages.Delete`](methods/messages.md#messagesdelete): Exclui permanentemente o conteúdo de uma mensagem de uma conversa. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`Messages.List`](methods/messages.md#messageslist): Lista as mensagens de uma conversa usando paginação por cursor (antes ou depois de uma mensagem específica), junto com metadados da conversa e do contato.
  - [`Messages.Update`](methods/messages.md#messagesupdate): Atualiza o estado de entrega de uma mensagem na conversa e, quando necessário, registra o motivo de erro externo. O SDK nunca repete esta operação automaticamente em caso de falha.
- [PlatformAccountUsers](methods/platformaccountusers.md)
  - [`PlatformAccountUsers.Create`](methods/platformaccountusers.md#platformaccountuserscreate): Vincula um usuário existente a uma conta usando a Platform API, definindo o papel dele na conta. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PlatformAccountUsers.Delete`](methods/platformaccountusers.md#platformaccountusersdelete): Remove o vínculo de um usuário com a conta via Platform API, revogando o acesso dele à conta. Esta operação destrutiva de permissão nunca é repetida automaticamente em caso de falha.
  - [`PlatformAccountUsers.List`](methods/platformaccountusers.md#platformaccountuserslist): Lista todos os usuários vinculados a uma conta e seus respectivos papéis pela Platform API.
- [PlatformAccounts](methods/platformaccounts.md)
  - [`PlatformAccounts.Create`](methods/platformaccounts.md#platformaccountscreate): Provisiona uma nova conta no Chatwoot pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PlatformAccounts.Delete`](methods/platformaccounts.md#platformaccountsdelete): Exclui permanentemente uma conta inteira e todos os seus dados pela Platform API. Esta operação é irreversível e nunca é repetida automaticamente em caso de falha.
  - [`PlatformAccounts.Get`](methods/platformaccounts.md#platformaccountsget): Consulta os dados cadastrais, limites e estado de uma conta específica pela Platform API.
  - [`PlatformAccounts.Update`](methods/platformaccounts.md#platformaccountsupdate): Atualiza parcialmente nome, idioma, domínio, limites, estado ou atributos personalizados de uma conta pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.
- [PlatformAgentBots](methods/platformagentbots.md)
  - [`PlatformAgentBots.Create`](methods/platformagentbots.md#platformagentbotscreate): Cria um novo bot de atendimento gerenciado no nível de plataforma pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PlatformAgentBots.Delete`](methods/platformagentbots.md#platformagentbotsdelete): Exclui permanentemente um bot de atendimento pela Platform API. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`PlatformAgentBots.Get`](methods/platformagentbots.md#platformagentbotsget): Consulta os dados e a URL de eventos de um bot de atendimento específico pela Platform API.
  - [`PlatformAgentBots.List`](methods/platformagentbots.md#platformagentbotslist): Lista todos os bots de atendimento acessíveis ao aplicativo configurado na Platform API.
  - [`PlatformAgentBots.Update`](methods/platformagentbots.md#platformagentbotsupdate): Atualiza parcialmente nome, descrição, URL de webhook, avatar ou configurações de um bot de atendimento pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.
- [PlatformUsers](methods/platformusers.md)
  - [`PlatformUsers.Create`](methods/platformusers.md#platformuserscreate): Cria um novo usuário na instalação do Chatwoot pela Platform API. O SDK protege a senha em logs e nunca repete esta operação automaticamente em caso de falha.
  - [`PlatformUsers.CreateToken`](methods/platformusers.md#platformuserscreatetoken): Obtém ou renova o token de acesso da Application API para um usuário específico pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PlatformUsers.Delete`](methods/platformusers.md#platformusersdelete): Exclui permanentemente um usuário do Chatwoot pela Platform API. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`PlatformUsers.Get`](methods/platformusers.md#platformusersget): Consulta os dados cadastrais, contas vinculadas e atributos de um usuário pela Platform API.
  - [`PlatformUsers.LoginURL`](methods/platformusers.md#platformusersloginurl): Gera um link temporário de acesso único (SSO) para autenticar um usuário diretamente no painel do Chatwoot pela Platform API.
  - [`PlatformUsers.Update`](methods/platformusers.md#platformusersupdate): Atualiza parcialmente nome, nome público, email, senha ou atributos personalizados de um usuário pela Platform API. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Profile](methods/profile.md)
  - [`Profile.Get`](methods/profile.md#profileget): Consulta os dados do perfil do usuário autenticado na requisição atual, incluindo contas acessíveis, papel e preferências.
  - [`Profile.Update`](methods/profile.md#profileupdate): Atualiza dados cadastrais, assinatura de mensagens, preferências de interface ou senha do usuário autenticado. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Profile.UpdateAvatar`](methods/profile.md#profileupdateavatar): Envia uma nova imagem de avatar para o usuário autenticado em streaming via multipart/form-data. O SDK nunca repete esta operação automaticamente em caso de falha.
- [PublicContacts](methods/publiccontacts.md)
  - [`PublicContacts.Create`](methods/publiccontacts.md#publiccontactscreate): Cria um novo contato pela Client API pública dentro de uma caixa de entrada, para iniciar atendimento a partir de site ou aplicativo próprio. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PublicContacts.Get`](methods/publiccontacts.md#publiccontactsget): Consulta os dados de um contato específico na Client API pública a partir do identificador da caixa de entrada e do contato.
  - [`PublicContacts.Update`](methods/publiccontacts.md#publiccontactsupdate): Atualiza parcialmente os dados cadastrais, foto ou atributos personalizados de um contato pela Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.
- [PublicConversations](methods/publicconversations.md)
  - [`PublicConversations.Create`](methods/publicconversations.md#publicconversationscreate): Abre uma nova conversa em nome do cliente final pela Client API pública. Atenção: iniciar a conversa notifica os agentes na caixa de entrada e dispara automações configuradas (incluindo eventuais respostas automáticas ao cliente). O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PublicConversations.Get`](methods/publicconversations.md#publicconversationsget): Consulta uma conversa específica de um contato pela Client API pública, incluindo estado e mensagens embutidas.
  - [`PublicConversations.List`](methods/publicconversations.md#publicconversationslist): Lista todas as conversas pertencentes a um contato em uma caixa de entrada pela Client API pública.
  - [`PublicConversations.ToggleStatus`](methods/publicconversations.md#publicconversationstogglestatus): Alterna ou marca como resolvida a situação de uma conversa do contato pela Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PublicConversations.ToggleTyping`](methods/publicconversations.md#publicconversationstoggletyping): Liga ou desliga o indicador de digitação do contato em uma conversa pela Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PublicConversations.UpdateLastSeen`](methods/publicconversations.md#publicconversationsupdatelastseen): Marca as mensagens de uma conversa como lidas pelo contato na Client API pública. O SDK nunca repete esta operação automaticamente em caso de falha.
- [PublicInboxes](methods/publicinboxes.md)
  - [`PublicInboxes.Get`](methods/publicinboxes.md#publicinboxesget): Consulta os metadados públicos de uma caixa de entrada pela Client API, como nome, fuso horário, horário de atendimento e se a validação HMAC está ativada.
- [PublicMessages](methods/publicmessages.md)
  - [`PublicMessages.Create`](methods/publicmessages.md#publicmessagescreate): Envia uma mensagem do contato (cliente final) para dentro de uma conversa ativa pela Client API pública. Atenção: esta chamada entrega a mensagem imediatamente na conversa em andamento e pode acionar agentes e automações. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`PublicMessages.List`](methods/publicmessages.md#publicmessageslist): Lista todas as mensagens de uma conversa pela Client API pública.
  - [`PublicMessages.Update`](methods/publicmessages.md#publicmessagesupdate): Atualiza uma mensagem pela Client API pública, usado principalmente para enviar respostas de cartões interativos ou de pesquisa de satisfação (CSAT). O SDK nunca repete esta operação automaticamente em caso de falha.
- [Reports](methods/reports.md)
  - [`Reports.AgentSummary`](methods/reports.md#reportsagentsummary): Consulta o resumo de estatísticas de conversas (total, resolvidas e tempos médios de resposta e resolução) agrupado por agente.
  - [`Reports.ChannelSummary`](methods/reports.md#reportschannelsummary): Consulta o resumo de estatísticas de conversas agrupado por tipo de canal da conta.
  - [`Reports.ConversationMetrics`](methods/reports.md#reportsconversationmetrics): Consulta os indicadores em tempo real de conversas abertas, não atendidas e sem responsável na conta, ou por agente quando o tipo informado for agent.
  - [`Reports.DownloadConversationsSummary`](methods/reports.md#reportsdownloadconversationssummary): Baixa o resumo agregado de conversas em formato CSV diretamente em streaming para um escritor Go, sem carregar o arquivo inteiro na memória.
  - [`Reports.FirstResponseTimeDistribution`](methods/reports.md#reportsfirstresponsetimedistribution): Consulta a distribuição do tempo da primeira resposta separada por canal de atendimento.
  - [`Reports.Get`](methods/reports.md#reportsget): Consulta pontos de série temporal de relatórios analíticos v2 da conta para montar gráficos de evolução por período.
  - [`Reports.InboxLabelMatrix`](methods/reports.md#reportsinboxlabelmatrix): Consulta a matriz que cruza caixas de entrada e etiquetas, mostrando quantas conversas existem em cada combinação.
  - [`Reports.InboxSummary`](methods/reports.md#reportsinboxsummary): Consulta o resumo de estatísticas de conversas (total, resolvidas e tempos médios) agrupado por caixa de entrada.
  - [`Reports.OutgoingMessagesCount`](methods/reports.md#reportsoutgoingmessagescount): Consulta a quantidade de mensagens enviadas pela equipe agrupada pela entidade escolhida no filtro.
  - [`Reports.ReportingEvents`](methods/reports.md#reportsreportingevents): Lista os eventos individuais de relatório da conta (como primeira resposta e resolução) com paginação e filtros por caixa, agente e nome do evento.
  - [`Reports.Summary`](methods/reports.md#reportssummary): Consulta o resumo consolidado de indicadores da conta (conversas, mensagens recebidas e enviadas, resoluções e tempos médios), incluindo o período anterior para comparação.
  - [`Reports.TeamSummary`](methods/reports.md#reportsteamsummary): Consulta o resumo de estatísticas de conversas (total, resolvidas e tempos médios) agrupado por equipe.
- [Teams](methods/teams.md)
  - [`Teams.AddMembers`](methods/teams.md#teamsaddmembers): Adiciona agentes a uma equipe da conta. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Teams.Create`](methods/teams.md#teamscreate): Cria uma nova equipe de atendimento ou vendas na conta. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Teams.Delete`](methods/teams.md#teamsdelete): Exclui permanentemente uma equipe da conta. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`Teams.Get`](methods/teams.md#teamsget): Consulta os detalhes e configurações de uma equipe específica da conta.
  - [`Teams.List`](methods/teams.md#teamslist): Lista todas as equipes cadastradas na conta.
  - [`Teams.ListMembers`](methods/teams.md#teamslistmembers): Lista os agentes que fazem parte de uma equipe específica.
  - [`Teams.RemoveMembers`](methods/teams.md#teamsremovemembers): Remove agentes de uma equipe da conta. Esta operação destrutiva de vínculo nunca é repetida automaticamente em caso de falha.
  - [`Teams.Update`](methods/teams.md#teamsupdate): Atualiza parcialmente nome, descrição, atribuição automática ou aparência de uma equipe existente. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Teams.UpdateMembers`](methods/teams.md#teamsupdatemembers): Substitui completamente a lista de agentes de uma equipe pelos usuários informados. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.Create`](methods/webhooks.md#webhookscreate): Cadastra uma nova assinatura de webhook na conta para receber notificações HTTP dos eventos escolhidos. O SDK nunca repete esta operação automaticamente em caso de falha.
  - [`Webhooks.Delete`](methods/webhooks.md#webhooksdelete): Exclui permanentemente uma assinatura de webhook da conta. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.
  - [`Webhooks.List`](methods/webhooks.md#webhookslist): Lista todas as assinaturas de webhook cadastradas na conta.
  - [`Webhooks.Update`](methods/webhooks.md#webhooksupdate): Atualiza parcialmente o nome, o endereço de destino ou a lista de eventos assinados de um webhook existente. O SDK nunca repete esta operação automaticamente em caso de falha.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAPIKey`](#withapikey): Configura o cliente para autenticar usando o cabeçalho legado api_access_token, indicado para instâncias próprias do Chatwoot anteriores à versão v4.19.0.
  - [`WithAllowInsecureHTTP`](#withallowinsecurehttp): Permite usar URL base com http:// sem TLS para endereços fora de loopback, útil em redes privadas ou contêineres Docker internos. Endereços locais (localhost, 127.0.0.0/8 e ::1) já permitem HTTP sem esta opção.
  - [`WithAuth`](#withauth): Define um autenticador personalizado que será aplicado em todas as requisições enviadas pelo cliente.
  - [`WithBaseURL`](#withbaseurl): Define o endereço base da instância Chatwoot (como CloudBaseURL ou https://chat.suaempresa.com). Exige HTTPS fora de endereços locais (salvo com WithAllowInsecureHTTP) e rejeita credenciais na URL, query string ou fragmento.
  - [`WithBearerToken`](#withbearertoken): Configura o cliente para autenticar com o cabeçalho Authorization: Bearer <token>, suportado pelo Chatwoot v4.19.0 e superiores.
  - [`WithHTTPClient`](#withhttpclient): Define o *http.Client usado como base para as chamadas HTTP. O SDK copia a struct para nunca alterar o cliente do chamador, mantendo Transport e Jar, mas substituindo Timeout e CheckRedirect (use WithTimeout para ajustar o prazo).
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente. Rejeita nomes ou valores inválidos e bloqueia Authorization, api_access_token, Host e Content-Length para proteger a autenticação e o transporte.
  - [`WithLogger`](#withlogger): Conecta um *slog.Logger para registrar resumos de requisição em nível Debug, sempre omitindo cabeçalhos, corpos e query strings para evitar vazamento de dados sensíveis.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos de qualquer resposta HTTP antes de interromper com ErrResponseTooLarge (o padrão do SDK é 10 MiB).
  - [`WithRetry`](#withretry): Configura a política de novas tentativas automáticas para falhas temporárias em requisições seguras de leitura (GET, HEAD e OPTIONS). Operações de escrita nunca são repetidas automaticamente.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa individual de requisição, cobrindo o envio da chamada e a leitura completa do corpo da resposta (o padrão do SDK é 30 segundos).
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão (chatwoot-go/<versão>) enviado em todas as requisições do cliente.
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Valida a assinatura HMAC-SHA256 e o carimbo de tempo de um webhook já lido em memória e decodifica o JSON em um WebhookEvent, preservando o corpo bruto em Raw.
  - [`ReadAndParseWebhook`](#readandparsewebhook): Lê o corpo da requisição HTTP de webhook respeitando o limite máximo de bytes configurado, valida a assinatura HMAC-SHA256 e decodifica o evento em WebhookEvent.
  - [`VerifyWebhook`](#verifywebhook): Confere se um webhook veio realmente do Chatwoot, validando a assinatura HMAC-SHA256 de "<timestamp>.<raw_body>" em tempo constante, a janela contra replay (padrão de 5 minutos) e o limite de tamanho (padrão de 1 MiB).
  - [`WithWebhookClock`](#withwebhookclock): Injeta uma função de relógio personalizada usada para validar o carimbo de tempo dos webhooks, útil principalmente em testes automatizados.
  - [`WithWebhookHeaders`](#withwebhookheaders): Permite trocar os nomes dos cabeçalhos HTTP onde o SDK procura a assinatura e o timestamp do webhook (os padrões são X-Chatwoot-Signature e X-Chatwoot-Timestamp). Nomes vazios mantêm o padrão.
  - [`WithWebhookMaxBytes`](#withwebhookmaxbytes): Define o tamanho máximo aceito, em bytes, para o corpo de um webhook (o padrão é 1 MiB). Valores menores ou iguais a zero mantêm o padrão.
  - [`WithWebhookTolerance`](#withwebhooktolerance): Altera a janela máxima de diferença de relógio ou atraso aceita no timestamp do webhook (o padrão é 5 minutos). Valores menores ou iguais a zero mantêm o padrão.
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyAuth`](#apikeyauth): Cria um autenticador que envia o token no cabeçalho legado api_access_token, usado em instâncias próprias do Chatwoot anteriores à versão v4.19.0.
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador que envia a chave de acesso em um cabeçalho HTTP com o nome escolhido por você.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que envia o cabeçalho Authorization: Bearer <token>, padrão suportado no Chatwoot a partir da versão v4.19.0.
  - [`ComputeIdentifierHash`](#computeidentifierhash): Calcula o hash HMAC-SHA256 em hexadecimal minúsculo para provar a identidade de um contato na Client API quando a caixa de entrada exige validação por HMAC.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas usada pelo cliente em falhas temporárias de leitura: até 3 tentativas no total, com espera exponencial entre 200 ms e 5 s.
  - [`NewClient`](#newclient): Cria o cliente principal da Application API do Chatwoot (/api/v1 e /api/v2), seguro para uso concorrente. Exige a URL base (WithBaseURL) e uma opção de autenticação (WithBearerToken, WithAPIKey ou WithAuth), sem modificar o *http.Client informado.
  - [`NewClientFromEnv`](#newclientfromenv): Cria o cliente da Application API lendo as variáveis de ambiente CHATWOOT_BASE_URL, CHATWOOT_API_TOKEN, CHATWOOT_AUTH_HEADER, CHATWOOT_TIMEOUT e CHATWOOT_ALLOW_INSECURE_HTTP. Opções passadas explicitamente em opts têm prioridade sobre o ambiente.
  - [`NewPlatformClient`](#newplatformclient): Cria o cliente da Platform API do Chatwoot (/platform/api/v1) para operações administrativas de Super Admin. Exige WithBaseURL e uma opção de autenticação (WithBearerToken, WithAPIKey ou WithAuth).
  - [`NewPlatformClientFromEnv`](#newplatformclientfromenv): Cria o cliente da Platform API lendo CHATWOOT_BASE_URL, CHATWOOT_PLATFORM_TOKEN, CHATWOOT_AUTH_HEADER, CHATWOOT_TIMEOUT e CHATWOOT_ALLOW_INSECURE_HTTP. Opções em opts têm prioridade sobre o ambiente.
  - [`NewPublicClient`](#newpublicclient): Cria o cliente da Client API pública do Chatwoot (/public/api/v1), que identifica o cliente por identificadores na URL e nunca envia tokens de API. Exige WithBaseURL e rejeita qualquer opção de autenticação.
  - [`NewPublicClientFromEnv`](#newpublicclientfromenv): Cria o cliente da Client API pública lendo apenas CHATWOOT_BASE_URL, CHATWOOT_TIMEOUT e CHATWOOT_ALLOW_INSECURE_HTTP. Nunca lê tokens do ambiente e rejeita opções de autenticação.
  - [`NewSecret`](#newsecret): Encapsula um token ou segredo no tipo Secret, que mascara o valor ao ser formatado em logs e evita vazamento acidental de credenciais.
  - [`NewTimestamp`](#newtimestamp): Cria um Timestamp do SDK a partir de um time.Time do Go, convertendo o horário para UTC para envio consistente à API.
  - [`NoRetry`](#noretry): Devolve uma política de tentativas que executa cada requisição apenas uma vez, sem nenhuma repetição automática em caso de erro.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAPIKey

Configura o cliente para autenticar usando o cabeçalho legado api_access_token, indicado para instâncias próprias do Chatwoot anteriores à versão v4.19.0.

**Quando usar:** Ao autenticar o cliente com o token de acesso padrão do Chatwoot enviado no cabeçalho api_access_token.

```go
func WithAPIKey(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso não vazio encapsulado como Secret. |

**Retorno:** `Option`. Devolve uma Option para passar a NewClient ou NewPlatformClient.

**Exemplo:**

```go
opt := chatwoot.WithAPIKey(chatwoot.NewSecret("cw-token-exemplo"))
_ = opt
```

### WithAllowInsecureHTTP

Permite usar URL base com http:// sem TLS para endereços fora de loopback, útil em redes privadas ou contêineres Docker internos. Endereços locais (localhost, 127.0.0.0/8 e ::1) já permitem HTTP sem esta opção.

**Quando usar:** Apenas em ambiente local de desenvolvimento ou testes automatizados contra servidor HTTP sem TLS.

```go
func WithAllowInsecureHTTP() Option
```

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
c, err := chatwoot.NewPublicClient(
	chatwoot.WithBaseURL("http://127.0.0.1:3000"),
	chatwoot.WithAllowInsecureHTTP(),
)
if err != nil {
	return err
}
_ = c
```

### WithAuth

Define um autenticador personalizado que será aplicado em todas as requisições enviadas pelo cliente.

**Quando usar:** Quando precisar fornecer uma estratégia de autenticação personalizada implementando a interface Authenticator.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação não nula de Authenticator (por exemplo, BearerAuth, APIKeyAuth ou APIKeyHeader). |

**Retorno:** `Option`. Devolve uma Option para passar a NewClient ou NewPlatformClient.

**Exemplo:**

```go
opt := chatwoot.WithAuth(chatwoot.APIKeyAuth(chatwoot.NewSecret("cw-token-exemplo")))
_ = opt
```

### WithBaseURL

Define o endereço base da instância Chatwoot (como CloudBaseURL ou https://chat.suaempresa.com). Exige HTTPS fora de endereços locais (salvo com WithAllowInsecureHTTP) e rejeita credenciais na URL, query string ou fragmento.

**Quando usar:** Para informar o endereço da sua instalação Chatwoot (auto-hospedada ou nuvem) ao criar qualquer cliente.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base da instância Chatwoot sem barra obrigatória no final, sem parâmetros de consulta e sem fragmento. |

**Retorno:** `Option`. Devolve uma Option obrigatória para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithBaseURL("https://chat.example.com")
_ = opt
```

### WithBearerToken

Configura o cliente para autenticar com o cabeçalho Authorization: Bearer <token>, suportado pelo Chatwoot v4.19.0 e superiores.

**Quando usar:** Quando o acesso ao Chatwoot ou ao proxy intermediário exigir cabeçalho Authorization: Bearer.

```go
func WithBearerToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso não vazio encapsulado como Secret. |

**Retorno:** `Option`. Devolve uma Option para passar a NewClient ou NewPlatformClient.

**Exemplo:**

```go
opt := chatwoot.WithBearerToken(chatwoot.NewSecret("cw-bearer-exemplo"))
_ = opt
```

### WithHTTPClient

Define o *http.Client usado como base para as chamadas HTTP. O SDK copia a struct para nunca alterar o cliente do chamador, mantendo Transport e Jar, mas substituindo Timeout e CheckRedirect (use WithTimeout para ajustar o prazo).

**Quando usar:** Quando quiser reutilizar um *http.Client próprio com pool de conexões, proxy corporativo ou transporte de telemetria.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Ponteiro não nulo para o *http.Client base cuja configuração de transporte e cookies será aproveitada. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithHTTPClient(&http.Client{Timeout: 20 * time.Second})
_ = opt
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente. Rejeita nomes ou valores inválidos e bloqueia Authorization, api_access_token, Host e Content-Length para proteger a autenticação e o transporte.

**Quando usar:** Quando precisar enviar um cabeçalho HTTP fixo em todas as requisições, como identificador de rastreamento ou chave de gateway.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome válido do cabeçalho HTTP a enviar em cada requisição. |
| `value` | `string` | Sim | Valor ASCII imprimível atribuído ao cabeçalho. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithHeader("X-Trace-Source", "erp-atendimento")
_ = opt
```

### WithLogger

Conecta um *slog.Logger para registrar resumos de requisição em nível Debug, sempre omitindo cabeçalhos, corpos e query strings para evitar vazamento de dados sensíveis.

**Quando usar:** Quando quiser registrar logs estruturados das requisições e retentativas do SDK com *slog.Logger.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Ponteiro não nulo para o *slog.Logger que receberá os logs de depuração. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithLogger(slog.Default())
_ = opt
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos de qualquer resposta HTTP antes de interromper com ErrResponseTooLarge (o padrão do SDK é 10 MiB).

**Quando usar:** Quando precisar ajustar o limite máximo de tamanho aceito nas respostas HTTP para proteger a memória ou baixar relatórios maiores.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Quantidade máxima positiva de bytes permitidos no corpo de uma resposta HTTP. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithMaxResponseBytes(20 << 20)
_ = opt
```

### WithRetry

Configura a política de novas tentativas automáticas para falhas temporárias em requisições seguras de leitura (GET, HEAD e OPTIONS). Operações de escrita nunca são repetidas automaticamente.

**Quando usar:** Quando precisar personalizar o número de tentativas ou o backoff de retentativas em falhas transitórias.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total máximo de tentativas, incluindo a primeira chamada (deve ser pelo menos 1; 1 desativa retries). |
| `policy.MinDelay` | `time.Duration` | Não | Tempo base inicial usado no cálculo de espera exponencial com jitter entre tentativas. |
| `policy.MaxDelay` | `time.Duration` | Não | Limite superior de espera entre tentativas e para respeitar o cabeçalho Retry-After. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithRetry(chatwoot.DefaultRetryPolicy())
_ = opt
```

### WithTimeout

Define o tempo limite por tentativa individual de requisição, cobrindo o envio da chamada e a leitura completa do corpo da resposta (o padrão do SDK é 30 segundos).

**Quando usar:** Para definir um prazo máximo por requisição HTTP diferente do padrão de 30 segundos.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva máxima permitida para cada tentativa HTTP. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithTimeout(15 * time.Second)
_ = opt
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão (chatwoot-go/<versão>) enviado em todas as requisições do cliente.

**Quando usar:** Para identificar sua aplicação no cabeçalho User-Agent enviado ao servidor Chatwoot.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto não vazio e válido para cabeçalho HTTP que identifica a sua aplicação nas requisições. |

**Retorno:** `Option`. Devolve uma Option para passar aos construtores de cliente.

**Exemplo:**

```go
opt := chatwoot.WithUserAgent("minha-empresa-crm/1.0")
_ = opt
```

## Webhooks

### ParseWebhook

Valida a assinatura HMAC-SHA256 e o carimbo de tempo de um webhook já lido em memória e decodifica o JSON em um WebhookEvent, preservando o corpo bruto em Raw.

**Quando usar:** Quando você já leu os bytes do corpo HTTP do webhook e precisa validar a assinatura HMAC e decodificar o evento em uma só chamada.

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes exatos do corpo HTTP recebido do Chatwoot, sem alteração de espaços ou reencodificação. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos na requisição do webhook (incluindo assinatura, timestamp e delivery ID). |
| `secret` | `Secret` | Sim | Segredo de assinatura do webhook configurado no Chatwoot, encapsulado como Secret. |
| `opts` | `...WebhookOption` | Não | Opções opcionais de verificação, como tolerância de relógio, limite de bytes ou nomes alternativos de cabeçalhos. |

**Retorno:** `(WebhookEvent, error)`. Devolve o evento verificado em WebhookEvent e um erro se a assinatura for inválida, o corpo exceder o limite ou o JSON estiver malformado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Event` | `WebhookEventType` | Nome do evento emitido pelo Chatwoot, como "message_created". |
| `ID` | `int64` | Número identificador principal do recurso na raiz do evento (por exemplo, o ID da mensagem), quando presente. |
| `Content` | `string` | Texto da mensagem nos eventos ligados a mensagens (message_*). |
| `MessageType` | `MessageType` | Direção da mensagem nos eventos de mensagem, aceitando texto ou número. |
| `Private` | `bool` | Indica se a mensagem notificada é uma nota interna privada. |
| `CreatedAt` | `Timestamp` | Data e hora de criação do evento ou do recurso notificado, quando presente. |
| `Account` | `json.RawMessage` | Objeto JSON bruto com os dados da conta incluídos na notificação. |
| `Conversation` | `json.RawMessage` | Objeto JSON bruto com os dados da conversa incluídos na notificação. |
| `Inbox` | `json.RawMessage` | Objeto JSON bruto com os dados da caixa de entrada incluídos na notificação. |
| `Sender` | `json.RawMessage` | Objeto JSON bruto com os dados de quem originou o evento ou enviou a mensagem. |

**Erros para tratar:**

- `ErrInvalidSignature`: A assinatura ou o timestamp estão ausentes, malformados, fora da janela de tolerância (padrão de 5 minutos) ou não batem com o segredo. Rejeite a requisição com HTTP 401 e confira o segredo e o relógio do servidor.
- `ErrWebhookPayloadTooLarge`: O corpo do webhook ultrapassou o limite configurado (padrão de 1 MiB). Rejeite com HTTP 413 ou ajuste o limite com WithWebhookMaxBytes se realmente esperar cargas maiores.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
ev, err := chatwoot.ParseWebhook([]byte(`{"event":"message_created"}`), http.Header{}, chatwoot.NewSecret("wh-secret-exemplo"))
if err != nil {
	return err
}
fmt.Println(ev.Event)
```

### ReadAndParseWebhook

Lê o corpo da requisição HTTP de webhook respeitando o limite máximo de bytes configurado, valida a assinatura HMAC-SHA256 e decodifica o evento em WebhookEvent.

**Quando usar:** Dentro de um handler HTTP que recebe webhooks do Chatwoot, para limitar o tamanho do corpo, validar HMAC e decodificar o evento com segurança.

```go
func ReadAndParseWebhook(r io.Reader, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `r` | `io.Reader` | Sim | Leitor (por exemplo, req.Body) de onde os bytes do corpo do webhook serão lidos com proteção de tamanho. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos na requisição do webhook. |
| `secret` | `Secret` | Sim | Segredo de assinatura do webhook configurado no Chatwoot, encapsulado como Secret. |
| `opts` | `...WebhookOption` | Não | Opções opcionais de verificação, como limite máximo de bytes, janela de tolerância ou relógio customizado. |

**Retorno:** `(WebhookEvent, error)`. Devolve o evento verificado em WebhookEvent e um erro se a leitura falhar, exceder o limite de bytes, tiver assinatura inválida ou JSON inválido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Event` | `WebhookEventType` | Nome do evento emitido pelo Chatwoot, como "message_created". |
| `ID` | `int64` | Número identificador principal do recurso na raiz do evento (por exemplo, o ID da mensagem), quando presente. |
| `Content` | `string` | Texto da mensagem nos eventos ligados a mensagens (message_*). |
| `MessageType` | `MessageType` | Direção da mensagem nos eventos de mensagem, aceitando texto ou número. |
| `Private` | `bool` | Indica se a mensagem notificada é uma nota interna privada. |
| `CreatedAt` | `Timestamp` | Data e hora de criação do evento ou do recurso notificado, quando presente. |
| `Account` | `json.RawMessage` | Objeto JSON bruto com os dados da conta incluídos na notificação. |
| `Conversation` | `json.RawMessage` | Objeto JSON bruto com os dados da conversa incluídos na notificação. |
| `Inbox` | `json.RawMessage` | Objeto JSON bruto com os dados da caixa de entrada incluídos na notificação. |
| `Sender` | `json.RawMessage` | Objeto JSON bruto com os dados de quem originou o evento ou enviou a mensagem. |

**Erros para tratar:**

- `ErrWebhookPayloadTooLarge`: O corpo enviado ultrapassou o limite máximo de bytes (padrão de 1 MiB). Rejeite com HTTP 413 para proteger a memória ou aumente o teto com WithWebhookMaxBytes.
- `ErrInvalidSignature`: A assinatura ou o timestamp falharam na verificação HMAC ou estão fora da janela de tolerância. Responda com HTTP 401 e verifique o segredo configurado.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
ev, err := chatwoot.ReadAndParseWebhook(strings.NewReader(`{"event":"message_created"}`), http.Header{}, chatwoot.NewSecret("wh-secret-exemplo"))
if err != nil {
	return err
}
fmt.Println(ev.Event)
```

### VerifyWebhook

Confere se um webhook veio realmente do Chatwoot, validando a assinatura HMAC-SHA256 de "<timestamp>.<raw_body>" em tempo constante, a janela contra replay (padrão de 5 minutos) e o limite de tamanho (padrão de 1 MiB).

**Quando usar:** Quando quiser apenas conferir a autenticidade e a janela de timestamp de um webhook antes de encaminhá-lo para uma fila.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes exatos do corpo HTTP recebido do Chatwoot. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida contendo assinatura e timestamp. |
| `secret` | `Secret` | Sim | Segredo do webhook configurado no Chatwoot, encapsulado como Secret. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para ajustar tolerância de tempo, limite de bytes, relógio ou nomes dos cabeçalhos. |

**Retorno:** `error`. Devolve nil quando a assinatura é autêntica ou um erro descrevendo o motivo da rejeição.

**Erros para tratar:**

- `ErrInvalidSignature`: Assinatura ausente, malformada, incompatível com o HMAC ou com timestamp fora da tolerância. Descarte o evento com HTTP 401 e confira o segredo e o relógio.
- `ErrWebhookPayloadTooLarge`: O payload excedeu o limite máximo de bytes configurado (padrão de 1 MiB). Rejeite a requisição com HTTP 413 ou ajuste com WithWebhookMaxBytes.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if err := chatwoot.VerifyWebhook([]byte(`{"event":"message_created"}`), http.Header{}, chatwoot.NewSecret("wh-secret-exemplo")); err != nil {
	return err
}
```

### WithWebhookClock

Injeta uma função de relógio personalizada usada para validar o carimbo de tempo dos webhooks, útil principalmente em testes automatizados.

**Quando usar:** Em testes unitários de webhook, para fixar o relógio usado na validação da janela de timestamp.

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `now` | `func() time.Time` | Sim | Função que retorna o horário atual considerado na verificação; se for nil, mantém time.Now. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para passar a VerifyWebhook, ParseWebhook ou ReadAndParseWebhook.

**Exemplo:**

```go
opt := chatwoot.WithWebhookClock(func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC) })
_ = opt
```

### WithWebhookHeaders

Permite trocar os nomes dos cabeçalhos HTTP onde o SDK procura a assinatura e o timestamp do webhook (os padrões são X-Chatwoot-Signature e X-Chatwoot-Timestamp). Nomes vazios mantêm o padrão.

**Quando usar:** Quando um proxy ou versão customizada encaminhar a assinatura ou o timestamp do webhook em cabeçalhos com nomes diferentes.

```go
func WithWebhookHeaders(signatureHeader, timestampHeader string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `signatureHeader` | `string` | Sim | Nome alternativo do cabeçalho HTTP que traz a assinatura HMAC no formato sha256=<hex>. |
| `timestampHeader` | `string` | Sim | Nome alternativo do cabeçalho HTTP que traz o timestamp Unix em segundos. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para passar às funções de validação de webhook.

**Exemplo:**

```go
opt := chatwoot.WithWebhookHeaders("X-Forwarded-Signature", "X-Forwarded-Timestamp")
_ = opt
```

### WithWebhookMaxBytes

Define o tamanho máximo aceito, em bytes, para o corpo de um webhook (o padrão é 1 MiB). Valores menores ou iguais a zero mantêm o padrão.

**Quando usar:** Quando precisar alterar o limite padrão de 1 MiB para leitura do corpo de webhooks em ReadAndParseWebhook.

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo de bytes aceitos no corpo da requisição de webhook. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para passar às funções de validação de webhook.

**Exemplo:**

```go
opt := chatwoot.WithWebhookMaxBytes(2 << 20)
_ = opt
```

### WithWebhookTolerance

Altera a janela máxima de diferença de relógio ou atraso aceita no timestamp do webhook (o padrão é 5 minutos). Valores menores ou iguais a zero mantêm o padrão.

**Quando usar:** Quando quiser ampliar ou reduzir a janela máxima de diferença de relógio aceita no timestamp do webhook.

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima aceita entre o horário atual e o timestamp enviado pelo Chatwoot. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption para passar às funções de validação de webhook.

**Exemplo:**

```go
opt := chatwoot.WithWebhookTolerance(2 * time.Minute)
_ = opt
```

## Funções auxiliares

### APIKeyAuth

Cria um autenticador que envia o token no cabeçalho legado api_access_token, usado em instâncias próprias do Chatwoot anteriores à versão v4.19.0.

**Quando usar:** Quando quiser montar um autenticador reutilizável por cabeçalho api_access_token para passar em WithAuth.

```go
func APIKeyAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso da conta ou do bot encapsulado como Secret para não vazar em logs. |

**Retorno:** `Authenticator`. Devolve um Authenticator pronto para uso com WithAuth em chamadas autenticadas.

**Exemplo:**

```go
auth := chatwoot.APIKeyAuth(chatwoot.NewSecret("cw-token-exemplo"))
c, err := chatwoot.NewClient(chatwoot.WithBaseURL("https://chat.example.com"), chatwoot.WithAuth(auth))
if err != nil {
	return err
}
_ = c
```

### APIKeyHeader

Cria um autenticador que envia a chave de acesso em um cabeçalho HTTP com o nome escolhido por você.

**Quando usar:** Quando um proxy ou instalação personalizada exigir a chave de API em um cabeçalho HTTP com nome diferente do padrão.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP que receberá a chave em cada requisição. |
| `key` | `Secret` | Sim | Chave de acesso encapsulada como Secret enviada no cabeçalho configurado. |

**Retorno:** `Authenticator`. Devolve um Authenticator que injeta o cabeçalho configurado em cada requisição.

**Exemplo:**

```go
auth := chatwoot.APIKeyHeader("X-Custom-Token", chatwoot.NewSecret("cw-token-exemplo"))
c, err := chatwoot.NewClient(chatwoot.WithBaseURL("https://chat.example.com"), chatwoot.WithAuth(auth))
if err != nil {
	return err
}
_ = c
```

### BearerAuth

Cria um autenticador que envia o cabeçalho Authorization: Bearer <token>, padrão suportado no Chatwoot a partir da versão v4.19.0.

**Quando usar:** Quando quiser criar um autenticador que envia Authorization: Bearer para a API de Plataforma ou proxy OAuth.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso encapsulado como Secret enviado no cabeçalho Authorization. |

**Retorno:** `Authenticator`. Devolve um Authenticator pronto para ser passado em WithAuth.

**Exemplo:**

```go
auth := chatwoot.BearerAuth(chatwoot.NewSecret("cw-bearer-exemplo"))
p, err := chatwoot.NewPlatformClient(chatwoot.WithBaseURL("https://chat.example.com"), chatwoot.WithAuth(auth))
if err != nil {
	return err
}
_ = p
```

### ComputeIdentifierHash

Calcula o hash HMAC-SHA256 em hexadecimal minúsculo para provar a identidade de um contato na Client API quando a caixa de entrada exige validação por HMAC.

**Quando usar:** Quando precisar assinar o identificador de um contato do widget web (HMAC-SHA256) para evitar falsificação de identidade na API Pública.

```go
func ComputeIdentifierHash(identifier string, hmacToken Secret) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `identifier` | `string` | Sim | Identificador único do contato (como ID de usuário ou e-mail) cujo hash será calculado. |
| `hmacToken` | `Secret` | Sim | Token secreto HMAC da caixa de entrada encapsulado como Secret. |

**Retorno:** `(string, error)`. Devolve a string hexadecimal para enviar em identifier_hash e um erro se o identificador ou o token estiver vazio.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
hash, err := chatwoot.ComputeIdentifierHash("cliente-42", chatwoot.NewSecret("hmac-inbox-exemplo"))
if err != nil {
	return err
}
fmt.Println(hash)
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas usada pelo cliente em falhas temporárias de leitura: até 3 tentativas no total, com espera exponencial entre 200 ms e 5 s.

**Quando usar:** Quando quiser partir da política padrão de retentativas do SDK e personalizar limites ou tempos antes de passar em WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve uma struct RetryPolicy configurada com os valores padrão do SDK.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas permitidas, incluindo a primeira chamada. O valor 1 desativa novas tentativas. |
| `MinDelay` | `time.Duration` | Tempo base de espera usado no cálculo do backoff exponencial entre tentativas. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera entre tentativas, servindo de teto tanto para o backoff exponencial quanto para o cabeçalho Retry-After. |

**Exemplo:**

```go
policy := chatwoot.DefaultRetryPolicy()
policy.MaxAttempts = 5
c, err := chatwoot.NewClient(chatwoot.WithBaseURL("https://chat.example.com"), chatwoot.WithAPIKey(chatwoot.NewSecret("cw-token-exemplo")), chatwoot.WithRetry(policy))
if err != nil {
	return err
}
_ = c
```

### NewClient

Cria o cliente principal da Application API do Chatwoot (/api/v1 e /api/v2), seguro para uso concorrente. Exige a URL base (WithBaseURL) e uma opção de autenticação (WithBearerToken, WithAPIKey ou WithAuth), sem modificar o *http.Client informado.

**Quando usar:** Ao iniciar a integração com a API de Aplicação do Chatwoot informando URL base e credenciais explicitamente no código.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista de opções de configuração do cliente, como URL base, autenticação, timeout, retries e logger. |

**Retorno:** `(*Client, error)`. Devolve o ponteiro *Client pronto para chamadas autenticadas e um erro se a configuração estiver incompleta ou inválida.

**Erros para tratar:**

- `ErrMissingBaseURL`: Nenhuma URL base foi informada. Passe WithBaseURL("https://...") ou use CloudBaseURL ao criar o cliente.
- `ErrMissingCredentials`: Nenhuma credencial foi configurada. Informe WithBearerToken, WithAPIKey ou WithAuth.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := chatwoot.NewClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-token-exemplo")),
)
if err != nil {
	return err
}
_ = c
```

### NewClientFromEnv

Cria o cliente da Application API lendo as variáveis de ambiente CHATWOOT_BASE_URL, CHATWOOT_API_TOKEN, CHATWOOT_AUTH_HEADER, CHATWOOT_TIMEOUT e CHATWOOT_ALLOW_INSECURE_HTTP. Opções passadas explicitamente em opts têm prioridade sobre o ambiente.

**Quando usar:** Ao inicializar o cliente da API de Aplicação lendo CHATWOOT_BASE_URL e CHATWOOT_API_TOKEN diretamente das variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções opcionais que sobrescrevem ou complementam os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Devolve o ponteiro *Client configurado e um erro se alguma variável for inválida ou se faltarem URL base ou credenciais.

**Erros para tratar:**

- `ErrMissingBaseURL`: CHATWOOT_BASE_URL não está definida e WithBaseURL não foi passado. Defina a variável ou informe WithBaseURL.
- `ErrMissingCredentials`: CHATWOOT_API_TOKEN não está definida e nenhuma opção de autenticação foi passada. Defina a variável ou use WithBearerToken/WithAPIKey.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := chatwoot.NewClientFromEnv(chatwoot.WithTimeout(15 * time.Second))
if err != nil {
	return err
}
_ = c
```

### NewPlatformClient

Cria o cliente da Platform API do Chatwoot (/platform/api/v1) para operações administrativas de Super Admin. Exige WithBaseURL e uma opção de autenticação (WithBearerToken, WithAPIKey ou WithAuth).

**Quando usar:** Ao administrar contas, usuários e bots globais pela API de Plataforma do Chatwoot com token de plataforma.

```go
func NewPlatformClient(opts ...Option) (*PlatformClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista de opções de configuração do cliente, incluindo URL base e token de Platform App. |

**Retorno:** `(*PlatformClient, error)`. Devolve o ponteiro *PlatformClient pronto para uso e um erro se a configuração estiver incompleta ou inválida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Accounts` | `*PlatformAccountsService` | Serviço para criar, consultar, atualizar e remover contas pela Platform API. |
| `AccountUsers` | `*PlatformAccountUsersService` | Serviço para vincular e gerenciar usuários dentro das contas pela Platform API. |
| `Users` | `*PlatformUsersService` | Serviço para gerenciar usuários, gerar links de login único (SSO) e emitir tokens pela Platform API. |
| `AgentBots` | `*PlatformAgentBotsService` | Serviço para gerenciar robôs globais de atendimento pela Platform API. |

**Erros para tratar:**

- `ErrMissingBaseURL`: Nenhuma URL base foi informada. Passe WithBaseURL com o endereço da instância Chatwoot.
- `ErrMissingCredentials`: Nenhuma credencial de Platform App foi informada. Passe WithBearerToken, WithAPIKey ou WithAuth.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
p, err := chatwoot.NewPlatformClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-platform-exemplo")),
)
if err != nil {
	return err
}
_ = p
```

### NewPlatformClientFromEnv

Cria o cliente da Platform API lendo CHATWOOT_BASE_URL, CHATWOOT_PLATFORM_TOKEN, CHATWOOT_AUTH_HEADER, CHATWOOT_TIMEOUT e CHATWOOT_ALLOW_INSECURE_HTTP. Opções em opts têm prioridade sobre o ambiente.

**Quando usar:** Ao criar o cliente da API de Plataforma usando CHATWOOT_BASE_URL e CHATWOOT_PLATFORM_TOKEN do ambiente.

```go
func NewPlatformClientFromEnv(opts ...Option) (*PlatformClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções opcionais que sobrescrevem ou complementam os valores lidos das variáveis de ambiente. |

**Retorno:** `(*PlatformClient, error)`. Devolve o ponteiro *PlatformClient configurado e um erro se alguma variável for inválida ou se faltarem URL base ou token.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Accounts` | `*PlatformAccountsService` | Serviço para criar, consultar, atualizar e remover contas pela Platform API. |
| `AccountUsers` | `*PlatformAccountUsersService` | Serviço para vincular e gerenciar usuários dentro das contas pela Platform API. |
| `Users` | `*PlatformUsersService` | Serviço para gerenciar usuários, gerar links de login único (SSO) e emitir tokens pela Platform API. |
| `AgentBots` | `*PlatformAgentBotsService` | Serviço para gerenciar robôs globais de atendimento pela Platform API. |

**Erros para tratar:**

- `ErrMissingBaseURL`: CHATWOOT_BASE_URL não está definida e WithBaseURL não foi passado. Defina a variável ou informe WithBaseURL.
- `ErrMissingCredentials`: CHATWOOT_PLATFORM_TOKEN não está definida e nenhuma opção de autenticação foi passada. Defina a variável ou passe o token por opção.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
p, err := chatwoot.NewPlatformClientFromEnv()
if err != nil {
	return err
}
_ = p
```

### NewPublicClient

Cria o cliente da Client API pública do Chatwoot (/public/api/v1), que identifica o cliente por identificadores na URL e nunca envia tokens de API. Exige WithBaseURL e rejeita qualquer opção de autenticação.

**Quando usar:** Ao integrar um site, app móvel ou canal próprio à API Pública do Chatwoot sem enviar token administrativo.

```go
func NewPublicClient(opts ...Option) (*PublicClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções de configuração do cliente público, como WithBaseURL, WithTimeout e WithRetry (sem credenciais). |

**Retorno:** `(*PublicClient, error)`. Devolve o ponteiro *PublicClient pronto para chamadas públicas e um erro se faltar URL base ou se houver autenticação configurada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Inboxes` | `*PublicInboxesService` | Serviço para consultar metadados públicos da caixa de entrada na Client API. |
| `Contacts` | `*PublicContactsService` | Serviço para criar, consultar e atualizar o contato na Client API. |
| `Conversations` | `*PublicConversationsService` | Serviço para abrir, listar e acompanhar conversas do contato na Client API. |
| `Messages` | `*PublicMessagesService` | Serviço para enviar, listar e atualizar mensagens do contato na Client API. |

**Erros para tratar:**

- `ErrMissingBaseURL`: Nenhuma URL base foi informada. Passe WithBaseURL com o endereço da instância Chatwoot.
- `ErrAuthNotAllowed`: Uma opção de autenticação foi passada ao cliente público. Remova WithBearerToken, WithAPIKey e WithAuth, ou use NewClient.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pub, err := chatwoot.NewPublicClient(chatwoot.WithBaseURL("https://chat.example.com"))
if err != nil {
	return err
}
_ = pub
```

### NewPublicClientFromEnv

Cria o cliente da Client API pública lendo apenas CHATWOOT_BASE_URL, CHATWOOT_TIMEOUT e CHATWOOT_ALLOW_INSECURE_HTTP. Nunca lê tokens do ambiente e rejeita opções de autenticação.

**Quando usar:** Ao criar o cliente da API Pública lendo CHATWOOT_BASE_URL das variáveis de ambiente.

```go
func NewPublicClientFromEnv(opts ...Option) (*PublicClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções opcionais que sobrescrevem ou complementam as variáveis de ambiente (sem opções de autenticação). |

**Retorno:** `(*PublicClient, error)`. Devolve o ponteiro *PublicClient configurado e um erro se alguma variável for inválida, se faltar URL base ou se forem passadas credenciais.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Inboxes` | `*PublicInboxesService` | Serviço para consultar metadados públicos da caixa de entrada na Client API. |
| `Contacts` | `*PublicContactsService` | Serviço para criar, consultar e atualizar o contato na Client API. |
| `Conversations` | `*PublicConversationsService` | Serviço para abrir, listar e acompanhar conversas do contato na Client API. |
| `Messages` | `*PublicMessagesService` | Serviço para enviar, listar e atualizar mensagens do contato na Client API. |

**Erros para tratar:**

- `ErrMissingBaseURL`: CHATWOOT_BASE_URL não está definida e WithBaseURL não foi passado. Defina a variável ou informe WithBaseURL.
- `ErrAuthNotAllowed`: Uma opção de autenticação foi passada em opts. Remova as credenciais ao usar o cliente público.
- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pub, err := chatwoot.NewPublicClientFromEnv()
if err != nil {
	return err
}
_ = pub
```

### NewSecret

Encapsula um token ou segredo no tipo Secret, que mascara o valor ao ser formatado em logs e evita vazamento acidental de credenciais.

**Quando usar:** Sempre que precisar encapsular um token ou segredo de webhook para impedir vazamento em logs e mensagens de erro.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível (como token de API ou segredo de webhook) que deve ser protegido contra exposição em logs. |

**Retorno:** `Secret`. Devolve um valor Secret contendo a string protegida.

**Exemplo:**

```go
sec := chatwoot.NewSecret("cw-token-exemplo")
fmt.Println(sec.String())
```

### NewTimestamp

Cria um Timestamp do SDK a partir de um time.Time do Go, convertendo o horário para UTC para envio consistente à API.

**Quando usar:** Ao converter um time.Time do Go para o tipo Timestamp aceito nos campos de data do SDK.

```go
func NewTimestamp(t time.Time) Timestamp
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `t` | `time.Time` | Sim | Instante de data e hora do tipo time.Time a ser convertido para UTC. |

**Retorno:** `Timestamp`. Devolve um Timestamp representando o mesmo instante em UTC.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Time` | `time.Time` | Instante convertido e armazenado em UTC no tipo padrão time.Time do Go. |

**Exemplo:**

```go
ts := chatwoot.NewTimestamp(time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC))
fmt.Println(ts.Time.Format(time.RFC3339))
```

### NoRetry

Devolve uma política de tentativas que executa cada requisição apenas uma vez, sem nenhuma repetição automática em caso de erro.

**Quando usar:** Quando precisar desligar todas as retentativas automáticas, como em testes ou rotinas com controle próprio de fila.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve uma RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas permitidas, incluindo a primeira chamada. O valor 1 desativa novas tentativas. |
| `MinDelay` | `time.Duration` | Tempo base de espera usado no cálculo do backoff exponencial entre tentativas. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera entre tentativas, servindo de teto tanto para o backoff exponencial quanto para o cabeçalho Retry-After. |

**Exemplo:**

```go
c, err := chatwoot.NewClient(
	chatwoot.WithBaseURL("https://chat.example.com"),
	chatwoot.WithAPIKey(chatwoot.NewSecret("cw-token-exemplo")),
	chatwoot.WithRetry(chatwoot.NoRetry()),
)
if err != nil {
	return err
}
_ = c
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `APIAccessTokenHeader` | `"api_access_token"` | Nome do cabeçalho HTTP usado pela API de Aplicação e pela API de Plataforma do Chatwoot para enviar o token de acesso (api_access_token). |
| `CloudBaseURL` | `"https://app.chatwoot.com"` | Endereço base oficial do Chatwoot Cloud (https://app.chatwoot.com). |
| `DefaultMaxWebhookBytes` | `-` | Tamanho máximo padrão aceito para o corpo de um webhook em ReadAndParseWebhook (1 MiB). |
| `DefaultWebhookDeliveryHeader` | `"X-Chatwoot-Delivery"` | Nome do cabeçalho HTTP que traz o identificador único de entrega do webhook no Chatwoot (X-Chatwoot-Delivery). |
| `DefaultWebhookSignatureHeader` | `"X-Chatwoot-Signature"` | Nome do cabeçalho HTTP que transporta a assinatura HMAC-SHA256 do webhook no Chatwoot (X-Chatwoot-Signature). |
| `DefaultWebhookTimestampHeader` | `"X-Chatwoot-Timestamp"` | Nome do cabeçalho HTTP que traz o timestamp Unix usado na assinatura do webhook do Chatwoot (X-Chatwoot-Timestamp). |
| `DefaultWebhookTolerance` | `-` | Janela máxima padrão de diferença de relógio aceita ao validar o timestamp de um webhook (5 minutos). |

### AgentRole

Lista os níveis de permissão disponíveis para um usuário cadastrado em uma conta do Chatwoot.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `AgentRoleAdministrator` | `administrator` | Administrador com acesso amplo para gerenciar configurações, equipes e agentes da conta. |
| `AgentRoleAgent` | `agent` | Atendente com permissão para responder conversas e usar recursos operacionais do dia a dia. |

### AvailabilityStatus

Define os estados possíveis de disponibilidade de um agente para receber e responder atendimentos.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `AvailabilityBusy` | `busy` | Agente conectado, mas ocupado no momento e sem prioridade para novos atendimentos. |
| `AvailabilityOffline` | `offline` | Agente desconectado e indisponível para atendimento. |
| `AvailabilityOnline` | `online` | Agente conectado e disponível para atender conversas. |

### ConversationPriority

Classifica o nível de urgência de uma conversa para ajudar a equipe a priorizar a fila de atendimento.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `PriorityHigh` | `high` | Prioridade alta, indicando atendimento que precisa de resposta rápida. |
| `PriorityLow` | `low` | Prioridade baixa, para demandas sem urgência imediata. |
| `PriorityMedium` | `medium` | Prioridade média, usada para o fluxo padrão de atendimento. |
| `PriorityNone` | `none` | Sem prioridade definida na conversa. |
| `PriorityUrgent` | `urgent` | Prioridade urgente, reservada para casos críticos que exigem ação imediata. |

### ConversationStatus

Identifica o estado atual de uma conversa no ciclo de atendimento do Chatwoot.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ConversationStatusAll` | `all` | Valor especial usado em filtros para incluir conversas em qualquer estado. |
| `ConversationStatusOpen` | `open` | Conversa aberta e ativa aguardando ou em atendimento pela equipe. |
| `ConversationStatusPending` | `pending` | Conversa pendente, geralmente sob responsabilidade de um robô ou aguardando triagem. |
| `ConversationStatusResolved` | `resolved` | Conversa encerrada porque a solicitação do cliente foi concluída. |
| `ConversationStatusSnoozed` | `snoozed` | Conversa temporariamente adiada até uma data e hora definidas. |

### MessageType

Indica a direção ou o papel de uma mensagem no Chatwoot. O SDK aceita automaticamente tanto os nomes em texto quanto os códigos numéricos (0, 1, 2, 3) usados em diferentes endpoints e webhooks.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `MessageTypeActivity` | `activity` | Registro automático de evento na conversa, como mudança de status ou troca de agente responsável. |
| `MessageTypeIncoming` | `incoming` | Mensagem enviada pelo cliente e recebida na caixa de entrada. |
| `MessageTypeOutgoing` | `outgoing` | Mensagem enviada pela equipe, por um robô ou por uma integração para o cliente. |
| `MessageTypeTemplate` | `template` | Mensagem disparada a partir de um modelo estruturado ou pré-aprovado pelo canal. |

### TypingStatus

Define o estado do indicador de digitação exibido em uma conversa.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `TypingStatusOff` | `off` | Desliga o indicador, mostrando que a pessoa parou de digitar. |
| `TypingStatusOn` | `on` | Liga o indicador, mostrando que a pessoa está digitando na conversa. |

### WebhookEventType

Identifica qual evento do Chatwoot disparou uma entrega de webhook. Tipos novos adicionados em versões futuras do Chatwoot são preservados sem erro.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookEventArticleCreated` | `article_created` | Disparado quando um novo artigo é criado na Central de Ajuda. |
| `WebhookEventArticleDeleted` | `article_deleted` | Disparado quando um artigo da Central de Ajuda é removido. |
| `WebhookEventArticleUpdated` | `article_updated` | Disparado quando um artigo da Central de Ajuda é editado. |
| `WebhookEventContactCreated` | `contact_created` | Disparado quando um novo contato é cadastrado na conta. |
| `WebhookEventContactUpdated` | `contact_updated` | Disparado quando os dados de um contato existente são alterados. |
| `WebhookEventConversationCreated` | `conversation_created` | Disparado quando uma nova conversa é aberta. |
| `WebhookEventConversationStatusChanged` | `conversation_status_changed` | Disparado quando a conversa muda de estado (por exemplo, de aberta para resolvida). |
| `WebhookEventConversationTypingOff` | `conversation_typing_off` | Disparado quando alguém para de digitar na conversa. |
| `WebhookEventConversationTypingOn` | `conversation_typing_on` | Disparado quando alguém começa a digitar na conversa. |
| `WebhookEventConversationUpdated` | `conversation_updated` | Disparado quando atributos ou metadados da conversa são atualizados. |
| `WebhookEventInboxCreated` | `inbox_created` | Disparado quando uma nova caixa de entrada é criada na conta. |
| `WebhookEventInboxUpdated` | `inbox_updated` | Disparado quando uma caixa de entrada existente tem suas configurações alteradas. |
| `WebhookEventMessageCreated` | `message_created` | Disparado quando uma nova mensagem ou nota interna é enviada em uma conversa. |
| `WebhookEventMessageUpdated` | `message_updated` | Disparado quando uma mensagem existente é alterada (como mudança no status de entrega). |
| `WebhookEventWebwidgetTriggered` | `webwidget_triggered` | Disparado quando um visitante abre ou interage com o widget de chat no site. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAuthNotAllowed` | Devolvido por NewPublicClient ou NewPublicClientFromEnv quando uma opção de autenticação é informada na API Pública. Remova WithAPIKey, WithBearerToken ou WithAuth ao criar o cliente público. |
| `ErrBadRequest` | O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente. |
| `ErrConflict` | Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente. |
| `ErrForbidden` | O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma. |
| `ErrInvalidSignature` | Devolvido quando a assinatura HMAC-SHA256 ou o timestamp do webhook não conferem com o segredo configurado. Responda HTTP 401 e verifique o segredo do webhook e o relógio do servidor. |
| `ErrMissingBaseURL` | Devolvido quando o cliente é criado sem endereço base definido. Informe WithBaseURL ou configure a variável de ambiente CHATWOOT_BASE_URL antes de iniciar. |
| `ErrMissingCredentials` | Devolvido por NewClientFromEnv ou NewPlatformClientFromEnv quando o token obrigatório não está presente no ambiente. Defina CHATWOOT_API_TOKEN ou CHATWOOT_PLATFORM_TOKEN e tente novamente. |
| `ErrNotFound` | O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir. |
| `ErrRateLimited` | Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente. |
| `ErrResponseTooLarge` | A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado. |
| `ErrServer` | Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir. |
| `ErrUnauthorized` | Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma). |
| `ErrUnprocessableEntity` | O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado. |
| `ErrWebhookPayloadTooLarge` | Devolvido por ReadAndParseWebhook quando o corpo recebido excede o limite configurado. Aumente o teto com WithWebhookMaxBytes se sua integração esperar cargas maiores. |
| `ErrWriteResponseUnreadable` | O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade. |

