# Referência de métodos do Orkesio SDK para Go

SDK da Promovaweb para você integrar a Orkesio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.DownloadMediaTo`](methods/client.md#clientdownloadmediato): Baixa o arquivo de uma URL temporária de mídia retornada por Messages.DownloadMedia direto para um io.Writer sem carregar tudo na memória. Nunca envia credenciais da Orkesio ao host da mídia e bloqueia redirecionamentos fora de HTTPS.
  - [`Client.DownloadMediaURL`](methods/client.md#clientdownloadmediaurl): Baixa o conteúdo binário de uma URL temporária de mídia para a memória. Nunca envia credenciais da Orkesio ao host da mídia e restringe redirecionamentos a HTTPS.
  - [`Client.ForInbox`](methods/client.md#clientforinbox): Cria uma cópia leve do cliente apontando para outra caixa de entrada, reaproveitando o transporte HTTP e as credenciais sem alterar o cliente original.
- [Accesses](methods/accesses.md)
  - [`Accesses.Create`](methods/accesses.md#accessescreate): Cria um novo token de acesso com permissão controlada (rota em preview na API 3.1.8). O segredo bruto do token é devolvido apenas nesta resposta. Nunca é repetida automaticamente.
  - [`Accesses.Delete`](methods/accesses.md#accessesdelete): Revoga e exclui permanentemente um token de acesso com escopo (rota em preview na API 3.1.8). Ação irreversível: qualquer integração usando este token perde acesso imediatamente. Nunca é repetida automaticamente.
  - [`Accesses.List`](methods/accesses.md#accesseslist): Lista todos os tokens de acesso com escopo visíveis para o token atual (rota em preview na API 3.1.8), sem expor os segredos completos.
  - [`Accesses.Me`](methods/accesses.md#accessesme): Consulta a identidade, o nível de permissão e as caixas de entrada acessíveis pelo token atual (rota em preview na API 3.1.8). Exige apenas o cabeçalho token.
  - [`Accesses.RotateToken`](methods/accesses.md#accessesrotatetoken): Gera um novo segredo para um token de acesso existente (rota em preview na API 3.1.8). O token anterior é invalidado imediatamente e não pode ser recuperado. Nunca é repetida automaticamente.
  - [`Accesses.Update`](methods/accesses.md#accessesupdate): Altera o rótulo ou o nível de permissão de um token de acesso existente (rota em preview na API 3.1.8). Nunca é repetida automaticamente.
- [Account](methods/account.md)
  - [`Account.GetPrivacy`](methods/account.md#accountgetprivacy): Consulta as configurações atuais de privacidade da conta WhatsApp vinculada à caixa de entrada.
  - [`Account.HistorySyncStatus`](methods/account.md#accounthistorysyncstatus): Consulta o andamento e o diagnóstico da sincronização inicial de histórico após o pareamento da caixa de entrada.
  - [`Account.ListDevices`](methods/account.md#accountlistdevices): Lista todos os dispositivos vinculados à conta WhatsApp da caixa de entrada.
  - [`Account.MessageLimits`](methods/account.md#accountmessagelimits): Consulta os limites e eventuais restrições ativas do WhatsApp para iniciar novas conversas a partir da caixa de entrada.
  - [`Account.UpdatePrivacy`](methods/account.md#accountupdateprivacy): Atualiza uma ou mais configurações de privacidade da conta WhatsApp vinculada à caixa de entrada. Envie apenas os campos que deseja mudar. Nunca é repetida automaticamente.
- [Blocks](methods/blocks.md)
  - [`Blocks.Block`](methods/blocks.md#blocksblock): Bloqueia um contato na conta WhatsApp da caixa de entrada, impedindo que ele envie mensagens ou faça chamadas. Nunca é repetida automaticamente.
  - [`Blocks.List`](methods/blocks.md#blockslist): Lista todos os contatos atualmente bloqueados na conta WhatsApp da caixa de entrada.
  - [`Blocks.Unblock`](methods/blocks.md#blocksunblock): Remove o bloqueio de um contato na conta WhatsApp da caixa de entrada, voltando a aceitar mensagens e chamadas dele. Nunca é repetida automaticamente.
- [Business](methods/business.md)
  - [`Business.AllCollections`](methods/business.md#businessallcollections): Percorre automaticamente todas as páginas de coleções do catálogo WhatsApp Business sem precisar controlar o cursor manualmente.
  - [`Business.AllProducts`](methods/business.md#businessallproducts): Percorre automaticamente todas as páginas de produtos do catálogo WhatsApp Business sem precisar controlar o cursor manualmente.
  - [`Business.CreateCollection`](methods/business.md#businesscreatecollection): Cria uma nova coleção no catálogo WhatsApp Business agrupando produtos existentes. Visível aos clientes após aprovação do WhatsApp. Nunca é repetida automaticamente.
  - [`Business.CreateProduct`](methods/business.md#businesscreateproduct): Cadastra um novo produto no catálogo WhatsApp Business com preço exato em Millies (milésimos da moeda, sem ponto flutuante). Fica visível aos clientes no catálogo quando IsHidden não estiver ligado. Nunca é repetida automaticamente.
  - [`Business.DeleteCollection`](methods/business.md#businessdeletecollection): Exclui permanentemente uma coleção do catálogo WhatsApp Business. Ação irreversível. Nunca é repetida automaticamente.
  - [`Business.DeleteProduct`](methods/business.md#businessdeleteproduct): Exclui permanentemente um produto do catálogo WhatsApp Business. Ação irreversível: o produto deixa de aparecer para clientes. Nunca é repetida automaticamente.
  - [`Business.GetProduct`](methods/business.md#businessgetproduct): Busca os detalhes completos de um produto específico do catálogo WhatsApp Business.
  - [`Business.GetProfile`](methods/business.md#businessgetprofile): Consulta o perfil comercial do WhatsApp Business de uma conversa ou da própria conta.
  - [`Business.ListCategories`](methods/business.md#businesslistcategories): Lista todas as categorias comerciais disponíveis no WhatsApp Business.
  - [`Business.ListCollections`](methods/business.md#businesslistcollections): Lista uma página de coleções do catálogo WhatsApp Business usando paginação por cursor.
  - [`Business.ListProducts`](methods/business.md#businesslistproducts): Lista uma página de produtos do catálogo WhatsApp Business usando paginação por cursor.
  - [`Business.UpdateCollection`](methods/business.md#businessupdatecollection): Altera o nome ou adiciona e remove produtos de uma coleção existente no catálogo WhatsApp Business. Nunca é repetida automaticamente.
  - [`Business.UpdateProduct`](methods/business.md#businessupdateproduct): Atualiza os campos informados de um produto existente no catálogo WhatsApp Business. Alterações ficam visíveis aos clientes. Nunca é repetida automaticamente.
  - [`Business.UpdateProfile`](methods/business.md#businessupdateprofile): Atualiza exatamente um campo (Description, Address ou Email) do perfil WhatsApp Business da caixa de entrada. Se zero ou mais de um campo forem preenchidos, falha localmente com ErrOneChangePerRequest antes de chamar a API. Nunca é repetida automaticamente.
- [Calls](methods/calls.md)
  - [`Calls.CreateToken`](methods/calls.md#callscreatetoken): Emite um token temporário para conectar um navegador ao motor de chamadas WebRTC/SIP da Orkesio (rota em preview na API 3.1.8). Nunca é repetida automaticamente.
  - [`Calls.ListAgents`](methods/calls.md#callslistagents): Lista os operadores atualmente conectados ao motor de chamadas da caixa de entrada (rota em preview na API 3.1.8).
  - [`Calls.Make`](methods/calls.md#callsmake): Inicia uma chamada de voz no WhatsApp para um contato. Atenção: toca no telefone de uma pessoa real no WhatsApp e não pode ser desfeita depois de disparada. Nunca é repetida automaticamente.
  - [`Calls.Reject`](methods/calls.md#callsreject): Recusa uma chamada recebida no WhatsApp. Nunca é repetida automaticamente.
- [Campaigns](methods/campaigns.md)
  - [`Campaigns.All`](methods/campaigns.md#campaignsall): Percorre automaticamente todas as páginas de campanhas que atendem ao filtro informado.
  - [`Campaigns.AllMessages`](methods/campaigns.md#campaignsallmessages): Percorre automaticamente todas as páginas de mensagens pertencentes a uma campanha.
  - [`Campaigns.Create`](methods/campaigns.md#campaignscreate): Cria e agenda uma campanha de disparo em massa no WhatsApp. Atenção: agenda o envio de mensagens para pessoas reais e não pode ser desfeita depois que o disparo começar. Nunca é repetida automaticamente.
  - [`Campaigns.Delete`](methods/campaigns.md#campaignsdelete): Exclui permanentemente uma campanha e seu registro. Ação irreversível. Nunca é repetida automaticamente.
  - [`Campaigns.DeleteMany`](methods/campaigns.md#campaignsdeletemany): Exclui permanentemente várias campanhas de uma vez conforme os filtros informados. Ação irreversível em massa. Nunca é repetida automaticamente.
  - [`Campaigns.Get`](methods/campaigns.md#campaignsget): Busca os detalhes completos e contadores de progresso de uma campanha específica.
  - [`Campaigns.List`](methods/campaigns.md#campaignslist): Lista uma página de campanhas da caixa de entrada usando paginação por cursor.
  - [`Campaigns.ListMessages`](methods/campaigns.md#campaignslistmessages): Lista uma página de mensagens geradas por uma campanha específica.
  - [`Campaigns.Stats`](methods/campaigns.md#campaignsstats): Consulta o estado atual e a taxa de processamento do motor de campanhas da caixa de entrada.
  - [`Campaigns.Update`](methods/campaigns.md#campaignsupdate): Pausa, retoma ou reagenda uma campanha existente. Nunca é repetida automaticamente.
- [Chats](methods/chats.md)
  - [`Chats.All`](methods/chats.md#chatsall): Percorre automaticamente todas as páginas de conversas que atendem aos filtros informados.
  - [`Chats.Count`](methods/chats.md#chatscount): Consulta a contagem consolidada de conversas (totais, abertas, arquivadas, grupos, bloqueadas, por etiqueta, atendente e tag).
  - [`Chats.Delete`](methods/chats.md#chatsdelete): Exclui uma conversa e suas mensagens no WhatsApp, no armazenamento local da Orkesio ou em ambos. Ação irreversível: o histórico apagado não pode ser recuperado. Nunca é repetida automaticamente.
  - [`Chats.Get`](methods/chats.md#chatsget): Busca os detalhes completos de uma conversa específica, incluindo dados do lead e última mensagem.
  - [`Chats.List`](methods/chats.md#chatslist): Lista uma página de conversas da caixa de entrada com filtros de atendimento, etiquetas e CRM.
  - [`Chats.Picture`](methods/chats.md#chatspicture): Obtém a URL da foto de perfil de uma conversa ou grupo.
  - [`Chats.RefreshNotes`](methods/chats.md#chatsrefreshnotes): Recarrega as anotações do WhatsApp Business associadas a uma conversa. Nunca é repetida automaticamente.
  - [`Chats.RequestHistory`](methods/chats.md#chatsrequesthistory): Solicita mensagens mais antigas de uma conversa diretamente ao aparelho vinculado. Nunca é repetida automaticamente.
  - [`Chats.Resolve`](methods/chats.md#chatsresolve): Marca uma ou mais conversas que estavam aguardando resposta como resolvidas. Nunca é repetida automaticamente.
  - [`Chats.SendPresence`](methods/chats.md#chatssendpresence): Envia um indicador de presença (digitando, gravando áudio ou pausado) para uma conversa. Atenção: o status aparece em tempo real para o cliente final no WhatsApp. Nunca é repetida automaticamente.
  - [`Chats.Update`](methods/chats.md#chatsupdate): Atualiza atributos de atendimento e organização de uma conversa (responsável, chamado, arquivamento, fixação, silenciamento, mensagens temporárias, etiquetas e notas). Nunca é repetida automaticamente.
- [Chatwoot](methods/chatwoot.md)
  - [`Chatwoot.Get`](methods/chatwoot.md#chatwootget): Consulta a configuração atual e o diagnóstico de saúde da integração com o Chatwoot.
  - [`Chatwoot.Update`](methods/chatwoot.md#chatwootupdate): Substitui completamente a configuração da integração com o Chatwoot (PUT). Envie todos os campos que deseja manter para evitar limpar opções existentes. Nunca é repetida automaticamente.
- [Contacts](methods/contacts.md)
  - [`Contacts.All`](methods/contacts.md#contactsall): Percorre automaticamente todas as páginas de contatos salvos na agenda da caixa de entrada.
  - [`Contacts.Delete`](methods/contacts.md#contactsdelete): Remove um contato da agenda da caixa de entrada. Ação irreversível no cadastro da agenda. Nunca é repetida automaticamente.
  - [`Contacts.List`](methods/contacts.md#contactslist): Lista uma página de contatos da agenda da caixa de entrada usando paginação por cursor.
  - [`Contacts.Save`](methods/contacts.md#contactssave): Salva ou atualiza o nome de um contato na agenda da caixa de entrada. Nunca é repetida automaticamente.
- [Events](methods/events.md)
  - [`Events.Stream`](methods/events.md#eventsstream): Abre uma conexão contínua SSE (GET /events) enviando token e inboxid apenas em cabeçalhos HTTP, deduplicando eventos por ID e reconectando automaticamente quando configurado. Como a Orkesio não reenvia eventos perdidos durante desconexões, o primeiro evento após reconectar vem com Reconnected igual a true.
- [Groups](methods/groups.md)
  - [`Groups.AcceptInvite`](methods/groups.md#groupsacceptinvite): Faz a caixa de entrada entrar em um grupo do WhatsApp usando o código de convite. Nunca é repetida automaticamente.
  - [`Groups.All`](methods/groups.md#groupsall): Percorre automaticamente todas as páginas de grupos da caixa de entrada.
  - [`Groups.Create`](methods/groups.md#groupscreate): Cria um novo grupo ou comunidade no WhatsApp. Atenção: notifica imediatamente os participantes reais adicionados. Nunca é repetida automaticamente.
  - [`Groups.Get`](methods/groups.md#groupsget): Busca os metadados detalhados de um grupo específico do WhatsApp.
  - [`Groups.GetInvite`](methods/groups.md#groupsgetinvite): Consulta uma prévia dos dados de um grupo a partir do código de convite sem entrar nele.
  - [`Groups.Leave`](methods/groups.md#groupsleave): Remove a caixa de entrada de um grupo do WhatsApp. Atenção: para voltar depois será necessário novo convite ou adição por um administrador. Nunca é repetida automaticamente.
  - [`Groups.List`](methods/groups.md#groupslist): Lista uma página de grupos da caixa de entrada usando paginação por cursor.
  - [`Groups.ResetInviteLink`](methods/groups.md#groupsresetinvitelink): Revoga o link de convite atual do grupo e gera um novo. O link antigo deixa de funcionar imediatamente. Nunca é repetida automaticamente.
  - [`Groups.Update`](methods/groups.md#groupsupdate): Altera exatamente um atributo de um grupo do WhatsApp por chamada. Se zero ou mais de um campo alterável forem preenchidos, falha localmente com ErrOneChangePerRequest antes de chamar a API. Nunca é repetida automaticamente.
  - [`Groups.UpdateParticipants`](methods/groups.md#groupsupdateparticipants): Adiciona, remove, promove a administrador ou rebaixa participantes em um grupo do WhatsApp. Atenção: afeta e notifica pessoas reais no grupo. Nunca é repetida automaticamente.
  - [`Groups.UpdateSubgroups`](methods/groups.md#groupsupdatesubgroups): Vincula ou desvincula subgrupos em uma Comunidade do WhatsApp. Nunca é repetida automaticamente.
- [Inbox](methods/inbox.md)
  - [`Inbox.Connect`](methods/inbox.md#inboxconnect): Inicia o pareamento da caixa de entrada com o WhatsApp Web por QR Code ou código de pareamento por telefone. Nunca é repetida automaticamente.
  - [`Inbox.Delete`](methods/inbox.md#inboxdelete): Exclui permanentemente a caixa de entrada alvo e seus dados na Orkesio. Ação irreversível: encerra o vínculo e apaga o registro da caixa. Nunca é repetida automaticamente.
  - [`Inbox.Disconnect`](methods/inbox.md#inboxdisconnect): Desconecta a caixa de entrada do WhatsApp Web encerrando a sessão pareada. Para voltar a enviar mensagens será preciso parear novamente. Nunca é repetida automaticamente.
  - [`Inbox.Group`](methods/inbox.md#inboxgroup): Consulta o grupo de caixas de entrada que compartilham dados de CRM para o token atual (rota em preview na API 3.1.8). Exige apenas o cabeçalho token.
  - [`Inbox.JoinGroup`](methods/inbox.md#inboxjoingroup): Vincula a caixa de entrada atual a outra caixa em um grupo compartilhado de CRM usando o token principal da outra caixa (rota em preview na API 3.1.8). Nunca é repetida automaticamente.
  - [`Inbox.LeaveGroup`](methods/inbox.md#inboxleavegroup): Remove a caixa de entrada atual do seu grupo compartilhado de CRM (rota em preview na API 3.1.8). Nunca é repetida automaticamente.
  - [`Inbox.RemoveGroupMember`](methods/inbox.md#inboxremovegroupmember): Remove outra conta membro do grupo compartilhado de caixas de entrada (rota em preview na API 3.1.8). Nunca é repetida automaticamente.
  - [`Inbox.Reset`](methods/inbox.md#inboxreset): Reinicia a conexão WhatsApp da caixa de entrada sem apagar a configuração. Pode causar breve interrupção no envio e recebimento. Nunca é repetida automaticamente.
  - [`Inbox.Status`](methods/inbox.md#inboxstatus): Consulta o estado atual de conexão da caixa de entrada, além de QR Code ou código de pareamento quando estiver aguardando vínculo.
  - [`Inbox.Update`](methods/inbox.md#inboxupdate): Atualiza o nome de exibição ou a presença padrão da caixa de entrada. Nunca é repetida automaticamente.
- [Inboxes](methods/inboxes.md)
  - [`Inboxes.Create`](methods/inboxes.md#inboxescreate): Provisiona uma nova caixa de entrada no servidor Orkesio. Exige admintoken. O token principal gerado vem na resposta e deve ser guardado com segurança. Nunca é repetida automaticamente.
  - [`Inboxes.List`](methods/inboxes.md#inboxeslist): Lista todas as caixas de entrada existentes no servidor Orkesio. Exige admintoken.
  - [`Inboxes.RotateToken`](methods/inboxes.md#inboxesrotatetoken): Gera um novo token principal para uma caixa de entrada específica. Exige admintoken. Ação irreversível: o token antigo deixa de funcionar imediatamente e pode desconectar integrações ativas. Nunca é repetida automaticamente.
  - [`Inboxes.UpdateAdminFields`](methods/inboxes.md#inboxesupdateadminfields): Atualiza os campos livres de metadados administrativos de uma caixa de entrada. Exige admintoken. Nunca é repetida automaticamente.
- [Labels](methods/labels.md)
  - [`Labels.Create`](methods/labels.md#labelscreate): Cria uma nova etiqueta do WhatsApp Business na caixa de entrada. Nunca é repetida automaticamente.
  - [`Labels.Delete`](methods/labels.md#labelsdelete): Exclui permanentemente uma etiqueta do WhatsApp Business. Ação irreversível. Nunca é repetida automaticamente.
  - [`Labels.List`](methods/labels.md#labelslist): Lista todas as etiquetas do WhatsApp Business cadastradas na caixa de entrada.
  - [`Labels.Sync`](methods/labels.md#labelssync): Sincroniza as etiquetas da caixa de entrada com o WhatsApp Business. Nunca é repetida automaticamente.
  - [`Labels.Update`](methods/labels.md#labelsupdate): Edita o nome ou a cor de uma etiqueta existente do WhatsApp Business (PUT). Envie os campos desejados para não limpar valores omitidos. Nunca é repetida automaticamente.
- [Leads](methods/leads.md)
  - [`Leads.All`](methods/leads.md#leadsall): Percorre automaticamente todas as páginas de leads do CRM que atendem aos filtros informados.
  - [`Leads.CreateTag`](methods/leads.md#leadscreatetag): Cria uma nova tag ou coluna kanban no CRM de leads da Orkesio. Nunca é repetida automaticamente.
  - [`Leads.DeleteTag`](methods/leads.md#leadsdeletetag): Exclui permanentemente uma tag do CRM de leads. Ação irreversível. Nunca é repetida automaticamente.
  - [`Leads.Get`](methods/leads.md#leadsget): Busca os dados completos de um lead específico no CRM pelo identificador dele.
  - [`Leads.GetFields`](methods/leads.md#leadsgetfields): Consulta os nomes de exibição atribuídos aos campos personalizados de lead (field01 a field20).
  - [`Leads.List`](methods/leads.md#leadslist): Lista uma página de leads do CRM usando paginação por cursor e filtros por funil, tag ou quadro.
  - [`Leads.ListTags`](methods/leads.md#leadslisttags): Lista todas as tags e colunas kanban cadastradas no CRM de leads.
  - [`Leads.Update`](methods/leads.md#leadsupdate): Atualiza dados cadastrais, funil, tags, notas e campos personalizados de um lead no CRM. Nunca é repetida automaticamente.
  - [`Leads.UpdateFields`](methods/leads.md#leadsupdatefields): Atualiza os nomes de exibição dos campos personalizados de lead (field01 a field20). Nunca é repetida automaticamente.
  - [`Leads.UpdateTag`](methods/leads.md#leadsupdatetag): Atualiza o nome, a exibição no kanban, a ordem ou o quadro de uma tag do CRM. Nunca é repetida automaticamente.
- [Messages](methods/messages.md)
  - [`Messages.Activity`](methods/messages.md#messagesactivity): Consulta o resumo de volume de mensagens enviadas e recebidas nas últimas 24 horas, além de inventário da caixa e falhas recentes de webhook.
  - [`Messages.All`](methods/messages.md#messagesall): Percorre automaticamente todas as páginas de mensagens que atendem aos filtros informados.
  - [`Messages.Delete`](methods/messages.md#messagesdelete): Apaga uma mensagem para todos os participantes da conversa. Atenção: ação irreversível e visível para pessoas reais no WhatsApp. Nunca é repetida automaticamente.
  - [`Messages.DownloadMedia`](methods/messages.md#messagesdownloadmedia): Gera uma URL pública temporária (válida por 48 horas, que abre sem token) para baixar a mídia de uma mensagem, com opção de base64 ou transcrição de áudio. Para baixar o arquivo com segurança em Go, use Client.DownloadMediaTo ou Client.DownloadMediaURL. Nunca é repetida automaticamente.
  - [`Messages.Edit`](methods/messages.md#messagesedit): Edita o texto de uma mensagem já enviada ou reagenda uma mensagem programada. Atenção: altera conteúdo visível para pessoas reais no WhatsApp. Nunca é repetida automaticamente.
  - [`Messages.List`](methods/messages.md#messageslist): Lista uma página de mensagens da caixa de entrada com filtros por conversa, texto, tipo, direção e período.
  - [`Messages.MarkRead`](methods/messages.md#messagesmarkread): Marca uma ou mais mensagens recebidas como lidas ou reproduzidas. Atenção: pode exibir confirmação de leitura ao cliente final conforme a privacidade da conta. Nunca é repetida automaticamente.
  - [`Messages.Pin`](methods/messages.md#messagespin): Fixa ou desafixa uma mensagem no topo de uma conversa. Atenção: a alteração aparece para todos os participantes da conversa. Nunca é repetida automaticamente.
  - [`Messages.React`](methods/messages.md#messagesreact): Adiciona ou remove uma reação com emoji em uma mensagem. Atenção: envia a reação para pessoas reais na conversa. Nunca é repetida automaticamente.
  - [`Messages.Receipts`](methods/messages.md#messagesreceipts): Consulta os recibos individuais de entrega, leitura e reprodução de uma mensagem por participante.
  - [`Messages.Reload`](methods/messages.md#messagesreload): Solicita novamente uma mensagem específica ao aparelho vinculado quando ela chegou incompleta ou precisa ser reprocessada. Nunca é repetida automaticamente.
  - [`Messages.Send`](methods/messages.md#messagessend): Envia uma mensagem de qualquer tipo suportado (texto, imagem, vídeo, áudio, documento, localização, contatos, enquete, botões, lista, carrossel, cobrança, evento, álbum, figurinhas ou resposta interativa). Atenção: entrega conteúdo a pessoas reais no WhatsApp (e pode enviar cobranças no tipo payment) e nunca é repetida automaticamente. O status "queued" significa que entrou na fila, não que já foi entregue.
  - [`Messages.UpdatePaymentStatus`](methods/messages.md#messagesupdatepaymentstatus): Atualiza o status de uma mensagem de cobrança enviada anteriormente no WhatsApp. Atenção: envia uma atualização de pagamento visível para o cliente final na conversa e nunca é repetida automaticamente.
- [Newsletters](methods/newsletters.md)
  - [`Newsletters.AcceptAdmin`](methods/newsletters.md#newslettersacceptadmin): Aceita um convite pendente para administrar um Canal do WhatsApp. Nunca é repetida automaticamente.
  - [`Newsletters.AllPosts`](methods/newsletters.md#newslettersallposts): Percorre automaticamente todas as páginas de publicações de um Canal do WhatsApp.
  - [`Newsletters.AllSearch`](methods/newsletters.md#newslettersallsearch): Percorre automaticamente todas as páginas de Canais públicos do WhatsApp encontrados na busca.
  - [`Newsletters.Create`](methods/newsletters.md#newsletterscreate): Cria um novo Canal do WhatsApp administrado pela caixa de entrada. Nunca é repetida automaticamente.
  - [`Newsletters.Delete`](methods/newsletters.md#newslettersdelete): Exclui permanentemente um Canal do WhatsApp do qual a caixa de entrada é dona. Ação irreversível: encerra o Canal para todos os seguidores. Nunca é repetida automaticamente.
  - [`Newsletters.DeletePost`](methods/newsletters.md#newslettersdeletepost): Exclui permanentemente uma publicação de um Canal do WhatsApp. Ação irreversível para todos os seguidores. Nunca é repetida automaticamente.
  - [`Newsletters.EditPost`](methods/newsletters.md#newsletterseditpost): Edita o texto ou a legenda de uma publicação existente em um Canal do WhatsApp. Atenção: altera conteúdo visível para todos os seguidores. Nunca é repetida automaticamente.
  - [`Newsletters.Follow`](methods/newsletters.md#newslettersfollow): Passa a seguir um Canal do WhatsApp com a caixa de entrada atual. Nunca é repetida automaticamente.
  - [`Newsletters.Get`](methods/newsletters.md#newslettersget): Busca os metadados completos de um Canal do WhatsApp pelo identificador.
  - [`Newsletters.GetInvite`](methods/newsletters.md#newslettersgetinvite): Consulta uma prévia de um Canal do WhatsApp a partir da chave de convite pública.
  - [`Newsletters.InviteAdmin`](methods/newsletters.md#newslettersinviteadmin): Convida outro usuário do WhatsApp para administrar o Canal. Atenção: envia convite ao usuário real. Nunca é repetida automaticamente.
  - [`Newsletters.List`](methods/newsletters.md#newsletterslist): Lista todos os Canais do WhatsApp seguidos ou administrados pela caixa de entrada.
  - [`Newsletters.ListPosts`](methods/newsletters.md#newsletterslistposts): Lista uma página de publicações de um Canal do WhatsApp usando paginação por cursor.
  - [`Newsletters.MarkPostsViewed`](methods/newsletters.md#newslettersmarkpostsviewed): Marca publicações de um Canal do WhatsApp como visualizadas. Nunca é repetida automaticamente.
  - [`Newsletters.ReactToPost`](methods/newsletters.md#newslettersreacttopost): Adiciona ou remove uma reação com emoji em uma publicação de um Canal do WhatsApp. Nunca é repetida automaticamente.
  - [`Newsletters.RemoveAdmin`](methods/newsletters.md#newslettersremoveadmin): Remove um administrador de um Canal do WhatsApp. Nunca é repetida automaticamente.
  - [`Newsletters.RevokeAdminInvite`](methods/newsletters.md#newslettersrevokeadmininvite): Cancela um convite pendente de administração de um Canal do WhatsApp. Nunca é repetida automaticamente.
  - [`Newsletters.Search`](methods/newsletters.md#newsletterssearch): Pesquisa Canais públicos no diretório do WhatsApp usando paginação por cursor.
  - [`Newsletters.SubscribeLiveUpdates`](methods/newsletters.md#newsletterssubscribeliveupdates): Ativa temporariamente o recebimento de atualizações ao vivo de visualizações e reações de um Canal do WhatsApp. Nunca é repetida automaticamente.
  - [`Newsletters.TransferOwner`](methods/newsletters.md#newsletterstransferowner): Transfere a propriedade de um Canal do WhatsApp para outro usuário. Atenção: ação sensível que entrega o controle principal do Canal e só pode ser revertida pelo novo dono. Nunca é repetida automaticamente.
  - [`Newsletters.Unfollow`](methods/newsletters.md#newslettersunfollow): Deixa de seguir um Canal do WhatsApp. Nunca é repetida automaticamente.
  - [`Newsletters.Update`](methods/newsletters.md#newslettersupdate): Atualiza exatamente um atributo de um Canal do WhatsApp por chamada. Se zero ou mais de um campo alterável forem preenchidos, falha localmente com ErrOneChangePerRequest antes de chamar a API. Nunca é repetida automaticamente.
- [Numbers](methods/numbers.md)
  - [`Numbers.Check`](methods/numbers.md#numberscheck): Verifica se os números de telefone informados têm conta ativa no WhatsApp e devolve o identificador pronto para envio. Nunca é repetida automaticamente.
- [Profile](methods/profile.md)
  - [`Profile.Update`](methods/profile.md#profileupdate): Atualiza o nome de exibição, foto, recado ou @username do perfil WhatsApp da caixa de entrada. Alterações ficam visíveis para os contatos. Nunca é repetida automaticamente.
- [Proxy](methods/proxy.md)
  - [`Proxy.Get`](methods/proxy.md#proxyget): Consulta a configuração atual de proxy da caixa de entrada e o resultado do último teste de conectividade.
  - [`Proxy.ListCities`](methods/proxy.md#proxylistcities): Lista as cidades disponíveis para proxy residencial. Rota pública sem autenticação, com limite de 120 requisições por minuto por IP.
  - [`Proxy.ListCountries`](methods/proxy.md#proxylistcountries): Lista os países disponíveis para proxy residencial. Rota pública sem autenticação, com limite de 120 requisições por minuto por IP.
  - [`Proxy.Update`](methods/proxy.md#proxyupdate): Altera a configuração de proxy da caixa de entrada ou força a troca de IP. Pode causar breve reconexão da sessão WhatsApp. Nunca é repetida automaticamente.
- [Queue](methods/queue.md)
  - [`Queue.Clear`](methods/queue.md#queueclear): Cancela todas as mensagens pendentes que ainda aguardam na fila de envio da caixa de entrada. Ação irreversível: as mensagens canceladas não serão enviadas. Nunca é repetida automaticamente.
  - [`Queue.Get`](methods/queue.md#queueget): Consulta o estado atual da fila de envio da caixa de entrada, incluindo pendentes, em processamento e prontidão da sessão.
  - [`Queue.Settings`](methods/queue.md#queuesettings): Consulta os intervalos mínimo e máximo de espera configurados entre envios consecutivos na fila.
  - [`Queue.UpdateSettings`](methods/queue.md#queueupdatesettings): Atualiza os intervalos mínimo e máximo de espera entre mensagens consecutivas na fila de envio. Nunca é repetida automaticamente.
- [Replies](methods/replies.md)
  - [`Replies.All`](methods/replies.md#repliesall): Percorre automaticamente todas as páginas de respostas rápidas cadastradas na caixa de entrada.
  - [`Replies.Create`](methods/replies.md#repliescreate): Cria uma nova resposta rápida na caixa de entrada. Nunca é repetida automaticamente.
  - [`Replies.Delete`](methods/replies.md#repliesdelete): Exclui permanentemente uma resposta rápida da caixa de entrada. Ação irreversível. Nunca é repetida automaticamente.
  - [`Replies.Get`](methods/replies.md#repliesget): Busca os detalhes e o conteúdo de uma resposta rápida específica pelo identificador.
  - [`Replies.List`](methods/replies.md#replieslist): Lista uma página de respostas rápidas cadastradas na caixa de entrada usando paginação por cursor.
  - [`Replies.Update`](methods/replies.md#repliesupdate): Atualiza o atalho ou o conteúdo de uma resposta rápida existente. Nunca é repetida automaticamente.
- [Server](methods/server.md)
  - [`Server.Restart`](methods/server.md#serverrestart): Agenda o reinício da aplicação do servidor Orkesio. Exige admintoken. Atenção: derruba conexões ativas e descarta novas tentativas de webhook que estejam pendentes em memória. Nunca é repetida automaticamente.
  - [`Server.RotateAdminToken`](methods/server.md#serverrotateadmintoken): Gera um novo admintoken global para o servidor Orkesio. Exige o admintoken atual. Ação irreversível: o admintoken anterior deixa de funcionar imediatamente. Nunca é repetida automaticamente.
  - [`Server.Status`](methods/server.md#serverstatus): Consulta o estado público de saúde, versão em execução e contagem de caixas de entrada do servidor Orkesio. Rota pública: não envia cabeçalhos de autenticação.
- [StatusPosts](methods/statusposts.md)
  - [`StatusPosts.All`](methods/statusposts.md#statuspostsall): Percorre automaticamente todas as páginas de publicações do Status do WhatsApp.
  - [`StatusPosts.List`](methods/statusposts.md#statuspostslist): Lista uma página de publicações do Status do WhatsApp usando paginação por cursor.
  - [`StatusPosts.Post`](methods/statusposts.md#statuspostspost): Publica um novo Status no WhatsApp (texto, imagem, vídeo ou áudio). Atenção: o conteúdo fica imediatamente visível para contatos reais no WhatsApp e nunca é repetida automaticamente.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.AllFailures`](methods/webhooks.md#webhooksallfailures): Percorre automaticamente todas as páginas de falhas de entrega registradas para um webhook da caixa de entrada.
  - [`Webhooks.AllServerFailures`](methods/webhooks.md#webhooksallserverfailures): Percorre automaticamente todas as páginas de falhas do webhook global do servidor. Exige admintoken.
  - [`Webhooks.Create`](methods/webhooks.md#webhookscreate): Cria um novo webhook na caixa de entrada ou atualiza um existente com a mesma URL. Em criação nova (HTTP 201), o segredo de assinatura em Secret vem visível apenas uma vez e deve ser guardado. Nunca é repetida automaticamente.
  - [`Webhooks.Delete`](methods/webhooks.md#webhooksdelete): Remove permanentemente um webhook da caixa de entrada. Ação irreversível: o destino deixa de receber eventos imediatamente. Nunca é repetida automaticamente.
  - [`Webhooks.DeleteServer`](methods/webhooks.md#webhooksdeleteserver): Remove permanentemente o webhook global do servidor. Exige admintoken. Ação irreversível. Nunca é repetida automaticamente.
  - [`Webhooks.Get`](methods/webhooks.md#webhooksget): Busca a configuração e as métricas de saúde de um webhook específico da caixa de entrada.
  - [`Webhooks.GetServer`](methods/webhooks.md#webhooksgetserver): Consulta a configuração atual do webhook global do servidor. Exige admintoken.
  - [`Webhooks.List`](methods/webhooks.md#webhookslist): Lista todos os webhooks configurados na caixa de entrada.
  - [`Webhooks.ListFailures`](methods/webhooks.md#webhookslistfailures): Lista uma página de entregas que falharam em um webhook específico da caixa de entrada.
  - [`Webhooks.ListServerFailures`](methods/webhooks.md#webhookslistserverfailures): Lista uma página de falhas de entrega do webhook global do servidor. Exige admintoken.
  - [`Webhooks.ResendFailures`](methods/webhooks.md#webhooksresendfailures): Coloca novamente na fila as entregas que falharam em um webhook da caixa de entrada. Nunca é repetida automaticamente.
  - [`Webhooks.ResendServerFailures`](methods/webhooks.md#webhooksresendserverfailures): Recoloca na fila as entregas que falharam no webhook global do servidor. Exige admintoken. Nunca é repetida automaticamente.
  - [`Webhooks.SetServer`](methods/webhooks.md#webhookssetserver): Cria ou atualiza o webhook global do servidor Orkesio. Exige admintoken. Se RotateSecret estiver ligado, o segredo anterior deixa de validar entregas imediatamente. Nunca é repetida automaticamente.
  - [`Webhooks.Update`](methods/webhooks.md#webhooksupdate): Atualiza a configuração de um webhook existente da caixa de entrada ou reativa um webhook desabilitado automaticamente. Se RotateSecret estiver ligado, o segredo anterior é invalidado imediatamente. Nunca é repetida automaticamente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAdminToken`](#withadmintoken): Define o token de administrador global do servidor, enviado exclusivamente no cabeçalho admintoken nas rotas administrativas e nunca misturado ao token da caixa de entrada.
  - [`WithBaseURL`](#withbaseurl): Define o endereço base do servidor Orkesio (por exemplo, https://sua-conta.orkesio.dev). Aceita apenas HTTPS, com exceção de endereços locais de loopback (localhost, 127.0.0.0/8 e ::1) para testes.
  - [`WithHTTPClient`](#withhttpclient): Define o *http.Client usado como base para as chamadas à API. O SDK faz uma cópia da estrutura para nunca modificar o cliente informado, preservando Transport e Jar.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente. Recusa nomes ou valores inválidos e bloqueia cabeçalhos reservados de autenticação e transporte (Authorization, token, inboxid, admintoken, Host, Content-Length).
  - [`WithInboxID`](#withinboxid): Define o identificador padrão da caixa de entrada enviado no cabeçalho inboxid nas rotas que operam sobre uma inbox.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para registrar resumos de requisição em nível Debug, sem gravar cabeçalhos, corpos nem query strings.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos do corpo de cada resposta HTTP antes de interromper a leitura com ErrResponseTooLarge.
  - [`WithRetry`](#withretry): Configura a política de novas tentativas automáticas para falhas transitórias em requisições seguras de leitura (GET, HEAD e OPTIONS). Escritas (POST, PUT, PATCH e DELETE) nunca se repetem sozinhas.
  - [`WithTimeout`](#withtimeout): Define o tempo limite de cada tentativa HTTP, cobrindo o envio da requisição e a leitura do corpo da resposta.
  - [`WithToken`](#withtoken): Define o token da caixa de entrada (token principal ou token de acesso com escopo) enviado no cabeçalho token.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão (orkesio-go/<Versão>) enviado nas requisições.
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Valida a assinatura Standard Webhooks da requisição recebida usando VerifyWebhook e decodifica o corpo JSON em um Event. Eventos novos ou desconhecidos são aceitos com o JSON bruto preservado em Event.Data.
  - [`VerifyWebhook`](#verifywebhook): Valida a autenticidade de uma entrega Standard Webhooks comparando HMAC-SHA256 em tempo constante sobre Webhook-Id, Webhook-Timestamp e payload, com chave base64 após o prefixo whsec_ e janela padrão de 5 minutos.
  - [`WithWebhookClock`](#withwebhookclock): Injeta uma função de relógio usada na validação do timestamp de webhooks, útil em testes determinísticos.
  - [`WithWebhookTolerance`](#withwebhooktolerance): Ajusta a janela máxima de diferença de tempo aceita no cabeçalho Webhook-Timestamp (padrão de 5 minutos). Valores menores ou iguais a zero mantêm o padrão de 5 minutos para não desligar a proteção contra replay.
- [Funções auxiliares](#funções-auxiliares)
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas usada por NewClient: até 3 tentativas no total, com espera exponencial de 200ms até 5s, aplicada apenas em requisições de leitura.
  - [`NewClient`](#newclient): Cria um novo cliente da Orkesio com as opções informadas. Exige pelo menos WithBaseURL e nunca modifica um *http.Client passado por fora.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente lendo ORKESIO_BASE_URL, ORKESIO_TOKEN, ORKESIO_INBOX_ID, ORKESIO_ADMIN_TOKEN e ORKESIO_TIMEOUT do ambiente. Opções passadas explicitamente em opts têm prioridade sobre as variáveis.
  - [`NewMillies`](#newmillies): Cria um valor monetário Millies (milésimos da unidade da moeda, sem ponto flutuante) a partir de um inteiro não negativo, usado em preços do catálogo WhatsApp.
  - [`NewPollChoice`](#newpollchoice): Monta uma opção de enquete (MessageChoice) marcada para serializar como string simples em JSON, no formato exigido pelas mensagens poll e poll_vote da Orkesio.
  - [`NewSecret`](#newsecret): Encapsula uma credencial sensível em Secret para impedir que ela vaze em logs, fmt.Printf ou serialização JSON.
  - [`NoRetry`](#noretry): Devolve uma política de retry com apenas 1 tentativa, desativando completamente novas tentativas automáticas.
  - [`ParseDecimalAmount`](#parsedecimalamount): Valida uma string numérica não negativa (como "0", "0.50" ou "49.90", recusando zeros à esquerda como "007.5") e cria um DecimalAmount para valores de cobrança sem float64.
  - [`ParseMillies`](#parsemillies): Converte uma string de 1 a 18 dígitos ASCII representando milésimos da moeda (por exemplo, "19990" para 19,99) em um valor Millies.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAdminToken

Define o token de administrador global do servidor, enviado exclusivamente no cabeçalho admintoken nas rotas administrativas e nunca misturado ao token da caixa de entrada.

**Quando usar:** Use ao criar o cliente para chamar rotas administrativas globais (Inboxes.*, Server.* ou webhook global do servidor).

```go
func WithAdminToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Segredo contendo o admintoken do servidor Orkesio, criado com NewSecret. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithAdminToken(orkesio.NewSecret("admtok_exemplo_001")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithBaseURL

Define o endereço base do servidor Orkesio (por exemplo, https://sua-conta.orkesio.dev). Aceita apenas HTTPS, com exceção de endereços locais de loopback (localhost, 127.0.0.0/8 e ::1) para testes.

**Quando usar:** Use sempre em NewClient para informar o endereço do seu servidor Orkesio.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base do servidor Orkesio sem barras extras no final. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret("tok_exemplo_001")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHTTPClient

Define o *http.Client usado como base para as chamadas à API. O SDK faz uma cópia da estrutura para nunca modificar o cliente informado, preservando Transport e Jar.

**Quando usar:** Use quando sua aplicação já gerencia um *http.Client próprio com proxy corporativo, TLS customizado ou pool de conexões.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Instância de *http.Client com transporte ou proxy customizado. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
hc := &http.Client{Timeout: 20 * time.Second}
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithHTTPClient(hc),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente. Recusa nomes ou valores inválidos e bloqueia cabeçalhos reservados de autenticação e transporte (Authorization, token, inboxid, admintoken, Host, Content-Length).

**Quando usar:** Use quando precisar enviar um cabeçalho HTTP fixo de rastreamento ou proxy em todas as chamadas.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP personalizado. |
| `value` | `string` | Sim | Valor fixo enviado no cabeçalho em cada requisição. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithHeader("X-App-Ambiente", "producao"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithInboxID

Define o identificador padrão da caixa de entrada enviado no cabeçalho inboxid nas rotas que operam sobre uma inbox.

**Quando usar:** Use para fixar a caixa de entrada padrão nas chamadas que exigem o cabeçalho inboxid.

```go
func WithInboxID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da caixa de entrada na Orkesio (por exemplo, inb_exemplo_001). |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret("tok_exemplo_001")),
	orkesio.WithInboxID("inb_exemplo_001"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithLogger

Configura um *slog.Logger para registrar resumos de requisição em nível Debug, sem gravar cabeçalhos, corpos nem query strings.

**Quando usar:** Use para inspecionar duração e status das requisições em logs estruturados sem registrar credenciais nem payloads.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger da biblioteca padrão do Go. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithLogger(slog.Default()),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos do corpo de cada resposta HTTP antes de interromper a leitura com ErrResponseTooLarge.

**Quando usar:** Use para aumentar ou reduzir o teto de leitura do corpo das respostas HTTP conforme o perfil da sua aplicação.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Tamanho máximo permitido em bytes para o corpo da resposta. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithMaxResponseBytes(8<<20),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithRetry

Configura a política de novas tentativas automáticas para falhas transitórias em requisições seguras de leitura (GET, HEAD e OPTIONS). Escritas (POST, PUT, PATCH e DELETE) nunca se repetem sozinhas.

**Quando usar:** Use para ajustar quantas vezes o SDK repete leituras em caso de erro temporário ou para desligar retries com NoRetry.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Quantidade total de tentativas, incluindo a primeira (1 desativa retries). |
| `policy.MinDelay` | `time.Duration` | Não | Intervalo inicial usado no recuo exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Teto de espera entre tentativas, inclusive ao respeitar Retry-After. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithRetry(orkesio.RetryPolicy{
		MaxAttempts: 4,
		MinDelay:    250 * time.Millisecond,
		MaxDelay:    4 * time.Second,
	}),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithTimeout

Define o tempo limite de cada tentativa HTTP, cobrindo o envio da requisição e a leitura do corpo da resposta.

**Quando usar:** Use para limitar o tempo máximo de espera de cada tentativa HTTP na sua aplicação.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima permitida por tentativa (por exemplo, 30 * time.Second). |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithToken

Define o token da caixa de entrada (token principal ou token de acesso com escopo) enviado no cabeçalho token.

**Quando usar:** Use para informar o token principal da caixa de entrada ou um token de acesso com escopo.

```go
func WithToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Segredo contendo o token da caixa de entrada, criado com NewSecret. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret("tok_exemplo_001")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão (orkesio-go/<Versão>) enviado nas requisições.

**Quando usar:** Use para identificar o nome e a versão do seu sistema nos logs do servidor Orkesio.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto do User-Agent que identifica a sua aplicação. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithUserAgent("meu-erp/1.0"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

## Webhooks

### ParseWebhook

Valida a assinatura Standard Webhooks da requisição recebida usando VerifyWebhook e decodifica o corpo JSON em um Event. Eventos novos ou desconhecidos são aceitos com o JSON bruto preservado em Event.Data.

**Quando usar:** Use no handler HTTP do seu webhook para validar a assinatura Standard Webhooks e já decodificar o evento em uma única chamada.

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (Event, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes brutos do corpo HTTP exatamente como recebidos da Orkesio, sem reformatar JSON. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição contendo Webhook-Id, Webhook-Timestamp e Webhook-Signature. |
| `secret` | `Secret` | Sim | Segredo de assinatura do webhook (formato whsec_...) encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções opcionais como WithWebhookTolerance ou WithWebhookClock para ajustar janela e relógio. |

**Retorno:** `(Event, error)`. Devolve o Event decodificado e eventual erro de assinatura ou JSON inválido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do evento (por exemplo, evt_01JAB3K9...). |
| `Type` | `EventType` | Tipo do evento entregue. |
| `CreatedAt` | `time.Time` | Data e hora em UTC em que o evento ocorreu. |
| `Inbox` | `EventInbox` | Caixa de entrada que originou o evento. |
| `Data` | `json.RawMessage` | Payload JSON bruto do evento (preservado mesmo para eventos futuros desconhecidos). |

**Erros para tratar:**

- `ErrInvalidSignature`: A assinatura falhou ou o timestamp saiu da janela de tolerância. Retorne HTTP 401 e não processe o evento.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
payload := []byte(`{"id":"evt_exemplo_001","type":"message.received"}`)
ev, err := orkesio.ParseWebhook(payload, r.Header, orkesio.NewSecret("whsec_ZXhlbXBsbw=="))
if err != nil {
	return err
}
fmt.Println(ev.ID, ev.Type)
```

### VerifyWebhook

Valida a autenticidade de uma entrega Standard Webhooks comparando HMAC-SHA256 em tempo constante sobre Webhook-Id, Webhook-Timestamp e payload, com chave base64 após o prefixo whsec_ e janela padrão de 5 minutos.

**Quando usar:** Use quando quiser apenas verificar a autenticidade da entrega antes de enfileirar o JSON bruto para processamento assíncrono.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes brutos do corpo HTTP recebido. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP contendo Webhook-Id, Webhook-Timestamp e Webhook-Signature. |
| `secret` | `Secret` | Sim | Segredo de assinatura do webhook encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para sobrescrever tolerância de tempo ou relógio. |

**Retorno:** `error`. Devolve nil quando a assinatura é válida ou ErrInvalidSignature quando falha.

**Erros para tratar:**

- `ErrInvalidSignature`: Cabeçalhos ausentes, timestamp expirado ou assinatura divergente. Rejeite a requisição com HTTP 401.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
payload := []byte(`{"id":"evt_exemplo_001"}`)
if err := orkesio.VerifyWebhook(payload, r.Header, orkesio.NewSecret("whsec_ZXhlbXBsbw==")); err != nil {
	return err
}
```

### WithWebhookClock

Injeta uma função de relógio usada na validação do timestamp de webhooks, útil em testes determinísticos.

**Quando usar:** Use em testes automatizados para fixar o relógio usado na validação do cabeçalho Webhook-Timestamp.

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `now` | `func() time.Time` | Sim | Função que devolve o instante atual em time.Time. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption aplicável em VerifyWebhook e ParseWebhook.

**Exemplo:**

```go
fixedNow := func() time.Time { return time.Date(2027, 2, 10, 12, 0, 0, 0, time.UTC) }
opt := orkesio.WithWebhookClock(fixedNow)
fmt.Println(opt != nil)
```

### WithWebhookTolerance

Ajusta a janela máxima de diferença de tempo aceita no cabeçalho Webhook-Timestamp (padrão de 5 minutos). Valores menores ou iguais a zero mantêm o padrão de 5 minutos para não desligar a proteção contra replay.

**Quando usar:** Use quando precisar ajustar a janela de tolerância contra replay de webhooks (padrão de 5 minutos).

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima de tolerância entre o timestamp do webhook e o relógio local. |

**Retorno:** `WebhookOption`. Devolve uma WebhookOption aplicável em VerifyWebhook e ParseWebhook.

**Exemplo:**

```go
opt := orkesio.WithWebhookTolerance(3 * time.Minute)
fmt.Println(opt != nil)
```

## Funções auxiliares

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas usada por NewClient: até 3 tentativas no total, com espera exponencial de 200ms até 5s, aplicada apenas em requisições de leitura.

**Quando usar:** Use como ponto de partida quando quiser consultar ou ajustar um único campo da política padrão de retries.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve um RetryPolicy preenchido com os valores padrão do SDK.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Quantidade total de tentativas, incluindo a primeira (1 desativa retries). |
| `MinDelay` | `time.Duration` | Intervalo inicial usado no recuo exponencial. |
| `MaxDelay` | `time.Duration` | Teto de espera entre tentativas, inclusive ao respeitar Retry-After. |

**Exemplo:**

```go
policy := orkesio.DefaultRetryPolicy()
policy.MaxAttempts = 5
fmt.Println(policy.MaxAttempts, policy.MinDelay)
```

### NewClient

Cria um novo cliente da Orkesio com as opções informadas. Exige pelo menos WithBaseURL e nunca modifica um *http.Client passado por fora.

**Quando usar:** Use ao inicializar o SDK passando URL e credenciais explicitamente no código (por exemplo, vindas de um cofre ou banco).

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista de opções de configuração (WithBaseURL, WithToken, WithInboxID, WithAdminToken, entre outras). |

**Retorno:** `(*Client, error)`. Devolve o *Client pronto para uso ou erro de configuração.

**Erros para tratar:**

- `ErrMissingBaseURL`: WithBaseURL não foi informado ou a URL não usa HTTPS (fora de localhost). Informe o endereço da sua conta Orkesio.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret("tok_exemplo_001")),
	orkesio.WithInboxID("inb_exemplo_001"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente lendo ORKESIO_BASE_URL, ORKESIO_TOKEN, ORKESIO_INBOX_ID, ORKESIO_ADMIN_TOKEN e ORKESIO_TIMEOUT do ambiente. Opções passadas explicitamente em opts têm prioridade sobre as variáveis.

**Quando usar:** Use em serviços e contêineres configurados por variáveis de ambiente ORKESIO_* sem repetir código de leitura.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções adicionais que sobrescrevem ou complementam os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. Devolve o *Client configurado ou erro se faltar ORKESIO_BASE_URL ou houver valor inválido.

**Erros para tratar:**

- `ErrMissingBaseURL`: A variável ORKESIO_BASE_URL não está definida e WithBaseURL não foi passado. Defina a URL da sua conta.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
c, err := orkesio.NewClientFromEnv(orkesio.WithTimeout(20 * time.Second))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewMillies

Cria um valor monetário Millies (milésimos da unidade da moeda, sem ponto flutuante) a partir de um inteiro não negativo, usado em preços do catálogo WhatsApp.

**Quando usar:** Use ao montar preços de produtos do catálogo a partir de um inteiro em milésimos sem usar float64.

```go
func NewMillies(thousandths int64) (Millies, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `thousandths` | `int64` | Sim | Valor em milésimos da moeda (por exemplo, 19990 representa 19,99). Valores negativos são recusados. |

**Retorno:** `(Millies, error)`. Devolve o valor Millies validado ou erro se for negativo.

**Erros para tratar:**

- `error`: O valor informado é negativo. Passe um inteiro maior ou igual a zero.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
preco, err := orkesio.NewMillies(19990)
if err != nil {
	return err
}
fmt.Println(preco.String())
```

### NewPollChoice

Monta uma opção de enquete (MessageChoice) marcada para serializar como string simples em JSON, no formato exigido pelas mensagens poll e poll_vote da Orkesio.

**Quando usar:** Use ao montar as alternativas de uma mensagem de enquete (poll) ou voto (poll_vote).

```go
func NewPollChoice(title string) MessageChoice
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `title` | `string` | Sim | Texto da alternativa exibida na enquete. |

**Retorno:** `MessageChoice`. Devolve um MessageChoice pronto para usar em SendMessageParams.Choices.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador interno da opção. |
| `Title` | `string` | Texto visível da opção ou alternativa de enquete. |
| `Description` | `string` | Linha secundária opcional em itens de lista. |
| `Action` | `string` | Comportamento do botão ("reply", "url", "call" ou "copy"). |
| `Value` | `string` | URL, número de telefone ou texto copiável acionado pelo botão. |
| `Section` | `string` | Título da seção usado para agrupar opções em listas. |

**Exemplo:**

```go
op1 := orkesio.NewPollChoice("Manhã")
op2 := orkesio.NewPollChoice("Tarde")
fmt.Println(op1.Title, op2.Title)
```

### NewSecret

Encapsula uma credencial sensível em Secret para impedir que ela vaze em logs, fmt.Printf ou serialização JSON.

**Quando usar:** Use sempre que passar um token, admintoken ou segredo de webhook ao SDK para evitar vazamento em logs.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto da credencial sensível (token, admintoken ou segredo de webhook). |

**Retorno:** `Secret`. Devolve o valor protegido em Secret.

**Exemplo:**

```go
tok := orkesio.NewSecret("tok_exemplo_001")
fmt.Println(tok.String())
```

### NoRetry

Devolve uma política de retry com apenas 1 tentativa, desativando completamente novas tentativas automáticas.

**Quando usar:** Use em testes ou fluxos com prazo muito curto onde você prefere falhar na primeira tentativa sem aguardar recuo.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve um RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Quantidade total de tentativas, incluindo a primeira (1 desativa retries). |
| `MinDelay` | `time.Duration` | Intervalo inicial usado no recuo exponencial. |
| `MaxDelay` | `time.Duration` | Teto de espera entre tentativas, inclusive ao respeitar Retry-After. |

**Exemplo:**

```go
c, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithRetry(orkesio.NoRetry()),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### ParseDecimalAmount

Valida uma string numérica não negativa (como "0", "0.50" ou "49.90", recusando zeros à esquerda como "007.5") e cria um DecimalAmount para valores de cobrança sem float64.

**Quando usar:** Use ao validar um valor monetário em texto (como "49.90") para mensagens de cobrança sem risco de arredondamento de float64.

```go
func ParseDecimalAmount(s string) (DecimalAmount, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `s` | `string` | Sim | Texto numérico decimal não negativo usando ponto como separador decimal. |

**Retorno:** `(DecimalAmount, error)`. Devolve o DecimalAmount validado ou erro de formato.

**Erros para tratar:**

- `error`: O texto não é um número decimal válido ou é negativo. Use ponto decimal e sem zeros à esquerda.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
valor, err := orkesio.ParseDecimalAmount("49.90")
if err != nil {
	return err
}
fmt.Println(valor.String())
```

### ParseMillies

Converte uma string de 1 a 18 dígitos ASCII representando milésimos da moeda (por exemplo, "19990" para 19,99) em um valor Millies.

**Quando usar:** Use ao converter um preço recebido em string de dígitos (como "19990") para o tipo Millies do catálogo.

```go
func ParseMillies(s string) (Millies, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `s` | `string` | Sim | String composta apenas por dígitos ASCII representando o preço em milésimos. |

**Retorno:** `(Millies, error)`. Devolve o valor Millies validado ou erro se a string tiver caracteres inválidos ou ultrapassar 18 dígitos.

**Erros para tratar:**

- `error`: A string contém caracteres não numéricos, está vazia ou tem mais de 18 dígitos. Informe apenas dígitos.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
preco, err := orkesio.ParseMillies("19990")
if err != nil {
	return err
}
fmt.Println(preco.String())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultSSEIdleTimeout` | `-` | Tempo máximo padrão (90 segundos) sem receber nenhum byte no stream SSE antes de considerar a conexão inativa. |
| `DefaultWebhookTolerance` | `-` | Janela padrão de 5 minutos usada na validação de Webhook-Timestamp contra ataques de replay. |
| `WebhookIDHeader` | `"Webhook-Id"` | Nome do cabeçalho HTTP (Webhook-Id) que identifica cada entrega Standard Webhooks. |
| `WebhookSignatureHeader` | `"Webhook-Signature"` | Nome do cabeçalho HTTP (Webhook-Signature) contendo as assinaturas HMAC-SHA256 da entrega. |
| `WebhookTimestampHeader` | `"Webhook-Timestamp"` | Nome do cabeçalho HTTP (Webhook-Timestamp) com o instante Unix usado na verificação contra replay. |

### AccessLevel

Nível hierárquico de permissão atribuído a um token de acesso da caixa de entrada.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `AccessLevelAdmin` | `admin` | Inclui todas as permissões de manage mais configuração da caixa de entrada e gestão de acessos. |
| `AccessLevelManage` | `manage` | Inclui todas as permissões de send mais gestão de campanhas, fila de envio e automações. |
| `AccessLevelOwner` | `owner` | Representa o token principal da caixa de entrada com controle total. |
| `AccessLevelRead` | `read` | Permite apenas consultas de leitura e assinatura de eventos SSE em GET /events. |
| `AccessLevelSend` | `send` | Inclui todas as permissões de read mais envio de mensagens e edição de conversas e CRM. |

### EventType

Tipos de evento suportados pela Orkesio em webhooks e no stream SSE.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `EventCallLog` | `call.log` | Disparado quando um registro de chamada é gravado. |
| `EventCallUpdated` | `call.updated` | Disparado quando uma chamada de voz ou vídeo muda de estado. |
| `EventCampaignUpdated` | `campaign.updated` | Disparado quando muda o estado de uma campanha. |
| `EventChatDeleted` | `chat.deleted` | Disparado quando uma conversa é apagada no aparelho. |
| `EventChatPresence` | `chat.presence` | Disparado quando muda o estado de online, digitando ou gravando de um contato. |
| `EventChatUpdated` | `chat.updated` | Disparado quando metadados de uma conversa são alterados. |
| `EventContactUpdated` | `contact.updated` | Disparado quando um contato da agenda é alterado. |
| `EventGroupJoined` | `group.joined` | Disparado quando a caixa de entrada entra em um grupo. |
| `EventGroupParticipants` | `group.participants` | Disparado quando participantes entram, saem ou mudam de papel em um grupo. |
| `EventGroupReceipts` | `group.receipts` | Disparado em lotes a cada 60 segundos com recibos de entrega e leitura em grupos. |
| `EventGroupUpdated` | `group.updated` | Disparado quando metadados de um grupo mudam. |
| `EventHistoryBatch` | `history.batch` | Disparado com um lote de mensagens históricas durante a sincronização inicial. |
| `EventHistoryCompleted` | `history.completed` | Disparado quando a sincronização inicial de histórico termina. |
| `EventInboxGroup` | `inbox.group` | Disparado quando muda a composição de um grupo compartilhado de caixas de entrada. |
| `EventInboxStatus` | `inbox.status` | Disparado quando muda o estado de conexão WhatsApp da caixa de entrada. |
| `EventLabelUpdated` | `label.updated` | Disparado quando uma etiqueta do WhatsApp Business é criada, alterada ou excluída. |
| `EventLeadUpdated` | `lead.updated` | Disparado quando um lead do CRM é alterado fora de um evento de mensagem. |
| `EventMessageFailed` | `message.failed` | Disparado quando uma mensagem enviada falha no envio. |
| `EventMessageReaction` | `message.reaction` | Disparado quando alguém reage ou remove uma reação em uma mensagem. |
| `EventMessageReceived` | `message.received` | Disparado quando um contato envia uma mensagem para a caixa de entrada. |
| `EventMessageSent` | `message.sent` | Disparado quando uma mensagem é enviada pela caixa (API, celular, web ou campanha). |
| `EventMessageStatus` | `message.status` | Disparado quando uma mensagem enviada muda para entregue, lida, reproduzida ou falha. |
| `EventMessageUpdated` | `message.updated` | Disparado quando uma mensagem é editada, apagada, fixada, transcrita ou tem mídia pronta. |
| `EventNewsletterMessage` | `newsletter.message` | Disparado quando chega uma publicação em um Canal do WhatsApp (assinatura opcional). |
| `EventNewsletterUpdated` | `newsletter.updated` | Disparado quando mudam visualizações ou reações ao vivo de um Canal (assinatura opcional). |
| `EventStatusPostReceived` | `status_post.received` | Disparado quando um contato publica um Status no WhatsApp (assinatura opcional). |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente. |
| `ErrConflict` | A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente. |
| `ErrDisconnected` | A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar. |
| `ErrEventTooLarge` | Um evento SSE ultrapassou MaxEventBytes. Aumente StreamOptions.MaxEventBytes se payloads maiores forem esperados. |
| `ErrForbidden` | O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado. |
| `ErrInvalidEvent` | O evento recebido no stream SSE não pôde ser decodificado como JSON válido. Registre o erro e confira a versão do servidor. |
| `ErrInvalidSignature` | A assinatura Standard Webhooks falhou ou o timestamp saiu da janela de tolerância. Retorne HTTP 401 e ignore o payload. |
| `ErrMissingAdminToken` | A rota administrativa exige admintoken e nenhum foi configurado. Passe WithAdminToken ou defina ORKESIO_ADMIN_TOKEN. |
| `ErrMissingBaseURL` | Nenhum endereço base foi informado ao criar o cliente. Passe WithBaseURL ou defina ORKESIO_BASE_URL. |
| `ErrMissingCredentials` | Nenhuma credencial (token ou admintoken) foi encontrada ao criar o cliente pelo ambiente. Defina ORKESIO_TOKEN ou ORKESIO_ADMIN_TOKEN. |
| `ErrMissingInboxID` | A rota exige o cabeçalho inboxid e nenhum foi configurado. Passe WithInboxID, defina ORKESIO_INBOX_ID ou use Client.ForInbox. |
| `ErrMissingToken` | A rota exige o cabeçalho token e nenhum foi configurado. Passe WithToken ou defina ORKESIO_TOKEN. |
| `ErrNotFound` | O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada. |
| `ErrNotImplemented` | O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal. |
| `ErrOneChangePerRequest` | Zero ou mais de um campo alterável foi enviado numa rota que aceita apenas uma alteração por chamada. Envie exatamente um campo por vez. |
| `ErrRateLimited` | O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições. |
| `ErrResponseTooLarge` | O corpo da resposta excedeu o limite configurado em WithMaxResponseBytes ou maxBytes. Aumente o limite se o tamanho for esperado. |
| `ErrServer` | O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo. |
| `ErrStreamClosed` | O servidor encerrou o stream SSE com Reconnect desligado. Reabra a conexão ou ligue StreamOptions.Reconnect. |
| `ErrStreamIdleTimeout` | Nenhum dado chegou no stream SSE dentro de IdleTimeout com Reconnect desligado. Verifique a rede ou ligue StreamOptions.Reconnect. |
| `ErrUnauthorized` | O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota. |
| `ErrUnexpectedContentType` | O servidor não respondeu com text/event-stream ao abrir o SSE. Confira a URL base e possíveis proxies intermediários. |
| `ErrWriteResponseUnreadable` | O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade. |

