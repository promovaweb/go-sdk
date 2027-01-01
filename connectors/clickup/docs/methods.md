# Referência de métodos do ClickUp SDK para Go

SDK da Promovaweb para você integrar o ClickUp no seu sistema desenvolvido em Go.

## Sumário

- [ACLs](methods/acls.md)
  - [`ACLs.Get`](methods/acls.md#aclsget): Consulta as configurações de privacidade e as regras diretas de acesso de um objeto ou local do espaço de trabalho no ClickUp.
  - [`ACLs.GetEffective`](methods/acls.md#aclsgeteffective): Consulta o acesso efetivo de um objeto ou local, considerando tanto as configurações próprias quanto as regras herdadas de níveis superiores.
  - [`ACLs.ListEffectiveEntries`](methods/acls.md#aclslisteffectiveentries): Lista, de forma paginada, cada pessoa com acesso efetivo a um objeto ou local e indica de onde veio a permissão.
  - [`ACLs.ListEntries`](methods/acls.md#aclslistentries): Lista, de forma paginada, os usuários e grupos com permissão atribuída diretamente a um objeto ou local.
  - [`ACLs.Update`](methods/acls.md#aclsupdate): Altera a privacidade e as permissões diretas de usuários ou grupos em um objeto ou local do ClickUp. Como modifica regras de segurança, nunca é repetida automaticamente em caso de falha.
- [AI](methods/ai.md)
  - [`AI.CreateSkill`](methods/ai.md#aicreateskill): Cria uma nova habilidade de inteligência artificial no espaço de trabalho com nome, instruções em Markdown e opções de categoria ou hierarquia.
  - [`AI.DeleteSkill`](methods/ai.md#aideleteskill): Exclui permanentemente uma habilidade de inteligência artificial do espaço de trabalho. Essa remoção não pode ser desfeita e nunca é repetida automaticamente.
  - [`AI.GetCreditUsage`](methods/ai.md#aigetcreditusage): Obtém o resumo mensal de consumo de créditos de inteligência artificial do espaço de trabalho, com totais em créditos e em dólares.
  - [`AI.GetSkill`](methods/ai.md#aigetskill): Busca os detalhes completos de uma habilidade de inteligência artificial, incluindo suas instruções em Markdown, sub-habilidades e arquivos anexados.
  - [`AI.ListCreditUsageRows`](methods/ai.md#ailistcreditusagerows): Lista, de forma paginada, o detalhamento de consumo de créditos de IA quebrado por recurso, usuário e agente.
  - [`AI.ListSkills`](methods/ai.md#ailistskills): Lista, de forma paginada, as habilidades de inteligência artificial do espaço de trabalho, com filtros opcionais por status, categoria, criador ou texto.
  - [`AI.UpdateSkill`](methods/ai.md#aiupdateskill): Atualiza campos de uma habilidade de inteligência artificial existente, como nome, instruções em Markdown, resumo, categoria ou status.
- [Attachments](methods/attachments.md)
  - [`Attachments.All`](methods/attachments.md#attachmentsall): Percorre automaticamente todos os anexos de um recurso na API v3, avançando página por página pelos cursores até o final.
  - [`Attachments.Create`](methods/attachments.md#attachmentscreate): Envia um arquivo por fluxo contínuo para anexá-lo a um recurso na API v3, com suporte a miniatura opcional e limite de até 1 GiB.
  - [`Attachments.CreateTaskAttachment`](methods/attachments.md#attachmentscreatetaskattachment): Envia um arquivo por fluxo contínuo para anexá-lo diretamente a uma tarefa usando a rota v2 do ClickUp, com suporte opcional a identificadores personalizados.
  - [`Attachments.Delete`](methods/attachments.md#attachmentsdelete): Remove permanentemente um anexo do espaço de trabalho na API v3. A exclusão não pode ser desfeita e nunca é repetida automaticamente.
  - [`Attachments.List`](methods/attachments.md#attachmentslist): Lista uma página de anexos vinculados a um recurso na API v3, com controle opcional de tamanho de página e cursor.
- [AuditLogs](methods/auditlogs.md)
  - [`AuditLogs.Query`](methods/auditlogs.md#auditlogsquery): Consulta eventos de auditoria do espaço de trabalho no ClickUp filtrando por usuário, tipo de evento, status e janela de tempo. Requer o plano Enterprise do ClickUp.
- [Auth](methods/auth.md)
  - [`Auth.ExchangeOAuthCode`](methods/auth.md#authexchangeoauthcode): Troca o código temporário recebido no retorno do fluxo OAuth 2.0 por um token de acesso do ClickUp.
  - [`Auth.GetAuthorizedUser`](methods/auth.md#authgetauthorizeduser): Consulta o perfil da conta dona do token atualmente configurado no cliente.
  - [`Auth.GetOIDCJWKS`](methods/auth.md#authgetoidcjwks): Obtém o conjunto público de chaves criptográficas do ClickUp usadas para verificar assinaturas de tokens OpenID Connect.
  - [`Auth.GetOIDCUserInfo`](methods/auth.md#authgetoidcuserinfo): Consulta via GET os dados de identidade OpenID Connect do usuário autenticado, conforme os escopos autorizados.
  - [`Auth.PostOIDCUserInfo`](methods/auth.md#authpostoidcuserinfo): Consulta via POST os dados de identidade OpenID Connect do usuário autenticado, seguindo a alternativa prevista pelo padrão OIDC.
- [Chat](methods/chat.md)
  - [`Chat.AllChannels`](methods/chat.md#chatallchannels): Percorre automaticamente todos os canais de chat de um espaço de trabalho, seguindo cada cursor de paginação da API v3 até o fim.
  - [`Chat.AllMessages`](methods/chat.md#chatallmessages): Percorre automaticamente todas as mensagens de um canal de chat, avançando pelos cursores da API v3 até o final do histórico.
  - [`Chat.CreateChannel`](methods/chat.md#chatcreatechannel): Cria um novo canal de chat no espaço de trabalho com nome, descrição, tópico, visibilidade e participantes iniciais.
  - [`Chat.CreateDirectMessageChannel`](methods/chat.md#chatcreatedirectmessagechannel): Abre um canal de mensagem direta entre os usuários informados, ou um espaço pessoal de anotações quando nenhum participante é enviado.
  - [`Chat.CreateLocationChannel`](methods/chat.md#chatcreatelocationchannel): Cria um canal de chat vinculado a um espaço, pasta ou lista específica do espaço de trabalho.
  - [`Chat.CreateMessage`](methods/chat.md#chatcreatemessage): Envia imediatamente uma mensagem ou publicação em um canal de chat, notificando as pessoas que acompanham o canal. Nunca é repetida automaticamente para evitar envios duplicados.
  - [`Chat.CreateReaction`](methods/chat.md#chatcreatereaction): Adiciona uma reação de emoji a uma mensagem existente no ClickUp Chat.
  - [`Chat.CreateReplyMessage`](methods/chat.md#chatcreatereplymessage): Envia uma resposta no tópico de uma mensagem existente no ClickUp Chat, notificando os participantes da conversa e, opcionalmente, o canal inteiro. Nunca é repetida automaticamente.
  - [`Chat.CreateScheduledMessage`](methods/chat.md#chatcreatescheduledmessage): Agenda uma mensagem para envio futuro em um canal de chat, que será entregue e notificará os participantes no horário marcado. Nunca é repetida automaticamente.
  - [`Chat.DeleteChannel`](methods/chat.md#chatdeletechannel): Exclui permanentemente um canal de chat do espaço de trabalho. A operação não pode ser desfeita e nunca é repetida automaticamente.
  - [`Chat.DeleteMessage`](methods/chat.md#chatdeletemessage): Exclui permanentemente uma mensagem do ClickUp Chat. A remoção não pode ser desfeita e nunca é repetida automaticamente.
  - [`Chat.DeleteReaction`](methods/chat.md#chatdeletereaction): Remove permanentemente uma reação de emoji aplicada a uma mensagem do ClickUp Chat. Nunca é repetida automaticamente.
  - [`Chat.DeleteScheduledMessage`](methods/chat.md#chatdeletescheduledmessage): Cancela e exclui permanentemente uma mensagem agendada antes do envio. A exclusão não pode ser desfeita e nunca é repetida automaticamente.
  - [`Chat.FollowChannel`](methods/chat.md#chatfollowchannel): Inscreve um usuário como seguidor de um canal de chat para que passe a acompanhar suas atualizações.
  - [`Chat.GetChannel`](methods/chat.md#chatgetchannel): Consulta os detalhes de um canal de chat específico, como nome, descrição, tópico, visibilidade e contadores de leitura.
  - [`Chat.GetMessage`](methods/chat.md#chatgetmessage): Busca uma mensagem específica do ClickUp Chat pelo identificador, no formato de conteúdo desejado.
  - [`Chat.GetScheduledMessage`](methods/chat.md#chatgetscheduledmessage): Consulta os detalhes de uma mensagem agendada específica, incluindo o conteúdo, o horário programado e o status de entrega.
  - [`Chat.ListChannelFollowers`](methods/chat.md#chatlistchannelfollowers): Lista, de forma paginada, os usuários que seguem um canal de chat.
  - [`Chat.ListChannelMembers`](methods/chat.md#chatlistchannelmembers): Lista, de forma paginada, os membros que têm acesso a um canal de chat.
  - [`Chat.ListChannelScheduledMessages`](methods/chat.md#chatlistchannelscheduledmessages): Lista, de forma paginada, as mensagens agendadas para envio futuro em um canal de chat específico.
  - [`Chat.ListChannels`](methods/chat.md#chatlistchannels): Lista uma página de canais de chat do espaço de trabalho, com filtros por tipo, participação, canais fechados e atividade recente.
  - [`Chat.ListCommentSubtypes`](methods/chat.md#chatlistcommentsubtypes): Lista, de forma paginada, os subtipos disponíveis para um tipo de publicação ou comentário no espaço de trabalho.
  - [`Chat.ListMessageReactions`](methods/chat.md#chatlistmessagereactions): Lista, de forma paginada, as reações de emoji registradas em uma mensagem do ClickUp Chat.
  - [`Chat.ListMessageReplies`](methods/chat.md#chatlistmessagereplies): Lista, de forma paginada, as respostas publicadas no tópico de uma mensagem do ClickUp Chat.
  - [`Chat.ListMessageTaggedUsers`](methods/chat.md#chatlistmessagetaggedusers): Lista, de forma paginada, os usuários mencionados em uma mensagem do ClickUp Chat.
  - [`Chat.ListMessages`](methods/chat.md#chatlistmessages): Lista uma página de mensagens de um canal de chat, permitindo escolher o formato do texto e o limite de itens.
  - [`Chat.ListScheduledMessages`](methods/chat.md#chatlistscheduledmessages): Lista, de forma paginada, todas as mensagens agendadas no espaço de trabalho visíveis para a conta autenticada.
  - [`Chat.UnfollowChannel`](methods/chat.md#chatunfollowchannel): Remove um usuário da lista de seguidores de um canal de chat. A operação não é repetida automaticamente em caso de falha.
  - [`Chat.UpdateChannel`](methods/chat.md#chatupdatechannel): Atualiza metadados de um canal de chat existente, como nome, descrição, tópico, visibilidade ou local associado.
  - [`Chat.UpdateMessage`](methods/chat.md#chatupdatemessage): Edita o conteúdo, o responsável ou o status de resolução de uma mensagem já publicada no ClickUp Chat.
  - [`Chat.UpdateScheduledMessage`](methods/chat.md#chatupdatescheduledmessage): Altera o texto, o formato ou a data e hora de envio de uma mensagem agendada antes que ela seja disparada.
- [Checklists](methods/checklists.md)
  - [`Checklists.Create`](methods/checklists.md#checklistscreate): Cria uma nova lista de verificação dentro de uma tarefa existente.
  - [`Checklists.CreateItem`](methods/checklists.md#checklistscreateitem): Adiciona um novo item a uma lista de verificação já existente em uma tarefa.
  - [`Checklists.Delete`](methods/checklists.md#checklistsdelete): Exclui permanentemente uma lista de verificação e todos os seus itens. A ação não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`Checklists.DeleteItem`](methods/checklists.md#checklistsdeleteitem): Remove permanentemente um item específico de uma lista de verificação. A exclusão não pode ser desfeita e não é repetida automaticamente em falhas de rede.
  - [`Checklists.Update`](methods/checklists.md#checklistsupdate): Renomeia uma lista de verificação ou altera a posição em que ela aparece dentro da tarefa.
  - [`Checklists.UpdateItem`](methods/checklists.md#checklistsupdateitem): Atualiza o texto, o responsável, o estado de conclusão ou o aninhamento de um item de lista de verificação.
- [Comments](methods/comments.md)
  - [`Comments.AllChatViewComments`](methods/comments.md#commentsallchatviewcomments): Percorre todos os comentários de uma visualização de chat, buscando página por página automaticamente até o fim do histórico.
  - [`Comments.AllTaskComments`](methods/comments.md#commentsalltaskcomments): Percorre todos os comentários de uma tarefa, avançando automaticamente pelas páginas do histórico até concluir.
  - [`Comments.CreateChatViewComment`](methods/comments.md#commentscreatechatviewcomment): Publica um novo comentário em uma visualização de chat. A operação notifica os participantes e observadores da visualização e, quando a notificação geral está ativada, também avisa quem publicou; não é repetida automaticamente em falhas de rede.
  - [`Comments.CreateListComment`](methods/comments.md#commentscreatelistcomment): Publica um novo comentário diretamente em uma lista, podendo atribuí-lo a um responsável. A operação envia notificações aos responsáveis e observadores da lista e, com a notificação geral ativada, também avisa o autor; não é repetida automaticamente.
  - [`Comments.CreateReply`](methods/comments.md#commentscreatereply): Publica uma resposta encadeada dentro de um comentário existente, aceitando texto simples ou formatação Markdown. Envia notificações aos envolvidos na conversa e, com a notificação geral ativada, também ao autor; não é repetida automaticamente.
  - [`Comments.CreateTaskComment`](methods/comments.md#commentscreatetaskcomment): Publica um novo comentário em uma tarefa, em texto simples ou Markdown, com opção de atribuir a uma pessoa ou grupo. Envia notificações aos responsáveis e observadores da tarefa e, com a notificação geral ativada, também ao autor; não é repetida automaticamente.
  - [`Comments.Delete`](methods/comments.md#commentsdelete): Exclui permanentemente um comentário pelo seu identificador. A exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`Comments.ListChatViewComments`](methods/comments.md#commentslistchatviewcomments): Lista uma página de comentários publicados em uma visualização de chat, com suporte a filtros de paginação por data e identificador.
  - [`Comments.ListListComments`](methods/comments.md#commentslistlistcomments): Lista uma página de comentários feitos diretamente em uma lista, permitindo avançar pelo histórico com marcadores de data e identificador.
  - [`Comments.ListReplies`](methods/comments.md#commentslistreplies): Lista todas as respostas encadeadas vinculadas a um comentário específico.
  - [`Comments.ListTaskComments`](methods/comments.md#commentslisttaskcomments): Lista uma página de comentários registrados em uma tarefa, com suporte a paginação e resolução de identificadores personalizados de tarefa.
  - [`Comments.Update`](methods/comments.md#commentsupdate): Altera o texto, o responsável ou o estado de resolução de um comentário existente.
- [CustomFields](methods/customfields.md)
  - [`CustomFields.ListForFolder`](methods/customfields.md#customfieldslistforfolder): Lista os campos personalizados disponíveis nas tarefas de uma pasta específica.
  - [`CustomFields.ListForList`](methods/customfields.md#customfieldslistforlist): Lista os campos personalizados disponíveis nas tarefas de uma lista específica.
  - [`CustomFields.ListForSpace`](methods/customfields.md#customfieldslistforspace): Lista os campos personalizados definidos no nível de um espaço.
  - [`CustomFields.ListForWorkspace`](methods/customfields.md#customfieldslistforworkspace): Lista os campos personalizados configurados em todo o espaço de trabalho.
  - [`CustomFields.RemoveValue`](methods/customfields.md#customfieldsremovevalue): Apaga permanentemente o valor preenchido em um campo personalizado de uma tarefa. A remoção não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`CustomFields.SetValue`](methods/customfields.md#customfieldssetvalue): Define ou substitui o valor de um campo personalizado em uma tarefa específica.
- [Docs](methods/docs.md)
  - [`Docs.All`](methods/docs.md#docsall): Percorre todos os documentos do espaço de trabalho que atendem aos filtros informados, avançando automaticamente pelas páginas de cursor.
  - [`Docs.Create`](methods/docs.md#docscreate): Cria um novo documento no espaço de trabalho, podendo vinculá-lo a um item pai, definir visibilidade e já incluir uma primeira página em branco.
  - [`Docs.CreatePage`](methods/docs.md#docscreatepage): Cria uma nova página dentro de um documento existente, na raiz ou aninhada sob outra página, com conteúdo em Markdown ou texto simples.
  - [`Docs.DeletePage`](methods/docs.md#docsdeletepage): Exclui permanentemente uma página de um documento. A exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`Docs.Get`](methods/docs.md#docsget): Consulta os metadados de um documento específico do espaço de trabalho.
  - [`Docs.GetPage`](methods/docs.md#docsgetpage): Obtém os detalhes e o conteúdo completo de uma página específica de um documento.
  - [`Docs.ListPages`](methods/docs.md#docslistpages): Lista as páginas de um documento incluindo o conteúdo de cada uma, com controle opcional de profundidade e formato do texto.
  - [`Docs.PageListing`](methods/docs.md#docspagelisting): Lista apenas a árvore resumida de páginas de um documento, sem trazer o corpo de texto completo de cada página.
  - [`Docs.Search`](methods/docs.md#docssearch): Busca uma página de documentos no espaço de trabalho aplicando filtros opcionais por criador, pai, datas ou estado de arquivamento.
  - [`Docs.UpdatePage`](methods/docs.md#docsupdatepage): Edita título, subtítulo, conteúdo, posição, arquivamento ou página pai de uma página existente, permitindo substituir ou acrescentar texto.
- [Folders](methods/folders.md)
  - [`Folders.Create`](methods/folders.md#folderscreate): Cria uma nova pasta dentro de um espaço, podendo também criá-la como subpasta de outra pasta existente no mesmo espaço.
  - [`Folders.CreateFromTemplate`](methods/folders.md#folderscreatefromtemplate): Cria uma nova pasta dentro de um espaço copiando a estrutura de um modelo de pasta já salvo.
  - [`Folders.Delete`](methods/folders.md#foldersdelete): Exclui permanentemente uma pasta e todo o conteúdo que ela contém. A ação não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`Folders.Get`](methods/folders.md#foldersget): Busca os detalhes completos de uma pasta específica, incluindo suas listas e, opcionalmente, suas subpastas.
  - [`Folders.List`](methods/folders.md#folderslist): Lista todas as pastas pertencentes a um espaço, com opção de consultar apenas as arquivadas.
  - [`Folders.Move`](methods/folders.md#foldersmove): Move uma pasta para outro espaço, aninha a pasta dentro de outra pasta ou altera sua posição entre as irmãs.
  - [`Folders.Update`](methods/folders.md#foldersupdate): Altera o nome de uma pasta existente.
- [Goals](methods/goals.md)
  - [`Goals.Create`](methods/goals.md#goalscreate): Cria uma nova meta no espaço de trabalho, com nome, prazo, descrição, cor e responsáveis.
  - [`Goals.CreateKeyResult`](methods/goals.md#goalscreatekeyresult): Cria um resultado-chave vinculado a uma meta, definindo o tipo de medição, faixa numérica, unidade e tarefas ou listas ligadas.
  - [`Goals.Delete`](methods/goals.md#goalsdelete): Exclui permanentemente uma meta e os vínculos de acompanhamento dela. A ação não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`Goals.DeleteKeyResult`](methods/goals.md#goalsdeletekeyresult): Exclui permanentemente um resultado-chave de uma meta. A exclusão não pode ser desfeita e não é repetida automaticamente em falhas de rede.
  - [`Goals.Get`](methods/goals.md#goalsget): Consulta os detalhes de uma meta específica, incluindo descrição, prazo, responsáveis e progresso.
  - [`Goals.List`](methods/goals.md#goalslist): Lista todas as metas e pastas de metas do espaço de trabalho, com opção de incluir metas já concluídas.
  - [`Goals.Update`](methods/goals.md#goalsupdate): Atualiza nome, prazo, descrição, cor ou lista de responsáveis de uma meta existente.
  - [`Goals.UpdateKeyResult`](methods/goals.md#goalsupdatekeyresult): Atualiza o valor atual de progresso e registra uma nota explicativa em um resultado-chave.
- [Groups](methods/groups.md)
  - [`Groups.Create`](methods/groups.md#groupscreate): Cria um novo grupo de usuários no espaço de trabalho com nome, apelido opcional e lista inicial de integrantes.
  - [`Groups.Delete`](methods/groups.md#groupsdelete): Exclui permanentemente um grupo de usuários do espaço de trabalho. A exclusão não pode ser desfeita e não é repetida automaticamente em falhas de rede.
  - [`Groups.List`](methods/groups.md#groupslist): Lista os grupos de usuários disponíveis, podendo filtrar por espaço de trabalho ou por identificadores específicos de grupos.
  - [`Groups.Update`](methods/groups.md#groupsupdate): Altera o nome, o apelido ou os integrantes de um grupo de usuários, permitindo adicionar e remover pessoas na mesma chamada.
- [Guests](methods/guests.md)
  - [`Guests.AddToFolder`](methods/guests.md#guestsaddtofolder): Concede acesso a uma pasta para um convidado existente, definindo o nível de permissão entre leitura, comentário, edição ou criação. Altera permissões de acesso e não é repetida automaticamente.
  - [`Guests.AddToList`](methods/guests.md#guestsaddtolist): Concede acesso a uma lista específica para um convidado existente com o nível de permissão escolhido. Altera permissões de acesso e não é repetida automaticamente.
  - [`Guests.AddToTask`](methods/guests.md#guestsaddtotask): Concede acesso a uma tarefa específica para um convidado existente no nível de permissão informado. Altera permissões de acesso e não é repetida automaticamente.
  - [`Guests.Get`](methods/guests.md#guestsget): Consulta o cadastro, as permissões e os itens compartilhados de um convidado do espaço de trabalho. Exige o plano Enterprise do ClickUp.
  - [`Guests.Invite`](methods/guests.md#guestsinvite): Envia um convite por e-mail para adicionar um convidado externo ao espaço de trabalho, já configurando permissões como edição de tags e visualização de tempo. Exige o plano Enterprise do ClickUp e não é repetida automaticamente.
  - [`Guests.Remove`](methods/guests.md#guestsremove): Remove permanentemente um convidado de todo o espaço de trabalho, revogando todos os seus acessos. A ação não pode ser desfeita, exige o plano Enterprise do ClickUp e não é repetida automaticamente.
  - [`Guests.RemoveFromFolder`](methods/guests.md#guestsremovefromfolder): Revoga imediatamente o acesso de um convidado a uma pasta específica. A remoção de permissão não pode ser desfeita sem novo compartilhamento e não é repetida automaticamente.
  - [`Guests.RemoveFromList`](methods/guests.md#guestsremovefromlist): Revoga imediatamente o acesso de um convidado a uma lista específica. A remoção de permissão não pode ser desfeita sem novo compartilhamento e não é repetida automaticamente.
  - [`Guests.RemoveFromTask`](methods/guests.md#guestsremovefromtask): Revoga imediatamente o acesso de um convidado a uma tarefa específica. A remoção de permissão não pode ser desfeita sem novo compartilhamento e não é repetida automaticamente.
  - [`Guests.Update`](methods/guests.md#guestsupdate): Altera as permissões gerais de um convidado no espaço de trabalho, como ver tempo gasto, editar tags, criar visualizações ou usar um papel personalizado. Exige o plano Enterprise do ClickUp e não é repetida automaticamente.
- [Lists](methods/lists.md)
  - [`Lists.AddTask`](methods/lists.md#listsaddtask): Vincula uma tarefa existente a uma lista adicional sem removê-la da lista principal.
  - [`Lists.Create`](methods/lists.md#listscreate): Cria uma nova lista de tarefas dentro de uma pasta existente, com nome, descrição, prazo, prioridade, responsável e cor opcionais.
  - [`Lists.CreateFolderless`](methods/lists.md#listscreatefolderless): Cria uma nova lista diretamente dentro de um espaço, sem agrupá-la em nenhuma pasta.
  - [`Lists.CreateFromFolderTemplate`](methods/lists.md#listscreatefromfoldertemplate): Cria uma nova lista dentro de uma pasta a partir de um modelo de lista salvo, podendo escolher quais campos, tarefas e datas serão copiados.
  - [`Lists.CreateFromSpaceTemplate`](methods/lists.md#listscreatefromspacetemplate): Cria uma nova lista sem pasta diretamente em um espaço copiando a estrutura de um modelo de lista salvo.
  - [`Lists.Delete`](methods/lists.md#listsdelete): Exclui permanentemente uma lista e as tarefas vinculadas exclusivamente a ela. A exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.
  - [`Lists.Get`](methods/lists.md#listsget): Consulta os detalhes completos de uma lista específica, incluindo nome, descrição, prazo, responsável e contagem de tarefas.
  - [`Lists.List`](methods/lists.md#listslist): Lista todas as listas contidas em uma pasta específica, com opção de consultar apenas listas arquivadas.
  - [`Lists.ListFolderless`](methods/lists.md#listslistfolderless): Lista todas as listas criadas diretamente na raiz de um espaço, fora de qualquer pasta, com opção de filtrar por arquivadas.
  - [`Lists.Members`](methods/lists.md#listsmembers): Lista todas as pessoas que têm permissão de acesso a uma lista específica.
  - [`Lists.RemoveTask`](methods/lists.md#listsremovetask): Remove o vínculo de uma tarefa com uma lista adicional, mantendo a tarefa na lista principal. A remoção do vínculo não é repetida automaticamente em falhas de rede.
  - [`Lists.Update`](methods/lists.md#listsupdate): Atualiza nome, descrição, prazo, prioridade, responsável ou cor de uma lista existente.
- [PeopleFields](methods/peoplefields.md)
  - [`PeopleFields.List`](methods/peoplefields.md#peoplefieldslist): Lista as definições de campos de perfil de pessoas disponíveis no espaço de trabalho, incluindo campos nativos e personalizados.
  - [`PeopleFields.ListUserValues`](methods/peoplefields.md#peoplefieldslistuservalues): Lista os valores preenchidos nos campos de perfil de uma pessoa específica no espaço de trabalho, com opção de incluir campos vazios.
  - [`PeopleFields.SearchUserValues`](methods/peoplefields.md#peoplefieldssearchuservalues): Busca em lote os valores de campos de perfil para até 50 usuários e até 100 chaves de campo de uma só vez.
  - [`PeopleFields.SetUserValues`](methods/peoplefields.md#peoplefieldssetuservalues): Grava ou limpa até 50 valores de campos de perfil de um usuário em uma única operação, informando quais campos foram gravados e quais falharam.
- [PersonalPriorities](methods/personalpriorities.md)
  - [`PersonalPriorities.List`](methods/personalpriorities.md#personalprioritieslist): Lista as tarefas ordenadas na fila de prioridades pessoais de um usuário no espaço de trabalho.
  - [`PersonalPriorities.Move`](methods/personalpriorities.md#personalprioritiesmove): Altera a posição de uma tarefa dentro da fila de prioridades pessoais de um usuário, começando em zero para o topo.
  - [`PersonalPriorities.Put`](methods/personalpriorities.md#personalprioritiesput): Inclui uma tarefa na fila de prioridades pessoais de um usuário em uma posição opcional, começando em zero para o topo.
  - [`PersonalPriorities.Remove`](methods/personalpriorities.md#personalprioritiesremove): Remove permanentemente uma tarefa da fila de prioridades pessoais de um usuário, sem excluir a tarefa do projeto. A ação não é repetida automaticamente em caso de falha de rede.
- [Spaces](methods/spaces.md)
  - [`Spaces.Create`](methods/spaces.md#spacescreate): Cria um novo espaço dentro de um workspace no ClickUp, definindo nome, múltiplos responsáveis e recursos habilitados.
  - [`Spaces.Delete`](methods/spaces.md#spacesdelete): Exclui permanentemente um espaço e todo o conteúdo contido nele. Essa operação não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Spaces.Get`](methods/spaces.md#spacesget): Busca os detalhes completos de um espaço específico, incluindo status configurados, recursos ativos e visibilidade.
  - [`Spaces.List`](methods/spaces.md#spaceslist): Lista todos os espaços existentes em um workspace, com opção de incluir ou ocultar espaços arquivados.
  - [`Spaces.Update`](methods/spaces.md#spacesupdate): Atualiza as propriedades de um espaço existente, como nome, cor, privacidade e permissão de gerenciamento por administradores.
- [Tags](methods/tags.md)
  - [`Tags.AddToTask`](methods/tags.md#tagsaddtotask): Associa uma etiqueta existente a uma tarefa específica.
  - [`Tags.CreateSpaceTag`](methods/tags.md#tagscreatespacetag): Cria uma nova etiqueta disponível para uso em todas as tarefas de um espaço, definindo nome e cores de texto e fundo.
  - [`Tags.DeleteSpaceTag`](methods/tags.md#tagsdeletespacetag): Apaga permanentemente uma etiqueta de um espaço, removendo o rótulo das tarefas associadas. A exclusão não pode ser desfeita e não é repetida automaticamente.
  - [`Tags.ListSpaceTags`](methods/tags.md#tagslistspacetags): Recupera todas as etiquetas cadastradas em um espaço, junto com suas cores de destaque e criador.
  - [`Tags.RemoveFromTask`](methods/tags.md#tagsremovefromtask): Desvincula uma etiqueta de uma tarefa específica sem apagar a etiqueta do espaço. A remoção direta não é repetida automaticamente em caso de falha.
  - [`Tags.UpdateSpaceTag`](methods/tags.md#tagsupdatespacetag): Altera o nome ou as cores de uma etiqueta já existente no espaço, refletindo a mudança nas tarefas que a utilizam.
- [Tasks](methods/tasks.md)
  - [`Tasks.AddDependency`](methods/tasks.md#tasksadddependency): Registra uma relação de dependência entre duas tarefas, indicando que uma aguarda a outra ou impede sua conclusão.
  - [`Tasks.AddLink`](methods/tasks.md#tasksaddlink): Cria um vínculo simples de referência cruzada entre duas tarefas sem impor trava de execução.
  - [`Tasks.All`](methods/tasks.md#tasksall): Percorre automaticamente todas as páginas de tarefas de uma lista, entregando cada tarefa em sequência sem precisar controlar paginação manual.
  - [`Tasks.AllFiltered`](methods/tasks.md#tasksallfiltered): Percorre automaticamente todas as páginas de tarefas filtradas de um workspace inteiro, combinando filtros por espaço, lista, responsável, etiqueta ou prazo.
  - [`Tasks.BulkTimeInStatus`](methods/tasks.md#tasksbulktimeinstatus): Consulta de uma só vez quanto tempo um conjunto de tarefas permaneceu em cada status ao longo do seu ciclo de vida.
  - [`Tasks.Create`](methods/tasks.md#taskscreate): Cria uma nova tarefa dentro de uma lista, permitindo definir título, descrição, responsáveis, prazo, prioridade e campos personalizados. Responsáveis e observadores são notificados, e ativar a opção de aviso geral notifica também quem criou a tarefa.
  - [`Tasks.CreateFromTemplate`](methods/tasks.md#taskscreatefromtemplate): Cria uma nova tarefa em uma lista herdando estrutura, subtarefas, checklists e configurações de um modelo salvo no workspace.
  - [`Tasks.Delete`](methods/tasks.md#tasksdelete): Exclui permanentemente uma tarefa do ClickUp. A remoção não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`Tasks.DeleteDependency`](methods/tasks.md#tasksdeletedependency): Remove permanentemente uma relação de dependência entre duas tarefas. A operação não pode ser desfeita automaticamente e não é repetida em caso de erro.
  - [`Tasks.DeleteLink`](methods/tasks.md#tasksdeletelink): Desfaz permanentemente um vínculo de referência entre duas tarefas. A remoção não é repetida automaticamente em caso de falha.
  - [`Tasks.Get`](methods/tasks.md#tasksget): Busca todos os detalhes de uma tarefa específica, podendo incluir subtarefas, descrição em Markdown e campos personalizados.
  - [`Tasks.GroupWatchers`](methods/tasks.md#tasksgroupwatchers): Lista os grupos de usuários que estão acompanhando uma tarefa como observadores, com suporte a paginação por cursor.
  - [`Tasks.List`](methods/tasks.md#taskslist): Consulta uma página de tarefas pertencentes a uma lista específica, com filtros por status, responsáveis, etiquetas, datas e campos personalizados.
  - [`Tasks.ListFiltered`](methods/tasks.md#taskslistfiltered): Busca uma página de tarefas em todo o workspace aplicando filtros combinados por espaços, pastas, listas, responsáveis, status, etiquetas ou prazos.
  - [`Tasks.Lists`](methods/tasks.md#taskslists): Retorna todas as listas às quais uma tarefa pertence, incluindo a lista principal e listas secundárias onde ela aparece.
  - [`Tasks.Members`](methods/tasks.md#tasksmembers): Lista todas as pessoas que têm acesso de leitura ou edição a uma tarefa específica.
  - [`Tasks.Merge`](methods/tasks.md#tasksmerge): Mescla uma ou mais tarefas de origem dentro de uma tarefa de destino, consolidando conteúdo e encerrando os registros mesclados. Essa ação é permanente, não pode ser desfeita e não é repetida automaticamente.
  - [`Tasks.Move`](methods/tasks.md#tasksmove): Transfere uma tarefa para uma nova lista principal, permitindo mapear status entre origem e destino e escolher se campos personalizados acompanham a mudança.
  - [`Tasks.PointEstimates`](methods/tasks.md#taskspointestimates): Consulta as estimativas de pontos de sprint de uma tarefa, detalhando o total geral e a distribuição por pessoa ou grupo.
  - [`Tasks.ReplaceTimeEstimatesByUser`](methods/tasks.md#tasksreplacetimeestimatesbyuser): Substitui completamente a distribuição de estimativas de tempo por usuário em uma tarefa, sobrescrevendo os valores anteriores.
  - [`Tasks.Tags`](methods/tasks.md#taskstags): Lista as etiquetas aplicadas em uma tarefa pela API v3, com suporte a paginação por cursor.
  - [`Tasks.TimeEstimatesByUser`](methods/tasks.md#taskstimeestimatesbyuser): Recupera as estimativas de tempo de uma tarefa separadas por responsável e por grupo de usuários.
  - [`Tasks.TimeInStatus`](methods/tasks.md#taskstimeinstatus): Mostra há quanto tempo uma tarefa está no status atual e o tempo acumulado em cada status anterior.
  - [`Tasks.Update`](methods/tasks.md#tasksupdate): Atualiza campos específicos de uma tarefa existente, como nome, descrição, status, prazo, prioridade, responsáveis, observadores ou arquivamento.
  - [`Tasks.UpdateTimeEstimatesByUser`](methods/tasks.md#tasksupdatetimeestimatesbyuser): Atualiza parcialmente as estimativas de tempo por usuário de uma tarefa, alterando apenas os responsáveis enviados sem apagar os demais.
- [Templates](methods/templates.md)
  - [`Templates.ListFolderTemplates`](methods/templates.md#templateslistfoldertemplates): Lista os modelos de pasta disponíveis no workspace com seus respectivos nomes e identificadores.
  - [`Templates.ListListTemplates`](methods/templates.md#templateslistlisttemplates): Recupera os modelos de lista cadastrados no workspace, prontos para serem reutilizados na criação de novas listas.
  - [`Templates.ListTaskTemplates`](methods/templates.md#templateslisttasktemplates): Lista os modelos de tarefa disponíveis no workspace com suporte a paginação.
- [TimeTracking](methods/timetracking.md)
  - [`TimeTracking.AddTags`](methods/timetracking.md#timetrackingaddtags): Aplica uma ou mais etiquetas em lote sobre registros de tempo já existentes no workspace.
  - [`TimeTracking.Create`](methods/timetracking.md#timetrackingcreate): Registra manualmente um lançamento de tempo concluído no workspace, podendo vinculá-lo a uma tarefa, marcar como faturável e informar início e duração.
  - [`TimeTracking.Delete`](methods/timetracking.md#timetrackingdelete): Apaga permanentemente um lançamento de tempo do workspace. Essa remoção não pode ser desfeita e não é repetida automaticamente em caso de falha.
  - [`TimeTracking.DeleteLegacyTaskTime`](methods/timetracking.md#timetrackingdeletelegacytasktime): Remove permanentemente um intervalo de tempo registrado pelo modelo legado de controle de horas em tarefa. A exclusão não pode ser desfeita e não é repetida automaticamente; o ClickUp recomenda migrar para os recursos modernos de controle de tempo.
  - [`TimeTracking.Get`](methods/timetracking.md#timetrackingget): Obtém os detalhes completos de um lançamento de tempo específico, com opção de incluir etiquetas da tarefa, nomes de localização e histórico de aprovação.
  - [`TimeTracking.History`](methods/timetracking.md#timetrackinghistory): Recupera o histórico de alterações feitas em um lançamento de tempo, mostrando cada campo modificado, valor anterior, novo valor e data.
  - [`TimeTracking.List`](methods/timetracking.md#timetrackinglist): Lista os lançamentos de tempo de um workspace dentro de um intervalo de datas, com filtros por responsável, espaço, pasta, lista, tarefa ou caráter faturável.
  - [`TimeTracking.ListLegacyTaskTime`](methods/timetracking.md#timetrackinglistlegacytasktime): Consulta os intervalos de tempo rastreados em uma tarefa usando o formato legado. Para novos projetos, o ClickUp recomenda usar os recursos modernos de controle de tempo.
  - [`TimeTracking.ListTags`](methods/timetracking.md#timetrackinglisttags): Lista todas as etiquetas já utilizadas em lançamentos de tempo dentro do workspace.
  - [`TimeTracking.RemoveTags`](methods/timetracking.md#timetrackingremovetags): Remove etiquetas em lote de um conjunto de lançamentos de tempo. A exclusão não é repetida automaticamente em caso de falha.
  - [`TimeTracking.RenameTag`](methods/timetracking.md#timetrackingrenametag): Renomeia e atualiza as cores de uma etiqueta usada nos lançamentos de tempo em todo o workspace.
  - [`TimeTracking.Running`](methods/timetracking.md#timetrackingrunning): Verifica qual cronômetro está rodando no momento para o usuário autenticado ou para um responsável específico.
  - [`TimeTracking.Start`](methods/timetracking.md#timetrackingstart): Inicia um cronômetro em tempo real no workspace, podendo associá-lo a uma tarefa, adicionar descrição e marcar como faturável.
  - [`TimeTracking.Stop`](methods/timetracking.md#timetrackingstop): Encerra o cronômetro que estiver rodando no momento para o usuário autenticado no workspace e consolida a duração registrada.
  - [`TimeTracking.TrackLegacyTaskTime`](methods/timetracking.md#timetrackingtracklegacytasktime): Registra um novo intervalo de tempo diretamente em uma tarefa usando o formato legado. Para novas integrações, o ClickUp recomenda o recurso moderno de criação de lançamentos.
  - [`TimeTracking.Update`](methods/timetracking.md#timetrackingupdate): Edita um lançamento de tempo já registrado, permitindo alterar descrição, horários, duração, caráter faturável, tarefa vinculada e etiquetas.
  - [`TimeTracking.UpdateLegacyTaskTime`](methods/timetracking.md#timetrackingupdatelegacytasktime): Altera os horários ou a duração de um intervalo de tempo gravado no formato legado em uma tarefa. O ClickUp recomenda migrar para os recursos modernos de controle de tempo.
- [Users](methods/users.md)
  - [`Users.Get`](methods/users.md#usersget): Consulta os dados de um membro específico dentro do workspace, exigindo plano Enterprise no ClickUp.
  - [`Users.Invite`](methods/users.md#usersinvite): Envia um convite por e-mail para adicionar uma nova pessoa ao workspace, definindo se terá privilégios de administrador ou papel personalizado. Exige plano Enterprise, notifica o usuário convidado diretamente e não é repetida automaticamente.
  - [`Users.Remove`](methods/users.md#usersremove): Remove permanentemente um usuário do workspace, revogando imediatamente seu acesso. Exige plano Enterprise, não pode ser desfeita sem novo convite e não é repetida automaticamente.
  - [`Users.Update`](methods/users.md#usersupdate): Atualiza o nome de exibição, o status de administrador e o papel personalizado de um usuário no workspace. Exige plano Enterprise, altera permissões de acesso e não é repetida automaticamente.
- [Views](methods/views.md)
  - [`Views.AllTasks`](methods/views.md#viewsalltasks): Percorre automaticamente todas as páginas de tarefas visíveis em uma visualização salva, respeitando filtros e ordenação configurados nela.
  - [`Views.CreateFolderView`](methods/views.md#viewscreatefolderview): Cria uma nova visualização personalizada no nível de uma pasta, como quadro, lista, calendário ou gráfico de Gantt.
  - [`Views.CreateListView`](methods/views.md#viewscreatelistview): Cria uma nova visualização personalizada vinculada a uma lista específica.
  - [`Views.CreateSpaceView`](methods/views.md#viewscreatespaceview): Cria uma visualização personalizada no nível de um espaço inteiro, reunindo tarefas de todas as suas pastas e listas.
  - [`Views.CreateWorkspaceView`](methods/views.md#viewscreateworkspaceview): Cria uma visualização global no nível do workspace inteiro, cobrindo tarefas de todos os espaços.
  - [`Views.Delete`](methods/views.md#viewsdelete): Exclui permanentemente uma visualização personalizada sem apagar as tarefas exibidas nela. Essa exclusão não pode ser desfeita e não é repetida automaticamente.
  - [`Views.Get`](methods/views.md#viewsget): Recupera as configurações completas de uma visualização, incluindo tipo, agrupamento, filtros, ordenação e colunas visíveis.
  - [`Views.ListFolderViews`](methods/views.md#viewslistfolderviews): Lista as visualizações personalizadas e as visualizações padrão associadas a uma pasta.
  - [`Views.ListListViews`](methods/views.md#viewslistlistviews): Lista todas as visualizações personalizadas e padrão disponíveis dentro de uma lista.
  - [`Views.ListSpaceViews`](methods/views.md#viewslistspaceviews): Lista as visualizações personalizadas e padrão configuradas no nível de um espaço.
  - [`Views.ListWorkspaceViews`](methods/views.md#viewslistworkspaceviews): Lista todas as visualizações globais criadas no nível mais amplo do workspace.
  - [`Views.Tasks`](methods/views.md#viewstasks): Busca uma única página de tarefas exibidas em uma visualização, aplicando exatamente os filtros e a ordem configurados nela.
  - [`Views.Update`](methods/views.md#viewsupdate): Atualiza o nome, o tipo, o contêiner pai e as regras de agrupamento, filtro ou exibição de uma visualização existente.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.Create`](methods/webhooks.md#webhookscreate): Cadastra um novo webhook no workspace para que o ClickUp envie avisos automáticos por HTTP sempre que os eventos escolhidos acontecerem.
  - [`Webhooks.Delete`](methods/webhooks.md#webhooksdelete): Remove permanentemente um webhook cadastrado, interrompendo imediatamente o envio de eventos para aquele endereço. A exclusão não pode ser desfeita e não é repetida automaticamente.
  - [`Webhooks.List`](methods/webhooks.md#webhookslist): Lista todos os webhooks registrados no workspace, incluindo endereço de destino, eventos assinados e estado de saúde de cada assinatura.
  - [`Webhooks.Update`](methods/webhooks.md#webhooksupdate): Altera o endereço de destino, os eventos escutados ou o status ativo de um webhook já cadastrado.
- [Workspaces](methods/workspaces.md)
  - [`Workspaces.CustomRoles`](methods/workspaces.md#workspacescustomroles): Lista os papéis personalizados configurados no workspace, com opção de incluir os membros vinculados a cada papel. Exige plano Enterprise no ClickUp.
  - [`Workspaces.CustomTaskTypes`](methods/workspaces.md#workspacescustomtasktypes): Recupera os tipos personalizados de tarefa habilitados no workspace, como marcos, bugs, clientes ou ativos.
  - [`Workspaces.List`](methods/workspaces.md#workspaceslist): Lista todos os workspaces aos quais o token autenticado tem acesso.
  - [`Workspaces.Plan`](methods/workspaces.md#workspacesplan): Informa o nome e o identificador do plano contratado atualmente pelo workspace no ClickUp.
  - [`Workspaces.Seats`](methods/workspaces.md#workspacesseats): Consulta a quantidade de licenças ocupadas, disponíveis e totais para membros e convidados no workspace.
  - [`Workspaces.SharedHierarchy`](methods/workspaces.md#workspacessharedhierarchy): Lista as tarefas, listas e pastas compartilhadas diretamente com o usuário autenticado dentro do workspace.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAuth`](#withauth): Define um autenticador personalizado que será executado antes de cada tentativa de requisição enviada pelo cliente.
  - [`WithBaseURL`](#withbaseurl): Substitui o endereço base da API do ClickUp, aceitando apenas HTTPS ou HTTP em endereços locais de teste e rejeitando credenciais, parâmetros de busca ou fragmentos na URL.
  - [`WithHTTPClient`](#withhttpclient): Define o cliente HTTP usado como base para o transporte de rede; o SDK faz uma cópia interna sem alterar o original e substitui o tempo limite e a regra de redirecionamento.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente, bloqueando nomes ou valores inválidos e cabeçalhos reservados como Authorization, Host e Content-Length.
  - [`WithLogger`](#withlogger): Configura um registrador estruturado que recebe resumos de depuração de cada chamada sem registrar cabeçalhos, corpos nem parâmetros de busca.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos de qualquer resposta HTTP antes de interromper a leitura com erro.
  - [`WithOAuthToken`](#withoauthtoken): Configura o cliente para autenticar todas as chamadas com um token OAuth 2.0 do ClickUp usando o cabeçalho Bearer. Não pode ser combinado com token pessoal.
  - [`WithPersonalToken`](#withpersonaltoken): Configura o cliente para autenticar todas as chamadas com um token pessoal da API do ClickUp, sem prefixo Bearer. Não pode ser combinado com token OAuth.
  - [`WithRetry`](#withretry): Define a política de novas tentativas automáticas para falhas temporárias em consultas GET e HEAD. Operações de escrita nunca são repetidas automaticamente.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa para envio da requisição e leitura da resposta nas chamadas comuns da API.
  - [`WithUploadIdleTimeout`](#withuploadidletimeout): Define o tempo máximo de inatividade durante o envio contínuo de anexos grandes; o prazo reinicia a cada byte transferido enquanto respeita o cancelamento do contexto.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão enviado em todas as requisições do cliente.
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Valida a assinatura HMAC-SHA256 de um corpo de webhook já lido e decodifica o evento recebido, preservando tipos desconhecidos e o conteúdo bruto.
  - [`ParseWebhookRequest`](#parsewebhookrequest): Lê o corpo de uma requisição HTTP de webhook respeitando o limite de tamanho, valida o cabeçalho X-Signature e decodifica o evento.
  - [`VerifyWebhook`](#verifywebhook): Confere se a assinatura HMAC-SHA256 presente no cabeçalho do webhook corresponde aos bytes exatos do corpo usando comparação em tempo constante.
  - [`WithMaxWebhookBytes`](#withmaxwebhookbytes): Define o tamanho máximo aceito para o corpo de um webhook durante a validação e decodificação, mantendo o padrão de 1 MiB se o valor não for positivo.
  - [`WithWebhookHeader`](#withwebhookheader): Altera o nome do cabeçalho HTTP inspecionado na verificação de assinatura de webhooks, substituindo o padrão X-Signature.
- [Funções auxiliares](#funções-auxiliares)
  - [`AuthorizeURL`](#authorizeurl): Monta a URL do ClickUp para onde o navegador da pessoa deve ser redirecionado no início do fluxo de autorização OAuth 2.0.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas do cliente: até 3 tentativas no total, com espera crescente aleatória entre 200 milissegundos e 5 segundos, aplicada apenas a consultas.
  - [`EpochMillisFromTime`](#epochmillisfromtime): Converte uma data e hora do Go para o formato de milissegundos Unix usado pela API do ClickUp, devolvendo zero quando o valor de entrada está vazio.
  - [`NewClient`](#newclient): Cria um cliente pronto para uso simultâneo nas APIs v2 e v3 do ClickUp, aplicando todas as opções informadas sem alterar o cliente HTTP original nem usar o cliente global do Go.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente lendo automaticamente as variáveis de ambiente de token, endereço base e tempo limite, permitindo sobrescrever qualquer ajuste com opções explícitas.
  - [`NewSecret`](#newsecret): Protege uma credencial em texto para que impressões, logs e serializações em JSON ou texto exibam sempre um marcador oculto em vez do valor real.
  - [`NoRetry`](#noretry): Devolve uma política que executa apenas uma tentativa por requisição, desativando qualquer nova tentativa automática.
  - [`Null`](#null): Cria um campo opcional explicitamente marcado como nulo em JSON, diferenciando limpeza intencional de um campo apenas omitido.
  - [`OAuthTokenAuth`](#oauthtokenauth): Cria um autenticador que envia um token de acesso OAuth 2.0 do ClickUp no cabeçalho Authorization com o prefixo Bearer.
  - [`PersonalTokenAuth`](#personaltokenauth): Cria um autenticador que envia um token pessoal da API do ClickUp no cabeçalho Authorization sem o prefixo Bearer.
  - [`Some`](#some): Cria um campo opcional preenchido com um valor concreto, diferenciando envio intencional de omissão ou limpeza por null.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAuth

Define um autenticador personalizado que será executado antes de cada tentativa de requisição enviada pelo cliente.

**Quando usar:** Use quando precisar buscar credenciais dinamicamente em um cofre ou aplicar um esquema de autenticação próprio.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação responsável por adicionar a autenticação em cada requisição de saída. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente falha se o autenticador informado for nulo.

**Exemplo:**

```go
c, err := clickup.NewClient(clickup.WithAuth(clickup.PersonalTokenAuth(clickup.NewSecret("pk_exemplo_123456"))))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithBaseURL

Substitui o endereço base da API do ClickUp, aceitando apenas HTTPS ou HTTP em endereços locais de teste e rejeitando credenciais, parâmetros de busca ou fragmentos na URL.

**Quando usar:** Use para apontar o cliente para um servidor de testes local ou para um gateway HTTPS corporativo.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | Endereço base de destino da API, sem parâmetros de consulta nem fragmentos. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente retorna erro se a URL for vazia, malformada, usar HTTP fora de loopback ou contiver usuário, consulta ou fragmento.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithBaseURL("https://api.clickup.com"),
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHTTPClient

Define o cliente HTTP usado como base para o transporte de rede; o SDK faz uma cópia interna sem alterar o original e substitui o tempo limite e a regra de redirecionamento.

**Quando usar:** Use quando precisar configurar proxy, certificados TLS próprios ou limites de pool de conexões no transporte HTTP.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP de origem cujo transporte e armazenamento de cookies serão reaproveitados em uma cópia segura. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente falha se o cliente HTTP informado for nulo.

**Exemplo:**

```go
httpClient := &http.Client{Transport: http.DefaultTransport}
c, err := clickup.NewClient(
	clickup.WithHTTPClient(httpClient),
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente, bloqueando nomes ou valores inválidos e cabeçalhos reservados como Authorization, Host e Content-Length.

**Quando usar:** Use para enviar identificadores de rastreamento, cabeçalhos exigidos por proxies internos ou metadados fixos em cada chamada.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP a incluir em todas as chamadas. |
| `value` | `string` | Sim | Valor associado ao cabeçalho, sem quebras de linha nem caracteres de controle. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente retorna erro se o nome ou valor for inválido ou se tentar sobrescrever Authorization, Host ou Content-Length.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithHeader("X-Integracao", "painel-interno"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithLogger

Configura um registrador estruturado que recebe resumos de depuração de cada chamada sem registrar cabeçalhos, corpos nem parâmetros de busca.

**Quando usar:** Use para acompanhar método, rota, status e duração das requisições ao ClickUp sem expor dados sensíveis nos logs.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Registrador estruturado que receberá os eventos de depuração do cliente. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente falha se o registrador informado for nulo.

**Exemplo:**

```go
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithLogger(logger),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos de qualquer resposta HTTP antes de interromper a leitura com erro.

**Quando usar:** Use para proteger a memória do seu processo contra respostas inesperadamente grandes ou para aumentar o limite padrão de 10 MiB em listagens extensas.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Quantidade máxima de bytes permitida por corpo de resposta HTTP. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente retorna erro se o limite informado for zero ou negativo.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithMaxResponseBytes(4<<20),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithOAuthToken

Configura o cliente para autenticar todas as chamadas com um token OAuth 2.0 do ClickUp usando o cabeçalho Bearer. Não pode ser combinado com token pessoal.

**Quando usar:** Use em aplicativos que atuam em nome de usuários que autorizaram acesso via fluxo OAuth 2.0.

```go
func WithOAuthToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso OAuth 2.0 protegido como segredo. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `ErrConflictingCredentials`: O cliente já foi configurado com token pessoal. Remova uma das opções de autenticação.
- `error`: A criação do cliente falha se o token informado estiver vazio.

**Exemplo:**

```go
c, err := clickup.NewClient(clickup.WithOAuthToken(clickup.NewSecret("oauth_exemplo_123456")))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithPersonalToken

Configura o cliente para autenticar todas as chamadas com um token pessoal da API do ClickUp, sem prefixo Bearer. Não pode ser combinado com token OAuth.

**Quando usar:** Use em automações internas, scripts ou integrações ligadas diretamente a uma única conta do ClickUp.

```go
func WithPersonalToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token pessoal da API do ClickUp protegido como segredo. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `ErrConflictingCredentials`: O cliente já foi configurado com token OAuth. Escolha apenas um tipo de credencial.
- `error`: A criação do cliente falha se o token informado estiver vazio.

**Exemplo:**

```go
c, err := clickup.NewClient(clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithRetry

Define a política de novas tentativas automáticas para falhas temporárias em consultas GET e HEAD. Operações de escrita nunca são repetidas automaticamente.

**Quando usar:** Use para ajustar o número de tentativas e os tempos de espera conforme a tolerância a latência da sua aplicação, ou para desativar retentativas.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total de tentativas, incluindo a primeira chamada; o valor 1 desativa novas tentativas. |
| `policy.MinDelay` | `time.Duration` | Não | Atraso inicial usado como base para o cálculo de recuo exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Tempo máximo de espera aplicado ao recuo exponencial e ao cabeçalho de espera do servidor. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente retorna erro se o total de tentativas for menor que 1 ou se os tempos de espera forem inválidos.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithRetry(clickup.NoRetry()),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithTimeout

Define o tempo limite por tentativa para envio da requisição e leitura da resposta nas chamadas comuns da API.

**Quando usar:** Use para encurtar ou ampliar o tempo máximo de espera de cada chamada conforme o perfil de latência da sua aplicação.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima permitida por tentativa de chamada HTTP. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente retorna erro se a duração informada for zero ou negativa.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithTimeout(10*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithUploadIdleTimeout

Define o tempo máximo de inatividade durante o envio contínuo de anexos grandes; o prazo reinicia a cada byte transferido enquanto respeita o cancelamento do contexto.

**Quando usar:** Use ao enviar arquivos pesados em conexões mais lentas para evitar que o envio seja cortado enquanto ainda há dados circulando.

```go
func WithUploadIdleTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Tempo máximo tolerado sem transferência de dados durante um envio de anexo. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente retorna erro se a duração informada for zero ou negativa.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithUploadIdleTimeout(2*time.Minute),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão enviado em todas as requisições do cliente.

**Quando usar:** Use para identificar o nome e a versão do seu aplicativo nos registros de acesso da API e de proxies corporativos.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto de identificação do aplicativo enviado no cabeçalho User-Agent. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Erros para tratar:**

- `error`: A criação do cliente falha se o texto estiver vazio ou contiver caracteres de controle inválidos.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithUserAgent("meu-servico/1.0"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

## Webhooks

### ParseWebhook

Valida a assinatura HMAC-SHA256 de um corpo de webhook já lido e decodifica o evento recebido, preservando tipos desconhecidos e o conteúdo bruto.

**Quando usar:** Use quando seu servidor já leu os bytes da requisição do webhook (por exemplo, a partir de uma fila ou middleware) e precisa autenticar e extrair o evento.

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes brutos exatos do corpo JSON recebido do ClickUp. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos junto com a entrega do webhook, contendo a assinatura. |
| `secret` | `Secret` | Sim | Segredo compartilhado do webhook usado para validar a assinatura. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para trocar o nome do cabeçalho de assinatura ou o limite máximo de tamanho do corpo. |

**Retorno:** `(WebhookEvent, error)`. O evento decodificado com tipo, identificadores afetados, histórico de mudanças e corpo JSON original, ou erro se a assinatura ou o JSON forem inválidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Event` | `WebhookEventType` | Nome do evento ocorrido no ClickUp. |
| `WebhookID` | `StringID` | Identificador da assinatura de webhook responsável por esta entrega. |
| `TaskID` | `StringID` | Identificador da tarefa afetada em eventos de tarefa. |
| `ListID` | `StringID` | Identificador da lista afetada em eventos de lista. |
| `FolderID` | `StringID` | Identificador da pasta afetada em eventos de pasta. |
| `SpaceID` | `StringID` | Identificador do espaço afetado em eventos de espaço. |
| `GoalID` | `StringID` | Identificador da meta afetada em eventos de meta. |
| `KeyResultID` | `StringID` | Identificador do resultado-chave afetado em eventos de resultado-chave. |
| `HistoryItems` | `[]WebhookHistoryItem` | Relação detalhada das alterações de campos incluídas na notificação. |

**Erros para tratar:**

- `ErrInvalidSignature`: O segredo está vazio, o cabeçalho de assinatura faltou ou a assinatura não confere com o corpo recebido. Rejeite a requisição.
- `ErrResponseTooLarge`: O corpo do webhook ultrapassa o limite configurado de bytes. Recuse a entrega ou aumente o limite conscientemente.
- `error`: Retorna erro de decodificação quando a assinatura é válida mas o corpo não contém um JSON válido.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
body := []byte(`{"event":"taskUpdated","webhook_id":"wh_01"}`)
hdr := http.Header{}
hdr.Set("X-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
ev, err := clickup.ParseWebhook(body, hdr, clickup.NewSecret("segredo_webhook_01"))
fmt.Println(ev.Event, err != nil)
```

### ParseWebhookRequest

Lê o corpo de uma requisição HTTP de webhook respeitando o limite de tamanho, valida o cabeçalho X-Signature e decodifica o evento.

**Quando usar:** Use diretamente dentro do manipulador HTTP que recebe entregas do ClickUp para validar e interpretar o evento em uma única chamada.

```go
func ParseWebhookRequest(r *http.Request, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `r` | `*http.Request` | Não | Requisição HTTP recebida pelo seu servidor contendo os cabeçalhos e o corpo da entrega. |
| `secret` | `Secret` | Sim | Segredo compartilhado do webhook configurado no ClickUp. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para ajustar o cabeçalho de assinatura inspecionado ou o limite de tamanho do corpo. |

**Retorno:** `(WebhookEvent, error)`. O evento de webhook validado e decodificado, com os bytes originais preservados, ou erro se a leitura, assinatura ou decodificação falharem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Event` | `WebhookEventType` | Nome do evento ocorrido no ClickUp. |
| `WebhookID` | `StringID` | Identificador da assinatura de webhook responsável por esta entrega. |
| `TaskID` | `StringID` | Identificador da tarefa afetada em eventos de tarefa. |
| `ListID` | `StringID` | Identificador da lista afetada em eventos de lista. |
| `FolderID` | `StringID` | Identificador da pasta afetada em eventos de pasta. |
| `SpaceID` | `StringID` | Identificador do espaço afetado em eventos de espaço. |
| `GoalID` | `StringID` | Identificador da meta afetada em eventos de meta. |
| `KeyResultID` | `StringID` | Identificador do resultado-chave afetado em eventos de resultado-chave. |
| `HistoryItems` | `[]WebhookHistoryItem` | Relação detalhada das alterações de campos incluídas na notificação. |

**Erros para tratar:**

- `ErrInvalidSignature`: A requisição está sem corpo, o cabeçalho de assinatura está ausente ou a assinatura não corresponde ao segredo. Responda com erro de autorização.
- `ErrResponseTooLarge`: O corpo enviado ultrapassa o limite máximo permitido. Interrompa o processamento e rejeite a requisição.
- `error`: Retorna erro se houver falha ao ler o corpo HTTP ou ao interpretar o JSON do evento.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://app.example.com/webhook", strings.NewReader(`{"event":"taskCreated"}`))
if err != nil {
	return err
}
req.Header.Set("X-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
ev, err := clickup.ParseWebhookRequest(req, clickup.NewSecret("segredo_webhook_01"))
fmt.Println(ev.Event, err != nil)
```

### VerifyWebhook

Confere se a assinatura HMAC-SHA256 presente no cabeçalho do webhook corresponde aos bytes exatos do corpo usando comparação em tempo constante.

**Quando usar:** Use quando precisar apenas autenticar a origem de um webhook antes de encaminhá-lo para processamento assíncrono em outro serviço.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes brutos do corpo recebido, sem alterações nem reformatação. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP recebidos na entrega do webhook. |
| `secret` | `Secret` | Sim | Segredo compartilhado do webhook cadastrado no ClickUp. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para alterar o nome do cabeçalho verificado ou o limite máximo de bytes aceito. |

**Retorno:** `error`. Nil quando a assinatura é autêntica, ou erro indicando segredo vazio, corpo grande demais ou assinatura inválida.

**Erros para tratar:**

- `ErrInvalidSignature`: O segredo está vazio, o cabeçalho faltou, o formato hexadecimal é inválido ou o resumo não bate com o corpo. Descarte o evento.
- `ErrResponseTooLarge`: O tamanho do corpo excede o limite configurado. Rejeite a requisição.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
body := []byte(`{"event":"taskUpdated"}`)
hdr := http.Header{}
hdr.Set("X-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
err := clickup.VerifyWebhook(body, hdr, clickup.NewSecret("segredo_webhook_01"))
fmt.Println(err != nil)
```

### WithMaxWebhookBytes

Define o tamanho máximo aceito para o corpo de um webhook durante a validação e decodificação, mantendo o padrão de 1 MiB se o valor não for positivo.

**Quando usar:** Use para restringir ou ampliar o limite de memória ao receber webhooks grandes do ClickUp.

```go
func WithMaxWebhookBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Tamanho máximo permitido em bytes para o corpo da entrega de webhook. |

**Retorno:** `WebhookOption`. Uma opção de webhook para passar nas funções de verificação e leitura de eventos.

**Exemplo:**

```go
body := []byte(`{"event":"taskUpdated"}`)
hdr := http.Header{}
hdr.Set("X-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
err := clickup.VerifyWebhook(body, hdr, clickup.NewSecret("segredo_webhook_01"), clickup.WithMaxWebhookBytes(512<<10))
fmt.Println(err != nil)
```

### WithWebhookHeader

Altera o nome do cabeçalho HTTP inspecionado na verificação de assinatura de webhooks, substituindo o padrão X-Signature.

**Quando usar:** Use quando um proxy ou gateway intermediário repassar a assinatura do ClickUp em um cabeçalho com nome diferente.

```go
func WithWebhookHeader(name string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP que contém a assinatura hexadecimal do webhook. |

**Retorno:** `WebhookOption`. Uma opção de webhook para passar nas funções de verificação e decodificação de eventos.

**Exemplo:**

```go
body := []byte(`{"event":"taskUpdated"}`)
hdr := http.Header{}
hdr.Set("X-ClickUp-Sig", "0000000000000000000000000000000000000000000000000000000000000000")
err := clickup.VerifyWebhook(body, hdr, clickup.NewSecret("segredo_webhook_01"), clickup.WithWebhookHeader("X-ClickUp-Sig"))
fmt.Println(err != nil)
```

## Funções auxiliares

### AuthorizeURL

Monta a URL do ClickUp para onde o navegador da pessoa deve ser redirecionado no início do fluxo de autorização OAuth 2.0.

**Quando usar:** Use ao gerar o botão ou link de conexão com o ClickUp no seu aplicativo, garantindo que o valor de estado proteja o retorno contra requisições forjadas.

```go
func AuthorizeURL(clientID, redirectURI, state string) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `clientID` | `string` | Sim | Identificador público do aplicativo OAuth cadastrado no ClickUp. |
| `redirectURI` | `string` | Sim | Endereço de retorno do seu aplicativo para onde o ClickUp enviará o código de autorização. |
| `state` | `string` | Sim | Valor aleatório gerado pela sua aplicação e conferido no retorno para impedir ataques de falsificação de requisição. |

**Retorno:** `(string, error)`. A URL completa de autorização pronta para redirecionamento, ou erro se algum dos três parâmetros estiver vazio.

**Erros para tratar:**

- `error`: Retorna erro de validação quando o identificador do aplicativo, a URL de retorno ou o valor de estado estiver vazio.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
authURL, err := clickup.AuthorizeURL("app_client_01", "https://app.example.com/oauth/callback", "estado_aleatorio_99")
if err != nil {
	return err
}
fmt.Println(authURL)
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas do cliente: até 3 tentativas no total, com espera crescente aleatória entre 200 milissegundos e 5 segundos, aplicada apenas a consultas.

**Quando usar:** Use como ponto de partida quando quiser inspecionar ou ajustar apenas um limite da política padrão antes de passá-la na criação do cliente.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. A configuração padrão de tentativas e intervalos de espera para falhas temporárias de leitura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas, incluindo a primeira chamada; o valor 1 desativa novas tentativas. |
| `MinDelay` | `time.Duration` | Atraso inicial usado como base para o cálculo de recuo exponencial. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera aplicado ao recuo exponencial e ao cabeçalho de espera do servidor. |

**Exemplo:**

```go
policy := clickup.DefaultRetryPolicy()
fmt.Println(policy.MaxAttempts, policy.MinDelay, policy.MaxDelay)
```

### EpochMillisFromTime

Converte uma data e hora do Go para o formato de milissegundos Unix usado pela API do ClickUp, devolvendo zero quando o valor de entrada está vazio.

**Quando usar:** Use sempre que precisar preencher prazos, datas de agendamento ou filtros temporais exigidos pelo ClickUp em milissegundos.

```go
func EpochMillisFromTime(t time.Time) EpochMillis
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `t` | `time.Time` | Sim | Instante de data e hora que será convertido para milissegundos Unix. |

**Retorno:** `EpochMillis`. O instante convertido em milissegundos desde 1 de janeiro de 1970 em UTC, ou zero se a data estiver vazia.

**Exemplo:**

```go
ts := clickup.EpochMillisFromTime(time.Date(2026, 10, 15, 14, 30, 0, 0, time.UTC))
fmt.Println(ts)
```

### NewClient

Cria um cliente pronto para uso simultâneo nas APIs v2 e v3 do ClickUp, aplicando todas as opções informadas sem alterar o cliente HTTP original nem usar o cliente global do Go.

**Quando usar:** Use para inicializar a integração com o ClickUp no seu serviço passando credenciais, tempo limite, endereço base ou política de tentativas.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista de opções funcionais para configurar autenticação, tempo limite, cabeçalhos, logs, endereço base e novas tentativas. |

**Retorno:** `(*Client, error)`. O cliente configurado com todos os serviços da API prontos para uso, ou erro se alguma opção for inválida ou nula.

**Erros para tratar:**

- `ErrConflictingCredentials`: Foram informados token pessoal e token OAuth ao mesmo tempo. Escolha apenas um método de autenticação.
- `error`: Retorna erro de configuração quando alguma opção é nula, o tempo limite não é positivo ou a URL base é inválida.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := clickup.NewClient(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
	clickup.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente lendo automaticamente as variáveis de ambiente de token, endereço base e tempo limite, permitindo sobrescrever qualquer ajuste com opções explícitas.

**Quando usar:** Use em serviços, rotinas agendadas ou ferramentas de linha de comando configurados por variáveis de ambiente sem escrever credenciais no código.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que têm prioridade sobre os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. O cliente autenticado e pronto para chamadas, ou erro se faltar credencial ou houver conflito entre token pessoal e OAuth.

**Erros para tratar:**

- `ErrMissingCredentials`: Nenhum token foi encontrado nas variáveis de ambiente nem nas opções. Defina CLICKUP_PERSONAL_TOKEN ou CLICKUP_OAUTH_TOKEN.
- `ErrConflictingCredentials`: As variáveis de token pessoal e token OAuth foram preenchidas ao mesmo tempo. Mantenha apenas uma definida.
- `error`: Retorna erro se CLICKUP_TIMEOUT não tiver uma duração válida ou se CLICKUP_BASE_URL for rejeitada.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := clickup.NewClientFromEnv(
	clickup.WithPersonalToken(clickup.NewSecret("pk_exemplo_123456")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewSecret

Protege uma credencial em texto para que impressões, logs e serializações em JSON ou texto exibam sempre um marcador oculto em vez do valor real.

**Quando usar:** Use ao receber tokens pessoais, tokens OAuth ou segredos de webhook para impedir vazamento acidental em logs e mensagens de erro.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível da credencial ou segredo que será protegido. |

**Retorno:** `Secret`. Um valor protegido que oculta o conteúdo real em qualquer formatação e exige chamada explícita para revelação.

**Exemplo:**

```go
secret := clickup.NewSecret("pk_exemplo_123456")
fmt.Println(secret.String())
```

### NoRetry

Devolve uma política que executa apenas uma tentativa por requisição, desativando qualquer nova tentativa automática.

**Quando usar:** Use quando quiser resposta imediata em caso de falha de rede ou quando o controle de novas tentativas já estiver em outra camada do seu sistema.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Uma política configurada com limite de uma única tentativa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas, incluindo a primeira chamada; o valor 1 desativa novas tentativas. |
| `MinDelay` | `time.Duration` | Atraso inicial usado como base para o cálculo de recuo exponencial. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera aplicado ao recuo exponencial e ao cabeçalho de espera do servidor. |

**Exemplo:**

```go
policy := clickup.NoRetry()
fmt.Println(policy.MaxAttempts)
```

### Null

Cria um campo opcional explicitamente marcado como nulo em JSON, diferenciando limpeza intencional de um campo apenas omitido.

**Quando usar:** Use em atualizações parciais quando precisar apagar um valor existente no ClickUp enviando null no JSON.

```go
func Null[T any]() Nullable[T]
```

**Retorno:** `Nullable[T]`. Um valor opcional marcado como presente e explicitamente nulo para serialização em JSON.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `T` | Valor efetivo armazenado quando o campo está preenchido e não nulo. |
| `Set` | `bool` | Indica que o campo foi informado e deve ser incluído na serialização. |
| `Null` | `bool` | Indica que o campo foi definido explicitamente como nulo. |

**Exemplo:**

```go
cleared := clickup.Null[string]()
fmt.Println(cleared.Set, cleared.Null)
```

### OAuthTokenAuth

Cria um autenticador que envia um token de acesso OAuth 2.0 do ClickUp no cabeçalho Authorization com o prefixo Bearer.

**Quando usar:** Use quando precisar montar ou compor um autenticador personalizado baseado em token OAuth para passar ao cliente.

```go
func OAuthTokenAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso OAuth 2.0 protegido como segredo. |

**Retorno:** `Authenticator`. Um autenticador pronto para aplicar o token OAuth em cada requisição de saída.

**Exemplo:**

```go
auth := clickup.OAuthTokenAuth(clickup.NewSecret("oauth_exemplo_123456"))
c, err := clickup.NewClient(clickup.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### PersonalTokenAuth

Cria um autenticador que envia um token pessoal da API do ClickUp no cabeçalho Authorization sem o prefixo Bearer.

**Quando usar:** Use quando quiser construir um autenticador reutilizável baseado em token pessoal para passar ao cliente ou a um wrapper próprio.

```go
func PersonalTokenAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token pessoal da API do ClickUp protegido como segredo. |

**Retorno:** `Authenticator`. Um autenticador pronto para anexar o token pessoal às requisições de saída.

**Exemplo:**

```go
auth := clickup.PersonalTokenAuth(clickup.NewSecret("pk_exemplo_123456"))
c, err := clickup.NewClient(clickup.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### Some

Cria um campo opcional preenchido com um valor concreto, diferenciando envio intencional de omissão ou limpeza por null.

**Quando usar:** Use em atualizações parciais para informar explicitamente um novo valor em campos opcionais que aceitam três estados.

```go
func Some[T any](v T) Nullable[T]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `T` | Sim | Valor concreto que será serializado no campo opcional. |

**Retorno:** `Nullable[T]`. Um valor opcional marcado como presente e não nulo contendo o dado informado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `T` | Valor efetivo armazenado quando o campo está preenchido e não nulo. |
| `Set` | `bool` | Indica que o campo foi informado e deve ser incluído na serialização. |
| `Null` | `bool` | Indica que o campo foi definido explicitamente como nulo. |

**Exemplo:**

```go
name := clickup.Some("Revisão trimestral")
fmt.Println(name.Set, name.Value)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultBaseURL` | `"https://api.clickup.com"` | Endereço base padrão da API de produção do ClickUp para as rotas v2 e v3 (https://api.clickup.com). |
| `DefaultMaxWebhookBytes` | `-` | Tamanho máximo padrão aceito para o corpo de uma requisição de webhook (1 MiB). |
| `DefaultOAuthAuthorizeURL` | `"https://app.clickup.com/api"` | Endereço padrão da página de autorização OAuth 2.0 do ClickUp no navegador (https://app.clickup.com/api). |
| `DefaultWebhookHeader` | `"X-Signature"` | Nome do cabeçalho HTTP que transporta a assinatura HMAC-SHA256 enviada pelo ClickUp (X-Signature). |
| `MaxAttachmentBytes` | `-` | Tamanho máximo documentado pelo ClickUp para envio de anexos em tarefas (1 GiB). |

### WebhookEventType

Identifica o tipo de evento notificado por um webhook do ClickUp, preservando valores novos ou desconhecidos sem alteração.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookEventFolderCreated` | `folderCreated` | Disparado quando uma nova pasta é criada. |
| `WebhookEventFolderDeleted` | `folderDeleted` | Disparado quando uma pasta é excluída. |
| `WebhookEventFolderUpdated` | `folderUpdated` | Disparado quando uma pasta tem seus dados atualizados. |
| `WebhookEventGoalCreated` | `goalCreated` | Disparado quando uma nova meta é criada. |
| `WebhookEventGoalDeleted` | `goalDeleted` | Disparado quando uma meta é excluída. |
| `WebhookEventGoalUpdated` | `goalUpdated` | Disparado quando uma meta é atualizada. |
| `WebhookEventKeyResultCreated` | `keyResultCreated` | Disparado quando um novo resultado-chave é adicionado a uma meta. |
| `WebhookEventKeyResultDeleted` | `keyResultDeleted` | Disparado quando um resultado-chave é removido. |
| `WebhookEventKeyResultUpdated` | `keyResultUpdated` | Disparado quando o progresso ou os dados de um resultado-chave mudam. |
| `WebhookEventListCreated` | `listCreated` | Disparado quando uma nova lista é criada. |
| `WebhookEventListDeleted` | `listDeleted` | Disparado quando uma lista é excluída. |
| `WebhookEventListUpdated` | `listUpdated` | Disparado quando uma lista é modificada. |
| `WebhookEventSpaceCreated` | `spaceCreated` | Disparado quando um novo espaço é criado. |
| `WebhookEventSpaceDeleted` | `spaceDeleted` | Disparado quando um espaço é excluído. |
| `WebhookEventSpaceUpdated` | `spaceUpdated` | Disparado quando as configurações de um espaço mudam. |
| `WebhookEventTaskAssigneeUpdated` | `taskAssigneeUpdated` | Disparado quando responsáveis são adicionados ou removidos de uma tarefa. |
| `WebhookEventTaskCommentPosted` | `taskCommentPosted` | Disparado quando um novo comentário é publicado em uma tarefa. |
| `WebhookEventTaskCommentUpdated` | `taskCommentUpdated` | Disparado quando um comentário existente em uma tarefa é editado. |
| `WebhookEventTaskCreated` | `taskCreated` | Disparado quando uma nova tarefa é criada. |
| `WebhookEventTaskDeleted` | `taskDeleted` | Disparado quando uma tarefa é excluída. |
| `WebhookEventTaskDueDateUpdated` | `taskDueDateUpdated` | Disparado quando o prazo de entrega de uma tarefa é alterado. |
| `WebhookEventTaskMoved` | `taskMoved` | Disparado quando uma tarefa é movida para outra lista. |
| `WebhookEventTaskPriorityUpdated` | `taskPriorityUpdated` | Disparado quando a prioridade de uma tarefa muda. |
| `WebhookEventTaskStatusUpdated` | `taskStatusUpdated` | Disparado quando o status de uma tarefa muda no fluxo de trabalho. |
| `WebhookEventTaskTagUpdated` | `taskTagUpdated` | Disparado quando etiquetas são adicionadas ou removidas de uma tarefa. |
| `WebhookEventTaskTimeEstimateUpdated` | `taskTimeEstimateUpdated` | Disparado quando a estimativa de tempo de uma tarefa é alterada. |
| `WebhookEventTaskTimeTrackedUpdated` | `taskTimeTrackedUpdated` | Disparado quando o tempo registrado em uma tarefa é atualizado. |
| `WebhookEventTaskUpdated` | `taskUpdated` | Disparado quando propriedades gerais de uma tarefa são atualizadas. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente. |
| `ErrConflict` | Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar. |
| `ErrConflictingCredentials` | Devolvido quando o cliente recebe ao mesmo tempo token pessoal e token OAuth. Escolha apenas um método de autenticação e tente novamente. |
| `ErrForbidden` | O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp. |
| `ErrInvalidSignature` | Devolvido quando a assinatura HMAC-SHA256 do webhook não corresponde ao segredo informado. Rejeite a requisição com HTTP 401 e confira o segredo cadastrado. |
| `ErrMissingCredentials` | Devolvido por NewClientFromEnv quando nenhuma variável de autenticação do ClickUp está definida. Configure CLICKUP_PERSONAL_TOKEN ou CLICKUP_OAUTH_TOKEN antes de iniciar. |
| `ErrNotFound` | O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace. |
| `ErrRateLimited` | Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada. |
| `ErrResponseTooLarge` | A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado. |
| `ErrServer` | Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir. |
| `ErrTeamIDRequired` | Devolvido antes de chamar a API quando CustomTaskIDs está ligado sem TeamID preenchido. Informe o identificador do workspace em TeamID e repita a chamada. |
| `ErrUnauthorized` | Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir. |
| `ErrWriteResponseUnreadable` | O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade. |

